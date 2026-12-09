[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.ja.md)

# Todo Flow v0.1.1

This release changes only the installer. Desktop features are identical to v0.1.0; data format, sync protocol and database schema are unchanged.

## What's new

- **Choose the installation language**: the first wizard page offers 简体中文 / English / 繁體中文 / 日本語 / Español, defaulting to the system language. If you pick a different language, the installer restarts once in that language, and every page and button afterwards uses it.
- **Choose the installation drive**: the location page has a drive dropdown that lists only real fixed and removable disks on this machine (optical drives and `subst` virtual drives are excluded). Selecting another drive changes the path to `<drive>:\Program Files (x86)\Todo Flow` — only the drive letter changes.
- **Free-space hint**: the location page shows the real free space of the target drive and updates when you switch drives.

## Fixes

- Fixed the installer UI being English-only: the language page, welcome page, location page, finish page and hints are all localized now.
- Fixed an empty folder left behind after uninstalling (the uninstaller's working directory was still inside the install folder).

## Improvements

- Default install location is now `C:\Program Files (x86)\Todo Flow`, matching what the wizard shows.
- The installer writes `InstallLocation` to the registry, so a later install defaults to the previously chosen folder.
- The installer version is now injected from the build variable, so package and program versions cannot drift.
- Silent install/uninstall (`/S`) still works, and silent installs never show the language page.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.1.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.1.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/SHA256SUMS.txt) |

macOS / Linux desktop builds and Windows ARM64 are **not** provided; those platforms have not been verified on real hardware.

## Installation

1. Run `todoflow-0.1.1-windows-amd64-setup.exe`.
2. Pick the installation language on the first page; the installer restarts once if you change it.
3. On "Choose Install Location", confirm the folder — default `C:\Program Files (x86)\Todo Flow`. To install on another drive, use the dropdown or click Browse.
4. Click Install. Administrator rights are required.
5. Silent install: `todoflow-0.1.1-windows-amd64-setup.exe /S` (default folder, system language).
6. Portable: unzip `todoflow-0.1.1-windows-amd64.zip` and run `todoflow.exe`.
7. On first launch the app creates its database and settings in `%LOCALAPPDATA%\TodoFlow`. Accounts are optional; fully local use is supported.

## Upgrade notes

- Upgrading from v0.1.0: just install v0.1.1. Features and data format are unchanged.
- **Install location changed**: v0.1.0 installed to `C:\Program Files\Todo Flow\Todo Flow`, while v0.1.1 defaults to `C:\Program Files (x86)\Todo Flow`. Uninstall the old version from Windows "Apps & features" before installing this one to avoid two copies. Uninstalling does not delete your task data in `%LOCALAPPDATA%\TodoFlow`.
- **No update signing key is configured** for this release; the client reports the update as unsigned and only verifies SHA-256 integrity.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset, so you can verify after download.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher. Verify the checksum before running.
- The sync server ships with registration disabled (`ALLOW_REGISTRATION=false`); enable it briefly to create the first account, then turn it back off.
- Terminate TLS at a reverse proxy in production; use a random JWT secret of at least 32 characters and never commit `docker/.env`.

## Verification scope

- Built with `makensis 3.13` (5 language tables, 4 pages); installer version info is `0.1.1`.
- Verified on real hardware with screenshots: language page (Simplified Chinese default, OK/Cancel buttons), location page defaulting to `C:\Program Files (x86)\Todo Flow`, drive switching that changes only the drive letter, and a fully English UI after choosing English.
- Silent install to the default folder produced `todoflow.exe` version `0.1.1` with correct `DisplayName / DisplayVersion / InstallLocation`; silent uninstall removed folder, registry entries and shortcuts.
- GitHub Actions CI passed all five jobs on the release commit.
- **Not verified**: installer code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.1)
