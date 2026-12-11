[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.ja.md)

# Todo Flow v0.2.21

The edit modal follows your four notes: the stray checkbox is gone, the add bar moved above the subtasks, the body scrolls, and the date is an obvious pill.

## What's new

- Nothing new in this release.

## Fixes

- **Redundant checkbox before the title**: the modal's title row carried a round checkbox, which contradicts editing semantics (ticking belongs to the board and list). It is removed; the title is plain text, editable in place.
- **"Add task" bar position**: it sat at the bottom of the subtask list and now sits **above the subtasks**, right under the body, so new items appear beneath it.
- **Long notes had no scrollbar**: the body grew to 420px at most with `overflow: hidden`, so anything longer was clipped and unreachable. It is now capped at 320px and scrolls internally (a scrollbar appears on the right), leaving the modal intact.
- **The date was hard to spot in the modal**: it was 11px grey text and nearly invisible without a date. It is now a bordered pill (the same component the board uses), showing "Set date" when empty, and opens the same date picker so you can set the due date right inside the modal.

## Improvements

- The body gained `word-break`, so very long Chinese or English runs wrap instead of overflowing sideways.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.21-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.21-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.21-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.21-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.20 or earlier: install over the existing version; data is untouched.
- Only the modal's layout and styling changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- The modal measures `["title-block","due-row","notes-input","checklist"]`, and the title row contains zero `.checkbox` elements.
- Order: the checklist's first child is the add bar (an input once opened), with the task rows following it.
- Body: `overflow-y: auto` and `max-height: 320px`.
- Date: `.due-row .due` reads "12月7日" with a `solid 0.8px` border (a real pill).
- `vue-tsc`, 61 vitest tests, the production build and `go vet` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.21; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.21)
