[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.ja.md)

# Todo Flow v0.1.2

本版本修復 v0.1.1 安裝程式的兩個缺陷。桌面端功能、資料格式、同步協定與資料庫結構均未變更。

## 新增功能

- 本版本沒有新增功能，只修復安裝程式缺陷。

## 問題修復

- **修復：在目錄頁從下拉選單選擇其他磁碟後，左側路徑沒有跟著變。**
  原因：下拉選單的變更通知觸發時，下拉方塊的文字尚未更新，程式讀到的是舊磁碟代號，因此算出的路徑與原本相同。現改為依「選取項目索引」推導磁碟代號，與填入清單的規則一致。
  對照：v0.1.1 中下拉顯示 `D:` 但路徑仍是 `C:\Program Files (x86)\Todo Flow`；修復後兩者同步變為 `D:\Program Files (x86)\Todo Flow`。
- **修復：下拉選單內的文字可以被圈選變藍。**
  原因：下拉方塊使用可編輯樣式。現改為「只能從清單選擇」的樣式，文字不可編輯、不會被圈選，點擊展開清單、點一下即切換。

## 優化改進

- 磁碟切換不再依賴介面文字，避免不同 Windows 訊息時序造成的非確定行為。
- 安裝程式版本號持續由建置變數統一注入（本版 `0.1.2`）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.1.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.1.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端與 Windows ARM64 安裝包，這些平台尚未完成實機驗證。

## 安裝說明

1. 執行 `todoflow-0.1.2-windows-amd64-setup.exe`。
2. 首頁選擇安裝語言（預設跟隨系統語言）。
3. 在「選擇目標位置」頁確認安裝目錄，預設 `C:\Program Files (x86)\Todo Flow`；要安裝到其他磁碟時，點右側磁碟下拉選單，從清單選一個磁碟，路徑會同步變成 `<磁碟>:\Program Files (x86)\Todo Flow`；也可以點「瀏覽」選擇任意資料夾。
4. 按「安裝」；安裝程式需要系統管理員權限。
5. 靜默安裝：`todoflow-0.1.2-windows-amd64-setup.exe /S`（預設目錄與系統語言）。
6. 綠色版：解壓縮 `todoflow-0.1.2-windows-amd64.zip`，直接執行 `todoflow.exe`。
7. 首次啟動會在 `%LOCALAPPDATA%\TodoFlow` 建立資料庫與設定；帳號為選用，純本機即可使用。

## 更新說明

- 從 v0.1.1 升級：直接安裝 v0.1.2 覆蓋即可，安裝目錄會沿用上次記錄的 `InstallLocation`；解除安裝 v0.1.1 不會刪除 `%LOCALAPPDATA%\TodoFlow` 中的任務資料。
- 從 v0.1.0 升級：v0.1.0 安裝在 `C:\Program Files\Todo Flow\Todo Flow`，建議先在「應用程式與功能」解除安裝舊版，再安裝本版（預設 `C:\Program Files (x86)\Todo Flow`），避免兩份程式並存。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章，僅校驗 SHA-256 完整性。

## 安全提示

- 所有附件均為本機原生環境建置，`SHA256SUMS.txt` 涵蓋全部附件，下載後可自行校驗。
- 安裝程式**未做程式碼簽章**，Windows SmartScreen 可能提示未知發行者，請先核對雜湊再執行。
- 同步伺服端預設關閉註冊（`ALLOW_REGISTRATION=false`），首次建立帳號時暫時開啟，建立後請改回。
- 生產部署請用反向代理終止 TLS；伺服端 JWT 金鑰請使用至少 32 字元隨機值，`docker/.env` 不得提交。

## 驗證範圍

- `makensis 3.13` 編譯通過，安裝程式版本資訊為 `0.1.2`。
- 以**真實滑鼠點擊**（`SetCursorPos` + `mouse_event`，不使用合成視窗訊息）驗證磁碟切換：`C:` ↔ `E:` 雙向皆正確，路徑只變磁碟代號；下拉文字不可圈選（`CBS_DROPDOWNLIST`）。
- 實機靜默安裝至預設目錄後 `todoflow.exe` 版本為 `0.1.2`，登錄值 `DisplayVersion / InstallLocation` 正確；靜默解除安裝後目錄、登錄、捷徑全部清除。
- 雲端 CI（GitHub Actions）在發布提交上五個 job 全部通過。
- **未驗證**：安裝程式程式碼簽章、Docker 容器實際執行、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.2)
