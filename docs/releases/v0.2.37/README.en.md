[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.ja.md)

# Todo Flow v0.2.37

While dragging a column, moving the pointer to the board's left or right edge now **auto-scrolls** the board, so a column at the far right can finally be dragged to the front.

## What's new

- **Edge auto-scroll**: while dragging, when the pointer enters the **80px** zone at the board's left or right edge, the board keeps scrolling in that direction — even if the pointer stops moving, until the column is brought into view.
- **Faster nearer the edge**: speed ramps linearly from **2 to 14px per frame**; leaving the zone stops it immediately.
- **Live drop target**: the insertion point keeps being recomputed from the other columns' midpoints during the scroll, so the placeholder slides to first/last place and dropping lands there.
- **Both directions, stops at the ends**: scrolling clamps naturally at both ends; releasing, pressing `Esc` or leaving the window stops the auto-scroll instantly.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.37-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.37-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.37-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.37-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.36 or earlier: install over the existing version; data is untouched.
- Column order is still persisted the same way (`lists.reorder` / `sections.reorder`); model and protocol unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Dragging the rightmost column (导入日历) to the left edge and holding for 1.2s: `scrollLeft` auto-scrolled from `173.6` to `0`, the placeholder became first place, and releasing persisted `[导入日历, Inbox, 项目看板4978, 导入清单]`.
- Reverse check: dragging it to the right edge auto-scrolled `scrollLeft` to the maximum `173.6`; 600ms after release `scrollLeft` was unchanged, confirming the auto-scroll had stopped.
- The order was restored to `[Inbox, 项目看板4978, 导入清单, 导入日历]` afterwards.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel with a real mouse inside WebView2 (logic covered by synthetic events); code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.37)
