[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.ja.md)

# Todo Flow v0.2.34

四件事：欄選單不再被裁切、同時只會有一個且點別處自動收起、欄寬加大到滴答清單那種尺寸、設定改成可拖動的懸浮窗。

## 問題修復

- **最左欄的選單被裁掉一半**：選單原本渲染在欄內部（`position: absolute`），被捲動容器與欄本身裁切。現在用 `Teleport` 掛到 `body`、`position: fixed`，並依視窗邊界夾取座標，任何位置的欄都不會被裁掉。
- **連續右鍵會同時留下多個選單、且點別處不消失**：選單狀態收到看板統一管理，同一時間只有一個；點選單外任何位置、按 `Esc`、或觸發任意選單項都會關閉。
- **欄寬**：預設值由 282 調整為 **320**，與參考圖一致。

## 新增功能

- **設定改成懸浮窗**：點左側「設定」圖示直接彈出視窗（不再跳轉頁面），包含原本全部分類與搜尋。
  - 按住標題列可**拖動**到任意位置；
  - 點視窗以外的遮罩區、點右上角 `✕`、或按 `Esc` 都會關閉；
  - 再次點設定圖示即可重新開啟；
  - 原本的 `/settings` 獨立頁面與路由已移除，「關於」頁的「前往更新」也改為在該視窗內切換分區。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.34-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.34-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.34-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.34-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.33 或更早版本：直接覆蓋安裝，資料不受影響。
- 欄寬是設定項（`appearance.boardColumnWidth`），預設變為 320；若你曾手動調整則沿用你的值，可在 設定 → 外觀 裡改。
- 設定視窗位置不持久化，每次開啟都置中顯示。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 欄選單：在最左欄右鍵，選單出現在 `(120,120)` 且完整可見；再右鍵第二欄後 `.col-menu` 數量仍為 **1**；點頁面空白後數量變 **0**。
- 欄寬：實測所有欄 `320px`。
- 設定懸浮窗：點側欄「設定」後視窗出現（13 個分類項），拖動標題列從 `(278,82)` 移到 `(538,156)`；點遮罩關閉、點 `✕` 關閉、再次點圖示可重新開啟，均實測通過。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：設定視窗在極小視窗尺寸下的版面（1280×800 以上已驗證）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.34)
