[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.34

4 点の対応：列メニューが切れなくなった、同時に 1 つだけ開いて外側クリックで閉じる、列幅を TickTick 並みに広げた、設定はドラッグできるフローティングウィンドウになった。

## 修正

- **一番左の列のメニューが半分切れていた**：以前は列の内部（`position: absolute`）に描画していたため、スクロールコンテナと列自身で切られていました。`Teleport` で `body` に移し `position: fixed` にしたうえで、ウィンドウ境界で座標をクランプするので、どの列でも切れません。
- **右クリックを繰り返すと複数のメニューが残り、外側クリックでも消えなかった**：メニューの状態をボード側で一元管理し、常に 1 つだけ開くようにしました。外側クリック、`Esc`、項目の実行のいずれでも閉じます。
- **列幅**：既定値を 282 から **320** に変更し、参考レイアウトに合わせました。

## 新機能

- **設定がフローティングウィンドウに**：左レールの設定アイコンを押すと、ページ遷移せずにその場でウィンドウが開きます（従来の全カテゴリと検索を含む）。
  - タイトルバーをドラッグして任意の位置へ移動できます。
  - 外側の暗い領域、右上の `✕`、`Esc` のいずれでも閉じます。
  - もう一度アイコンを押せば再表示できます。
  - 独立した `/settings` ページとルートは削除し、「このアプリについて」内の「更新へ」はこのウィンドウ内のセクション切り替えに変更しました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.34-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.34-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.34-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.34-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.33 以前から：上書きインストールでデータは保持されます。
- 列幅は設定項目（`appearance.boardColumnWidth`）で、既定値が 320 になりました。手動で変更している場合はその値が残ります（設定 → 外観）。
- 設定ウィンドウの位置は保存せず、毎回中央に表示します。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 列メニュー：一番左の列で右クリックするとメニューが `(120,120)` に表示され全て見える。2 列目を右クリックしても `.col-menu` の数は **1** のまま。空白をクリックすると **0** に。
- 列幅：すべての列が `320px`。
- 設定ウィンドウ：レールの設定アイコンで開き（13 セクション）、タイトルバーのドラッグで `(278,82)` から `(538,156)` へ移動。オーバーレイのクリックで閉じる、`✕` で閉じる、再度開く、いずれも確認済み。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：極端に小さいウィンドウでの設定ウィンドウのレイアウト（1280×800 以上は確認済み）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.34)
