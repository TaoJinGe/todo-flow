[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.ja.md)

# Todo Flow v0.2.31

正文區去掉那一圈邊框，改成純打字區；行由 Enter 決定（自動換行不算新行），點列首 `+` 才長出可勾選的小方塊。

## 問題修復

- **正文編輯區出現一個框**：全域樣式 `textarea:focus` 會加主色描邊 + 3px 光圈，正文與子任務標題沒把它清掉，所以一聚焦就出現方框。現在兩處都明確重置：`border: none`、`box-shadow: none`、`background: transparent`、`outline: none`。
- **自動換行被當成新行**：之前一個文字塊按整段處理，軟換行也算在內。現在**只有 Enter 才切行**——每行是獨立區塊，列首都有自己的 `+`。

## 新增功能

- **Enter 切行**：在正文按 Enter，就在當前列下面新建一行空白文字並自動聚焦。
- **空行退格合併**：在空白行按退格，會刪掉這一行、焦點回到上一行末尾。
- **列首 `+` 插入子任務**：點某列列首的 `+`，會在該列下面插入一條帶小方塊的子任務列，可以勾選；標題自動全選，直接打字就替換佔位文字。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.31-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.31-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.31-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.31-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.30 或更早版本：直接覆蓋安裝，資料不受影響。
- 正文儲存格式沒變（仍是帶 `[[tf:id]]` 標記的文字），只是每行獨立成塊呈現；匯出 CSV 仍會剔除標記。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 聚焦態實測：正文輸入框 `border: none / 0px`、`box-shadow: none`、背景全透明——不再出現方框。
- Enter 切行實測：輸入「第一行正文」後按 Enter，列數由 2 變 3（含末尾插入條），`.notes-input` 數量變為 2，焦點落在新建的空行。
- 列首 `+` 實測：點第一列的 `+` 後，列序變為 `[TEXT, TASK, TEXT]`，子任務列出現原生核取方塊（14×14），焦點落在新列標題並全選佔位文字。
- `bodyDoc` 單測共 7 條，前端用例全部通過。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- 驗證過程中建的臨時子任務與臨時正文已清理，未留在你的資料裡。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.31)
