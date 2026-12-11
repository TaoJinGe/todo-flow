[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.23

TickTick の CSV バックアップ（v7.2）に対応しました。読み込みは忠実に取り込み、書き出しは TickTick 形式で出力するため、両アプリで相互に移せます。

## 新機能

- **TickTick バックアップの双方向対応**：
  - **読み込み**：設定 → データ → インポートで TickTick が出力した `.csv` を選ぶだけ。3 つのメタ情報（Date / Version / Status）と 25 列の公式ヘッダーに対応します。
  - **書き出し**：設定 → データ → CSV エクスポートは TickTick v7.2 形式（メタ情報＋公式ヘッダー）で出力し、TickTick 側でも読み込めます。

## 修正

- **先頭列が空だと 1 件も読み込めない**：解析側が「先頭列が非空」を有効行の条件にしていましたが、TickTick のバックアップは `Folder Name` が空のままなので該当なしでした。現在は「いずれかの列が非空かつタイトルあり」で判定します。
- **終日タスクの日付が 1 日ずれる**：TickTick は UTC 時刻（`2026-12-10T16:00:00+0000` と `Asia/Shanghai`）で書くため、UTC のまま日付を取ると前日になっていました。ローカル時刻に換算してから日付を取ります。
- **完了タスクが未完了として入る**：TickTick は真偽値ではなく `Status` 列（0 通常 / 2 完了 / -1 放棄）を使います。完了判定を `Status` から行うようにしました。
- **ボードの列が失われる**：`Column Name` はリスト内のカンバン列です。セクションとして再作成し、タスクを対応する列へ入れるので元のレイアウトが保たれます。
- **チェックリスト型タスクが分割されない**：本文に `▫` 前置きで項目が並び、改行が `\r` でした。現在は「メモ＋サブタスク」に分割します（検証では 2 件から 7 件のサブタスク）。
- **繰り返しルールが読み込みで失敗**：保存形式は `repeat.Rule` の JSON なので `FREQ=DAILY` をそのまま渡すと「繰り返しルールが無効」でした。双方向変換を実装しました。
- **日付パネルの「繰り返し」が保存できない**：`daily` のようなキーワードを書いていたのにバックエンドは JSON を要求していたため、保存は必ず失敗していました。標準 JSON を書き出すよう修正しました。

## 改善

- **インポートのファイル選択**に「TickTick バックアップ」「すべてのファイル」を追加し、`.json` 限定ではなくなりました。
- **重複判定が状態を考慮**：同じタイトルと日付でも完了と未完了を別項目として扱います。
- **開始日・タグ・RRULE の INTERVAL** もマッピングします。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.23-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.23-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.23-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.23-windows-amd64-setup.exe /S`。

## 自分の TickTick バックアップを取り込む

1. TickTick で CSV バックアップを書き出します。
2. Todo Flow → 設定 → データ → インポート → その `.csv` を選択。
3. プレビューの件数を確認して適用します。

実際の 761 行のバックアップで検証済み：**753 件のタスク、38 件のセクション、2 件のタグ、エラー 0 件**。

## アップデートについて

- v0.2.22 以前から：上書きインストールでデータは保持されます。
- CSV の読み書きと繰り返しルールの直列化のみの変更で、データモデルと同期プロトコルは変わりません。
- **既知の差異**：TickTick の `Reminder`（リマインダー）列は取り込みません（リマインダー UI は廃止済み）。`Created Time` / `Completed Time` は取り込み時刻になります。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 一時データベースへの実取り込み（正式データには触れていません）：`tasks=753 sections=38 tags=2 skipped=15 errors=0`。完了 105 件（うち 8 件は重複行）、終日 565 件、セクション付き 748 件、繰り返し 9 件、サブタスク 9 件。
- 日付換算：`2026-12-10T16:00:00+0000`（Asia/Shanghai、終日）はローカル `2026-12-11` として取り込み。
- チェックリスト型：`翻译软件待办` は 1 件、`GEO项目流程` は 6 件のサブタスクに分割。
- 往復：書き出して再取り込みしても件数が一致（748 → 748、38 → 38）。
- 件数は独立スクリプトでも照合：761 行 − 完全重複 15 行 ＋ チェックリスト子タスク 7 件 = 753。
- `go vet`、`go test ./app/...`、`vue-tsc`、vitest 61 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：書き出した CSV を TickTick 公式クライアントへ取り込むこと（本機に TickTick なし）、コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.23)
