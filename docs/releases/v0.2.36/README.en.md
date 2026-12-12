[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.ja.md)

# Todo Flow v0.2.36

The board's horizontal scrollbar is thicker and appears on demand, and the gaps between columns can now be grabbed and dragged to pan the board like a canvas.

## What's new

- **Drag blank areas to pan**: press and hold the left button on the gap between columns, the blank space under a column's cards, or the empty area to the right, then drag horizontally; the whole board follows your pointer (drag left → content moves left, `scrollLeft` grows). It behaves exactly like grabbing a canvas.
  - Cards, column headers, buttons, inputs and body rows are unaffected and still click normally;
  - the cursor turns into a grabbing hand while dragging and restores on release.
- **Horizontal scrollbar appears on demand and is thicker**:
  - fully hidden (transparent) by default;
  - fades in when the pointer is **within 56px of the board's bottom edge**;
  - stays visible **while panning**;
  - shows while **Shift + wheel** scrolling and fades out one second after it stops;
  - the thumb is **16px** tall (was 10px) with 4px padding and rounded corners, so it is easier to see and grab.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.36-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.36-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.36-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.36-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.35 or earlier: install over the existing version; data is untouched.
- Only board interaction and styling changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Panning: after `pointerdown` on the gap, `.scroller` carries both `bar-visible` and `panning`; dragging 220px left moves `scrollLeft` from `0` to `173.6` (clamped by `scrollWidth - clientWidth = 174`) and it stays there after release.
- Scrollbar visibility: no `bar-visible` with the pointer mid-board; visible 20px above the bottom; gone after `pointerleave`; back after a `wheel` event with `shiftKey`; measured scrollbar height is `16px`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel of Windows precision touchpad momentum scrolling; code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.36)
