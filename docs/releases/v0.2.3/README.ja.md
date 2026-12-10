[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.3

ボードの仕上げ：最後の列の右に「グループを追加」ボタンを追加し、空のグループに背景色を付けました。

## 新機能

- **ボード末尾の「グループを追加」**：クリックして名前を入力し Enter で 1 列追加します。リスト単位のグループ化ではリストを、グループ単位ではグループを追加します。
- 追加した列はすぐボード末尾に現れ、そのままタスクを追加できます。

## 修正

- 本バージョンに不具合修正はありません。

## 改善

- **空グループに背景色**：タスクのない列は淡いグレーの角丸パネル（`#f7f7f7`）で表示し、白いページ背景と区別できます。
- 列の間隔を 10px に広げ、隣り合うグループを見分けやすくしました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.3-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.3-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.2 以前から：上書きインストールでデータは保持されます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP：最後の列の後に「グループを追加」ボタンが表示され、名前を入力して Enter すると列数が 4 から 5 に増加。新しい空列の背景は `rgb(247, 247, 247)`、ページは `rgb(255, 255, 255)`。
- サイレントインストールで `todoflow.exe` 0.2.3、アンインストールでフォルダーとレジストリを削除。GitHub Actions 5 ジョブすべて成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.3)
