[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.ja.md)

# Todo Flow v0.2.1

Fixes an over-deletion in v0.2.0: only the expandable sidebar should have been removed, not the icons in the left rail. This release restores the rail entries and makes the app open on the Todo board.

## What's new

- Nothing new; this release restores the previous navigation and fixes the startup page.

## Fixes

- **Restored the left icon rail**: v0.2.0 left only one icon. It is back to logo + Todo board + Today / Inbox / Calendar / Quadrants / Focus / Habits / Stats, with Completed / Trash / Settings still at the bottom (11 buttons).
- **Starts on the Todo board**: `general.defaultPage` now defaults to "board" (route `/`) and `general.restoreLastLocation` defaults to off; both remain configurable in Settings.
- Restored routes for those views (today/inbox/calendar/quadrant/focus/habits/stats/list detail); unknown paths still fall back to `/`. The tray menu has its "Today" entry back.

## Improvements

- The expandable sidebar (new task / views / list tree / sync status) stays removed, and the home page is still the board with one column per list.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.1-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. Optionally tick "Run Todo Flow now" on the final page.
4. Silent install: `todoflow-0.2.1-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.0: install over it; data is untouched and the rail icons come back.
- From v0.1.x: the UI is "single board + icon rail"; the expandable sidebar no longer exists.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP: `route=#/`, 11 rail buttons, no `.sidebar`, board with 4 columns; clicking the second rail icon opens `/today` (46 cards).
- Silent install gives `todoflow.exe` 0.2.1; uninstall clears folder and registry; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.1)
