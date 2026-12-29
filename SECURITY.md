# Security Policy

## Supported Version
Only the latest release of `orleon-receptionist` receives security fixes.

## Security Architecture & Defaults
- **Zero platform-funded AI / Bring Your Own Key (BYOK):** No API keys are embedded or bundled. If `AI_API_KEY` is omitted, the server runs safely in human-handoff mode.
- **Strict Content Security Policy (CSP) & XSS Defense:** All business fields are auto-escaped via Go `html/template`, chat messages render strictly via `textContent`, and zero third-party scripts are loaded on the chat page.
- **Prompt Injection & Role Hardening:** Client payloads cannot supply `system` messages; request bodies are capped at 64 KB, messages at 800 characters, and history at 12 turns.
- **Rate Limiting & Cost Caps:** Built-in per-IP rate limiting (20 chat req/min, 10 lead req/min) and per-business `daily_reply_limit` (default 300/day).
- **SSRF Protection:** Outbound `AI_BASE_URL` and `WEBHOOK_URL` enforce `https://` and block loopback, link-local, cloud-metadata (`169.254.169.254`), and RFC1918 private IPs. Local `http://localhost` / `http://127.0.0.1` is permitted for `AI_BASE_URL` only when `ALLOW_LOCAL_AI=true` (for local Ollama).
- **Minimal Data Retention & Deletion Controls:** Chat transcripts are never persisted on disk or logged. Captured callback leads are stored in `leads.jsonl` with `0600` file permissions, automatically pruned after `LEADS_RETENTION_DAYS` (default `90` days; `0` disables), and support immediate data-subject deletion via `--delete-lead <id>` or manual retention pruning via `--purge-older-than <days>`.

## Reporting a Vulnerability
Please report security issues privately to **security@orleon.site** (do not open a public GitHub issue for unpatched vulnerabilities).
