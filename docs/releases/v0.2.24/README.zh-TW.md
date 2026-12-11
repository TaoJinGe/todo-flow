[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.ja.md)

# Todo Flow v0.2.24

修正匯入後只剩一欄的問題（滴答清單的看板欄現在直接變成看板上的欄），並移除欄頭的折疊箭頭。

## 問題修復

- **匯入後只剩一欄**：上一版把滴答清單的 `Column Name`（看板欄）建成「分組」，而本程式的看板首頁是按**清單**分欄，分組預設不顯示，於是所有任務擠在唯一的 Inbox 一欄。現在改為**把每個看板欄直接建成清單**——本程式「一個清單 = 看板的一欄」，匯入後立刻恢復原本的多欄版面。
- **欄頭多了折疊箭頭**：欄標題前的 `∨` 展開／收合箭頭已移除，欄不支援折疊。

## 優化改進

- 判重範圍隨欄分開：不同欄裡的同名同日任務不再互相判重，實測跳過列數由 15 降到 8。
- 相關 `toggle-collapse` 綁定一併清理。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.24-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.24-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.24-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.24-windows-amd64-setup.exe /S`。

## 已經用 v0.2.23 匯入過的資料怎麼辦

那批任務都堆在 Inbox 一欄裡，欄名沒有寫進資料庫，需要重新匯入一次：

1. 設定 → 資料 → 備份清單：如果有匯入前的自動備份，先**還原**它（最乾淨）。
2. 沒有備份的話：在 Inbox 該欄的清單檢視進入批次選取，把誤匯入的任務刪掉（進回收站），再匯入一次。
3. 裝上 v0.2.24 後重新執行：設定 → 資料 → 匯入 → 選擇滴答清單的 CSV。

## 更新說明

- 從 v0.2.23 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改 CSV 匯入的歸類方式與欄頭樣式，任務資料結構、同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 真實備份匯入（臨時資料庫）：`tasks=760 lists=38 tags=2 skipped=8 errors=0`，分組數為 0；完成 105 條、全天 572 條、重複規則 9 條、子任務 9 條。
- 往返一致性：匯出後再匯入，任務數與清單數均不變（760 → 760，清單 38 → 38）。
- 欄頭實測：4 欄（含空欄），`.col-head .collapse` 數量為 **0**。
- `go vet`、`go test ./app/...`、`vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：把匯出的 CSV 再匯回滴答清單官方客戶端；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.24)
