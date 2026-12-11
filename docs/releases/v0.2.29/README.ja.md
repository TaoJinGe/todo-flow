[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.29

ボードの列をドラッグして左右に入れ替えられるようになりました。ドロップ位置にはスナップ表示が出て、離すと即座に保存されます。

## 新機能

- **ドラッグで列を並べ替え**：列タイトルをつかんで左右にドラッグするだけ。リスト単位のグループ化でもセクション単位でも使えます。
- **スナップ表示**：ドラッグ中、ポインタが乗っている列の左右どちら寄りかで、その側にアクセント色の発光バーが出ます。そのまま離すとそこに挿入されます（左半分＝前、右半分＝後ろ）。
- **ドラッグのフィードバック**：ドラッグ中の列は半透明＋わずかに縮小し、ドラッグ画像は列そのものなので着地点が分かりやすいです。
- **順序の保存**：離した瞬間に保存します（リストは `lists.reorder`、セクションは `sections.reorder`）。再起動しても保持されます。

## 修正

- **リスト単位でしか列をドラッグできなかった**：`groupBy === 'list'` に限定されていたため、セクション単位では並べ替えできませんでした。両方で有効にしました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.29-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.29-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.29-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.29-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.28 以前から：上書きインストールでデータは保持されます。
- 列のドラッグと並び順のみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP で dragstart/dragover/drop を合成して検証：初期順 `[Inbox, 项目看板4978, 导入清单, 导入日历]`。Inbox を 3 列目の右半分へドラッグするとクラスが `column drop-after` になり、離した後の順は `[项目看板4978, 导入清单, Inbox, 导入日历]`。
- スナップ表示：列の左半分では `column drop-before`、ドラッグ中の列には `dragging`（半透明＋縮小）が付きます。
- 検証後に列順は元へ戻しており、副作用は残していません。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：WebView2 上での実際のマウスドラッグの操作感（ロジックは合成イベントで確認済み）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.29)
