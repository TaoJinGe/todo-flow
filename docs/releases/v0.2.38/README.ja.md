[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.38

「設定 → 外観 → フォントサイズ」が本当に画面全体へ効くようになり、メインのボードも一緒に変わります。

## 修正

- **フォントサイズ設定がメイン画面にほぼ効かなかった**：これまでは `body` の `font-size` を変えるだけで、UI の **258 か所のフォントサイズが px 固定**（12px / 11px / 13px …）でした。そのためカードのタイトル、列名、日付、ボタンの文字がまったく変わりませんでした。
  - 固定値はすべて `font-size: calc(Xpx * var(--fs-scale, 1))` に変更。
  - `--fs-scale` は設定から算出：`サイズ / 14`。18px を選ぶと全体が 1.286 倍になります。
  - 基準は 14px のままなので、14 を選んだときは従来と完全に同じで、急に崩れることはありません。
- **変更が即座に反映されない**：`setMany()` が保存直後に視覚設定を適用するようになり、バックエンドの `settings:changed` 通知や再起動を待たずに反映されます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.38-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.38-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.38-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.38-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.37 以前から：上書きインストールでデータは保持されます。
- 範囲は 12〜20px、既定は 14px のまま。設定キーと保存形式は変わらないため、既存の値もそのまま使えます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- スケーリング：`--fs-scale` を `18/14` にすると、カードのタイトルと列見出しが `14px` から `18px` になり、日付やボタンなどの小さい文字も同様に拡大。`1` に戻すと `14px` に戻ります。
- **78 ファイル・258 か所**の `font-size: Npx` を `calc(Npx * var(--fs-scale, 1))` に置換。倍率 1 では計算値が元の値と一致することを確認（`11px`、`12px`、`14px` などを抜き取り確認）。
- 見た目：14px と 18px のスクリーンショット比較で、カード・列名・日付・タスク追加ボタンが比例して拡大し、カード高さも追従して切れなし。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：20px 最大時、極端に狭いウィンドウでの折り返し。コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.38)
