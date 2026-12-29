package receptionist

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"

	MaxMessageChars  = 800
	MaxHistory       = 12
	MaxIncomingTurns = 40
	maxBodyBytes     = 64 << 10
	replyMaxTokens   = 350
)

// Message is one chat turn.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Completer produces an assistant reply from a prompt (BYOK AI provider).
type Completer interface {
	Complete(ctx context.Context, msgs []Message, maxTokens int) (string, error)
}

// Handler serves the public web-chat page, chat endpoint, and callback lead capture.
type Handler struct {
	reg      *Registry
	ai       Completer
	daily    *dailyCounter
	leads    LeadStore
	notifier LeadNotifier
	chatRL   *ipRateLimiter
	leadRL   *ipRateLimiter
	now      func() time.Time
	logger   *slog.Logger
}

// NewHandler creates a Handler. ai may be nil (zero-cost human-handoff mode).
func NewHandler(reg *Registry, ai Completer, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		reg:    reg,
		ai:     ai,
		daily:  newDailyCounter(time.Now),
		chatRL: newIPRateLimiter(20, time.Minute),
		leadRL: newIPRateLimiter(10, time.Minute),
		now:    time.Now,
		logger: logger,
	}
}

func (h *Handler) SetLeadStore(store LeadStore)       { h.leads = store }
func (h *Handler) SetLeadNotifier(n LeadNotifier)     { h.notifier = n }
func (h *Handler) SetClock(now func() time.Time)      { h.now = now; h.daily.now = now }
func (h *Handler) SetRateLimits(chatPerMin, leadPerMin int) {
	h.chatRL = newIPRateLimiter(chatPerMin, time.Minute)
	h.leadRL = newIPRateLimiter(leadPerMin, time.Minute)
}

// RegisterRoutes mounts all public routes on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("GET /", h.index)
	mux.HandleFunc("GET /a/{slug}", h.page)
	mux.HandleFunc("POST /a/{slug}/chat", h.chat)
	mux.HandleFunc("POST /a/{slug}/lead", h.createLead)
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"ai_ready": h.ai != nil,
		"agents":   h.reg.ActiveSlugs(),
	})
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	slugs := h.reg.ActiveSlugs()
	if len(slugs) == 1 {
		http.Redirect(w, r, "/a/"+slugs[0], http.StatusFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "orleon-receptionist",
		"agents":  slugs,
	})
}

func (h *Handler) page(w http.ResponseWriter, r *http.Request) {
	a, ok := h.reg.Get(r.PathValue("slug"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	setPageHeaders(w)
	if err := pageTemplate.Execute(w, pageData{Agent: a, Handoff: a.HandoffContact()}); err != nil {
		h.logger.Error("receptionist: render page", "slug", a.Slug, "error", err)
	}
}

type chatRequest struct {
	Messages []Message `json:"messages"`
}

type chatResponse struct {
	Reply    string `json:"reply"`
	Degraded bool   `json:"degraded,omitempty"`
}

func (h *Handler) chat(w http.ResponseWriter, r *http.Request) {
	if !h.chatRL.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests, please wait a moment"})
		return
	}
	a, ok := h.reg.Get(r.PathValue("slug"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body too large"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	history, err := cleanHistory(req.Messages)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	fallback := "Sorry, I can't answer right now. Please contact " + a.BusinessName + ": " + a.HandoffContact() + "."
	if h.ai == nil {
		writeJSON(w, http.StatusOK, chatResponse{Reply: fallback, Degraded: true})
		return
	}
	if !h.daily.reserve(a.Slug, a.replyLimit()) {
		writeJSON(w, http.StatusOK, chatResponse{Reply: fallback, Degraded: true})
		return
	}

	prompt := make([]Message, 0, len(history)+1)
	prompt = append(prompt, Message{Role: RoleSystem, Content: SystemPrompt(a)})
	prompt = append(prompt, history...)

	reply, err := h.ai.Complete(r.Context(), prompt, replyMaxTokens)
	reply = strings.TrimSpace(reply)
	if err != nil || reply == "" {
		h.daily.release(a.Slug)
		h.logger.Warn("receptionist: completion failed", "slug", a.Slug, "error", err)
		writeJSON(w, http.StatusOK, chatResponse{Reply: fallback, Degraded: true})
		return
	}
	writeJSON(w, http.StatusOK, chatResponse{Reply: reply})
}

func (h *Handler) createLead(w http.ResponseWriter, r *http.Request) {
	if !h.leadRL.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests, please wait a moment"})
		return
	}
	a, ok := h.reg.Get(r.PathValue("slug"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req leadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body too large"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	in, isBot, err := validateLeadRequest(a.Slug, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	confirmMsg := "Thanks — we've passed your details to " + a.BusinessName + ". If urgent, you can also reach us via " + a.HandoffContact() + "."
	if isBot {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": confirmMsg})
		return
	}
	if h.leads == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Enquiry form is temporarily unavailable. Please contact " + a.BusinessName + " directly: " + a.HandoffContact() + ".",
		})
		return
	}
	in.AfterHours = a.isAfterHours(h.now())
	lead, err := h.leads.CreateLead(r.Context(), in)
	if err != nil {
		h.logger.Error("receptionist: create lead failed", "slug", a.Slug, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not save your details right now. Please contact " + a.BusinessName + ": " + a.HandoffContact() + ".",
		})
		return
	}
	if h.notifier != nil {
		go func(agentCfg Agent, captured Lead) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if nerr := h.notifier.NotifyLead(ctx, agentCfg, captured); nerr != nil {
				h.logger.Warn("receptionist: lead notify failed", "slug", agentCfg.Slug, "lead_id", captured.ID, "error", nerr)
			}
		}(a, lead)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "id": lead.ID, "message": confirmMsg})
}

func cleanHistory(in []Message) ([]Message, error) {
	if len(in) == 0 {
		return nil, errors.New("messages cannot be empty")
	}
	if len(in) > MaxIncomingTurns {
		return nil, errors.New("too many messages")
	}
	out := make([]Message, 0, len(in))
	for _, m := range in {
		role := strings.TrimSpace(strings.ToLower(m.Role))
		if role != RoleUser && role != RoleAssistant {
			return nil, errors.New("invalid message role")
		}
		content := strings.TrimSpace(m.Content)
		if content == "" {
			continue
		}
		if utf8.RuneCountInString(content) > MaxMessageChars {
			return nil, errors.New("message exceeds character limit")
		}
		out = append(out, Message{Role: role, Content: content})
	}
	if len(out) == 0 || out[len(out)-1].Role != RoleUser {
		return nil, errors.New("last message must be from user")
	}
	if len(out) > MaxHistory {
		out = out[len(out)-MaxHistory:]
	}
	return out, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

type dailyCounter struct {
	mu     sync.Mutex
	day    string
	counts map[string]int
	now    func() time.Time
}

func newDailyCounter(now func() time.Time) *dailyCounter {
	return &dailyCounter{counts: make(map[string]int), now: now}
}

func (c *dailyCounter) reserve(slug string, limit int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	today := c.now().UTC().Format("2006-01-02")
	if c.day != today {
		c.day = today
		c.counts = make(map[string]int)
	}
	if c.counts[slug] >= limit {
		return false
	}
	c.counts[slug]++
	return true
}

func (c *dailyCounter) release(slug string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts[slug] > 0 {
		c.counts[slug]--
	}
}

type ipRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	entries map[string][]time.Time
}

func newIPRateLimiter(limit int, window time.Duration) *ipRateLimiter {
	return &ipRateLimiter{limit: limit, window: window, entries: make(map[string][]time.Time)}
}

func (rl *ipRateLimiter) allow(ip string) bool {
	if rl.limit <= 0 {
		return true
	}
	now := time.Now()
	cutoff := now.Add(-rl.window)
	rl.mu.Lock()
	defer rl.mu.Unlock()
	hits := rl.entries[ip]
	kept := hits[:0]
	for _, t := range hits {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= rl.limit {
		rl.entries[ip] = kept
		return false
	}
	rl.entries[ip] = append(kept, now)
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
