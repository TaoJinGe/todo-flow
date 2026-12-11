[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.ja.md)

# Todo Flow v0.2.26

Fixes "confirming Delete this column does nothing": the inbox cannot be deleted, but you can now **clear the column**, and failures are no longer silent.

## What's new

- **Clear this column**: right-click a column title → "Clear this column" → the dialog states how many tasks will be cleared → the tasks go to the recycle bin and the list stays. Use this to empty the inbox.

## Fixes

- **Confirming "Delete this column" did nothing**: deleting the inbox is rejected by the backend ("the inbox cannot be deleted"), and the error never reached the UI, so it looked like nothing happened. Now:
  - a failed delete shows a "the inbox cannot be deleted" toast;
  - the inbox offers "Clear this column" instead, which is what you actually need for the mis-imported tasks.
- **Dialog wording**: clear and delete now have separate confirmations, one saying the tasks go to the recycle bin and the list stays, the other saying list and tasks are deleted together.

## Improvements

- New `ListService.ClearTasks` soft-deletes every task in a list in a single transaction, records the sync changes and returns the count.

## Cleaning up the 639 mis-imported tasks

With this version: right-click the `Inbox` column title → "Clear this column" → confirm. The tasks go to the recycle bin (recoverable), the column stays, and you can import the TickTick CSV again.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.26-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.26-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.26-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.26-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.25 or earlier: install over the existing version; data is untouched.
- Only a clear entry point and error feedback were added; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Temporary list: the menu reads `["编辑","清空本列","删除本列"]`; the dialog reads "将清空清单「tf清空测试」中的 1 条任务（进回收站，可恢复），清单本身保留。继续？"; after confirming, cards went 1 → 0 and the list remained.
- Inbox deletion: a "收集箱不能删除" toast appears and the column stays — no more silent failure.
- The temporary list was removed afterwards; real data was never touched.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.26)