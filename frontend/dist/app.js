(() => {
  const go = () => window.go.main.App;
  const $ = (id) => document.getElementById(id);
  const home = $("home"), doc = $("doc"), err = $("error"), title = $("title");
  const content = $("content"), appEl = $("app"), navRecents = $("nav-recents");
  const icon = (id) => `<svg class="ico"><use href="#i-${id}"/></svg>`;
  let current = null; // {path, dir}

  function show(view) {
    home.hidden = view !== "home";
    doc.hidden = view !== "doc";
    $("about").hidden = view !== "about";
    err.hidden = view !== "error";
    navRecents.classList.toggle("active", view === "home");
    $("nav-about").classList.toggle("active", view === "about");
  }

  async function showAbout() {
    const i = await go().About();
    $("about-version").textContent = i.version;
    $("about-runtime").textContent = i.runtime;
    $("about-platform").textContent = i.platform;
    title.textContent = "";
    document.title = "Acerca de - Markdown Viewer";
    show("about");
  }

  function setCollapsed(c) {
    appEl.classList.toggle("collapsed", c);
    $("nav-toggle").title = (c ? "Expandir" : "Contraer") + " panel (Ctrl+B)";
    try { localStorage.setItem("collapsed", c ? "1" : "0"); } catch (_) {}
  }

  function fileUrl(dir, src) {
    if (/^([a-z][a-z0-9+.-]*:|\/\/|#|data:)/i.test(src)) return null;
    const sep = dir.includes("\\") ? "\\" : "/";
    let rel = decodeURI(src.split(/[?#]/)[0]).replace(/[\\/]/g, sep);
    const abs = /^([a-z]:|[\\/])/i.test(rel) ? rel : dir + sep + rel;
    return "/_f?p=" + encodeURIComponent(abs);
  }

  function render(res, keepScroll) {
    const y = keepScroll ? content.scrollTop : 0;
    current = res;
    title.textContent = res.path;
    document.title = res.name + " - Markdown Viewer";
    doc.innerHTML = res.html;
    doc.querySelectorAll("img").forEach((img) => {
      const u = fileUrl(res.dir, img.getAttribute("src") || "");
      if (u) img.src = u;
    });
    doc.querySelectorAll("pre code").forEach((el) => hljs.highlightElement(el));
    show("doc");
    content.scrollTop = y;
  }

  async function open(path) {
    try {
      render(await go().Open(path), false);
    } catch (e) {
      err.textContent = "No se pudo abrir " + path + ": " + e;
      show("error");
    }
  }

  async function showHome() {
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
  $("nav-open").onclick = pick;
  navRecents.onclick = showHome;
  $("nav-about").onclick = showAbout;
  $("nav-toggle").onclick = () => setCollapsed(!appEl.classList.contains("collapsed"));
  document.addEventListener("keydown", (e) => {
    if (e.key === "F5") { e.preventDefault(); return; }
    if (!(e.ctrlKey || e.metaKey) || e.shiftKey || e.altKey) return;
    const k = e.key.toLowerCase();
    const items = document.querySelectorAll("#sidebar .navitem");
    if (k === "o") { e.preventDefault(); pick(); }
    else if (k === "r") { e.preventDefault(); navRecents.click(); }
    else if (k === "b") { e.preventDefault(); $("nav-toggle").click(); }
    else if (/^[1-9]$/.test(k) && items[k - 1]) { e.preventDefault(); items[k - 1].click(); }
  });
  $("btn-clear").onclick = async () => { await go().ClearRecents(); showHome(); };

  // Enlaces: externos al navegador, .md relativos dentro de la app.
  document.addEventListener("click", (e) => {
    const a = e.target.closest && e.target.closest("#doc a[href], #about a[href]");
    if (!a) return;
    const href = a.getAttribute("href");
    if (href.startsWith("#")) return;
    e.preventDefault();
    if (/^(https?|mailto):/i.test(href)) {
      window.runtime.BrowserOpenURL(href);
    } else if (current && /\.(md|markdown)([?#]|$)/i.test(href)) {
      const u = fileUrl(current.dir, href);
      if (u) open(decodeURIComponent(u.slice("/_f?p=".length)));
    }
  });

  window.addEventListener("DOMContentLoaded", async () => {
    try { setCollapsed(localStorage.getItem("collapsed") === "1"); } catch (_) {}
    window.runtime.EventsOn("file-updated", (res) => render(res, true));
    const initial = await go().Initial();
    if (initial) open(initial); else showHome();
  });
})();

