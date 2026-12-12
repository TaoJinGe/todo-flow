[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.ja.md)

# Todo Flow v0.2.36

看板底部捲軸加粗並改成按需出現；欄與欄之間的空白處現在可以按住拖動，像拖畫布一樣左右平移。

## 新增功能

- **空白處按住拖動平移**：在欄與欄之間的縫隙、欄體下方空白、看板右側空白上按住左鍵並水平拖動，整個看板跟著手指走（往左拖 → 內容往左，`scrollLeft` 變大），等同於「按住畫布拖動」。
  - 卡片、欄標題、按鈕、輸入框、正文列等互動元素不受影響，仍然正常點擊；
  - 拖動中游標變為抓手（grabbing），放手恢復。
- **底部橫向捲軸按需顯示並加粗**：
  - 預設完全隱藏（透明）；
  - **滑鼠移到看板底部 56px 以內**時淡入；
  - **正在拖動平移**時保持顯示；
  - **按住 Shift + 滾輪**橫向捲動時顯示，停止 1 秒後淡出；
  - 滑塊高度由 10px 提高到 **16px**，帶 4px 內距與圓角，比之前更明顯、更好抓。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.36-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.36-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.36-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.36-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.35 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只動看板互動與樣式，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 平移：在欄間縫隙 `pointerdown` 後，`.scroller` 同時帶上 `bar-visible` 與 `panning`；向左拖 220px 後 `scrollLeft` 由 `0` 變為 `173.6`（被 `scrollWidth-clientWidth=174` 夾住），放手後保持。
- 捲軸顯隱：滑鼠在中部時無 `bar-visible`；移到距底部 20px 時出現；`pointerleave` 後消失；派發帶 `shiftKey` 的 `wheel` 事件後重新出現；實測高度為 `16px`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：Windows 觸控板慣性捲動下的手感；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.36)
