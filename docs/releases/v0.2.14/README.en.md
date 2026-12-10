[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.ja.md)

# Todo Flow v0.2.14

A right-click menu for tasks (delete included), "Add group" moved to the column header row, and any column title can now be renamed in place.

## What's new

- **Task context menu**: right-click a task card or list row to open it. Modelled on TickTick's common entries, keeping only what this app really supports:
  - **Priority**: a row of flags — high / medium / low / none — with the current value highlighted
  - **Today / Tomorrow**: set the due date in one click
  - **Clear date**: only shown when the task has a date
  - **Move to list**: expands an inline list picker
  - **Complete / Mark incomplete**
  - **Duplicate task**
  - **Task details**: opens the side panel
  - **Delete**: red destructive item with a confirmation that mentions the recycle bin
  - Escape closes it, clicking outside closes it, and it shifts inward near the window edges so it is never clipped
- **Click a column title to rename**: titles show a pointer cursor and an "edit" hint; a click turns the title into an input — Enter saves, Escape cancels. When grouping by list the list name is renamed; when grouping by section the section name is renamed.

## Fixes

- **"Add group" was in the wrong place**: it sat on the add-task row instead of the column header row. It now matches the headers exactly (measured `y=92, h=30` for both).
- **Column titles were not clickable**: under list grouping the title is a list name, but renaming was only enabled in section mode, so clicks did nothing. Both modes are editable now.

## Improvements

- The menu is rendered once globally (teleported to `body`), so it is never clipped by card scrolling and no menu state has to be threaded through the board/list components.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.14-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.14-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.14-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.14-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.13 or earlier: install over the existing version; data is untouched.
- This release adds the context menu and renaming; task data, sync protocol and settings are unchanged.
- All menu labels reuse existing translation keys, so all five languages read as before.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- Right-clicking a task card opens the menu with entries "Today / Tomorrow / Clear date / Move to list / Complete / Duplicate task / Task details / Delete".
- Live value test: setting the priority to high through the menu adds the red flag to the card; setting it back to none through the menu removes it (the test task was restored).
- Escape: pressing it while the menu is open removes `.task-menu` from the DOM.
- Column title: the `Inbox` title carries the `editable` class; clicking it produces a focused `input.rename-input` holding the current name, and Escape restores the original without changing data.
- Position: the add-group bar reports `y=92 h=30`, identical to the column header at `y=92 h=30`.
- `vue-tsc`, 61 vitest tests, the production build and `go vet` pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.14; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.14)
