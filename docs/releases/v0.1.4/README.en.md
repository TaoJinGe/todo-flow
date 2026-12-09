[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.ja.md)

# Todo Flow v0.1.4

This release only changes the task checkbox style: from a circle to a rounded square, filled blue with a white check when done, matching the app logo. No data or functional changes.

## What's new

- Nothing new in this release.

## Fixes

- Fixed the check icon inside a completed checkbox collapsing to zero width (only a solid block was visible); the icon is no longer shrinkable.

## Improvements

- Task checkboxes are now 5px rounded squares: an outlined box when open, a blue rounded square with a white check when done.
- The small checkbox in calendar task chips follows the same 4px rounded-square style.
- Hovering an open checkbox now highlights its border in the accent color.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.1.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.1.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/SHA256SUMS.txt) |

macOS / Linux desktop builds and Windows ARM64 are **not** provided.

## Installation

1. Run `todoflow-0.1.4-windows-amd64-setup.exe`.
2. Choose the language, confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. Silent install: `todoflow-0.1.4-windows-amd64-setup.exe /S`.
4. Portable: unzip `todoflow-0.1.4-windows-amd64.zip` and run `todoflow.exe`.
5. Data lives in `%LOCALAPPDATA%\TodoFlow`; accounts are optional.

## Upgrade notes

- From v0.1.3 or earlier: install over the existing version; `InstallLocation` and local data are kept.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.
- Terminate TLS at a reverse proxy in production and use a random JWT secret of at least 32 characters.

## Verification scope

- Drove the real UI through the WebView2 CDP channel and captured zoomed screenshots: open state is a rounded outline, completed state is a blue rounded square with a white check (the icon now renders at 11×11; previously its width was 0).
- `vue-tsc --noEmit` 0 errors and production build passed; `go vet` and `go test ./app/...` passed.
- Silent install produced `todoflow.exe` 0.1.4; uninstall removed folder and registry entries.
- GitHub Actions CI passed all five jobs on the release commit.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.4)
