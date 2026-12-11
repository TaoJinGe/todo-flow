[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.16

「タスク追加」バーと下のタスク領域の間に見える区切り線を入れ、空の列でも境目が分かるようにしました。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **タスク追加とタスク領域が区切られていない**：前版でバーを `#fafafa` にした一方、空の列は `#f7f7f7` のため、バーと下の領域がほぼ同色になり境界が消えていました。追加ブロックに下線を付け、タスク一覧と明確に分けています。空の列では線を一段濃くして、薄いグレー背景でも見えるようにしました。
- **タスク追加バーが細くなった**：コンテナで包んだ結果、ボタンが内容幅（約 100px）に縮み、下のカード（266px）と揃わなくなっていました。コンテナを縦 flex にして、バー・入力欄・カードすべて 266px、左端 68px に戻しています。

## 改善

- バーの輪郭を 65% 透明から `--border` 全体に変更し、薄いグレーの列でも白い列でもクリックできる帯として認識できます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.16-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.16-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.16-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.16-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.15 以前から：上書きインストールでデータは保持されます。
- リストのレイアウトと配色のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 区切り線：`.add-block` は `border-bottom: 1px solid rgb(236,236,236)`、空列を模擬（`#f7f7f7`）すると `rgb(217,217,217)` になり、はっきり見えます。
- 幅：バー `x=68 w=266`、カード `x=68 w=266`、コンテナ `x=68 w=266` で完全に揃っています。
- スクリーンショット確認：バーと最初のカードの間に明確な線があり、薄いグレーの空列でも見えます。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.16、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.16)
