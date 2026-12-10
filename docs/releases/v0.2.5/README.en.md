[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.ja.md)

# Todo Flow v0.2.5

Removes the icon row in the top-right corner and fixes the tray being unable to bring the window back after closing it.

## What's new

- Nothing new in this release.

## Fixes

- **Tray could not restore the window (important)**: when handling a window-close event, Wails v3 runs hooks synchronously first and then dispatches ordinary listeners in goroutines — and the "destroy the window" listener is registered by Wails itself at window creation. So calling `e.Cancel()` inside `OnWindowEvent` never stopped the destruction: after clicking the X the window really was destroyed while the tray icon stayed, and `Show()` on a destroyed window does nothing, which is why both left-click and the "Open main window" menu item appeared dead.
  The close interception now uses `RegisterHook` so it is cancelled before dispatch, and the window is only hidden.
- **Ghost tray icons**: changing the language no longer destroys and recreates the tray (destruction is asynchronous and leaves an icon with no click handler); the existing tray is reused and only its menu is rebuilt.

## Improvements

- **Top-right icons removed**: the top bar now shows only the "Todo" title, and the list header keeps just the title, list/board switcher and sort/group selects. Nine buttons are gone: search, new task, sync, settings, hide, show completed, bulk select, more, add.
- Still reachable: new task from the column's "Add task" or `N`; settings from the gear at the bottom of the rail or `Ctrl+Shift+,`; search from `Ctrl+Shift+F`; hide from minimise or the tray menu.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.5-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.5-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.5-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.5-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.4 or earlier: install over the existing version; data is untouched.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Icons: 0 buttons inside `.topbar`, 2 inside `.title-row` (list/board switcher only), 9 rail items.
- Close: after `WM_CLOSE`, `IsWindow=True`, `IsWindowVisible=False` and the process is alive — the window is hidden, not destroyed.
- Restore: posting the real tray callback `wmUserSystray(0x0401)` + `WM_LBUTTONUP` to the tray's hidden window made the window visible again.
- Runtime status: `trayReady=true`, `windowAlive=true`, all 10 tray menu items present.
- `go vet`, `go test ./app/...`, `vue-tsc --noEmit`, 61 vitest tests and the production build all pass; silent install gives `todoflow.exe` 0.2.5 and uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.5)
