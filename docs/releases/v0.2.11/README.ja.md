[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.11

細部の仕上げ：タスク追加バーを明るく広く、習慣アイコンが統計と重複しないように、レールのツールチップを即時表示に変更しました。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **「習慣」アイコンが「統計」と重複**：どちらも棒グラフで高さだけが違いました。習慣は丸にチェック、統計は棒グラフのままにし、8 つのアイコンが区別できるようになりました。
- **レールのツールチップが遅い**：従来は OS 標準の `title` で約 1 秒待ってから表示されていました。アプリ側で描画するようにし、ポインタが入った瞬間に表示されます（アイコン中央に揃えた濃色の吹き出し）。

## 改善

- **タスク追加バーを明るく**：背景を `#f5f5f5` から `#fafafa` に（ダークテーマも同様に明るく）、枠線も薄くしてカードより重く見えないようにしました。
- **タスク追加バーを広く**：左右に 6px ずつ広げてカードよりわずかに大きくし、列幅に揃えました。角丸は 7px からカードと同じ 8px に。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.11-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.11-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.11-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.11-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.10 以前から：上書きインストールでデータは保持されます。
- UI の細部のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- タスク追加バー：`x` が 68→62、幅が 266→278（カードは 68/266 のまま）、背景は `rgb(250, 250, 250)`。
- アイコン：習慣は丸にチェック、統計は棒グラフで別物に。8 項目のラベルは タスク/カレンダー/4象限/フォーカス/習慣/統計/完了済み/ゴミ箱/設定。
- ツールチップ：`mouseenter` から 20ms 以内に `.rail-tip` が「習慣」を表示、`transition-duration` は `0s`、ボタンに標準 `title` は付いていません。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 61 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.11、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.11)
