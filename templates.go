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
/* Light theme: flip rgba tints from white-based to black-based */
html.light .preview-pane th,
html.light .note-view th { background: rgba(0,0,0,.04); }
html.light .preview-pane tr:nth-child(even) td,
html.light .note-view tr:nth-child(even) td { background: rgba(0,0,0,.025); }
html.light .preview-pane code,
html.light .note-view code { background: rgba(0,0,0,.06); }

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
.live-badge { font-size:.68rem; color:var(--accent); letter-spacing:.04em; opacity:.85; }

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

/* CodeMirror 6 fills the .src-wrap container */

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
.preview-pane table { border-collapse: collapse; margin: .8rem 0; width: 100%; font-size: .88rem; }
.preview-pane th, .preview-pane td { border: 1px solid var(--border); padding: .3rem .7rem; text-align: left; }
.preview-pane th { background: rgba(255,255,255,.04); color: var(--accent); font-weight: 600; }
.preview-pane tr:nth-child(even) td { background: rgba(255,255,255,.02); }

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
.note-view table { border-collapse: collapse; margin: 1rem 0; width: 100%; font-size: .9rem; }
.note-view th, .note-view td { border: 1px solid var(--border); padding: .4rem .9rem; text-align: left; }
.note-view th { background: rgba(255,255,255,.04); color: var(--accent); font-weight: 600; }
.note-view tr:nth-child(even) td { background: rgba(255,255,255,.02); }

/* ── Empty state ── */
.empty { display: flex; flex-direction: column; align-items: center; justify-content: center; flex: 1; gap: 1rem; color: var(--muted); padding: 3rem; text-align: center; }
.empty .e-title { font-size: 1.1rem; color: var(--dim); }
.empty .e-hint { font-size: .82rem; line-height: 1.6; }
.nf-code { font-family: var(--mono); font-size: 4rem; font-weight: 700; color: var(--border); line-height: 1; letter-spacing: -.05em; }
.nf-btn { margin-top: .5rem; text-decoration: none; display: inline-block; }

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

  #hl-backdrop, #editor { font-size: .85rem; padding: .8rem 1rem; }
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

// ── Global sidebar event listener ────────────────────────────────────────
// Opens a lightweight WS to /ws/_global on non-edit pages so sidebar updates
// (note created/deleted/renamed) propagate everywhere, not just to editors.
(function() {
  // Edit pages handle these events via their own note-specific WS.
  if (typeof NOTE_SLUG !== 'undefined') return;

  var gws, gReconnectDelay = 2000;

  function esc(s) {
    return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
  }

  function gConnect() {
    var proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    gws = new WebSocket(proto + '//' + location.host + '/ws/_global');
    gws.onmessage = function(e) {
      var env; try { env = JSON.parse(e.data); } catch(_) { return; }
      var list = document.querySelector('.note-list');
      if (!list) return;
      switch (env.type) {
        case 'note-created':
          if (!env.payload || !env.payload.id) break;
          if (list.querySelector('.note-item[data-id="'+env.payload.id+'"]')) break;
          var ph = list.querySelector('div');
          if (ph) ph.remove();
          var a = document.createElement('a');
          a.className = 'note-item';
          a.href = '/note/' + env.payload.slug;
          a.dataset.id = env.payload.id;
          a.innerHTML = '<span class="ni-title">'+esc(env.payload.title||'Untitled')+'</span>'
                       +'<span class="ni-date">just now</span>';
          list.insertBefore(a, list.firstChild);
          break;
        case 'note-deleted':
          if (!env.payload || !env.payload.id) break;
          var item = list.querySelector('.note-item[data-id="'+env.payload.id+'"]');
          if (item) item.remove();
          break;
        case 'slug-changed':
          if (!env.payload || !env.payload.slug) break;
          var entry = env.payload.oldSlug
            ? list.querySelector('.note-item[href="/note/'+env.payload.oldSlug+'"]')
            : null;
          if (!entry && env.payload.id)
            entry = list.querySelector('.note-item[data-id="'+env.payload.id+'"]');
          if (entry) {
            entry.href = '/note/' + env.payload.slug;
            if (env.payload.id) entry.dataset.id = env.payload.id;
            var t = entry.querySelector('.ni-title');
            if (t && env.payload.title) t.textContent = env.payload.title;
          }
          break;
      }
    };
    gws.onclose = function() {
      setTimeout(gConnect, gReconnectDelay);
      gReconnectDelay = Math.min(gReconnectDelay * 2, 30000);
    };
    gws.onopen = function() { gReconnectDelay = 2000; };
  }
  gConnect();
}());

// ── Dirty-navigation guard ────────────────────────────────────────────────
document.addEventListener('click', function(e) {
  if (typeof isDirty === 'undefined') return; // not on edit page
  if (!isDirty && !isSaving) return;
  if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  var anchor = e.target.closest('a[href]');
  if (!anchor) return;
  var href = anchor.getAttribute('href');
  if (!href || href.startsWith('#')) return;
  var dest = new URL(href, location.href);
  if (dest.pathname === location.pathname) return;

  e.preventDefault();
  clearTimeout(saveTimer);

  saveNow().then(function() {
    // Use the current anchor href — it may have been updated by saveNow
    // if a slug change happened (e.g. viewLink.href was updated in .then())
    var finalHref = anchor.getAttribute('href') || href;
    window.location.href = finalHref;
  }).catch(function() {
    if (confirm('Could not save changes. Leave anyway and lose changes?')) {
      isDirty = false;
      window.location.href = href;
    }
  });
}, true);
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

.src-wrap { flex:1; position:relative; overflow:hidden; background:var(--bg); }
#hl-backdrop, #editor {
  position:absolute; inset:0;
  font-family:var(--mono); font-size:.9rem; line-height:1.75;
  padding:1.2rem 1.6rem; margin:0; border:none;
  white-space:pre-wrap; word-wrap:break-word;
  overflow:auto; tab-size:2; box-sizing:border-box;
}
#hl-backdrop { color:var(--text); background:var(--bg); pointer-events:none; z-index:1; overflow:hidden; }
#editor { color:transparent; background:transparent; caret-color:var(--accent); resize:none; outline:none; z-index:2; }

/* ── Org-mode token colours ── */
.o-h1,.o-h2   { color:var(--accent);  font-weight:700; }
.o-h3,.o-h4   { color:var(--accent2); font-weight:600; }
.o-h5,.o-h6   { color:var(--dim);     font-weight:600; }
.o-stars       { color:var(--muted);   font-weight:400; }
.o-kw-key      { color:var(--muted); }
.o-kw-val      { color:var(--dim); }
.o-blk-delim   { color:var(--muted);   font-style:italic; }
.o-bold        { color:var(--text);    font-weight:700; }
.o-italic      { color:var(--accent2); font-style:italic; }
.o-strike      { color:var(--muted);   text-decoration:line-through; }
.o-code,.o-verb{ color:var(--accent2); }
.o-link-br     { color:var(--muted); }
.o-link-url    { color:var(--accent); }
.o-link-desc   { color:var(--accent);  text-decoration:underline; }
.o-bullet      { color:var(--accent);  font-weight:700; }
.o-todo        { color:var(--red);     font-weight:700; }
.o-done        { color:var(--accent2); font-weight:700; }
.o-comment     { color:var(--muted);   font-style:italic; }

/* ── Autocomplete ── */
#ac-popup {
  position:fixed; background:var(--surface); border:1px solid var(--border);
  border-radius:4px; box-shadow:0 8px 28px rgba(0,0,0,.4);
  z-index:9999; min-width:260px; max-height:200px; overflow-y:auto;
  font-family:var(--mono); font-size:.8rem; display:none;
}
.ac-item { padding:.3rem .8rem; cursor:pointer; color:var(--text); display:flex; justify-content:space-between; gap:1rem; align-items:baseline; }
.ac-item:hover,.ac-item.sel { background:rgba(196,168,98,.15); color:var(--accent); }
.ac-desc { color:var(--dim); font-size:.7rem; flex-shrink:0; }

/* ── Save status ── */
.save-status { font-size:.72rem; letter-spacing:.06em; padding:.2rem .5rem; border-radius:2px; }
.save-status.saved   { color:var(--dim); }
.save-status.pending { color:var(--accent); }
.save-status.saving  { color:var(--accent2); }
.save-status.error   { color:var(--red); }

/* ── Presence indicators ── */
#presence { display:flex; align-items:center; gap:.3rem; }
.presence-dot { width:10px; height:10px; border-radius:50%; opacity:.85; transition:opacity .3s; position:relative; }
.presence-dot[title]:hover::after {
  content:attr(title); position:absolute; top:16px; left:50%;
  transform:translateX(-50%); background:var(--surface); border:1px solid var(--border);
  color:var(--text); font-size:.7rem; padding:.15rem .4rem;
  border-radius:3px; white-space:nowrap; pointer-events:none;
  z-index: 999;
}

/* ── Own identity widget ── */
.my-identity {
  display: flex; align-items: center; gap: .3rem;
  cursor: pointer; position: relative;
  padding: .1rem .3rem; border-radius: 3px;
  transition: background .15s;
}
.my-identity:hover { background: rgba(255,255,255,.06); }
html.light .my-identity:hover { background: rgba(0,0,0,.06); }
.my-dot { opacity: 1; flex-shrink: 0; }
#my-name-label {
  font-size: .7rem; color: var(--dim); white-space: nowrap;
  max-width: 80px; overflow: hidden; text-overflow: ellipsis;
}
/* Name editor popover */
#name-popover {
  display: none; position: absolute; top: calc(100% + 6px); right: 0;
  background: var(--surface); border: 1px solid var(--border);
  border-radius: 5px; box-shadow: 0 6px 20px rgba(0,0,0,.35);
  padding: .6rem .7rem; z-index: 1000; min-width: 180px;
}
#name-popover.open { display: flex; gap: .4rem; align-items: center; }
#name-input {
  flex: 1; background: var(--bg); color: var(--text);
  border: 1px solid var(--border); border-radius: 3px;
  padding: .25rem .5rem; font-family: var(--mono); font-size: .8rem;
  outline: none;
}
#name-input:focus { border-color: var(--accent); }
#name-save {
  background: var(--accent); color: #1a1400; border: none;
  border-radius: 3px; padding: .25rem .5rem; font-size: .75rem;
  cursor: pointer; font-family: var(--mono); white-space: nowrap;
}
#name-save:hover { opacity: .85; }

/* ── Remote cursors ── */
.r-caret {
  display: inline-block;
  width: 0;
  position: relative;
  border-left: 2px solid;
  height: 1em;
  vertical-align: text-bottom;
  pointer-events: none;
}
.r-caret-label {
  position: absolute;
  bottom: 100%;
  left: -1px;
  font-size: .6rem;
  line-height: 1.2;
  padding: .05em .35em;
  border-radius: 2px 2px 2px 0;
  color: #fff;
  white-space: nowrap;
  pointer-events: none;
  opacity: 1;
  transform: translateY(0);
  transition: opacity .4s ease, transform .4s ease;
  z-index: 10;
  box-shadow: 0 1px 4px rgba(0,0,0,.3);
}
/* After the remote user stops typing, fade the label out */
.r-caret-idle .r-caret-label {
  opacity: 0;
  transform: translateY(3px);
}
</style>

<div class="shell">
  {{template "sidebar" .}}
  <main class="main">
    <div class="toolbar">
      <button id="menu-btn" onclick="openSidebar()" aria-label="Menu">☰</button>
      <span class="toolbar-title" id="toolbarTitle">{{if .Note.ID}}{{.Note.Title}}{{else}}New Note{{end}}</span>
      <span class="save-status saved" id="saveStatus">saved</span>
      <div id="presence"></div>
      <div id="my-identity" class="my-identity" title="Your name (click to change)">
        <span id="my-dot" class="presence-dot my-dot"></span>
        <span id="my-name-label"></span>
        <div id="name-popover">
          <input id="name-input" type="text" maxlength="32" autocomplete="off" spellcheck="false" placeholder="Your name">
          <button id="name-save">OK</button>
        </div>
      </div>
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
  if (location.hash === '#preview') return true;
  if (location.hash === '#nopreview') return false;
  return stored === null ? true : stored === 'true';
}());
var previewTimer, saveTimer;
var isDirty = false;
var myID = null, myColor = null;

// ─── Session identity ─────────────────────────────────────────────────────
var ADJECTIVES = ['amber','azure','bold','brave','calm','clear','cool','crisp',
  'dawn','deep','epic','fast','firm','free','gold','good','grey','hazy','idle',
  'jade','keen','kind','last','lean','lone','lost','loud','mint','neat','nice',
  'nimble','noble','odd','pale','pink','pure','quick','rare','rich','rosy',
  'ruby','sage','salt','sharp','silk','slim','slow','soft','sole','star','steel',
  'still','sure','teal','thin','true','vast','warm','wild','wise','zeal'];
var NOUNS = ['ant','ape','arc','ash','bat','bay','bee','bolt','buck','bull',
  'cat','cod','colt','crow','dart','deer','dove','duck','eagle','elk','fawn',
  'fin','fish','flea','flock','fly','foal','fox','frog','gale','gem','gnat',
  'hawk','haze','hen','hive','hog','hull','ibis','jade','jay','kite','lamb',
  'lark','leaf','lion','lynx','mink','mole','moth','newt','node','owl','ox',
  'path','peak','pike','pine','pond','pony','puma','quail','ram','ray','reed',
  'reef','rook','rose','rune','sail','seal','seed','shark','shell','shrew',
  'silk','slug','snail','sole','sparrow','stag','stem','stork','swan','swift',
  'toad','vale','vole','wasp','wave','weasel','wolf','wren','yak','zephyr'];

function randomName() {
  var a = ADJECTIVES[Math.floor(Math.random() * ADJECTIVES.length)];
  var n = NOUNS[Math.floor(Math.random() * NOUNS.length)];
  return a.charAt(0).toUpperCase() + a.slice(1) + ' ' +
         n.charAt(0).toUpperCase() + n.slice(1);
}

var myName = (function() {
  var stored = localStorage.getItem('orgnotes-name');
  if (stored && stored.trim()) return stored.trim();
  var name = randomName();
  localStorage.setItem('orgnotes-name', name);
  return name;
}());
var ws = null, wsReady = false;

// ─── DOM refs ────────────────────────────────────────────────────────────
var editor   = document.getElementById('editor');
var backdrop = document.getElementById('hl-backdrop');
var previewPane    = document.getElementById('previewPane');
var previewContent = document.getElementById('previewContent');

// Initial content
editor.value = {{.BodyJSON}};

// ─── Org-mode syntax highlighting ────────────────────────────────────────
var HL = [
  [/^(\*{1,6}) (.+)$/,       function(m){ return '<span class="o-stars">'+esc(m[1])+'</span> <span class="o-h'+m[1].length+'">'+inlineHL(m[2])+'</span>'; }],
  [/^#\+(\w+):\s*(.*)$/,     function(m){ return '<span class="o-kw-key">#+'+esc(m[1])+': </span><span class="o-kw-val">'+esc(m[2])+'</span>'; }],
  [/^(#\+(?:BEGIN|END)_\w+.*)$/i, function(m){ return '<span class="o-blk-delim">'+esc(m[1])+'</span>'; }],
  [/^(\s*[-+]\s|\s*\d+\.\s)(.*)$/, function(m){ return '<span class="o-bullet">'+esc(m[1])+'</span>'+inlineHL(m[2]); }],
  [/^(#\s.*)$/,              function(m){ return '<span class="o-comment">'+esc(m[1])+'</span>'; }],
];
function esc(s){ return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
function inlineHL(s){
  return esc(s)
    .replace(/\*([^*\n]+)\*/g,   '<span class="o-bold">*$1*</span>')
    .replace(/\/([^/\n]+)\//g,   '<span class="o-italic">/$1/</span>')
    .replace(/=([^=\n]+)=/g,     '<span class="o-code">=$1=</span>')
    .replace(/~([^~\n]+)~/g,     '<span class="o-verb">~$1~</span>')
    .replace(/\+([^+\n]+)\+/g,   '<span class="o-strike">+$1+</span>')
    .replace(/\[\[([^\]]*)\]\[([^\]]*)\]\]/g, '<span class="o-link-br">[[</span><span class="o-link-url">$1</span><span class="o-link-br">][</span><span class="o-link-desc">$2</span><span class="o-link-br">]]</span>')
    .replace(/\bTODO\b/g,        '<span class="o-todo">TODO</span>')
    .replace(/\bDONE\b/g,        '<span class="o-done">DONE</span>');
}
function highlightLine(line){
  for (var i=0; i<HL.length; i++){
    var m = line.match(HL[i][0]);
    if (m) return HL[i][1](m);
  }
  return inlineHL(line);
}
function syncHighlight(){
  backdrop.innerHTML = editor.value.split('\n').map(highlightLine).join('\n') + '\n';
}
function syncScroll(){
  backdrop.scrollTop  = editor.scrollTop;
  backdrop.scrollLeft = editor.scrollLeft;
}

// ─── OT ──────────────────────────────────────────────────────────────────
// Each client keeps a sequential revision number and a log of ops it has
// sent. When a remote op arrives stamped with the sender's revision, we
// know exactly which of our local ops it hasn't seen and transform against
// those only.
//
// Op: { type:'insert'|'delete', pos:int, chars:string, len:int,
//       rev:int,   ← sender's rev at time of sending
//       from:string }

var localRev = 0;        // increments each time we send an op
var sentOps  = [];       // [{op, rev}] — our sent ops in order

// Transform op b as if op a happened first at the same document state.
function xform(b, a) {
  var b2 = Object.assign({}, b);
  if (a.type === 'insert') {
    if (b2.type === 'insert') {
      if (a.pos < b2.pos || (a.pos === b2.pos && a.from < b2.from))
        b2.pos += a.chars.length;
    } else { // b2 is delete
      if (a.pos <= b2.pos) b2.pos += a.chars.length;
    }
  } else { // a is delete
    if (b2.type === 'insert') {
      if (a.pos < b2.pos) b2.pos = Math.max(a.pos, b2.pos - a.len);
    } else { // both delete
      if (a.pos < b2.pos) {
        var overlap = Math.min(a.pos + a.len, b2.pos) - a.pos;
        b2.pos = Math.max(a.pos, b2.pos - a.len);
        b2.len = Math.max(0, b2.len - Math.max(0,
          Math.min(a.pos + a.len, b2.pos + b2.len) - Math.max(a.pos, b2.pos)));
      } else if (a.pos >= b2.pos && a.pos < b2.pos + b2.len) {
        // a starts inside b — shrink b
        b2.len = Math.max(0, b2.len - Math.min(a.len, b2.pos + b2.len - a.pos));
      }
    }
  }
  return b2;
}

function applyOp(text, op) {
  if (op.type === 'insert') {
    return text.slice(0, op.pos) + op.chars + text.slice(op.pos);
  } else {
    var len = Math.min(op.len, text.length - op.pos);
    return text.slice(0, op.pos) + text.slice(op.pos + len);
  }
}

// Apply a remote op, transforming it against any local ops the sender
// hasn't seen (i.e. ops we sent after the sender's revision).
function applyRemoteOp(op) {
  // Find local ops sent after op.rev (the sender's revision when they sent it)
  var unseen = sentOps.filter(function(s) { return s.rev >= op.rev; });
  var transformed = op;
  for (var i = 0; i < unseen.length; i++) {
    transformed = xform(transformed, unseen[i].op);
  }

  var sel = editor.selectionStart;
  editor.value = applyOp(editor.value, transformed);
  lastValue = editor.value;

  // Nudge cursor
  if (transformed.type === 'insert') {
    if (transformed.pos <= sel) sel += transformed.chars.length;
  } else {
    if (transformed.pos < sel)
      sel = Math.max(transformed.pos, sel - transformed.len);
  }
  editor.selectionStart = editor.selectionEnd = sel;
  transformRemoteCursors(transformed); // keep remote carets in the right place
  renderRemoteCursors();
  schedulePreview();
}

// ─── Local edit → op generation ──────────────────────────────────────────
var lastValue = editor.value;

function diffToOp(oldVal, newVal) {
  if (newVal === oldVal) return null;
  var pre = 0;
  while (pre < oldVal.length && pre < newVal.length && oldVal[pre] === newVal[pre]) pre++;
  var oldSuf = oldVal.length, newSuf = newVal.length;
  while (oldSuf > pre && newSuf > pre && oldVal[oldSuf-1] === newVal[newSuf-1]){ oldSuf--; newSuf--; }
  var deleted  = oldVal.slice(pre, oldSuf);
  var inserted = newVal.slice(pre, newSuf);
  var ops = [];
  if (deleted.length)  ops.push({type:'delete', pos:pre, len:deleted.length});
  if (inserted.length) ops.push({type:'insert', pos:pre, chars:inserted});
  return ops.length ? ops : null;
}

function onEditorInput() {
  var newVal = editor.value;
  if (newVal === lastValue) return;
  var ops = diffToOp(lastValue, newVal);
  lastValue = newVal;
  // Transform all remote cursor positions through our local ops so they
  // stay in the right place as we type.
  if (ops) ops.forEach(function(op) { transformRemoteCursors(op); });
  renderRemoteCursors();
  checkAC();
  markDirty();
  schedulePreview();
  if (!ops || !ws || !wsReady || !myID) return;
  ops.forEach(function(op) {
    op.rev  = localRev;
    op.from = myID;
    sentOps.push({op: op, rev: localRev});
    localRev++;
    // Keep sentOps from growing unboundedly — trim old entries
    if (sentOps.length > 500) sentOps.splice(0, sentOps.length - 500);
    wsSend({type:'op', payload: op});
  });
}

// ─── Autocomplete ─────────────────────────────────────────────────────────
var orgKeywords = [
  ['#+TITLE:',    'Document title'],
  ['#+AUTHOR:',   'Author name'],
  ['#+DATE:',     'Date'],
  ['#+STARTUP:',  'Startup options'],
  ['#+FILETAGS:', 'File-level tags'],
  ['#+BEGIN_SRC', 'Source block'],
  ['#+END_SRC',   'End source block'],
  ['#+BEGIN_QUOTE','Quote block'],
  ['#+END_QUOTE', 'End quote block'],
  ['#+BEGIN_EXAMPLE','Example block'],
  ['#+END_EXAMPLE','End example block'],
];
var acPopup = document.getElementById('ac-popup');
var acItems = [], acSel = -1;

function getWordBefore() {
  var s = editor.selectionStart;
  var line = editor.value.lastIndexOf('\n', s-1);
  return editor.value.slice(line+1, s);
}
function checkAC() {
  var w = getWordBefore();
  if (!w.startsWith('#')) { acHide(); return; }
  acItems = orgKeywords.filter(function(k){ return k[0].toLowerCase().startsWith(w.toLowerCase()); });
  if (!acItems.length) { acHide(); return; }
  acSel = 0;
  renderAC(w);
}
function renderAC(w) {
  var r = editor.getBoundingClientRect();
  // Position near cursor — approximate
  var lines = editor.value.slice(0, editor.selectionStart).split('\n');
  var lineH = parseFloat(getComputedStyle(editor).lineHeight) || 24;
  var top = r.top + (lines.length) * lineH - editor.scrollTop;
  acPopup.style.top  = Math.min(top, window.innerHeight - 210) + 'px';
  acPopup.style.left = r.left + 16 + 'px';
  acPopup.style.display = 'block';
  acPopup.innerHTML = acItems.map(function(k, i){
    return '<div class="ac-item'+(i===acSel?' sel':'')+'" data-i="'+i+'">'+
      k[0]+'<span class="ac-desc">'+k[1]+'</span></div>';
  }).join('');
  acPopup.querySelectorAll('.ac-item').forEach(function(el){
    el.addEventListener('mousedown', function(e){ e.preventDefault(); acApply(); });
    el.addEventListener('mouseover', function(){ acSel=+el.dataset.i; renderAC(w); });
  });
}
function acHide() { acPopup.style.display='none'; acItems=[]; acSel=-1; }
function acVisible() { return acPopup.style.display==='block'; }
function acMove(d) { acSel=(acSel+d+acItems.length)%acItems.length; renderAC(getWordBefore()); }
function acApply() {
  if (acSel<0||!acItems.length) return;
  var w = getWordBefore();
  var completion = acItems[acSel][0];
  var s = editor.selectionStart;
  var lineStart = editor.value.lastIndexOf('\n', s-1)+1;
  editor.value = editor.value.slice(0, lineStart) + completion + editor.value.slice(s);
  editor.selectionStart = editor.selectionEnd = lineStart + completion.length;
  onEditorInput();
  acHide();
}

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
    if (e.key==='ArrowDown'){ e.preventDefault(); acMove(1); return; }
    if (e.key==='ArrowUp')  { e.preventDefault(); acMove(-1); return; }
    if (e.key==='Enter')    { e.preventDefault(); acApply(); return; }
    if (e.key==='Escape')   { acHide(); return; }
  }
});

editor.addEventListener('input', onEditorInput);
editor.addEventListener('scroll', syncScroll);
editor.addEventListener('click', function(){ checkAC(); sendCursor(); });
editor.addEventListener('keyup', function(e){
  if (!['ArrowDown','ArrowUp','Enter','Escape','Tab'].includes(e.key)) checkAC();
  sendCursor();
});
editor.addEventListener('select', sendCursor);

// ─── Remote cursor overlay ────────────────────────────────────────────────
var remoteCursors = {}; // id → { pos, color, name, idle }
var cursorIdleTimers = {}; // id → setTimeout handle
var CURSOR_IDLE_MS = 3000;

function touchCursor(id) {
  if (!remoteCursors[id]) return;
  remoteCursors[id].idle = false;
  clearTimeout(cursorIdleTimers[id]);
  cursorIdleTimers[id] = setTimeout(function() {
    if (remoteCursors[id]) {
      remoteCursors[id].idle = true;
      renderRemoteCursors();
    }
  }, CURSOR_IDLE_MS);
}

// Send our cursor position to other clients
function sendCursor() {
  if (!ws || !wsReady || !myID) return;
  wsSend({type:'cursor', payload:{pos: editor.selectionStart}});
}

// Transform a cursor position against an op (same logic as OT but just a position)
function transformCursorPos(pos, op) {
  if (op.type === 'insert') {
    // Strict: cursor at the insertion point stays put (remote user is typing there)
    if (op.pos < pos) return pos + op.chars.length;
  } else { // delete
    if (op.pos < pos) return Math.max(op.pos, pos - op.len);
  }
  return pos;
}

// When we apply a remote op, nudge all remote cursors through it too
function transformRemoteCursors(op) {
  Object.keys(remoteCursors).forEach(function(id) {
    if (remoteCursors[id].pos >= 0) {
      remoteCursors[id].pos = transformCursorPos(remoteCursors[id].pos, op);
    }
  });
}

// Rebuild the backdrop HTML with remote cursor carets injected at the
// correct character offsets. Works by walking the plain text, inserting
// caret markup at each cursor position, then syntax-highlighting each line.
function renderRemoteCursors() {
  var cursors = Object.values(remoteCursors).filter(function(c){ return c.pos >= 0; });
  renderPresence(cursors);

  var text = editor.value;

  if (!cursors.length) {
    // Fast path — no cursors, just write the plain highlighted backdrop
    backdrop.innerHTML = editor.value.split('\n').map(highlightLine).join('\n') + '\n';
    return;
  }

  // Sort cursors by position descending so we can inject from end to start
  // without shifting earlier positions.
  var sorted = cursors.slice().sort(function(a,b){ return b.pos - a.pos; });

  // Build an array of chars with cursor markers interleaved.
  // We work on the raw text and inject HTML markers at cursor positions,
  // then split into lines and highlight each line.
  // Strategy: split text at cursor positions, escape each segment, join with caret HTML.

  // Collect unique positions with their cursor data (last one wins if tie)
  var marks = {}; // pos → cursor
  sorted.forEach(function(c) {
    marks[c.pos] = c;
  });
  var positions = Object.keys(marks).map(Number).sort(function(a,b){ return a-b; });

  // Build HTML by slicing text between cursor positions
  var segments = [];
  var prev = 0;
  positions.forEach(function(pos) {
    // Text before this cursor
    segments.push({text: text.slice(prev, pos)});
    // Cursor marker
    segments.push({caret: marks[pos]});
    prev = pos;
  });
  segments.push({text: text.slice(prev)});

  // Now render: join all text segments into a single string with caret HTML
  // interleaved, then split by newline and highlight per line.
  // The carets are zero-width so line splitting still works.
  var CARET_PLACEHOLDER = '\x00'; // use null byte as placeholder in text
  var caretMap = {}; // placeholder index → cursor

  var rawText = '';
  var caretIdx = 0;
  segments.forEach(function(seg) {
    if (seg.text !== undefined) {
      rawText += seg.text;
    } else {
      rawText += CARET_PLACEHOLDER;
      caretMap[rawText.length - 1] = seg.caret;
      caretIdx++;
    }
  });

  // Split into lines, highlight each, then re-inject caret HTML
  var lines = rawText.split('\n');
  var charOffset = 0;
  var htmlLines = lines.map(function(line) {
    // Find carets within this line
    var carets = []; // {localPos, cursor}
    for (var i = 0; i < line.length; i++) {
      if (line[i] === CARET_PLACEHOLDER) {
        carets.push({localPos: i, cursor: caretMap[charOffset + i]});
      }
    }
    charOffset += line.length + 1; // +1 for \n

    // Strip caret placeholders before highlighting
    var cleanLine = line.replace(/\x00/g, '');

    // Get highlighted HTML for the clean line
    var hlHtml = highlightLine(cleanLine);

    // We need to inject caret HTML at the right character position within hlHtml.
    // Since hlHtml may contain HTML tags, we can't just index by character.
    // Strategy: walk hlHtml, counting visible characters, inject at the right spot.
    if (!carets.length) return hlHtml;

    // Adjust positions: placeholders were removed, so shift positions
    var adjusted = carets.map(function(c, i) {
      // Each preceding placeholder in this line shifts position back by 1
      return {pos: c.localPos - i, cursor: c.cursor};
    });

    return injectCarets(hlHtml, adjusted);
  });

  backdrop.innerHTML = htmlLines.join('\n') + '\n';
}

// Inject caret HTML into an already-highlighted HTML string at the given
// visible character positions. Walks the string, tracking visible chars
// (skipping HTML tags), and splices in the caret markup.
function injectCarets(html, carets) {
  if (!carets.length) return html;
  carets = carets.slice().sort(function(a,b){ return a.pos - b.pos; });
  var result = '';
  var visPos = 0;
  var caretIdx = 0;
  var inTag = false;
  var i = 0;

  while (i < html.length) {
    // Inject any carets due at current visible position
    while (caretIdx < carets.length && carets[caretIdx].pos <= visPos && !inTag) {
      result += caretHTML(carets[caretIdx].cursor);
      caretIdx++;
    }

    var ch = html[i];
    if (ch === '<') {
      inTag = true;
      result += ch;
    } else if (ch === '>') {
      inTag = false;
      result += ch;
    } else {
      result += ch;
      if (!inTag) visPos++;
    }
    i++;
  }
  // Inject any remaining carets at end of line
  while (caretIdx < carets.length) {
    result += caretHTML(carets[caretIdx].cursor);
    caretIdx++;
  }
  return result;
}

function caretHTML(cursor) {
  var idleCls = cursor.idle ? ' r-caret-idle' : '';
  return '<span class="r-caret' + idleCls + '" style="border-color:' + cursor.color + '">' +
    '<span class="r-caret-label" style="background:' + cursor.color + '">' +
      esc(cursor.name) +
    '</span>' +
  '</span>';
}

// Map a cursor colour to a short friendly label using the palette index.
// The colour is one of the 8 fixed palette values from hub.go.
var COLOR_NAMES = {
  '#e06c75': 'red',
  '#61afef': 'blue',
  '#98c379': 'green',
  '#e5c07b': 'yellow',
  '#c678dd': 'purple',
  '#56b6c2': 'cyan',
  '#d19a66': 'orange',
  '#be5046': 'crimson',
};
function friendlyName(color) {
  return COLOR_NAMES[color] || color.slice(1, 5);
}

// ─── Save ─────────────────────────────────────────────────────────────────
function markDirty() {
  isDirty = true;
  setStatus('pending');
  clearTimeout(saveTimer);
  saveTimer = setTimeout(saveNow, 1500);
}
function setStatus(s) {
  var el = document.getElementById('saveStatus');
  if (!el) return;
  el.className = 'save-status ' + s;
  el.textContent = s;
}

var isSaving = false;        // true while a save fetch is in flight
var saveCallbacks = [];      // fns to call once current save completes

// saveNow returns a Promise that resolves when the save is done.
// If a save is already in flight, returns a promise that waits for it.
function saveNow() {
  if (isSaving) {
    // Queue behind the in-flight save
    return new Promise(function(resolve) { saveCallbacks.push(resolve); });
  }
  if (!isDirty) return Promise.resolve();
  clearTimeout(saveTimer);
  isSaving = true;
  setStatus('saving');
  return fetch('/api/save', {
    method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({id:NOTE_ID, body:editor.value}),
  })
  .then(function(r){ return r.json(); })
  .then(function(d){
    isSaving = false;
    if (d.error){ setStatus('error'); notify(d.error,'var(--red)'); flushSaveCallbacks(); return; }
    var wasNew = !NOTE_ID;
    var oldSlug = NOTE_SLUG;
    isDirty   = false;
    NOTE_ID   = d.id;
    NOTE_SLUG = d.slug;
    lastValue = editor.value;
    setStatus('saved');
    history.replaceState(null,'','/edit/'+d.slug+(previewOn?'#preview':''));
    document.getElementById('toolbarTitle').textContent = d.title;
    var vl = document.getElementById('viewLink');
    if (vl) vl.href = '/note/'+d.slug;
    updateSidebarItem(NOTE_ID, d.slug, d.title, oldSlug, wasNew);
    if (wasNew && NOTE_SLUG) wsConnect(NOTE_SLUG);
    flushSaveCallbacks();
  })
  .catch(function(){
    isSaving = false;
    setStatus('error');
    flushSaveCallbacks();
  });
}

function flushSaveCallbacks() {
  var cbs = saveCallbacks.splice(0);
  cbs.forEach(function(fn){ fn(); });
}
window.addEventListener('beforeunload', function(e) {
  if (!isDirty) return;
  // Attempt a best-effort synchronous-ish save via sendBeacon
  var body = JSON.stringify({id: NOTE_ID, body: editor.value});
  navigator.sendBeacon && navigator.sendBeacon('/api/save', new Blob([body], {type:'application/json'}));
  // Show the browser's native "leave?" dialog as a safety net
  e.preventDefault();
  e.returnValue = '';
});

// ─── Sidebar helpers ───────────────────────────────────────────────────────
// updateSidebarItem handles all four cases:
//   • new note (wasNew=true): insert entry at top
//   • rename (oldSlug differs): update href + title, remove any ghost entry
//   • title-only change: update title text in place
//   • no change: no-op
function updateSidebarItem(id, slug, title, oldSlug, wasNew) {
  var list = document.querySelector('.note-list');
  if (!list) return;

  // Try to find existing entry by data-id, then by old slug href
  var existing = id ? list.querySelector('.note-item[data-id="'+id+'"]') : null;
  if (!existing && oldSlug) {
    existing = list.querySelector('.note-item[href="/note/'+oldSlug+'"]');
  }

  // Remove any duplicate that has the old slug but different element
  if (oldSlug && oldSlug !== slug) {
    var stale = list.querySelector('.note-item[href="/note/'+oldSlug+'"]');
    if (stale && stale !== existing) stale.remove();
  }

  if (existing) {
    existing.href = '/note/'+slug;
    if (id) existing.dataset.id = id;
    existing.querySelector('.ni-title').textContent = title;
    return;
  }

  // Insert new entry (first save or note missing from sidebar)
  var noNotes = list.querySelector('div');
  if (noNotes) noNotes.remove();

  var a = document.createElement('a');
  a.className = 'note-item active';
  a.href = '/note/'+slug;
  if (id) a.dataset.id = id;
  var now = new Date();
  var ts = now.getFullYear()+'-'
    +String(now.getMonth()+1).padStart(2,'0')+'-'
    +String(now.getDate()).padStart(2,'0')+' '
    +String(now.getHours()).padStart(2,'0')+':'
    +String(now.getMinutes()).padStart(2,'0');
  a.innerHTML = '<span class="ni-title">'+title+'</span><span class="ni-date">'+ts+'</span>';
  list.insertBefore(a, list.firstChild);

  if (wasNew && !document.getElementById('viewLink')) {
    var toolbar = document.querySelector('.toolbar');
    var viewA = document.createElement('a');
    viewA.id='viewLink'; viewA.className='tb-btn'; viewA.href='/note/'+slug; viewA.textContent='View';
    var delBtn = document.createElement('button');
    delBtn.className='tb-btn danger'; delBtn.textContent='Delete';
    delBtn.onclick = function(){ deleteNote(NOTE_ID); };
    toolbar.appendChild(viewA); toolbar.appendChild(delBtn);
  }
}

// ─── Preview ──────────────────────────────────────────────────────────────
function togglePreview() {
  previewOn = !previewOn;
  previewPane.style.display = previewOn ? '' : 'none';
  document.getElementById('previewToggle').classList.toggle('active', previewOn);
  localStorage.setItem('preview', previewOn);
  history.replaceState(null,'',location.pathname+(previewOn?'#preview':''));
  if (previewOn) doPreview();
}
window.togglePreview = togglePreview;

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
  fetch('/api/preview',{
    method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({body:editor.value}),
  })
  .then(function(r){ return r.json(); })
  .then(function(d){
    previewContent.innerHTML = d.html;
    previewContent.querySelectorAll('pre code').forEach(function(el){ hljs.highlightElement(el); });
  });
}
window.doPreview = doPreview;

function deleteNote(id) {
  if (!confirm('Delete this note?')) return;
  fetch('/api/delete',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({id:id})})
  .then(function(r){ return r.json(); })
  .then(function(d){ if (d.error){ notify(d.error,'var(--red)'); return; } window.location.href='/'; });
}
window.deleteNote = deleteNote;

// ─── WebSocket / Collaboration ─────────────────────────────────────────────
var reconnectDelay = 1000;
var connectCount = 0; // 0 = never connected, 1+ = reconnect

function wsConnect(slug) {
  if (ws) { try{ ws.close(); }catch(e){} }
  var proto = location.protocol==='https:'?'wss:':'ws:';
  ws = new WebSocket(proto+'//'+location.host+'/ws/'+slug);
  wsReady = false;

  ws.onopen = function(){
    wsReady = true;
    reconnectDelay = 1000;
    connectCount++;
    if (connectCount > 1) {
      // Reconnect: reset OT log so stale pending ops don't corrupt transforms.
      // The server will send a sync message with authoritative text.
      sentOps = [];
      localRev = 0;
      isDirty = false; // server text is authoritative; avoid saving stale local state
      setStatus('saved');
    }
    sendCursor();
  };

  ws.onmessage = function(e) {
    var env; try{ env=JSON.parse(e.data); }catch(_){ return; }
    switch(env.type) {
      case 'init':
        myID    = env.payload.id;
        myColor = env.payload.color;
        // Immediately tell the server our display name
        wsSend({type:'set-name', payload:{name: myName}});
        updateMyIdentityWidget();
        break;
      case 'awareness':
        var sessions = env.payload.sessions||[];
        var cursors = sessions.filter(function(s){ return s.id!==myID; });
        cursors.forEach(function(s){
          var existing = remoteCursors[s.id];
          remoteCursors[s.id] = {
            pos:   existing ? existing.pos : -1,
            color: s.color,
            // Use the real name from the server; fall back to colour-name
            name:  (s.name && s.name.trim()) ? s.name : friendlyName(s.color),
            idle:  existing ? existing.idle : false,
          };
        });
        // Remove stale sessions and their timers
        Object.keys(remoteCursors).forEach(function(id){
          if (!cursors.find(function(s){ return s.id===id; })) {
            clearTimeout(cursorIdleTimers[id]);
            delete cursorIdleTimers[id];
            delete remoteCursors[id];
          }
        });
        renderRemoteCursors();
        break;
      case 'slug-changed':
        var p = env.payload;
        if (!p.slug || p.slug === NOTE_SLUG) break;
        var prevSlug = NOTE_SLUG;
        NOTE_SLUG = p.slug;
        // NOTE_ID may already be correct; use payload id as fallback
        var itemId = NOTE_ID || p.id;
        history.replaceState(null, '', '/edit/' + p.slug + (previewOn ? '#preview' : ''));
        var vl = document.getElementById('viewLink');
        if (vl) vl.href = '/note/' + p.slug;
        if (p.title) document.getElementById('toolbarTitle').textContent = p.title;
        updateSidebarItem(itemId, p.slug, p.title || '', p.oldSlug || prevSlug, false);
        break;
      case 'sync':
        if (env.payload && env.payload.text != null) {
          // On first connect: only apply if we have no local content yet
          // (new note, or note loaded with empty body from the server template).
          // On reconnect (connectCount > 1): always apply — server is authoritative.
          var shouldApply = connectCount > 1 || !editor.value.trim();
          if (shouldApply && env.payload.text !== editor.value) {
            editor.value = env.payload.text;
            lastValue = editor.value;
            sentOps = [];
            localRev = 0;
            syncHighlight();
            renderRemoteCursors();
            schedulePreview();
          }
        }
        break;
      case 'reconcile':
        // Full-state sync from another client's idle snapshot.
        // Only apply if we are also idle (no recent activity).
        if (env.payload && env.payload.text !== undefined) {
          var age = Date.now() - lastActivity;
          if (age >= IDLE_MS && env.payload.text !== editor.value) {
            editor.value = env.payload.text;
            lastValue = editor.value;
            sentOps = [];   // reset OT log — we're at a known-good state
            localRev = 0;
            renderRemoteCursors();
            schedulePreview();
          }
        }
        break;
      case 'cursor':
        if (env.payload && env.from && env.from !== myID) {
          if (!remoteCursors[env.from]) {
            remoteCursors[env.from] = {pos: -1, color: '#888', name: 'guest', idle: false};
          }
          // Store the position as-is. Remote cursors are kept in local
          // document coordinates by transformRemoteCursors() in onEditorInput,
          // which nudges them through every local op as we type.
          // Applying a second transform here causes double-correction.
          remoteCursors[env.from].pos = env.payload.pos != null ? env.payload.pos : -1;
          touchCursor(env.from);
          renderRemoteCursors();
        }
        break;
      case 'note-created':
        if (env.payload && env.payload.id) {
          // Skip if this is our own note (already handled in saveNow response)
          if (env.payload.id === NOTE_ID || env.payload.slug === NOTE_SLUG) break;
          var list = document.querySelector('.note-list');
          if (list) {
            var placeholder = list.querySelector('div');
            if (placeholder) placeholder.remove();
            if (!list.querySelector('.note-item[data-id="'+env.payload.id+'"]')) {
              var a = document.createElement('a');
              a.className = 'note-item';
              a.href = '/note/' + env.payload.slug;
              a.dataset.id = env.payload.id;
              a.innerHTML = '<span class="ni-title">'+esc(env.payload.title||'Untitled')+'</span>'
                           +'<span class="ni-date">just now</span>';
              list.insertBefore(a, list.firstChild);
            }
          }
        }
        break;
      case 'note-deleted':
        // A note was deleted by another session — remove it from the sidebar.
        if (env.payload && env.payload.id) {
          var item = document.querySelector('.note-item[data-id="'+env.payload.id+'"]');
          if (item) item.remove();
          // If the deleted note is the one we're currently editing, redirect home.
          if (env.payload.id === NOTE_ID || env.payload.slug === NOTE_SLUG) {
            notify('This note was deleted by another session.', 'var(--red)');
            setTimeout(function(){ window.location.href = '/'; }, 2000);
          }
        }
        break;
      case 'op':
        var op = env.payload;
        applyRemoteOp(op);
        break;
    }
  };

  ws.onclose = function(){
    wsReady = false;
    if (isDirty) saveNow();
    setTimeout(function(){ if (NOTE_SLUG) wsConnect(NOTE_SLUG); }, reconnectDelay);
    reconnectDelay = Math.min(reconnectDelay * 2, 30000);
  };
  ws.onerror = function(){ ws.close(); };
}

function wsSend(msg) {
  if (ws && wsReady) ws.send(JSON.stringify(msg));
}

// ─── Idle reconciliation ──────────────────────────────────────────────────
// When the user has been idle for IDLE_MS, send a full-text snapshot to the
// server. The server broadcasts it to all other clients as a 'reconcile'
// message. Recipients apply it only if they are also idle, replacing their
// full document state and resetting the OT log. This corrects any drift that
// has accumulated without disrupting active editing.
var IDLE_MS = 4000;
var lastActivity = Date.now();
var reconcileTimer = null;

function onActivity() {
  lastActivity = Date.now();
  clearTimeout(reconcileTimer);
  reconcileTimer = setTimeout(sendSnapshot, IDLE_MS);
}

function sendSnapshot() {
  if (!ws || !wsReady || !NOTE_SLUG) return;
  wsSend({type:'update', payload:{text: editor.value, snapshot: true}});
}

// Track activity on the editor
editor.addEventListener('input',   onActivity);
editor.addEventListener('keydown', onActivity);

// ─── Identity widget ───────────────────────────────────────────────────────
function updateMyIdentityWidget() {
  var dot = document.getElementById('my-dot');
  var label = document.getElementById('my-name-label');
  if (dot && myColor) dot.style.background = myColor;
  if (label) label.textContent = myName;
}

(function() {
  var identity = document.getElementById('my-identity');
  var popover  = document.getElementById('name-popover');
  var input    = document.getElementById('name-input');
  var saveBtn  = document.getElementById('name-save');
  if (!identity || !popover || !input) return;

  // Show name in label immediately (before WS connects)
  updateMyIdentityWidget();

  function openPopover() {
    input.value = myName;
    popover.classList.add('open');
    input.focus();
    input.select();
  }
  function closePopover() { popover.classList.remove('open'); }

  function saveName() {
    var name = input.value.trim().slice(0, 32);
    if (!name) { closePopover(); return; }
    myName = name;
    localStorage.setItem('orgnotes-name', myName);
    updateMyIdentityWidget();
    closePopover();
    // Notify server so other clients see the updated name immediately
    if (ws && wsReady) wsSend({type:'set-name', payload:{name: myName}});
  }

  identity.addEventListener('click', function(e) {
    if (popover.classList.contains('open')) return;
    e.stopPropagation();
    openPopover();
  });
  saveBtn.addEventListener('click', function(e) { e.stopPropagation(); saveName(); });
  input.addEventListener('keydown', function(e) {
    if (e.key === 'Enter') { e.preventDefault(); saveName(); }
    if (e.key === 'Escape') { e.stopPropagation(); closePopover(); }
  });
  // Close on outside click
  document.addEventListener('click', function(e) {
    if (popover.classList.contains('open') && !popover.contains(e.target)) {
      closePopover();
    }
  });
}());

// ─── Presence dots ─────────────────────────────────────────────────────────
function renderPresence(cursors) {
  var el = document.getElementById('presence');
  if (!el) return;
  el.innerHTML='';
  cursors.forEach(function(c) {
    var dot=document.createElement('span');
    dot.className='presence-dot';
    dot.style.background=c.color;
    dot.title=c.name || 'Another editor';
    el.appendChild(dot);
  });
}

// ─── Bootstrap ─────────────────────────────────────────────────────────────
renderRemoteCursors();
if (previewOn && editor.value) doPreview();
if (NOTE_SLUG) wsConnect(NOTE_SLUG);

// For new notes (no NOTE_ID yet), focus the editor and place cursor at end
// so the user can start typing immediately.
if (!NOTE_ID) {
  editor.focus();
  var len = editor.value.length;
  editor.selectionStart = editor.selectionEnd = len;
}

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
      <span class="toolbar-title" id="viewTitle">{{.Note.Title}}</span>
      <span id="live-badge" class="live-badge" style="display:none" title="Being edited live">● live</span>
      <a class="tb-btn" href="/edit/{{.Note.Slug}}" id="editLink">Edit</a>
      <button class="tb-btn danger" onclick="deleteNote('{{.Note.ID}}')">Delete</button>
    </div>
    <div class="note-view" id="noteView">{{.HTML}}</div>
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
    rehighlight();
  }
}
function rehighlight() {
  document.querySelectorAll('pre code').forEach(function(el) {
    el.removeAttribute('data-highlighted');
    hljs.highlightElement(el);
  });
}
function deleteNote(id) {
  if (!confirm('Delete this note?')) return;
  fetch('/api/delete', {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify({id:id})})
  .then(function(r){ return r.json(); })
  .then(function(d){ if (d.error){ notify(d.error,'var(--red)'); return; } window.location.href='/'; });
}

// ── Live view ──────────────────────────────────────────────────────────────
(function() {
  var slug       = '{{.Note.Slug}}';
  var myID       = null;
  var ws, reconnectDelay = 2000;
  var previewTimer = null;
  var liveText   = null; // tracks current doc text; null until sync received

  var noteView  = document.getElementById('noteView');
  var viewTitle = document.getElementById('viewTitle');
  var editLink  = document.getElementById('editLink');
  var liveBadge = document.getElementById('live-badge');

  function applyOp(text, op) {
    if (op.type === 'insert') {
      return text.slice(0, op.pos) + op.chars + text.slice(op.pos);
    } else {
      var len = Math.min(op.len, text.length - op.pos);
      return text.slice(0, op.pos) + text.slice(op.pos + len);
    }
  }

  function rehighlightView() {
    noteView.querySelectorAll('pre code').forEach(function(el) {
      el.removeAttribute('data-highlighted');
      hljs.highlightElement(el);
    });
  }

  function renderPreview(text) {
    fetch('/api/preview', {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify({body:text})})
    .then(function(r){ return r.json(); })
    .then(function(d){ if (!d.html) return; noteView.innerHTML = d.html; rehighlightView(); });
  }

  function schedulePreview(text) {
    clearTimeout(previewTimer);
    previewTimer = setTimeout(function(){ renderPreview(text); }, 600);
  }

  function connect() {
    var proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    ws = new WebSocket(proto + '//' + location.host + '/ws/' + slug);

    ws.onopen = function() { reconnectDelay = 2000; };

    ws.onmessage = function(e) {
      var env; try { env = JSON.parse(e.data); } catch(_){ return; }
      switch (env.type) {
        case 'init':
          myID = env.payload.id;
          break;
        case 'awareness':
          var others = (env.payload.sessions || []).filter(function(s){ return s.id !== myID; });
          liveBadge.style.display = others.length ? '' : 'none';
          break;
        case 'sync':
          // Authoritative full text on join — set liveText baseline
          if (env.payload && env.payload.text != null) {
            liveText = env.payload.text;
          }
          break;
        case 'reconcile':
          // Full-text correction — update baseline and re-render
          if (env.payload && env.payload.text != null) {
            liveText = env.payload.text;
            schedulePreview(liveText);
          }
          break;
        case 'op':
          // Apply the op to liveText and schedule a re-render
          if (liveText !== null && env.payload) {
            liveText = applyOp(liveText, env.payload);
            schedulePreview(liveText);
          }
          break;
        case 'slug-changed':
          if (!env.payload || !env.payload.slug) break;
          slug = env.payload.slug;
          history.replaceState(null, '', '/note/' + slug);
          if (editLink) editLink.href = '/edit/' + slug;
          if (env.payload.title) viewTitle.textContent = env.payload.title;
          break;
        case 'note-deleted':
          if (env.payload && env.payload.slug === slug) {
            notify('This note was deleted.', 'var(--red)');
            setTimeout(function(){ window.location.href = '/'; }, 2000);
          }
          break;
      }
    };

    ws.onclose = function() {
      liveBadge.style.display = 'none';
      setTimeout(connect, reconnectDelay);
      reconnectDelay = Math.min(reconnectDelay * 2, 30000);
    };
    ws.onerror = function() { ws.close(); };
  }

  connect();
}());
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

const notFoundTpl = `{{define "not-found"}}
<div class="shell">
  {{template "sidebar" .}}
  <main class="main">
    <div class="toolbar">
      <button id="menu-btn" onclick="openSidebar()" aria-label="Menu">☰</button>
      <span class="toolbar-title">Not found</span>
    </div>
    <div class="empty">
      <div class="nf-code">404</div>
      <div class="e-title">{{.PageTitle}}</div>
      <div class="e-hint">{{.HTML}}</div>
      {{if .ActionHref}}<a class="tb-btn nf-btn" href="{{.ActionHref}}">{{.ActionLabel}}</a>{{end}}
    </div>
  </main>
</div>
{{end}}`
