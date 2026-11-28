(() => {
  const go = () => window.go.main.App;
  const $ = (id) => document.getElementById(id);
  const home = $("home"), doc = $("doc"), err = $("error"), title = $("title");
  const content = $("content"), appEl = $("app"), navRecents = $("nav-recents");
  const tabbar = $("tabbar");
  const icon = (id) => `<svg class="ico"><use href="#i-${id}"/></svg>`;

  // Estado: una pestaña por archivo abierto.
  // tab = {path, name, dir, rendered (HTML ya procesado), scroll}
  const tabs = [];
  let active = -1;
  let view = "home"; // home | doc | about | error

  function show(v) {
    view = v;
    home.hidden = v !== "home";
    doc.hidden = v !== "doc";
    $("about").hidden = v !== "about";
    err.hidden = v !== "error";
    navRecents.classList.toggle("active", v === "home");
    $("nav-about").classList.toggle("active", v === "about");
    renderTabs();
  }

  // ---------- Pestañas ----------
  function renderTabs() {
    tabbar.hidden = tabs.length === 0;
    tabbar.textContent = "";
    tabs.forEach((t, i) => {
      const el = document.createElement("div");
      el.className = "tab" + (view === "doc" && i === active ? " active" : "");
      el.title = t.path;
      el.innerHTML = `<span class="tname"></span><button class="tclose" title="Cerrar (Ctrl+W)">${icon("x")}</button>`;
      el.querySelector(".tname").textContent = t.name;
      el.onclick = () => activate(i);
      el.onauxclick = (e) => { if (e.button === 1) { e.preventDefault(); closeTab(i); } };
      el.querySelector(".tclose").onclick = (e) => { e.stopPropagation(); closeTab(i); };
      tabbar.appendChild(el);
    });
    const a = tabbar.querySelector(".tab.active");
    if (a) a.scrollIntoView({ block: "nearest", inline: "nearest" });
  }

  // La rueda del ratón desplaza la barra de pestañas en horizontal.
  tabbar.addEventListener("wheel", (e) => {
    if (e.deltaY) { tabbar.scrollLeft += e.deltaY; e.preventDefault(); }
  }, { passive: false });

  function saveScroll() {
    if (view === "doc" && tabs[active]) tabs[active].scroll = content.scrollTop;
  }

  function activate(i) {
    const t = tabs[i];
    if (!t) return;
    saveScroll();
    active = i;
    doc.innerHTML = t.rendered;
    title.textContent = t.path;
    document.title = t.name + " - Markdown Viewer";
    show("doc");
    content.scrollTop = t.scroll || 0;
  }

  function closeTab(i) {
    const t = tabs[i];
    if (!t) return;
    go().CloseFile(t.path);
    const wasActiveDoc = view === "doc" && i === active;
    tabs.splice(i, 1);
    if (tabs.length === 0) { active = -1; showHome(); return; }
    if (wasActiveDoc) activate(Math.min(i, tabs.length - 1));
    else { if (i < active) active--; else if (i === active) active = Math.min(i, tabs.length - 1); renderTabs(); }
  }

  function cycle(step) {
    if (tabs.length === 0) return;
    const from = view === "doc" ? active : (step > 0 ? -1 : 0);
    activate((from + step + tabs.length) % tabs.length);
  }

  // ---------- Render ----------
  function fileUrl(dir, src) {
    if (/^([a-z][a-z0-9+.-]*:|\/\/|#|data:)/i.test(src)) return null;
    const sep = dir.includes("\\") ? "\\" : "/";
    const rel = decodeURI(src.split(/[?#]/)[0]).replace(/[\\/]/g, sep);
    const abs = /^([a-z]:|[\\/])/i.test(rel) ? rel : dir + sep + rel;
    return "/_f?p=" + encodeURIComponent(abs);
  }

  // Procesa el HTML del documento fuera del DOM visible: imágenes locales y resaltado.
  function build(res) {
    const el = document.createElement("div");
    el.innerHTML = res.html;
    el.querySelectorAll("img").forEach((img) => {
      const u = fileUrl(res.dir, img.getAttribute("src") || "");
      if (u) img.src = u;
    });
    el.querySelectorAll("pre code").forEach((c) => hljs.highlightElement(c));
    return el.innerHTML;
  }

  async function open(path) {
    try {
      const res = await go().Open(path);
      const rendered = build(res);
      const i = tabs.findIndex((t) => t.path === res.path);
      if (i >= 0) {
        tabs[i].rendered = rendered;
        activate(i);
      } else {
        tabs.push({ path: res.path, name: res.name, dir: res.dir, rendered, scroll: 0 });
        activate(tabs.length - 1);
      }
    } catch (e) {
      err.textContent = "No se pudo abrir " + path + ": " + e;
      show("error");
    }
  }

  // Un archivo abierto cambió en disco.
  function onFileUpdated(res) {
    const i = tabs.findIndex((t) => t.path === res.path);
    if (i < 0) return;
    tabs[i].rendered = build(res);
    if (view === "doc" && i === active) {
      const y = content.scrollTop;
      doc.innerHTML = tabs[i].rendered;
      content.scrollTop = y;
    }
  }

  // ---------- Otras vistas ----------
  async function showAbout() {
    const i = await go().About();
    $("about-version").textContent = i.version;
    $("about-runtime").textContent = i.runtime;
    $("about-platform").textContent = i.platform;
    saveScroll();
    title.textContent = "";
    document.title = "Acerca de - Markdown Viewer";
    show("about");
  }

  async function showHome() {
    saveScroll();
    const list = (await go().Recents()) || [];
    const ul = $("recents");
    ul.textContent = "";
    $("empty").hidden = list.length > 0;
    for (const r of list) {
      const li = document.createElement("li");
      if (!r.exists) li.className = "missing";
      li.innerHTML = `${icon("file-text").replace("ico", "ico lead")}<div class="info"><div class="name"></div><div class="path"></div></div><button class="x" title="Quitar de recientes">${icon("x")}</button>`;
      li.querySelector(".name").textContent = r.name;
      li.querySelector(".path").textContent = r.path;
      li.onclick = () => open(r.path);
      li.querySelector(".x").onclick = async (e) => {
        e.stopPropagation();
        await go().RemoveRecent(r.path);
        showHome();
      };
      ul.appendChild(li);
    }
    title.textContent = "";
    document.title = "Markdown Viewer";
    show("home");
  }

  async function pick() {
    const p = await go().Pick();
    if (p) open(p);
  }

  function setCollapsed(c) {
    appEl.classList.toggle("collapsed", c);
    $("nav-toggle").title = (c ? "Expandir" : "Contraer") + " panel (Ctrl+B)";
    try { localStorage.setItem("collapsed", c ? "1" : "0"); } catch (_) {}
  }

  // ---------- Eventos ----------
  $("nav-open").onclick = pick;
  navRecents.onclick = showHome;
  $("nav-about").onclick = showAbout;
  $("nav-toggle").onclick = () => setCollapsed(!appEl.classList.contains("collapsed"));
  $("btn-clear").onclick = async () => { await go().ClearRecents(); showHome(); };

  document.addEventListener("keydown", (e) => {
    if (e.key === "F5") { e.preventDefault(); return; }
    const items = document.querySelectorAll("#sidebar .navitem");

    // Alt+1..9: opciones del panel lateral
    if (e.altKey && !e.ctrlKey && !e.metaKey && !e.shiftKey && /^[1-9]$/.test(e.key)) {
      if (items[e.key - 1]) { e.preventDefault(); items[e.key - 1].click(); }
      return;
    }
    if (!(e.ctrlKey || e.metaKey) || e.altKey) return;
    const k = e.key.toLowerCase();

    // Pestañas
    if (k === "tab" || k === "pagedown" || k === "pageup") {
      e.preventDefault();
      cycle(k === "pageup" || (k === "tab" && e.shiftKey) ? -1 : 1);
      return;
    }
    if (e.shiftKey) return;
    if (/^[1-9]$/.test(k)) { // Ctrl+1..8: pestaña N, Ctrl+9: la última
      e.preventDefault();
      const i = k === "9" ? tabs.length - 1 : Number(k) - 1;
      if (tabs[i]) activate(i);
      return;
    }
    if (k === "w") { e.preventDefault(); if (view === "doc") closeTab(active); return; }
    if (k === "o") { e.preventDefault(); pick(); }
    else if (k === "b") { e.preventDefault(); $("nav-toggle").click(); }
  });

  // Enlaces: externos al navegador, .md relativos dentro de la app.
  document.addEventListener("click", (e) => {
    const a = e.target.closest && e.target.closest("#doc a[href], #about a[href]");
    if (!a) return;
    const href = a.getAttribute("href");
    if (href.startsWith("#")) return;
    e.preventDefault();
    const cur = tabs[active];
    if (/^(https?|mailto):/i.test(href)) {
      window.runtime.BrowserOpenURL(href);
    } else if (cur && /\.(md|markdown)([?#]|$)/i.test(href)) {
      const u = fileUrl(cur.dir, href);
      if (u) open(decodeURIComponent(u.slice("/_f?p=".length)));
    }
  });

  window.addEventListener("DOMContentLoaded", async () => {
    try { setCollapsed(localStorage.getItem("collapsed") === "1"); } catch (_) {}
    window.runtime.EventsOn("file-updated", onFileUpdated);
    window.runtime.EventsOn("open-path", open);
    const initial = await go().Initial();
    if (initial) open(initial); else showHome();
  });
})();
