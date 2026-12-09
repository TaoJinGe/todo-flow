[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.ja.md)

# Todo Flow v0.1.1

本版本只修改安裝程式，桌面端功能與 v0.1.0 相同；資料格式、同步協定、資料庫結構均未變更。

## 新增功能

- **可選擇安裝語言**：安裝精靈第一步可選 简体中文 / English / 繁體中文 / 日本語 / Español，預設跟隨系統語言（中文系統預設簡體中文）。選擇其他語言時，安裝程式會以該語言重新啟動一次，之後所有頁面與按鈕皆為該語言。
- **可選擇安裝磁碟**：目錄頁新增磁碟下拉選單，只列出本機實際存在的固定磁碟與可移除磁碟（光碟機、`subst` 虛擬磁碟不會出現）；切換磁碟後路徑自動變為 `<磁碟>:\Program Files (x86)\Todo Flow`，僅替換磁碟代號。
- **可用空間提示**：目錄頁即時顯示目標磁碟剩餘空間，切換磁碟時同步更新。

## 問題修復

- 修復安裝介面先前全英文的問題：語言選擇、歡迎頁、目錄頁、完成頁與提示文字皆已本地化。
- 修復解除安裝後殘留空目錄的問題（解除安裝程式的工作目錄仍在安裝目錄內，導致無法刪除）。

## 優化改進

- 預設安裝位置改為 `C:\Program Files (x86)\Todo Flow`，與安裝精靈顯示一致。
- 安裝時寫入 `InstallLocation` 登錄值，再次安裝會預設沿用上次選擇的位置。
- 安裝程式版本號改由建置變數統一注入，避免安裝程式與程式版本不一致。
- 靜默安裝／卸載（`/S`）維持可用，且靜默安裝不會彈出語言選擇。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.1.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.1.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端與 Windows ARM64 安裝包，這些平台尚未完成實機驗證。

## 安裝說明

1. 執行 `todoflow-0.1.1-windows-amd64-setup.exe`。
2. 首頁選擇安裝語言；若要更換語言，選好後安裝程式會自動重新啟動一次。
3. 在「選擇目標位置」頁確認安裝目錄，預設 `C:\Program Files (x86)\Todo Flow`；要安裝到其他磁碟時使用右側下拉選單切換磁碟，或按「瀏覽」選擇任意資料夾。
4. 按「安裝」開始；安裝程式需要系統管理員權限。
5. 靜默安裝：`todoflow-0.1.1-windows-amd64-setup.exe /S`（使用預設目錄與系統語言）。
6. 綠色版：解壓縮 `todoflow-0.1.1-windows-amd64.zip`，直接執行 `todoflow.exe`。
7. 首次啟動會在 `%LOCALAPPDATA%\TodoFlow` 建立資料庫與設定；帳號為選用，純本機即可使用。

## 更新說明

- 從 v0.1.0 升級：直接安裝 v0.1.1 即可，程式功能與資料格式不變。
- **請注意安裝位置變更**：v0.1.0 安裝到 `C:\Program Files\Todo Flow\Todo Flow`，v0.1.1 預設安裝到 `C:\Program Files (x86)\Todo Flow`。升級前建議先在 Windows「應用程式與功能」解除安裝舊版，再安裝新版，避免兩份程式並存；解除安裝不會刪除 `%LOCALAPPDATA%\TodoFlow` 中的任務資料。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章，僅校驗 SHA-256 完整性。

## 安全提示

- 所有附件均為本機原生環境建置，`SHA256SUMS.txt` 涵蓋全部附件，下載後可自行校驗。
- 安裝程式**未做程式碼簽章**，Windows SmartScreen 可能提示未知發行者，請先核對雜湊再執行。
- 同步伺服端預設關閉註冊（`ALLOW_REGISTRATION=false`），首次建立帳號時暫時開啟，建立後請改回。
- 生產部署請用反向代理終止 TLS；伺服端 JWT 金鑰請使用至少 32 字元隨機值，`docker/.env` 不得提交。

## 驗證範圍

- `makensis 3.13` 編譯通過（5 個語言表、4 個頁面），安裝程式版本資訊為 `0.1.1`。
- 實機截圖驗證：語言選擇頁（預設簡體中文，按鈕「確定／取消」）、目錄頁預設 `C:\Program Files (x86)\Todo Flow`、切換磁碟後路徑僅磁碟代號變化、選擇 English 後介面全英文。
- 實機靜默安裝至預設目錄後 `todoflow.exe` 版本為 `0.1.1`，登錄值 `DisplayName / DisplayVersion / InstallLocation` 正確；靜默解除安裝後目錄、登錄、捷徑全部清除。
- 雲端 CI（GitHub Actions）在發布提交上五個 job 全部通過。
- **未驗證**：安裝程式程式碼簽章、Docker 容器實際執行、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.1)
