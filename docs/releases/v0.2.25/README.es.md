[绠€浣撲腑鏂嘳(https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.md) 路 **English** 路 [Espa帽ol](https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.es.md) 路 [绻侀珨涓枃](https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.zh-TW.md) 路 [鏃ユ湰瑾瀅(https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.ja.md)

# Todo Flow v0.2.25

Tres arreglos del tablero: eliminar una columna completa desde el menú contextual (las tareas van a la papelera), ancho de columna fijo y la rueda del ratón desplaza dentro de la columna.

## What's new

- **Right-click to delete a column**: right-click a column title and choose "Delete this column". A confirmation states how many tasks will be removed; after confirming, **the tasks go to the recycle bin** and the list is removed. The same item is in the header's `鈰痐 menu.

## Fixes

- **Empty columns were squeezed**: columns now use `flex: 0 0 auto` with a fixed height, so every column (including empty ones) keeps the configured width.
- **Wheel did nothing inside a column**: the root cause was layout 鈥?`.content` had no height constraint, so the board, columns and column bodies all grew to ~2900px and `overflow-y: auto` never triggered. Adding `flex: 1 1 auto; min-height: 0; overflow: hidden` to the content area and `flex: 1 1 auto; min-height: 0` to the column body bounds it to the window. Measured `clientHeight 694 / scrollHeight 2885`, and real wheel input moved `scrollTop 0 鈫?400 鈫?800`.
- **Columns were stretched vertically**: the scroll container changed from `align-items: flex-start` to `stretch`, so columns match the viewport height and scrolling happens inside each column.

## Improvements

- Deleting a list now goes through the new `ListService.DeleteWithTasks`, which soft-deletes tasks, sections and the list in one transaction and records the sync changes. The inbox still cannot be deleted.
## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.25-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-0.2.25-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.25-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-0.2.25-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/SHA256SUMS.txt) |
## Installation

1. Run `todoflow-0.2.25-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.25-windows-amd64-setup.exe /S`.

## Cleaning up the badly imported column

With this version: right-click the `Inbox` column title 鈫?"Delete this column" 鈫?confirm (the dialog shows how many tasks are affected; they go to the recycle bin). Then import the TickTick CSV again via Settings 鈫?Data 鈫?Import.

## Upgrade notes

- From v0.2.24 or earlier: install over the existing version; data is untouched.
- Only column width, scrolling and the delete entry point changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Right-clicking a column header shows `["缂栬緫","鍒犻櫎鏈垪"]`; the dialog reads "灏嗗垹闄ゆ竻鍗曘€宼f娴嬭瘯鍒椼€嶅強鍏朵腑鐨?0 鏉′换鍔★紙杩涘洖鏀剁珯锛屽彲鎭㈠锛夈€傜户缁紵" and confirming took the board from 5 to 4 columns (tested with a temporary list, real data untouched).
- Every column measures 282px, including empty ones.
- Column scrolling: `clientHeight 694 / scrollHeight 2885`; two real CDP wheel events moved `scrollTop 0 鈫?400 鈫?800`.
- New unit test `TestDeleteListWithTasks`: tasks land in the recycle bin, the list disappears, and the deleted count is 2.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.25)