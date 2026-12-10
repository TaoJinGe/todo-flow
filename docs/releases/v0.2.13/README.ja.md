[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.13

タスク追加とグループ追加の操作を TickTick に合わせました。入力欄は発光せず大きくもならず、下のタスクカードより広くなりません。「グループ追加」は「タスク追加」と同じ全幅バーになり、ホバーはカードとバーだけに効いて列の背景は変わりません。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **タスク追加の入力欄が浮いて見える**：開いた際に `0 0 0 3px` の青い光輪が出て、浮き上がった・大きくなったように見えていました。フォーカス時は枠線をグレーから青に変えるだけで、発光も寸法変化もありません。
- **入力欄がカードより広い**：左右に 6px 広げていたため青い枠がカードの外にはみ出していました。バーも入力欄もカードと完全に同じ幅になりました（いずれも幅 266px、左端 68px）。
- **「グループ追加」の入力欄が極端に小さい**：150×28 でしたが、「タスク追加」と同仕様（266×32、角丸 8px、薄い背景と細い枠、フォーカスは青枠のみ）にしました。
- **「グループ追加」の＋アイコンが無い**：`BoardView` で `AppIcon` を import しておらず、`<AppIcon>` が見知らぬ要素 `<appicon>` として描画されていました。import を追加しました。
- **列全体のホバー変色**：前版で列全体に `:hover` 背景を付けたのは TickTick の挙動の誤解でした。削除し、列の背景は常に透明です（空の列は「まだタスクが無い」ことが分かるよう薄い背景を维持）。

## 改善

- **ホバーは指している要素だけに効く**：タスクカードは薄い背景＋濃い枠線、「タスク追加」「グループ追加」はバー全体が濃くなります。
- **「グループ追加」を列に揃えた**：各列の「タスク追加」と同じ水平線上に、列と同じ幅で並びます。
- タイトルを入力して Enter でグループが作成され、新しい列には「タスク追加」バーが付いてきます（作成ロジックは v0.2.7 から変更なし）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.13-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.13-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.13-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.13-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.12 以前から：上書きインストールでデータは保持されます。
- 操作とスタイルのみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- CDP 実測（入力欄を開いた状態）：カード `x=68 w=266`、バー `x=68 w=266`、入力欄 `x=68 w=266 h=32` で完全に揃っています。入力欄は `box-shadow: none`、フォーカス枠は `rgb(59, 130, 246)`。
- 「グループ追加」バーは `w=266 h=32`、背景 `rgb(250, 250, 250)`、`svg` アイコンも実際に描画されています（以前は存在しない `<appicon>` 要素でした）。
- スタイル確認：`.column:hover` ルールは残っておらず、列背景は `rgba(0, 0, 0, 0)`；`.card:hover` は `border-color` と `background` の両方を持ちます。
- スクリーンショット確認：青い枠線がカードの左右端と揃い、はみ出しも発光もありません。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet`、`go test ./app/...` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.13、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機；この環境では TickTick を撮影できないため、挙動はユーザーの説明に従って実装しています。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.13)
