[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.ja.md)

# Todo Flow v0.2.12

左側圖示列的 9 個圖示全部重新繪製：統一 24 柵格線性風格，圖形貼合各自功能，尺寸由 19px 提升到 21px。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **圖示與功能不符**：先前部分圖示借用通用圖示（「待辦」用看板方塊、「四象限」用通用網格、「已完成」用普通對勾），辨識度低且風格不統一。現在每個圖示都依功能重新設計。

## 優化改進

- **九個圖示全部重繪**，統一 24 柵格、1.6 描邊、圓頭圓角：待辦為「清單 + 勾選」、日曆為「帶裝訂耳與表頭」、四象限為「四個方格」、專注為「同心圓靶心」、習慣為「循環箭頭」、統計為「基線 + 三根遞增柱」、已完成為「圓圈打勾」、回收筒為「帶蓋垃圾桶」、設定為「齒輪 + 中心孔」。
- **圖示放大**：尺寸由 19px 調整為 21px，視覺上更清楚，仍與 50px 圖示列留白協調。
- **互不重複**：九個圖示形狀各自獨立，先前「習慣 / 統計」都像柱狀圖、「已完成 / 待辦」都像對勾的問題一併解決。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.12-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.12-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.12-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.12-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.11 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改圖示外觀，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 實測圖示列 9 個 SVG 全部渲染，寬度屬性為 `21`，每個圖示由 2–7 條路徑組成。
- 逐張放大截圖核對：形狀與含義對應正確，九個互不重複，深淺與描邊一致。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.12`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.12)
