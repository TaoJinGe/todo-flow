[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.0

UI を整理した版です。アプリは「タスク」1 ページのボードに集約し、タスクトレイの二重アイコンとチェックボックスの縦横比を修正しました。データ形式・同期プロトコル・DB 構造は変わっていません。

## 新機能

- **単一ボードページ**：起動すると「タスク」ボードが開きます。1 列 = 1 リストで、列内はこれまで通りカード表示。上部ツールバーでグループ化・並び替え・リスト/ボード表示を切り替えられます。
- **インストール完了時に起動**：最後のページに「Todo Flow を今すぐ実行する」チェックを追加（既定は未チェック）。チェックして完了するとそのまま起動します。

## 修正

- トレイにアイコンが 2 つ表示される問題を修正：ウィンドウ作成時にトレイを作り、続く設定の一括適用で `general.language` が再度作成していました。Wails のトレイ登録は `app.Run` まで遅延するため、破棄→作成で消せないアイコンが残ります。言語が変わらない限り再作成しないよう変更（起動時の作成は 1 回）。
- チェックボックスが縦に潰れる問題を修正：`box-sizing: border-box` で 18×18 に戻しました（以前は 21.6×18）。

## 改善

- 左側は 50px のアイコンレールのみ：ロゴ、タスク、下部に完了済み / ゴミ箱 / 設定。展開サイドバーは廃止。
- 今日 / 明日 / 今後7日間 / カレンダー / 4象限 / フォーカス / 習慣 / 統計の入口を UI から削除。旧パスはタスクページへリダイレクトし、ビュー実装は保持。
- 新規タスクは上部の **+** または **N** キー。同期状態は設定で確認。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.0-windows-amd64-setup.exe` を実行します。
2. 言語を選び、場所を確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページで必要なら「Todo Flow を今すぐ実行する」をチェックします。
4. サイレントインストール：`todoflow-0.2.0-windows-amd64-setup.exe /S`。
5. ポータブル版：zip を展開して `todoflow.exe` を実行します。

## アップデートについて

- v0.1.x から：上書きインストールで OK。`InstallLocation` とローカルデータは保持されます。
- **UI が大きく変わります**：サイドバーと各ビューの入口がなくなり、すべてのタスクが 1 つのボードにリスト別の列で表示されます。データの削除・移行はありません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。
- 本番ではリバースプロキシで TLS を終端し、JWT シークレットは 32 文字以上のランダム値を使ってください。

## 検証範囲

- UI（CDP）：ルート `/`、ボード 4 列、サイドバーなし、レール 4 ボタン、チェックボックス 18×18。
- トレイ：修正前は起動時に 2 回作成、修正後は 1 回。
- インストーラー：完了ページにチェック項目が既定オフで表示。未チェックで完了するとプロセス 0、チェックすると 1 で起動。
- `vue-tsc` 0 エラー、`vitest` 61 テスト、本番ビルド、`go vet`/`go test` 成功、GitHub Actions 5 ジョブすべて成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.0)
