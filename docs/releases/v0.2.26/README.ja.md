[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.26

「この列を削除」で確認しても何も起きない問題を修正しました。受信トレイは削除できませんが、**この列を空にする**が使え、失敗も無言ではなくなりました。

## 新機能

- **この列を空にする**：列タイトルを右クリック →「この列を空にする」→ 何件のタスクを空にするか確認 → タスクはゴミ箱へ、リストは残ります。受信トレイはこれで空にできます。

## 修正

- **「この列を削除」で確認しても無反応**：受信トレイの削除はバックエンドが拒否（「受信トレイは削除できません」）し、そのエラーが UI に届かず無反応に見えていました。現在は：
  - 削除に失敗すると「受信トレイは削除できません」を表示します。
  - 受信トレイには「この列を空にする」を用意しました。
- **確認ダイアログの文言**：空にする／削除を分け、片方はタスクがゴミ箱へ移りリストは残る、もう片方はリストごと削除することを明記しました。

## 改善

- `ListService.ClearTasks` を追加。1 つのトランザクションでリスト内のタスクを論理削除し、同期変更を記録して件数を返します。

## 誤って取り込んだ 639 件の片付け方

このバージョンで：`Inbox` 列のタイトルを右クリック →「この列を空にする」→ 確認。タスクはゴミ箱へ（復元可能）、列は残るので、あとで TickTick の CSV を再取り込みできます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.26-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.26-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.26-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.26-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.25 以前から：上書きインストールでデータは保持されます。
- 空にする入口とエラー表示の追加のみで、データモデルと同期プロトコルは変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 一時リストで実測：メニューは `["編集","この列を空にする","この列を削除"]`。ダイアログは「将清空清单「tf清空测试」中的 1 条任务（进回收站，可恢复），清单本身保留。继续？」。確認後カードは 1 → 0、リストは残存。
- 受信トレイ削除：トーストで「收集箱不能删除」を表示し、列は残存。
- 一時リストは検証後に削除し、実データには触れていません。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 61 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.26)
