[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.ja.md)

# Todo Flow v0.2.5

移除右上角那排操作圖示，並修復「關閉後系統匣喚不回主視窗」的問題。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **系統匣喚不回視窗（重要）**：Wails v3 處理視窗關閉事件時，會先同步執行 hook，再把一般監聽器丟進 goroutine 併發執行；而「銷毀視窗」的監聽器是 Wails 建立視窗時自己註冊的。所以先前程式碼在 `OnWindowEvent` 裡呼叫 `e.Cancel()` 攔不住銷毀 —— 按下叉號後視窗真的被銷毀，系統匣圖示還在，`Show()` 對已銷毀視窗無效，於是左鍵與右鍵「開啟主介面」都沒反應。
  現在改用 `RegisterHook` 在事件分發前取消，視窗只隱藏不銷毀。
- **幽靈系統匣圖示**：切換語言不再銷毀重建系統匣（銷毀是異步的，會在通知區留下沒有點擊處理函式的圖示），改為重用實例只重建選單。

## 優化改進

- **右上角圖示清空**：頂部列只剩「待辦」標題，清單頭只剩標題、清單/看板切換與排序/分組選擇，共移除 9 個按鈕。
- 保留入口：新增任務用欄內「新增任務」或 `N`；設定用圖示列底部齒輪或 `Ctrl+Shift+,`；搜尋用 `Ctrl+Shift+F`；隱藏視窗用最小化或系統匣選單。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.5-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.5-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.5-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.5-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.4 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 圖示：`.topbar` 內按鈕數 `0`，`.title-row` 內按鈕數 `2`，圖示列 9 項。
- 關閉：送出 `WM_CLOSE` 後 `IsWindow=True`、`IsWindowVisible=False`、行程存活。
- 喚回：向系統匣隱藏視窗投遞真實的 `wmUserSystray(0x0401)` + `WM_LBUTTONUP` 回呼訊息後，視窗恢復可見。
- 執行期狀態：`trayReady=true`、`windowAlive=true`、系統匣選單 10 項完整。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、61 個 vitest 用例、生產建置全部通過；實機靜默安裝為 `0.2.5`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.5)
