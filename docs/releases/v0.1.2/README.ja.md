[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.zh-TW.md) · **日本語**

# Todo Flow v0.1.2

本バージョンは v0.1.1 インストーラーの 2 つの不具合を修正します。デスクトップ版の機能、データ形式、同期プロトコル、データベース構造は変わっていません。

## 新機能

- 本バージョンに新機能はありません。インストーラーの不具合修正のみです。

## 修正

- **修正：場所のページでドロップダウンから別のドライブを選んでも、左側のパスが変わらない。**
  原因：ドロップダウンの変更通知が届いた時点ではコンボボックスのテキストがまだ更新されておらず、インストーラーは古いドライブを読んで同じパスを計算していました。選択アイテムのインデックスからドライブを求める方式に変更し、リスト生成時と同じ規則を使います。
  比較：v0.1.1 ではドロップダウンが `D:` でもパスは `C:\Program Files (x86)\Todo Flow` のままでした。修正後は両方が `D:\Program Files (x86)\Todo Flow` になります。
- **修正：ドロップダウン内の文字をドラッグ選択すると青くハイライトされる。**
  原因：コンボボックスが編集可能なスタイルでした。選択専用のスタイルに変更し、文字は編集も選択もできません。クリックでリストを開き、1 クリックで切り替わります。

## 改善

- ドライブ切り替えが UI テキストに依存しなくなり、Windows のメッセージ順序による不確定動作を排除しました。
- インストーラーのバージョンは引き続きビルド変数から注入します（本版は `0.1.2`）。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.1.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.1.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/SHA256SUMS.txt) |

macOS / Linux のデスクトップ版と Windows ARM64 は**提供しません**。これらのプラットフォームは実機検証が完了していません。

## インストール手順

1. `todoflow-0.1.2-windows-amd64-setup.exe` を実行します。
2. インストール言語を選択します（既定はシステム言語）。
3. 「インストール先の選択」でフォルダーを確認します（既定は `C:\Program Files (x86)\Todo Flow`）。別のドライブに入れる場合は右側のドロップダウンからドライブを選ぶと、パスが `<ドライブ>:\Program Files (x86)\Todo Flow` になります。「参照」で任意のフォルダーも選べます。
4. 「インストール」を押します。管理者権限が必要です。
5. サイレントインストール：`todoflow-0.1.2-windows-amd64-setup.exe /S`（既定フォルダー、システム言語）。
6. ポータブル版：`todoflow-0.1.2-windows-amd64.zip` を展開し `todoflow.exe` を実行します。
7. 初回起動時に `%LOCALAPPDATA%\TodoFlow` へデータベースと設定を作成します。アカウントは任意で、完全ローカルでも利用できます。

## アップデートについて

- v0.1.1 から：v0.1.2 を上書きインストールします。インストーラーは前回記録した `InstallLocation` を再利用します。v0.1.1 のアンインストールで `%LOCALAPPDATA%\TodoFlow` のタスクデータは削除されません。
- v0.1.0 から：v0.1.0 は `C:\Program Files\Todo Flow\Todo Flow` に入っていました。「アプリと機能」で旧版をアンインストールしてから本版（既定 `C:\Program Files (x86)\Todo Flow`）をインストールし、二重インストールを避けてください。
- 本バージョンは**更新署名キーが未設定**です。クライアントは未署名として表示し、SHA-256 の整合性のみ検証します。

## セキュリティ上の注意

- すべての添付ファイルはローカル環境でビルドしており、`SHA256SUMS.txt` が全添付を網羅します。ダウンロード後に検証できます。
- インストーラーは**コード署名されていません**。SmartScreen が不明な発行元として警告する場合があるため、ハッシュを確認してから実行してください。
- 同期サーバーは登録無効（`ALLOW_REGISTRATION=false`）で配布されます。最初のアカウント作成時のみ一時的に有効化し、その後は戻してください。
- 本番ではリバースプロキシで TLS を終端してください。JWT シークレットは 32 文字以上のランダム値を使い、`docker/.env` はコミットしないでください。

## 検証範囲

- `makensis 3.13` でビルド成功。インストーラーのバージョン情報は `0.1.2`。
- **実際のマウス操作**（`SetCursorPos` + `mouse_event`、合成ウィンドウメッセージは不使用）でドライブ切り替えを検証：`C:` ↔ `E:` の双方向とも正しく、変わるのはドライブ文字のみ。ドロップダウンの文字は選択できません（`CBS_DROPDOWNLIST`）。
- 既定フォルダーへのサイレントインストールで `todoflow.exe` のバージョンが `0.1.2`、`DisplayVersion / InstallLocation` が正しいことを確認。サイレントアンインストールでフォルダー・レジストリ・ショートカットがすべて削除されました。
- GitHub Actions の CI はリリースコミットで 5 ジョブすべて成功。
- **未検証**：インストーラーのコード署名、Docker の実起動、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.2)
