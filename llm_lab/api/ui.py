"""推理服务内置的轻量聊天 WebUI（单文件，无外部依赖）。"""

WEB_UI_HTML = r"""<!DOCTYPE html>
<html lang="zh-CN" data-theme="light">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<meta name="color-scheme" content="light dark">
<title>MiniLLM-Lab · 轻量对话</title>
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 64 64'%3E%3Crect width='64' height='64' rx='16' fill='%234f46e5'/%3E%3Ctext x='32' y='43' font-size='34' font-weight='700' text-anchor='middle' fill='white'%3EM%3C/text%3E%3C/svg%3E">
<script>
(function () {
  try {
    var saved = localStorage.getItem("minillm-theme");
    if (saved !== "dark" && saved !== "light") {
      saved = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    }
    document.documentElement.setAttribute("data-theme", saved);
  } catch (error) {}
})();
</script>
<style>
:root {
  color-scheme: light;
  --bg: #f4f5fa;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --sidebar: #fbfaf7;
  --text: #171c2b;
  --muted: #5e6a7e;
  --muted-2: #7a8598;
  --border: #e3e7f0;
  --border-strong: #cdd4e3;
  --accent: #4f46e5;
  --accent-2: #7c3aed;
  --accent-soft: #eef0ff;
  --accent-text: #ffffff;
  --danger: #dc2626;
  --danger-soft: #fef2f2;
  --ok: #16a34a;
  --warn: #d97706;
  --bubble-user: #4f46e5;
  --bubble-user-text: #ffffff;
  --bubble-ai: #ffffff;
  --code-bg: #f3f5fa;
  --track: #1e1e2e;
  --shadow: 0 10px 30px rgba(23, 28, 43, 0.08);
  --shadow-sm: 0 2px 8px rgba(23, 28, 43, 0.06);
}
html[data-theme="dark"] {
  color-scheme: dark;
  --bg: #0e1117;
  --surface: #161b24;
  --surface-2: #1b2230;
  --sidebar: #11151d;
  --text: #e9edf5;
  --muted: #aab4c5;
  --muted-2: #8590a3;
  --border: #273041;
  --border-strong: #364156;
  --accent: #818cf8;
  --accent-2: #c084fc;
  --accent-soft: #20243a;
  --accent-text: #0f1220;
  --danger: #f87171;
  --danger-soft: #2b1618;
  --ok: #4ade80;
  --warn: #fbbf24;
  --bubble-user: #4f46e5;
  --bubble-user-text: #ffffff;
  --bubble-ai: #1a202c;
  --code-bg: #0f141e;
  --track: #0a0d13;
  --shadow: 0 12px 34px rgba(0, 0, 0, 0.42);
  --shadow-sm: 0 2px 10px rgba(0, 0, 0, 0.3);
}
* { box-sizing: border-box; scrollbar-width: thin; scrollbar-color: var(--accent) var(--track); }
::-webkit-scrollbar { width: 8px; height: 8px; }
::-webkit-scrollbar-track { background: var(--track); }
::-webkit-scrollbar-thumb { background: linear-gradient(180deg, var(--accent), var(--accent-2)); border-radius: 999px; }
::-webkit-scrollbar-thumb:hover { background: linear-gradient(180deg, var(--accent-2), var(--accent)); filter: brightness(1.12); }
::-webkit-scrollbar-button { display: none; width: 0; height: 0; }
html, body { height: 100%; margin: 0; }
body {
  background: var(--bg);
  color: var(--text);
  font-family: "Noto Sans SC", "PingFang SC", "Microsoft YaHei", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  font-size: 14px;
  line-height: 1.65;
  overflow: hidden;
}
button, input, textarea, select { font: inherit; color: inherit; }
button { cursor: pointer; }
button:disabled { cursor: not-allowed; opacity: 0.5; }
.hidden { display: none !important; }
.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); border: 0; }
.app { display: grid; grid-template-columns: 310px minmax(0, 1fr); height: 100vh; min-height: 0; }

/* Sidebar */
.sidebar {
  background: var(--sidebar);
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 14px 12px 12px;
  gap: 10px;
  z-index: 30;
}
.brand { display: flex; align-items: center; gap: 10px; padding: 2px 4px 6px; }
.brand-logo {
  width: 36px; height: 36px; border-radius: 11px; flex: 0 0 auto;
  display: grid; place-items: center; color: #fff; font-weight: 800; font-size: 17px;
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  box-shadow: var(--shadow-sm);
}
.brand-text { min-width: 0; flex: 1; }
.brand-text strong { display: block; font-size: 15px; line-height: 1.25; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.brand-text span { display: block; font-size: 11px; color: var(--muted); }
.icon-btn {
  width: 34px; height: 34px; border-radius: 9px; border: 1px solid var(--border);
  background: var(--surface); display: inline-grid; place-items: center; font-size: 15px;
  transition: border-color .15s, transform .15s, background .15s;
}
.icon-btn:hover { border-color: var(--accent); transform: translateY(-1px); }
.btn {
  border: 1px solid var(--border); background: var(--surface); border-radius: 9px;
  padding: 7px 12px; font-size: 12px; font-weight: 600; display: inline-flex;
  align-items: center; justify-content: center; gap: 6px; transition: all .15s;
}
.btn:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }
.btn.primary {
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  border-color: transparent; color: #fff; box-shadow: var(--shadow-sm);
}
html[data-theme="dark"] .btn.primary { color: #0f1220; }
.btn.primary:hover:not(:disabled) { color: #fff; filter: brightness(1.06); }
html[data-theme="dark"] .btn.primary:hover:not(:disabled) { color: #0f1220; }
.btn.danger { color: var(--danger); border-color: color-mix(in srgb, var(--danger) 35%, var(--border)); }
.btn.danger:hover:not(:disabled) { background: var(--danger-soft); color: var(--danger); border-color: var(--danger); }
.new-chat-btn { width: 100%; padding: 9px 12px; font-size: 13px; }
.search-box { position: relative; }
.search-box input {
  width: 100%; padding: 8px 30px 8px 11px; border: 1px solid var(--border);
  border-radius: 9px; background: var(--surface); font-size: 12px; outline: none;
}
.search-box input:focus { border-color: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 16%, transparent); }
.search-box span { position: absolute; right: 9px; top: 50%; transform: translateY(-50%); color: var(--muted); font-size: 12px; pointer-events: none; }
.side-heading { display: flex; justify-content: space-between; align-items: center; padding: 4px 4px 0; font-size: 11px; color: var(--muted); font-weight: 600; letter-spacing: .04em; }
.conv-list { flex: 1; min-height: 0; overflow-y: auto; padding-right: 2px; display: flex; flex-direction: column; gap: 5px; }
.conv-item {
  position: relative; display: flex; align-items: stretch; gap: 4px;
  border: 1px solid transparent; border-radius: 10px; padding: 8px 8px 8px 10px;
  background: transparent; cursor: pointer; transition: background .15s, border-color .15s;
}
.conv-item:hover { background: var(--surface); border-color: var(--border); }
.conv-item.active { background: var(--accent-soft); border-color: color-mix(in srgb, var(--accent) 35%, var(--border)); }
.conv-main { flex: 1; min-width: 0; }
.conv-title { font-size: 13px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; display: flex; align-items: center; gap: 4px; }
.conv-preview { font-size: 11px; color: var(--muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; margin-top: 1px; }
.conv-meta { display: flex; justify-content: space-between; gap: 8px; margin-top: 4px; font-size: 11px; color: var(--muted-2); }
.conv-actions { display: flex; flex-direction: column; gap: 2px; opacity: 0; transition: opacity .15s; }
.conv-item:hover .conv-actions, .conv-item.active .conv-actions, .conv-item:focus-within .conv-actions { opacity: 1; }
.conv-actions button {
  border: 0; background: transparent; border-radius: 6px; width: 24px; height: 21px;
  font-size: 11px; color: var(--muted); display: grid; place-items: center; padding: 0;
}
.conv-actions button:hover { background: var(--surface-2); color: var(--accent); }
.conv-actions button[data-act="delete"]:hover { color: var(--danger); }
.empty-side { padding: 22px 10px; text-align: center; color: var(--muted); font-size: 12px; }
.side-footer { display: flex; flex-direction: column; gap: 8px; border-top: 1px solid var(--border); padding-top: 10px; }
.status-card { display: flex; align-items: center; gap: 8px; background: var(--surface); border: 1px solid var(--border); border-radius: 10px; padding: 8px 9px; }
.dot { width: 8px; height: 8px; border-radius: 50%; background: var(--muted-2); flex: 0 0 auto; }
.dot.online { background: var(--ok); box-shadow: 0 0 0 3px color-mix(in srgb, var(--ok) 18%, transparent); }
.dot.offline { background: var(--danger); box-shadow: 0 0 0 3px color-mix(in srgb, var(--danger) 18%, transparent); }
.status-info { flex: 1; min-width: 0; }
.status-info strong { display: block; font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.status-info span { display: block; font-size: 11px; color: var(--muted); }
.side-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; }
.side-actions .btn { padding: 6px 8px; font-size: 11px; }

/* Main */
.main { display: flex; flex-direction: column; min-width: 0; min-height: 0; background: var(--bg); position: relative; }
.topbar {
  display: flex; align-items: center; gap: 10px; padding: 10px 18px;
  background: color-mix(in srgb, var(--surface) 88%, transparent);
  border-bottom: 1px solid var(--border); backdrop-filter: blur(10px); z-index: 10;
}
.menu-btn { display: none; }
.title-wrap { flex: 1; min-width: 0; }
#titleInput {
  width: 100%; max-width: 560px; border: 1px solid transparent; background: transparent;
  font-size: 16px; font-weight: 700; padding: 2px 6px; border-radius: 7px; outline: none;
  text-overflow: ellipsis;
}
#titleInput:hover { border-color: var(--border); background: var(--surface); }
#titleInput:focus { border-color: var(--accent); background: var(--surface); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent); }
.meta-row { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; padding: 1px 7px 0; font-size: 11px; color: var(--muted); }
.usage-row { display: flex; flex-wrap: wrap; gap: 6px; font-size: 11px; }
.usage-chip { background: var(--surface); border: 1px solid var(--border); border-radius: 999px; padding: 1px 8px; color: var(--muted); }
.usage-chip strong { color: var(--text); font-weight: 700; }
.top-actions { display: flex; align-items: center; gap: 6px; }

.chat-scroll { flex: 1; min-height: 0; overflow-y: auto; padding: 22px 20px 12px; scroll-behavior: smooth; }
.messages { max-width: 940px; margin: 0 auto; display: flex; flex-direction: column; gap: 18px; }
.welcome { margin: 7vh auto 0; max-width: 720px; text-align: center; }
.welcome-badge {
  width: 62px; height: 62px; margin: 0 auto 14px; border-radius: 19px; display: grid; place-items: center;
  font-size: 27px; color: #fff; background: linear-gradient(135deg, var(--accent), var(--accent-2)); box-shadow: var(--shadow);
}
.welcome h1 { margin: 0 0 6px; font-size: 24px; letter-spacing: -0.02em; }
.welcome p { margin: 0 auto 22px; color: var(--muted); font-size: 13px; max-width: 560px; }
.suggestions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; text-align: left; }
.suggestion {
  border: 1px solid var(--border); background: var(--surface); border-radius: 12px; padding: 11px 13px;
  text-align: left; font-size: 12px; line-height: 1.5; transition: all .15s; box-shadow: var(--shadow-sm);
}
.suggestion:hover { border-color: var(--accent); transform: translateY(-1px); }
.suggestion strong { display: block; font-size: 12px; margin-bottom: 2px; }
.suggestion span { color: var(--muted); font-size: 11px; }

.msg { display: flex; gap: 11px; align-items: flex-start; }
.msg.user { flex-direction: row-reverse; }
.avatar {
  width: 32px; height: 32px; border-radius: 10px; flex: 0 0 auto; display: grid; place-items: center;
  font-size: 12px; font-weight: 700; margin-top: 2px;
}
.msg.user .avatar { background: linear-gradient(135deg, var(--accent), var(--accent-2)); color: #fff; }
.msg.assistant .avatar { background: var(--surface-2); border: 1px solid var(--border); color: var(--accent); }
.msg-body { min-width: 0; max-width: min(86%, 780px); display: flex; flex-direction: column; gap: 4px; }
.msg.user .msg-body { align-items: flex-end; }
.msg-head { display: flex; align-items: center; flex-wrap: wrap; gap: 7px; font-size: 11px; color: var(--muted); padding: 0 3px; }
.msg.user .msg-head { flex-direction: row-reverse; }
.msg-head strong { color: var(--text); font-size: 12px; }
.token-pill { border: 1px solid var(--border); background: var(--surface); border-radius: 999px; padding: 1px 7px; font-size: 11px; color: var(--muted); white-space: nowrap; }
.token-pill.muted { opacity: 0.85; }
.finish-label { color: var(--muted-2); font-size: 11px; }
.msg-content {
  border-radius: 14px; padding: 10px 14px; font-size: 14px; line-height: 1.7;
  word-break: break-word; overflow-wrap: anywhere; white-space: normal;
}
.msg.user .msg-content { background: var(--bubble-user); color: var(--bubble-user-text); border-top-right-radius: 4px; white-space: pre-wrap; }
.msg.assistant .msg-content { background: var(--bubble-ai); border: 1px solid var(--border); border-top-left-radius: 4px; box-shadow: var(--shadow-sm); }
.msg.assistant.streaming .msg-content { white-space: pre-wrap; }
.msg-content p { margin: 0 0 8px; }
.msg-content p:last-child { margin-bottom: 0; }
.msg-content h2, .msg-content h3, .msg-content h4, .msg-content h5 { margin: 12px 0 6px; font-size: 15px; }
.msg-content ul, .msg-content ol { margin: 6px 0; padding-left: 22px; }
.msg-content blockquote { margin: 8px 0; padding: 5px 11px; border-left: 3px solid var(--accent); background: var(--surface-2); border-radius: 0 7px 7px 0; color: var(--muted); }
.msg-content hr { border: 0; border-top: 1px solid var(--border); margin: 10px 0; }
.msg-content code { background: var(--code-bg); border: 1px solid var(--border); border-radius: 5px; padding: 1px 5px; font-family: "Cascadia Code", "JetBrains Mono", Consolas, monospace; font-size: 12px; }
.msg.user .msg-content code { background: rgba(255,255,255,0.2); border-color: transparent; }
.code-block { margin: 9px 0; border: 1px solid var(--border); border-radius: 10px; overflow: hidden; background: var(--code-bg); }
.code-head { display: flex; justify-content: space-between; align-items: center; padding: 5px 9px; background: var(--surface-2); border-bottom: 1px solid var(--border); font-size: 11px; color: var(--muted); }
.code-copy { border: 1px solid var(--border); background: var(--surface); border-radius: 6px; padding: 2px 7px; font-size: 11px; color: var(--muted); }
.code-copy:hover { color: var(--accent); border-color: var(--accent); }
.code-block pre { margin: 0; padding: 10px 12px; overflow-x: auto; }
.code-block pre code { background: transparent; border: 0; padding: 0; font-size: 12px; line-height: 1.6; }
.stream-cursor { display: inline-block; margin-left: 1px; color: var(--accent); animation: blink 1s steps(2, start) infinite; }
@keyframes blink { to { visibility: hidden; } }
.msg.error .msg-content { border-color: color-mix(in srgb, var(--danger) 45%, var(--border)); }
.msg-error { color: var(--danger); font-size: 12px; margin-top: 6px; }
.msg-note { color: var(--muted); font-size: 12px; }
.msg-actions { display: flex; flex-wrap: wrap; gap: 4px; padding: 0 3px; opacity: 0; transition: opacity .15s; }
.msg:hover .msg-actions, .msg:focus-within .msg-actions { opacity: 1; }
.msg-actions button { border: 1px solid transparent; background: transparent; color: var(--muted); border-radius: 6px; padding: 2px 7px; font-size: 11px; }
.msg-actions button:hover { background: var(--surface); border-color: var(--border); color: var(--accent); }
.msg-actions button[data-msg-act="delete"]:hover { color: var(--danger); }
.edit-box { min-width: min(620px, 72vw); }
.edit-textarea { width: 100%; min-height: 92px; resize: vertical; border: 1px solid var(--border-strong); border-radius: 9px; padding: 9px 10px; background: var(--surface); font-size: 13px; outline: none; }
.edit-textarea:focus { border-color: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent); }
.edit-actions { display: flex; justify-content: flex-end; gap: 6px; margin-top: 6px; }

.error-bar { max-width: 940px; margin: 0 auto 8px; width: calc(100% - 40px); display: flex; align-items: center; gap: 10px; justify-content: space-between; background: var(--danger-soft); border: 1px solid color-mix(in srgb, var(--danger) 35%, var(--border)); color: var(--danger); border-radius: 10px; padding: 8px 12px; font-size: 12px; }
.error-bar button { border: 0; background: transparent; color: var(--danger); font-size: 11px; }

.composer-wrap { padding: 8px 20px 12px; background: linear-gradient(180deg, transparent, color-mix(in srgb, var(--bg) 92%, transparent) 26%); }
.composer { max-width: 940px; margin: 0 auto; background: var(--surface); border: 1px solid var(--border-strong); border-radius: 15px; box-shadow: var(--shadow); padding: 8px 10px 7px; }
.composer:focus-within { border-color: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 13%, transparent), var(--shadow); }
#promptInput { width: 100%; border: 0; outline: none; resize: none; background: transparent; font-size: 14px; line-height: 1.6; max-height: 190px; min-height: 26px; padding: 4px 4px 2px; }
.composer-bar { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding-top: 4px; }
.composer-hint { font-size: 11px; color: var(--muted-2); }
.composer-buttons { display: flex; gap: 6px; align-items: center; }
.composer-buttons .btn { padding: 6px 12px; font-size: 12px; }
.composer-foot { max-width: 940px; margin: 6px auto 0; text-align: center; font-size: 11px; color: var(--muted-2); }

.settings-panel { max-width: 940px; margin: 0 auto 8px; background: var(--surface); border: 1px solid var(--border); border-radius: 13px; box-shadow: var(--shadow-sm); padding: 12px 14px; }
.settings-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px 14px; align-items: end; }
.settings-field { display: flex; flex-direction: column; gap: 4px; font-size: 11px; color: var(--muted); min-width: 0; }
.settings-field.wide { grid-column: 1 / -1; }
.settings-field input[type="number"], .settings-field textarea {
  width: 100%; border: 1px solid var(--border); border-radius: 8px; padding: 6px 8px; background: var(--surface-2); font-size: 12px; outline: none;
}
.settings-field textarea { resize: vertical; min-height: 58px; }
.settings-field input:focus, .settings-field textarea:focus { border-color: var(--accent); }
.settings-field .range-row { display: flex; align-items: center; gap: 6px; }
.settings-field input[type="range"] { width: 100%; accent-color: var(--accent); }
.range-val { font-size: 11px; color: var(--text); min-width: 30px; text-align: right; }
.settings-foot { display: flex; justify-content: space-between; align-items: center; gap: 10px; margin-top: 10px; }
.settings-note { font-size: 11px; color: var(--muted); }

/* Modal / toast / overlay */
.modal { position: fixed; inset: 0; z-index: 80; background: rgba(6, 9, 16, 0.58); display: grid; place-items: center; padding: 20px; }
.modal-card { width: min(430px, 100%); background: var(--surface); border: 1px solid var(--border); border-radius: 15px; box-shadow: var(--shadow); padding: 18px 18px 15px; }
.modal-card h2 { margin: 0 0 7px; font-size: 16px; }
.modal-card p { margin: 0 0 16px; font-size: 13px; color: var(--muted); white-space: pre-wrap; }
.modal-actions { display: flex; justify-content: flex-end; gap: 8px; }
.toast {
  position: fixed; left: 50%; bottom: 26px; transform: translate(-50%, 16px); z-index: 100;
  background: var(--text); color: var(--bg); border-radius: 999px; padding: 7px 15px; font-size: 12px;
  opacity: 0; pointer-events: none; transition: opacity .18s, transform .18s; max-width: min(90vw, 480px);
  box-shadow: var(--shadow);
}
.toast.show { opacity: 1; transform: translate(-50%, 0); }
.sidebar-overlay { display: none; }

@media (max-width: 980px) {
  .settings-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 820px) {
  .app { grid-template-columns: minmax(0, 1fr); }
  .sidebar { position: fixed; left: 0; top: 0; bottom: 0; width: min(310px, 86vw); transform: translateX(-105%); transition: transform .22s ease; box-shadow: var(--shadow); }
  .app.sidebar-open .sidebar { transform: translateX(0); }
  .sidebar-overlay { display: block; position: fixed; inset: 0; background: rgba(6, 9, 16, 0.5); z-index: 25; opacity: 0; pointer-events: none; transition: opacity .2s; }
  .app.sidebar-open .sidebar-overlay { opacity: 1; pointer-events: auto; }
  .menu-btn { display: inline-grid; }
  .chat-scroll { padding: 16px 12px 8px; }
  .composer-wrap { padding: 6px 12px 9px; }
  .msg-body { max-width: 90%; }
  .suggestions { grid-template-columns: 1fr; }
  .topbar { padding: 8px 12px; }
  .meta-row { display: none; }
  .top-actions .btn-text { display: none; }
}
@media (max-width: 560px) {
  .msg-body { max-width: 94%; }
  .avatar { width: 28px; height: 28px; font-size: 11px; }
  .welcome { margin-top: 3vh; }
  .welcome h1 { font-size: 20px; }
  .settings-grid { grid-template-columns: 1fr; }
}
</style>
</head>
<body>
<div class="app" id="app">
  <aside class="sidebar" id="sidebar" aria-label="会话列表">
    <div class="brand">
      <div class="brand-logo">M</div>
      <div class="brand-text"><strong>MiniLLM-Lab</strong><span>轻量对话 · 本地记录</span></div>
      <button class="icon-btn" id="themeBtn" type="button" title="切换白天/夜晚" aria-label="切换白天/夜晚">🌙</button>
    </div>
    <button class="btn primary new-chat-btn" id="newChatBtn" type="button">＋ 新建对话</button>
    <div class="search-box">
      <input id="searchInput" type="search" placeholder="搜索会话标题或内容…" aria-label="搜索会话">
      <span>⌕</span>
    </div>
    <div class="side-heading"><span>会话记录</span><span id="convCount">0</span></div>
    <div class="conv-list" id="convList"></div>
    <div class="side-footer">
      <div class="status-card">
        <span class="dot" id="healthDot"></span>
        <div class="status-info"><strong id="modelName">MiniLLM-Lab</strong><span id="healthText">连接中…</span></div>
        <button class="icon-btn" id="refreshHealth" type="button" title="刷新服务状态" aria-label="刷新服务状态">↻</button>
      </div>
      <div class="side-actions">
        <button class="btn" id="exportAllBtn" type="button">导出全部</button>
        <button class="btn danger" id="clearAllBtn" type="button">清空记录</button>
      </div>
    </div>
  </aside>
  <div class="sidebar-overlay" id="sidebarOverlay"></div>

  <main class="main">
    <header class="topbar">
      <button class="icon-btn menu-btn" id="menuBtn" type="button" aria-label="打开会话列表">☰</button>
      <div class="title-wrap">
        <input id="titleInput" type="text" maxlength="80" value="新对话" aria-label="会话标题" title="点击修改会话标题">
        <div class="meta-row">
          <span id="convMeta">创建于 — · 更新于 —</span>
          <span class="usage-row" id="convUsage"></span>
        </div>
      </div>
      <div class="top-actions">
        <button class="icon-btn" id="renameBtn" type="button" title="重命名会话" aria-label="重命名会话">✎</button>
        <button class="icon-btn" id="exportBtn" type="button" title="导出当前会话" aria-label="导出当前会话">⤓</button>
        <button class="icon-btn" id="deleteBtn" type="button" title="删除当前会话" aria-label="删除当前会话">🗑</button>
        <button class="icon-btn" id="settingsBtn" type="button" title="模型参数与系统提示词" aria-label="模型参数与系统提示词">⚙</button>
      </div>
    </header>

    <div class="chat-scroll" id="scrollArea">
      <div class="messages" id="messages"></div>
    </div>

    <div class="error-bar hidden" id="errorBar" role="alert">
      <span id="errorText"></span>
      <button type="button" id="errorClose">关闭</button>
    </div>

    <footer class="composer-wrap">
      <div class="settings-panel hidden" id="settingsPanel">
        <div class="settings-grid">
          <label class="settings-field wide">系统提示词（System Prompt）
            <textarea id="systemPrompt" rows="2" placeholder="例如：你是一个简洁、准确的中文助手。"></textarea>
          </label>
          <label class="settings-field">温度 temperature
            <span class="range-row"><input id="temperature" type="range" min="0" max="2" step="0.1"><span class="range-val" id="temperatureVal">0.7</span></span>
          </label>
          <label class="settings-field">核采样 top_p
            <span class="range-row"><input id="topP" type="range" min="0.05" max="1" step="0.05"><span class="range-val" id="topPVal">0.90</span></span>
          </label>
          <label class="settings-field">最大生成 token 数 max_tokens
            <input id="maxTokens" type="number" min="1" max="8192" step="1">
          </label>
          <label class="settings-field">随机种子 seed（留空则随机）
            <input id="seed" type="number" step="1" placeholder="可选">
          </label>
        </div>
        <div class="settings-foot">
          <span class="settings-note">参数保存在本机浏览器；流式响应会附带本次输入的 prompt 与输出 completion token 用量。</span>
          <button class="btn" id="resetSettingsBtn" type="button">恢复默认</button>
        </div>
      </div>

      <form class="composer" id="composer" autocomplete="off">
        <textarea id="promptInput" rows="1" placeholder="输入消息，Enter 发送，Shift+Enter 换行" aria-label="输入消息"></textarea>
        <div class="composer-bar">
          <span class="composer-hint" id="charHint">会话与消息仅保存在当前浏览器</span>
          <div class="composer-buttons">
            <button class="btn danger hidden" id="stopBtn" type="button">■ 停止生成</button>
            <button class="btn primary" id="sendBtn" type="submit">发送 ➤</button>
          </div>
        </div>
      </form>
      <div class="composer-foot">OpenAI 兼容接口：POST /v1/chat/completions · 支持流式输出与 token 统计</div>
    </footer>
  </main>
</div>

<div class="modal hidden" id="modal" role="dialog" aria-modal="true" aria-labelledby="modalTitle">
  <div class="modal-card">
    <h2 id="modalTitle">确认操作</h2>
    <p id="modalMessage"></p>
    <div class="modal-actions">
      <button class="btn" id="modalCancel" type="button">取消</button>
      <button class="btn danger" id="modalConfirm" type="button">确认</button>
    </div>
  </div>
</div>
<div class="toast" id="toast" role="status" aria-live="polite"></div>
<noscript><div style="padding:24px;text-align:center">此聊天界面需要启用 JavaScript。</div></noscript>

<script>
(function () {
  "use strict";

  var STORAGE_KEY = "minillm.chat.v1";
  var THEME_KEY = "minillm-theme";
  var DEFAULT_SETTINGS = {
    systemPrompt: "你是一个乐于助人的 AI 助手。",
    temperature: 0.7,
    topP: 0.9,
    maxTokens: 128,
    seed: ""
  };
  var SUGGESTIONS = [
    { title: "解释 Transformer", prompt: "用三句话解释 Transformer 的核心思想。" },
    { title: "写一个 Python 函数", prompt: "请写一个 Python 快速排序函数，并说明时间复杂度。" },
    { title: "学习计划", prompt: "帮我制定一个两周的大模型基础学习计划。" },
    { title: "概念比喻", prompt: "用生活中的比喻解释注意力机制。" }
  ];

  function $(id) { return document.getElementById(id); }

  var state = loadState();
  var stream = null;
  var editingMessageId = null;
  var titleBeforeEdit = "";
  var modalAction = null;
  var toastTimer = null;
  var forceScrollBottom = true;
  var health = { online: null, model: "MiniLLM-Lab", version: "", maxConcurrency: 1 };

  function uid() {
    if (window.crypto && typeof window.crypto.randomUUID === "function") {
      return window.crypto.randomUUID();
    }
    return Date.now().toString(36) + "-" + Math.random().toString(36).slice(2, 10);
  }

  function escapeHtml(value) {
    return String(value == null ? "" : value).replace(/[&<>"']/g, function (ch) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[ch];
    });
  }

  function clampNumber(value, min, max, fallback) {
    var num = Number(value);
    if (!Number.isFinite(num)) return fallback;
    return Math.min(max, Math.max(min, num));
  }

  function createConversation() {
    var now = Date.now();
    return {
      id: uid(),
      title: "新对话",
      createdAt: now,
      updatedAt: now,
      pinned: false,
      messages: []
    };
  }

  function normalizeTokens(tokens) {
    if (!tokens || typeof tokens !== "object") return null;
    var prompt = Math.max(0, Math.round(Number(tokens.prompt_tokens) || 0));
    var completion = Math.max(0, Math.round(Number(tokens.completion_tokens) || 0));
    var total = Math.max(0, Math.round(Number(tokens.total_tokens) || (prompt + completion)));
    return { prompt_tokens: prompt, completion_tokens: completion, total_tokens: total };
  }

  function normalizeConversation(raw) {
    if (!raw || typeof raw !== "object") return null;
    var now = Date.now();
    var messages = Array.isArray(raw.messages) ? raw.messages.filter(function (m) {
      return m && typeof m === "object" && (m.role === "user" || m.role === "assistant");
    }).map(function (m) {
      var message = {
        id: typeof m.id === "string" ? m.id : uid(),
        role: m.role,
        content: typeof m.content === "string" ? m.content : "",
        createdAt: Number(m.createdAt) || now,
        tokens: normalizeTokens(m.tokens),
        elapsedMs: Number.isFinite(Number(m.elapsedMs)) ? Number(m.elapsedMs) : null,
        finishReason: typeof m.finishReason === "string" ? m.finishReason : null,
        error: typeof m.error === "string" ? m.error : null
      };
      return message;
    }) : [];
    return {
      id: typeof raw.id === "string" ? raw.id : uid(),
      title: typeof raw.title === "string" && raw.title.trim() ? raw.title.slice(0, 80) : "新对话",
      createdAt: Number(raw.createdAt) || now,
      updatedAt: Number(raw.updatedAt) || Number(raw.createdAt) || now,
      pinned: Boolean(raw.pinned),
      messages: messages
    };
  }

  function loadState() {
    var parsed = null;
    try {
      parsed = JSON.parse(localStorage.getItem(STORAGE_KEY) || "null");
    } catch (error) {
      parsed = null;
    }
    var settings = Object.assign({}, DEFAULT_SETTINGS);
    if (parsed && parsed.settings && typeof parsed.settings === "object") {
      settings.systemPrompt = typeof parsed.settings.systemPrompt === "string"
        ? parsed.settings.systemPrompt : DEFAULT_SETTINGS.systemPrompt;
      settings.temperature = clampNumber(parsed.settings.temperature, 0, 2, DEFAULT_SETTINGS.temperature);
      settings.topP = clampNumber(parsed.settings.topP, 0.05, 1, DEFAULT_SETTINGS.topP);
      settings.maxTokens = Math.round(clampNumber(parsed.settings.maxTokens, 1, 8192, DEFAULT_SETTINGS.maxTokens));
      settings.seed = parsed.settings.seed == null ? "" : String(parsed.settings.seed);
    }
    var conversations = [];
    if (parsed && Array.isArray(parsed.conversations)) {
      conversations = parsed.conversations.map(normalizeConversation).filter(Boolean);
    }
    if (!conversations.length) conversations.push(createConversation());
    var activeId = parsed && typeof parsed.activeId === "string" ? parsed.activeId : null;
    if (!conversations.some(function (c) { return c.id === activeId; })) {
      activeId = sortConversations(conversations)[0].id;
    }
    return { conversations: conversations, activeId: activeId, settings: settings };
  }

  function saveState() {
    try {
      var snapshot = {
        version: 1,
        activeId: state.activeId,
        settings: state.settings,
        conversations: state.conversations.map(function (c) {
          return {
            id: c.id,
            title: c.title,
            createdAt: c.createdAt,
            updatedAt: c.updatedAt,
            pinned: c.pinned,
            messages: c.messages.map(function (m) {
              return {
                id: m.id,
                role: m.role,
                content: m.content,
                createdAt: m.createdAt,
                tokens: m.tokens || null,
                elapsedMs: m.elapsedMs == null ? null : m.elapsedMs,
                finishReason: m.finishReason || null,
                error: m.error || null
              };
            })
          };
        })
      };
      localStorage.setItem(STORAGE_KEY, JSON.stringify(snapshot));
    } catch (error) {
      showToast("浏览器存储不可用，记录可能无法保存", "warn");
    }
  }

  function activeConversation() {
    var found = state.conversations.find(function (c) { return c.id === state.activeId; });
    if (!found) {
      found = state.conversations[0];
      state.activeId = found.id;
    }
    return found;
  }

  function sortConversations(list) {
    return (list || state.conversations).slice().sort(function (a, b) {
      if (Boolean(a.pinned) !== Boolean(b.pinned)) return a.pinned ? -1 : 1;
      return b.updatedAt - a.updatedAt;
    });
  }

  function conversationUsage(conv) {
    var totals = { prompt: 0, completion: 0, total: 0, turns: 0 };
    conv.messages.forEach(function (m) {
      if (m.role === "assistant" && m.tokens) {
        totals.prompt += m.tokens.prompt_tokens;
        totals.completion += m.tokens.completion_tokens;
        totals.total += m.tokens.total_tokens;
        totals.turns += 1;
      }
    });
    return totals;
  }

  function pad2(value) { return String(value).padStart(2, "0"); }

  function formatFull(ts) {
    var d = new Date(Number(ts) || Date.now());
    return d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate()) +
      " " + pad2(d.getHours()) + ":" + pad2(d.getMinutes());
  }

  function formatShort(ts) {
    var d = new Date(Number(ts) || Date.now());
    var now = new Date();
    var sameDay = d.getFullYear() === now.getFullYear() && d.getMonth() === now.getMonth() && d.getDate() === now.getDate();
    if (sameDay) return pad2(d.getHours()) + ":" + pad2(d.getMinutes());
    return pad2(d.getMonth() + 1) + "-" + pad2(d.getDate()) + " " + pad2(d.getHours()) + ":" + pad2(d.getMinutes());
  }

  function formatDuration(ms) {
    var value = Number(ms) || 0;
    if (value < 1000) return Math.max(0, Math.round(value)) + " ms";
    return (value / 1000).toFixed(1) + " s";
  }

  function finishLabel(reason) {
    if (reason === "stop") return "正常结束";
    if (reason === "length") return "达到 token 上限";
    if (reason === "stopped") return "已手动停止";
    if (reason === "error") return "生成失败";
    return reason ? String(reason) : "";
  }

  function truncatePreview(text, max) {
    var clean = String(text || "").replace(/\s+/g, " ").trim();
    return clean.length > max ? clean.slice(0, max) + "…" : clean;
  }

  function autoTitle(text) {
    var clean = String(text || "").replace(/\s+/g, " ").trim();
    return clean ? clean.slice(0, 28) : "新对话";
  }

  // ---------- Markdown rendering (safe, lightweight) ----------
  function renderCodeBlock(block) {
    var lang = escapeHtml(block.lang || "text");
    return '<div class="code-block"><div class="code-head"><span>' + lang +
      '</span><button type="button" class="code-copy">复制</button></div><pre><code>' +
      escapeHtml(block.code) + "</code></pre></div>";
  }

  function renderInline(raw) {
    var codes = [];
    var text = escapeHtml(raw);
    text = text.replace(/`([^`\n]+)`/g, function (match, code) {
      codes.push(code);
      return "\u0001IC" + (codes.length - 1) + "\u0001";
    });
    text = text.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, function (match, label, url) {
      return '<a href="' + url + '" target="_blank" rel="noopener noreferrer">' + label + "</a>";
    });
    text = text.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
    text = text.replace(/(^|[^*])\*([^*\n]+)\*/g, "$1<em>$2</em>");
    text = text.replace(/~~([^~]+)~~/g, "<del>$1</del>");
    text = text.replace(/\u0001IC(\d+)\u0001/g, function (match, index) {
      return "<code>" + codes[Number(index)] + "</code>";
    });
    return text;
  }

  function renderMarkdown(source) {
    var blocks = [];
    var text = String(source == null ? "" : source).replace(/\r\n?/g, "\n");
    text = text.replace(/```([^\n`]*)\n([\s\S]*?)```/g, function (match, lang, code) {
      blocks.push({ lang: String(lang || "").trim(), code: code.replace(/\n$/, "") });
      return "\u0000BLOCK" + (blocks.length - 1) + "\u0000";
    });
    var lines = text.split("\n");
    var out = [];
    var paragraph = [];
    var listType = null;

    function flushParagraph() {
      if (!paragraph.length) return;
      out.push("<p>" + paragraph.map(renderInline).join("<br>") + "</p>");
      paragraph = [];
    }
    function closeList() {
      if (!listType) return;
      out.push("</" + listType + ">");
      listType = null;
    }

    lines.forEach(function (line) {
      var trimmed = line.trim();
      var blockMatch = trimmed.match(/^\u0000BLOCK(\d+)\u0000$/);
      if (blockMatch) {
        flushParagraph();
        closeList();
        var block = blocks[Number(blockMatch[1])];
        if (block) out.push(renderCodeBlock(block));
        return;
      }
      if (!trimmed) {
        flushParagraph();
        closeList();
        return;
      }
      var heading = trimmed.match(/^(#{1,4})\s+(.+)$/);
      if (heading) {
        flushParagraph();
        closeList();
        var level = Math.min(5, heading[1].length + 1);
        out.push("<h" + level + ">" + renderInline(heading[2]) + "</h" + level + ">");
        return;
      }
      if (/^(-{3,}|\*{3,}|_{3,})$/.test(trimmed)) {
        flushParagraph();
        closeList();
        out.push("<hr>");
        return;
      }
      var quote = trimmed.match(/^>\s?(.*)$/);
      if (quote) {
        flushParagraph();
        closeList();
        out.push("<blockquote>" + renderInline(quote[1]) + "</blockquote>");
        return;
      }
      var ul = trimmed.match(/^[-*+]\s+(.+)$/);
      if (ul) {
        flushParagraph();
        if (listType !== "ul") {
          closeList();
          out.push("<ul>");
          listType = "ul";
        }
        out.push("<li>" + renderInline(ul[1]) + "</li>");
        return;
      }
      var ol = trimmed.match(/^\d+[.)]\s+(.+)$/);
      if (ol) {
        flushParagraph();
        if (listType !== "ol") {
          closeList();
          out.push("<ol>");
          listType = "ol";
        }
        out.push("<li>" + renderInline(ol[1]) + "</li>");
        return;
      }
      closeList();
      paragraph.push(trimmed);
    });
    flushParagraph();
    closeList();
    var html = out.join("");
    return html.replace(/\u0000BLOCK(\d+)\u0000/g, function (match, index) {
      var block = blocks[Number(index)];
      return block ? renderCodeBlock(block) : "";
    });
  }

  // ---------- Rendering ----------
  function renderSidebar() {
    var query = $("searchInput").value.trim().toLowerCase();
    var items = sortConversations().filter(function (conv) {
      if (!query) return true;
      if ((conv.title || "").toLowerCase().includes(query)) return true;
      return conv.messages.some(function (m) { return (m.content || "").toLowerCase().includes(query); });
    });
    $("convCount").textContent = String(state.conversations.length);
    if (!items.length) {
      $("convList").innerHTML = '<div class="empty-side">' + (query ? "没有匹配的会话" : "还没有会话，点击上方新建") + "</div>";
      return;
    }
    $("convList").innerHTML = items.map(function (conv) {
      var last = conv.messages[conv.messages.length - 1];
      var preview = last ? truncatePreview(last.content || (last.error ? "生成失败" : "…"), 48) : "还没有消息";
      var usage = conversationUsage(conv);
      return '<div class="conv-item' + (conv.id === state.activeId ? " active" : "") + '" data-id="' + conv.id + '" role="button" tabindex="0">' +
        '<div class="conv-main">' +
          '<div class="conv-title">' + (conv.pinned ? "📌 " : "") + escapeHtml(conv.title || "新对话") + "</div>" +
          '<div class="conv-preview">' + escapeHtml(preview) + "</div>" +
          '<div class="conv-meta"><span>' + formatShort(conv.updatedAt) + '</span><span>Σ ' + usage.total + ' tokens</span></div>' +
        "</div>" +
        '<div class="conv-actions">' +
          '<button type="button" data-act="pin" title="' + (conv.pinned ? "取消置顶" : "置顶") + '">' + (conv.pinned ? "✓" : "↑") + "</button>" +
          '<button type="button" data-act="rename" title="重命名">✎</button>' +
          '<button type="button" data-act="delete" title="删除">✕</button>' +
        "</div>" +
      "</div>";
    }).join("");
  }

  function renderHeader() {
    var conv = activeConversation();
    $("titleInput").value = conv.title || "新对话";
    var usage = conversationUsage(conv);
    $("convMeta").textContent = "创建于 " + formatFull(conv.createdAt) + " · 更新于 " + formatFull(conv.updatedAt) + " · " + conv.messages.length + " 条消息";
    $("convUsage").innerHTML =
      '<span class="usage-chip">输入 <strong>' + usage.prompt + "</strong></span>" +
      '<span class="usage-chip">输出 <strong>' + usage.completion + "</strong></span>" +
      '<span class="usage-chip">合计 <strong>' + usage.total + " tokens</strong></span>";
  }

  function welcomeHtml() {
    var cards = SUGGESTIONS.map(function (item) {
      return '<button type="button" class="suggestion" data-suggestion="' + escapeHtml(item.prompt) + '">' +
        "<strong>" + escapeHtml(item.title) + "</strong><span>" + escapeHtml(item.prompt) + "</span></button>";
    }).join("");
    return '<section class="welcome">' +
      '<div class="welcome-badge">✦</div>' +
      "<h1>有什么可以帮你？</h1>" +
      "<p>这是推理服务内置的轻量聊天窗口。会话、参数与 token 用量都保存在当前浏览器，可直接开始对话。</p>" +
      '<div class="suggestions">' + cards + "</div>" +
    "</section>";
  }

  function messageHtml(message, index, conv) {
    var isUser = message.role === "user";
    var isStreaming = Boolean(stream && stream.messageId === message.id);
    var isLastAssistant = !isUser && index === conv.messages.length - 1;
    var isEditing = !isUser ? false : message.id === editingMessageId;
    var roleLabel = isUser ? "你" : "助手";
    var avatar = isUser ? "你" : "AI";
    var meta = [];
    if (message.tokens) {
      meta.push('<span class="token-pill" title="本次请求输入 / 输出 / 合计 token">↑ ' +
        message.tokens.prompt_tokens + " ↓ " + message.tokens.completion_tokens +
        " · Σ " + message.tokens.total_tokens + " tokens</span>");
    } else if (isStreaming) {
      meta.push('<span class="token-pill muted">生成中…</span>');
    } else if (!isUser) {
      meta.push('<span class="token-pill muted">未统计 tokens</span>');
    }
    if (!isUser && message.elapsedMs != null && !isStreaming) {
      meta.push('<span class="finish-label">' + formatDuration(message.elapsedMs) + "</span>");
    }
    if (!isUser && message.finishReason && !isStreaming) {
      meta.push('<span class="finish-label">' + escapeHtml(finishLabel(message.finishReason)) + "</span>");
    }

    var contentHtml;
    if (isEditing && isUser) {
      contentHtml = '<div class="edit-box"><textarea class="edit-textarea" data-edit-input>' +
        escapeHtml(message.content) + '</textarea><div class="edit-actions">' +
        '<button type="button" class="btn" data-msg-act="edit-cancel">取消</button>' +
        '<button type="button" class="btn primary" data-msg-act="edit-save">保存并重新生成</button></div></div>';
    } else if (isUser) {
      contentHtml = '<div class="msg-content">' + escapeHtml(message.content) + "</div>";
    } else if (isStreaming) {
      contentHtml = '<div class="msg-content">' + escapeHtml(message.content) +
        '<span class="stream-cursor">▍</span></div>';
    } else {
      var body = message.content ? renderMarkdown(message.content) : "";
      if (message.error) {
        body += '<div class="msg-error">⚠ ' + escapeHtml(message.error) + "</div>";
      } else if (message.finishReason === "stopped" && !message.content) {
        body = '<div class="msg-note">已停止生成，可点击下方“重新生成”。</div>';
      } else if (!body) {
        body = '<div class="msg-note">没有生成内容</div>';
      }
      contentHtml = '<div class="msg-content">' + body + "</div>";
    }

    var actions = [];
    if (!isEditing) {
      actions.push('<button type="button" data-msg-act="copy">复制</button>');
      if (isUser) actions.push('<button type="button" data-msg-act="edit">编辑</button>');
      if (isLastAssistant && !isStreaming) actions.push('<button type="button" data-msg-act="regenerate">重新生成</button>');
      if (!isStreaming) actions.push('<button type="button" data-msg-act="delete">删除</button>');
    }

    return '<article class="msg ' + message.role + (isStreaming ? " streaming" : "") +
      (message.error ? " error" : "") + '" data-msg-id="' + message.id + '" data-role="' + message.role + '">' +
      '<div class="avatar">' + avatar + "</div>" +
      '<div class="msg-body">' +
        '<div class="msg-head"><strong>' + roleLabel + "</strong><time>" + formatFull(message.createdAt) + "</time>" + meta.join("") + "</div>" +
        contentHtml +
        (actions.length ? '<div class="msg-actions">' + actions.join("") + "</div>" : "") +
      "</div>" +
    "</article>";
  }

  function nearBottom() {
    var area = $("scrollArea");
    return area.scrollHeight - area.scrollTop - area.clientHeight < 140;
  }

  function scrollToBottom(force) {
    var area = $("scrollArea");
    if (force || nearBottom()) {
      area.scrollTop = area.scrollHeight;
    }
  }

  function renderMessages() {
    var conv = activeConversation();
    var area = $("scrollArea");
    var stick = nearBottom();
    if (!conv.messages.length) {
      $("messages").innerHTML = welcomeHtml();
      area.scrollTop = 0;
      forceScrollBottom = false;
      return;
    }
    $("messages").innerHTML = conv.messages.map(function (message, index) {
      return messageHtml(message, index, conv);
    }).join("");
    if (stick || forceScrollBottom) scrollToBottom(true);
    forceScrollBottom = false;
    if (editingMessageId) {
      var input = document.querySelector("[data-edit-input]");
      if (input) {
        input.focus();
        input.setSelectionRange(input.value.length, input.value.length);
      }
    }
  }

  function renderAll() {
    renderSidebar();
    renderHeader();
    renderMessages();
    renderSettingsValues();
  }

  function renderSettingsValues() {
    var s = state.settings;
    $("systemPrompt").value = s.systemPrompt;
    $("temperature").value = String(s.temperature);
    $("temperatureVal").textContent = Number(s.temperature).toFixed(1);
    $("topP").value = String(s.topP);
    $("topPVal").textContent = Number(s.topP).toFixed(2);
    $("maxTokens").value = String(s.maxTokens);
    $("seed").value = s.seed == null ? "" : String(s.seed);
  }

  function renderHealth() {
    $("healthDot").className = "dot " + (health.online === true ? "online" : health.online === false ? "offline" : "");
    $("modelName").textContent = health.model || "MiniLLM-Lab";
    $("healthText").textContent = health.online === true
      ? "在线 · v" + (health.version || "?") + " · 并发 " + (health.maxConcurrency || 1)
      : health.online === false ? "服务离线" : "连接中…";
  }

  function updateStreamBubble(conv, message) {
    var article = document.querySelector('[data-msg-id="' + message.id + '"]');
    if (!article) return;
    var content = article.querySelector(".msg-content");
    if (!content) return;
    content.textContent = message.content;
    var cursor = document.createElement("span");
    cursor.className = "stream-cursor";
    cursor.textContent = "▍";
    content.appendChild(cursor);
    if (nearBottom()) scrollToBottom(true);
    if (Date.now() - (stream ? stream.lastSave : 0) > 450) {
      saveState();
      if (stream) stream.lastSave = Date.now();
    }
  }

  function setStreamingUI(isStreaming) {
    $("sendBtn").disabled = isStreaming;
    $("stopBtn").classList.toggle("hidden", !isStreaming);
    $("app").classList.toggle("is-streaming", isStreaming);
  }

  function showError(message) {
    $("errorText").textContent = message;
    $("errorBar").classList.remove("hidden");
  }

  function clearError() {
    $("errorBar").classList.add("hidden");
    $("errorText").textContent = "";
  }

  function showToast(message) {
    var el = $("toast");
    el.textContent = message;
    el.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { el.classList.remove("show"); }, 2100);
  }

  function openConfirm(options) {
    modalAction = options.onConfirm;
    $("modalTitle").textContent = options.title || "确认操作";
    $("modalMessage").textContent = options.message || "";
    $("modalConfirm").textContent = options.confirmText || "确认";
    $("modalConfirm").className = "btn " + (options.danger === false ? "primary" : "danger");
    $("modal").classList.remove("hidden");
    setTimeout(function () { $("modalCancel").focus(); }, 0);
  }

  function closeModal() {
    $("modal").classList.add("hidden");
    modalAction = null;
  }

  function selectConversation(id) {
    if (id === state.activeId) {
      $("app").classList.remove("sidebar-open");
      return;
    }
    if (stream) stopStreaming();
    editingMessageId = null;
    state.activeId = id;
    forceScrollBottom = true;
    saveState();
    renderAll();
    $("app").classList.remove("sidebar-open");
  }

  function newConversation() {
    if (stream) stopStreaming();
    var conv = activeConversation();
    if (!conv.messages.length) {
      $("promptInput").focus();
      $("app").classList.remove("sidebar-open");
      return;
    }
    var created = createConversation();
    state.conversations.unshift(created);
    state.activeId = created.id;
    editingMessageId = null;
    forceScrollBottom = true;
    saveState();
    renderAll();
    $("app").classList.remove("sidebar-open");
    $("promptInput").focus();
  }

  function deleteConversation(id) {
    var conv = state.conversations.find(function (c) { return c.id === id; });
    if (!conv) return;
    openConfirm({
      title: "删除会话",
      message: "确定删除「" + (conv.title || "新对话") + "」吗？\n该会话的全部消息与 token 记录将被永久移除。",
      confirmText: "删除会话",
      onConfirm: function () {
        if (stream && stream.convId === id) stopStreaming();
        state.conversations = state.conversations.filter(function (c) { return c.id !== id; });
        if (!state.conversations.length) state.conversations.push(createConversation());
        if (state.activeId === id) {
          state.activeId = sortConversations()[0].id;
          forceScrollBottom = true;
        }
        editingMessageId = null;
        saveState();
        renderAll();
        showToast("会话已删除");
      }
    });
  }

  function clearAllConversations() {
    openConfirm({
      title: "清空全部会话",
      message: "确定清空本机保存的全部会话记录吗？此操作不可恢复。",
      confirmText: "清空记录",
      onConfirm: function () {
        if (stream) stopStreaming();
        state.conversations = [createConversation()];
        state.activeId = state.conversations[0].id;
        editingMessageId = null;
        forceScrollBottom = true;
        saveState();
        renderAll();
        showToast("已清空全部会话");
      }
    });
  }

  function formatTokensSummary(usage) {
    return "输入 " + usage.prompt + " / 输出 " + usage.completion + " / 合计 " + usage.total + " tokens";
  }

  function downloadFile(filename, content, mime) {
    var blob = new Blob([content], { type: mime + ";charset=utf-8" });
    var url = URL.createObjectURL(blob);
    var link = document.createElement("a");
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
  }

  function safeFilename(value) {
    return String(value || "conversation").replace(/[\\/:*?"<>|\s]+/g, "-").slice(0, 48) || "conversation";
  }

  function exportCurrentConversation() {
    var conv = activeConversation();
    var usage = conversationUsage(conv);
    var lines = [
      "# " + (conv.title || "新对话"),
      "",
      "- 创建时间：" + formatFull(conv.createdAt),
      "- 更新时间：" + formatFull(conv.updatedAt),
      "- Token 用量：" + formatTokensSummary(usage),
      ""
    ];
    conv.messages.forEach(function (m) {
      lines.push("## " + (m.role === "user" ? "用户" : "助手") + " · " + formatFull(m.createdAt));
      if (m.role === "assistant" && m.tokens) {
        lines.push("> tokens：输入 " + m.tokens.prompt_tokens + " / 输出 " + m.tokens.completion_tokens + " / 合计 " + m.tokens.total_tokens);
      }
      if (m.role === "assistant" && m.finishReason) {
        lines.push("> 结束原因：" + finishLabel(m.finishReason));
      }
      lines.push("", m.content || "", "");
    });
    downloadFile("minillm-chat-" + safeFilename(conv.title) + ".md", lines.join("\n"), "text/markdown");
    showToast("当前会话已导出为 Markdown");
  }

  function exportAllConversations() {
    var payload = {
      exportedAt: new Date().toISOString(),
      version: 1,
      conversations: state.conversations
    };
    downloadFile("minillm-chat-all-" + formatFull(Date.now()).slice(0, 10) + ".json", JSON.stringify(payload, null, 2), "application/json");
    showToast("全部会话已导出为 JSON");
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text);
    } catch (error) {
      var area = document.createElement("textarea");
      area.value = text;
      area.style.position = "fixed";
      area.style.opacity = "0";
      document.body.appendChild(area);
      area.select();
      try { document.execCommand("copy"); } catch (ignored) {}
      area.remove();
    }
    showToast("已复制到剪贴板");
  }

  // ---------- Chat / streaming ----------
  function buildPayloadMessages(conv) {
    var messages = [];
    var system = (state.settings.systemPrompt || "").trim();
    if (system) messages.push({ role: "system", content: system });
    conv.messages.forEach(function (m) {
      if (m.role === "user" && m.content.trim()) messages.push({ role: "user", content: m.content });
      if (m.role === "assistant" && m.content.trim() && !m.error) messages.push({ role: "assistant", content: m.content });
    });
    return messages;
  }

  async function generateReply(conv) {
    if (stream) return;
    var payloadMessages = buildPayloadMessages(conv);
    if (!payloadMessages.some(function (m) { return m.role === "user"; })) {
      showToast("请先输入一条用户消息");
      return;
    }
    clearError();
    var assistant = {
      id: uid(),
      role: "assistant",
      content: "",
      createdAt: Date.now(),
      tokens: null,
      elapsedMs: null,
      finishReason: null,
      error: null
    };
    conv.messages.push(assistant);
    conv.updatedAt = Date.now();
    forceScrollBottom = true;

    var controller = new AbortController();
    var startedAt = performance.now();
    stream = {
      convId: conv.id,
      messageId: assistant.id,
      controller: controller,
      lastSave: Date.now()
    };
    setStreamingUI(true);
    saveState();
    renderAll();

    var usage = null;
    var finishReason = null;
    try {
      var body = {
        model: health.model || "MiniLLM-Lab",
        messages: payloadMessages,
        max_tokens: Math.round(clampNumber(state.settings.maxTokens, 1, 8192, DEFAULT_SETTINGS.maxTokens)),
        temperature: clampNumber(state.settings.temperature, 0, 2, DEFAULT_SETTINGS.temperature),
        top_p: clampNumber(state.settings.topP, 0.05, 1, DEFAULT_SETTINGS.topP),
        stream: true,
        stream_options: { include_usage: true }
      };
      var seedText = String(state.settings.seed == null ? "" : state.settings.seed).trim();
      if (seedText !== "") {
        var seedNumber = Number(seedText);
        if (Number.isInteger(seedNumber)) body.seed = seedNumber;
      }

      var response = await fetch("/v1/chat/completions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
        signal: controller.signal
      });
      if (!response.ok) {
        var detail = "";
        try {
          var errorBody = await response.json();
          detail = errorBody && (errorBody.detail || (errorBody.error && errorBody.error.message)) || "";
        } catch (ignored) {}
        throw new Error("请求失败 (" + response.status + ")" + (detail ? "：" + detail : ""));
      }

      function consumeSseLine(rawLine) {
        var line = rawLine.trim();
        if (!line || line.startsWith(":")) return;
        if (!line.startsWith("data:")) return;
        var dataText = line.slice(5).trim();
        if (!dataText || dataText === "[DONE]") return;
        var data;
        try { data = JSON.parse(dataText); } catch (ignored) { return; }
        if (data && data.error) {
          throw new Error((data.error && data.error.message) || "生成失败");
        }
        if (data && data.usage) usage = data.usage;
        var choice = data && data.choices && data.choices[0];
        if (!choice) return;
        if (choice.finish_reason) finishReason = choice.finish_reason;
        if (choice.delta && typeof choice.delta.content === "string" && choice.delta.content) {
          assistant.content += choice.delta.content;
          updateStreamBubble(conv, assistant);
        }
      }

      if (!response.body) {
        var text = await response.text();
        text.split(/\r?\n/).forEach(consumeSseLine);
      } else {
        var reader = response.body.getReader();
        var decoder = new TextDecoder("utf-8");
        var buffer = "";
        var done = false;
        while (!done) {
          var chunk = await reader.read();
          if (chunk.done) {
            buffer += decoder.decode();
            done = true;
          } else {
            buffer += decoder.decode(chunk.value, { stream: true });
          }
          var lines = buffer.split(/\r?\n/);
          buffer = lines.pop() || "";
          lines.forEach(consumeSseLine);
          if (done && buffer.trim()) {
            consumeSseLine(buffer);
            buffer = "";
          }
        }
      }

      assistant.elapsedMs = Math.max(0, Math.round(performance.now() - startedAt));
      assistant.finishReason = finishReason || "stop";
      if (usage) {
        var promptTokens = Math.max(0, Math.round(Number(usage.prompt_tokens) || 0));
        var completionTokens = Math.max(0, Math.round(Number(usage.completion_tokens) || 0));
        assistant.tokens = {
          prompt_tokens: promptTokens,
          completion_tokens: completionTokens,
          total_tokens: Math.max(0, Math.round(Number(usage.total_tokens) || (promptTokens + completionTokens)))
        };
      }
      conv.updatedAt = Date.now();
    } catch (error) {
      var aborted = Boolean(error && (error.name === "AbortError" || controller.signal.aborted));
      assistant.elapsedMs = Math.max(0, Math.round(performance.now() - startedAt));
      if (aborted) {
        assistant.finishReason = "stopped";
        showToast("已停止生成");
      } else {
        assistant.finishReason = "error";
        assistant.error = (error && error.message) || "请求失败";
        showError(assistant.error);
      }
      conv.updatedAt = Date.now();
    } finally {
      if (stream && stream.messageId === assistant.id) {
        stream = null;
      }
      setStreamingUI(false);
      saveState();
      renderAll();
      scrollToBottom(false);
    }
  }

  function stopStreaming() {
    if (!stream) return;
    var active = stream;
    active.controller.abort();
  }

  async function sendMessage() {
    if (stream) return;
    var input = $("promptInput");
    var text = input.value.trim();
    if (!text) return;
    var conv = activeConversation();
    if (!conv.messages.length && conv.title === "新对话") conv.title = autoTitle(text);
    conv.messages.push({ id: uid(), role: "user", content: text, createdAt: Date.now(), tokens: null, elapsedMs: null, finishReason: null, error: null });
    conv.updatedAt = Date.now();
    input.value = "";
    autoResizeInput();
    clearError();
    editingMessageId = null;
    forceScrollBottom = true;
    saveState();
    renderAll();
    await generateReply(conv);
  }

  function startEditMessage(id) {
    if (stream) return;
    editingMessageId = id;
    renderMessages();
  }

  async function saveEditMessage(id) {
    if (stream) return;
    var conv = activeConversation();
    var index = conv.messages.findIndex(function (m) { return m.id === id; });
    var input = document.querySelector("[data-edit-input]");
    if (index < 0 || !input) return;
    var value = input.value.trim();
    if (!value) {
      showToast("消息内容不能为空");
      input.focus();
      return;
    }
    conv.messages[index].content = value;
    conv.messages[index].createdAt = conv.messages[index].createdAt || Date.now();
    conv.messages = conv.messages.slice(0, index + 1);
    conv.updatedAt = Date.now();
    editingMessageId = null;
    forceScrollBottom = true;
    saveState();
    renderAll();
    await generateReply(conv);
  }

  function deleteMessage(id) {
    if (stream) return;
    var conv = activeConversation();
    var index = conv.messages.findIndex(function (m) { return m.id === id; });
    if (index < 0) return;
    var message = conv.messages[index];
    var removeNext = message.role === "user" && conv.messages[index + 1] && conv.messages[index + 1].role === "assistant";
    openConfirm({
      title: "删除消息",
      message: removeNext ? "确定删除这条用户消息及其后的助手回复吗？" : "确定删除这条消息吗？",
      confirmText: "删除消息",
      onConfirm: function () {
        var removeIds = [message.id];
        if (removeNext) removeIds.push(conv.messages[index + 1].id);
        conv.messages = conv.messages.filter(function (m) { return removeIds.indexOf(m.id) === -1; });
        conv.updatedAt = Date.now();
        if (editingMessageId && removeIds.indexOf(editingMessageId) !== -1) editingMessageId = null;
        saveState();
        renderAll();
        showToast("消息已删除");
      }
    });
  }

  async function regenerateLast() {
    if (stream) return;
    var conv = activeConversation();
    var last = conv.messages[conv.messages.length - 1];
    if (last && last.role === "assistant") {
      conv.messages.pop();
      conv.updatedAt = Date.now();
      saveState();
      renderAll();
    }
    await generateReply(conv);
  }

  // ---------- Settings / health / events ----------
  function autoResizeInput() {
    var input = $("promptInput");
    input.style.height = "auto";
    input.style.height = Math.min(input.scrollHeight, 190) + "px";
  }

  async function checkHealth() {
    try {
      var response = await fetch("/health", { cache: "no-store" });
      if (!response.ok) throw new Error("health failed");
      var data = await response.json();
      health = {
        online: true,
        model: data.model || "MiniLLM-Lab",
        version: data.version || "",
        maxConcurrency: data.max_concurrency || 1
      };
    } catch (error) {
      health.online = false;
    }
    renderHealth();
  }

  function applyTheme(theme) {
    var resolved = theme === "dark" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", resolved);
    $("themeBtn").textContent = resolved === "dark" ? "☀️" : "🌙";
    $("themeBtn").title = resolved === "dark" ? "切换为白天模式" : "切换为夜晚模式";
    try { localStorage.setItem(THEME_KEY, resolved); } catch (ignored) {}
  }

  function initTheme() {
    var saved = "";
    try { saved = localStorage.getItem(THEME_KEY) || ""; } catch (ignored) {}
    if (saved !== "dark" && saved !== "light") {
      saved = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    }
    applyTheme(saved);
  }

  function bindSettingsEvents() {
    $("systemPrompt").addEventListener("input", function (event) {
      state.settings.systemPrompt = event.target.value;
      saveState();
    });
    $("temperature").addEventListener("input", function (event) {
      state.settings.temperature = clampNumber(event.target.value, 0, 2, DEFAULT_SETTINGS.temperature);
      $("temperatureVal").textContent = Number(state.settings.temperature).toFixed(1);
      saveState();
    });
    $("topP").addEventListener("input", function (event) {
      state.settings.topP = clampNumber(event.target.value, 0.05, 1, DEFAULT_SETTINGS.topP);
      $("topPVal").textContent = Number(state.settings.topP).toFixed(2);
      saveState();
    });
    $("maxTokens").addEventListener("input", function (event) {
      state.settings.maxTokens = Math.round(clampNumber(event.target.value, 1, 8192, DEFAULT_SETTINGS.maxTokens));
      saveState();
    });
    $("seed").addEventListener("input", function (event) {
      state.settings.seed = event.target.value.trim();
      saveState();
    });
    $("resetSettingsBtn").addEventListener("click", function () {
      state.settings = Object.assign({}, DEFAULT_SETTINGS);
      renderSettingsValues();
      saveState();
      showToast("已恢复默认参数");
    });
  }

  function bindEvents() {
    $("themeBtn").addEventListener("click", function () {
      applyTheme(document.documentElement.getAttribute("data-theme") === "dark" ? "light" : "dark");
    });
    $("newChatBtn").addEventListener("click", newConversation);
    $("searchInput").addEventListener("input", renderSidebar);
    $("menuBtn").addEventListener("click", function () { $("app").classList.add("sidebar-open"); });
    $("sidebarOverlay").addEventListener("click", function () { $("app").classList.remove("sidebar-open"); });
    $("refreshHealth").addEventListener("click", checkHealth);
    $("exportAllBtn").addEventListener("click", exportAllConversations);
    $("clearAllBtn").addEventListener("click", clearAllConversations);
    $("exportBtn").addEventListener("click", exportCurrentConversation);
    $("deleteBtn").addEventListener("click", function () { deleteConversation(activeConversation().id); });
    $("renameBtn").addEventListener("click", function () {
      var input = $("titleInput");
      input.focus();
      input.select();
    });
    $("settingsBtn").addEventListener("click", function () {
      $("settingsPanel").classList.toggle("hidden");
    });
    $("errorClose").addEventListener("click", clearError);
    $("modalCancel").addEventListener("click", closeModal);
    $("modalConfirm").addEventListener("click", function () {
      var action = modalAction;
      closeModal();
      if (typeof action === "function") action();
    });
    $("modal").addEventListener("click", function (event) {
      if (event.target === $("modal")) closeModal();
    });

    $("titleInput").addEventListener("focus", function () { titleBeforeEdit = $("titleInput").value; });
    $("titleInput").addEventListener("keydown", function (event) {
      if (event.key === "Enter") {
        event.preventDefault();
        $("titleInput").blur();
      } else if (event.key === "Escape") {
        $("titleInput").value = titleBeforeEdit;
        $("titleInput").blur();
      }
    });
    $("titleInput").addEventListener("blur", function () {
      var conv = activeConversation();
      var value = $("titleInput").value.trim();
      if (value && value !== conv.title) {
        conv.title = value.slice(0, 80);
        conv.updatedAt = Date.now();
        saveState();
        renderHeader();
        renderSidebar();
        showToast("会话标题已修改");
      } else {
        $("titleInput").value = conv.title || "新对话";
      }
    });

    $("convList").addEventListener("click", function (event) {
      var item = event.target.closest(".conv-item");
      if (!item) return;
      var id = item.dataset.id;
      var action = event.target.closest("[data-act]");
      if (!action) {
        selectConversation(id);
        return;
      }
      event.stopPropagation();
      var act = action.dataset.act;
      var conv = state.conversations.find(function (c) { return c.id === id; });
      if (!conv) return;
      if (act === "pin") {
        conv.pinned = !conv.pinned;
        saveState();
        renderSidebar();
      } else if (act === "rename") {
        if (stream && stream.convId !== id) stopStreaming();
        state.activeId = id;
        editingMessageId = null;
        saveState();
        renderAll();
        var input = $("titleInput");
        input.focus();
        input.select();
      } else if (act === "delete") {
        deleteConversation(id);
      }
    });
    $("convList").addEventListener("keydown", function (event) {
      if (event.key !== "Enter" && event.key !== " ") return;
      if (event.target.closest("[data-act]")) return;
      var item = event.target.closest(".conv-item");
      if (!item) return;
      event.preventDefault();
      selectConversation(item.dataset.id);
    });

    $("messages").addEventListener("click", function (event) {
      var copyCode = event.target.closest(".code-copy");
      if (copyCode) {
        var code = copyCode.closest(".code-block") && copyCode.closest(".code-block").querySelector("code");
        if (code) copyText(code.textContent);
        return;
      }
      var suggestion = event.target.closest("[data-suggestion]");
      if (suggestion) {
        if (stream) return;
        $("promptInput").value = suggestion.dataset.suggestion;
        autoResizeInput();
        sendMessage();
        return;
      }
      var button = event.target.closest("[data-msg-act]");
      if (!button) return;
      var article = button.closest("[data-msg-id]");
      if (!article) return;
      var msgId = article.dataset.msgId;
      var action = button.dataset.msgAct;
      var conv = activeConversation();
      var message = conv.messages.find(function (m) { return m.id === msgId; });
      if (!message) return;
      if (action === "copy") {
        copyText(message.content || "");
      } else if (action === "edit") {
        startEditMessage(msgId);
      } else if (action === "edit-cancel") {
        editingMessageId = null;
        renderMessages();
      } else if (action === "edit-save") {
        saveEditMessage(msgId);
      } else if (action === "regenerate") {
        regenerateLast();
      } else if (action === "delete") {
        deleteMessage(msgId);
      }
    });

    $("composer").addEventListener("submit", function (event) {
      event.preventDefault();
      sendMessage();
    });
    $("stopBtn").addEventListener("click", stopStreaming);
    $("promptInput").addEventListener("input", autoResizeInput);
    $("promptInput").addEventListener("keydown", function (event) {
      if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
        event.preventDefault();
        if (!stream) sendMessage();
      }
    });

    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape") {
        if (!$("modal").classList.contains("hidden")) closeModal();
        else if ($("app").classList.contains("sidebar-open")) $("app").classList.remove("sidebar-open");
      }
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        $("searchInput").focus();
      }
    });

    window.addEventListener("storage", function (event) {
      if (event.key === STORAGE_KEY && !stream) {
        state = loadState();
        renderAll();
      } else if (event.key === THEME_KEY && (event.newValue === "dark" || event.newValue === "light")) {
        applyTheme(event.newValue);
      }
    });
  }

  initTheme();
  bindSettingsEvents();
  bindEvents();
  renderAll();
  renderHealth();
  checkHealth();
  autoResizeInput();
  $("promptInput").focus();
})();
</script>
</body>
</html>
"""
