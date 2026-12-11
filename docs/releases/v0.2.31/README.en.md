[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.ja.md)

# Todo Flow v0.2.31

The box around the body area is gone — it is a plain typing surface now; rows are decided by Enter (soft wrapping does not count), and only a row's `+` grows a tickable little square.

## Fixes

- **A box appeared around the body editor**: the global `textarea:focus` rule adds an accent border plus a 3px glow, and the body and subtask-title fields never reset it, so any focus drew a box. Both now explicitly reset `border`, `box-shadow`, `background` and `outline`, so a focused line is indistinguishable from plain text.
- **Soft wraps counted as new lines**: a text block used to hold a whole paragraph. Now **only Enter starts a new row** — every line is its own block with its own `+`.

## What's new

- **Enter splits lines**: pressing Enter in the body creates a new empty text row below and focuses it, with the caret in the right place.
- **Backspace merges**: pressing Backspace on an empty row deletes it and puts the caret at the end of the previous row.
- **Row `+` inserts a subtask**: clicking the `+` at the start of a row inserts a subtask row with a checkbox below it; the title is fully selected so typing replaces the placeholder.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.31-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.31-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.31-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.31-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.30 or earlier: install over the existing version; data is untouched.
- The stored format is unchanged (text with `[[tf:id]]` markers); only the rendering is line-based now, and CSV export still strips the markers.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Focus state: the body input reports `border: none / 0px`, `box-shadow: none` and a fully transparent background — no box any more.
- Enter: after typing "第一行正文" and pressing Enter, the row count went from 2 to 3 (tail row included), `.notes-input` count became 2 and focus landed on the new empty row.
- Row `+`: clicking the first row's `+` produced the order `[TEXT, TASK, TEXT]` with a native checkbox (14×14) on the subtask row, focus on its title with the placeholder selected.
- Seven `bodyDoc` unit tests (line parsing, serialising, trailing-blank trimming, insert, remove, export stripping); the frontend suite passes.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc` and the production build pass; GitHub Actions all five jobs green.
- The temporary subtask and body text created during verification were cleaned up and are not left in your data.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.31)
