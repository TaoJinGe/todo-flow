[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.ja.md)

# Todo Flow v0.2.33

欄拖曳換了實作：抓起來的整欄會**浮起跟手**，其它欄**即時讓位**，放手就插進去。

## 優化改進

- **整欄浮起**：按住欄標題拖動時，這一欄脫離文件流浮在指標下方——放大 1.02、輕微傾斜 0.6°、加深陰影，看起來像被拎起來的一張卡片，內容（任務卡片）都跟著走。
- **其餘欄即時讓位**：被拖欄原本的位置留一個虛線空位，指標越過別欄中點時，那一欄立刻擠到旁邊，空位與目標位置即時交換，放手前就能看到最終結果。
- **命中判斷更穩**：落點只跟「其它欄」的中點比較，被拖欄本身不參與計算，避免指標在自身附近抖動造成反覆橫跳。
- **指標事件取代原生拖曳**：原生 HTML5 拖曳做不出這種跟手效果，現在改用 pointerdown/pointermove/pointerup，拖曳全程即時；按在按鈕、輸入框或欄選單上不會誤觸發。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.33-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.33-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.33-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.33-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.32 或更早版本：直接覆蓋安裝，資料不受影響。
- 欄排序仍按原方式落庫（清單走 `lists.reorder`，分組走 `sections.reorder`），任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 合成指標事件實測：`pointerdown` 後 `.column.floating` 與 `.column-slot` 各出現 1 個；右移 330px 時空位仍在原位，移到 640px 時順序即時變為 `[项目看板4978, Inbox, 导入清单, 导入日历]`，`pointerup` 後落庫並清空浮起狀態。
- 視覺核對：浮起欄放大 + 陰影 + 輕微傾斜，原位置顯示整欄高的虛線空位，其它欄已讓開。
- 測試結束後已把欄順序還原為 `[Inbox, 项目看板4978, 导入清单, 导入日历]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：WebView2 下真實滑鼠拖曳的體感（邏輯路徑已用合成事件覆蓋）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.33)
