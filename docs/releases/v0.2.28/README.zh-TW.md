[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.ja.md)

# Todo Flow v0.2.28

編輯浮窗重做：標題不限行、依彈窗高度自適應，正文永遠保底可見；正文變成「文字 + 子任務」混排文件，列首一個 `+` 就能插入待辦。

## 新增功能

- **正文混排編輯**：正文不再是「一大塊文字 + 下面一堆子任務」，而是同一份文件——文字段落與子任務列依序交錯。每個列首有一個淡色 `+`，點它就**在這一列之後插入一條子任務**；點 `+` 旁的空白就直接寫正文。
- **插入即聚焦**：新子任務建立後自動聚焦並全選佔位標題，直接打字就替換掉。
- **子任務可原地修改**：勾選、改標題、刪除都在正文列裡完成，列順序與呈現順序一致。

## 優化改進

- **標題不限行數**：標題輸入框隨內容自動長高，排版立即換行顯示完整，不再只露一行。
- **正文保底可見**：標題區最大高度由彈窗決定（`flex: 0 1 auto` + `min-height: 0` + 內部捲動），正文區 `min-height: 128px`（約 5~6 行）。實測 540 字標題時：標題區 426px 可捲動、正文 128px 仍可見。
- **標題短時正文緊貼其下**：標題只有一兩行時，正文緊接著標題顯示，不會被固定高度的標題區頂到底部（實測標題 34px 時正文緊貼其下）。
- **捲軸同樣按需出現**：標題區與正文區都沿用 v0.2.27 的懸停顯示樣式。

## 資料相容

- 子任務在正文中用一行不可見標記 `[[tf:<id>]]` 定位，匯出 CSV 時會自動剔除，子任務仍以帶 `parentId` 的獨立列匯出，滴答清單格式不受影響。
- 開啟帶子任務的舊任務時，子任務會自動補進正文末尾，無需遷移腳本。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.28-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.28-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.28-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.28-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.27 或更早版本：直接覆蓋安裝，資料不受影響。
- 正文裡的子任務標記只存在於本地 notes，匯出時會剔除；同步協定與滴答清單相容性未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 短標題（34px）：標題區 34px、正文區 520px，正文緊貼標題下方。
- 長標題（238px）：標題區 246px、正文 308px，均完整顯示。
- 超長標題（540px）：標題區 426px 且 `scrollHeight > clientHeight`（可捲動），正文被壓到恰好 **128px**（= `min-height`，約 5 行）。
- 列首 `+` 實測：點擊後列數 2 → 3、子任務列 1 列、焦點落在新列標題並全選佔位文字。
- 新增 `bodyDoc` 單元測試 6 條，前端用例總數 67 條全部通過。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、真實備份往返測試（760 → 760）全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.28)
