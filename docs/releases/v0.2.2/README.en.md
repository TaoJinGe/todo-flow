[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.ja.md)

# Todo Flow v0.2.2

The installer's "Run Todo Flow now" checkbox is now **checked by default**: finish the installer and the app opens; untick it if you do not want that. Everything else matches v0.2.1.

## What's new

- The "Run Todo Flow now" checkbox on the final installer page is checked by default (it used to be unchecked).

## Fixes

- No bug fixes in this release.

## Improvements

- You can still opt out: untick the box before clicking Finish.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.2-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked; click Finish to start the app.
4. Silent install: `todoflow-0.2.2-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.1 or earlier: install over the existing version; data is untouched.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Installer UI automation: the checkbox reports `BM_GETCHECK=1` by default; clicking Finish started exactly 1 process.
- Silent install gives `todoflow.exe` 0.2.2; uninstall clears folder and registry; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.2)
