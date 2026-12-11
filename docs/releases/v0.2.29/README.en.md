[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.ja.md)

# Todo Flow v0.2.29

Board columns can be dragged left and right to reorder, with a snap indicator at the drop position; the order is saved as soon as you drop.

## What's new

- **Drag to reorder columns**: grab a column header and drag horizontally; works both when grouping by list and by section.
- **Snap indicator**: while dragging, the column under the pointer shows a glowing accent bar on the side matching the cursor half — dropping inserts the column there (left half: before, right half: after).
- **Drag feedback**: the column being dragged fades and shrinks slightly, and the drag image is the column itself, so the landing position is easy to judge.
- **Persisted order**: dropping writes immediately (`lists.reorder` for lists, `sections.reorder` for sections) and survives a restart.

## Fixes

- **Only list grouping could drag columns**: the capability was gated on `groupBy === 'list'`, so section grouping could not reorder at all. Both modes are enabled now.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.29-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.29-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.29-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.29-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.28 or earlier: install over the existing version; data is untouched.
- Only column dragging and ordering changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Simulated drag via CDP-synthesised dragstart/dragover/drop: starting order `[Inbox, 项目看板4978, 导入清单, 导入日历]`; dragging Inbox onto the right half of the third column produced a `column drop-after` class and, after dropping, the order became `[项目看板4978, 导入清单, Inbox, 导入日历]`.
- Snap indicator: hovering the left half of a column yields `column drop-before`, and the dragged column carries `dragging` (faded and scaled).
- The original column order was restored after testing, so nothing was left changed.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel of a real mouse drag inside WebView2 (the logic path is covered with synthetic events); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.29)
