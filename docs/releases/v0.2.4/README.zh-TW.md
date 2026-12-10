[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.ja.md)

# Todo Flow v0.2.4

移除左側圖示列的「今天」「收件匣」入口與頁面。任務資料不受影響，仍按清單分欄顯示在待辦看板裡。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- 本版本沒有 bug 修復。

## 優化改進

- **圖示列精簡**：移除「今天」「收件匣」兩個圖示，現為 待辦看板 / 行事曆 / 四象限 / 專注 / 習慣 / 統計，底部仍是 已完成 / 回收筒 / 設定（共 9 個）。
- **頁面同步移除**：刪除 `/today`、`/inbox` 兩個路由；舊連結或歷史記錄指向這兩個位址時自動回到待辦看板；登入成功後跳轉也改為待辦看板。
- **配套清理**：系統匣選單移除「今天」；全域快速鍵移除「開啟收件匣」「開啟今天」兩個動作，設定頁不再出現；「預設頁面」選項移除「今天 / 收件匣」。
- 看板裡的 Inbox 欄照常顯示，任務與清單資料未做任何刪除或遷移。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.4-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.4-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.3 或更早版本：直接覆蓋安裝，資料不受影響。
- 若先前把「預設頁面」設為「今天」或「收件匣」，升級後會自動回落到待辦看板，可在設定中重新選擇。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- CDP 實測：圖示列 9 個按鈕、`.sidebar` 不存在；手動訪問 `#/today` 與 `#/inbox` 均自動跳回 `#/`。
- 設定頁：預設頁面選項為 全部任務/看板/行事曆/專注/上次頁面；快速鍵頁不再出現這兩個動作。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、`vitest` 61 測試、生產建置全部通過；實機靜默安裝為 `0.2.4`，解除安裝後目錄與登錄清空；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.4)
