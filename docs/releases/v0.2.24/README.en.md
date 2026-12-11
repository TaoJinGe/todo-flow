[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.ja.md)

# Todo Flow v0.2.24

Fixes the "everything landed in a single column" import problem — TickTick's board columns now become board columns directly — and removes the collapse arrow from column headers.

## Fixes

- **Only one column after import**: the previous release turned TickTick's `Column Name` (board column) into a *section*, but this app's home board splits by **list**, so sections stayed hidden and every task piled into the single Inbox column. Each board column is now created as a **list** — here "one list = one board column" — so the multi-column layout comes back immediately.
- **Collapse arrow in the header**: the `∨` expand/collapse chevron is gone; columns cannot be folded and the title no longer has a stray element in front of it.

## Improvements

- Deduplication now happens per column, so same-titled tasks with the same date in different columns are no longer merged (skipped rows dropped from 15 to 8 in the sample).
- Related `toggle-collapse` bindings were cleaned up.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.24-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.24-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.24-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.24-windows-amd64-setup.exe /S`.

## If you already imported with v0.2.23

That batch sits in a single Inbox column and the column names were never stored, so it has to be imported again:

1. Settings → Data → Backup list: if an automatic backup from before the import exists, **restore** it (cleanest).
2. Without a backup: open the Inbox column in list view, enter bulk selection, delete the imported tasks (they go to the recycle bin), then import again.
3. With v0.2.24 installed, run Settings → Data → Import → choose the TickTick CSV.

## Upgrade notes

- From v0.2.23 or earlier: install over the existing version; data is untouched.
- Only the CSV import grouping and the column header changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Real backup import into a temporary database: `tasks=760 lists=38 tags=2 skipped=8 errors=0` with zero sections (columns are lists now); 105 completed, 572 all-day, 9 with repeat rules, 9 subtasks.
- Round trip: exporting and re-importing keeps both counts (760 → 760 tasks, 38 → 38 lists).
- Header check: four columns (including an empty one), `.col-head .collapse` count is **0**, leaving only the add button.
- `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: importing the exported CSV back into the official TickTick client; code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.24)
