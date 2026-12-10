[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.ja.md)

# Todo Flow v0.2.13

Add-task and add-group interactions now follow TickTick: the input no longer glows or grows and never exceeds the width of the task cards below, "Add group" is the same full-width bar as "Add task", and hover applies to cards and bars only — the column background stays invisible.

## What's new

- Nothing new in this release.

## Fixes

- **The add-task input appeared to float**: opening it used to add a `0 0 0 3px` blue glow, which read as a lifted or enlarged box. Focus now only turns the border from grey to blue — no glow, no size change.
- **The input was wider than the cards**: it had been extended 6px on each side, so the blue border stuck out past the card edges. The bar and the input now match the card width exactly (measured 266px wide at x=68 for all three).
- **The add-group input was tiny**: it was 150×28; it is now identical to "Add task" — a 266×32 bar, 8px radius, light fill with a hairline border, and the same blue-border-only focus.
- **"Add group" was missing its plus icon**: `BoardView` never imported `AppIcon`, so `<AppIcon>` rendered as the unknown element `<appicon>` and the icon never appeared. The import is now in place.
- **Whole-column hover tint**: the previous release painted a `:hover` background on the entire column, which misread TickTick's behaviour. It is removed; the column background stays transparent (empty columns keep their light tint so you can tell nothing is in them yet).

## Improvements

- **Hover applies to the element under the pointer**: a task card gets a lighter fill and a stronger border; the "Add task" and "Add group" bars darken as whole strips, matching TickTick.
- **"Add group" aligns with the columns**: the bar sits on the same horizontal line as each column's "Add task" and spans the column width, so it reads as "one more column".
- Pressing Enter in the title field creates the group, which comes with its own "Add task" bar ready for tasks (creation logic unchanged since v0.2.7).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.13-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.13-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.13-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.13-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.12 or earlier: install over the existing version; data is untouched.
- Only interactions and styling changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP with the add-task input open: card `x=68 w=266`, bar `x=68 w=266`, input `x=68 w=266 h=32` — all three edges align; the input reports `box-shadow: none` and a `rgb(59, 130, 246)` focus border.
- The "Add group" bar measures `w=266 h=32` with a `rgb(250, 250, 250)` fill, and its `svg` icon really renders (previously a non-existent `<appicon>` element).
- Stylesheet check: no `.column:hover` rule remains and the column background computes to `rgba(0, 0, 0, 0)`; `.card:hover` carries both `border-color` and `background`.
- Screenshot check: the blue input border lines up with the card edges, with no overflow and no glow.
- `vue-tsc`, 61 vitest tests, the production build, `go vet` and `go test ./app/...` all pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.13; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware; TickTick itself cannot be screenshotted on this machine, so the behaviour follows the description given.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.13)
