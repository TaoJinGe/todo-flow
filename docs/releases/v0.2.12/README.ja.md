[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.zh-TW.md) · **日本語**

# Todo Flow v0.2.12

左側レールの 9 個のアイコンをすべて描き直しました。24 グリッドの線画スタイルで統一し、機能に合った形にし、19px から 21px に少し大きくしています。

## 新機能

- 本バージョンに新機能はありません。

## 修正

- **アイコンと機能が一致していない**：一部は汎用アイコンの流用でした（タスクはボード型、4象限は汎用グリッド、完了は素のチェック）。視認性と統一感に欠けていたため、すべて意味に合わせて描き直しました。

## 改善

- **9 個すべて描き直し**（24 グリッド / 線幅 1.6 / 丸い端）：タスクはチェック付きリスト、カレンダーはリングとヘッダー付き、4象限は 4 つの四角、フォーカスは同心円の的、習慣は循環矢印、統計はベースライン＋3 本の増加バー、完了は丸付きチェック、ゴミ箱は蓋付き、設定は中心穴付きの歯車。
- **アイコンを拡大**：19px から 21px へ。50px のレール内で余白とのバランスも保っています。
- **重複なし**：9 個すべて形が異なり、「習慣と統計」「完了とタスク」が見分けにくい問題も解消しました。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.2.12-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.2.12-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/SHA256SUMS.txt) |

## インストール手順

1. `todoflow-0.2.12-windows-amd64-setup.exe` を実行します。
2. 言語を選び、フォルダーを確認します（既定 `C:\Program Files (x86)\Todo Flow`）。
3. 完了ページの「Todo Flow を今すぐ実行する」は既定でオンです。
4. サイレントインストール：`todoflow-0.2.12-windows-amd64-setup.exe /S`。

## アップデートについて

- v0.2.11 以前から：上書きインストールでデータは保持されます。
- アイコンの外観のみの変更で、タスクデータ・同期プロトコル・設定は変わりません。
- 本バージョンは**更新署名キーが未設定**です。未署名として表示されます。

## セキュリティ上の注意

- すべての添付ファイルはローカルでビルドし、`SHA256SUMS.txt` が全添付を網羅します。
- インストーラーは**コード署名されていません**。SmartScreen が警告する場合があります。

## 検証範囲

- レールの 9 個の SVG がすべて描画され、幅属性は `21`、各アイコンは 2〜7 本のパスで構成されています。
- 拡大スクリーンショットを 1 つずつ確認：形と意味が対応し、重複がなく、線の太さも揃っています。
- `vue-tsc`、vitest 61 テスト、本番ビルド、`go vet` すべて成功。GitHub Actions の 5 ジョブも成功。
- サイレントインストールで `todoflow.exe` 0.2.12、アンインストールでフォルダーとレジストリを削除。
- **未検証**：コード署名、Docker、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.12)
