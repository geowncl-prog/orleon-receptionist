package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/geowncl-prog/orleon-receptionist/internal/receptionist"
	"github.com/geowncl-prog/orleon-receptionist/internal/security"
)

// WebhookNotifier POSTs captured leads as JSON to a user-configured HTTPS webhook
// (e.g., Zapier, Make, n8n, Slack, or a CRM endpoint) with SSRF protection.
type WebhookNotifier struct {
	url    string
	client *http.Client
}

// NewWebhookNotifier validates the webhook URL (strict HTTPS, no private/metadata IPs).
func NewWebhookNotifier(rawURL string) (*WebhookNotifier, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return nil, nil
	}
	if _, err := security.ValidateOutboundURL(u, false); err != nil {
		return nil, fmt.Errorf("WEBHOOK_URL rejected: %w", err)
	}
	return &WebhookNotifier{
		url:    u,
		client: security.NewSafeHTTPClient(10*time.Second, false),
	}, nil
}

func (n *WebhookNotifier) NotifyLead(ctx context.Context, a receptionist.Agent, lead receptionist.Lead) error {
	payload := map[string]any{
		"event":         "lead.captured",
		"business_name": a.BusinessName,
		"slug":          a.Slug,
		"lead":          lead,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// ResendNotifier optionally emails captured leads using the operator's own Resend API key.
type ResendNotifier struct {
	apiKey string
	from   string
	client *http.Client
}

func NewResendNotifier(apiKey, from string) *ResendNotifier {
	key := strings.TrimSpace(apiKey)
	sender := strings.TrimSpace(from)
	if key == "" || sender == "" {
		return nil
	}
	return &ResendNotifier{
		apiKey: key,
		from:   sender,
		client: security.NewSafeHTTPClient(10*time.Second, false),
	}
}

func (n *ResendNotifier) NotifyLead(ctx context.Context, a receptionist.Agent, lead receptionist.Lead) error {
	to := strings.TrimSpace(a.Contact.Email)
	if to == "" {
		return nil
	}
	subject := fmt.Sprintf("New enquiry for %s", a.BusinessName)
	if lead.AfterHours {
		subject += " (after hours)"
	}
	text := fmt.Sprintf(
		"New callback request captured via AI Receptionist:\n\nName: %s\nPhone: %s\nEmail: %s\nInterest: %s\nNote: %s\nLead ID: %s\n",
		lead.Name, lead.Phone, lead.Email, lead.Interest, lead.Note, lead.ID,
	)
	body, err := json.Marshal(map[string]any{
		"from":    n.from,
		"to":      []string{to},
		"subject": subject,
		"text":    text,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+n.apiKey)
	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// MultiNotifier fans out lead notifications across configured notifiers.
type MultiNotifier []receptionist.LeadNotifier

func (m MultiNotifier) NotifyLead(ctx context.Context, a receptionist.Agent, lead receptionist.Lead) error {
	var firstErr error
	for _, n := range m {
		if err := n.NotifyLead(ctx, a, lead); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
