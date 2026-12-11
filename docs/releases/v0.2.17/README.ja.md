[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.17

前版で入れた列内の区切り線を撤回し、正しい形に戻しました。列全体は塗りつぶさず、タスク追加は薄いグレーの帯、その下は純白にして、色の差だけで区切ります。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **列全体がグレーに塗られていた**：前版は区切りを作るために空の列を `#f7f7f7` で塗ったため、追加バー・空表示・タスクが 1 つのグレーの塊に入り、境界がむしろ分かりにくくなっていました。塗りをやめ、列の背景を純白に戻しました。
- **不要な区切り線**：前版はタスク追加の下に 1px の線を引きましたが、求められていた表現ではありません。削除しました。

## 改善

- タスク追加は**枠なしの薄いグレーの帯**（`--bg-sidebar`）にし、下は純白に。グレーから白への段差そのもので区切り、TickTick と同じ見え方になります。ホバー時は帯全体が一段濃くなります。
- 空の列はグレーの塊をやめ、「タスクなし」の文字だけになり、通常の列と見た目が揃いました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.17-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.17-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.17-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.17-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.16 以前から：上書きインストールでデータは保持されます。
- 列内の配色と枠線のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- 計算スタイル実測：列の背景 `rgba(0, 0, 0, 0)`（透明）、`.add-block` の枠線 `0px`（区切り線なし）、追加バーの背景 `rgb(247, 247, 247)`、`box-shadow: none`、ページ背景 `rgb(255, 255, 255)`。
- 空列を模擬（`empty` クラス）：こちらも透明で、グレーの塊はありません。
- スクリーンショット確認：グレーの帯と白いカードの間は線ではなく白い余白で区切られています。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.17、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.17)
