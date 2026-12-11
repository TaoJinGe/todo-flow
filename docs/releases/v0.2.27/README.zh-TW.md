[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.ja.md)

# Todo Flow v0.2.27

看板欄的捲軸改為「預設不顯示、游標移入或捲動時才出現」，並重做成現代的圓角細條。

## 優化改進

- **捲軸預設隱藏**：欄內不再常駐一條灰條。游標移到某一欄、或在該欄內捲動時，滑塊才淡入；捲完約 0.9 秒自動隱去。
- **樣式現代化**：寬 10px、圓角 999px、無上下箭頭，滑塊為 `rgba(150,158,170,0.55)` 半透明灰，游標移入加深到 `0.85`；軌道完全透明，靠 3px 透明邊框做出懸浮細條的觀感。
- **不再擠動版面**：使用 `scrollbar-gutter: stable` 預留槽位，捲軸出現／消失時卡片不會左右跳。
- **全應用捲軸統一**：原本 `.scroll` 上有一句 `scrollbar-width: thin`，它會讓 Chromium **忽略** `::-webkit-scrollbar` 自訂樣式（這也是原生箭頭捲軸一直沒被覆蓋的原因）。移除後，全域統一使用圓角半透明滑塊。

## 問題修復

- **原生捲軸帶箭頭、樣式無法自訂**：根因是標準屬性 `scrollbar-width` 與 `::-webkit-scrollbar` 互斥，設定前者會讓後者失效。現在只使用 `::-webkit-scrollbar` 系列偽元素。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.27-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.27-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.27-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.27-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.26 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改樣式，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 計算樣式實測：`::-webkit-scrollbar` 寬 10px、滑塊 `border-radius: 999px`、`scrollbar-gutter: stable`、預留 10px（`offsetWidth - clientWidth`）。
- 三種狀態截圖核對（依裝置像素比 1.25 換算座標）：游標移開時該欄**沒有捲軸**；游標移入時出現圓角細條；捲動時同樣顯示（`col-body.scrolling`）。
- 捲動仍正常：CDP 真實滾輪輸入後欄體 `scrollTop 0 → 200`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.27)
