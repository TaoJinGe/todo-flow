[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.ja.md)

# Todo Flow v0.2.0

A slimmer interface: the app collapses into a single "Todo" board page, plus fixes for the duplicated tray icon and the checkbox aspect ratio. Data format, sync protocol and database schema are unchanged.

## What's new

- **Single board page**: opening the app lands on the "Todo" board; each column is one list, and tasks inside a column are still cards. The top toolbar still switches grouping, sorting and list/board mode.
- **Run-after-install option**: the installer's last page now has a "Run Todo Flow now" checkbox, unchecked by default; tick it and the app launches when you finish.

## Fixes

- Fixed two icons appearing in the system tray: the tray was created when the window was created, then `general.language` in the initial settings pass created it again; Wails registers the tray asynchronously at `app.Run`, so destroy-then-create left an icon that could not be removed. The tray is now only rebuilt when the language actually changes (startup creates it once).
- Fixed the task checkbox being slightly flat: `box-sizing: border-box` restores 18×18 (it was 21.6×18).

## Improvements

- Only the 50px icon rail remains: logo, Todo, and Completed / Trash / Settings at the bottom. The expandable sidebar is gone.
- Today / Tomorrow / Next 7 days / Calendar / Quadrants / Focus / Habits / Stats entries were removed from the UI; old paths redirect to the Todo page, and the view implementations are kept for future reuse.
- New tasks are created from the top-bar **+** button or the **N** shortcut; sync status lives in Settings.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/SHA256SUMS.txt) |

macOS / Linux desktop builds and Windows ARM64 are **not** provided.

## Installation

1. Run `todoflow-0.2.0-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. On the final page, optionally tick "Run Todo Flow now".
4. Silent install: `todoflow-0.2.0-windows-amd64-setup.exe /S`.
5. Portable: unzip `todoflow-0.2.0-windows-amd64.zip` and run `todoflow.exe`.

## Upgrade notes

- From v0.1.x: install over the existing version; `InstallLocation` and local data are kept.
- **The interface changed significantly**: the sidebar and multi-view entries are gone and every task is now shown as a column per list in one board. No data was deleted or migrated.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.
- Terminate TLS at a reverse proxy in production and use a random JWT secret of at least 32 characters.

## Verification scope

- UI via WebView2 CDP: route `/`, four board columns (Inbox / 项目看板4978 / 导入清单 / 导入日历), no sidebar, four rail buttons, checkbox measured 18×18.
- Tray: two creations at startup before the fix, exactly one after.
- Installer: the "Run Todo Flow now" checkbox appears unchecked by default; finishing unticked left 0 processes, finishing ticked started 1.
- `vue-tsc --noEmit` 0 errors, 61 vitest tests passed, production build passed, `go vet` and `go test ./app/...` passed, GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.0)
