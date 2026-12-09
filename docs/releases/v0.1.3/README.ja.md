[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.zh-TW.md) · **日本語**

# Todo Flow v0.1.3

本バージョンは UI を整理し、「完了タスクが表示されない」不具合を修正します。データ形式・同期プロトコル・データベース構造は変わっていません。

## 新機能

- **サイドバーの入口を 1 つに**：メインナビゲーションを「タスク」1 項に集約し、すべてのタスクを開きます。今日／今後7日間／インボックス／明日などの重複入口は削除しました。
- **グループごとに完了タスクを折りたたみ**：ボードの各列で未完了タスクの下に区切り線と「完了済み N」を表示し、既定では折りたたみます。展開すると完了日時の新しい順（最大 20 件）で表示し、列ヘッダーの件数は未完了のみを数えます。
- **タスク詳細をポップアップに**：タスクをクリックすると中央に幅 560px のポップアップが開き、半透明の背景を伴います。×、Esc、背景クリックで閉じられます。

## 修正

- インボックス／今日／明日／今後7日間の各ビューで完了タスクが表示されない不具合を修正しました。これらのクエリが `status = 'todo'` を固定し、「完了を含む」フラグを無視していたためです。

## 改善

- 各列は最新 20 件の完了タスクのみ描画して軽快さを保ち、件数表示は全件のままです。
- ポップアップは既存の詳細コンポーネントを再利用するため、編集・サブタスク・リマインダー・添付の挙動は変わりません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.1.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.1.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/SHA256SUMS.txt) |

macOS / Linux のデスクトップ版と Windows ARM64 は**提供しません**。

## インストール手順

1. `todoflow-0.1.3-windows-amd64-setup.exe` を実行します。
2. インストール言語を選択します（既定はシステム言語）。
3. 「インストール先の選択」でフォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
4. 「インストール」を押します。管理者権限が必要です。
5. サイレントインストール：`todoflow-0.1.3-windows-amd64-setup.exe /S`。
6. ポータブル版：`todoflow-0.1.3-windows-amd64.zip` を展開して `todoflow.exe` を実行します。
7. 初回起動時に `%LOCALAPPDATA%\TodoFlow` へデータベースと設定を作成します。

## アップデートについて

- v0.1.2 / v0.1.1 から：本版を上書きインストールします。`InstallLocation` を再利用し、ローカルデータは影響を受けません。
- v0.1.0 から：旧版は `C:\Program Files\Todo Flow\Todo Flow` に入っています。先に「アプリと機能」でアンインストールしてください。
- 本バージョンは**更新署名キーが未設定**です。クライアントは未署名として表示します。

## セキュリティ上の注意

- すべての添付ファイルはローカル環境でビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。
- 同期サーバーは登録無効（`ALLOW_REGISTRATION=false`）で配布されます。
- 本番ではリバースプロキシで TLS を終端し、JWT シークレットは 32 文字以上のランダム値を使ってください。

## 検証範囲

- WebView2 の CDP 経由で実画面を操作し検証：サイドバーの項目が 1 つで「タスク」、インボックスの列下部に「完了済み N」と展開内容、クリックでポップアップ表示（背景 `rgba(17, 20, 26, 0.28)`、幅 560px）、× と Esc で閉じることを確認。
- `vue-tsc --noEmit` 0 エラー、`vitest` 8 ファイル 61 テスト成功、本番ビルド成功、`go vet` と `go test ./app/...` 成功。
- 既定フォルダーへのサイレントインストールで `todoflow.exe` が `0.1.3`、レジストリ値が正しいことを確認。サイレントアンインストールでフォルダー・レジストリ・ショートカットが削除されました。
- GitHub Actions の CI はリリースコミットで 5 ジョブすべて成功。
- **未検証**：インストーラーのコード署名、Docker の実起動、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.3)
