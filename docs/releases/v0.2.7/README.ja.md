[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.7

フレームなしウィンドウ＋自前描画のタイトルバー、ボード列の「タスクを追加」を列の上部へ、グループ名はその場で名前変更できます。

## 新機能

- **フレームなしウィンドウと自前タイトルバー**：Windows / Linux でシステム枠を外し、タイトルバーを UI 側で描画します。右上に最小化・最大化/元に戻す・閉じるの 3 ボタン。**タイトルバーのダブルクリック**で最大化/元に戻すを切り替えます。macOS はシステムの信号機と角丸を維持します。
- **閉じるボタンは設定に従う**：自前の閉じるボタンはシステムの×と同じ挙動で、「ウィンドウを閉じるとき」の設定（トレイに最小化 / 終了 / 毎回確認）に従います。
- **「タスクを追加」を上部へ**：各列の追加入口をタスク一覧の上に移動し、長い一覧でも下までスクロール不要になりました。
- **グループ名のその場編集**：グループ表示中に列タイトルをクリックすると名前を直接編集できます。Enter で保存、Esc で取り消し。システムグループ（「グループなし」など）は変更できません。

## 修正

- 本バージョンに不具合修正はありません。

## 改善

- ボード列のスタイルを専用スタイルシートへ分離し、`BoardColumn` / `BoardView` を小さくしました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.7-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.7-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.7-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.7-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.6 以前から：上書きインストールでデータは保持されます。
- フレームなしになったため、ウィンドウのドラッグ領域は上部タイトルバーです。ドラッグできない箇所があればお知らせください。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 実機起動のスクリーンショットで、システム枠なし・自前タイトルバーの 3 ボタン・タイトル「タスク」・左レールを確認。
- 各列の上部に「タスクを追加」を確認。グループ表示では列タイトルのクリックでその場編集に入ります。
- `go vet`、`go test ./...`、`gofmt`、`actionlint`、`vue-tsc`、vitest 61 テスト、本番ビルド、5 ターゲットのクロスコンパイルすべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.7、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.7)
