[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.ja.md)

# Todo Flow v0.2.4

Removes the Today and Inbox entries (and their pages) from the left rail. Task data is untouched and still shows as one column per list on the Todo board.

## What's new

- Nothing new in this release.

## Fixes

- No bug fixes in this release.

## Improvements

- **Slimmer rail**: the Today and Inbox icons are gone; the rail is now Todo board / Calendar / Quadrants / Focus / Habits / Stats, with Completed / Trash / Settings at the bottom (9 buttons).
- **Pages removed**: the `/today` and `/inbox` routes are deleted; old links or history pointing at them fall back to the Todo board, and the post-login redirect now goes to the board.
- **Related cleanup**: the tray menu no longer has "Today"; the "Open inbox" and "Open today" global shortcuts are gone from Settings; the "Default page" options no longer list Today/Inbox.
- The Inbox column on the board still renders normally — no task or list data was deleted or migrated.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.4-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.4-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.3 or earlier: install over the existing version; data is untouched.
- If "Default page" was set to Today or Inbox, it now falls back to the Todo board; you can pick another option in Settings.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP: 9 rail buttons (Todo/Calendar/Quadrants/Focus/Habits/Stats + Completed/Trash/Settings), no `.sidebar`; visiting `#/today` or `#/inbox` redirects to `#/`.
- Settings: the default page options are All tasks / Board / Calendar / Focus / Last page; the shortcuts page no longer lists the two removed actions.
- `go vet`, `go test ./app/...`, `vue-tsc --noEmit`, 61 vitest tests and the production build all pass; silent install gives `todoflow.exe` 0.2.4 and uninstall clears folder and registry; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.4)
