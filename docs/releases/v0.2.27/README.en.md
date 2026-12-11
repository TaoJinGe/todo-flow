[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.ja.md)

# Todo Flow v0.2.27

Column scrollbars are now hidden by default and fade in on hover or while scrolling, restyled as a modern rounded bar.

## Improvements

- **Hidden by default**: no permanent grey bar in a column. Move the pointer over a column, or scroll inside it, and the thumb fades in; it hides again about 0.9s after scrolling stops.
- **Modern styling**: 10px wide, `border-radius: 999px`, no arrow buttons, a translucent `rgba(150,158,170,0.55)` thumb that darkens to `0.85` on hover, a fully transparent track and a 3px transparent border that makes it read as a floating sliver.
- **No layout shift**: `scrollbar-gutter: stable` reserves the space, so cards do not jump when the bar appears or disappears.
- **App-wide consistency**: `.scroll` used to set `scrollbar-width: thin`, which makes Chromium **ignore** `::-webkit-scrollbar` customisations — that is why native arrow scrollbars were never restyled. Removing it lets every scroll area use the rounded translucent thumb.

## Fixes

- **Native scrollbars with arrows that ignored the styles**: the standard `scrollbar-width` property and `::-webkit-scrollbar` are mutually exclusive; only the pseudo-elements are used now.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.27-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.27-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.27-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.27-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.26 or earlier: install over the existing version; data is untouched.
- Styling only; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Computed styles: 10px `::-webkit-scrollbar`, `border-radius: 999px` thumb, `scrollbar-gutter: stable`, 10px reserved space (`offsetWidth - clientWidth`).
- Screenshots of three states (coordinates scaled by the 1.25 device pixel ratio): with the pointer away from the column there is **no scrollbar**; on hover a rounded sliver appears; while scrolling it is visible too (`col-body.scrolling`).
- Scrolling still works: a real CDP wheel moved the body `scrollTop 0 → 200`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.27)
