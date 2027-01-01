"use strict";
// The first page: one box, what fits, and a list of everything.

let said = 0; // number of the latest question, so late answers are dropped

const words = (text) => text?.[lang] || text?.en || "";
const toolOf = (id) => state.Tools.find((x) => x.id === id);

// copy puts words on the clipboard.
async function copy(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const area = el("textarea", { value: text });
    document.body.append(area);
    area.select();
    const done = document.execCommand("copy");
    area.remove();
    return done;
  }
}

const typed = () => $("ask").value.trim();

// card shows one tool: what it is for, one line on what it does, and its button.
function card(tool, big) {
  const note = el("p", { className: "then" });
  note.setAttribute("role", "status");
  const box = el("section", { className: "card" + (big ? " big" : "") + (tool.state === "ready" ? "" : " off") },
    el("h3", { textContent: words(tool.want) }), el("p", { textContent: words(tool.does) }));
  box.dataset.tool = tool.id;
  const act = el("p", { className: "act" });
  const tell = (...text) => { note.replaceChildren(...text); };
  const go = (label, run, quiet) => {
    const b = el("button", { textContent: label, className: quiet ? "quiet" : "" });
    b.onclick = async () => {
      b.disabled = true;
      try { await run(); } catch (e) { tell(el("span", { className: "error", textContent: e.message })); }
      setTimeout(() => { b.disabled = false; }, 700);
    };
    act.append(b);
    return b;
  };
  if (tool.state === "ready" && tool.kind === "say") {
    const say = async (text) => {
      const ok = await copy(text);
      tell(t(ok ? "copied" : "copyFailed"), " ", el("q", { textContent: text }), el("br"), words(tool.first));
      if (ok) api("/api/start", { ID: tool.id, Said: typed() }).catch(() => {});
    };
    go(words(tool.button) || t("askClaude"), () => say(words(tool.say)));
    if (tool.more) go(t("copyOther"), () => say(words(tool.more)), true);
  } else if (tool.state === "ready") {
    go(words(tool.button) || t("ownOpenButton"), async () => {
      await api("/api/start", { ID: tool.id, Said: typed() });
      if (tool.kind === "inside") { location.hash = tool.go; return; }
      tell(t("opening"), " ", words(tool.first));
    });
  } else {
    tell(t(tool.state === "python" ? "python" : "missing"));
    if (tool.state === "missing" && !tool.mine && tool.kind !== "installer") {
      if (toolOf("installer").state === "ready") {
        go(t("missingHow"), async () => { await api("/api/start", { ID: "installer" }); tell(t("opening")); });
      } else {
        tell(t("missing"), " ", t("missingNo"));
      }
    }
  }
  if (tool.mine) go(t("ownRemove"), async () => { await api("/api/mine/remove", { Name: tool.name }); await begin(); }, true);
  if (words(tool.want) !== tool.name) act.append(el("small", { textContent: tool.name }));
  box.append(act, note);
  return box;
}

function noteLine(h) {
  const text = el("span");
  for (const s of h.Snippet || []) text.append(s.Hit ? el("mark", { textContent: s.Text }) : s.Text);
  const a = el("a", { className: "hit", href: linkTo(h.Path) }, el("strong", { textContent: h.Title }));
  if (h.Have) a.firstChild.append(el("b", { className: "have", textContent: h.Have + (h.Places ? ", " + h.Places : "") }));
  a.append(el("small", { textContent: h.Path }), ...(h.Have ? [] : [text]));
  a.onclick = () => { if ($("answers").dataset.search) api("/api/start", { ID: "search", Said: typed() }).catch(() => {}); };
  return a;
}

async function answer() {
  const mine = ++said, q = typed();
  $("home-error").textContent = "";
  $("answers").hidden = !q;
  $("hints").hidden = !!q;
  $("day").classList.toggle("away", !!q);
  if (!q) return;
  try {
    const a = await api("/api/ask?q=" + encodeURIComponent(q));
    if (mine !== said) return;
    const parts = [];
    const notesPart = a.Notes.length ? [el("h2", { textContent: t("notesFound") }), ...a.Notes.map(noteLine)] : [];
    const know = a.Notes.some((n) => n.Have);
    if (a.Tools.length) {
      const tools = [el("h2", { textContent: t(a.Tools[0].Score < .45 ? "mayFit" : "toolsFound") }), ...a.Tools.map((m, i) => card(toolOf(m.ID), i === 0))];
      parts.push(...(know ? [...notesPart, ...tools] : [...tools, ...notesPart]));
    } else {
      parts.push(el("p", { className: "none", textContent: t(a.Notes.length ? "nothingNotes" : "nothing") }), ...notesPart);
      if (a.Maybe.length) parts.push(el("h2", { textContent: t("maybe") }), ...a.Maybe.map((m) => card(toolOf(m.ID))));
      const told = el("span", { className: "told" });
      told.setAttribute("role", "status");
      const b = el("button", { className: "plain", textContent: t("askClaude") });
      b.onclick = async () => {
        const list = state.Tools.filter((x) => x.state === "ready").map((x) => `- ${x.name}: ${words(x.does)}`).join("\n");
        told.textContent = t(await copy(t("forClaude", q, list)) ? "askedClaude" : "copyFailed");
      };
      parts.push(el("p", { className: "act" }, b, told));
    }
    $("answers").replaceChildren(...parts);
    $("answers").hidden = false;
    $("answers").dataset.for = q;
  } catch (e) {
    if (mine === said) $("home-error").textContent = e.message;
  }
}

function showAll() {
  const groups = [...state.Groups];
  if (state.Tools.some((x) => x.mine)) groups.push({ id: "mine", en: t("mineGroup"), vi: t("mineGroup") });
  $("all").replaceChildren(...groups.map((g) => el("section", { className: "group" }, el("h3", { textContent: words(g) }),
    ...state.Tools.filter((x) => x.group === g.id).map((x) => {
      const d = el("details", { className: x.state === "ready" ? "" : "off" }, el("summary", {}, el("span", { textContent: words(x.want) }), ...(x.state === "ready" ? [] : [el("small", { textContent: t("missing") })])));
      d.ontoggle = () => { if (d.open && d.children.length === 1) { const c = card(x); c.querySelector("h3").remove(); d.append(c); } };
      return d;
    }))));
}

const hintText = {
  plan: (h) => t("hintPlan", h.Name || "?", many(h.N, "notes")), export: (h) => t("hintExport", h.Name),
  money: (h) => t("hintMoney", h.Days), facts: (h) => h.Days < 0 ? t("hintFactsNever") : t("hintFacts", h.Days),
};
async function showHints() {
  const list = state.Folder ? await api("/api/hints") : [];
  $("hints").replaceChildren(...list.map((h) => {
    const tool = toolOf(h.Tool);
    const told = el("span", { className: "told" });
    const go = el("button", { className: "plain", textContent: words(tool.button) });
    go.onclick = async () => {
      try {
        await api("/api/start", { ID: tool.id });
        if (tool.kind === "inside") location.hash = tool.go;
        else told.textContent = words(tool.first) || t("opening");
      } catch (e) { told.textContent = e.message; }
    };
    const off = el("button", { className: "quiet", textContent: t("hide") });
    const row = el("div", { className: "hint-row" }, el("span", { textContent: hintText[h.Kind](h) }), go, off, told);
    off.onclick = async () => { await api("/api/hide", { Key: h.Key }); row.remove(); };
    return row;
  }));
}

// The day on the first page is the top of the command centre's page.
async function showDay() {
  const box = $("day"), tool = toolOf("centre");
  box.hidden = !state.Folder || tool.state !== "ready";
  if (box.hidden) return;
  if (!box.children.length) box.replaceChildren(el("h2", { textContent: t("dayTitle") }), el("p", { className: "about", textContent: t("dayWorking") }));
  try {
    const p = await api("/api/page?id=centre");
    if (p.Problem || !p.File) { box.hidden = true; return; }
    const doc = new DOMParser().parseFromString(await (await fetch("/page/centre")).text(), "text/html");
    const first = doc.querySelector(".first > div"), lessons = doc.querySelector(".first > div:nth-child(2)");
    const lines = [...(first?.children || [])].map((c) => [c.tagName, c.textContent.trim(), c.querySelector("a")?.getAttribute("href")]).filter((x) => x[1]);
    if (!lines.length) { box.hidden = true; return; }
    const shown = lines.map(([tag, text, link]) => {
      const path = link && noteFromObsidian(link);
      const inside = path ? el("a", { href: linkTo(path), textContent: text }) : text;
      return el("p", { className: tag === "H1" ? "head" : "about" }, inside);
    });
    const teach = [...(lessons?.querySelectorAll("li, p, a") || [])].filter((e) => !e.querySelector("li, p, a")).map((e) => e.textContent.trim()).filter(Boolean).join(", ");
    box.replaceChildren(el("h2", { textContent: t("dayTitle") }), ...shown,
      ...(teach ? [el("p", { className: "about" }, el("b", { textContent: t("dayLessons") + ": " }), teach)] : []),
      el("p", {}, el("a", { href: "#today", textContent: t("dayOpen") })));
  } catch { box.hidden = true; }
}

async function showHome(mine) {
  document.title = "Brain app";
  const away = state.Away > 14 && !typed();
  $("away").hidden = !away;
  $("away").textContent = away ? t("away", state.Away) : "";
  $("tries").replaceChildren(t("tryThese") + " ", ...t2("tries").flatMap((s, i) => {
    const b = el("button", { className: "try", textContent: s });
    b.onclick = () => { $("ask").value = s; answer(); $("ask").focus(); };
    return i ? [" ", b] : [b];
  }));
  $("folder-missing").hidden = !!state.Folder;
  if (!state.Folder) {
    const b = el("button", { className: "plain", textContent: t("chooseFolder") });
    b.onclick = () => { location.hash = "#folder"; };
    $("folder-missing").replaceChildren(el("p", {}, t("noFolder"), " ", b));
  }
  $("home-error").textContent = state.Trouble;
  const other = el("a", { href: "#folder", textContent: t("footChange") });
  $("foot").replaceChildren(...(state.Folder ? [t("foot", state.Folder), other, el("br")] : []), t("footData", state.Data, state.Version));
  showAll();
  await answer();
  if (mine !== opening) return;
  await Promise.all([showDay(), showHints()]);
}
const t2 = (key) => TEXTS[lang][key];

let askWait;
$("ask").oninput = () => { clearTimeout(askWait); askWait = setTimeout(answer, 150); };
// Enter goes to the button of the tool that fits best, so you read what it does before it opens.
$("ask").onkeydown = async (e) => {
  if (e.key === "Escape") { e.target.value = ""; answer(); return; }
  if (e.key !== "Enter") return;
  e.preventDefault();
  clearTimeout(askWait);
  if ($("answers").dataset.for !== typed()) await answer();
  ($("answers").querySelector(".card.big button") || $("answers").querySelector("a.hit, button"))?.focus();
};
$("own-form").onsubmit = async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  $("own-error").textContent = "";
  try {
    await api("/api/mine", { name: f.get("name"), does: f.get("does"), open: f.get("open"), say: f.get("say"), words: f.get("words").split(",").map((w) => w.trim()).filter(Boolean) });
    e.target.reset();
    $("own").open = false;
    await begin();
    $("all").lastElementChild.scrollIntoView({ block: "center" });
  } catch (err) { $("own-error").textContent = err.message; }
};
