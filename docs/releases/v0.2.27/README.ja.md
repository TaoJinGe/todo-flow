[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.27

ボード列のスクロールバーを「既定では非表示、ホバーまたはスクロール中だけ表示」に変更し、モダンな角丸バーに作り直しました。

## 改善

- **既定は非表示**：列に灰色のバーが常駐しなくなりました。列にポインタを乗せたとき、またはその列内をスクロールしたときだけつまみがフェードインし、止めて約 0.9 秒で消えます。
- **モダンな見た目**：幅 10px、`border-radius: 999px`、上下の矢印なし、`rgba(150,158,170,0.55)` の半透明つまみがホバーで `0.85` に濃くなり、トラックは完全透明、3px の透明ボーダーで浮いている細い帯に見えます。
- **レイアウトが動かない**：`scrollbar-gutter: stable` で領域を確保するため、バーの表示・非表示でカードが左右に跳ねません。
- **アプリ全体で統一**：`.scroll` にあった `scrollbar-width: thin` が原因で Chromium は `::-webkit-scrollbar` を**無視**していました（ネイティブの矢印バーがずっと上書きされなかった理由）。削除したことで、すべてのスクロール領域が角丸の半透明つまみになります。

## 修正

- **矢印付きのネイティブバーでスタイルが効かない**：標準の `scrollbar-width` と `::-webkit-scrollbar` は排他で、前者を設定すると後者が無効になります。現在は疑似要素のみを使用しています。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.27-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.27-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.27-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.27-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.26 以前から：上書きインストールでデータは保持されます。
- スタイルのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 計算スタイル実測：`::-webkit-scrollbar` は 10px、つまみは `border-radius: 999px`、`scrollbar-gutter: stable`、確保領域 10px（`offsetWidth - clientWidth`）。
- 3 状態のスクリーンショット確認（デバイスピクセル比 1.25 で座標換算）：ポインタが列の外にあるときは**バーなし**、ホバーで角丸の細い帯、スクロール中も表示（`col-body.scrolling`）。
- スクロールは引き続き動作：CDP の実ホイール入力で `scrollTop 0 → 200`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 61 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.27)
