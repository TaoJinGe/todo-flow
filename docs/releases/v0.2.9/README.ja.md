[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.9

タスクカードに「期限切れ」の文字を出さなくなりました。過去の日付は実際の日付（例「12月7日」）を表示し、期限切れは赤い文字だけで示します。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **「期限切れ」を表示しない**：以前は期限切れタスクの日付部分が「期限切れ」の文字に置き換わり、実際が何日だったか分かりませんでした。現在は実日付を表示し、赤色で期限切れを示します。
- 「昨日」も実日付の表示に変更し、同じ日が場所によって違う書き方にならないようにしました。

## 改善

- 期限切れの表現を「日付 + 赤」に統一：ボードのカード、リスト行、4象限、検索結果で一貫しています。
- 「今日 / 明日」は分かりやすい表記のまま、それ以外は「M月D日」または年付きの完全な日付で表示します。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.9-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.9-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.9-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.9-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.8 以前から：上書きインストールでデータは保持されます。
- 日付の文言と配色のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 期日でグループ化した場合の列見出しは「期限切れ / 今日 / 明日 / 今後7日間」のままです。これはタスクの分類であり、各タスクの日付表記ではありません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP：ボードの 6 つの日付チップが `12月7日` のような実日付になり、期限切れの文字色は `rgb(229, 72, 77)`。ページ内に「已逾期」の文字はありません。
- 実機スクリーンショットでカード左下に赤い日付、期限切れの文字なしを確認。
- `vue-tsc`、vitest 61 テスト、本番ビルドが通過。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.9、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.9)
