[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.ja.md)

# Todo Flow v0.2.3

Board completion: an "Add group" button after the last column, and empty groups now have a distinct background.

## What's new

- **"Add group" at the end of the board**: click it, type a name and press Enter to add a column. When grouping by list it creates a list; when grouping by section it creates a section.
- The new column appears at the end of the board right away, ready for tasks.

## Fixes

- No bug fixes in this release.

## Improvements

- **Empty groups have a background**: columns without tasks render as a light grey rounded panel (`#f7f7f7`), clearly distinct from the white page.
- Column gap is now 10px, making adjacent groups easier to tell apart.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.3-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.3-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.2 or earlier: install over the existing version; data is untouched.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP: the "Add group" button appears after the last column; typing a name and pressing Enter changed the column count from 4 to 5; the new empty column reports `rgb(247, 247, 247)` against `rgb(255, 255, 255)` for the page.
- Silent install gives `todoflow.exe` 0.2.3; uninstall clears folder and registry; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.3)
