[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.4

左側アイコンレールから「今日」「インボックス」の入口とページを削除しました。タスクのデータは影響を受けず、ボード上でリストごとの列として表示されます。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- 本バージョンに不具合修正はありません。

## 改善

- **レールの整理**：今日とインボックスのアイコンを削除し、ボード / カレンダー / 4象限 / フォーカス / 習慣 / 統計、下部は 完了済み / ゴミ箱 / 設定（計 9 個）になりました。
- **ページの削除**：`/today` と `/inbox` のルートを削除。古いリンクや履歴はボードに戻り、ログイン後の遷移先もボードになります。
- **関連の整理**：トレイメニューから「今日」を削除、グローバルショートカットの「インボックスを開く」「今日を開く」を削除、既定ページの選択肢から今日/インボックスを削除。
- ボードの Inbox 列はそのまま表示され、タスクやリストの削除・移行は行っていません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.4-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.4-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.3 以前から：上書きインストールでデータは保持されます。
- 既定ページを「今日」または「インボックス」にしていた場合、アップデート後はボードが開きます。設定で変更できます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP：レールは 9 ボタン、`.sidebar` なし。`#/today` と `#/inbox` は `#/` にリダイレクト。
- 設定：既定ページの選択肢は すべてのタスク / ボード / カレンダー / フォーカス / 前回のページ。ショートカットページに削除した 2 項目は出ません。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、vitest 61 テスト、本番ビルドすべて成功。サイレントインストールで `todoflow.exe` 0.2.4、アンインストールでフォルダーとレジストリを削除。GitHub Actions 5 ジョブすべて成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.4)
