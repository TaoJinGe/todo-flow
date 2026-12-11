[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.ja.md)

# Todo Flow v0.2.26

修正「刪除本欄按下確認沒反應」：收集箱不能刪，但現在可以**清空本欄**，失敗也不再靜默。

## 新增功能

- **清空本欄**：欄標題右鍵 →「清空本欄」→ 確認框會寫明清空多少條任務 → 任務進回收站，清單本身保留。收集箱（Inbox）用這個入口清空即可。

## 問題修復

- **刪除本欄按了確認沒有反應**：刪除收集箱會被後端拒絕（`收集箱不能刪除`），而當時錯誤沒有回饋到介面，看起來像什麼都沒發生。現在：
  - 刪除失敗會彈出「收集箱不能刪除」提示；
  - 收集箱改為提供「清空本欄」，直接解決「怎麼刪掉誤匯入的那一欄任務」。
- **確認對話框文案**：清空與刪除分成兩條確認，分別說明「任務進回收站、清單保留」與「清單和任務一起刪除」。

## 優化改進

- 新增 `ListService.ClearTasks`，在一個交易內把清單內任務軟刪除並寫入同步變更，回傳清空條數。

## 現在怎麼清掉誤匯入的 639 條

裝上本版：右鍵 `Inbox` 欄標題 →「清空本欄」→ 確認。任務進回收站（可恢復），欄還在，之後可以重新匯入滴答清單的 CSV。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.26-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.26-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.26-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.26-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.25 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只新增清空入口與錯誤提示，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 臨時清單實測：選單為 `["編輯","清空本欄","刪除本欄"]`；確認框文案「將清空清單「tf清空測試」中的 1 條任務（進回收站，可恢復），清單本身保留。繼續？」；確認後卡片數 1 → 0，清單仍在。
- 收集箱刪除實測：彈出「收集箱不能刪除」提示，欄位保持存在。
- 臨時清單驗證後已自行刪除，未觸碰真實資料。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.26)
