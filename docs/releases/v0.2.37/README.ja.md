[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.37

列をドラッグ中にポインタがボードの左右端へ入ると、ボードが**自動で横スクロール**するようになりました。右端の列を先頭まで運べます。

## 新機能

- **端での自動スクロール**：ドラッグ中にポインタがボード左右端の **80px** ゾーンに入ると、その方向へスクロールし続けます。ポインタを止めていても、列が見える位置までスクロールします。
- **端に近いほど速い**：速度は **2〜14px/フレーム** で端に近づくほど線形に上がり、ゾーンを外れると即座に止まります。
- **挿入先もリアルタイム**：スクロール中も挿入位置は「他の列の中点」で再計算されるため、プレースホルダーが先頭／末尾へ移動し、離した位置にそのまま入ります。
- **左右両対応・端で停止**：両方向にスクロールし、端では自然に止まります。離す、`Esc`、ウィンドウ外へ出る、のいずれでも即停止します。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.37-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.37-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.37-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.37-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.36 以前から：上書きインストールでデータは保持されます。
- 列の並び順は従来どおり保存します（`lists.reorder` / `sections.reorder`）。データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 最右列（导入日历）を左端へドラッグして 1.2 秒保持：`scrollLeft` が `173.6` から `0` へ自動スクロールし、プレースホルダーが先頭になり、離すと `[导入日历, Inbox, 项目看板4978, 导入清单]` で保存されました。
- 逆方向：右端へドラッグすると `scrollLeft` が最大 `173.6` まで自動スクロール。離して 600ms 後も `scrollLeft` は変わらず、自動スクロールが停止していることを確認。
- 検証後、列順は `[Inbox, 项目看板4978, 导入清单, 导入日历]` に戻しました。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：WebView2 上で実際のマウスを使った操作感（ロジックは合成イベントで確認）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.37)
