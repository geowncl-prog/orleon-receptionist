# ORLEON Receptionist (Open-Source Edition)

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Zero Dependencies](https://img.shields.io/badge/Go_Dependencies-0_(stdlib_only)-brightgreen.svg)](go.mod)

A lightweight, self-hosted **24/7 AI website receptionist** for small businesses — built with **zero third-party Go dependencies**.

It answers customer questions **strictly from facts you approve** (hours, location, products, prices, FAQs, policies), refuses to invent prices or advice, and captures **after-hours callback leads** directly to a local `leads.jsonl` file, webhook, or email.

---

## Key Features
- **Fact-Only Grounding:** Refuses to hallucinate prices, inventory, discounts, hours, or medical/legal/financial advice.
- **Callback Lead Capture:** Built-in `"Leave your details for a callback"` form with consent checkbox and bot honeypot.
- **Bring Your Own Free AI Key (BYOK):** Works with **Groq (free tier)**, **Google Gemini AI Studio (free tier)**, **OpenRouter**, **OpenAI**, or **local Ollama** — zero platform lock-in. Runs cleanly in human-handoff mode even without an API key.
- **Hardened by Default:** Strict CSP headers, `html/template` escaping, `textContent`-only rendering, client `system`-role rejection, 64 KB body limit, per-IP rate limiting, daily reply ceiling, and SSRF protection on outbound URLs.
- **Zero Dependencies:** Single static Go binary (<12 MB) or Docker container.

---

## 3-Minute Quickstart

### Option 1: Docker Compose
```bash
cp .env.example .env
# Add your own free AI_API_KEY (e.g. Groq or Gemini AI Studio) in .env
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

## Free Self-Hosted vs. Managed ORLEON Agents

Want a receptionist live in **3 days** with **zero servers, zero API keys, and WhatsApp + Phone AI**?

| Capability | Open-Source Self-Hosted (Free) | Managed **ORLEON Agents** ([orleon.site/agents](https://orleon.site/agents?utm_source=github-readme)) |
|---|---|---|
| Website AI Chat & Callback Form | Included (self-hosted) | Managed hosting + 3-day done-for-you setup |
| AI Provider & Uptime | Bring your own API key | Managed multi-provider failover & cost caps |
| Lead Storage & Alerts | Local `leads.jsonl` / Webhook / DIY Resend | Managed Owner Inbox, status pipeline & ROI metrics |
| **WhatsApp Business AI** | Not included | **Included** |
| **AI Phone Receptionist** | Not included | **Included** |
| Multi-Branch & Custom Branding | `"Powered by ORLEON"` footer | White-label & dedicated support |

Learn more or try a live managed demo at **[https://orleon.site/agents](https://orleon.site/agents?utm_source=github-readme)**.

---

## Lead Retention & Data-Subject Deletion
- Leads are saved locally to `LEADS_PATH` (`leads.jsonl`, `0600` permissions) and automatically pruned after `LEADS_RETENTION_DAYS` (default `90` days; set `0` to disable).
- Delete a single lead by ID: `./orleon-receptionist --leads leads.jsonl --delete-lead <lead-id>`
- Manually purge leads older than N days: `./orleon-receptionist --leads leads.jsonl --purge-older-than 30`

## Security & License
- See [SECURITY.md](SECURITY.md) for the security model and responsible disclosure.
- Licensed under the **Apache License 2.0** ([LICENSE](LICENSE) & [NOTICE](NOTICE)).
