[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.ja.md)

# Todo Flow v0.2.10

Interaction and appearance polish: the board scrolls horizontally with Shift + wheel, the left rail runs to the very top of the window, the logo comes from a single SVG source, and the taskbar icon is set explicitly.

## What's new

- **Shift + wheel horizontal scrolling**: hold Shift and scroll — down moves the content left (revealing columns to the right), up moves it right. Without Shift the board keeps scrolling vertically as before.

## Fixes

- **Missing taskbar icon**: on Windows, Wails pins the window class icon to the generic system icon, so the correct icon embedded in the executable was never used by the window. The app now explicitly sets the exe icon as both big and small window icons via `WM_SETICON` and declares an `AppUserModelID`, so the taskbar and Alt+Tab show the real icon.
- **Template icon left in the macOS icon assets**: `build/appicon.icon/Assets/wails_icon_vector.svg` was the Wails template "W" glyph; it now contains this project's logo so macOS packaging cannot produce a wrong icon.

## Improvements

- **The rail reaches the top edge**: the right divider and padding are gone; the rail runs from the top-left corner of the window to the bottom, so the logo sits in the window corner instead of looking like a box inside a web page.
- **Duplicate title removed**: the title bar already shows the current page name, so the identical heading inside the content area is gone.
- **Title bar blends with the content**: the bar no longer paints a background or divider; it keeps only the window buttons and the drag area.
- **One logo source**: the in-app logo now references `frontend/src/assets/logo.svg` directly; the tray and taskbar icons come from `build/windows/icon.ico`, generated from the same artwork.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.10-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.10-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.10-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.10-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.9 or earlier: install over the existing version; data is untouched.
- If the taskbar still shows the old icon, that is the Windows icon cache; restart Explorer or sign out and in to refresh it.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Shift + wheel: after forcing horizontal overflow, scrolling down moved `scrollLeft` from `0` to `200`, scrolling up brought it back `200 → 80`, and without Shift it stayed at `0`.
- Layout: the rail reports `x=0, y=0, height=window height` and there are no `.view-head h2` elements left, so only one title is visible.
- Logo: the in-app `<img>` references `logo.svg` (inlined as a data URI in the bundle) and matches the tray/taskbar artwork.
- Window icon: `WM_GETICON(ICON_BIG)` now returns a non-zero handle, and extracting the exe icon shows this project's blue check mark.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 vitest tests and the production build all pass; GitHub Actions all five jobs green.
- **Not verified**: the visual taskbar result (this machine exposes no interactive desktop to capture), code signing, Docker, macOS/Linux/ARM64.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.10)
