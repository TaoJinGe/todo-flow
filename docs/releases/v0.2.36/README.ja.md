[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.36

ボード下部の横スクロールバーを太くし、必要なときだけ表示するようにしました。さらに列と列の間の空白をつかんでドラッグすると、キャンバスを掴むようにボードを左右へ動かせます。

## 新機能

- **空白をつかんで移動**：列と列の隙間、列のカード下の余白、右側の空き領域で左ボタンを押したまま横にドラッグすると、ボード全体がポインタに追従します（左へドラッグ → 内容が左へ、`scrollLeft` が増える）。キャンバスをつかむ動きと同じです。
  - カード、列タイトル、ボタン、入力欄、本文行などの操作要素は影響を受けず、通常どおりクリックできます。
  - ドラッグ中はカーソルが掴み手（grabbing）になり、離すと戻ります。
- **横スクロールバーは必要時のみ表示、かつ太め**：
  - 既定では完全に非表示（透明）。
  - **ポインタがボード下端から 56px 以内**に入るとフェードイン。
  - **ドラッグ中**は表示を維持。
  - **Shift + ホイール**での横スクロール時に表示し、止めて 1 秒後にフェードアウト。
  - つまみは高さ **16px**（従来 10px）、4px の内側余白と角丸で、見つけやすく掴みやすくなりました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.36-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.36-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.36-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.36-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.35 以前から：上書きインストールでデータは保持されます。
- ボードの操作感とスタイルのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 移動：隙間で `pointerdown` すると `.scroller` に `bar-visible` と `panning` の両方が付く。左へ 220px ドラッグすると `scrollLeft` が `0` から `173.6` になり（`scrollWidth - clientWidth = 174` でクランプ）、離して���も維持。
- バーの表示：ポインタが中央では `bar-visible` なし、下端から 20px で表示、`pointerleave` で消える、`shiftKey` 付き `wheel` で再表示、実測の高さは `16px`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：Windows トラックパッドの慣性スクロールの操作感、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.36)
