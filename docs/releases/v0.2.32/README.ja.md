[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.32

「空の列が細くなる」問題を修正しました。列の幅はタスクの有無にかかわらず、設定値どおりに固定されます。

## 修正

- **空の列が細い帯になる**：タスクのない列には `empty` 修飾クラスが付きますが、`board-view.css` に汎用の `.empty { flex: 1 }`（本来は「ボード全体が空」のプレースホルダー用）がありました。CSS のクラスセレクタは要素を区別しないため、この規則が空の列にも当たり、`flex: 0 0 auto` から伸縮可能な `flex: 1` に変わり、ボードが横にはみ出すと約 110px まで圧縮されていました。
  - 空ボードのプレースホルダーを `.board-empty` に改名し、保険として `.column.empty { flex: 0 0 auto }` も追加しました。
- **横スクロール時に列幅が詰まる**：修正後、9 列（うち 5 列が空）すべてが 282px、`flex-shrink` はすべて `0` になりました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.32-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.32-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.32-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.32-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.31 以前から：上書きインストールでデータは保持されます。
- CSS セレクタとクラス名のみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 再現：空の列を 5 つ作ってボードを横にはみ出させ（`scrollWidth 2081 > clientWidth 1485`）、空の列の `flex-shrink` が `1`、実測幅が 111〜113px になることを確認。
- 修正後の同条件：9 列すべて 282px、`flex-shrink` はすべて `0`、横スクロールも維持。
- 検証用の 5 列は右クリックの「この列を削除」で削除し、元の 4 列に戻しました。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.32)