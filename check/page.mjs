// Walks through the page as a person would: node check/page.mjs http://127.0.0.1:PORT/ [folder for pictures]
// The app must run with every tool beside it and with the made-up notes of check/run.py.
import fs from "node:fs";
import { edge, sleep } from "./edge.mjs";
const [base, pictures] = process.argv.slice(2);
const { send, say, shot, open, close, wrong, asked } = await edge(170000);
let bad = 0;
const ok = (c, what, more = "") => { console.log((c ? "ok    " : "WRONG ") + what + (c ? "" : "\n      " + JSON.stringify(more))); if (!c) bad++; };
const picture = async n => { if (pictures) { fs.mkdirSync(pictures, { recursive: true }); await shot(`${pictures}/${n}.png`); } };
// until waits for a page to say yes, and gives back the last answer.
const until = async (e, most = 15000) => { let v; for (const end = Date.now() + most; Date.now() < end; await sleep(100)) if (v = await say(e)) return v; return v; };
const key = async (k, code) => { for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: k, code: k, windowsVirtualKeyCode: code, ...(k === "Enter" && type === "keyDown" ? { text: "\r" } : {}) }); };
const ask = async text => {
  await say(`$("ask").focus(); $("ask").select()`);
  await send("Input.insertText", { text });
  return until(`$("answers").dataset.for === ${JSON.stringify(text)} && !$("answers").hidden && [...$("answers").querySelectorAll(".card")].map(c => c.dataset.tool).join() + "|" + $("answers").innerText`);
};
const visible = `["home","start","app","map","page","check"].filter(i => !$(i).hidden).join()`;

await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 860, deviceScaleFactor: 1, mobile: false });
await open(base);
ok(await until(`typeof state === "object" && $("all").children.length > 0`), "the first page comes up");
await say(`fetch("/api/lang", {method: "POST", headers: {"X-Explorer": "1"}, body: '{"Lang":"en"}'}).then(() => location.reload())`);
await sleep(600);
ok(await until(`typeof state === "object" && $("all").children.length > 0 && document.activeElement === $("ask")`), "you can type at once");
ok(await say(`state.Tools.length === 15 && state.Tools.every(t => t.state === "ready")`), "all 15 tools are ready", await say(`state.Tools.filter(t => t.state !== "ready").map(t => t.id + " " + t.state).join()`));
ok(await until(`!$("day").hidden && $("day").querySelector(".head a")?.textContent`, 30000), "the first thing of today is on the first page", await say(`$("day").innerText`));
ok(/plan/.test(await until(`$("hints").innerText`)), "a plan of Claude in Downloads is mentioned", await say(`$("hints").innerText`));
await picture("1 home");

for (const [text, tool] of [["do i have a 10k resistor", "parts"], ["what should I do today", "centre"], ["undo what claude did to my notes", "guard"], ["tuần này còn hạn nộp gì", "centre"], ["hom nay tieu bao nhieu tien", "money"],
  ["should I take this internship", "panel"], ["leave a task for claude for tonight", "desk"], ["luyện trả lời phỏng vấn", "understudy"], ["put the tools back the way they were", "installer"], ["which notes contradict each other", "freshness"]]) {
  const got = await ask(text) || "";
  ok(got.startsWith(tool), `"${text}" finds ${tool}`, got.slice(0, 200));
}
const part = await ask("do I have a 10k resistor");
ok(/25, Box 1/.test(part) && part.indexOf("Box 1") < part.indexOf("Open my parts"), "how many there are and where comes before the tool", part);
await picture("2 question");
await ask("play some jazz");
ok(await until(`/No tool/.test($("answers").innerText) && [...$("answers").querySelectorAll("button")].length`), "a question that no tool fits says so", await say(`$("answers").innerText`));
await picture("3 nothing fits");

await ask("what is due this week");
await key("Enter", 13);
ok(await until(`document.activeElement.closest?.(".card.big")?.dataset.tool === "centre" && ${visible} === "home"`), "Enter goes to the button and opens nothing yet", await say(`document.activeElement.outerHTML.slice(0, 200)`));
await key("Enter", 13);
ok(await until(`${visible} === "page" && !$("frame").hidden && $("frame").contentDocument?.querySelector(".first")`, 30000), "the second Enter shows the day", await say(visible));
await sleep(300); await picture("4 day");
ok(await say(`getComputedStyle($("frame").contentDocument.body).fontSize && $("frame").contentDocument.fonts.size >= 0 && $("frame").clientHeight > 500`), "the day fills the window");
await say(`[...$("frame").contentDocument.querySelectorAll("a")].find(a => a.getAttribute("href").startsWith("obsidian:")).click()`);
ok(await until(`${visible} === "app" && $("note").querySelector(".body")`), "a name on that page opens the note in here", await say(`location.hash`));
await picture("5 note");

await say(`location.hash = "#facts"`);
ok(await until(`${visible} === "page" && !$("frame").hidden && /Freshness/.test($("frame").contentDocument?.body?.innerText || "")`, 30000), "the facts are checked", await say(`$("page-trouble").innerText`));
ok(await say(`getComputedStyle($("frame").contentDocument.querySelector("label")).display === "none"`), "the search box that cannot work there is hidden");
await picture("6 facts");
await say(`location.hash = "#check"`);
ok(await until(`${visible} === "check" && $("old").rows.length > 1`), "old notes and broken links are listed");
await say(`location.hash = "#map"`);
ok(await until(`${visible} === "map" && $("map-box").querySelector("canvas, svg")`), "the map is drawn");
await sleep(800); await picture("7 map");
await say(`location.hash = "#notes"; $("search").value = "pid"; $("search").oninput()`);
ok(await until(`$("list").querySelectorAll("a.hit").length > 0`), "the notes can be searched on their own page");

await say(`location.hash = ""`);
await until(`${visible} === "home"`);
await say(`$("ask").value = ""; answer(); [...document.querySelectorAll("#langs button")][1].click()`);
ok(await until(`/Bạn muốn làm gì/.test($("ask-label").textContent) && /Hôm nay/.test($("views").textContent)`), "everything turns Vietnamese");
await sleep(500); await picture("8 vietnamese");
const english = await say(`[...document.querySelectorAll("#home h2, #home summary, #home button, #own span, #foot, #tries")].map(e => e.textContent).filter(t => /\\b(the|your|open|find|with|what)\\b/i.test(t)).join(" / ")`);
ok(!english, "no English words are left behind", english);
await send("Emulation.setEmulatedMedia", { features: [{ name: "prefers-color-scheme", value: "dark" }] });
await send("Emulation.setDeviceMetricsOverride", { width: 420, height: 800, deviceScaleFactor: 1, mobile: false });
await sleep(300);
ok(await say(`document.documentElement.scrollWidth <= 420 && $("home").scrollWidth <= $("home").clientWidth`), "a narrow window needs no scrolling sideways");
await picture("9 dark and narrow");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 860, deviceScaleFactor: 1, mobile: false });
await say(`[...document.querySelectorAll("#langs button")][0].click()`);
await until(`/What do you/.test($("ask-label").textContent)`);

// A tool of his own.
await say(`$("own").open = true; const f = $("own-form"); f.name.value; f.elements.name.value = "Hanoi junction"; f.elements.does.value = "Traffic at a crossing in the city"; f.elements.words.value = "xe máy, motorbikes"; f.elements.say.value = "Show me the junction"; f.requestSubmit()`);
ok(await until(`state.Tools.some(t => t.mine)`), "a tool of your own can be added", await say(`$("own-error").textContent`));
const mine = await ask("motorbikes at the crossing") || "";
ok(mine.startsWith("mine:hanoi junction"), "and is found like the others", mine);
await say(`$("answers").querySelector(".card .quiet").click()`);
ok(await until(`!state.Tools.some(t => t.mine)`), "and can be taken off again");

const real = wrong.filter(w => !/sandboxed/.test(w)); // the pages of the two tools hold a script that is not run on purpose
ok(!real.length, "no errors in the page", real);
const outside = [...asked].filter(u => !u.startsWith(base));
ok(!outside.length, "nothing was asked from the internet", outside);
await close();
console.log(bad ? `${bad} wrong` : "all fine");
process.exit(bad ? 1 : 0);
