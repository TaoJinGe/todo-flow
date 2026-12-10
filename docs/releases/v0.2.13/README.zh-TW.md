[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.ja.md)

# Todo Flow v0.2.13

新增任務與新增分組的互動對齊滴答清單：輸入框不再發光、不再變大、寬度不超過下方任務卡片；「新增分組」變成與「新增任務」同款整條；懸停只作用在卡片與整條按鈕上，欄位背景不再變色。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **新增任務輸入框會「浮起來」**：點開輸入後原本帶 `0 0 0 3px` 的藍色外圈光暈，看起來像浮起或變大。現在聚焦只把邊框由灰色換成藍色，不發光、不改尺寸。
- **輸入框比任務卡片寬**：先前左右各外擴 6px 造成藍框超出卡片邊緣。現在新增條與輸入框寬度都嚴格等於卡片寬度（實測皆為 266px，左邊緣同為 68px）。
- **「新增分組」輸入框過小**：原本只有 150×28，現在與「新增任務」完全同款：整條 266×32、圓角 8px、淺底細描邊，聚焦同樣只用藍色邊框。
- **「新增分組」少了加號圖示**：`BoardView` 漏了 `AppIcon` 的匯入，`<AppIcon>` 被當成未知標籤渲染成 `<appicon>`，圖示從未顯示。已補上匯入。
- **整欄懸停變色**：上一版把整欄做了 `:hover` 背景，理解錯了滴答清單的行為。現已移除，欄位背景始終透明（空欄仍保留淺色底以區分「這欄還沒有任務」）。

## 優化改進

- **懸停只作用於具體元素**：單張任務卡片懸停時改成更淺底色 + 加深描邊；「新增任務」整條與「新增分組」整條懸停時整條變深，與滴答清單一致。
- **「新增分組」與欄對齊**：整條按鈕與各欄「新增任務」處於同一水平線，寬度與欄同寬，視覺上就是「再加一欄」。
- 輸入標題按 Enter 即可建立該分組，建立後新欄自帶「新增任務」整條（建立邏輯沿用 v0.2.7，本次未改動）。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.13-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.13-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.13-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.13-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.12 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改互動與樣式，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- CDP 實測（點開新增任務輸入框後）：卡片 `x=68 w=266`、新增條 `x=68 w=266`、輸入框 `x=68 w=266 h=32`，三者左右完全對齊；輸入框 `box-shadow: none`，聚焦邊框 `rgb(59, 130, 246)`。
- 「新增分組」整條 `w=266 h=32`、背景 `rgb(250, 250, 250)`，`svg` 圖示已真實渲染。
- 樣式表檢查：`.column:hover` 規則已不存在，欄位背景計算值為 `rgba(0, 0, 0, 0)`；`.card:hover` 同時帶 `border-color` 與 `background`。
- 截圖核對：輸入框藍框與下方卡片左右邊緣齊平，無超出、無光暈。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet`、`go test ./app/...` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.13`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機；本機無法截圖滴答清單做像素級對照。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.13)
