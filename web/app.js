"use strict";

const $ = (id) => document.getElementById(id);
let notes = [];     // every note, for the list
let searching = 0;  // number of the latest search, so late answers are dropped
let opening = 0;    // number of the latest view
let state;          // what the app knows: the folder, the tools, the language

async function api(url, body) {
  let res;
  try {
    res = await fetch(url, {
      method: body ? "POST" : "GET",
      headers: { "X-Explorer": "1" },
      body: body && JSON.stringify(body),
    });
  } catch {
    throw new Error(t("stopped"));
  }
  const data = await res.json();
  if (!res.ok) throw new Error(data.Error);
  return data;
}

// el makes an element. Text is always set as text, never as HTML.
function el(tag, props = {}, ...children) {
  const e = Object.assign(document.createElement(tag), props);
  e.append(...children);
  return e;
}

const linkTo = (path) => "#/" + path.split("/").map(encodeURIComponent).join("/");
const currentPath = () => {
  try { return location.hash.startsWith("#/") ? decodeURIComponent(location.hash.slice(2)) : ""; } catch { return ""; }
};
const mapOf = (path) => "#map/" + linkTo(path).slice(2);
const folderOf = (path) => path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "";

// noteFromObsidian gives the path of the note that an obsidian:// link means.
function noteFromObsidian(link) {
  try {
    const u = new URL(link), file = u.searchParams.get("file");
    if (u.protocol !== "obsidian:" || !file) return "";
    return notes.find((n) => n.Path === file || n.Path === file + ".md")?.Path || "";
  } catch { return ""; }
}

async function begin() {
  state = await api("/api/state");
  lang = state.Lang || (navigator.language.toLowerCase().startsWith("vi") ? "vi" : "en");
  putTexts();
  notes = state.Folder ? await api("/api/notes") : [];
  await fillList();
  await show();
}

function showStart() {
  document.title = t("startTitle");
  $("suggestions").replaceChildren(...state.Suggestions.map((s) => {
    const b = el("button", {}, el("strong", { textContent: s.Label === "*sample" ? t("sample") : s.Label }), el("small", { textContent: s.Path }));
    b.onclick = () => openFolder(s.Path);
    return b;
  }));
}

async function openFolder(path) {
  $("open-error").textContent = "";
  try {
    await api("/api/open", { Path: path });
    $("search").value = "";
    $("day").replaceChildren();
    history.replaceState(null, "", "/");
    await begin();
    $("ask").focus();
  } catch (e) {
    $("open-error").textContent = e.message;
  }
}

async function fillList() {
  const mine = ++searching;
  const query = $("search").value.trim();
  try {
    if (!query) {
      listNotes(state.Problems);
    } else {
      const hits = await api("/api/search?q=" + encodeURIComponent(query));
      if (mine !== searching) return;
      listHits(hits);
    }
    markCurrent();
  } catch (e) {
    if (mine === searching) $("status").replaceChildren(el("span", { className: "error", textContent: e.message }));
  }
}

function listNotes(problems) {
  const status = [many(notes.length, "notes")];
  if (problems.length) {
    status.push(el("span", { className: "error", title: problems.join("\n"),
      textContent: t("unread", many(problems.length, "files"), problems[0]) }));
  }
  $("status").replaceChildren(...status);
  const groups = new Map();
  for (const n of notes) {
    const f = folderOf(n.Path);
    if (!groups.has(f)) groups.set(f, []);
    groups.get(f).push(n);
  }
  const rows = [];
  for (const f of [...groups.keys()].sort((a, b) => a.localeCompare(b, "vi"))) {
    if (f) rows.push(el("h2", { textContent: f.replaceAll("/", " / ") }));
    const group = groups.get(f).sort((a, b) => a.Title.localeCompare(b.Title, "vi", { numeric: true }));
    rows.push(...group.map((n) => el("a", { href: linkTo(n.Path), textContent: n.Title, title: n.Path })));
  }
  $("list").replaceChildren(...rows);
}

function listHits(hits) {
  const most = 200; // the app sends text for this many
  $("status").textContent = !hits.length ? t("foundNone")
    : hits.length > most ? t("foundMost", many(hits.length, "notes"), most) : t("found", many(hits.length, "notes"));
  $("list").replaceChildren(...hits.slice(0, most).map((h) => {
    const text = el("span");
    for (const s of h.Snippet || []) text.append(s.Hit ? el("mark", { textContent: s.Text }) : s.Text);
    return el("a", { className: "hit", href: linkTo(h.Path) },
      el("strong", { textContent: h.Title }), el("small", { textContent: h.Path }), text);
  }));
  $("list").scrollTop = 0;
}

function markCurrent() {
  const here = linkTo(currentPath()), view = viewOf();
  for (const a of $("views").querySelectorAll("a")) a.classList.toggle("on", a.getAttribute("href") === "#" + view || view === "check" && a.getAttribute("href") === "#facts");
  for (const a of $("list").querySelectorAll("a")) {
    if (a.getAttribute("href") === here) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  }
}

// viewOf says what the address asks for.
function viewOf() {
  const h = location.hash;
  if (h.startsWith("#/") || h === "#notes") return "notes";
  if (h === "#map" || h.startsWith("#map/")) return "map";
  return ["#today", "#facts", "#check", "#folder"].includes(h) ? h.slice(1) : "";
}

async function show() {
  const mine = ++opening;
  let view = viewOf();
  if (!state.Folder && view) view = "folder"; // everything but the first page needs the notes
  $("home").hidden = view !== "";
  $("start").hidden = view !== "folder";
  $("app").hidden = view !== "notes";
  $("map").hidden = view !== "map";
  $("check").hidden = view !== "check";
  $("page").hidden = view !== "today" && view !== "facts";
  markCurrent();
  await ({ "": showHome, folder: showStart, notes: showNote, map: showMap, check: showCheck, today: showPage, facts: showPage })[view](mine);
}

// showPage shows what another tool wrote about the notes.
async function showPage(mine) {
  const today = viewOf() === "today", id = today ? "centre" : "freshness", tool = toolOf(id);
  document.title = t(today ? "pageToday" : "pageFacts");
  $("page-title").textContent = document.title;
  $("page-check").hidden = today;
  $("page-new").hidden = tool.state !== "ready";
  $("frame").hidden = true;
  $("page-trouble").replaceChildren();
  $("page-about").textContent = tool.state === "ready" ? t("pageWorking") : "";
  await makePage(mine, id, tool, false);
}

async function makePage(mine, id, tool, again) {
  const frame = $("frame");
  $("page-new").disabled = true;
  try {
    const p = await api(`/api/page?id=${id}${again ? "&new=1" : ""}`);
    if (mine !== opening) return;
    if (p.State !== "ready") $("page-trouble").replaceChildren(el("p", { textContent: t(p.State === "python" ? "python" : "pageMissing", tool.name) }), ...(p.State === "missing" ? [card(tool)] : []));
    else if (p.Problem) $("page-trouble").replaceChildren(el("p", { className: "error", textContent: t("pageTrouble", tool.name) }), el("pre", { textContent: p.Problem }));
    else $("page-trouble").replaceChildren();
    $("page-about").textContent = p.File ? t("pageMade", new Date(p.Made).toLocaleString(lang, { dateStyle: "medium", timeStyle: "short" }), tool.name) : "";
    frame.hidden = !p.File;
    if (!p.File) return;
    frame.title = document.title;
    frame.onload = () => {
      // Scripts do not run in there, so a click is handled here.
      const find = frame.contentDocument?.querySelector('label[for="find"]');
      if (find) find.style.display = "none"; // the search box in there is a script too
      frame.contentDocument?.addEventListener("click", (e) => {
        const a = e.target.closest("a");
        if (!a || a.getAttribute("href").startsWith("#")) return;
        e.preventDefault();
        const path = noteFromObsidian(a.getAttribute("href"));
        if (path) location.hash = linkTo(path);
      });
    };
    frame.src = `/page/${id}?${Date.parse(p.Made)}`;
  } catch (e) {
    if (mine === opening) $("page-trouble").replaceChildren(el("p", { className: "error", textContent: e.message }));
  } finally {
    $("page-new").disabled = false;
  }
}
$("page-new").onclick = () => {
  const id = viewOf() === "today" ? "centre" : "freshness";
  $("page-about").textContent = t("pageWorking");
  makePage(opening, id, toolOf(id), true);
};

let fitMap = () => {};
async function showMap(mine) {
  let center = "";
  try { center = decodeURIComponent(location.hash.slice(5)); } catch { /* show every note */ }
  try {
    const [all, graph] = await Promise.all([api("/api/notes"), api("/api/links")]);
    if (mine !== opening) return;
    const note = all.find((n) => n.Path === center);
    const drawn = drawMap($("map-box"), all, graph.Links, note ? center : "", linkTo);
    fitMap = drawn.fit;
    document.title = note ? note.Title : t("mapTitle");
    $("map-title").textContent = note ? t("mapAround", note.Title) : t("mapTitle");
    $("map-about").replaceChildren(...(note
      ? [t("mapOne"), el("a", { href: "#map", textContent: t("mapAll") })]
      : [(drawn.shown < all.length ? t("mapMost", drawn.shown) : "") + many(all.length, "notes") + ", " + many(drawn.lines, "lines") + t("mapHow")]));
  } catch (e) {
    if (mine === opening) $("map-about").replaceChildren(el("span", { className: "error", textContent: e.message }));
  }
}

async function showCheck(mine) {
  document.title = t("checkTitle");
  $("check-error").textContent = "";
  try {
    const found = await api("/api/check?days=" + $("days").value);
    if (mine !== opening) return;
    const old = found.Outdated, broken = found.Broken;
    $("old-about").textContent = old.length
      ? t("oldAbout", many(old.length, "notes"))
      : t("oldNone");
    $("old").hidden = !old.length;
    $("old").replaceChildren(
      el("tr", {}, ...["oldNote", "oldDate", "oldDays"].map((k) => el("th", { textContent: t(k), scope: "col" }))),
      ...old.map((o) => el("tr", {},
        el("td", {}, el("a", { href: linkTo(o.Path), textContent: o.Title }), el("small", { textContent: o.Path + (o.Status ? t("status", o.Status) : "") })),
        el("td", {}, new Date(o.Date + "T12:00").toLocaleDateString(lang, { dateStyle: "medium" }), el("small", { textContent: t(o.Said ? "inNote" : "fileChanged") })),
        el("td", { textContent: o.Days }))));
    const groups = new Map();
    for (const b of broken) {
      if (!groups.has(b.Path)) groups.set(b.Path, []);
      groups.get(b.Path).push(b);
    }
    $("broken-about").textContent = broken.length
      ? t("brokenAbout", many(broken.length, "links"), many(groups.size, "notes"))
      : t("brokenNone");
    $("broken").replaceChildren(...[...groups.values()].map((g) => el("section", {},
      el("a", { href: linkTo(g[0].Path), textContent: g[0].Title, title: g[0].Path }),
      el("ul", {}, ...g.map((b) => el("li", { textContent: b.Target }))))));
  } catch (e) {
    if (mine === opening) $("check-error").textContent = e.message;
  }
}

async function showNote(mine) {
  const path = currentPath();
  const box = $("note");
  if (!path) {
    document.title = t("navNotes");
    box.replaceChildren(el("p", { className: "about",
      textContent: t(notes.length ? "pick" : "empty") }));
    return;
  }
  try {
    const n = await api("/api/note?path=" + encodeURIComponent(path));
    if (mine !== opening) return;
    document.title = n.Title;
    const when = new Date(n.Modified).toLocaleDateString(lang, { dateStyle: "medium" });
    const body = el("div", { className: "body" });
    body.innerHTML = n.HTML; // made safe by the app: HTML in a note arrives as text
    for (const a of body.querySelectorAll("a.missing")) a.title = t("noNote");
    const props = el("dl", {}, ...(n.Props || []).map((p) =>
      el("div", {}, el("dt", { textContent: p.Key }), el("dd", { textContent: p.Value }))));
    box.replaceChildren(el("p", { className: "about", textContent: t("changed", n.Path, when) }), props, body, linkedFrom(n));
    const obsidian = el("button", { className: "quiet", textContent: t("inObsidian") });
    obsidian.onclick = () => api("/api/obsidian", { Path: n.Path }).catch((e) => box.firstChild.append(el("span", { className: "error", textContent: " " + e.message })));
    box.firstChild.append(el("a", { href: mapOf(n.Path), textContent: t("onMap") }), " · ", obsidian);
  } catch (e) {
    if (mine !== opening) return;
    box.replaceChildren(el("p", { className: "error", textContent: e.message }));
  }
  box.scrollTop = 0;
}

function linkedFrom(n) {
  const from = n.LinkedFrom || [];
  if (!from.length) return el("p", { className: "from", textContent: t("noLinks") });
  return el("section", { className: "from" }, el("h2", { textContent: t("linkedFrom", many(from.length, "notes")) }),
    el("ul", {}, ...from.map((f) => el("li", {}, el("a", { href: linkTo(f.Path), textContent: f.Title, title: f.Path })))));
}

$("open").onsubmit = (e) => { e.preventDefault(); openFolder($("folder").value); };
for (const b of document.querySelectorAll("#langs button")) b.onclick = async () => {
  await api("/api/lang", { Lang: b.dataset.lang });
  $("day").replaceChildren();
  $("own-form").reset();
  await begin();
};
let wait;
$("search").oninput = () => { clearTimeout(wait); wait = setTimeout(fillList, 120); };
$("search").onkeydown = (e) => {
  if (e.key === "Enter") $("list").querySelector("a")?.click();
};
$("note").onclick = (e) => { if (e.target.closest("a.missing")) e.preventDefault(); };
window.onhashchange = show;
$("days").onchange = show;
let resized;
window.onresize = () => { clearTimeout(resized); resized = setTimeout(() => { if (!$("map").hidden) fitMap(); }, 150); };
window.onkeydown = (e) => {
  const typing = e.target.matches?.("input, textarea");
  if ((e.key === "/" && !typing || e.key.toLowerCase() === "k" && (e.ctrlKey || e.metaKey))) {
    e.preventDefault();
    if ($("app").hidden) { location.hash = "#"; setTimeout(() => $("ask").select()); } else $("search").select();
  }
};
// Notes edited in another program, and tools that were just added, show up when you come back to this window.
window.onfocus = async () => {
  if (!state) return;
  try {
    const was = JSON.stringify(state.Tools.map((x) => x.state));
    state = await api("/api/state");
    if (!state.Folder) return;
    notes = await api("/api/notes");
    if (!$("search").value.trim()) await fillList();
    if (!$("check").hidden || !$("home").hidden && !typed() && was !== JSON.stringify(state.Tools.map((x) => x.state))) await show();
  } catch { /* the next click shows the message */ }
};

// While this connection is open the app keeps running. It stops soon after the
// last window closes.
async function stay() {
  for (;;) {
    try {
      const reader = (await fetch("/api/stay", { headers: { "X-Explorer": "1" } })).body.getReader();
      while (!(await reader.read()).done);
    } catch { /* try again: the computer may have been asleep */ }
    await new Promise((done) => setTimeout(done, 2000));
  }
}

stay();
begin().then(() => { if (!$("home").hidden) $("ask").focus(); }).catch((e) => { putTexts(); $("home").hidden = false; $("home-error").textContent = e.message; });
