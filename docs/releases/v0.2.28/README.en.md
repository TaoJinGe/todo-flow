[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.ja.md)

# Todo Flow v0.2.28

The edit modal is rebuilt: the title is no longer capped at one line and sizes itself against the modal height, the body always keeps a guaranteed slice of space, and the body becomes a mixed text-plus-subtask document where a `+` at the start of a row inserts a todo.

## What's new

- **Mixed body editing**: the body is no longer "a block of text followed by a list of subtasks" but one document, with text paragraphs and subtask rows interleaved in order. Every row starts with a faint `+` that **inserts a subtask right after that row**; clicking the space beside it starts writing body text.
- **Insert and focus**: a new subtask is created, focused and its placeholder title selected, so typing replaces it immediately.
- **Subtasks edited in place**: tick, rename and delete happen inside the row, in the same order they render.

## Improvements

- **No line limit on the title**: the title input grows with its content and wraps immediately, instead of showing a single clipped line.
- **The body is always visible**: the title area caps itself against the modal (`flex: 0 1 auto` + `min-height: 0` + inner scrolling) while the body keeps `min-height: 128px` (about five to six lines). Measured with a 540-character title: title area 426px and scrollable, body still 128px.
- **Short titles keep the body right beneath**: with one or two title lines the body sits directly under it instead of being pushed to the bottom by a fixed-height title area (title 34px, body immediately below).
- **Scrollbars on demand**: both the title and body areas reuse the hover-only scrollbar style from v0.2.27.

## Data compatibility

- Subtasks are positioned in the body by an invisible `[[tf:<id>]]` marker line that is stripped when exporting CSV; subtasks still export as separate rows with `parentId`, so TickTick compatibility is unchanged.
- Opening an older task that already has subtasks appends them to the end of the body, so no migration script is needed.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.28-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.28-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.28-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.28-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.27 or earlier: install over the existing version; data is untouched.
- The subtask markers live only in the local notes field and are stripped on export; the sync protocol and TickTick compatibility are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Short title (34px): title area 34px, body 520px, body directly under the title.
- Long title (238px): title area 246px and body 308px, both fully visible.
- Very long title (540px): title area 426px with `scrollHeight > clientHeight` (scrollable), body squeezed to exactly **128px** (its `min-height`, about five lines).
- Row `+`: clicking it went from 2 to 3 rows, one subtask row, focus on the new title with the placeholder selected.
- Six new `bodyDoc` unit tests (parse / serialize / insert / remove / strip); the frontend suite now has 67 passing tests.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc` and the real-backup round trip (760 → 760) pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.28)
