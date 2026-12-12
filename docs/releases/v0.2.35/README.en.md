[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.ja.md)

# Todo Flow v0.2.35

Fixes two regressions from v0.2.34: the page was invisible behind the settings window, and every item in the column menu did nothing (empty-column deletion included).

## Fixes

- **Pure white around the settings window, current page invisible**: I had inserted `<SettingsOverlay>` between `v-if="!ready"` and its `v-else`, which broke Vue's `v-if/v-else` chain — opening settings stopped the `.app` behind from rendering at all. The overlay now lives at the end of `.app`, so the page renders normally and only an 18% dim layer sits on top (like TickTick): the content is visible, and clicking it exits settings.
- **Column menu items did nothing**: the menu's `run()` emitted `close` before the action event, so the parent cleared `colMenu` first and the action read an empty key and returned early — that broke "edit / clear / hide / delete", and empty-column deletion along with them. Actions are now emitted first, then the menu closes.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.35-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.35-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.35-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.35-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.34 or earlier: install over the existing version; data is untouched.
- Only the overlay mount point and the menu event order changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Settings overlay: with it open `.app` is still in the DOM (`appBehind: true`), the four board columns are visible behind it and the dim layer is `rgba(15,18,22,0.18)`; clicking behind it closes it, and so does `Esc`.
- Column menu: created an empty column (0 tasks) → the menu shows `["编辑","清空本列","隐藏本列","删除本列"]` → clicking delete prompts "将删除清单「tf空列测试」及其中的 0 条任务（进回收站，可恢复）" → after confirming the column is gone (`stillThere: false`).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.35)
