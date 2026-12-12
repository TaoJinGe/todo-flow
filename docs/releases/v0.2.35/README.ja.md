[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.35

v0.2.34 で入れた 2 つの不具合を修正しました。設定ウィンドウの背後にページが見えない問題と、列メニューのどの項目を押しても反応しない問題（空列の削除を含む）です。

## 修正

- **設定ウィンドウの周りが真っ白でページが見えない**：`<SettingsOverlay>` を `v-if="!ready"` と `v-else` の間に差し込んだため、Vue の `v-if/v-else` の連鎖が切れ、設定を開くと背後の `.app` が描画されなくなっていました。現在は浮層を `.app` の末尾に置き、ページは通常どおり描画されます。上に載るのは 18% の暗いオーバーレイだけ（TickTick と同じ）で、背後は見えますがクリックすると設定が閉じます。
- **列メニューの項目が無反応**：メニューの `run()` が `close` を先に発行していたため、親が `colMenu` を空にしてから動作イベントが届き、キーが空文字で早期リターンしていました。「編集／この列を空にする／非表示／削除」がすべて効かず、空列の削除も同様でした。動作を先に発行し、その後にメニューを閉じるよう変更しました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.35-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.35-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.35-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.35-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.34 以前から：上書きインストールでデータは保持されます。
- 浮層のマウント位置とメニューのイベント順のみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 設定の浮層：開いた状態でも `.app` は DOM に存在（`appBehind: true`）、背後のボード 4 列が見え、オーバーレイは `rgba(15,18,22,0.18)`。背後をクリックすると閉じる、`Esc` で閉じる、いずれも確認済み。
- 列メニュー：空の列（タスク 0）を作成 → メニューは `["編集","この列を空にする","この列を非表示","この列を削除"]` → 削除を押すと「将删除清单「tf空列测试」及其中的 0 条任务（进回收站，可恢复）」が出て、確認後に列が消える（`stillThere: false`）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.35)
