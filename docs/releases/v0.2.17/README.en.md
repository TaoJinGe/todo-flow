[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.ja.md)

# Todo Flow v0.2.17

Reverts the in-column divider added by the previous release and restores the right approach: columns are no longer tinted, "Add task" is a light grey strip and the area below is pure white, separated by the colour difference alone.

## What's new

- Nothing new in this release.

## Fixes

- **The whole column was tinted grey**: the previous release painted empty columns `#f7f7f7` to create separation, which put the add-task bar, the empty hint and the task area inside one grey block and made the boundary worse. The column tint is gone and the column background is pure white again.
- **The unnecessary divider line**: the previous release drew a 1px line under the add-task bar, which was not what was asked for. It is removed.

## Improvements

- "Add task" is now a **borderless light grey strip** (`--bg-sidebar`) over pure white, so the grey-to-white step itself separates it from the tasks, matching TickTick; on hover the whole strip darkens one step.
- Empty columns no longer carry a grey block — only the "no tasks" text, visually consistent with normal columns.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.17-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.17-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.17-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.17-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.16 or earlier: install over the existing version; data is untouched.
- Only in-column colours and outlines changed; task data, sync protocol and settings are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Computed styles: column background `rgba(0, 0, 0, 0)` (transparent), `.add-block` border `0px` (no divider), add-task fill `rgb(247, 247, 247)` with `box-shadow: none`, page background `rgb(255, 255, 255)`.
- Simulated empty column (adding the `empty` class): also transparent, no grey block.
- Screenshot check: white space — not a line — separates the grey strip from the white cards below.
- `vue-tsc`, 61 vitest tests, the production build and `go vet` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.17; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.17)
