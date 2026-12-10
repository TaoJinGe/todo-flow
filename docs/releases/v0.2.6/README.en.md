[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.ja.md)

# Todo Flow v0.2.6

The task detail panel is now minimal: the date sits right under the title and opens a unified date picker. The date at the bottom-left of list rows and board cards opens the same picker.

## What's new

- **Unified date picker**: Date / Time range tabs; Today, Tomorrow, Next week and Pick a date shortcuts; a month calendar (today highlighted, selection filled); a time row and a repeat row; Confirm / Clear at the bottom.
- **Date is always clickable**: the date on list rows and board cards, and the persistent date row under the detail title, all open the same picker in place.

## Fixes

- Fixed squeezed icons: an SVG used as a flex item could collapse in width (the picker's previous/next arrows measured 4.4px, practically invisible). A global `flex: none` restores 16px.

## Improvements

- **Minimal detail layout**: title → date → notes → subtasks → reminders → attachments → properties (move to list / priority / quadrant / tags).
- Date, time and repeat rules are consolidated into one picker instead of scattered inline controls.
- The picker is teleported and fixed-positioned, so it is never clipped by board columns or scrolling lists, and it flips upward near the bottom of the screen.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.6-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.6-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.6-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.6-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.5 or earlier: install over the existing version; data is untouched.
- The data model for date, time and repeat rules is unchanged, so no migration is needed.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- The board renders 47 clickable date chips; opening one shows a `304×452` panel with Date/Time range tabs, Today/Tomorrow/Next week/Pick a date shortcuts, Sunday–Saturday headers, 35 day cells, a Time row, a Repeat row and Confirm/Clear buttons.
- Write-back: picking Tomorrow and confirming changed the chip to "Tomorrow" and closed the panel (the task's date was restored afterwards and verified).
- Detail: the persistent date row exists; body order is title → date → notes → subtasks → reminders → attachments → properties; clicking the date opens the same panel.
- Icons: arrow width went from `4.4px` to `16px`.
- `go vet`, `go test ./app/...`, `vue-tsc --noEmit`, 61 vitest tests and the production build all pass; silent install gives `todoflow.exe` 0.2.6 and uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.6)
