package main



// ─── Templates ─────────────────────────────────────────────────────────────

const baseTpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.PageTitle}}</title>
<link rel="icon" type="image/svg+xml" href="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><rect width='32' height='32' rx='4' fill='%230f0f0f'/><text x='50%25' y='54%25' dominant-baseline='middle' text-anchor='middle' font-family='monospace' font-weight='700' font-size='11' fill='%23c4a862'>org</text></svg>">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Inconsolata:wght@300;400;500;700&family=Libre+Baskerville:ital,wght@0,400;0,700;1,400&display=swap" rel="stylesheet">
<style>
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

:root {
  --bg:       #0f0f0f;
  --surface:  #191919;
  --border:   #2a2a2a;
  --muted:    #444;
  --text:     #d4cfbe;
  --dim:      #888;
  --accent:   #c4a862;
  --accent2:  #7ecfb0;
  --red:      #c46262;
  --mono:     'Inconsolata', monospace;
  --serif:    'Libre Baskerville', serif;
  --radius:   3px;
}

html.light {
  --bg:       #f5f2eb;
  --surface:  #ece9e0;
  --border:   #d4cfc0;
  --muted:    #b0a898;
  --text:     #2c2a22;
  --dim:      #6b6558;
  --accent:   #8a6d2f;
  --accent2:  #2a7a5c;
  --red:      #9c3030;
}

html { background: var(--bg); color: var(--text); font-family: var(--mono); font-size: 15px; line-height: 1.7; }
body { min-height: 100vh; display: flex; flex-direction: column; }

/* ── Layout ── */
.shell { display: flex; min-height: 100vh; }

.sidebar {
  width: 260px; min-width: 260px;
  background: var(--surface);
  border-right: 1px solid var(--border);
  display: flex; flex-direction: column;
  position: sticky; top: 0; height: 100vh; overflow-y: auto;
}

.sidebar-header {
  padding: 1.4rem 1.2rem 1rem;
  border-bottom: 1px solid var(--border);
}
.sidebar-header .logo {
  font-size: 1.05rem; font-weight: 700; letter-spacing: .08em;
  color: var(--accent); text-decoration: none;
}
.sidebar-header .logo span { color: var(--accent2); }

.new-btn {
  display: block; margin: 1rem 1.2rem;
  padding: .45rem .8rem;
  background: transparent;
  border: 1px solid var(--accent);
  color: var(--accent);
  font-family: var(--mono); font-size: .8rem; letter-spacing: .1em; text-transform: uppercase;
  text-decoration: none; text-align: center;
  cursor: pointer; border-radius: var(--radius);
  transition: background .15s, color .15s;
}
.new-btn:hover { background: var(--accent); color: var(--bg); }

.note-list { flex: 1; padding: .4rem 0; }
.note-item {
  display: block; padding: .55rem 1.2rem;
  text-decoration: none; color: var(--text);
  border-left: 2px solid transparent;
  transition: background .1s, border-color .1s;
  font-size: .82rem;
}
.note-item:hover { background: rgba(255,255,255,.04); border-left-color: var(--muted); }
.note-item.active { background: rgba(196,168,98,.08); border-left-color: var(--accent); }
.note-item .ni-title { display: block; font-weight: 500; color: var(--text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.note-item .ni-date { display: block; font-size: .72rem; color: var(--dim); margin-top: .1rem; }

.main { flex: 1; display: flex; flex-direction: column; min-width: 0; }

/* ── Toolbar ── */
.toolbar {
  padding: .6rem 1.6rem;
  border-bottom: 1px solid var(--border);
  display: flex; align-items: center; gap: .6rem;
  background: var(--surface);
}
.toolbar-title { flex: 1; font-size: .85rem; color: var(--dim); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tb-btn {
  display: inline-flex; align-items: center;
  padding: .3rem .7rem;
  background: transparent; border: 1px solid var(--border);
  color: var(--dim); font-family: var(--mono); font-size: .75rem;
  cursor: pointer; border-radius: var(--radius);
  text-decoration: none; letter-spacing: .05em;
  line-height: 1;
  transition: border-color .15s, color .15s;
}
.tb-btn:hover { border-color: var(--accent2); color: var(--accent2); }
.tb-btn.danger:hover { border-color: var(--red); color: var(--red); }
.tb-btn.active { border-color: var(--accent); color: var(--accent); }

/* ── Editor ── */
.editor-wrap { flex: 1; display: flex; overflow: hidden; }

.pane { flex: 1; display: flex; flex-direction: column; min-width: 0; }
.pane + .pane { border-left: 1px solid var(--border); }

.pane-label {
  padding: .25rem 1rem;
  font-size: .68rem; letter-spacing: .12em; text-transform: uppercase;
  color: var(--dim); background: rgba(0,0,0,.3);
  border-bottom: 1px solid var(--border);
}

#editor {
  flex: 1;
  background: var(--bg); color: var(--text);
  font-family: var(--mono); font-size: .9rem; line-height: 1.75;
  padding: 1.5rem 1.6rem;
  border: none; outline: none; resize: none;
  tab-size: 2;
  overflow-y: auto;
}

/* CodeMirror-style syntax highlight overlay via textarea + highlight.js approach
   We use a custom lightweight tokeniser in JS instead */

.preview-pane {
  flex: 1; overflow-y: auto;
  padding: 1.5rem 2rem;
  background: var(--bg);
  font-family: var(--serif); font-size: .95rem; line-height: 1.85;
}

/* ── Org preview styles ── */
.preview-pane h1,.preview-pane h2,.preview-pane h3,
.preview-pane h4,.preview-pane h5,.preview-pane h6 {
  font-family: var(--mono); font-weight: 700;
  color: var(--accent); margin: 1.4rem 0 .5rem;
  letter-spacing: .04em;
}
.preview-pane h1 { font-size: 1.5rem; border-bottom: 1px solid var(--border); padding-bottom: .3rem; }
.preview-pane h2 { font-size: 1.25rem; }
.preview-pane h3 { font-size: 1.05rem; color: var(--accent2); }
.preview-pane h4,.preview-pane h5,.preview-pane h6 { font-size: .95rem; color: var(--dim); }
.preview-pane p { margin: .5rem 0; }
.preview-pane ul,.preview-pane ol { margin: .4rem 0 .4rem 1.4rem; }
.preview-pane li { margin: .15rem 0; }
.preview-pane code { font-family: var(--mono); font-size: .85em; background: rgba(255,255,255,.07); padding: .1em .35em; border-radius: 2px; color: var(--accent2); }
.preview-pane pre { border: 1px solid var(--border); border-radius: 4px; padding: 0; overflow-x: auto; margin: .8rem 0; }
.preview-pane pre code { font-size: .82rem; }
.preview-pane a { color: var(--accent); }
.preview-pane strong { color: var(--text); font-weight: 700; }
.preview-pane em { font-style: italic; color: var(--accent2); }
.preview-pane hr { border: none; border-top: 1px solid var(--border); margin: 1.2rem 0; }
.preview-pane .org-keyword { font-family: var(--mono); font-size: .78rem; color: var(--dim); margin: .1rem 0; }
.preview-pane .org-keyword .kw-key { color: var(--muted); }
.preview-pane .org-keyword .kw-val { color: var(--dim); }
.preview-pane blockquote { border-left: 3px solid var(--accent); padding-left: 1rem; color: var(--dim); margin: .8rem 0; font-style: italic; }

/* ── Read-only view ── */
.note-view {
  max-width: 760px; min-width: min(760px, 100%); margin: 3rem auto; padding: 0 2rem 4rem;
  font-family: var(--serif); font-size: 1rem; line-height: 1.9;
}
.note-view h1 { font-family: var(--mono); font-size: 2rem; color: var(--accent); margin-bottom: 1.5rem; border-bottom: 1px solid var(--border); padding-bottom: .5rem; }
.note-view h2 { font-family: var(--mono); font-size: 1.35rem; color: var(--accent); margin: 1.8rem 0 .5rem; }
.note-view h3 { font-family: var(--mono); font-size: 1.1rem; color: var(--accent2); margin: 1.4rem 0 .4rem; }
.note-view h4,.note-view h5,.note-view h6 { font-family: var(--mono); color: var(--dim); margin: 1rem 0 .3rem; }
.note-view p { margin: .6rem 0; }
.note-view ul,.note-view ol { margin: .5rem 0 .5rem 1.6rem; }
.note-view code { font-family: var(--mono); font-size: .85em; background: rgba(255,255,255,.07); padding: .1em .35em; border-radius: 2px; color: var(--accent2); }
.note-view pre { border: 1px solid var(--border); border-radius: 4px; padding: 0; overflow-x: auto; margin: 1rem 0; }
.note-view pre code { font-size: .83rem; }
.note-view a { color: var(--accent); }
.note-view strong { color: var(--text); font-weight: 700; }
.note-view em { font-style: italic; color: var(--accent2); }
.note-view hr { border: none; border-top: 1px solid var(--border); margin: 1.5rem 0; }
.note-view .org-keyword { font-family: var(--mono); font-size: .78rem; color: var(--muted); margin: .1rem 0; }
.note-view blockquote { border-left: 3px solid var(--accent); padding-left: 1.2rem; color: var(--dim); margin: .8rem 0; font-style: italic; }

/* ── Empty state ── */
.empty { display: flex; flex-direction: column; align-items: center; justify-content: center; flex: 1; gap: 1rem; color: var(--muted); padding: 3rem; text-align: center; }
.empty .e-title { font-size: 1.1rem; color: var(--dim); }
.empty .e-hint { font-size: .82rem; line-height: 1.6; }

/* ── Notification ── */
#notif {
  position: fixed; bottom: 1.4rem; right: 1.4rem;
  padding: .5rem 1rem;
  background: var(--surface); border: 1px solid var(--border);
  font-size: .8rem; color: var(--accent2); border-radius: var(--radius);
  opacity: 0; pointer-events: none;
  transition: opacity .2s;
}
#notif.show { opacity: 1; }

/* ── Scrollbar ── */
::-webkit-scrollbar { width: 5px; height: 5px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: var(--muted); border-radius: 99px; }

/* ── Hamburger + FAB (desktop: hidden, shown via media query below) ── */
#menu-btn, #fab-menu { display: none; }

/* ── Responsive / Mobile ── */
@media (max-width: 700px) {
  /* Sidebar becomes a slide-in overlay */
  .sidebar {
    position: fixed; top: 0; left: 0; bottom: 0;
    z-index: 200;
    transform: translateX(-100%);
    transition: transform .25s ease;
    width: 80vw; max-width: 300px; min-width: 0;
    box-shadow: 4px 0 24px rgba(0,0,0,.5);
  }
  .sidebar.open { transform: translateX(0); }

  /* Scrim behind open sidebar */
  #sidebar-scrim {
    display: none;
    position: fixed; inset: 0;
    z-index: 199;
    background: rgba(0,0,0,.45);
  }
  #sidebar-scrim.open { display: block; }

  /* Hamburger button — shown only on mobile */
  #menu-btn {
    display: inline-flex; align-items: center; justify-content: center;
    width: 32px; height: 32px;
    background: transparent; border: 1px solid var(--border);
    border-radius: var(--radius); cursor: pointer;
    color: var(--dim); font-size: 1rem; line-height: 1;
    flex-shrink: 0;
  }
  #menu-btn:hover { border-color: var(--accent); color: var(--accent); }

  /* Main fills full width */
  .main { width: 100%; }

  /* Toolbar: tighten padding, allow wrapping */
  .toolbar { padding: .5rem .8rem; gap: .4rem; }
  .toolbar-title { font-size: .8rem; }
  .tb-btn { font-size: .7rem; padding: .28rem .5rem; }
  .save-status { font-size: .65rem; padding: .15rem .35rem; }

  /* Editor: full width, no split preview */
  .editor-wrap { flex-direction: column; }
  #previewPane { display: none !important; } /* hide preview on mobile */
  #previewToggle { display: none; }          /* and its toggle */

  #hl-backdrop, #editor {
    font-size: .85rem;
    padding: .8rem 1rem;
  }

  /* Note view: tighter padding */
  .note-view {
    margin: 1.2rem auto;
    padding: 0 1rem 3rem;
    min-width: 0;
  }

  /* Preview pane in view mode: full width */
  .preview-pane { padding: 1rem; }

  /* Note list items: larger tap targets */
  .note-item { padding: .75rem 1rem; }
  .ni-title { font-size: .88rem; }

  /* New note button: slightly larger */
  .new-btn { margin: .8rem 1rem; padding: .55rem .8rem; }

  /* Theme toggle: keep accessible */
  .theme-toggle { padding: .7rem 1rem; }

  /* Empty state */
  .empty { padding: 2rem 1.2rem; }

  /* Floating sidebar toggle — visible when sidebar is closed */
  #fab-menu {
    display: flex; align-items: center; justify-content: center; align-items: center; justify-content: center;
    position: fixed; bottom: 1.2rem; left: 1.2rem;
    width: 44px; height: 44px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 50%;
    box-shadow: 0 2px 12px rgba(0,0,0,.4);
    font-size: 1.1rem; color: var(--dim);
    cursor: pointer; z-index: 198;
    transition: opacity .2s, transform .2s;
  }
  #fab-menu:hover { color: var(--accent); border-color: var(--accent); }
  #fab-menu.hidden { opacity: 0; pointer-events: none; transform: scale(.8); }
}

/* ── Theme toggle ── */
.theme-toggle {
  display: flex; align-items: center; gap: .5rem;
  padding: .6rem 1.2rem;
  border-top: 1px solid var(--border);
  margin-top: auto;
  font-size: .72rem; color: var(--dim);
  user-select: none;
}
.theme-toggle label { display: flex; align-items: center; gap: .4rem; cursor: pointer; }
.theme-switch {
  position: relative; display: inline-block;
  width: 28px; height: 16px;
}
.theme-switch input { opacity: 0; width: 0; height: 0; }
.theme-slider {
  position: absolute; inset: 0;
  background: var(--muted); border-radius: 16px;
  transition: background .2s;
  cursor: pointer;
}
.theme-slider:before {
  content: ''; position: absolute;
  width: 10px; height: 10px; border-radius: 50%;
  left: 3px; top: 3px;
  background: var(--bg);
  transition: transform .2s, background .2s;
}
.theme-switch input:checked + .theme-slider { background: var(--accent); }
.theme-switch input:checked + .theme-slider:before { transform: translateX(12px); }
</style>
<script>
// Apply saved theme before first paint to avoid flash
(function(){
  if (localStorage.getItem('theme') === 'light') document.documentElement.classList.add('light');
})();
</script>
</head>
<body>
{{template "body" .}}
<div id="sidebar-scrim" onclick="closeSidebar()"></div>
<button id="fab-menu" class="hidden" onclick="openSidebar()" aria-label="Open menu">☰</button>
<div id="notif"></div>
<script>
function notify(msg, color) {
  var n = document.getElementById('notif');
  n.textContent = msg;
  n.style.color = color || 'var(--accent2)';
  n.classList.add('show');
  setTimeout(function(){ n.classList.remove('show'); }, 2200);
}
function setTheme(light) {
  document.documentElement.classList.toggle('light', light);
  localStorage.setItem('theme', light ? 'light' : 'dark');
  var cb = document.getElementById('themeCheck');
  if (cb) cb.checked = light;
  var hljsLink = document.getElementById('hljs-theme');
  if (hljsLink && window.HLJS_DARK) {
    hljsLink.href = light ? window.HLJS_LIGHT : window.HLJS_DARK;
    if (typeof doPreview === 'function') doPreview();
  }
}
function openSidebar() {
  document.querySelector('.sidebar').classList.add('open');
  document.getElementById('sidebar-scrim').classList.add('open');
  var fab = document.getElementById('fab-menu');
  if (fab) fab.classList.add('hidden');
}
function closeSidebar() {
  document.querySelector('.sidebar').classList.remove('open');
  document.getElementById('sidebar-scrim').classList.remove('open');
  var fab = document.getElementById('fab-menu');
  if (fab) fab.classList.remove('hidden');
}
// Close sidebar when a note link is tapped on mobile
document.addEventListener('click', function(e) {
  var item = e.target.closest('.note-item, .new-btn');
  if (item) closeSidebar();
});
// Show FAB only on mobile (sidebar hidden)
(function() {
  var fab = document.getElementById('fab-menu');
  if (!fab) return;
  // Only activate FAB behaviour on narrow screens
  function checkWidth() {
    if (window.innerWidth <= 700) {
      fab.classList.remove('hidden');
    } else {
      fab.classList.add('hidden');
    }
  }
  checkWidth();
  window.addEventListener('resize', checkWidth);
})();
</script>
</body>
</html>`

const indexTpl = `{{define "index"}}
<div class="shell">
  {{template "sidebar" .}}
  <main class="main">
    <div class="toolbar">
      <button id="menu-btn" onclick="openSidebar()" aria-label="Menu">☰</button>
      <span class="toolbar-title">orgnotes</span>
      <a class="tb-btn" href="/new">+ New</a>
    </div>
    <div class="empty">
      <div class="e-title">No note selected</div>
      <div class="e-hint">Pick a note from the sidebar,<br>or create a new one.</div>
    </div>
  </main>
</div>
{{end}}`

const editTpl = `{{define "edit"}}
<link id="hljs-theme" rel="stylesheet" href="">
<script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/highlight.min.js"></script>
<script>
(function(){
  var HLJS_DARK  = 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/base16/material-darker.min.css';
  var HLJS_LIGHT = 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/github.min.css';
  window.HLJS_DARK  = HLJS_DARK;
  window.HLJS_LIGHT = HLJS_LIGHT;
  document.getElementById('hljs-theme').href =
    localStorage.getItem('theme') === 'light' ? HLJS_LIGHT : HLJS_DARK;
})();
</script>
<style>
/* ── Editor layout ── */
.editor-wrap { position: relative; overflow: hidden; }
.pane { display: flex; flex-direction: column; min-width: 0; }

/* ── Syntax-highlighted textarea trick ──────────────────────────────────────
   A <div> sits behind a transparent <textarea>. They share identical font/
   size/padding so they scroll in sync. The div renders coloured HTML; the
   textarea captures input and stays invisible except for the caret.        */
.src-wrap {
  flex: 1;
  position: relative;
  overflow: hidden;
  background: var(--bg);
}
#hl-backdrop, #editor {
  position: absolute; inset: 0;
  font-family: var(--mono);
  font-size: .9rem;
  line-height: 1.75;
  padding: 1.2rem 1.6rem;
  margin: 0;
  border: none;
  white-space: pre-wrap;
  word-wrap: break-word;
  overflow: auto;
  tab-size: 2;
  box-sizing: border-box;
}
#hl-backdrop {
  color: var(--text);
  background: var(--bg);
  pointer-events: none;
  z-index: 1;
}
#editor {
  color: transparent;
  background: transparent;
  caret-color: var(--accent);
  resize: none;
  outline: none;
  z-index: 2;
  spellcheck: false;
}

/* ── Org-mode token colours ── */
/* IMPORTANT: no font-size, padding, margin, border, or background on any
   span inside #hl-backdrop — they shift glyph positions vs the textarea   */
.o-h1 { color: var(--accent); font-weight: 700; }
.o-h2 { color: var(--accent); font-weight: 700; }
.o-h3 { color: var(--accent2); font-weight: 600; }
.o-h4 { color: var(--accent2); font-weight: 600; }
.o-h5,.o-h6 { color: var(--dim); font-weight: 600; }
.o-stars { color: var(--muted); font-weight: 400; }
.o-kw-key { color: var(--muted); }
.o-kw-val { color: var(--dim); }
.o-blk-delim { color: var(--muted); font-style: italic; }
.o-bold      { color: var(--text); font-weight: 700; }
.o-italic    { color: var(--accent2); font-style: italic; }
.o-under     { color: var(--text); text-decoration: underline; }
.o-strike    { color: var(--muted); text-decoration: line-through; }
.o-code      { color: var(--accent2); }
.o-verb      { color: var(--accent2); }
.o-link-br   { color: var(--muted); }
.o-link-url  { color: var(--accent); }
.o-link-desc { color: var(--accent); text-decoration: underline; }
.o-bullet    { color: var(--accent); font-weight: 700; }
.o-tag       { color: var(--dim); }
.o-todo      { color: var(--red); font-weight: 700; }
.o-done      { color: var(--accent2); font-weight: 700; }
.o-comment   { color: var(--muted); font-style: italic; }

/* ── Autocomplete popup ── */
#ac-popup {
  position: fixed;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 4px;
  box-shadow: 0 8px 28px rgba(0,0,0,.4);
  z-index: 9999;
  min-width: 260px;
  max-height: 200px;
  overflow-y: auto;
  font-family: var(--mono);
  font-size: .8rem;
  display: none;
}
.ac-item {
  padding: .3rem .8rem;
  cursor: pointer;
  color: var(--text);
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  align-items: baseline;
}
.ac-item:hover, .ac-item.sel { background: rgba(196,168,98,.15); color: var(--accent); }
.ac-desc { color: var(--dim); font-size: .7rem; flex-shrink: 0; }

/* ── Save status ── */
.save-status { font-size: .72rem; letter-spacing: .06em; padding: .2rem .5rem; border-radius: 2px; }
.save-status.saved   { color: var(--dim); }
.save-status.pending { color: var(--accent); }
.save-status.saving  { color: var(--accent2); }
.save-status.error   { color: var(--red); }
</style>

<div class="shell">
  {{template "sidebar" .}}
  <main class="main">
    <div class="toolbar">
      <button id="menu-btn" onclick="openSidebar()" aria-label="Menu">☰</button>
      <span class="toolbar-title" id="toolbarTitle">{{if .Note.ID}}{{.Note.Title}}{{else}}New Note{{end}}</span>
      <span class="save-status saved" id="saveStatus">saved</span>
      <button class="tb-btn" id="previewToggle" onclick="togglePreview()">Preview</button>
      {{if .Note.ID}}
      <a class="tb-btn" href="/note/{{.Note.Slug}}" id="viewLink">View</a>
      <button class="tb-btn danger" onclick="deleteNote('{{.Note.ID}}')">Delete</button>
      {{end}}
    </div>
    <div class="editor-wrap" id="editorWrap">
      <div class="pane" style="flex:1;">
        <div class="pane-label">org-mode</div>
        <div class="src-wrap">
          <div id="hl-backdrop" aria-hidden="true"></div>
          <textarea id="editor" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false"></textarea>
        </div>
      </div>
      <div class="pane" id="previewPane" style="flex:1;border-left:1px solid var(--border);display:none;">
        <div class="pane-label">preview</div>
        <div class="preview-pane" id="previewContent"></div>
      </div>
    </div>
  </main>
</div>
<div id="ac-popup"></div>

<script>
(function() {
// ─── State ────────────────────────────────────────────────────────────────
var NOTE_ID   = {{if .Note.ID}}"{{.Note.ID}}"{{else}}""{{end}};
var NOTE_SLUG = {{if .Note.Slug}}"{{.Note.Slug}}"{{else}}""{{end}};
var previewOn = (function() {
  var stored = localStorage.getItem('preview');
  // Hash in URL takes precedence (e.g. shared/bookmarked link)
  if (location.hash === '#preview') return true;
  if (location.hash === '#nopreview') return false;
  // Otherwise use stored pref, defaulting to true
  return stored === null ? true : stored === 'true';
}());
var previewTimer, saveTimer;
var isDirty   = false;

var editor   = document.getElementById('editor');
var backdrop = document.getElementById('hl-backdrop');
var popup    = document.getElementById('ac-popup');

// ─── Load initial content ─────────────────────────────────────────────────
editor.value = {{.BodyJSON}};
syncHighlight();

// ─── Tab key → insert tab, not focus-change ───────────────────────────────
editor.addEventListener('keydown', function(e) {
  if (e.key === 'Tab') {
    e.preventDefault();
    var s = editor.selectionStart, en = editor.selectionEnd;
    editor.value = editor.value.slice(0, s) + '\t' + editor.value.slice(en);
    editor.selectionStart = editor.selectionEnd = s + 1;
    onEditorInput();
    return;
  }
  if (acVisible()) {
    if (e.key === 'ArrowDown') { e.preventDefault(); acMove(1); return; }
    if (e.key === 'ArrowUp')   { e.preventDefault(); acMove(-1); return; }
    if (e.key === 'Enter')     { e.preventDefault(); acApply(); return; }
    if (e.key === 'Escape')    { acHide(); return; }
  }
  if ((e.ctrlKey || e.metaKey) && e.key === 's') { e.preventDefault(); saveNow(); }
});

editor.addEventListener('input', onEditorInput);
editor.addEventListener('scroll', syncScroll);
editor.addEventListener('click', checkAC);
editor.addEventListener('keyup', function(e) {
  if (!['ArrowDown','ArrowUp','Enter','Escape','Tab'].includes(e.key)) checkAC();
});

function onEditorInput() {
  syncHighlight();
  checkAC();
  markDirty();
  schedulePreview();
}

// ─── Sync scroll between textarea and backdrop ────────────────────────────
function syncScroll() {
  backdrop.scrollTop  = editor.scrollTop;
  backdrop.scrollLeft = editor.scrollLeft;
}

// ─── Org-mode syntax highlighter (runs on every keystroke) ───────────────
function esc(s) {
  return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

function highlightOrg(text) {
  var lines = text.split('\n');
  var out = [];
  var inSrc = false;

  for (var i = 0; i < lines.length; i++) {
    var raw  = lines[i];
    var trim = raw.trimStart();
    var line;

    // Track source blocks (don't highlight inside)
    if (/^\s*#\+BEGIN_/i.test(raw)) {
      line = '<span class="o-blk-delim">' + esc(raw) + '</span>';
      inSrc = true;
      out.push(line); continue;
    }
    if (/^\s*#\+END_/i.test(raw)) {
      line = '<span class="o-blk-delim">' + esc(raw) + '</span>';
      inSrc = false;
      out.push(line); continue;
    }
    if (inSrc) {
      out.push('<span class="o-comment">' + esc(raw) + '</span>'); continue;
    }

    // Comment lines
    if (/^\s*#[^+]/.test(raw)) {
      out.push('<span class="o-comment">' + esc(raw) + '</span>'); continue;
    }

    // Headings  * ** ***
    var hm = trim.match(/^(\*+)(\s+)(.*)/);
    if (hm) {
      var lvl  = Math.min(hm[1].length, 6);
      var rest = hm[3];
      var starsHtml = '<span class="o-stars">' + esc(hm[1]) + '</span>';
      // TODO/DONE at start of heading text
      var todoHtml = '';
      var tdm = rest.match(/^(TODO|FIXME|WAITING|CANCELLED)\b/);
      var dnm = rest.match(/^(DONE|CLOSED)\b/);
      if (tdm) {
        todoHtml = '<span class="o-todo">' + esc(tdm[1]) + '</span>';
        rest = rest.slice(tdm[1].length);
      } else if (dnm) {
        todoHtml = '<span class="o-done">' + esc(dnm[1]) + '</span>';
        rest = rest.slice(dnm[1].length);
      }
      // Tags at end
      var tagHtml = '';
      var tagm = rest.match(/^(.*?)(\s+)(:[A-Za-z0-9_@#%:]+:)\s*$/);
      if (tagm) {
        tagHtml = '&#160;<span class="o-tag">' + esc(tagm[3]) + '</span>';
        rest = tagm[1];
      }
      line = starsHtml + esc(hm[2]) + todoHtml +
             '<span class="o-h' + lvl + '">' + inlineOrg(rest) + tagHtml + '</span>';
      out.push(line); continue;
    }

    // #+KEY: val
    var kwm = trim.match(/^(#\+[A-Za-z_]+)(:)(.*)/);
    if (kwm) {
      line = '<span class="o-kw-key">' + esc(kwm[1]) + ':' + '</span>' +
             '<span class="o-kw-val">' + esc(kwm[3]) + '</span>';
      // preserve leading whitespace
      var indent = raw.slice(0, raw.length - trim.length);
      out.push(esc(indent) + line); continue;
    }

    // List bullets - + 1.
    var bm = raw.match(/^(\s*)([-+]|\d+[.)]) /);
    if (bm) {
      var bulletPart = '<span class="o-bullet">' + esc(bm[2]) + '</span> ';
      var rest2 = raw.slice(bm[1].length + bm[2].length + 1);
      out.push(esc(bm[1]) + bulletPart + inlineOrg(rest2)); continue;
    }

    out.push(inlineOrg(raw));
  }
  // trailing newline so caret on last line shows correctly
  return out.join('\n') + '\n';
}

function inlineOrg(s) {
  // Process inline markup left-to-right with a tiny state machine
  // We escape first then apply patterns on escaped text — but we must
  // be careful to only escape the literal text portions.
  var result = '';
  var i = 0;
  var e = s; // we'll work on raw and escape as we emit

  // Pattern table: [regex, open-tag, close-tag, group-for-content]
  // We collect all match positions and pick leftmost, then recurse.
  var patterns = [
    { re: /~([^~\n]+)~/,       open: '<span class="o-verb">~',  close: '~</span>' },
    { re: /=([^=\n]+)=/,       open: '<span class="o-code">=',  close: '=</span>' },
    { re: /\*([^*\n]+)\*/,     open: '<span class="o-bold">*',  close: '*</span>' },
    { re: /\/([^\/\n]+)\//,    open: '<span class="o-italic">/', close: '/</span>' },
    { re: /_([^_\n]+)_/,       open: '<span class="o-under">_', close: '_</span>' },
    { re: /\+([^+\n]+)\+/,     open: '<span class="o-strike">+',close: '+</span>' },
    { re: /\[\[([^\]]+)\]\[([^\]]+)\]\]/, fn: function(m) {
      return '<span class="o-link-br">[[</span><span class="o-link-url">' + esc(m[1]) + '</span><span class="o-link-br">][</span><span class="o-link-desc">' + esc(m[2]) + '</span><span class="o-link-br">]]</span>';
    }},
    { re: /\[\[([^\]]+)\]\]/, fn: function(m) {
      return '<span class="o-link-br">[[</span><span class="o-link-url">' + esc(m[1]) + '</span><span class="o-link-br">]]</span>';
    }},
  ];

  var remaining = s;
  var html = '';
  while (remaining.length > 0) {
    var best = null, bestIdx = Infinity;
    for (var pi = 0; pi < patterns.length; pi++) {
      var m = patterns[pi].re.exec(remaining);
      if (m && m.index < bestIdx) { best = { p: patterns[pi], m: m }; bestIdx = m.index; }
    }
    if (!best) { html += esc(remaining); break; }
    // emit text before match
    html += esc(remaining.slice(0, bestIdx));
    var p = best.p, m = best.m;
    if (p.fn) {
      html += p.fn(m);
    } else {
      html += p.open + esc(m[1]) + p.close;
    }
    remaining = remaining.slice(bestIdx + m[0].length);
  }
  return html;
}

function syncHighlight() {
  backdrop.innerHTML = highlightOrg(editor.value);
  syncScroll();
}

// ─── Autocomplete ─────────────────────────────────────────────────────────
var AC_ITEMS = [
  {l:'#+TITLE:',d:'Document title'}, {l:'#+AUTHOR:',d:'Author name'},
  {l:'#+DATE:',d:'Date'}, {l:'#+EMAIL:',d:'Email'},
  {l:'#+DESCRIPTION:',d:'Description'}, {l:'#+TAGS:',d:'Tags'},
  {l:'#+LANGUAGE:',d:'Language'}, {l:'#+OPTIONS:',d:'Export options'},
  {l:'#+STARTUP:',d:'Startup opts'}, {l:'#+FILETAGS:',d:'File tags'},
  {l:'#+CATEGORY:',d:'Agenda category'}, {l:'#+PROPERTY:',d:'Property'},
  {l:'#+TODO:',d:'TODO keywords'}, {l:'#+PRIORITIES:',d:'Priorities'},
  {l:'#+COLUMNS:',d:'Column format'}, {l:'#+CAPTION:',d:'Caption'},
  {l:'#+NAME:',d:'Element name'}, {l:'#+ATTR_HTML:',d:'HTML attributes'},
  {l:'#+INCLUDE:',d:'Include file'}, {l:'#+SETUPFILE:',d:'Setup file'},
  {l:'#+RESULTS:',d:'Block results'}, {l:'#+CALL:',d:'Call code block'},
  {l:'#+TBLFM:',d:'Table formula'}, {l:'#+CONSTANTS:',d:'Constants'},
  {l:'#+BEGIN_SRC',d:'Source block',s:'#+BEGIN_SRC \n\n#+END_SRC'},
  {l:'#+BEGIN_QUOTE',d:'Quote block',s:'#+BEGIN_QUOTE\n\n#+END_QUOTE'},
  {l:'#+BEGIN_EXAMPLE',d:'Example block',s:'#+BEGIN_EXAMPLE\n\n#+END_EXAMPLE'},
  {l:'#+BEGIN_VERSE',d:'Verse block',s:'#+BEGIN_VERSE\n\n#+END_VERSE'},
  {l:'#+BEGIN_CENTER',d:'Center block',s:'#+BEGIN_CENTER\n\n#+END_CENTER'},
  {l:'#+BEGIN_COMMENT',d:'Comment block',s:'#+BEGIN_COMMENT\n\n#+END_COMMENT'},
  {l:'#+END_SRC',d:'End source'}, {l:'#+END_QUOTE',d:'End quote'},
  {l:'#+END_EXAMPLE',d:'End example'}, {l:'#+END_VERSE',d:'End verse'},
  {l:'#+END_CENTER',d:'End center'}, {l:'#+END_COMMENT',d:'End comment'},
];

var acMatches = [], acIdx = 0, acLineStart = 0, acPrefixLen = 0;

function getCaretInfo() {
  var pos = editor.selectionStart;
  var text = editor.value;
  var lineStart = text.lastIndexOf('\n', pos - 1) + 1;
  var lineText = text.slice(lineStart, pos);
  return { pos: pos, lineStart: lineStart, lineText: lineText };
}

function checkAC() {
  var ci = getCaretInfo();
  var m = ci.lineText.match(/^(\s*)(#\+[A-Za-z_]*)$/);
  if (!m) { acHide(); return; }
  var prefix = m[2].toUpperCase();
  acMatches = AC_ITEMS.filter(function(i) { return i.l.toUpperCase().startsWith(prefix); });
  if (!acMatches.length) { acHide(); return; }
  acIdx = 0;
  acPrefixLen = ci.pos - ci.lineStart - m[1].length; // length of #+... typed so far
  acLineStart = ci.lineStart + m[1].length;           // where #+... starts
  acRender();
  // Position popup at caret
  var coords = getCaretCoords();
  popup.style.left = coords.x + 'px';
  popup.style.top  = (coords.y + 20) + 'px';
  popup.style.display = 'block';
}

function acRender() {
  popup.innerHTML = '';
  acMatches.forEach(function(item, i) {
    var div = document.createElement('div');
    div.className = 'ac-item' + (i === acIdx ? ' sel' : '');
    div.innerHTML = '<span>' + item.l + '</span><span class="ac-desc">' + item.d + '</span>';
    div.addEventListener('mousedown', function(e) { e.preventDefault(); acIdx = i; acApply(); });
    popup.appendChild(div);
  });
}

function acMove(dir) {
  acIdx = (acIdx + dir + acMatches.length) % acMatches.length;
  acRender();
}

function acApply() {
  var item = acMatches[acIdx];
  if (!item) return;
  var text = editor.value;
  var insert = item.s || item.l;
  // Find cursor position inside snippet (marked by \n in BEGIN_ snippets)
  var cursorOffset = insert.indexOf('\n') >= 0 ? insert.indexOf('\n') : insert.length;
  editor.value = text.slice(0, acLineStart) + insert + text.slice(acLineStart + acPrefixLen);
  editor.selectionStart = editor.selectionEnd = acLineStart + cursorOffset;
  acHide();
  onEditorInput();
}

function acVisible() { return popup.style.display !== 'none'; }
function acHide() { popup.style.display = 'none'; acMatches = []; }

// Simple caret coordinate approximation using a mirror div
function getCaretCoords() {
  var rect = editor.getBoundingClientRect();
  // approximate: use line number * line-height
  var pos = editor.selectionStart;
  var text = editor.value.slice(0, pos);
  var lines = text.split('\n');
  var lineH = parseFloat(getComputedStyle(editor).lineHeight) || 26;
  var padT  = parseFloat(getComputedStyle(editor).paddingTop)  || 20;
  var padL  = parseFloat(getComputedStyle(editor).paddingLeft) || 26;
  var y = rect.top  + padT + (lines.length - 1) * lineH - editor.scrollTop;
  var x = rect.left + padL;
  return { x: x, y: y };
}

// Hide on outside click
document.addEventListener('mousedown', function(e) {
  if (!popup.contains(e.target)) acHide();
});

// ─── Save logic ───────────────────────────────────────────────────────────
var statusEl = document.getElementById('saveStatus');

function setStatus(s) {
  statusEl.className = 'save-status ' + s;
  statusEl.textContent = {saved:'saved',pending:'unsaved',saving:'saving…',error:'error!'}[s]||s;
}

function markDirty() {
  if (!isDirty) { isDirty = true; setStatus('pending'); }
  clearTimeout(saveTimer);
  saveTimer = setTimeout(saveNow, 1500);
}

function saveNow() {
  if (!isDirty) return;
  clearTimeout(saveTimer);
  setStatus('saving');
  fetch('/api/save', {
    method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({ id: NOTE_ID, body: editor.value }),
  })
  .then(function(r){ return r.json(); })
  .then(function(d) {
    if (d.error) { setStatus('error'); notify(d.error,'var(--red)'); return; }
    var isNew = !NOTE_ID;
    isDirty = false;
    NOTE_ID   = d.id;
    NOTE_SLUG = d.slug;
    setStatus('saved');
    history.replaceState(null, '', '/edit/' + d.slug + (previewOn ? '#preview' : ''));
    document.getElementById('toolbarTitle').textContent = d.title;
    var vl = document.getElementById('viewLink');
    if (vl) vl.href = '/note/' + d.slug;
    // Update or insert sidebar entry
    var existing = document.querySelector('.note-item[data-id="' + NOTE_ID + '"]');
    if (existing) {
      existing.querySelector('.ni-title').textContent = d.title;
    } else {
      var list = document.querySelector('.note-list');
      var noNotes = list.querySelector('div');
      if (noNotes) noNotes.remove();
      var a = document.createElement('a');
      a.className = 'note-item active';
      a.href = '/note/' + d.slug;
      a.dataset.id = NOTE_ID;
      var now = new Date();
      var ts = now.getFullYear() + '-' +
        String(now.getMonth()+1).padStart(2,'0') + '-' +
        String(now.getDate()).padStart(2,'0') + ' ' +
        String(now.getHours()).padStart(2,'0') + ':' +
        String(now.getMinutes()).padStart(2,'0');
      a.innerHTML = '<span class="ni-title">' + d.title + '</span>' +
                    '<span class="ni-date">' + ts + '</span>';
      list.insertBefore(a, list.firstChild);
      // Also show the View/Delete buttons that only render when Note.ID exists
      var toolbar = document.querySelector('.toolbar');
      if (!document.getElementById('viewLink')) {
        var viewA = document.createElement('a');
        viewA.id = 'viewLink';
        viewA.className = 'tb-btn';
        viewA.href = '/note/' + d.slug;
        viewA.textContent = 'View';
        var delBtn = document.createElement('button');
        delBtn.className = 'tb-btn danger';
        delBtn.textContent = 'Delete';
        delBtn.onclick = function(){ deleteNote(NOTE_ID); };
        toolbar.appendChild(viewA);
        toolbar.appendChild(delBtn);
      }
    }
  })
  .catch(function(){ setStatus('error'); });
}

window.addEventListener('beforeunload', function() { if (isDirty) saveNow(); });

// ─── Preview ──────────────────────────────────────────────────────────────
var previewPane    = document.getElementById('previewPane');
var previewContent = document.getElementById('previewContent');

function togglePreview() {
  previewOn = !previewOn;
  previewPane.style.display = previewOn ? '' : 'none';
  document.getElementById('previewToggle').classList.toggle('active', previewOn);
  localStorage.setItem('preview', previewOn);
  history.replaceState(null, '', location.pathname + (previewOn ? '#preview' : ''));
  if (previewOn) doPreview();
}
window.togglePreview = togglePreview;

// Apply initial state from hash on page load
if (previewOn) {
  previewPane.style.display = '';
  document.getElementById('previewToggle').classList.add('active');
}

function schedulePreview() {
  if (!previewOn) return;
  clearTimeout(previewTimer);
  previewTimer = setTimeout(doPreview, 500);
}

function doPreview() {
  if (!previewOn) return;
  fetch('/api/preview', {
    method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({ body: editor.value }),
  })
  .then(function(r){ return r.json(); })
  .then(function(d) {
    previewContent.innerHTML = d.html;
    previewContent.querySelectorAll('pre code').forEach(function(el) {
      hljs.highlightElement(el);
    });
  });
}
window.doPreview = doPreview;

function deleteNote(id) {
  if (!confirm('Delete this note?')) return;
  fetch('/api/delete', {
    method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({ id: id }),
  })
  .then(function(r){ return r.json(); })
  .then(function(d) {
    if (d.error) { notify(d.error,'var(--red)'); return; }
    window.location.href = '/';
  });
}
window.deleteNote = deleteNote;

// Initial preview
if (editor.value && previewOn) doPreview();

})(); // end IIFE
</script>
{{end}}`

const viewTpl = `{{define "view"}}
<link id="hljs-theme" rel="stylesheet" href="">
<script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/highlight.min.js"></script>
<script>
(function(){
  var dark  = 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/base16/material-darker.min.css';
  var light = 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/github.min.css';
  window.HLJS_DARK  = dark;
  window.HLJS_LIGHT = light;
  document.getElementById('hljs-theme').href =
    localStorage.getItem('theme') === 'light' ? light : dark;
})();
</script>
<div class="shell">
  {{template "sidebar" .}}
  <main class="main">
    <div class="toolbar">
      <button id="menu-btn" onclick="openSidebar()" aria-label="Menu">☰</button>
      <span class="toolbar-title">{{.Note.Title}}</span>
      <a class="tb-btn" href="/edit/{{.Note.Slug}}">Edit</a>
      <button class="tb-btn danger" onclick="deleteNote('{{.Note.ID}}')">Delete</button>
    </div>
    <div class="note-view">{{.HTML}}</div>
  </main>
</div>
<script>
document.querySelectorAll('pre code').forEach(function(el) { hljs.highlightElement(el); });
function setTheme(light) {
  document.documentElement.classList.toggle('light', light);
  localStorage.setItem('theme', light ? 'light' : 'dark');
  var cb = document.getElementById('themeCheck');
  if (cb) cb.checked = light;
  var link = document.getElementById('hljs-theme');
  if (link) {
    link.href = light ? window.HLJS_LIGHT : window.HLJS_DARK;
    document.querySelectorAll('pre code').forEach(function(el) {
      el.removeAttribute('data-highlighted');
      hljs.highlightElement(el);
    });
  }
}
function deleteNote(id) {
  if (!confirm('Delete this note?')) return;
  fetch('/api/delete', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({id: id})
  })
  .then(function(r){ return r.json(); })
  .then(function(d) {
    if (d.error) { notify(d.error, 'var(--red)'); return; }
    window.location.href = '/';
  });
}
</script>
{{end}}`

const sidebarTpl = `{{define "sidebar"}}
<nav class="sidebar">
  <div class="sidebar-header">
    <a class="logo" href="/">org<span>notes</span></a>
  </div>
  <a class="new-btn" href="/new">+ New Note</a>
  <div class="note-list">
    {{range .Notes}}
    <a class="note-item{{if eq .Slug $.ActiveSlug}} active{{end}}"
       href="/note/{{.Slug}}" data-id="{{.ID}}">
      <span class="ni-title">{{.Title}}</span>
      <span class="ni-date">{{.UpdatedAt.Format "2006-01-02 15:04"}}</span>
    </a>
    {{else}}
    <div style="padding:.8rem 1.2rem;font-size:.78rem;color:var(--muted)">No notes yet</div>
    {{end}}
  </div>
  <div class="theme-toggle">
    <label>
      <span>Light</span>
      <span class="theme-switch">
        <input type="checkbox" id="themeCheck" onchange="setTheme(this.checked)">
        <span class="theme-slider"></span>
      </span>
    </label>
  </div>
</nav>
<script>
(function(){
  var cb = document.getElementById('themeCheck');
  if (cb) cb.checked = localStorage.getItem('theme') === 'light';
})();
</script>
{{end}}`
