[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.ja.md)

# Todo Flow v0.2.37

拖動分組時，指標移到看板左右邊緣會**自動橫向捲動**，後面的分組現在可以一路拖到最前面。

## 新增功能

- **拖到邊緣自動捲動**：拖動欄時指標進入看板左／右邊緣 **80px** 敏感區，看板會持續朝那個方向捲動；指標停著不動也會繼續捲，直到該欄被帶到可見區域。
- **越靠邊越快**：速度在 **2～14px/幀** 之間隨指標深入邊緣線性增加，離開敏感區立刻停下。
- **落點即時跟隨**：捲動過程中落點仍按「其它欄中點」重算，虛位會同步挪到最前／最後，放手即落位。
- **雙向支援、到端自停**：左右都可捲，捲到兩端會自然停住；放手、按 `Esc`、指標移出都會立即停止自動捲動。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.37-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.37-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.37-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.37-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.36 或更早版本：直接覆蓋安裝，資料不受影響。
- 欄排序仍按原方式落庫（`lists.reorder` / `sections.reorder`），資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 把最右一欄（导入日历）拖到左邊緣並懸停 1.2 秒：`scrollLeft` 由 `173.6` 自動捲到 `0`，虛擬空位同步變成第 1 位，放手後順序落庫為 `[导入日历, Inbox, 项目看板4978, 导入清单]`。
- 反向驗證：把該欄拖到右邊緣，`scrollLeft` 自動捲到最大值 `173.6`；放手後 600ms 再測 `scrollLeft` 不變，確認自動捲動已停止。
- 測試結束後欄順序已還原為 `[Inbox, 项目看板4978, 导入清单, 导入日历]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實滑鼠在 WebView2 下的手感（邏輯用合成事件覆蓋）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.37)
