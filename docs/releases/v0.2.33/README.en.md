[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.ja.md)

# Todo Flow v0.2.33

Column dragging was reimplemented: the column you grab **lifts up and follows the pointer**, the other columns **make room in real time**, and dropping inserts it.

## Improvements

- **The whole column lifts**: dragging by the header takes the column out of the flow and floats it under the pointer — scaled to 1.02, tilted 0.6°, with a deeper shadow, like a card picked up; its task cards travel with it.
- **Other columns make room**: the original position keeps a dashed placeholder, and as the pointer crosses another column's midpoint that column slides aside immediately, so the placeholder and the target swap live and you can see the final result before releasing.
- **Stable hit testing**: the drop index compares only against the _other_ columns' midpoints, so the dragged column cannot cause jitter around itself.
- **Pointer events instead of native drag**: native HTML5 dragging cannot produce this (its drag image is a system-drawn snapshot). It now uses pointerdown/pointermove/pointerup, so the whole gesture is live, and pressing on a button, input or the column menu will not start a drag.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.33-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.33-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.33-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.33-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.32 or earlier: install over the existing version; data is untouched.
- Column order is still persisted the same way (`lists.reorder` for lists, `sections.reorder` for sections); the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Synthesised pointer events: after `pointerdown` there is exactly one `.column.floating` and one `.column-slot`; moving 330px keeps the placeholder in place, moving to 640px reorders live to `[项目看板4978, Inbox, 导入清单, 导入日历]` (the placeholder slid left), and `pointerup` persists the order and clears the floating state.
- Visual check: the floating column is scaled, shadowed and slightly tilted, the original slot is a full-height dashed placeholder, and the other columns have moved aside.
- The test restored the order to `[Inbox, 项目看板4978, 导入清单, 导入日历]`; no floating or slot state was left behind.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel of a real press-and-drag with a mouse inside WebView2 (the logic path is covered by synthetic events); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.33)
