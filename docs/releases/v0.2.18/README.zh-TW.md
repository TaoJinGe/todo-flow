[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.ja.md)

# Todo Flow v0.2.18

點擊分組名就地改名的輸入框，現在與「新增分組」的命名框完全一致。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **改名框又小又黑**：欄標題的改名輸入框沒有寫 `type="text"`，因此專案裡的輸入框基礎樣式（背景、1px 邊框、圓角、內距、`outline: none`）全都沒匹配上，一直在用瀏覽器預設的 `inset` 粗邊框與 `outline: auto`。現已補上 `type="text"`，並沿用「新增分組」輸入框的尺寸：高 30px、內距 `0 9px`、圓角 8px、字號 12px。
- **「新增分組」輸入框也有相同隱患**：一併補上 `type="text"`，兩者現在真正同款。

## 優化改進

- 改名框在欄頭內橫向自適應（`flex: 1`），寬度隨欄寬變化，不再是固定 130px。
- 聚焦時與新增分組框一致：只把邊框變成主色，沒有外圈光暈。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.18-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.18-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.18-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.18-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.17 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改輸入框樣式，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 兩個輸入框實測計算樣式完全一致：高 30px、內距 `0 9px`、圓角 8px、字號 12px、白底、`0.8px solid` 邊框、聚焦色 `rgb(59,130,246)`、`box-shadow: none`、`outline: none`、`type="text"`。
- 寬度差異符合預期：改名框 190px（填滿欄頭剩餘空間）、新增分組框 266px（整欄寬）。
- 截圖核對：改名框與新增分組框的邊框、圓角、字號相同，不再出現粗黑邊。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.18)
