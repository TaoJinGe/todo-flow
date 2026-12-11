[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.ja.md)

# Todo Flow v0.2.20

Subtasks are back on the board: up to three unfinished ones appear indented under their parent card in light grey, not tickable, and only the detail modal can change them.

## What's new

- **Subtask preview on the board**: below each parent card its subtasks appear indented — at most three, only unfinished ones. They are light grey with non-interactive checkboxes; open the card to tick them or see them all.
- **"Add task" bar inside the detail**: under the body the modal now shows the same light grey strip as the board. Click it to type, press Enter to add, and the input stays open so you can add them one after another.

## Fixes

- **Subtasks were invisible on the board**: the board query never fetched them (`includeSubtasks: false`), so they only existed inside the parent's detail. The board now loads them and groups them under their parent.
- **Finished subtasks stay hidden**: once ticked in the modal they disappear from the board preview, while the parent's `done/total` counter stays accurate.

## Improvements

- The subtask counter (e.g. `0/2`) sits in the parent card's meta row, so you can see at a glance how many remain.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.20-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.20-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.20-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.20-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.19 or earlier: install over the existing version; data is untouched.
- The only query change is `includeSubtasks`; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Continuous add: typing and pressing Enter twice in the "Add task" bar produced both subtasks (`["看板预览测试2","看板预览测试1"]`) with the input still open.
- Board: after closing the modal the parent card showed two indented grey rows with non-interactive boxes, and `0/2` in its meta row.
- Cleanup: deleting those two test subtasks removed `.preview` from the card, leaving the test data clean.
- `vue-tsc`, 61 vitest tests, the production build, `go vet` and `go test ./app/...` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.20; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.20)
