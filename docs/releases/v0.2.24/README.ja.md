[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.24

取り込み後に 1 列しか表示されない問題を修正（TickTick のボード列がそのままボードの列になります）し、列ヘッダーの折りたたみ矢印を削除しました。

## 修正

- **取り込み後に 1 列だけ**：前のバージョンは TickTick の `Column Name` を「セクション」にしていましたが、本アプリのホームボードは**リスト**単位で列を作るため、セクションは既定で非表示になり、すべてが Inbox 1 列に集まっていました。各列を**リスト**として作成するよう変更しました（本アプリでは「1 リスト = 1 列」）。取り込み直後から元の多列レイアウトになります。
- **ヘッダーの折りたたみ矢印**：`∨` の展開／折りたたみを削除しました。列は折りたためず、タイトル前に余計な要素もありません。

## 改善

- 重複判定を列単位にしたため、別々の列にある同名・同日のタスクが統合されなくなりました（サンプルではスキップが 15 行から 8 行に減少）。
- 関連する `toggle-collapse` のバインディングも整理しました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.24-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.24-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.24-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.24-windows-amd64-setup.exe /S`。

## v0.2.23 で既に取り込んでしまった場合

そのデータは Inbox 1 列にまとまっていて列名も保存されていないため、取り込み直しが必要です。

1. 設定 → データ → バックアップ一覧：取り込み前の自動バックアップがあれば**復元**（最もきれい）。
2. バックアップが無い場合：Inbox 列をリスト表示で開き、複数選択で誤って取り込んだタスクを削除（ゴミ箱へ）してから再取り込み。
3. v0.2.24 を入れて、設定 → データ → インポート → TickTick の CSV を選択。

## アップデートについて

- v0.2.23 以前から：上書きインストールでデータは保持されます。
- CSV 取り込みの分類方法と列ヘッダーのみの変更で、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 一時データベースへの実取り込み：`tasks=760 lists=38 tags=2 skipped=8 errors=0`、セクションは 0；完了 105 件、終日 572 件、繰り返し 9 件、サブタスク 9 件。
- 往復：書き出して再取り込みしても件数不変（760 → 760、リスト 38 → 38）。
- ヘッダー確認：4 列（空列を含む）、`.col-head .collapse` は **0**。
- `go vet`、`go test ./app/...`、`vue-tsc`、vitest 61 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：書き出した CSV を TickTick 公式クライアントへ取り込むこと、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.24)
