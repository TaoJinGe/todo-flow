# Todo Flow v0.1.0

[简体中文](README.md) · [English](README.en.md) · [Español](README.es.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

> リリース準備稿です。実際の公開日と添付ファイルはダウンロードページの表示を優先します。成果物はリポジトリの Release ワークフローで生成されます。

## このバージョンの内容

- オフライン優先の Windows デスクトップ向け ToDo／時間管理アプリ。データはローカル SQLite に保存され、アカウントなしで利用できます。
- ビュー：受信トレイ、今日、今後 7 日、カレンダー、四象限、ボード、集中、習慣、統計、検索、ゴミ箱。
- タスク：サブタスク、タグ、優先度、期限日時、繰り返し、リマインダー、添付、Markdown メモ。
- 操作性：タスクトレイ、グローバルショートカット、自動起動、通知／おやすみモード、ライト／ダークテーマ、設定センター。
- データ：ローカルバックアップ／復元、TickTick CSV、JSON、ICS の入出力、整合性チェック。
- 言語：簡体字中国語、English、Español、繁体字中国語、日本語。
- 任意の同期：Go + Gin + PostgreSQL サーバー。レコード単位 LWW、墓碑、冪等 mutation、ページング pull。Docker と Caddy TLS 設定付き。

## ダウンロードとインストール

- Windows インストーラー／ポータブル zip：この Release ページの添付を参照してください。
- 検証：`SHA256SUMS.txt`（提供時）。更新はチェックサム必須です。署名鍵が未設定の場合、更新は未署名として表示されます。
- データフォルダー：`%LOCALAPPDATA%\TodoFlow`。アップグレード前に「設定 → データ」でバックアップを作成してください。

## サーバー（任意）

```bash
cd docker
cp .env.example .env    # DOMAIN / POSTGRES_PASSWORD / JWT_SECRET を設定
docker compose --profile tls up -d
```

最初のアカウント作成中だけ `ALLOW_REGISTRATION=true` にし、完了後に `false` へ戻して再起動してください。
詳細、リバースプロキシ、バックアップ、セキュリティは `docs/server-deployment.md` を参照してください。

## 検証範囲

- デスクトップ Go テスト、サーバー Go テスト、フロントエンド 61 単体テスト、型チェック、本番ビルド。
- UI スモーク 28 項目、実 PostgreSQL 16 統合テスト（マイグレーション、冪等性、クォータ、ログインロック、トークンローテーション）。
- 開発環境に Docker デーモンがないため、コンテナ実行と Caddy の証明書発行はローカルで未実施です。macOS/Linux はクロスコンパイルのみ確認しています。

## 既知の制限

- 本バージョンは macOS/Linux の実行環境を提供せず、クロスコンパイル設定のみです。
- 更新署名鍵はデプロイ側で設定する必要があります。
- 長期間オフラインの端末に対する墓碑の保持期間は検討中です。`docs/known-issues.md` を参照してください。

## リンク

- リポジトリ：https://github.com/TaoJinGe/todo-flow
- ドキュメント：`docs/`
- 問題報告：https://github.com/TaoJinGe/todo-flow/issues

[Release に戻る](https://github.com/TaoJinGe/todo-flow/releases)