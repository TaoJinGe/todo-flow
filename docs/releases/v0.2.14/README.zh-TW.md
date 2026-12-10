[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.ja.md)

# Todo Flow v0.2.14

新增任務右鍵選單（含刪除），「新增分組」移到欄標題那一列，點擊任一欄標題即可就地改名。

## 新增功能

- **任務右鍵選單**：在任務卡片或清單列上按右鍵開啟。參考滴答清單的常用項目，只保留本專案真正支援的能力：
  - **優先級**：一排旗標，高 / 中 / 低 / 無，目前值高亮
  - **今天 / 明天**：一鍵改到期日
  - **清除日期**：僅在任務已有日期時出現
  - **移動到清單**：展開內嵌清單列表
  - **完成 / 取消完成**
  - **複製任務**
  - **任務詳情**：開啟右側面板
  - **刪除**：紅色危險項，附「可在回收筒還原」的二次確認
  - 支援 Esc 關閉、點擊選單外關閉、靠邊自動內縮避免被視窗裁切
- **點擊欄標題改名**：標題懸停有手型與「編輯」提示，點擊就地變成輸入框，Enter 儲存、Esc 取消。按清單分組時改的是清單名，按分組時改的是分組名。

## 問題修復

- **「新增分組」位置錯**：原本落在「新增任務」那一列，與欄標題不在同一水平線。現在與各欄標題同高同列（實測兩者 `y=92, h=30`）。
- **欄標題點不動**：按清單分組時標題是清單名，但改名能力只在「按分組」模式下啟用，點上去沒有反應。現在兩種模式都能編輯。

## 優化改進

- 右鍵選單為全域單例渲染（掛在 `body` 上），不會隨卡片捲動被裁切，也不需把選單狀態層層往下傳。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.14-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.14-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.14-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.14-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.13 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本新增右鍵選單與改名能力，任務資料、同步協定與設定項均未變動。
- 選單文案全部沿用既有翻譯鍵，五種語言顯示與原本一致。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 右鍵任務卡片：選單正常彈出，實測項目為「今天 / 明天 / 清除日期 / 移動到清單 / 完成 / 複製任務 / 任務詳情 / 刪除」。
- 真機改值驗證：透過選單把某任務優先級設為「高」，卡片出現紅旗；再設回「無」，旗標消失（測試任務已還原）。
- Esc 關閉：選單開啟時按 Esc，`task-menu` 元素從 DOM 消失。
- 欄標題：`Inbox` 標題帶 `editable` 類，點擊後出現 `input.rename-input` 且已聚焦，值等於目前名稱，Esc 後恢復原樣、未誤改資料。
- 位置：新增分組條 `y=92 h=30`，欄頭 `y=92 h=30`，兩者同一列。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.14`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.14)
