[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.zh-TW.md) · **日本語**

# Todo Flow v0.1.4

本バージョンはタスクのチェックボックスの見た目のみを変更します。円形から角丸の四角形にし、完了時は青地に白いチェックを表示します（ロゴの角丸四角と統一）。データや機能の変更はありません。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- 完了済みチェックボックス内のチェックアイコンが flex により幅 0 に潰れて、単色の四角しか見えない問題を修正しました（アイコンを縮小不可に）。

## 改善

- チェックボックスを 5px の角丸四角に変更：未完了は細い枠線、完了は青地に白いチェック。
- カレンダーのタスクチップ内の小さなチェックボックスも 4px の角丸四角に統一。
- 未完了のチェックボックスはホバー時に枠線がアクセント色になります。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.1.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.1.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/SHA256SUMS.txt) |

macOS / Linux のデスクトップ版と Windows ARM64 は**提供しません**。

## インストール手順

1. `todoflow-0.1.4-windows-amd64-setup.exe` を実行します。
2. 言語を選び、場所のページでフォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. サイレントインストール：`todoflow-0.1.4-windows-amd64-setup.exe /S`。
4. ポータブル版：`todoflow-0.1.4-windows-amd64.zip` を展開して `todoflow.exe` を実行します。
5. データは `%LOCALAPPDATA%\TodoFlow` に保存されます。アカウントは任意です。

## アップデートについて

- v0.1.3 以前から：本版を上書きインストールします。`InstallLocation` とローカルデータは保持されます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカル環境でビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。
- 本番ではリバースプロキシで TLS を終端し、JWT シークレットは 32 文字以上のランダム値を使ってください。

## 検証範囲

- WebView2 の CDP で実画面を操作し、拡大スクリーンショットで確認：未完了は角丸の枠線、完了は青地に白いチェック（アイコンは 11×11 で描画、以前は幅 0）。
- `vue-tsc --noEmit` 0 エラー、本番ビルド成功、`go vet` と `go test ./app/...` 成功。
- 既定フォルダーへのサイレントインストールで `todoflow.exe` が `0.1.4`、アンインストールでフォルダーとレジストリが削除されました。
- GitHub Actions の CI はリリースコミットで 5 ジョブすべて成功。
- **未検証**：コード署名、Docker の実起動、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.4)
