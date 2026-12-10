[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.14

タスクの右クリックメニュー（削除を含む）を追加し、「グループ追加」を列ヘッダーの行へ移動、列タイトルをクリックするとその場で名前を変更できるようにしました。

## 新機能

- **タスクの右クリックメニュー**：カードやリスト行を右クリックすると開きます。TickTick の項目を参考に、本アプリが実際に対応する機能だけを載せています：
  - **優先度**：高 / 中 / 低 / なし の旗を並べ、現在値をハイライト
  - **今日 / 明日**：期日をワンクリック変更
  - **日付をクリア**：期日がある場合のみ表示
  - **リストへ移動**：リスト一覧をインライン展開
  - **完了 / 未完了に戻す**
  - **タスクを複製**
  - **タスク詳細**：右パネルを開く
  - **削除**：赤い危険項目。ゴミ箱から復元できる旨の確認つき
  - Esc で閉じる、外側クリックで閉じる、画面端では内側へ寄せる
- **列タイトルをクリックして改名**：タイトルはホバーで手のカーソルと「編集」ヒントを表示し、クリックで入力欄に変わります。Enter で保存、Esc で取消。リスト単位のグループではリスト名、セクション単位ではセクション名を変更します。

## 修正

- **「グループ追加」の位置が誤り**：タスク追加の行にあり、列タイトルと同じ高さではありませんでした。現在は列ヘッダーと完全に揃っています（実測 `y=92, h=30`）。
- **列タイトルが反応しない**：リスト単位のグループではタイトルがリスト名ですが、改名はセクションモードでのみ有効でした。現在はどちらのモードでも編集できます。

## 改善

- メニューは全体で 1 つだけ描画（`body` へテレポート）するため、カードのスクロールで切れず、状態を各コンポーネントへ渡す必要もありません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.14-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.14-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.14-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.14-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.13 以前から：上書きインストールでデータは保持されます。
- 右クリックメニューと改名の追加のみで、タスクデータ・同期プロトコル・設定は変わりません。
- メニューの文言は既存の翻訳キーを再利用しており、5 言語とも従来どおりの表示です。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- カードを右クリックするとメニューが開き、項目は「今日 / 明日 / 日付をクリア / リストへ移動 / 完了 / 複製 / タスク詳細 / 削除」。
- 実機での値変更：メニューから優先度を「高」にするとカードに赤い旗が付き、メニューから「なし」に戻すと消えます（テストタスクは元に戻しました）。
- Esc：メニュー表示中に Esc を押すと `.task-menu` が DOM から消えます。
- 列タイトル：`Inbox` は `editable` クラスを持ち、クリックで `input.rename-input` が現れてフォーカスされ、現在の名前が入っています。Esc で元に戻り、データは変更されません。
- 位置：グループ追加バー `y=92 h=30`、列ヘッダー `y=92 h=30` で同じ行。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.14、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.14)
