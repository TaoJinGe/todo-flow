[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.ja.md)

# Todo Flow v0.2.30

Fixes the dead end where deleting the inbox column always showed "the inbox cannot be deleted": the inbox can now be "deleted" too — its tasks are cleared and the column is hidden from the board. Any other column can be hidden outright, and everything is one click away from coming back.

## Fixes

- **Deleting the inbox column always failed**: the inbox is built in and cannot be removed at the data layer, so "Delete this column" only produced "the inbox cannot be deleted" and nothing happened. It now matches what you expect:
  - deleting the inbox column shows "This clears the N inbox tasks (to the recycle bin) and hides the column. The inbox is built in and cannot be truly deleted. Continue?" — confirming sends the tasks to the recycle bin and removes the column from the board;
  - regular lists are still deleted for real, tasks included.
- **Backend message**: now reads "the inbox cannot be deleted (delete the column on the board to clear and hide it)", so the situation is understandable wherever it is triggered.

## What's new

- **Hide this column**: every list column's context menu gained "Hide this column", which touches no data and simply folds the column away.
- **One-click restore**: when columns are hidden, the end of the board shows "N hidden column(s) — restore", which brings them all back. The state lives in `localStorage`: it survives restarts, is never uploaded and never synced.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.30-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.30-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.30-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.30-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.29 or earlier: install over the existing version; data is untouched.
- Hidden state lives only in this machine's `localStorage` — it is not written to the database and not synced, so another machine needs its own choice.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Inbox "Delete this column" dialog reads "将清空收集箱中的 44 条任务（进回收站）并从看板隐藏这一列。收集箱是内置清单，无法真正删除。继续？"; cancelling keeps the column (no destructive action was run against real data).
- "Hide this column": the menu is `["编辑","清空本列","隐藏本列","删除本列"]`; hiding took the board from 4 to 3 columns, removed Inbox and showed "已隐藏 1 列，点这里恢复".
- Restore: clicking it brought the order back to `[Inbox, 项目看板4978, 导入清单, 导入日历]`, the button disappeared and `localStorage.tf.hiddenColumns` went back to `[]`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the destructive inbox-delete path itself (to avoid wiping your data; only the dialog and cancellation were exercised); code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.30)
