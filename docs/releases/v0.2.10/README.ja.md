[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.10

操作性と見た目の改善：ボードを Shift + ホイールで横スクロール、左のアイコンレールをウィンドウ最上部まで、ロゴを単一の SVG に統一、タスクバーのアイコンも設定しました。

## 新機能

- **Shift + ホイールで横スクロール**：Shift を押しながらホイールを回すと、下方向で内容が左へ（右側の列が見える）、上方向で右へ移動します。Shift なしでは従来どおり縦スクロールです。

## 修正

- **タスクバーのアイコンが出ない**：Windows では Wails がウィンドウクラスのアイコンをシステム標準のものに固定するため、exe に正しいアイコンが入っていてもウィンドウに使われていませんでした。起動時に `WM_SETICON` で exe 内のアイコンを大/小アイコンに設定し、`AppUserModelID` も宣言するようにしたので、タスクバーと Alt+Tab に本来のアイコンが出ます。
- **macOS アイコン資産にテンプレートのアイコンが残っていた**：`build/appicon.icon/Assets/wails_icon_vector.svg` は Wails テンプレートの「W」でした。本プロジェクトのロゴに置き換えました。

## 改善

- **アイコンレールを最上部へ**：右側の区切り線と余白を削除し、レールはウィンドウ左上から下端まで貫通します。ロゴはウィンドウの角に置かれ、「Web ページの中の枠」に見えません。
- **重複タイトルを削除**：タイトルバーに現在のページ名があるため、内容側の同じ見出しを削除しました。
- **タイトルバーを内容と同色に**：背景と区切り線をなくし、ウィンドウボタンとドラッグ領域だけを残しました。
- **ロゴの単一ソース化**：画面内のロゴは `frontend/src/assets/logo.svg` を直接参照し、トレイとタスクバーのアイコンは同じ図から作った `build/windows/icon.ico` です。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.10-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.10-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.10-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.10-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.9 以前から：上書きインストールでデータは保持されます。
- タスクバーに古いアイコンが残る場合は Windows のアイコンキャッシュです。エクスプローラーを再起動するか、サインインし直してください。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- Shift + ホイール：横方向のオーバーフローを作って実測。下方向で `scrollLeft 0 → 200`、上方向で `200 → 80`、Shift なしでは `0` のまま。
- レイアウト：レールは `x=0, y=0, 高さ=ウィンドウ高さ`、`.view-head h2` は 0 個（タイトルは 1 か所のみ）。
- ロゴ：画面内の `<img>` が `logo.svg` を参照（バンドルでは data URI にインライン化）し、トレイ/タスクバーと同一。
- ウィンドウアイコン：`WM_GETICON(ICON_BIG)` が非ゼロのハンドルを返し、exe から抽出したアイコンは本プロジェクトの青いチェックマーク。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、vitest 61 テスト、本番ビルドすべて成功。GitHub Actions の 5 ジョブも成功。
- **未検証**：タスクバーでの見た目（この環境では対話的デスクトップをキャプチャできない）、コード署名、Docker、macOS/Linux/ARM64。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.10)
