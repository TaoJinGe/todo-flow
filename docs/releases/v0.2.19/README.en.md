[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.ja.md)

# Todo Flow v0.2.19

The task detail is now just title, date and body, and the body holds checkable todo lines directly; five unreachable components were deleted.

## What's new

- **Todo lines inside the body**: the detail is now a document — title on top, free-form body in the middle, and indented checkable lines underneath where ticking a box completes that item. A trailing "+ Add subtask" row lets you keep typing, and Enter adds the next line, as if you were writing one note.

## Fixes

- **The "More" section is gone**: the previous release had folded reminders, attachments and list/priority/quadrant/tags into "More", but those were redundant entries (priority, move-to-list and dates already live in the context menu). The whole block is removed and the modal now has exactly four parts.
- **Deleted unreachable components**: `ReminderList`, `AttachmentList`, `DetailSchedule`, `TagPicker` and `TimePickerPopover` had zero references and were removed, together with their imports and state in `TaskDetail`.

## Improvements

- The modal title is the board task's own title, editable in place.
- Todo lines are indented to align with the body, reading as part of the same document rather than a separate "subtasks" section.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.19-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.19-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.19-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.19-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.18 or earlier: install over the existing version; data is untouched.
- **Capability change**: reminders, attachments, tags and quadrants lost their settings UI along with the deleted components, so they can no longer be created or edited in the app. The data model, sync protocol and any existing data are unchanged and fully preserved; tell me if you want any of them back and I can attach it to the context menu.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- The detail panel measures four children: `["title-block","due-row","notes-input","checklist"]`, and `.more-toggle` no longer exists.
- Inline add works: click "Add subtask", type a title, press Enter, and a new checkable line appears under the body; it was then deleted so the test data is clean.
- Layout: the checklist measures `x=507 w=522` and its input `x=539 w=486`, both inside the modal.
- Repository scan: no orphaned files under `views/`; the five deleted components now have zero references under `src`.
- `vue-tsc`, 61 vitest tests, the production build and `go vet` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.19; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.19)
