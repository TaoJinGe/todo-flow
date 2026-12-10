[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.ja.md)

# Todo Flow v0.2.6

任務詳情改為極簡風格，日期常駐標題下方並可點擊展開統一的日期選擇器；清單列與看板卡片左下角的日期也點得開同一個選擇器。

## 新增功能

- **統一日期選擇器**：日期 / 時間段 兩個頁籤；今天、明天、下週、選擇日期 四個快捷入口；月曆（今天高亮、選中填滿）；時間列與重複列；底部「確定 / 清除」。
- **日期隨時可點**：清單列與看板卡片左下角的日期、詳情頁標題下方的常駐日期，點擊都會在當下位置彈出同一個選擇器。

## 問題修復

- 修復圖示被壓扁：圖示作為 flex 子項時寬度會塌陷（日期選擇器的左右翻頁箭頭實測只有 4.4px，幾乎看不見），統一加 `flex: none` 後恢復 16px。

## 優化改進

- **詳情頁極簡重排**：標題 → 日期 → 備註 → 子任務 → 提醒 → 附件 → 屬性（移動到清單 / 優先級 / 四象限 / 標籤）。
- 日期、時間與重複規則收斂到一個選擇器，減少頁面上散落的控制項。
- 選擇器用 Teleport + 固定定位渲染，不會被看板欄或清單的捲動容器裁切，靠近畫面底部時自動向上翻轉。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.6-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.6-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.6-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.6-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.5 或更早版本：直接覆蓋安裝，資料不受影響。
- 日期、時間與重複規則的資料結構未變，歷史資料無需遷移。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 看板渲染 47 個可點擊日期膠囊；點擊後浮層 `304×452`，頁籤 `日期/時間段`、快捷 `今天/明天/下週/選擇日期`、星期 `週日…週六`、35 個日格、列 `時間/重複`、按鈕 `確定/清除`。
- 寫回：選「明天」→ 確定，膠囊文案變 `明天` 且浮層關閉（測試後已把該任務日期還原並核對無殘留）。
- 詳情：存在常駐日期列，正文順序 `標題 → 日期 → 備註 → 子任務 → 提醒 → 附件 → 屬性`。
- 圖示：翻頁箭頭寬度 `4.4px → 16px`。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、61 個 vitest 用例、生產建置全部通過；實機靜默安裝為 `0.2.6`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.6)
