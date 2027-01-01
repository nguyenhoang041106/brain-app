"""Checks of the finished app with the real tools beside it and made-up notes.

    python check/run.py lab|page|real "path of Brain app.exe, for real that of the installer" [seed] [size] [situations]

lab    lets the vault test lab look whether anything in a vault changes while the app does all it can
page   walks through the page in Edge and takes pictures (needs Node)
real   installs everything with the installer, starts the app by its shortcut, types a question as a person
       would and opens every tool from the app. Only for a test machine: it writes into your Documents folder.
visit  is started by lab: opens one vault and asks for everything once

The tools come from installer/payload. A Python is needed here as on the laptop.
"""
import glob
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.parse
import urllib.request
import zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
WORK = os.path.join(os.environ.get("RUNNER_TEMP") or tempfile.gettempdir(), f"Thư mục thử {os.getpid()}")
TOOLS = {"Command centre": "command-centre", "Fact freshness": "fact-freshness", "Money cockpit": "money-cockpit", "Safe-edit guard": "safe-edit-guard",
         "Advisor panel": "advisor-panel", "Shared desk": "shared-desk", "Parts brain": "parts-brain", "Digital understudy": "digital-understudy", "Vault test lab": "vault-test-lab",
         "Future simulator": "Future Simulator", "Life archive importer": "Life Archive Importer", "Book of your year": "book-of-your-year"}
bad = []


def check(ok, what, more=""):
    print(("ok    " if ok else "WRONG ") + what + ("" if ok or not more else "\n" + str(more)[:4000]), flush=True)
    if not ok:
        bad.append(what)
    return ok


def kit(to):
    """A folder as the installer makes it, with every tool in it."""
    for name, file in TOOLS.items():
        t = os.path.join(WORK, "unzipped", name)
        zipfile.ZipFile(glob.glob(os.path.join(ROOT, "installer", "payload", file + "-*.zip") if "-" in file else os.path.join(ROOT, "installer", "payload", file + " *.zip"))[0]).extractall(t)
        shutil.copytree(os.path.join(t, os.listdir(t)[0]), os.path.join(to, "Programs", name))
    os.makedirs(os.path.join(to, "Installer"))
    open(os.path.join(to, "Installer", "Second Brain installer.exe"), "w").close()
    return to


def start(program, home, tools, data):
    p = subprocess.Popen([program, "-no-window", "-home", home, "-tools", tools, "-data", data], stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    for _ in range(100):  # the address is also in the app's own folder, because a window program prints nothing on Windows
        try:
            host = open(os.path.join(data, "running.json"), encoding="utf-8").read().strip()
            urllib.request.urlopen(urllib.request.Request(f"http://{host}/api/hello", headers={"X-Explorer": "1"}), timeout=2).read()
            return p, f"http://{host}/"
        except (OSError, ValueError):
            time.sleep(0.1)
    p.kill()
    raise SystemExit("the app did not start")


def ask(address, path, body=None):
    r = urllib.request.Request(address + "api/" + path, headers={"X-Explorer": "1"}, data=None if body is None else json.dumps(body).encode())
    return json.load(urllib.request.urlopen(r, timeout=150))


def visit(program, tools, vault, data):
    """Everything the app does with a vault, once."""
    home = os.path.dirname(data)
    shutil.rmtree(data, ignore_errors=True)
    p, address = start(program, home, tools, data)
    try:
        ask(address, "open", {"Path": vault})
        notes = ask(address, "notes")
        for n in notes[::1 + len(notes) // 300]:  # the app looks at every file anyway each time it is asked
            ask(address, "note?path=" + urllib.parse.quote(n["Path"]))
        for q in ("links", "check?days=30", "state", "hints", "search?q=the", "search?q=" + urllib.parse.quote("trạm đo"), "ask?q=" + urllib.parse.quote("có điện trở 10k không")):
            ask(address, q)
        for page in ("centre", "freshness", "centre"):
            r = ask(address, f"page?id={page}&new=1")
            if r["Problem"] or not r["File"]:
                print("PAGE", page, r)
                sys.exit(3)
        print(len(notes), "notes read")
    finally:
        p.kill()
        p.wait()


def lab(program, seed="1", size="normal", *only):
    tools = kit(os.path.join(WORK, "tools"))
    here = os.path.join(tools, "Programs", "Vault test lab", "vault_test_lab.py")
    me = os.path.abspath(__file__)
    began = time.time()
    r = subprocess.run([sys.executable, here, "try", os.path.join(WORK, "trial"), "--seed", seed, "--size", size, "--rules", os.path.join(ROOT, "upgrade-rules.json"), *(["--only", *only] if only else []),
                        "--run", f'"{sys.executable}" "{me}" visit "{program}" "{tools}" "{{vault}}" "{{work}}/data"'], capture_output=True, timeout=900, cwd=WORK)
    said = (r.stdout + r.stderr).decode("utf-8", "replace")
    check(r.returncode == 0, f"vault test lab, seed {seed}, size {size}, {' '.join(only) or 'every situation'}: code {r.returncode}, {time.time() - began:.0f} s", said[-4000:])
    print(said[-700:], flush=True)


def page(program):
    home = os.path.join(WORK, "Nguyễn Hoàng")
    tools, data, vault = kit(os.path.join(home, "Documents", "Second Brain tools")), os.path.join(home, "data"), os.path.join(home, "Documents", "Second Brain")
    subprocess.run([sys.executable, os.path.join(tools, "Programs", "Vault test lab", "vault_test_lab.py"), "make", os.path.join(WORK, "made")], check=True, stdout=subprocess.DEVNULL)
    shutil.copytree(os.path.join(WORK, "made", "Made-up vault"), vault)
    os.makedirs(os.path.join(vault, "wiki", "parts"), exist_ok=True)
    with open(os.path.join(vault, "wiki", "parts", "Resistor 10k.md"), "w", encoding="utf-8") as f:
        f.write("---\ntags:\n  - part\npart: Resistor 10k\nhave: 25\nplaces:\n  - Box 1\n---\n\n# Resistor 10k\n")
    os.makedirs(os.path.join(home, "Downloads"))
    with open(os.path.join(home, "Downloads", "plan.json"), "w", encoding="utf-8") as f:
        json.dump({"format": "edit-plan", "title": "Tidy the log", "notes": [{}, {}]}, f)
    p, address = start(program, home, tools, data)
    try:
        ask(address, "open", {"Path": vault})
        r = subprocess.run(["node", os.path.join(ROOT, "check", "page.mjs"), address, os.path.join(ROOT, "pictures")], timeout=200)
        check(r.returncode == 0, "the walk through the page")
    finally:
        p.kill()


def real(installer):
    import importlib.util
    spec = importlib.util.spec_from_file_location("installer_check", os.path.join(ROOT, "installer", "check", "run.py"))
    w = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(w)  # its ways to look at a Windows machine
    w.PICTURES, w.bad = os.path.join(ROOT, "pictures"), bad
    subprocess.run(["reg", "add", r"HKLM\SOFTWARE\Policies\Microsoft\Edge", "/v", "HideFirstRunExperience", "/t", "REG_DWORD", "/d", "1", "/f"], check=True, capture_output=True)
    documents, desktop = [x.strip() for x in w.shell("[Environment]::GetFolderPath('MyDocuments'); [Environment]::GetFolderPath('Desktop')").split("\n")[:2]]
    vault, tools = os.path.join(documents, "Second Brain"), os.path.join(documents, "Second Brain tools")
    made = os.path.join(WORK, "made")
    subprocess.run([sys.executable, os.path.join(kit(os.path.join(WORK, "kit")), "Programs", "Vault test lab", "vault_test_lab.py"), "make", made], check=True, stdout=subprocess.DEVNULL)
    shutil.copytree(os.path.join(made, "Made-up vault"), vault)
    before = w.tree(vault)
    r = subprocess.run([installer, "-vault", vault, "-install", "all"], timeout=300)
    links = {x["Name"]: x for x in w.links(desktop)}
    if not check(r.returncode == 0 and "Brain app.lnk" in links, f"the installer puts everything there: code {r.returncode}", links):
        return
    check(links["Brain app.lnk"]["Target"] == os.path.join(tools, "Programs", "Brain app", "Brain app.exe"), "the shortcut on the desktop leads to the app")

    old = {p["ProcessId"] for p in w.processes("msedge.exe")}
    os.startfile(os.path.join(desktop, "Brain app.lnk"))
    seen = w.until(lambda: [p for p in w.processes("msedge.exe") if p["ProcessId"] not in old and "--app=http://127.0.0.1:" in (p["CommandLine"] or "")], 40)
    if not check(bool(seen), "the app opens its window"):
        return w.screen("no window")
    address, edge = seen[0]["CommandLine"].split("--app=")[1].split('"')[0].split(" ")[0].split("#")[0], seen[0]["ProcessId"]
    time.sleep(5)
    w.screen("1 first look")
    s = ask(address, "state")
    check(s["Folder"] == vault, "it knows the notes from the installer", s["Folder"])
    away = [t["name"] for t in s["Tools"] if t["state"] != "ready"]
    check(not away, "every tool is ready", s["Tools"])

    def opens(what, do, name="pythonw.exe"):
        """Does it, and waits for a new window or a new page."""
        old = {p["ProcessId"] for p in w.processes(name)}
        pages = {p["Title"] for p in w.processes("msedge.exe")}
        do()
        new = lambda: [p for p in w.processes(name) if p["ProcessId"] not in old and (p["Title"] or name == "LifeArchiveImporter.exe")]  # noqa: E731
        got = w.until(lambda: new() or [p for p in w.processes("msedge.exe") if p["Title"] and p["Title"] not in pages and "New tab" not in p["Title"]], 40)
        time.sleep(2.5)
        w.screen("tool " + what)
        check(bool(got), f"{what} opens: " + (got[0]["Title"] if got else ""), w.processes(name) + w.processes("msedge.exe"))
        for p in w.processes(name):
            if name != "msedge.exe" and p["ProcessId"] not in old:
                w.kill(p["ProcessId"])

    # As a person does it: type, read, press Enter twice.
    def typed():
        w.shell("$s=New-Object -ComObject WScript.Shell; $null=$s.AppActivate([int]$env:P); Start-Sleep -Milliseconds 800; $s.SendKeys('do i have a 10k resistor'); Start-Sleep -Seconds 2; $s.SendKeys('{ENTER}'); Start-Sleep -Seconds 1", P=edge)
        w.screen("2 typed")
        w.shell("$s=New-Object -ComObject WScript.Shell; $s.SendKeys('{ENTER}')")
    opens("Parts brain by typing and Enter", typed)
    check(ask(address, "ask?q=" + urllib.parse.quote("do i have a 10k resistor"))["Tools"][0]["ID"] == "parts", "the same tool is still first")

    for t in s["Tools"]:
        if t["kind"] not in ("inside", "say") and t["id"] != "parts":
            opens(t["name"], lambda t=t: ask(address, "start", {"ID": t["id"]}), {"importer": "LifeArchiveImporter.exe"}.get(t["id"], "pythonw.exe"))
    for p in w.processes("Second Brain installer.exe"):
        w.kill(p["ProcessId"])  # opened by the app just now
    for page in ("centre", "freshness"):
        r = ask(address, f"page?id={page}&new=1")
        check(r["File"] and not r["Problem"], f"the page of {page} is made with the Python of Thonny", r)
    check(w.tree(vault) == before, "the notes are as they were after every tool was opened")

    r = subprocess.run([installer, "-undo", "tools"], timeout=120)
    check(r.returncode == 1 and os.path.exists(os.path.join(tools, "Programs", "Brain app", "Brain app.exe")), f"an undo stops while the app is open: code {r.returncode}")
    w.kill(edge)
    check(bool(w.until(lambda: not w.processes("Brain app.exe"), 45)), "the app ends after its window is closed")
    r = subprocess.run([installer, "-go-on"], timeout=120)
    left = sorted(x for x in w.tree(tools) if not x.startswith(("Installer", os.path.join("Programs", "Life archive importer", "Settings"))))  # the importer wrote those when it was opened; he may have changed them
    check(r.returncode == 0 and left == [os.path.join("Programs", "Brain app", "data", "settings.json")], f"the undo goes on and leaves only what the app learned: code {r.returncode}", left)
    check(not [x for x in w.links(desktop) if x["Name"].startswith(("Brain app", "Second Brain tools"))], "the shortcuts on the desktop are gone")
    check(w.tree(vault) == before, "the notes are as they were at the end")


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    if sys.argv[1] == "visit":
        visit(*sys.argv[2:])
        sys.exit()
    os.makedirs(WORK, exist_ok=True)
    {"lab": lab, "page": page, "real": real}[sys.argv[1]](os.path.abspath(sys.argv[2]), *sys.argv[3:])
    print("\n" + (f"{len(bad)} wrong: " + "; ".join(bad) if bad else "everything is fine"))
    sys.exit(bool(bad))
