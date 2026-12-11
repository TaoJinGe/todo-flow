[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.ja.md)

# Todo Flow v0.2.19

任務詳情只剩「標題 + 日期 + 正文」，正文裡直接能寫可勾選的待辦列；同時刪掉 5 個已無入口的元件。

## 新增功能

- **正文裡的待辦列**：任務詳情現在是一篇文件——上方是標題，中間是正文（可寫說明／筆記），下方直接是縮排的待辦列，每列帶勾選框，勾掉即完成。最後一行「+ 新增子任務」點一下就能繼續往下寫，按 Enter 即新增，像在同一篇筆記裡加待辦。

## 問題修復

- **「更多」摺疊區已移除**：上一版把提醒、附件、清單／優先級／四象限／標籤收進「更多」，但這些都是重複入口（優先級、移動清單、日期在右鍵選單裡已有）。現在整塊刪掉，浮窗只剩標題、日期、正文、待辦列四段。
- **刪除無入口的元件**：`ReminderList`、`AttachmentList`、`DetailSchedule`、`TagPicker`、`TimePickerPopover` 共 5 個檔案已無任何引用，全部刪除；連帶 `TaskDetail` 裡的相關匯入與狀態一併清掉。

## 優化改進

- 詳情面板的標題直接就是看板上那筆待辦的名稱，點進去即可修改。
- 待辦列縮排對齊正文，視覺上是同一篇文件的一部分，不再是獨立的「子任務區塊」。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.19-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.19-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.19-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.19-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.18 或更早版本：直接覆蓋安裝，資料不受影響。
- **能力變化**：提醒、附件、標籤、四象限的設定入口已隨元件一起移除，介面裡無法再新增或編輯。後端資料結構、同步協定與既有資料都沒有改動，欄位仍完整保留；若需要找回其中某一項，告訴我，我可以把它掛到右鍵選單。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 詳情面板實測子節點為 `["title-block","due-row","notes-input","checklist"]`，`.more-toggle` 已不存在。
- 正文待辦列實測：點「新增子任務」→ 輸入「驗證正文待辦」→ 按 Enter，新列出現在正文下方且帶勾選框；隨後刪除該列，測試資料已清理。
- 版面實測：待辦容器 `x=507 w=522`、輸入框 `x=539 w=486`，均在浮窗內不溢出。
- 全域掃描：`views/` 無孤立檔案；`components/` 刪除後 5 個元件在 `src` 內的引用數均為 0。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.19`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.19)
