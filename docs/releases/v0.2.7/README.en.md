[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.ja.md)

# Todo Flow v0.2.7

Frameless windows with a self-drawn title bar, the "Add task" entry moved to the top of each board column, and section names you can rename in place.

## What's new

- **Frameless window with a custom title bar**: on Windows and Linux the system frame is gone and the title bar is drawn by the UI, with minimise, maximise/restore and close buttons in the top-right corner. **Double-clicking the title bar** toggles maximise/restore. macOS keeps the system traffic lights and rounded corners.
- **The close button follows your setting**: clicking the drawn close button behaves exactly like the system X and still obeys "when closing the window" (minimise to tray / quit / ask).
- **Add task pinned to the top**: each board column now has its "Add task" entry above the task list, so long lists no longer require scrolling to the bottom.
- **Rename section in place**: when grouping by section, click a column title to edit the name right there; Enter saves, Esc cancels. System groups (such as "Ungrouped") cannot be renamed.

## Fixes

- No bug fixes in this release.

## Improvements

- Board column styles moved into a dedicated stylesheet, shrinking `BoardColumn` and `BoardView` noticeably and making future maintenance easier.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.7-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.7-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.7-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.7-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.6 or earlier: install over the existing version; data is untouched.
- With the frameless window, the drag area is the top title bar; if you find a spot where the window cannot be dragged, please report where.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Real launch screenshot confirms: no system frame, a self-drawn title bar with three window buttons, the "Todo" title and the left rail all render correctly.
- Each column shows "Add task" at the top; in section mode clicking a column title starts in-place rename.
- `go vet`, `go test ./...`, `gofmt`, `actionlint`, `vue-tsc`, 61 vitest tests, the frontend production build and 5 cross-compile targets all pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.7; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.7)
