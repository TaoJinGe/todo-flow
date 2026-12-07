[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.ja.md)

# Todo Flow v0.1.0

First stable release: an offline-first Windows desktop todo and time-management app with an optional self-hosted sync server.

## New features

- **Tasks**: title, Markdown notes, priority, tags, subtasks, attachments, reminders, recurrence.
- **Custom sections**: create sections inside a list; list view groups by section, board columns are sections; rename, delete, drag across sections.
- **Views**: Inbox, Today, Next 7 days, Calendar, Quadrants, Board, Focus, Habits, Stats, Search, Trash.
- **Task detail**: floating panel with a custom month calendar popover (today / tomorrow / next 7 days) and a time-range popover (start, end, all-day, presets).
- **Desktop integration**: tray icon (with red badge on sync errors), global shortcuts, single instance, autostart, notifications with DND, configurable close behaviour.
- **Data**: local SQLite, automatic and manual backup/restore, JSON / CSV (TickTick) / ICS import and export, integrity check.
- **Optional sync**: Go + Gin + PostgreSQL server with record-level LWW, tombstones, idempotent mutations, paginated pull; Docker and Caddy TLS configuration included.
- **Five UI languages**: Simplified Chinese, English, Spanish, Traditional Chinese, Japanese.

## Fixes

- Sync conflicts are now actually applied to the server version.
- Multiple writes within one second are no longer misreported as conflicts (fixed-width nanosecond timestamps).
- Deleting a list now migrates trashed tasks; permanent delete cleans up subtasks, tags, reminders and attachments.
- Trash refresh is no longer overwritten by the normal list; notes edits are no longer lost within 500 ms of switching tasks.
- Web client sections now render and accept tasks.

## Improvements

- UI rebuilt around desktop todo information architecture: 50 px icon rail + 245 px sidebar, compact rows, board columns at 282 px.
- Unified brand logo (blue rounded square with white check) across tray, taskbar, sidebar, login page and browser tab.
- Board drag and drop now uses Pointer Events, so real mouse drags persist correctly.
- Lists render in 200-row batches with offscreen rendering.
- Bulk delete and restore run in a single transaction.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.1.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64-setup.exe) |
| Windows x64 | Portable (zip) | [todoflow-0.1.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-linux-amd64) |
| Verify | SHA-256 manifest | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/SHA256SUMS.txt) |

This release does **not** include macOS / Linux desktop builds or a Windows ARM64 installer; those platforms were not verified on real hardware and are therefore not shipped.

## Installation

1. **Installer**: run `todoflow-0.1.0-windows-amd64-setup.exe` and follow the prompts; silent install and uninstall are supported.
2. **Portable**: unzip `todoflow-0.1.0-windows-amd64.zip` and run `todoflow.exe`; no installation needed.
3. First launch creates the database and config under `%LOCALAPPDATA%\TodoFlow`. An account is optional; the app works fully offline.
4. Create a backup under Settings → Data before upgrading.

## Update notes

- This is the first stable release; there is no upgrade path from an earlier version, just install it.
- Later versions check for updates through GitHub Releases. This build has **no update signing key configured**, so the client reports updates as unsigned and only verifies SHA-256 integrity.
- Updates never overwrite your local database; uninstalling keeps the user data directory by default.

## Security notes

- All assets were built in a native local environment; `SHA256SUMS.txt` covers every asset, verify it yourself.
- The sync server disables registration by default (`ALLOW_REGISTRATION=false`); enable it temporarily to create the first account, then turn it back off.
- Always terminate TLS at a reverse proxy in production; never expose plain HTTP to the internet.
- Use a random JWT secret of at least 32 characters; never commit `docker/.env`.

## Verification scope

- All Go packages pass `go vet` / `go test`; all server packages pass; `gofmt` clean; `actionlint` clean.
- Frontend `npm run typecheck` passes, `vitest` passes 61 tests across 8 files, production build succeeds.
- Cross-compilation succeeds for darwin/amd64, darwin/arm64, linux/amd64, linux/arm64, windows/arm64 (compile check only).
- Real PostgreSQL 16 integration tests cover migrations, idempotency, quota, login lock and token rotation.
- Installer and portable build pass 28 UI smoke assertions on Windows 10 (19045).
- **Not verified**: Docker containers, macOS/Linux/ARM64 runtime, update signing (no key configured).

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0)
