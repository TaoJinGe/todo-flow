[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.2

インストーラーの「Todo Flow を今すぐ実行する」を**既定でチェック**に変更しました。完了を押すとそのまま起動します。起動したくない場合はチェックを外してください。その他は v0.2.1 と同じです。

## 新機能

- 完了ページの「Todo Flow を今すぐ実行する」が既定でチェック済み（以前は未チェック）。

## 修正

- 本バージョンに不具合修正はありません。

## 改善

- チェックを外せば自動起動しない運用も可能です。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.2-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページのチェックは既定でオンです。「完了」で起動します。
4. サイレントインストール：`todoflow-0.2.2-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.1 以前から：上書きインストールでデータは保持されます。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- インストーラー自動化：完了ページのチェック状態は既定で `BM_GETCHECK=1`。「完了」でプロセスが 1 つ起動。
- サイレントインストールで `todoflow.exe` 0.2.2、アンインストールでフォルダーとレジストリを削除。GitHub Actions 5 ジョブすべて成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.2)
