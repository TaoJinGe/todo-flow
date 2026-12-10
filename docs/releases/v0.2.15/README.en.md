[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.ja.md)

# Todo Flow v0.2.15

The task detail is drastically simplified — title, date, body and subtasks — and subtasks can be dragged in and out, with tasks now convertible into each other's subtasks.

## What's new

- **Drag a task onto another to make it a subtask**: drop one card onto another and it becomes that card's subtask, adopting the target's list.
- **Drag subtasks out**: drag a subtask row from the detail onto any board column to detach it and turn it back into a standalone task in that list.
- **Drop onto the detail panel**: drag any task (board card or subtask row) onto the detail panel's "Subtasks" area to attach it to the open task.

## Fixes

- **Cards could not be dragged**: an earlier layout rewrite dropped the `@dragstart` / `draggable` bindings on `.drag-item` inside `BoardColumn`, so board cards never started a drag (the handler still existed, it just was not wired). Both are restored, plus a `dragend` to clear the drag state.

## Improvements

- **Minimal detail panel**: it used to stack title, date, notes, subtasks, reminders and attachments, then move-to-list, priority, quadrant and tags. Now it only shows
  - title (editable in place)
  - date
  - body (a borderless textarea that grows with the content)
  - subtasks
  - a collapsed "More" section holding reminders, attachments and list/priority/quadrant/tags
- **No more edit/preview tabs**: the body is one text field that saves as you type (500ms debounce plus save on blur).
- Priority, move-to-list and dates already live in the context menu, so the panel no longer duplicates them.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.15-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.15-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.15-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.15-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.14 or earlier: install over the existing version; data is untouched.
- Reminders, attachments and list/priority/quadrant/tags were not removed — they moved into the "More" section.
- The only data change is the parent/child link, which reuses the existing `parentId` field, so there is no protocol change.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- The panel structure measured `["title-block","due-row","notes-input","subtasks","more-toggle"]`, with the body as `textarea.notes-input`; every other section appears only after expanding "More".
- Card onto card: dragging task A onto task B removes A from the board (it became B's subtask).
- Subtask out: opening B and dragging A's subtask row onto the first column brings A back to the board with `parentId` cleared; the test data was restored.
- `vue-tsc`, 61 vitest tests, the production build, `go vet` and `go test ./app/...` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.15; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware; real mouse drag feel (drag logic was verified with synthetic DragEvents via CDP, not a human drag).

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.15)
