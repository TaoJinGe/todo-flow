[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.zh-TW.md) · **日本語**

# Todo Flow v0.1.1

本バージョンはインストーラーのみの変更です。デスクトップ版の機能は v0.1.0 と同一で、データ形式・同期プロトコル・データベース構造は変わっていません。

## 新機能

- **インストール言語の選択**：最初のページで 简体中文 / English / 繁體中文 / 日本語 / Español を選択できます（既定はシステム言語）。別の言語を選ぶと、その言語でインストーラーが一度だけ再起動し、以降のすべてのページとボタンがその言語になります。
- **インストール先ドライブの選択**：場所のページにドライブのドロップダウンを追加しました。実際に存在する固定ディスクとリムーバブルディスクのみを表示します（光学ドライブや `subst` の仮想ドライブは表示されません）。切り替えるとパスは `<ドライブ>:\Program Files (x86)\Todo Flow` となり、変わるのはドライブ文字だけです。
- **空き容量の表示**：場所のページにインストール先ドライブの実際の空き容量を表示し、ドライブ切り替え時に更新します。

## 修正

- インストーラー UI が英語のみだった問題を修正しました。言語ページ、ようこそページ、場所のページ、完了ページ、ヒントがすべてローカライズされています。
- アンインストール後に空のフォルダーが残る問題を修正しました（アンインストーラーの作業ディレクトリがインストール先内にあったため）。

## 改善

- 既定のインストール先を `C:\Program Files (x86)\Todo Flow` に変更し、ウィザードの表示と一致させました。
- `InstallLocation` をレジストリに書き込むため、再インストール時は前回の場所が既定になります。
- インストーラーのバージョンをビルド変数から注入するようにし、パッケージとプログラムの版ずれを防ぎます。
- サイレントインストール／アンインストール（`/S`）は引き続き利用でき、サイレント時は言語ページを表示しません。

## ダウンロード

| プラットフォーム | 種類 | ダウンロード |
| --- | --- | --- |
| Windows x64 | **推奨**：インストーラー（NSIS） | [todoflow-0.1.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64-setup.exe) |
| Windows x64 | ポータブル版（zip） | [todoflow-0.1.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64.zip) |
| サーバー | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-windows-amd64.exe) |
| サーバー | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-linux-amd64) |
| 検証 | SHA-256 リスト | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/SHA256SUMS.txt) |

macOS / Linux のデスクトップ版と Windows ARM64 は**提供しません**。これらのプラットフォームは実機検証が完了していません。

## インストール手順

1. `todoflow-0.1.1-windows-amd64-setup.exe` を実行します。
2. 最初のページで言語を選択します。変更した場合はインストーラーが一度再起動します。
3. 「インストール先の選択」でフォルダーを確認します（既定は `C:\Program Files (x86)\Todo Flow`）。別のドライブに入れる場合はドロップダウンか「参照」を使います。
4. 「インストール」を押します。管理者権限が必要です。
5. サイレントインストール：`todoflow-0.1.1-windows-amd64-setup.exe /S`（既定フォルダー、システム言語）。
6. ポータブル版：`todoflow-0.1.1-windows-amd64.zip` を展開し `todoflow.exe` を実行します。
7. 初回起動時に `%LOCALAPPDATA%\TodoFlow` へデータベースと設定を作成します。アカウントは任意で、完全ローカルでも利用できます。

## アップデートについて

- v0.1.0 からの更新：v0.1.1 をそのままインストールしてください。機能とデータ形式は変わりません。
- **インストール先が変わります**：v0.1.0 は `C:\Program Files\Todo Flow\Todo Flow` に、v0.1.1 は既定で `C:\Program Files (x86)\Todo Flow` に入ります。二重インストールを避けるため、Windows の「アプリと機能」で旧版をアンインストールしてから本版をインストールしてください。アンインストールしても `%LOCALAPPDATA%\TodoFlow` のタスクデータは削除されません。
- 本バージョンは**更新署名キーが未設定**です。クライアントは未署名として表示し、SHA-256 の整合性のみ検証します。

## セキュリティ上の注意

- すべての添付ファイルはローカル環境でビルドしており、`SHA256SUMS.txt` が全添付を網羅します。ダウンロード後に検証できます。
- インストーラーは**コード署名されていません**。SmartScreen が不明な発行元として警告する場合があるため、ハッシュを確認してから実行してください。
- 同期サーバーは登録無効（`ALLOW_REGISTRATION=false`）で配布されます。最初のアカウント作成時のみ一時的に有効化し、その後は戻してください。
- 本番ではリバースプロキシで TLS を終端してください。JWT シークレットは 32 文字以上のランダム値を使い、`docker/.env` はコミットしないでください。

## 検証範囲

- `makensis 3.13` でビルド成功（言語テーブル 5、ページ 4）。インストーラーのバージョン情報は `0.1.1`。
- 実機のスクリーンショットで確認：言語ページ（簡体字中国語が既定、「確定／キャンセル」ボタン）、場所のページの既定 `C:\Program Files (x86)\Todo Flow`、ドライブ切り替えでドライブ文字のみ変化、English 選択後に UI 全体が英語。
- 既定フォルダーへのサイレントインストールで `todoflow.exe` のバージョンが `0.1.1`、`DisplayName / DisplayVersion / InstallLocation` が正しいことを確認。サイレントアンインストールでフォルダー・レジストリ・ショートカットがすべて削除されました。
- GitHub Actions の CI はリリースコミットで 5 ジョブすべて成功。
- **未検証**：インストーラーのコード署名、Docker の実起動、macOS/Linux/ARM64 の実機動作。

[Release ページに戻る](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.1)
