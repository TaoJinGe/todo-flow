[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.ja.md)

# Todo Flow v0.2.22

編輯浮窗裡的「新增任務」條往下挪了一點，不再緊貼正文、佔用正文的視覺空間。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- 本版本沒有問題修復。

## 優化改進

- **「新增任務」條與正文拉開間距**：原本緊跟在正文下方（間距約 8px），看起來像正文的一部分、也壓住了正文區。現在上邊距 12px，與正文的實測間距由 8px 變為 **20px**，正文區域更鬆快，新增條也更好點。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.22-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.22-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.22-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.22-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.21 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只調整間距，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 實測正文底部到新增條頂部的間距為 **20px**（改前 8px），新增條位於 `y=281`。
- 截圖核對：正文與「新增任務」條之間有明顯留白。
- `vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.22`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.22)
