[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.ja.md)

# Todo Flow v0.2.16

A visible divider now separates the "Add task" bar from the task area below, so empty columns no longer blend into one surface.

## What's new

- Nothing new in this release.

## Fixes

- **No separation between add-task and the task area**: the previous release recoloured the bar to `#fafafa` while empty columns use `#f7f7f7`, so the bar and the area below were nearly identical and the boundary vanished. The add-task block now carries a bottom border that clearly separates it from the task list, and empty columns use a darker line so it stays visible on the tinted background.
- **The add-task bar shrank**: wrapping it in a container made the button shrink to its content (about 100px) instead of matching the 266px cards. The container is now a column flexbox, restoring the 266px width at x=68 for the bar, the input and the cards alike.

## Improvements

- The bar's outline went from 65% transparent to the full `--border` colour, so it reads as a clickable strip on both the tinted and white column backgrounds.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.16-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.16-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.16-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.16-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.15 or earlier: install over the existing version; data is untouched.
- Only list layout and colours changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Divider: `.add-block` computes `border-bottom: 1px solid rgb(236,236,236)`, and a simulated empty column (`#f7f7f7`) yields `rgb(217,217,217)`, clearly visible.
- Width: bar `x=68 w=266`, card `x=68 w=266`, container `x=68 w=266` — all aligned.
- Screenshot check: an explicit line sits between the bar and the first card, also on the tinted empty column.
- `vue-tsc`, 61 vitest tests, the production build and `go vet` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.16; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.16)
