[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.6

タスク詳細をミニマルな構成に変更し、日付をタイトル直下に常時表示して統一した日付ピッカーを開けるようにしました。リストの行とボードのカード左下の日付からも同じピッカーが開きます。

## 新機能

- **統一された日付ピッカー**：日付 / 時間帯 のタブ、今日・明日・来週・日付を選択 のショートカット、月カレンダー（今日を強調、選択を塗りつぶし）、時間行と繰り返し行、確定 / クリア。
- **日付はいつでもクリック可能**：リストの行とボードのカードの日付、詳細タイトル下の常時表示の日付、どれもその場で同じピッカーを開きます。

## 修正

- アイコンが潰れる問題を修正：SVG が flex 子要素のとき幅が縮み、ピッカーの前後矢印が実測 4.4px でほぼ見えませんでした。`flex: none` を全体に適用し 16px に戻しました。

## 改善

- **詳細画面のミニマル化**：タイトル → 日付 → メモ → サブタスク → リマインダー → 添付 → 属性（リスト移動 / 優先度 / 4象限 / タグ）。
- 日付・時間・繰り返しを 1 つのピッカーに集約し、画面に散らばるコントロールを削減。
- ピッカーは Teleport + 固定配置で、ボードの列やスクロール領域に切られません。画面下部では上向きに反転します。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.6-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.6-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.6-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.6-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.5 以前から：上書きインストールでデータは保持されます。
- 日付・時間・繰り返しのデータ構造は変わらないため移行は不要です。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- ボードに 47 個のクリック可能な日付チップ。開くと `304×452` のパネルで、日付/時間帯タブ、今日/明日/来週/日付を選択、日〜土の見出し、35 の日セル、時間行、繰り返し行、確定/クリアを確認。
- 書き戻し：明日を選んで確定するとチップが「明日」になりパネルが閉じました（確認後、日付は元に戻して検証済み）。
- 詳細：常時表示の日付行あり。順序は タイトル → 日付 → メモ → サブタスク → リマインダー → 添付 → 属性。
- アイコン：矢印幅 `4.4px → 16px`。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、vitest 61 テスト、本番ビルドすべて成功。サイレントインストールで `todoflow.exe` 0.2.6。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.6)
