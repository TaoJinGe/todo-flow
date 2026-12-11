[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.ja.md)

# Todo Flow v0.2.23

TickTick CSV backups (v7.2) are supported in both directions: import reads them faithfully, and export now writes TickTick's own format so the two apps can exchange files.

## What's new

- **TickTick backup compatibility, both ways**:
  - **Import**: Settings → Data → Import, pick the `.csv` TickTick exported. The three metadata blocks (Date / Version / Status) and the 25-column header are handled.
  - **Export**: Settings → Data → Export CSV now produces the TickTick v7.2 layout (metadata plus the official `Folder Name … projectKind` header), which TickTick can import directly.

## Fixes

- **An empty first column imported nothing**: the parser required the first column to be non-empty to accept a row, but TickTick backups usually have `Folder Name` empty throughout, so no rows were read. A row is now valid when any field is non-empty and it has a title.
- **All-day dates were a day early**: TickTick writes UTC timestamps (`2026-12-10T16:00:00+0000` with `Asia/Shanghai`) and the date was taken as UTC. It is now converted to local time first.
- **Completed tasks imported as open**: TickTick uses a `Status` column (0 normal / 2 completed / -1 abandoned) instead of a boolean checkbox. Completion now comes from `Status`.
- **Board columns were lost**: `Column Name` is TickTick's kanban column inside a list; it is now recreated as a section and tasks are placed in it, preserving the original board layout.
- **Checklist tasks were not split**: `Kind=CHECKLIST` tasks list their items in the body with a `▫` prefix and use `\r` as the line separator. They are now split into notes plus subtasks — the sample split two tasks into seven subtasks.
- **Repeat rules broke on import**: the app stores `repeat.Rule` JSON, so feeding it `FREQ=DAILY` raised "invalid repeat rule". Conversion now runs both ways (to JSON on import, back to RRULE on export).
- **The repeat dropdown never saved**: it wrote bare keywords like `daily` while the backend expects JSON, so saving always failed. The frontend now serializes proper JSON.

## Improvements

- **The import dialog** gained "TickTick backup" and "All files" filters, so it is no longer limited to `.json`.
- **Deduplication is status-aware**: a completed and an unfinished task sharing title and date are no longer mistaken for one another.
- **Start date, tags and the RRULE `INTERVAL`** are mapped as well.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.23-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.23-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.23-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.23-windows-amd64-setup.exe /S`.

## Importing your own TickTick backup

1. Export the CSV backup from TickTick.
2. Open Todo Flow → Settings → Data → Import → choose that `.csv`.
3. Check the preview numbers, then apply.

Verified against a real 761-row TickTick backup: **753 tasks, 38 sections, 2 tags, 0 errors**.

## Upgrade notes

- From v0.2.22 or earlier: install over the existing version; data is untouched.
- Only CSV import/export and repeat serialization changed; the data model and sync protocol are unchanged.
- **Known differences**: TickTick's `Reminder` column is not imported (the reminder UI is gone); `Created Time` / `Completed Time` are recorded as the import moment rather than preserved.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Real backup import into a temporary database (your own data was never touched): `tasks=753 sections=38 tags=2 skipped=15 errors=0`; 105 completed (eight more were duplicate rows), 565 all-day, 748 with a section, 9 with a repeat rule, 9 subtasks.
- Date conversion: `2026-12-10T16:00:00+0000` (Asia/Shanghai, all-day) imports as local `2026-12-11`.
- Checklist tasks: `翻译软件待办` yielded 1 subtask and `GEO项目流程` yielded 6.
- Round trip: exporting and re-importing keeps the counts identical (748 → 748 tasks, 38 → 38 sections).
- The arithmetic was cross-checked with an independent script: 761 rows − 15 exact duplicates + 7 checklist subtasks = 753.
- `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: importing the exported CSV back into the official TickTick client (not installed here); code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.23)
