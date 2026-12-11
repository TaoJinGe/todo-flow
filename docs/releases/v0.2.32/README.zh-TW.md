[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.ja.md)

# Todo Flow v0.2.32

修掉「空欄被擠窄」：所有欄寬嚴格保持設定裡的值，不再隨裡面有沒有任務變化。

## 問題修復

- **空欄變成窄條**：看板欄在沒有任務時會帶上 `empty` 修飾類，而 `board-view.css` 裡恰好有一條通用的 `.empty { flex: 1 }`（本來是給「整個看板為空」的佔位用）。由於 CSS 類選擇器不區分元素，這條規則也命中了空欄，把它從 `flex: 0 0 auto` 改成可伸縮的 `flex: 1` —— 看板一橫向溢出，空欄就被壓成 110px 左右。
  - 現在把空看板佔位改名為 `.board-empty`，並額外加一條 `.column.empty { flex: 0 0 auto }` 兜底。
- **橫向溢出時欄寬被壓**：修復後實測 9 欄（含 5 個空欄）全部 282px，`flex-shrink` 一律為 `0`。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.32-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.32-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.32-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.32-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.31 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改 CSS 選擇器與類名，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 復現：新建 5 個空欄使看板橫向溢出（`scrollWidth 2081 > clientWidth 1485`），此時空欄的 `flex-shrink` 為 `1`、實測寬度 111~113px。
- 修復後同條件實測：9 欄全部 282px，`flex-shrink` 全部為 `0`，看板仍可橫向捲動。
- 驗證用的 5 個臨時欄已透過右鍵「刪除本欄」刪掉，看板回到原有 4 欄。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.32)