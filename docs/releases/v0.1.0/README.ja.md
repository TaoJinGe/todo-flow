[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.zh-TW.md) · **日本語**

# Todo Flow v0.1.0

最初の正式リリース。オフライン優先の Windows デスクトップ向け ToDo／時間管理アプリで、任意でセルフホスト同期サーバーを利用できます。

## 新機能

- **タスク**：タイトル、Markdown メモ、優先度、タグ、サブタスク、添付、リマインダー、繰り返し。
- **カスタムセクション**：リスト内にセクションを作成。リスト表示はセクション単位でグループ化され、ボードの列がセクションになります。名前変更、削除、セクション間のドラッグに対応。
- **ビュー**：受信トレイ、今日、今後 7 日、カレンダー、四象限、ボード、集中、習慣、統計、検索、ゴミ箱。
- **タスク詳細**：フローティングパネル。独自の月間カレンダー（今日／明日／今後 7 日）と時間帯ポップオーバー（開始・終了・終日・プリセット）。
- **デスクトップ統合**：タスクトレイ（同期エラー時は赤いバッジ）、グローバルショートカット、単一インスタンス、自動起動、通知とおやすみモード、終了動作の設定。
- **データ**：ローカル SQLite、自動／手動バックアップと復元、JSON / CSV（TickTick）/ ICS の入出力、整合性チェック。
- **任意の同期**：Go + Gin + PostgreSQL サーバー。レコード単位 LWW、墓碑、冪等 mutation、ページング pull。Docker と Caddy TLS 設定付き。
- **5 言語の UI**：簡体字中国語、英語、スペイン語、繁体字中国語、日本語。

## 修正

- 同期コンフリクト後にサーバー版が実際に適用されない問題を修正。
- 同一秒内の複数書き込みが競合と誤判定される問題を修正（固定幅ナノ秒タイムスタンプ）。
- リスト削除時にゴミ箱のタスクが移行されない問題、完全削除でサブタスク・タグ・リマインダー・添付が残る問題を修正。
- ゴミ箱の再読み込みが通常リストで上書きされる問題、タスク切り替え直後 500ms のメモ入力が失われる問題を修正。
- Web クライアントでセクションが表示されず、タスクを割り当てられない問題を修正。

## 改善

- デスクトップ向け ToDo の情報設計に合わせて UI を再構築：50px アイコンレール + 245px サイドバー、コンパクトな行、ボード列 282px。
- ブランドロゴを統一（青い角丸スクエア + 白いチェック）。トレイ、タスクバー、サイドバー、ログイン画面、ブラウザタブで同一。
- ボードのドラッグを Pointer Events に変更し、実際のマウス操作でも正しく保存されるように。
- リストは 200 行ずつ分割描画し、画面外描画も有効化。
- 一括削除／復元を単一トランザクションに変更。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.1.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64-setup.exe) |
| Windows x64 | ポータブル（zip） | [todoflow-0.1.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-linux-amd64) |
| 検証 | SHA-256 マニフェスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/SHA256SUMS.txt) |

本リリースには macOS / Linux デスクトップ版および Windows ARM64 インストーラーは**含まれません**。これらの実機検証が完了していないため公開しません。

## インストール

1. **インストーラー**：`todoflow-0.1.0-windows-amd64-setup.exe` を実行し、画面の指示に従います。サイレントインストールとアンインストールに対応。
2. **ポータブル**：`todoflow-0.1.0-windows-amd64.zip` を展開し、`todoflow.exe` を実行するだけです。
3. 初回起動時に `%LOCALAPPDATA%\TodoFlow` にデータベースと設定を作成します。アカウントは任意で、完全オフラインでも動作します。
4. アップグレード前に「設定 → データ」でバックアップを作成してください。

## 更新について

- 最初の正式リリースのため、旧版からのアップグレード手順はありません。そのままインストールしてください。
- 今後のバージョンは GitHub Releases で更新を確認します。本ビルドは**更新署名鍵が未設定**のため、クライアントは未署名として表示し、SHA-256 の整合性のみ検証します。
- 更新がローカルデータベースを上書きすることはありません。アンインストールしてもユーザーデータは既定で保持されます。

## セキュリティ上の注意

- すべての配布物はローカルのネイティブ環境でビルドされています。`SHA256SUMS.txt` が全ファイルを網羅するので、ご自身で検証できます。
- 同期サーバーは既定で登録を無効化しています（`ALLOW_REGISTRATION=false`）。最初のアカウント作成時のみ一時的に有効化し、完了後に戻してください。
- 本番環境では必ずリバースプロキシで TLS を終端し、平文 HTTP をインターネットへ公開しないでください。
- JWT シークレットは 32 文字以上のランダム値を使用し、`docker/.env` はコミットしないでください。

## 検証範囲

- Go の全パッケージで `go vet` / `go test` が通過。サーバーの全パッケージも通過。`gofmt` クリーン。`actionlint` クリーン。
- フロントエンドは `npm run typecheck` 通過、`vitest` は 8 ファイル 61 テスト通過、本番ビルド成功。
- darwin/amd64、darwin/arm64、linux/amd64、linux/arm64、windows/arm64 のクロスコンパイルがすべて成功（コンパイル検証のみ）。
- 実 PostgreSQL 16 の統合テストでマイグレーション、冪等性、クォータ、ログインロック、トークンローテーションを確認。
- インストーラーとポータブル版は Windows 10（19045）で UI スモーク 28 項目すべて通過。
- **未検証**：Docker コンテナ、macOS/Linux/ARM64 の実機動作、更新署名（鍵未設定）。

[リリースページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0)
