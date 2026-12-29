# ORLEON Receptionist (Open-Source Edition)

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Zero Dependencies](https://img.shields.io/badge/Go_Dependencies-0_(stdlib_only)-brightgreen.svg)](go.mod)

A lightweight, self-hosted **24/7 AI website receptionist** for small businesses — built with **zero third-party Go dependencies**.

It answers customer questions **strictly from facts you approve** (hours, location, products, prices, FAQs, policies), refuses to invent prices or advice, and captures **after-hours callback leads** directly to a local `leads.jsonl` file, webhook, or email.

---

## Verified Features
- **Fact-Only Grounding:** Refuses to invent prices, stock, discounts, hours, or medical/legal/financial advice.
- **Callback Lead Capture:** Built-in `"Leave your details for a callback"` form with explicit consent checkbox, bot honeypot, and after-hours flagging.
- **Bring Your Own AI Key (BYOK):** Connects to any OpenAI-compatible chat completions endpoint (such as Groq, Google Gemini AI Studio, OpenRouter, OpenAI, or local Ollama).
- **Hardened by Default:** Strict CSP headers, `html/template` escaping, `textContent`-only rendering, client `system`-role rejection, 64 KB body cap, per-IP rate limiting, daily reply cap, and SSRF protection on outbound URLs.
- **Zero Dependencies:** Single static Go binary or Docker container (`go 1.27.5` stdlib only).

---

## AI Usage Costs & Provider Limits
- **Zero Platform-Funded AI:** This open-source edition never includes shared ORLEON API keys or hosted AI proxies. You supply and manage your own AI provider account (`AI_API_KEY`).
- **Free Tiers & Paid Providers:** Providers such as Groq, Google Gemini AI Studio, and OpenRouter offer free tiers subject to their own rate limits, daily quotas, model availability, and terms of service; higher traffic requires a paid plan with your chosen provider or running local models on your own hardware (e.g., Ollama with `ALLOW_LOCAL_AI=true`).
- **Built-In Cost & Quota Safeguards:** Each business config enforces `daily_reply_limit` (default `300` AI replies/UTC day). If `AI_API_KEY` is omitted, a provider quota is exceeded, or the daily cap is reached, the chat gracefully falls back to your human contact details while callback lead capture continues working at zero AI cost.

---

## 3-Minute Quickstart

### Option 1: Docker Compose
```bash
cp .env.example .env
# Add your own AI_API_KEY (e.g., Groq or Gemini AI Studio) in .env
docker compose up --build
```
Open **http://localhost:8080/a/auto-dealer** in your browser.

### Option 2: Single Go Binary
```bash
go build -o orleon-receptionist ./cmd/receptionist
./orleon-receptionist --config examples/auto-dealer.json --port 8080
```

### Embed on Any Website (WordPress, Wix, Shopify, HTML)
**Floating chat bubble (1 line):**
```html
<script src="https://YOUR-HOST/widget.js" data-agent-url="https://YOUR-HOST/a/auto-dealer" data-label="Chat with us" defer></script>
```
**Or inline iframe:**
```html
<iframe src="https://YOUR-HOST/a/auto-dealer" style="width:100%;height:600px;border:1px solid #e4e4ee;border-radius:14px" title="AI Receptionist"></iframe>
```

---

## Configure Your Business
Copy `examples/auto-dealer.json` (or `dental-clinic.json`, `safari-lodge.json`) and edit your approved facts:
- `business_name`, `opening_hours`, `location`, `timezone`, `languages`
- `contact` (`phone`, `email`)
- `services`, `products` (exact prices), `faqs`, `policies`, `restrictions`
- `daily_reply_limit` (default `300` AI replies/day)

Point `CONFIG_PATH` to a single `.json` file or a folder of `.json` files.

---

## Self-Hosted (Free) vs. Managed ORLEON Agents

Prefer a hosted setup without managing servers, configuration files, or API keys?

| Capability | Open-Source Self-Hosted (Free) | Managed **ORLEON Agents** ([orleon.site/agents](https://orleon.site/agents?utm_source=github-readme)) |
|---|---|---|
| Website AI Chat & Callback Form | Included (self-hosted) | Included (hosted & maintained for you) |
| Business Fact Setup | DIY JSON configuration | Done-for-you onboarding & updates |
| AI Provider & Quotas | Bring your own API key (subject to provider limits) | Managed by ORLEON |
| Lead Alerts | Local `leads.jsonl`, HTTPS webhook, or DIY Resend key | Instant owner email alerts (with after-hours flagging) |
| Hosting & Maintenance | Self-hosted (Docker / binary / your cloud) | Managed hosting & support |

Try a live demo or request managed onboarding at **[https://orleon.site/agents](https://orleon.site/agents?utm_source=github-readme)**.

---

## Lead Retention & Data-Subject Deletion
- Leads are saved locally to `LEADS_PATH` (`leads.jsonl`, `0600` permissions) and automatically pruned after `LEADS_RETENTION_DAYS` (default `90` days; set `0` to disable).
- Delete a single lead by ID: `./orleon-receptionist --leads leads.jsonl --delete-lead <lead-id>`
- Manually purge leads older than N days: `./orleon-receptionist --leads leads.jsonl --purge-older-than 30`

## Security & License
- See [SECURITY.md](SECURITY.md) for the security model and responsible disclosure.
- Licensed under the **Apache License 2.0** ([LICENSE](LICENSE) & [NOTICE](NOTICE)). Copyright 2026 TIMKET LIMITED.
