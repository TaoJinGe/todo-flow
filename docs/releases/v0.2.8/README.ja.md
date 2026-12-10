[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.8

ボードの見た目を整えました。カード左側の赤い帯を廃止し、期限切れは日付が赤くなるだけで表現します。「タスクを追加」は背景色付きの全幅バーになりました。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **カード左側の赤い帯を削除**：期限切れのカードには 3px の赤い左枠、リスト行には内側の赤い影があり、エラー表示のように見えていました。現在はカードにも行にも赤い帯はなく、期限切れは日付文字が赤くなるだけで示されます。
- 期限切れの日付は赤のまま、通常の日付はグレーに戻り、コントラストが明確になりました。

## 改善

- **「タスクを追加」を全幅バーに**：各列上部の追加入口が列幅いっぱいの淡いグレー背景のバーになり、細い枠線と角丸が付きます。ホバーで背景と文字が濃くなります。白い列でも薄いグレーの空列でもはっきり読めます。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.8-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.8-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.8-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.8-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.7 以前から：上書きインストールでデータは保持されます。
- スタイルのみの変更で、タスクデータ・同期プロトコル・設定項目は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP：カードの左枠は `0.8px`（通常の輪郭で 3px の赤帯なし）、赤い影なし。期限切れ日付の色は `rgb(229, 72, 77)`。
- 「タスクを追加」バー：背景 `rgb(245, 245, 245)`、内側 1px 枠線、角丸 7px、ホバーで濃くなる。
- 実機スクリーンショットで 4 列すべての上部にグレーの追加バー、カード左側はクリーン。
- `vue-tsc`、vitest 61 テスト、本番ビルドが通過。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.8、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.8)
