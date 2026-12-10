[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.15

タスク詳細を大幅に簡素化しました（タイトル・日付・本文・サブタスク）。サブタスクはドラッグで出し入れでき、タスク同士をドラッグしてサブタスクにもできます。

## 新機能

- **タスクを別のタスクへドラッグしてサブタスク化**：カードを別のカードにドロップすると、そのカードのサブタスクになり、相手のリストに合わせられます。
- **サブタスクを外へドラッグ**：詳細のサブタスク行をボードの任意の列へドラッグすると、親から切り離されてそのリストの独立したタスクに戻ります。
- **詳細パネルへドロップ**：任意のタスク（カードまたはサブタスク行）を詳細の「サブタスク」領域へドロップすると、開いているタスクの下にぶら下がります。

## 修正

- **カードがドラッグできない**：以前のレイアウト変更で `BoardColumn` の `.drag-item` から `@dragstart` / `draggable` が外れており、ボードのカードはドラッグが始まりませんでした（関数は残っていて配線だけが欠けていました）。復旧し、状態を片付ける `dragend` も追加しました。

## 改善

- **詳細パネルを最小化**：以前はタイトル・日付・メモ・サブタスク・リマインダー・添付、さらにリスト移動・優先度・4象限・タグが並んでいました。現在は
  - タイトル（その場で編集）
  - 日付
  - 本文（枠なしで内容に応じて伸びるテキストエリア）
  - サブタスク
  - 「その他」折りたたみ（リマインダー・添付・リスト/優先度/4象限/タグ）
- **編集／プレビューのタブを廃止**：本文は 1 つの入力欄で、入力しながら保存（500ms デバウンス＋フォーカスを外すと保存）。
- 優先度・リスト移動・日付は右クリックメニューにあるため、パネルでは重複させていません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.15-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.15-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.15-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.15-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.14 以前から：上書きインストールでデータは保持されます。
- リマインダー・添付・リスト/優先度/4象限/タグは削除ではなく「その他」へ移動しました。
- データの変更は親子関係のみで、既存の `parentId` を再利用するためプロトコル変更はありません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- パネル構造は `["title-block","due-row","notes-input","subtasks","more-toggle"]`、本文は `textarea.notes-input`。他のセクションは「その他」を開いたときだけ現れます。
- カード同士：A を B にドラッグすると A はボードから消えます（B のサブタスク化）。
- サブタスクを外へ：B を開き A の行を最初の列へドラッグすると、`parentId` が空になって A がボードに戻ります。テストデータは元に戻しました。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet`、`go test ./app/...` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.15、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機；実際のマウスでのドラッグ感（CDP の合成 DragEvent で論理のみ検証）。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.15)
