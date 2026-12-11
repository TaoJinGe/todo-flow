[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.ja.md)

# Todo Flow v0.2.29

看板欄可以拖著左右換位置了，帶吸附落點提示，放手即生效並保存順序。

## 新增功能

- **拖曳欄排序**：按住欄標題左右拖動，就能調整各欄順序；按清單分組、按分組分組都支援。
- **吸附落點**：拖動時游標在哪一欄上，會依游標在該欄的左右半邊，在對應一側顯示一條主色豎條（帶發光），放手就把欄插到那裡——左半邊插到該欄前面，右半邊插到後面。
- **拖動回饋**：被拖的欄半透明並輕微縮小，拖影使用欄本身，落點更直觀。
- **順序持久化**：放手後立即寫入資料庫（清單走 `lists.reorder`，分組走 `sections.reorder`），重啟後保持。

## 問題修復

- **之前只有按清單分組能拖欄**：拖動能力被限制在 `groupBy === 'list'`，按分組時完全不能拖。現在兩種分組方式都啟用。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.29-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.29-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.29-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.29-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.28 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改看板欄的拖曳與排序，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 模擬拖曳實測（CDP 構造 dragstart/dragover/drop）：起始順序 `[Inbox, 项目看板4978, 导入清单, 导入日历]`；把 Inbox 拖到第 3 欄右半邊，落點類名為 `column drop-after`，放手後順序變為 `[项目看板4978, 导入清单, Inbox, 导入日历]`。
- 吸附提示：拖到某欄左半邊時類名為 `column drop-before`，被拖欄同時帶 `dragging` 類（半透明 + 縮放）。
- 測試後已把欄順序還原為原始狀態，未留下副作用。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：真實滑鼠拖曳在 WebView2 下的手感（已用合成事件覆蓋邏輯路徑）；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.29)
