[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.ja.md)

# Todo Flow v0.2.11

Polish: the add-task bar is lighter and wider, the habits icon no longer duplicates stats, and the rail tooltip now appears instantly.

## What's new

- Nothing new in this release.

## Fixes

- **"Habits" icon duplicated "Stats"**: both were bar charts differing only in height. Habits is now a circle with a check while Stats keeps the bars, so all eight rail icons are distinguishable.
- **Delayed rail tooltips**: the previous tooltips used the native `title` attribute, which waits about a second before showing. They are now drawn by the app and appear the moment the pointer enters, vertically centred on the icon, dark bubble with white text.

## Improvements

- **Lighter add-task bar**: the fill went from `#f5f5f5` to `#fafafa` (the dark theme is lightened too) and the border is fainter, so it no longer looks heavier than the cards.
- **Wider add-task bar**: it now extends 6px beyond the cards on each side and matches the column width, with the corner radius raised from 7px to 8px to match the cards.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.11-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.11-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.11-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.11-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.10 or earlier: install over the existing version; data is untouched.
- Only interface details changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Add-task bar: `x` moved from 68 to 62 and width from 266 to 278 (cards stay at 68/266), fill measured `rgb(250, 250, 250)`.
- Icons: habits uses the circle-with-check path while stats keeps the bars; the eight labels read Todo/Calendar/Quadrants/Focus/Habits/Stats/Completed/Trash/Settings.
- Tooltip: `.rail-tip` exists and shows "习惯" within 20ms of `mouseenter`, its `transition-duration` is `0s`, and the buttons no longer carry a native `title` (so no double tooltip).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build all pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.11; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.11)
