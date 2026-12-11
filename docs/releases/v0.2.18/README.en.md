[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.ja.md)

# Todo Flow v0.2.18

The inline rename field for column titles now matches the "Add group" naming field exactly.

## What's new

- Nothing new in this release.

## Fixes

- **The rename field was tiny and black**: the column-title rename input had no `type="text"`, so none of the app's input base styles (background, 1px border, radius, padding, `outline: none`) applied and it fell back to the browser defaults — a thick `inset` border plus `outline: auto` — which read as a jarring little black box. It now carries `type="text"` and follows the add-group field: 30px tall, `0 9px` padding, 8px radius, 12px font.
- **The add-group field had the same latent bug**: it also gained `type="text"`, so the two are genuinely identical now.

## Improvements

- The rename field stretches across the header (`flex: 1`), so its width follows the column instead of a fixed 130px.
- On focus it behaves like the add-group field: only the border turns accent-coloured, with no glow.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.18-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.18-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.18-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.18-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.17 or earlier: install over the existing version; data is untouched.
- Only input styling changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Both fields measure identically: 30px tall, `0 9px` padding, 8px radius, 12px font, white fill, `0.8px solid` border, focus colour `rgb(59,130,246)`, `box-shadow: none`, `outline: none`, `type="text"`.
- The width difference is intended: rename 190px (fills the remaining header space) versus add-group 266px (full column width).
- Screenshot check: same border, radius and font as the add-group field; the thick black outline is gone.
- `vue-tsc`, 61 vitest tests, the production build and `go vet` pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.18)
