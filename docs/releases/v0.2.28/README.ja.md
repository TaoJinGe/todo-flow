[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.28

編集モーダルを作り直しました。タイトルは行数制限なしでモーダルの高さに合わせて伸縮し、本文は常に一定の領域を確保します。本文は「テキスト＋サブタスク」の混在ドキュメントになり、行頭の `+` で TODO を挿入できます。

## 新機能

- **本文の混在編集**：本文は「テキストの塊＋下にサブタスク一覧」ではなく、1 つのドキュメントとして段落とサブタスク行が順番に並びます。各行の先頭にある薄い `+` を押すと**その行の直後にサブタスクを挿入**、`+` の隣の空白を押すと本文の入力になります。
- **挿入してそのまま入力**：作成したサブタスクにフォーカスが移り、仮タイトルが全選択されるので、そのまま打てば置き換わります。
- **行内で編集**：チェック、タイトル変更、削除はすべて行の中で完結し、表示順とデータ順が一致します。

## 改善

- **タイトルの行数制限なし**：入力欄が内容に応じて伸び、すぐ折り返して全文表示します（1 行で切れなくなりました）。
- **本文は常に見える**：タイトル領域はモーダルに対して上限が決まり（`flex: 0 1 auto` + `min-height: 0` + 内部スクロール）、本文は `min-height: 128px`（約 5〜6 行）を確保します。540 文字のタイトルで計測：タイトル 426px（スクロール可）、本文は 128px のまま。
- **短いタイトルなら本文はすぐ下**：1〜2 行のときは本文がタイトルの直下に来ます（固定高の領域で下に押しやられません。タイトル 34px で本文が直下）。
- **スクロールバーは必要なときだけ**：タイトル領域も本文領域も v0.2.27 のホバー表示スタイルを踏襲します。

## データ互換

- サブタスクは本文中で不可視の `[[tf:<id>]]` 行として位置を保持し、CSV 出力時に取り除かれます。サブタスクは `parentId` 付きの独立行として出力されるため、TickTick 互換性は変わりません。
- サブタスクを持つ既存タスクを開くと、本文末尾に自動で追加されるので移行作業は不要です。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.28-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.28-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.28-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.28-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.27 以前から：上書きインストールでデータは保持されます。
- 本文中のサブタスクマーカーはローカルの notes にのみ存在し、出力時に取り除かれます。同期プロトコルと TickTick 互換性は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 短いタイトル（34px）：タイトル 34px、本文 520px、本文はタイトルの直下。
- 長いタイトル（238px）：タイトル 246px、本文 308px、どちらも全体表示。
- 超長タイトル（540px）：タイトル 426px で `scrollHeight > clientHeight`（スクロール可）、本文はちょうど **128px**（`min-height`、約 5 行）。
- 行頭 `+`：2 行 → 3 行、サブタスク行 1 件、フォーカスは新しい行のタイトルに移り仮タイトルが全選択。
- `bodyDoc` の単体テスト 6 件を追加。フロントのテストは合計 67 件すべて成功。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、実バックアップの往復（760 → 760）すべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.28)
