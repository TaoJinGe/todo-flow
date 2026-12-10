[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.ja.md)

# Todo Flow v0.2.10

操作與外觀優化：看板支援 Shift + 滾輪橫向捲動，左側圖示列貼到視窗最頂部，logo 統一為同一個 svg 來源，工作列圖示補齊。

## 新增功能

- **Shift + 滾輪橫向捲動**：按住 Shift 滾動滾輪，向下滾內容往左走（看更右邊的欄），向上滾往右走。不按 Shift 時維持原本的縱向捲動。

## 問題修復

- **工作列圖示缺失**：Wails 在 Windows 上把視窗類別圖示固定成系統通用的「白紙」圖示，執行檔裡雖然有正確圖示，視窗卻沒用上。現在啟動時明確把 exe 內嵌圖示透過 `WM_SETICON` 設為大/小圖示，並宣告 `AppUserModelID`，工作列與 Alt+Tab 都會顯示應用程式自己的圖示。
- **macOS 圖示資源殘留模板圖示**：`build/appicon.icon/Assets/wails_icon_vector.svg` 原本是 Wails 模板的「W」字形，現已替換為本專案 logo。

## 優化改進

- **左側圖示列貼到最頂部**：移除圖示列右側分隔線與內距，圖示列從視窗左上角一路貫穿到底部，logo 就在視窗角落，不再像「網頁裡的框」。
- **移除重複標題**：頂部標題列已顯示目前頁面名稱，內容區同名大標題已刪除。
- **頂部列與內容同色**：移除標題列底色與分隔線，只保留視窗按鈕與拖曳區域。
- **logo 統一同源**：介面內的 logo 直接引用 `frontend/src/assets/logo.svg`，系統匣與工作列圖示來自同一張圖產生的 `build/windows/icon.ico`。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.10-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.10-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.10-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.10-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.9 或更早版本：直接覆蓋安裝，資料不受影響。
- 若工作列仍顯示舊圖示，是 Windows 圖示快取造成，重新啟動檔案總管或重新登入即可更新。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- Shift + 滾輪：臨時製造橫向溢出後實測，向下滾 `scrollLeft 0 → 200`，向上滾 `200 → 80`，不按 Shift 時維持 `0`。
- 版面：圖示列 `x=0, y=0, 高度=視窗高度`，`.view-head h2` 數量為 0（只剩一處標題）。
- logo：介面內 `<img>` 引用 `logo.svg`（打包後為內聯 data URI），與系統匣/工作列同源。
- 視窗圖示：`WM_GETICON(ICON_BIG)` 回傳非零句柄，exe 圖示資源取出後為本專案藍色勾選標記。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：工作列圖示的肉眼效果（本機無法截取互動桌面）、程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.10)
