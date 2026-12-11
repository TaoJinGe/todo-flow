[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.18

列タイトルをその場で改名する入力欄を、「グループ追加」の命名欄と完全に同じ見た目にしました。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **改名欄が小さく黒かった**：列タイトルの入力欄に `type="text"` が無く、アプリの入力欄基本スタイル（背景・1px 枠・角丸・余白・`outline: none`）が一切効かず、ブラウザ既定の太い `inset` 枠と `outline: auto` になっていました。`type="text"` を追加し、グループ追加の欄と同じ寸法（高さ 30px、余白 `0 9px`、角丸 8px、文字 12px）に揃えています。
- **グループ追加の欄にも同じ潜在不具合**：こちらにも `type="text"` を追加し、両者が本当に同仕様になりました。

## 改善

- 改名欄はヘッダー内で横に伸びる（`flex: 1`）ため、固定 130px ではなく列幅に追従します。
- フォーカス時はグループ追加欄と同じく、枠線がアクセント色になるだけで、光彩は出ません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.18-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.18-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.18-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.18-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.17 以前から：上書きインストールでデータは保持されます。
- 入力欄の見た目のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 両方の入力欄が同一の計算スタイル：高さ 30px、余白 `0 9px`、角丸 8px、文字 12px、白背景、`0.8px solid` 枠、フォーカス色 `rgb(59,130,246)`、`box-shadow: none`、`outline: none`、`type="text"`。
- 幅の差は意図どおり：改名 190px（ヘッダーの残り幅）、グループ追加 266px（列幅）。
- スクリーンショット確認：枠・角丸・文字サイズがグループ追加欄と同一で、太い黒枠は消えています。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.18)
