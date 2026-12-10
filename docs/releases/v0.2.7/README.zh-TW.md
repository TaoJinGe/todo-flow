[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.ja.md)

# Todo Flow v0.2.7

無邊框視窗 + 自繪標題列，看板欄的「新增任務」移到欄頂，分組名可直接點擊改名。

## 新增功能

- **無邊框視窗與自繪標題列**：Windows / Linux 去掉系統外框，標題列由介面自行繪製，右上角是最小化、最大化/還原、關閉三個按鈕；**雙擊標題列**可在最大化與還原之間切換。macOS 仍保留系統紅綠燈與圓角。
- **標題列關閉按鈕遵循關閉設定**：點自繪的關閉按鈕與點系統叉號行為一致，仍依「關閉視窗時」的設定執行（最小化到系統匣 / 離開 / 每次詢問）。
- **新增任務置頂**：看板每一欄的「新增任務」入口移到任務清單上方，長清單也不必捲到最底部才能新增。
- **分組名就地改名**：按分組檢視時，點擊欄標題即可直接編輯名稱，Enter 儲存、Esc 取消；系統分組（如「未分組」）不允許改名。

## 問題修復

- 本版本沒有 bug 修復。

## 優化改進

- 看板欄樣式抽到獨立樣式表，`BoardColumn` / `BoardView` 元件體積明顯變小，便於後續維護。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.7-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.7-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.7-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.7-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.6 或更早版本：直接覆蓋安裝，資料不受影響。
- 介面變成無邊框後，視窗的拖曳區域是頂部標題列；若發現某處拖不動視窗，請回報具體位置。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 實機啟動截圖確認：無系統外框、自繪標題列含 3 個視窗按鈕、標題「待辦」正常、左側圖示列完好。
- 每欄頂部出現「新增任務」入口；分組模式下點擊欄標題進入就地改名。
- `go vet`、`go test ./...`、`gofmt`、`actionlint`、`vue-tsc`、61 個 vitest 用例、前端生產建置、5 個平台交叉編譯全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.7`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.7)
