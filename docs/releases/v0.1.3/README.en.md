[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.ja.md)

# Todo Flow v0.1.3

This release simplifies the interface and fixes completed tasks not showing up. Data format, sync protocol and database schema are unchanged.

## What's new

- **One sidebar entry**: the main navigation is reduced to a single "Todo" item that opens all tasks; the duplicated Today / Next 7 days / Inbox / Tomorrow entries are gone. The list tree and the bottom "Completed / Trash / sync status" remain.
- **Completed tasks collapsed per group**: each board column now shows a separator and "Completed N" after the active tasks, collapsed by default. Expanding lists them newest-first (up to 20), while the column header count only counts active tasks.
- **Task details as a popup**: clicking a task opens a centered popup (560px wide) with a dimmed backdrop. Close it with the × button, Esc, or by clicking the backdrop — no more narrow right-side panel.

## Fixes

- Fixed completed tasks never appearing in the Inbox / Today / Tomorrow / Next 7 days views: those query branches hard-coded `status = 'todo'` and ignored the "include completed" flag, so the board could never receive completed tasks. The flag is now honored.

## Improvements

- Each column renders at most the 20 most recent completed tasks to keep rendering fast, while the count still shows the full total.
- The popup reuses the existing detail component, so editing, subtasks, reminders and attachments behave exactly as before.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.1.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.1.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/SHA256SUMS.txt) |

macOS / Linux desktop builds and Windows ARM64 are **not** provided; those platforms have not been verified on real hardware.

## Installation

1. Run `todoflow-0.1.3-windows-amd64-setup.exe`.
2. Pick the installation language (defaults to the system language).
3. On "Choose Install Location", confirm the folder — default `C:\Program Files (x86)\Todo Flow`. Use the drive dropdown or Browse to install elsewhere.
4. Click Install. Administrator rights are required.
5. Silent install: `todoflow-0.1.3-windows-amd64-setup.exe /S`.
6. Portable: unzip `todoflow-0.1.3-windows-amd64.zip` and run `todoflow.exe`.
7. On first launch the app creates its database and settings in `%LOCALAPPDATA%\TodoFlow`.

## Upgrade notes

- From v0.1.2 / v0.1.1: install this release over the existing one; the installer reuses the recorded `InstallLocation` and your local data is untouched.
- From v0.1.0: it installed to `C:\Program Files\Todo Flow\Todo Flow`. Uninstall it from "Apps & features" first, then install this release.
- **No update signing key is configured**; the client reports updates as unsigned and only verifies SHA-256 integrity.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher. Verify the checksum before running.
- The sync server ships with registration disabled (`ALLOW_REGISTRATION=false`).
- Terminate TLS at a reverse proxy in production; use a random JWT secret of at least 32 characters and never commit `docker/.env`.

## Verification scope

- Drove the real desktop UI through the app's WebView2 CDP channel and asserted: exactly one sidebar nav item labelled "Todo"; the "Completed N" block appears at the bottom of the Inbox column and expands correctly; clicking a task shows the popup with backdrop `rgba(17, 20, 26, 0.28)` and width 560px; close button and Esc both hide it.
- Frontend `vue-tsc --noEmit` 0 errors, `vitest` 61 tests in 8 files passed, production build passed; `go vet` and `go test ./app/...` passed.
- Silent install to the default folder produced `todoflow.exe` version `0.1.3` with correct `DisplayVersion / InstallLocation`; silent uninstall removed folder, registry and shortcuts.
- GitHub Actions CI passed all five jobs on the release commit.
- **Not verified**: installer code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.3)
