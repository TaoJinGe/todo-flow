[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.21

編集モーダルを 4 点の指摘どおり調整しました。タイトル前のチェックを削除、追加バーをサブタスクの上へ移動、本文はスクロール可能、日付は目立つピル型に。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **タイトル前の余計なチェックボックス**：モーダルのタイトル行に丸いチェックボックスがあり、編集の意味と合っていませんでした（チェックはボードやリストの操作）。削除し、タイトルはその場で編集できるテキストだけにしました。
- **「タスク追加」バーの位置**：リストの一番下にありましたが、**サブタスクの上**、本文の直下に移動しました。追加した項目はその下に並びます。
- **長い本文にスクロールバーが無い**：本文は最大 420px で `overflow: hidden` だったため、長いと途中で切れて読めませんでした。上限 320px にして内部スクロール（右側にスクロールバー）にし、モーダル自体は崩れません。
- **モーダル内の日付が目立たない**：11px の薄いグレー文字で、日付が無いとほぼ見えませんでした。枠付きのピル型（ボードと同じコンポーネント）にし、未設定時は「日付を設定」を表示、同じ日付ピッカーでモーダル内から期日を設定できます。

## 改善

- 本文に `word-break` を追加し、長い中国語や英字の連続も折り返して横にはみ出しません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.21-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.21-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.21-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.21-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.20 以前から：上書きインストールでデータは保持されます。
- モーダルのレイアウトとスタイルのみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- モーダル構成は `["title-block","due-row","notes-input","checklist"]`、タイトル行内の `.checkbox` は 0 個。
- 順序：チェックリストの最初の子要素が追加バー（開くと入力欄）、その後にタスク行が続きます。
- 本文：`overflow-y: auto`、`max-height: 320px`。
- 日付：`.due-row .due` は「12月7日」で枠は `solid 0.8px`（ピル型）。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.21、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.21)
