[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.19

タスク詳細はタイトル・日付・本文だけになり、本文の中でチェックできるタスク行を直接書けるようになりました。あわせて参照ゼロのコンポーネント 5 個を削除しました。

## 新機能

- **本文内のタスク行**：詳細は 1 つの文書のような形になりました。上はタイトル、中央は自由記述の本文、その下にインデントされたチェック可能な行が並び、チェックするとその項目が完了します。末尾の「+ サブタスクを追加」から続けて入力でき、Enter で次の行が増えます。

## 修正

- **「その他」セクションを削除**：前版はリマインダー・添付・リスト/優先度/4象限/タグを「その他」にまとめていましたが、いずれも重複した入口でした（優先度・リスト移動・日付は右クリックメニューにあります）。ブロックごと削除し、モーダルは 4 つの要素だけになりました。
- **参照ゼロのコンポーネントを削除**：`ReminderList`、`AttachmentList`、`DetailSchedule`、`TagPicker`、`TimePickerPopover` は参照が無かったため削除し、`TaskDetail` 側の import と状態も整理しました。

## 改善

- モーダルのタイトルはボード上のタスク名そのもので、その場で編集できます。
- タスク行は本文に揃えてインデントされ、独立した「サブタスク」ではなく同じ文書の一部として読めます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.19-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.19-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.19-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.19-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.18 以前から：上書きインストールでデータは保持されます。
- **機能面の変更**：リマインダー・添付・タグ・4象限の設定 UI はコンポーネント削除に伴い無くなり、アプリ内で新規作成・編集はできません。データモデル・同期プロトコル・既存データは変更なく保持されています。必要なら右クリックメニューに戻せますのでお知らせください。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 詳細パネルの子要素は `["title-block","due-row","notes-input","checklist"]` で、`.more-toggle` は存在しません。
- 本文内の追加を実測：サブタスク追加 → タイトル入力 → Enter でチェック可能な行が本文下に現れ、その後削除してテストデータを片付けました。
- レイアウト：チェックリスト `x=507 w=522`、入力欄 `x=539 w=486` で、モーダル内に収まっています。
- リポジトリ走査：`views/` に孤立ファイルなし。削除した 5 コンポーネントは `src` 内の参照が 0。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.19、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.19)
