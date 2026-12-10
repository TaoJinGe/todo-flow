[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.ja.md)

# Todo Flow v0.2.8

Board visual alignment: the red stripe on the left of cards is gone and overdue is now shown only by a red date; the "Add task" entry is a full-width filled bar.

## What's new

- Nothing new in this release.

## Fixes

- **Removed the red left stripe**: overdue board cards used to carry a 3px red left border and list rows an inset red bar, which read like an error state. Cards and rows no longer have it; overdue is now conveyed only by the date text turning red.
- Overdue dates keep their red colour while normal dates stay grey, so the contrast is clearer.

## Improvements

- **"Add task" is now a full-width bar**: the add entry at the top of each column spans the column width with a light fill, hairline border and rounded corners; hovering deepens the background and the text. It reads clearly on both white columns and grey empty columns, matching the established board hierarchy.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.8-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.8-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.8-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.8-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.7 or earlier: install over the existing version; data is untouched.
- This release only changes styling; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP: card left border is `0.8px` (a normal outline, no 3px red bar) and there is no red shadow; the overdue date text measures `rgb(229, 72, 77)`.
- The "Add task" bar: `rgb(245, 245, 245)` background, 1px inset outline, 7px radius, deepening on hover.
- A real screenshot confirms all four columns show the grey add bar at the top and the cards have clean left edges.
- `vue-tsc`, 61 vitest tests and the frontend production build pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.8; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.8)
