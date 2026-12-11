[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.20

サブタスクがボードに戻りました。親カードの下に未完了のものが最大 3 件、インデントされた薄いグレーで表示され、チェックはできません。変更は詳細モーダルでのみ行えます。

## 新機能

- **ボード上のサブタスク プレビュー**：親カードの下にサブタスクがインデント表示されます。最大 3 件、**未完了のみ**。薄いグレーでチェックボックスは操作できません。チェックや全件表示はカードを開いて行います。
- **詳細内の「タスク追加」バー**：本文の下にボードと同じ薄いグレーの帯を置きました。クリックで入力、Enter で 1 件追加、入力欄は開いたままで**連続追加**できます。

## 修正

- **ボードにサブタスクが出ていなかった**：ボードのクエリがサブタスクを取得しておらず（`includeSubtasks: false`）、親の詳細でしか見えませんでした。現在は取得して親ごとにまとめて表示します。
- **完了したサブタスクは外に出ない**：モーダルでチェックするとプレビューから消え、親カードの `完了/合計` 表示は正確なままです。

## 改善

- サブタスク数（例 `0/2`）を親カードの情報行に表示し、残り件数が一目で分かります。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.20-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.20-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.20-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.20-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.19 以前から：上書きインストールでデータは保持されます。
- クエリに `includeSubtasks` が加わっただけで、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 連続追加の実測：バーで入力し Enter を 2 回押すと 2 件とも登録され（`["看板预览测试2","看板预览测试1"]`）、入力欄は開いたままでした。
- ボード実測：モーダルを閉じると親カードの下にインデントされたグレーの行が 2 本、チェックボックスは操作不可、情報行に `0/2`。
- 片付け：テスト用サブタスク 2 件を削除すると `.preview` がカードから消え、テストデータは空になりました。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet`、`go test ./app/...` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.20、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.20)
