[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.ja.md)

# Todo Flow v0.2.15

任務詳情大幅簡化：標題 + 日期 + 正文 + 子任務；子任務可拖進拖出，任務之間也能互相拖曳變成子任務。

## 新增功能

- **任務之間拖曳成子任務**：把一張任務卡片拖到另一張卡片上放開，它會成為該卡片的子任務，並自動對齊到對方的清單。
- **子任務可拖出**：在詳情面板把子任務列拖到看板任一欄，它會脫離原任務，重新變回該清單裡的獨立待辦。
- **拖進來變子任務**：把任一任務（看板卡片或子任務列）拖到詳情面板的「子任務」區域，就會掛到目前任務底下。

## 問題修復

- **卡片拖不動**：`BoardColumn` 早前改版面時把 `.drag-item` 上的 `@dragstart` / `draggable` 綁定弄丟了，看板卡片其實一直拖不起來（拖曳函式還在，只是沒接上）。現已恢復，並補上 `dragend` 收尾。

## 優化改進

- **詳情面板極簡化**：原本一屏塞著標題、日期、備註、子任務、提醒、附件、移動到清單、優先級、四象限、標籤十來個區塊。現在只留
  - 標題（可就地編輯）
  - 日期
  - 正文（一個無邊框、隨內容長高的文字框）
  - 子任務
  - 「更多」摺疊區：提醒、附件、清單/優先級/四象限/標籤
- **正文移除「編輯 / 預覽」雙標籤**：直接就是一個文字框，輸入即存（500ms 防抖 + 失焦落盤）。
- 優先級、移動清單、日期等高頻操作已在右鍵選單，詳情面板不再重複堆疊。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.15-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.15-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.15-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.15-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.14 或更早版本：直接覆蓋安裝，資料不受影響。
- 提醒、附件、清單/優先級/四象限/標籤並未移除，只是收進「更多」摺疊區。
- 資料結構只新增父子關係，同步協定沿用既有 `parentId` 欄位，無協定變更。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 詳情面板結構實測為 `["title-block","due-row","notes-input","subtasks","more-toggle"]`，正文為 `textarea.notes-input`，其餘區塊只在展開「更多」後出現。
- 卡片拖卡片：把任務 A 拖到任務 B 上，A 從看板消失（已成為 B 的子任務）。
- 子任務拖出：開啟 B 的詳情，把 A 的子任務列拖到第一欄，A 重新出現在看板上（`parentId` 已清空），測試資料已還原。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet`、`go test ./app/...` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.15`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機；真實滑鼠拖曳手感（CDP 以合成 DragEvent 驗證邏輯，非真人拖曳）。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.15)
