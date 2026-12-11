[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.ja.md)

# Todo Flow v0.2.22

The "Add task" bar inside the edit modal moved down a little so it no longer hugs the body or eats into its space.

## What's new

- Nothing new in this release.

## Fixes

- No fixes in this release.

## Improvements

- **More room between the body and the "Add task" bar**: it used to sit right under the body (about 8px apart) and read as part of it. The top margin is now 12px, so the measured gap grew from 8px to **20px**, giving the body more breathing room and the bar an easier target.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.22-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.22-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.22-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.22-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.21 or earlier: install over the existing version; data is untouched.
- Only spacing changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- The gap between the body and the add bar measures **20px** (was 8px), with the bar at `y=281`.
- Screenshot check: a clear space now separates the body from the "Add task" bar.
- `vue-tsc`, 61 vitest tests and the production build pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.22; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.22)
