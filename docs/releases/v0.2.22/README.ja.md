[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.22

編集モーダルの「タスク追加」バーを少し下げ、本文に密着して本文の領域を圧迫しないようにしました。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- 本バージョンに修正はありません。

## 改善

- **本文と「タスク追加」バーの間隔を広げました**：以前は本文のすぐ下（約 8px）にあり、本文の一部のように見えていました。上余白を 12px にしたことで、実測の間隔は 8px から **20px** になり、本文に余裕ができ、バーも押しやすくなりました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.22-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.22-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.22-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.22-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.21 以前から：上書きインストールでデータは保持されます。
- 余白のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 本文の下端からバー上端までの間隔は **20px**（以前は 8px）、バーは `y=281`。
- スクリーンショット確認：本文と「タスク追加」バーの間に明確な余白があります。
- `vue-tsc`、vitest 61 テスト、本番ビルドが成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.22、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.22)
