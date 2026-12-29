package security

import "testing"

func TestValidateOutboundURL_SSRFProtection(t *testing.T) {
	blocked := []string{
		"http://api.openai.com/v1",
		"http://169.254.169.254/latest/meta-data/",
		"https://169.254.169.254/latest/meta-data/",
		"https://10.0.0.1/webhook",
		"https://192.168.1.10/webhook",
		"https://172.16.0.5/webhook",
		"http://localhost:11434/v1",
		"http://127.0.0.1:8080/v1",
		"ftp://example.com/file",
		"not-a-url",
	}
	for _, raw := range blocked {
		if _, err := ValidateOutboundURL(raw, false); err == nil {
			t.Errorf("expected %q to be blocked when allowLocal=false", raw)
		}
	}

	// Valid public HTTPS endpoints must pass.
	allowed := []string{
		"https://api.groq.com/openai/v1",
		"https://generativelanguage.googleapis.com/v1beta/openai",
		"https://hooks.zapier.com/hooks/catch/123/abc",
	}
	for _, raw := range allowed {
		if _, err := ValidateOutboundURL(raw, false); err != nil {
			t.Errorf("expected %q to be allowed, got error: %v", raw, err)
		}
	}

	// Local Ollama allowed ONLY when allowLocal=true.
	if _, err := ValidateOutboundURL("http://localhost:11434/v1", true); err != nil {
		t.Errorf("expected localhost Ollama allowed when allowLocal=true, got %v", err)
	}
	// Cloud metadata MUST STILL be blocked even when allowLocal=true.
	if _, err := ValidateOutboundURL("http://169.254.169.254/latest/meta-data/", true); err == nil {
		t.Errorf("expected cloud metadata IP blocked even when allowLocal=true")
	}
}
