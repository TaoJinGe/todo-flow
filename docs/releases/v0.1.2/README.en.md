[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.ja.md)

# Todo Flow v0.1.2

This release fixes two defects in the v0.1.1 installer. Desktop features, data format, sync protocol and database schema are unchanged.

## What's new

- Nothing new in this release; it only fixes installer defects.

## Fixes

- **Fixed: picking another drive from the dropdown on the location page did not change the path on the left.**
  Cause: when the dropdown's change notification fired, the combo box text had not been updated yet, so the installer read the previous drive and produced an unchanged path. It now derives the drive from the selected item index, matching the rule used to fill the list.
  Before/after: in v0.1.1 the dropdown showed `D:` while the path stayed `C:\Program Files (x86)\Todo Flow`; after the fix both become `D:\Program Files (x86)\Todo Flow`.
- **Fixed: the dropdown text could be drag-selected and highlighted blue.**
  Cause: the combo box used an editable style. It is now a select-only list: the text cannot be edited or selected, clicking opens the list and one click switches the drive.

## Improvements

- Drive switching no longer depends on UI text, removing timing-dependent behavior across Windows message orders.
- The installer version keeps being injected from the build variable (this release: `0.1.2`).

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.1.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.1.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/SHA256SUMS.txt) |

macOS / Linux desktop builds and Windows ARM64 are **not** provided; those platforms have not been verified on real hardware.

## Installation

1. Run `todoflow-0.1.2-windows-amd64-setup.exe`.
2. Pick the installation language (defaults to the system language).
3. On "Choose Install Location", confirm the folder — default `C:\Program Files (x86)\Todo Flow`. To install on another drive, open the drive dropdown on the right and pick a drive; the path becomes `<drive>:\Program Files (x86)\Todo Flow`. Browse still lets you choose any folder.
4. Click Install. Administrator rights are required.
5. Silent install: `todoflow-0.1.2-windows-amd64-setup.exe /S` (default folder, system language).
6. Portable: unzip `todoflow-0.1.2-windows-amd64.zip` and run `todoflow.exe`.
7. On first launch the app creates its database and settings in `%LOCALAPPDATA%\TodoFlow`. Accounts are optional; fully local use is supported.

## Upgrade notes

- From v0.1.1: install v0.1.2 over it; the installer reuses the `InstallLocation` recorded previously. Uninstalling v0.1.1 does not delete your task data in `%LOCALAPPDATA%\TodoFlow`.
- From v0.1.0: v0.1.0 installed to `C:\Program Files\Todo Flow\Todo Flow`. Uninstall it from "Apps & features" first, then install this release (default `C:\Program Files (x86)\Todo Flow`) to avoid two copies.
- **No update signing key is configured**; the client reports updates as unsigned and only verifies SHA-256 integrity.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset, so you can verify after download.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher. Verify the checksum before running.
- The sync server ships with registration disabled (`ALLOW_REGISTRATION=false`); enable it briefly for the first account, then turn it back off.
- Terminate TLS at a reverse proxy in production; use a random JWT secret of at least 32 characters and never commit `docker/.env`.

## Verification scope

- Built with `makensis 3.13`; installer version info is `0.1.2`.
- Drive switching verified with **real mouse input** (`SetCursorPos` + `mouse_event`, no synthetic window messages): C: ↔ E: both correct, only the drive letter changes; dropdown text cannot be selected (`CBS_DROPDOWNLIST`).
- Silent install to the default folder produced `todoflow.exe` version `0.1.2` with correct `DisplayVersion / InstallLocation`; silent uninstall removed folder, registry entries and shortcuts.
- GitHub Actions CI passed all five jobs on the release commit.
- **Not verified**: installer code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.2)
