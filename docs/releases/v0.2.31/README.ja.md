[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.31

本文エリアの枠を外して素の入力面にしました。行は Enter で決まり（折り返しは新しい行に数えません）、行頭の `+` を押したときだけチェックできる小さな四角が付きます。

## 修正

- **本文エリアに枠が出ていた**：グローバルの `textarea:focus` がアクセント色の枠線と 3px の光彩を当てており、本文とサブタスクのタイトルで打ち消していませんでした。両方で `border`・`box-shadow`・`background`・`outline` を明示的にリセットし、フォーカスしても普通の文字と見分けがつかなくなりました。
- **折り返しが新しい行として扱われていた**：以前は段落全体が 1 ブロックでした。現在は**Enter だけが行を分けます**。各行が独立したブロックになり、行頭にそれぞれ `+` が付きます。

## 新機能

- **Enter で行を分割**：本文で Enter を押すと、その行の下に空の行を作ってフォーカスします。
- **空行で Backspace**：空の行で Backspace を押すと、その行を削除して前の行の末尾にカーソルが戻ります。
- **行頭 `+` でサブタスク挿入**：行頭の `+` を押すと、その行の下にチェックボックス付きのサブタスク行が入ります。タイトルは全選択されるので、そのまま打てば置き換わります。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.31-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.31-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.31-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.31-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.30 以前から：上書きインストールでデータは保持されます。
- 保存形式は変わりません（`[[tf:id]]` マーカー付きのテキスト）。描画が行単位になっただけで、CSV 出力時はマーカーを取り除きます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- フォーカス状態：本文入力欄は `border: none / 0px`、`box-shadow: none`、背景は完全に透明で、枠は出ません。
- Enter：`第一行正文` を入力して Enter を押すと、行数が 2 → 3（末尾の挿入行を含む）、`.notes-input` は 2 になり、フォーカスは新しい空行へ移動。
- 行頭 `+`：1 行目の `+` を押すと順序が `[TEXT, TASK, TEXT]` になり、サブタスク行にネイティブのチェックボックス（14×14）が出て、タイトルが全選択状態でフォーカスされます。
- `bodyDoc` の単体テスト 7 件（行解析・直列化・末尾空行の除去・挿入・削除・出力時の除去）。フロントのテストはすべて成功。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- 検証中に作った一時的なサブタスクと本文は削除済みで、データには残っていません。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.31)
