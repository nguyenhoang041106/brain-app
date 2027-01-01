# Result: brain app 1.0.0

1 January 2027. Everything here was tested with made-up notes only.

## What it does

It asks what you want to do and answers with the fitting tool, one line on it and a button. It understands English and Vietnamese, with or without accents. Search, notes, link map, day page and the report of old facts are in its own window; the other tools open in theirs.

## Tested

| What | How | Result |
|---|---|---|
| Finding the tool | 84 sentences that were put away before the finder was written | First try: right tool on top for 77, among the first three for 83. After some words were added: 82 and 84 |
| Leaving other questions alone | 6 questions that no tool answers, such as the weather | 4 left alone, 2 got a tool that does not fit |
| The notes stay as they are | Vault test lab 1.0.1: 3 kinds of vault, up to about 5,400 files, opened once, twice, again later, nearly empty, with odd names, and stopped in the middle | No file added, changed or removed. The lab skips two situations (notes edited or locked during a change), because the app changes nothing |
| The page | 34 steps in a real browser, in both languages, also in a narrow window | All fine, nothing asked from the internet |
| On Windows | GitHub's Windows machine, Edge, Thonny 5.0.1: see `test-report/Windows.md` | The page passes in Edge. Installed by the installer, opened from the desktop, and every tool opened from the app, one of them by typing and pressing Enter twice. The notes stayed the same |
| The installer 1.1.0 | New install, update from 1.0.0 (on Linux), one undo, stopped in the middle | The app comes and goes cleanly. What it learned stays after an undo |

## Not tested

- The laptop, the real notes, an open Obsidian beside it, notes in OneDrive.
- How the owner says things. The same author wrote the test sentences and the examples in the program, so real questions will do worse at first. What is opened from the list is remembered for the next time.
- Windows with Smart App Control on. The program is not signed.

## Choices

- No AI model. Comparing words is quick, free and works offline. The price is that it can be wrong, so the full list stays below the answer.
- Enter shows the button, a second Enter opens the tool. Nothing opens by surprise.
- The app only reads the notes. A test makes sure that it refuses a place for its own data inside them.
- The finished tools were not copied into it. It starts them where the installer put them.
- No quick capture of new notes, because that would write into the vault.
- It ends by itself after its window is closed. Nothing runs in the background.
- The day page is made by the command centre and stays in English.

## Ideas for a later version

Collect the sentences that led to the wrong tool and add them to `tools.json`.
