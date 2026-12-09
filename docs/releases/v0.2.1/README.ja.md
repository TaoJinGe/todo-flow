[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.1

v0.2.0 での削除しすぎを修正します。削除すべきは展開サイドバーだけで、左側アイコンレールのアイコンではありませんでした。本版でレールを復元し、起動時はタスクボードを開くようにしました。

## 新機能

- 新機能はありません。復元と起動ページの修正のみです。

## 修正

- **左側アイコンレールを復元**：v0.2.0 では 1 つだけでしたが、ロゴ + タスクボード + 今日 / インボックス / カレンダー / 4象限 / フォーカス / 習慣 / 統計に戻し、下部は 完了済み / ゴミ箱 / 設定（計 11 個）。
- **起動時はタスクボード**：`general.defaultPage` の既定を「board」（`/`）に、`general.restoreLastLocation` の既定をオフに変更（設定で変更可能）。
- これらのビューのルートとトレイメニューの「今日」も復元。未知のパスは `/` に戻ります。

## 改善

- 展開サイドバーは削除されたまま、ホームは「1 列 = 1 リスト」のボードです。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.1-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページで必要なら「Todo Flow を今すぐ実行する」をチェックします。
4. サイレントインストール：`todoflow-0.2.1-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.0 から：上書きインストールでデータはそのまま、アイコンが戻ります。
- v0.1.x から：UI は「単一ボード + アイコンレール」で、展開サイドバーはありません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP：ルート `/`、レール 11 ボタン、`.sidebar` なし、ボード 4 列。2 番目のアイコンで `/today`（46 カード）が開くことを確認。
- サイレントインストールで `todoflow.exe` 0.2.1、アンインストールでフォルダーとレジストリが削除。GitHub Actions 5 ジョブすべて成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.1)
