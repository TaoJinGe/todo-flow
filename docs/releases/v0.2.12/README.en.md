[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.ja.md)

# Todo Flow v0.2.12

All nine rail icons redrawn on a consistent 24-grid line style, each shaped for its function, and enlarged from 19px to 21px.

## What's new

- Nothing new in this release.

## Fixes

- **Icons did not match their function**: several borrowed generic glyphs (the todo entry used a board shape, quadrants used a plain grid, completed used a bare check), which hurt recognition and consistency. Every icon is now designed for its meaning.

## Improvements

- **All nine icons redrawn** on a 24 grid with 1.6 stroke and round caps: todo is a checklist with ticks, calendar has binding tabs and a header, quadrants is four squares, focus is a concentric target, habits is a loop arrow, stats is a baseline with three ascending bars, completed is a circled check, trash is a lidded bin, and settings is a gear with a centre hole.
- **Larger icons**: 19px to 21px, clearer while still balanced inside the 50px rail.
- **No more duplicates**: each glyph is now distinct, resolving the "habits vs stats" and "completed vs todo" look-alikes.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.12-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.12-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.12-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.12-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.11 or earlier: install over the existing version; data is untouched.
- Only icon artwork changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- All nine rail SVGs render, report a width of `21`, and are built from 2–7 paths each.
- Zoomed screenshots were inspected one by one: shapes match their meaning, no two icons repeat, stroke weight is uniform.
- `vue-tsc`, 61 vitest tests, the frontend production build and `go vet` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.12; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.12)