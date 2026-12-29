(function () {
  var script = document.currentScript;
  if (!script) return;
  var src = script.getAttribute("data-agent-url");
  if (!src) return;
  var label = script.getAttribute("data-label") || "Chat with us";

  var btn = document.createElement("button");
  btn.type = "button";
  btn.textContent = label;
  btn.setAttribute("aria-label", label);
  btn.style.cssText =
    "position:fixed;bottom:20px;right:20px;z-index:2147483000;background:#5b3df5;color:#fff;" +
    "border:none;border-radius:999px;padding:12px 18px;font:600 14px/1 system-ui,sans-serif;" +
    "cursor:pointer;box-shadow:0 8px 24px rgba(0,0,0,.22)";

  var frame = document.createElement("iframe");
  frame.src = src;
  frame.title = "AI Receptionist";
  frame.style.cssText =
    "position:fixed;bottom:76px;right:20px;z-index:2147483000;width:380px;max-width:calc(100vw - 32px);" +
    "height:560px;max-height:calc(100vh - 104px);border:1px solid #e4e4ee;border-radius:16px;" +
    "box-shadow:0 16px 40px rgba(0,0,0,.25);display:none;background:#fff";

  var open = false;
  btn.addEventListener("click", function () {
    open = !open;
    frame.style.display = open ? "block" : "none";
    btn.textContent = open ? "Close chat" : label;
  });

  document.body.appendChild(frame);
  document.body.appendChild(btn);
})();
