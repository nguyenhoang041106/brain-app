# Brain app

One Windows program for a second brain with many small tools. You say what you want to do, in English or Vietnamese, and it shows the fitting tool, one line on what it does, and a button that opens it. It was made for one situation: you come back after two months and remember nothing.

- Search, reading, the link map, the day's page and the report of old facts are inside the window. Everything else opens in its own window.
- It reads the notes and never changes them. Nothing leaves the computer.
- There is no AI in it. It compares the words with example sentences in `tools.json`, forgives typing mistakes and missing accents, and learns from what is opened.
- A tool that is not installed is shown as such.
- It grew out of the Second Brain Explorer.

`docs/Guide.html` is the guide for the person who uses it.

## Build and test

Needs Go 1.27, nothing else.

    sh build.sh                      builds "Brain app.exe"
    go test .                        the tests
    python check/run.py lab EXE      lets the vault test lab look for any change in the notes
    python check/run.py page EXE     walks through the page in Edge (Node)
    python check/run.py real         the whole thing on a test machine: installer, Thonny, every tool opened from the app
    python pack.py                   packs the ZIP, also as the payload of the installer

The workflow `windows.yml` runs all of this on a Windows machine of GitHub.

## Where things are

| File | What it does |
|---|---|
| `tools.json` | the tools: names, one line each, buttons and example sentences in two languages |
| `match.go` | finds the tool for a sentence |
| `ask.go` | the answer to a question: tools, notes and counted parts |
| `tools.go` | finds the installed tools and opens them |
| `pages.go` | lets the command centre and the fact report make their pages, and shows them inside |
| `hints.go` | what waits in Downloads, and what was not done for long |
| `store.go` | the only file that writes, and only into the app's own folder |
| `vault.go`, `search.go`, `links.go`, `render.go`, `check.go` | reading, searching and showing the notes |
| `server.go`, `web/` | the page, on this computer only |
| `installer/` | the Second Brain installer 1.1.0, which brings the app and the twelve tools |

## Add a tool

For one person: "Add something of your own" in the app, which writes `data/my-tools.json`. For everybody: an entry in `tools.json` with a dozen sentences that a person would really say, in both languages. The tests then check that each of its sentences finds it.

## Licences

MIT. The program contains goldmark (MIT) and golang.org/x/text (BSD 3-clause), see `THIRD-PARTY-LICENSES.txt`.
