[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.30

受信トレイ列を削除すると必ず「受信トレイは削除できません」と出る行き止まりを修正しました。受信トレイも「削除」でき、タスクを空にしてボードから非表示にします。他の列はそのまま非表示にでき、ワンクリックで元に戻せます。

## 修正

- **受信トレイ列の削除が必ず失敗**：受信トレイは組み込みでデータ層では削除できないため、これまでは「削除できません」と出るだけで何も起きませんでした。現在は意図どおりに動作します：
  - 受信トレイ列で「この列を削除」→「受信トレイの N 件のタスクをゴミ箱へ移動し、この列を非表示にします。受信トレイは組み込みのため削除できません。続行しますか？」→ 確認するとタスクはゴミ箱へ、列はボードから消えます。
  - 通常のリストは従来どおり本当に削除されます（タスクもゴミ箱へ）。
- **バックエンドのメッセージ**：「受信トレイは削除できません（ボード上で列を削除すると空にして非表示にできます）」に変更しました。

## 新機能

- **この列を非表示**：各リスト列の右クリックメニューに追加。データには触れず、ボードから畳むだけです。
- **ワンクリックで復元**：非表示の列があると、ボード末尾に「非表示の列 N 件 — 元に戻す」が出て、押すとすべて戻ります。状態は `localStorage` に保存され、再起動後も維持され、アップロードも同期もされません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.30-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.30-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.30-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.30-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.29 以前から：上書きインストールでデータは保持されます。
- 非表示状態は本機の `localStorage` のみで、データベースにも同期にも書き込みません。別の PC では個別に設定が必要です。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 受信トレイの「この列を削除」ダイアログ文言：「将清空收集箱中的 44 条任务（进回收站）并从看板隐藏这一列。收集箱是内置清单，无法真正删除。继续？」。キャンセルすれば列は残ります（実データに破壊的操作は実行していません）。
- 「この列を非表示」：メニューは `["編集","この列を空にする","この列を非表示","この列を削除"]`。非表示で列数 4 → 3、Inbox が消え、「已隐藏 1 列，点这里恢复」が表示。
- 復元：押すと `[Inbox, 项目看板4978, 导入清单, 导入日历]` に戻り、ボタンが消え、`localStorage.tf.hiddenColumns` は `[]` に。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 67 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：受信トレイ削除の破壊的経路そのもの（データを消さないため、ダイアログとキャンセルのみ確認）；コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.30)
