[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.ja.md)

# Todo Flow v0.1.4

本版本只調整任務勾選框樣式：由圓形改為圓角方形，勾選後為藍底白色對勾，與應用程式 logo 的方形圓角一致。資料與功能無變化。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- 修復「已完成」任務勾選框裡的對勾圖示被 flex 壓成 0 寬度、只看得到純色方塊的問題（圖示改為不可壓縮）。

## 優化改進

- 任務勾選框由圓形改為 5px 圓角方形：未勾選為細邊框空心方框，完成後為藍底白色對勾。
- 行事曆任務膠囊中的小勾選框同步改為 4px 圓角方形。
- 未勾選狀態滑鼠移入時，邊框變為主題藍。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.1.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.1.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端與 Windows ARM64 安裝包。

## 安裝說明

1. 執行 `todoflow-0.1.4-windows-amd64-setup.exe`。
2. 選擇安裝語言，於目錄頁確認位置（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 靜默安裝：`todoflow-0.1.4-windows-amd64-setup.exe /S`。
4. 綠色版：解壓縮 `todoflow-0.1.4-windows-amd64.zip`，執行 `todoflow.exe`。
5. 資料存放於 `%LOCALAPPDATA%\TodoFlow`；帳號為選用。

## 更新說明

- 從 v0.1.3 或更早版本：直接安裝本版覆蓋即可，`InstallLocation` 與本機資料不受影響。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。
- 生產部署請用反向代理終止 TLS，JWT 金鑰使用 32 字元以上隨機值。

## 驗證範圍

- 以 WebView2 CDP 驅動真實介面並放大截圖：未勾選為圓角方框、已勾選為藍底白色對勾（圖示 11×11 正常渲染，先前寬度為 0）。
- `vue-tsc --noEmit` 0 錯誤、生產建置通過；`go vet` 與 `go test ./app/...` 通過。
- 實機靜默安裝後 `todoflow.exe` 為 `0.1.4`，解除安裝後目錄與登錄清空。
- 雲端 CI 於發布提交上五個 job 全部通過。
- **未驗證**：安裝程式程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.4)
