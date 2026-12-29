package receptionist

import (
	"html/template"
	"net/http"
)

type pageData struct {
	Agent   Agent
	Handoff string
}

// setPageHeaders locks the chat page down: zero third-party scripts, requests
// restricted to same-origin, and safe iframe embedding on the business's site.
func setPageHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy",
		"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; "+
			"connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'")
}

var pageTemplate = template.Must(template.New("chat").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Agent.BusinessName}} · AI Receptionist</title>
<style>
:root{--bg:#f6f6fb;--card:#fff;--ink:#16161d;--muted:#6b6b7b;--me:#5b3df5;--line:#e4e4ee}
@media (prefers-color-scheme:dark){:root{--bg:#0d0d12;--card:#17171f;--ink:#f1f1f6;--muted:#9a9aab;--line:#2a2a36}}
*{box-sizing:border-box}
body{margin:0;font:16px/1.45 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:var(--bg);color:var(--ink);display:flex;flex-direction:column;height:100dvh}
header{padding:14px 16px;background:var(--card);border-bottom:1px solid var(--line)}
header h1{margin:0;font-size:17px}
header p{margin:2px 0 0;color:var(--muted);font-size:13px}
#log{flex:1;overflow-y:auto;padding:16px;display:flex;flex-direction:column;gap:10px}
.m{max-width:85%;padding:9px 12px;border-radius:14px;white-space:pre-wrap;word-wrap:break-word}
.bot{align-self:flex-start;background:var(--card);border:1px solid var(--line)}
.me{align-self:flex-end;background:var(--me);color:#fff}
.note{align-self:center;color:var(--muted);font-size:13px}
.lead-bar{padding:8px 16px;background:var(--card);border-top:1px solid var(--line);display:flex;justify-content:center}
.lead-toggle{background:transparent;color:var(--me);border:1px solid var(--me);padding:6px 14px;border-radius:999px;font:inherit;font-size:14px;font-weight:600;cursor:pointer}
#lead-panel{display:none;flex-direction:column;gap:8px;padding:12px 16px;background:var(--card);border-top:1px solid var(--line)}
#lead-panel.open{display:flex}
#lead-panel label{display:flex;gap:8px;align-items:flex-start;font-size:13px;color:var(--muted)}
#lead-panel input[type=checkbox]{width:auto;margin-top:3px;flex:none}
.hp{position:absolute;left:-9999px;width:1px;height:1px;overflow:hidden}
#lead-msg{font-size:13px;color:var(--muted);margin:0}
#f{display:flex;gap:8px;padding:12px 16px;background:var(--card);border-top:1px solid var(--line)}
input,textarea{flex:1;min-width:0;padding:10px 12px;border:1px solid var(--line);border-radius:10px;font:inherit;background:var(--bg);color:var(--ink)}
textarea{resize:vertical;min-height:44px}
button{padding:10px 16px;border:0;border-radius:10px;background:var(--me);color:#fff;font:inherit;font-weight:600;cursor:pointer}
button:disabled{opacity:.5}
footer{text-align:center;color:var(--muted);font-size:12px;padding:6px 16px 10px;background:var(--card)}
footer a{color:var(--muted);text-decoration:underline}
</style>
</head>
<body>
<header>
<h1>{{.Agent.BusinessName}}</h1>
<p>AI assistant{{if .Agent.OpeningHours}} · Open {{.Agent.OpeningHours}}{{end}}</p>
</header>
<main id="log" aria-live="polite"></main>
<div class="lead-bar">
<button id="lead-btn" class="lead-toggle" type="button" aria-expanded="false" aria-controls="lead-panel">Leave your details for a callback</button>
</div>
<form id="lead-panel" autocomplete="on" novalidate>
<input id="l-name" maxlength="120" placeholder="Your name *" aria-label="Your name" required>
<input id="l-phone" maxlength="40" placeholder="Phone number" aria-label="Phone number" type="tel">
<input id="l-email" maxlength="160" placeholder="Email (optional if phone given)" aria-label="Email" type="email">
<input id="l-interest" maxlength="160" placeholder="What are you interested in?" aria-label="What are you interested in">
<textarea id="l-note" maxlength="600" placeholder="Any extra details or best time to call" aria-label="Extra details"></textarea>
<input id="l-web" class="hp" tabindex="-1" autocomplete="off" aria-hidden="true">
<label><input id="l-consent" type="checkbox"><span>I agree that {{.Agent.BusinessName}} may contact me about this enquiry.</span></label>
<div style="display:flex;gap:8px;align-items:center">
<button id="l-submit" type="submit">Send my details</button>
<button id="l-cancel" class="lead-toggle" type="button">Cancel</button>
</div>
<p id="lead-msg" aria-live="polite"></p>
</form>
<form id="f" autocomplete="off">
<input id="q" maxlength="800" placeholder="Type your question" aria-label="Your message" required>
<button id="b" type="submit">Send</button>
</form>
<footer>Answers come from an AI assistant and may be incomplete. For orders or payment: {{.Handoff}}.<br>Powered by <a href="https://orleon.site/agents?utm_source=oss-widget" target="_blank" rel="noopener noreferrer">ORLEON</a></footer>
<script>
(function(){
  var greeting = {{.Agent.Greeting}};
  var handoff = {{.Handoff}};
  var base = location.pathname.replace(/\/$/, '');
  var log = document.getElementById('log'), f = document.getElementById('f'),
      q = document.getElementById('q'), b = document.getElementById('b');
  var leadBtn = document.getElementById('lead-btn'), leadPanel = document.getElementById('lead-panel'),
      lCancel = document.getElementById('l-cancel'), lSubmit = document.getElementById('l-submit'),
      lMsg = document.getElementById('lead-msg');
  var history = [];
  function add(cls, text){
    var d = document.createElement('div'); d.className = 'm ' + cls; d.textContent = text;
    log.appendChild(d); log.scrollTop = log.scrollHeight; return d;
  }
  function setLeadOpen(open){
    leadPanel.className = open ? 'open' : '';
    leadBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
    if (open) document.getElementById('l-name').focus();
  }
  leadBtn.addEventListener('click', function(){ setLeadOpen(leadPanel.className !== 'open'); });
  lCancel.addEventListener('click', function(){ setLeadOpen(false); q.focus(); });
  leadPanel.addEventListener('submit', function(e){
    e.preventDefault();
    lMsg.textContent = '';
    var payload = {
      name: document.getElementById('l-name').value.trim(),
      phone: document.getElementById('l-phone').value.trim(),
      email: document.getElementById('l-email').value.trim(),
      interest: document.getElementById('l-interest').value.trim(),
      note: document.getElementById('l-note').value.trim(),
      consent: document.getElementById('l-consent').checked,
      website: document.getElementById('l-web').value
    };
    lSubmit.disabled = true;
    fetch(base + '/lead', {
      method:'POST', headers:{'Content-Type':'application/json'},
      body: JSON.stringify(payload)
    }).then(function(r){ return r.json().then(function(d){ return {ok:r.ok, d:d}; }); })
    .then(function(res){
      if (!res.ok) {
        lMsg.textContent = (res.d && res.d.error) ? res.d.error : ('Please check your details or contact us: ' + handoff);
        return;
      }
      var msg = (res.d && res.d.message) ? res.d.message : 'Thanks — the team has your details.';
      leadPanel.reset();
      setLeadOpen(false);
      add('bot', msg);
    }).catch(function(){
      lMsg.textContent = 'Connection problem. Please try again, or contact us: ' + handoff;
    }).finally(function(){ lSubmit.disabled = false; });
  });
  add('bot', greeting);
  f.addEventListener('submit', function(e){
    e.preventDefault();
    var text = q.value.trim(); if(!text) return;
    q.value = ''; add('me', text);
    history.push({role:'user', content:text});
    if (history.length > 40) history = history.slice(-12);
    b.disabled = true; var wait = add('note', '…');
    fetch(base + '/chat', {
      method:'POST', headers:{'Content-Type':'application/json'},
      body: JSON.stringify({messages: history})
    }).then(function(r){ return r.json(); }).then(function(d){
      wait.remove();
      var reply = (d && d.reply) ? d.reply : ('Sorry, please contact us: ' + handoff);
      add('bot', reply);
      if (d && d.reply && !d.degraded) history.push({role:'assistant', content:reply});
      else history.pop();
    }).catch(function(){
      wait.remove(); history.pop();
      add('bot', 'Connection problem. Please try again, or contact us: ' + handoff);
    }).finally(function(){ b.disabled = false; q.focus(); });
  });
})();
</script>
</body>
</html>`))
