[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.ja.md)

# Todo Flow v0.2.21

編輯浮窗依你的四點回饋調整：移除標題前的勾選、新增條移到待辦列上方、正文可捲動、日期改成明顯的膠囊按鈕。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **標題前多餘的勾選框**：編輯浮窗標題列原本帶一個圓形勾選框，與「編輯任務」的語意不符（勾選屬於看板／清單操作），已移除。標題只保留文字，點擊即可編輯。
- **「新增任務」條位置**：原本在子任務清單最下方，現在移到**子任務上方**、緊接正文，新加的子任務會出現在它下面。
- **正文過長沒有捲軸**：正文輸入框此前只長到 420px 且 `overflow: hidden`，內容一多就被截斷。現在上限 320px，超出部分在框內捲動（右側出現捲軸），彈窗本身不會被撐爆。
- **編輯浮窗裡日期不顯眼**：日期原本是 11px 淺灰小字，沒設日期時幾乎看不見。現在做成帶描邊的膠囊按鈕（與看板同一套元件），沒日期時顯示「設定日期」，點開是同一個日期選擇器，可直接在浮窗設定到期日。

## 優化改進

- 正文加上 `word-break`，超長中文／英文字串也會正常換行，不再橫向溢出。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.21-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.21-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.21-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.21-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.20 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只調整編輯浮窗的版面與樣式，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 浮窗結構實測 `["title-block","due-row","notes-input","checklist"]`；標題列內 `.checkbox` 數量為 0。
- 順序實測：`checklist` 的第一個子元素就是新增條（點開後為輸入框），待辦列排在其後。
- 正文實測：`overflow-y: auto`、`max-height: 320px`。
- 日期實測：`.due-row .due` 文字為「12月7日」，邊框 `solid 0.8px`。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.21`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.21)
