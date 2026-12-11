[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.33

列のドラッグを実装し直しました。つかんだ列は**持ち上がってポインタに追従**し、他の列は**リアルタイムで場所を空け**、離すと挿入されます。

## 改善

- **列ごと持ち上がる**：列タイトルからドラッグすると、その列は文書フローから外れてポインタの下に浮きます。1.02 倍・0.6° 傾き・影を強め、カードを持ち上げたような見た目で、中のタスクカードも一緒に付いてきます。
- **他の列が場所を空ける**：元の位置には破線のプレースホルダーが残り、ポインタが他の列の中点を越えるとその列がすぐ横へ寄ります。プレースホルダーと挿入先がリアルタイムに入れ替わるので、離す前に結果が分かります。
- **判定が安定**：挿入位置は「他の列」の中点だけと比較するため、ドラッグ中の列自身によるちらつきが起きません。
- **ネイティブ DnD をやめて pointer イベントに**：HTML5 のネイティブドラッグではこの追従感は出せません（ドラッグ画像は OS が描く半透明のスナップショット）。pointerdown/pointermove/pointerup に変更し、ボタン・入力欄・列メニュー上ではドラッグが始まらないようにしています。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.33-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.33-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.33-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.33-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.32 以前から：上書きインストールでデータは保持されます。
- 列の並び順は従来どおり保存します（リストは `lists.reorder`、セクションは `sections.reorder`）。データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 合成ポインタイベントで検証：`pointerdown` 後に `.column.floating` と `.column-slot` が各 1 つ。右へ 330px ではプレースホルダーは元の位置、640px では順序が `[项目看板4978, Inbox, 导入清单, 导入日历]` にリアルタイムで変化し、`pointerup` で保存されて浮遊状態が解除されました。
- 見た目の確認：浮いた列は拡大・影・軽い傾き、元の位置は列の高さいっぱいの破線プレースホルダー、他の列は横へ寄っています。
- 検証後、列順は `[Inbox, 项目看板4978, 导入清单, 导入日历]` に戻し、浮遊・プレースホルダーの状態も残していません。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：WebView2 上で実際にマウスで長押しドラッグしたときの操作感（ロジックは合成イベントで確認済み）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.33)
