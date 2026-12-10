[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.ja.md)

# Todo Flow v0.2.8

看板視覺對齊：移除卡片左側紅色直條，逾期只用日期變紅表示；「新增任務」改為有底色的整條按鈕。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **移除卡片左側紅條**：先前逾期任務的看板卡片帶 3px 紅色左邊框、清單列帶內陰影紅條，視覺上像「錯誤」。現在卡片與清單列都不再有紅條，逾期僅以左下角日期文字變紅表示。
- 逾期日期維持紅色，非逾期日期回到灰色，對比更清楚。

## 優化改進

- **「新增任務」改為整條按鈕**：每欄頂部的新增入口延伸為佔滿欄寬的淺灰底條，帶細描邊與圓角；滑鼠移入時底色與文字加深。在白色欄與淺灰空欄上都能清楚辨識。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.8-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.8-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.8-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.8-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.7 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改樣式，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者，請核對雜湊後再執行。

## 驗證範圍

- CDP 實測：卡片左邊框寬度 `0.8px`（一般描邊，不再有 3px 紅條）、卡片無紅色陰影；逾期日期文字顏色 `rgb(229, 72, 77)`。
- 「新增任務」條：背景 `rgb(245, 245, 245)`、內描邊 1px、圓角 7px，滑鼠移入時底色變深。
- 實機截圖確認看板四欄頂部都是灰底新增條，卡片左側乾淨。
- `vue-tsc`、61 個 vitest 用例、前端生產建置通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.8`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.8)
