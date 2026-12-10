[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.5

右上のアイコン列を削除し、閉じたあとトレイからウィンドウを戻せない不具合を修正しました。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **トレイからウィンドウを戻せない（重要）**: Wails v3 はクローズイベントで先に hook を同期実行し、その後で通常のリスナーを goroutine で並行実行します。ウィンドウを破棄するリスナーは Wails 自身がウィンドウ作成時に登録しているため、`OnWindowEvent` 内の `e.Cancel()` では破棄を止められませんでした。×を押すとウィンドウは実際に破棄され、トレイアイコンだけが残り、破棄済みウィンドウへの `Show()` は無効なため、左クリックも「メインウィンドウを開く」も無反応になっていました。
  いまは `RegisterHook` で配信前にキャンセルするため、ウィンドウは非表示になるだけです。
- **幽霊トレイアイコン**: 言語切替時にトレイを破棄・再作成しないようにしました（破棄は非同期で、クリックハンドラのないアイコンが残ります）。既存インスタンスを再利用しメニューのみ再構築します。

## 改善

- **右上のアイコンを全削除**: トップバーは「タスク」タイトルのみ、リストヘッダーはタイトル・リスト/ボード切替・並び替え/グループ化のみになりました（9 個のボタンを削除）。
- 残る導線：新規タスクは列内の「タスクを追加」か `N`、設定はレール下部の歯車か `Ctrl+Shift+,`、検索は `Ctrl+Shift+F`、非表示は最小化かトレイメニュー。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.5-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.5-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.5-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.5-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.4 以前から：上書きインストールでデータは保持されます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- アイコン：`.topbar` 内のボタン 0 個、`.title-row` 内 2 個、レール 9 項目。
- クローズ：`WM_CLOSE` 後も `IsWindow=True`、`IsWindowVisible=False`、プロセスは存続（破棄ではなく非表示）。
- 復帰：トレイの実コールバック `wmUserSystray(0x0401)` + `WM_LBUTTONUP` を送るとウィンドウが再表示。
- 実行時状態：`trayReady=true`、`windowAlive=true`、トレイメニュー 10 項目。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、vitest 61 テスト、本番ビルドすべて成功。サイレントインストールで `todoflow.exe` 0.2.5。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.5)
