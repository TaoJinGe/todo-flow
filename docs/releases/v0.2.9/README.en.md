[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.md) · **English** · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.ja.md)

# Todo Flow v0.2.9

Task cards no longer show the word "Overdue": past dates display the actual date (e.g. "Dec 7") and overdue is conveyed only by red text.

## What's new

- Nothing new in this release.

## Fixes

- **No more "Overdue" text**: previously the date on an overdue task was replaced entirely by the word "Overdue", hiding which day it actually was. Now the real date is shown and red marks it as overdue.
- "Yesterday" now also shows the actual date, so the same day no longer appears in two different forms.

## Improvements

- Overdue is consistently "date + red" across board cards, list rows, the quadrants view and search results.
- "Today" and "Tomorrow" keep their friendly wording; every other date renders as "M月D日" or a full date with the year when needed.

## Downloads

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recommended**: installer (NSIS) | [todoflow-0.2.9-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64-setup.exe) |
| Windows x64 | Portable zip | [todoflow-0.2.9-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64.zip) |
| Server | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-windows-amd64.exe) |
| Server | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-linux-amd64) |
| Checksums | SHA-256 list | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/SHA256SUMS.txt) |

## Installation

1. Run `todoflow-0.2.9-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.9-windows-amd64-setup.exe /S`.

## Upgrade notes

- From v0.2.8 or earlier: install over the existing version; data is untouched.
- Only date wording and colour changed; task data, sync protocol and settings are unchanged.
- When grouping by due date, the column headers still read "Overdue / Today / Tomorrow / Next 7 days"; those are group buckets, not the per-task date label.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Security notes

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Verification scope

- CDP: the six board date chips read like `12月7日`, overdue text measures `rgb(229, 72, 77)`, and the word "已逾期" no longer appears anywhere on the page.
- A real screenshot confirms red dates in the card corner with no "Overdue" wording.
- `vue-tsc`, 61 vitest tests and the frontend production build pass; GitHub Actions all five jobs green.
- Silent install gives `todoflow.exe` 0.2.9; uninstall clears folder and registry.
- **Not verified**: code signing, Docker runtime, macOS/Linux/ARM64 on real hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.9)
