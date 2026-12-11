[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.ja.md)

# Todo Flow v0.2.23

支援滴答清單 CSV 備份（v7.2）：匯入能完整讀入，匯出也寫成滴答清單的原生格式，兩邊可互導。

## 新增功能

- **滴答清單備份雙向相容**：
  - **匯入**：設定 → 資料 → 匯入，選取滴答清單匯出的 `.csv` 即可。支援它的頭部元資訊（Date / Version / Status 三段）與 25 欄官方表頭。
  - **匯出**：設定 → 資料 → 匯出 CSV 產生的就是滴答清單 v7.2 格式，滴答清單也能直接匯入。

## 問題修復

- **第一欄一空就整份不匯入**：解析器用「第一欄非空」判斷有效列，而滴答清單備份的 `Folder Name` 常常整欄為空，導致一列都讀不到。現在改為「本列任一欄位非空且有標題」。
- **全天任務日期整體差一天**：滴答清單寫的是 UTC 時間戳（`2026-12-10T16:00:00+0000` 配 `Asia/Shanghai`），原本直接按 UTC 取日期。現在統一換算成本地時間再取日期。
- **已完成任務被當成待辦**：滴答清單用 `Status` 欄（0 正常 / 2 已完成 / -1 放棄），沒有布林勾選欄。現在依 `Status` 判定完成。
- **看板欄遺失**：滴答清單的 `Column Name` 是清單內的看板欄，現在會依欄重建為分組（section），任務進對應分組，版面與原本一致。
- **清單式任務沒拆開**：`Kind=CHECKLIST` 的任務正文用 `▫` 逐條列待辦，行分隔符是 `\r`。現在正確拆分為「備註 + 子任務」，實測 2 條清單式任務拆出 7 個子任務。
- **重複規則匯入後失效**：資料庫存的是 `repeat.Rule` 的 JSON，原本把 `FREQ=DAILY` 原樣塞進去會報「重複規則無效」。現在雙向轉換。
- **日期面板的「重複」設定存不進去**：下拉選單寫的是 `daily` 這種關鍵字，後端要求 JSON，儲存必定失敗。現在前端序列化為標準 JSON。

## 優化改進

- **匯入檔案選擇框**新增「滴答清單備份 / 所有檔案」兩個篩選項，不再只能選 `.json`。
- **判重依狀態區分**：相同標題與日期的已完成與未完成不再被誤判為同一條。
- **開始日期、標籤與 RRULE 的 INTERVAL** 也一併對應。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.23-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.23-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.23-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.23-windows-amd64-setup.exe /S`。

## 匯入自己的滴答清單備份

1. 在滴答清單匯出 CSV 備份。
2. 開啟 Todo Flow → 設定 → 資料 → 匯入 → 選擇該 `.csv`。
3. 先看預覽統計，確認無誤後套用。

已用一份真實的滴答清單備份（761 列）驗證：**753 條任務、38 個分組、2 個標籤、0 條錯誤**。

## 更新說明

- 從 v0.2.22 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改 CSV 匯入匯出與重複規則序列化，任務資料結構與同步協定未變。
- **已知差異**：滴答清單的 `Reminder`（提醒）欄未匯入（提醒介面已移除）；`Created Time` / `Completed Time` 不保留原始時間。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 真實備份匯入（臨時資料庫，未動正式資料）：`tasks=753 sections=38 tags=2 skipped=15 errors=0`；完成 105 條（另 8 條屬重複列被跳過）、全天 565 條、帶分組 748 條、重複規則 9 條、子任務 9 條。
- 日期換算：`2026-12-10T16:00:00+0000`（Asia/Shanghai、全天）匯入為本地 `2026-12-11`。
- 清單式任務：`翻译软件待办` 拆出 1 條子任務，`GEO项目流程` 拆出 6 條。
- 往返一致性：匯出後再匯入，任務數與分組數完全一致（748 → 748，38 → 38）。
- 統計口徑已用獨立腳本核對：761 列 − 15 條完全重複 + 7 條清單子任務 = 753。
- `go vet`、`go test ./app/...`、`vue-tsc`、61 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：把匯出的 CSV 再匯回滴答清單官方客戶端（本機沒有滴答清單）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.23)
