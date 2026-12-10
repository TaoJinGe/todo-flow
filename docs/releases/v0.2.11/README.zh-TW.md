[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.ja.md)

# Todo Flow v0.2.11

細節打磨：新增任務列變淺並加寬，習慣圖示不再與統計重複，圖示列懸停提示改為瞬間出現。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **「習慣」圖示與「統計」重複**：兩者原本都是柱狀圖，只差高度。習慣改為圓圈打勾，「統計」保留柱狀圖，八個小圖示現在各自可辨。
- **圖示列懸停提示延遲**：原本使用系統原生 `title` 提示，要停留約 1 秒才彈出。現在改為自繪提示，滑鼠一移上去立即出現，位置隨圖示垂直置中，深色氣泡白色文字。

## 優化改進

- **新增任務列更淺**：底色由 `#f5f5f5` 改為 `#fafafa`（深色主題同步調淺），描邊也相應減淡，不再比卡片重。
- **新增任務列加寬**：左右各向外擴 6px，比下方任務卡片略寬，視覺上與整欄同寬；圓角由 7px 調整為 8px 與卡片一致。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.11-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.11-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.11-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.11-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.10 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改介面細節，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 新增任務列：`x` 由 68 變 62、寬度由 266 變 278（卡片仍為 68/266），底色 `rgb(250, 250, 250)`。
- 圖示：習慣為圓圈打勾、統計為柱狀圖，兩者不再相同；八項標籤為 待辦/日曆/四象限/專注/習慣/統計/已完成/回收筒/設定。
- 懸停提示：`mouseenter` 後 20ms 內 `.rail-tip` 已顯示「習慣」，`transition-duration` 為 `0s`，按鈕已無原生 `title` 屬性。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.11`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.11)
