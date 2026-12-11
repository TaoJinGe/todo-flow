[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.ja.md)

# Todo Flow v0.2.30

修掉「刪除收集箱欄跳出《收集箱不能刪除》」這條死路：收集箱現在也能「刪」——清空任務並從看板隱藏，另外任何欄都能直接隱藏，還能一鍵還原。

## 問題修復

- **刪除收集箱欄必然報錯**：收集箱是內建清單，資料層不能真刪，之前點「刪除本欄」只會跳出「收集箱不能刪除」，什麼也沒發生。現在照你的預期處理：
  - 對收集箱點「刪除本欄」→ 確認框寫明「將清空收集箱中的 N 條任務（進回收站）並從看板隱藏這一欄。收集箱是內建清單，無法真正刪除」→ 確認後任務進回收站，這一欄從看板消失。
  - 一般清單仍然是真刪除（任務一併進回收站）。
- **後端提示語**：`收集箱不能刪除（可在看板上刪除該欄，效果是清空並隱藏）`，從別處觸發時也能看懂怎麼辦。

## 新增功能

- **隱藏本欄**：任何清單欄的右鍵選單新增「隱藏本欄」，不動任何資料，只把這一欄從看板收起來。
- **一鍵還原**：有欄被隱藏時，看板末尾出現「已隱藏 N 欄，點這裡還原」，點一下全部回來。隱藏狀態存在本機（`localStorage`），重啟後保持，不上傳、不進同步。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.30-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.30-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.30-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.30-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.29 或更早版本：直接覆蓋安裝，資料不受影響。
- 隱藏狀態只存在本機 `localStorage`，不寫入資料庫、不參與同步；換機後需重新隱藏。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 收集箱「刪除本欄」確認框實測文案：「將清空收集箱中的 44 條任務（進回收站）並從看板隱藏這一欄。收集箱是內建清單，無法真正刪除。繼續？」；點取消後欄仍在（未對真實資料執行刪除）。
- 「隱藏本欄」實測：選單為 `["編輯","清空本欄","隱藏本欄","刪除本欄"]`；點隱藏後欄數 4 → 3，Inbox 欄消失，看板末尾出現「已隱藏 1 欄，點這裡還原」。
- 還原實測：點還原後欄回到 `[Inbox, 项目看板4978, 导入清单, 导入日历]`，還原按鈕消失，`localStorage.tf.hiddenColumns` 歸零為 `[]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實的「刪除收集箱」破壞性路徑（怕誤刪你的資料，只驗證了確認框與取消）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.30)
