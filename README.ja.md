<p align="center">
  <a href="./README.md">简体中文（默认）</a> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.es.md">Español</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <b>日本語</b>
</p>

# Todo Flow

> オフライン優先のデスクトップ向け ToDo・個人向け時間管理ソフトウェア。情報設計は TickTick を参考にし、ブランド・デザイン・実装は独立しています。

Todo Flow はローカルの SQLite を正本とするため、オフラインでもすべての機能を利用できます。複数端末で使う場合は、セルフホストの Go + PostgreSQL 同期サーバーに接続できます。デスクトップアプリは Wails 3 と Vue 3 で構築され、主な検証は Windows 10（19045）で行いました。対象プラットフォームは Windows 10/11 です。

## 機能

### タスクと整理

- タスク、サブタスク、タグ、優先度、日付と時刻、繰り返しルール、リマインダー、添付ファイル、ゴミ箱。
- リストとボード：リスト内はドラッグ&ドロップで並べ替え。ボードは複数列のグループ化、列をまたぐドラッグ&ドロップ、列幅の調整に対応。
- カレンダー：日/週/月表示、旧暦と祝日のマーカー、ドラッグによる日程変更。
- 四象限：優先度と期限による自動分類に加え、手動で象限を上書き可能。
- 今日、受信トレイ、今後 7 日間、完了済みなどの組み込みビュー。カスタムリストとフォルダーに対応。

### デスクトップ統合

- グローバルショートカット：既定は `Ctrl+Shift+Space` でメインウィンドウを表示/非表示。設定画面で新しい組み合わせを記録できます。登録時に競合を検出し、失敗した場合は直前の有効な設定にロールバックします。
- システムトレイ、ウィンドウの閉じる/最小化の動作、スタートアップ登録、単一インスタンス。

### 設定センター

- 13 分類：一般、起動、ウィンドウ、ショートカット、外観、タスク、日付と時刻、通知、集中、同期、データ、更新、バージョン情報（バージョン情報は読み取り専用の情報ページで、残りの 12 分類が永続化される設定です）。
- 設定項目は SQLite に保存され、プラットフォーム層によって適用されます。再起動が必要な項目は画面に表示されます。

### 集中・習慣・統計

- 集中タイマー：ポモドーロ、ストップウォッチ、カウントダウン。
- 習慣のチェックインと統計トレンド。

### データ

- バックアップと復元、JSON/CSV/ICS のエクスポート、汎用 JSON と ICS のインポート、TickTick CSV のインポート、個人情報を除去した診断ログ。

### 同期

- 任意で利用できるセルフホストの Go + PostgreSQL 同期サーバー、複数端末の増分同期、Docker Compose によるデプロイ設定。

### Web クライアント

- 同じ Vue フロントエンドをブラウザで実行し、IndexedDB にローカル保存して自前のサーバーで同期します。
- ログイン/登録、タスク、リスト、ボード、検索、集中、習慣、統計、5 言語に対応。ショートカット、トレイ、バックアップ、更新、添付などのデスクトップ専用機能は非表示または非対応と明示されます。
- `cd frontend && npm run build` で静的ファイルをビルドして配信します。詳細は [docs/web-client.md](docs/web-client.md)。

### 表示言語

- 簡体字中国語、English、Español、繁體中文、日本語。
- 5 言語（簡体字中国語、English、Español、繁體中文、日本語）すべてに完全なインターフェース翻訳を収録しています。不足キーは簡体字中国語にフォールバックします。

## 技術スタック

| 層 | 技術 |
| --- | --- |
| デスクトップシェル | Wails 3.1.0（システム WebView を使用。Electron は不使用） |
| デスクトップ言語 | Go 1.26 |
| フロントエンド | Vue 3 + TypeScript + Vite（Pinia、Vue Router、Vue I18n） |
| ローカルストレージ | SQLite（modernc.org/sqlite、Pure Go、CGO 不要） |
| 同期サーバー | Go 1.26 + Gin + PostgreSQL |
| 同期モデル | 増分 outbox、サーバーシーケンスカーソル、レコード単位 LWW、墓碑 |

## インストールと実行

### Releases からインストール（Windows）

Todo Flow の対象プラットフォームは Windows 10/11 です。主な検証は Windows 10（19045）で行いました。WebView2 Runtime が必要です（Windows 11 には通常含まれています）。

[GitHub Releases](https://github.com/TaoJinGe/todo-flow/releases) からインストーラーまたはポータブル版を入手してください。正式版は Releases ページに実際に添付されているファイルによって決まります。リポジトリのパッケージスクリプトでは NSIS インストーラーとポータブル zip を生成できますが、実際のファイル名、バージョン、提供有無は同ページに従います。正式版がまだない場合は、以下のソースビルドを使用してください。ページに `SHA256SUMS.txt` がある場合は、ダウンロードの検証に利用できます。

macOS と Linux は開発機で検証していないため、本 README ではこれらのインストールパッケージを案内しません。

### ソースからビルド

必要なもの：Go 1.26、Node.js 24（npm）、Wails CLI v3.1.0。Windows では WebView2 も必要です。

リポジトリのルートで PowerShell から実行します：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0

cd frontend
npm ci
cd ..

wails3 generate bindings -ts -i

cd frontend
npm run build
cd ..

New-Item -ItemType Directory -Force bin | Out-Null
go build -tags production -ldflags "-X main.version=0.1.0" -o bin/todoflow.exe .
```

Wails バインディングを生成し、フロントエンドをビルドし、最後に Go バイナリをコンパイルします。この順序は CI と一致します。`task build:desktop` でも同じ手順を実行できます。出力は `bin/todoflow.exe` です。

### テスト

```powershell
go test ./...
cd frontend
npm run typecheck
npm run test
```

`task test` を実行すると、Go テストに続いてフロントエンドの型チェックと単体テストが実行されます。

## 同期サーバーのセルフホスト

同期は任意の機能です。環境変数、API、データベースマイグレーション、セキュリティ、検証状況の詳細は [docs/server-deployment.md](./docs/server-deployment.md) を参照してください。

最小構成の Docker Compose 起動：

```bash
cd docker
cp .env.example .env
docker compose up -d
```

起動前に `.env` の `POSTGRES_PASSWORD` と `JWT_SECRET`（32 文字以上）を変更してください。データベースのパスワードには URL セーフな文字を使用することを推奨します（例：`openssl rand -hex 24`）。

注意：開発機には Docker がインストールされていません。`docker build` と `docker compose up` はローカルで未検証であり、`docker/` の Compose ファイルと Dockerfile はデプロイ設定の説明です。初回の本番デプロイ前に、テスト環境でマイグレーション、登録/ログイン、push/pull、バックアップ/復元を検証してください。PostgreSQL 固有の動作は PostgreSQL 16.14 上で統合テストに合格していますが、デスクトップアプリと実データベースを使った 2 端末間の同期は未検証です。

## データとプライバシー

- ローカルモードではログイン不要です。Windows ではデータは `%LOCALAPPDATA%\TodoFlow` に保存され、添付ファイルとバックアップも同じデータディレクトリに置かれます。
- 同期トークンなどの認証情報は OS のセキュアストレージを使用します。Windows では現在のユーザー範囲の DPAPI、その他のプラットフォームでは 0600 権限のファイルにフォールバックします（文書化されたプラットフォーム制限）。
- テレメトリや第三者向けの分析送信はありません。既定ではプロジェクト作者にユーザーデータを送信しません。同期を有効にした場合、データはユーザーが設定したセルフホストサーバーにのみ送信されます。
- サーバーログにはメソッド、パス、ステータスコード、所要時間、クライアント IP のみを記録し、リクエスト本文、パスワード、トークン、タスク内容は記録しません。
- 診断ログはローカルで生成・マスキングされ、ユーザーが明示的にエクスポートした場合にのみデバイス外へ出ます。
- データベース、添付ファイル、バックアップには個人データが含まれます。適切に保護し、バージョン管理にコミットしないでください。

## プロジェクト構成

```text
todo-flow/
├─ app/           # Go デスクトップ：プラットフォーム、サービス、SQLite リポジトリ、同期、リマインダー、バックアップ
├─ frontend/      # Vue 3 + TypeScript フロントエンドと多言語テキスト
├─ server/        # Go + Gin 同期サーバー（独立した Go module）
├─ docker/        # サーバーの Dockerfile、Compose、デプロイ手順
├─ docs/          # アーキテクチャ、同期プロトコル、デプロイ、リリース、開発ルール
├─ build/         # Wails のビルド資産とプラットフォーム別パッケージスクリプト
├─ main.go        # デスクトップのエントリーポイント
├─ Taskfile.yml   # ビルド、テスト、パッケージングのタスク
└─ go.mod
```

## 開発ルールとドキュメント

- [AGENTS.md](./AGENTS.md)：プロジェクトレベルの Agent 入口。ルールと索引の読み取り、索引の書き戻しを規定します。
- [docs/AI_SYSTEM_RULES.md](./docs/AI_SYSTEM_RULES.md)：索引、TODO、開発フローに関する唯一のルールファイル。
- [docs/architecture.md](./docs/architecture.md)：実際の技術スタック、検証済み機能、プラットフォーム差異、制限。

その他のドキュメント：[同期プロトコル](./docs/sync-protocol.md)、[サーバーデプロイ](./docs/server-deployment.md)、[フロントエンド契約](./docs/frontend-contract.md)、[リリース手順](./docs/release-guide.md)。ドキュメントとコードが一致しない場合は、実際のコードとアーキテクチャ文書を優先します。

## ビルドと CI

GitHub Actions の [CI workflow](./.github/workflows/ci.yml) は `main` への push と `main` 向け Pull Request で実行されます：Go テストと静的チェック、サーバーテスト、フロントエンドの型チェック/テスト/ビルド、Windows デスクトップビルド。本 README では、実際に実行されていないビルド状態バッジを表示しません。

## ライセンス

本プロジェクトは MIT ライセンスです。[LICENSE](./LICENSE) を参照してください。

第三者依存関係とライセンスの一覧は [docs/architecture.md の依存関係表](./docs/architecture.md#8-依赖与许可证) にあります。リリース前に `go list -m all` と `npm ls` で確認します。TickTick / 滴答清单 は各権利者の商標です。本プロジェクトは公開されている情報設計のみを参考にしており、同社とは関係ありません。
