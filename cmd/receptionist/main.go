package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/geowncl-prog/orleon-receptionist/internal/ai"
	"github.com/geowncl-prog/orleon-receptionist/internal/notify"
	"github.com/geowncl-prog/orleon-receptionist/internal/receptionist"
	"github.com/geowncl-prog/orleon-receptionist/internal/store"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfgPath := flag.String("config", envOr("CONFIG_PATH", "examples/auto-dealer.json"), "Path to business JSON file or directory")
	leadsPath := flag.String("leads", envOr("LEADS_PATH", "leads.jsonl"), "Path to local JSONL leads file")
	port := flag.String("port", envOr("PORT", "8080"), "HTTP listen port")
	retentionDays := flag.Int("retention-days", envIntOr("LEADS_RETENTION_DAYS", 90), "Auto-prune leads older than N days (0 disables)")
	deleteLeadID := flag.String("delete-lead", "", "Delete a single lead by ID from LEADS_PATH and exit")
	purgeOlderDays := flag.Int("purge-older-than", -1, "Purge leads older than N days from LEADS_PATH and exit")
	flag.Parse()

	leadStore, err := store.NewJSONLStore(*leadsPath)
	if err != nil {
		logger.Error("failed to initialize lead store", "path", *leadsPath, "error", err)
		os.Exit(1)
	}

	// One-shot privacy / data-subject deletion commands (exit immediately).
	if id := strings.TrimSpace(*deleteLeadID); id != "" {
		deleted, err := leadStore.DeleteByID(id)
		if err != nil {
			logger.Error("delete lead failed", "id", id, "error", err)
			os.Exit(1)
		}
		logger.Info("delete lead completed", "id", id, "deleted", deleted)
		return
	}
	if *purgeOlderDays >= 0 {
		cutoff := time.Now().UTC().AddDate(0, 0, -*purgeOlderDays)
		removed, err := leadStore.PruneOlderThan(cutoff)
		if err != nil {
			logger.Error("purge leads failed", "days", *purgeOlderDays, "error", err)
			os.Exit(1)
		}
		logger.Info("purge leads completed", "days", *purgeOlderDays, "removed", removed)
		return
	}

	if *retentionDays > 0 {
		cutoff := time.Now().UTC().AddDate(0, 0, -*retentionDays)
		if removed, err := leadStore.PruneOlderThan(cutoff); err != nil {
			logger.Warn("startup retention prune failed", "error", err)
		} else if removed > 0 {
			logger.Info("startup retention prune removed expired leads", "removed", removed, "retention_days", *retentionDays)
		}
	}

	reg, err := receptionist.LoadFromPath(*cfgPath)
	if err != nil {
		logger.Error("failed to load business config", "path", *cfgPath, "error", err)
		os.Exit(1)
	}

	allowLocal := strings.EqualFold(strings.TrimSpace(os.Getenv("ALLOW_LOCAL_AI")), "true")
	var completer receptionist.Completer
	aiClient, err := ai.NewOpenAICompatClient(ai.Config{
		BaseURL:    os.Getenv("AI_BASE_URL"),
		APIKey:     os.Getenv("AI_API_KEY"),
		Model:      os.Getenv("AI_MODEL"),
		AllowLocal: allowLocal,
	})
	if err != nil {
		logger.Error("invalid AI provider configuration", "error", err)
		os.Exit(1)
	}
	if aiClient != nil {
		completer = aiClient
		logger.Info("BYOK AI provider configured", "model", os.Getenv("AI_MODEL"))
	} else {
		logger.Info("AI_API_KEY not set â€” running in zero-cost human-handoff + lead-capture mode")
	}

	h := receptionist.NewHandler(reg, completer, logger)
	h.SetLeadStore(leadStore)

	var notifiers notify.MultiNotifier
	if wh, err := notify.NewWebhookNotifier(os.Getenv("WEBHOOK_URL")); err != nil {
		logger.Error("invalid WEBHOOK_URL", "error", err)
		os.Exit(1)
	} else if wh != nil {
		notifiers = append(notifiers, wh)
	}
	if rn := notify.NewResendNotifier(os.Getenv("RESEND_API_KEY"), os.Getenv("RESEND_FROM")); rn != nil {
		notifiers = append(notifiers, rn)
	}
	if len(notifiers) > 0 {
		h.SetLeadNotifier(notifiers)
	}

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.Handle("GET /widget.js", http.FileServer(http.Dir("web")))

	srv := &http.Server{
		Addr:              ":" + *port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	pruneDone := make(chan struct{})
	if *retentionDays > 0 {
		go func(days int) {
			ticker := time.NewTicker(24 * time.Hour)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					cutoff := time.Now().UTC().AddDate(0, 0, -days)
					if removed, err := leadStore.PruneOlderThan(cutoff); err != nil {
						logger.Warn("daily retention prune failed", "error", err)
					} else if removed > 0 {
						logger.Info("daily retention prune removed expired leads", "removed", removed)
					}
				case <-pruneDone:
					return
				}
			}
		}(*retentionDays)
	}

	go func() {
		logger.Info("orleon-receptionist listening", "addr", srv.Addr, "agents", reg.ActiveSlugs())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	close(pruneDone)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}
