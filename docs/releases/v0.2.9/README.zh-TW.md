[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.ja.md)

# Todo Flow v0.2.9

任務卡片不再出現「已逾期」字樣：過去日期直接顯示具體日期（如「12月7日」），逾期只靠文字變紅表達。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **不再顯示「已逾期」**：先前逾期任務的日期位置會整段替換成「已逾期」三個字，反而看不到實際是哪一天。現在直接顯示具體日期，並用紅色區分逾期。
- 「昨天」也改為顯示具體日期，避免同一天在不同位置出現兩種寫法。

## 優化改進

- 逾期展示統一為「日期 + 紅色」：看板卡片、清單列、四象限、搜尋結果保持一致。
- 「今天 / 明天」仍保留友善寫法，其餘日期一律顯示為「M月D日」或帶年份的完整日期。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.9-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.9-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.9-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.9-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.8 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改日期文案與配色，任務資料、同步協定與設定項均未變動。
- 按到期日分組時，欄位標題仍是「已逾期 / 今天 / 明天 / 最近七天」這類分組名，那是任務分組，不是單筆任務的日期文案。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章，僅校驗 SHA-256。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者，請核對雜湊後再執行。

## 驗證範圍

- CDP 實測：看板 6 個日期膠囊文案為 `12月7日` 這類具體日期，逾期文字顏色 `rgb(229, 72, 77)`，整頁文本中已無「已逾期」。
- 實機截圖確認卡片左下角顯示紅色日期，無「已逾期」字樣。
- `vue-tsc`、61 個 vitest 用例、前端生產建置通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.9`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.9)
