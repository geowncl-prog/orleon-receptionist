package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/geowncl-prog/orleon-receptionist/internal/receptionist"
	"github.com/geowncl-prog/orleon-receptionist/internal/security"
)

// OpenAICompatClient calls any OpenAI-compatible chat completions API
// (Groq, Gemini AI Studio, OpenRouter, OpenAI, Mistral, or local Ollama).
// Zero platform-funded keys: the operator supplies their own AI_API_KEY.
type OpenAICompatClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// Config configures the BYOK AI provider.
type Config struct {
	BaseURL    string
	APIKey     string
	Model      string
	AllowLocal bool
	Timeout    time.Duration
}

// NewOpenAICompatClient validates the endpoint (with SSRF guard) and returns a
// Completer, or nil when no API key is configured (for non-local endpoints).
func NewOpenAICompatClient(cfg Config) (*OpenAICompatClient, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	key := strings.TrimSpace(cfg.APIKey)
	model := strings.TrimSpace(cfg.Model)

	if base == "" {
		return nil, nil
	}
	u, err := security.ValidateOutboundURL(base, cfg.AllowLocal)
	if err != nil {
		return nil, fmt.Errorf("AI_BASE_URL rejected: %w", err)
	}
	host := strings.ToLower(u.Hostname())
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if key == "" && !isLocal {
		// Preserve zero platform-funded AI policy: run cleanly in handoff mode.
		return nil, nil
	}
	if model == "" {
		return nil, errors.New("AI_MODEL is required when AI_API_KEY is set")
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return &OpenAICompatClient{
		baseURL: base,
		apiKey:  key,
		model:   model,
		client:  security.NewSafeHTTPClient(timeout, cfg.AllowLocal),
	}, nil
}

type chatCompletionReq struct {
	Model       string                 `json:"model"`
	Messages    []receptionist.Message `json:"messages"`
	MaxTokens   int                    `json:"max_tokens,omitempty"`
	Temperature float64                `json:"temperature"`
}

type chatCompletionResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (c *OpenAICompatClient) Complete(ctx context.Context, msgs []receptionist.Message, maxTokens int) (string, error) {
	payload := chatCompletionReq{
		Model:       c.model,
		Messages:    msgs,
		MaxTokens:   maxTokens,
		Temperature: 0.2,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("ai provider returned HTTP %d", resp.StatusCode)
	}
	var parsed chatCompletionResp
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("ai provider returned no choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
