[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.ja.md)

# Todo Flow v0.2.17

撤銷上一版加的欄內分割線，改回正確做法：整欄不再塗灰，「新增任務」是一條淺灰條，下面直接是純白，靠底色差自然分隔。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **整欄被塗成灰色**：上一版為了做出分隔，把空分組整欄鋪了 `#f7f7f7` 底色，結果「新增任務」條、空欄提示和任務區全在同一個灰塊裡，邊界反而更不清晰。現已去掉整欄底色，欄背景恢復為純白。
- **多餘的分割線**：上一版在「新增任務」下方畫了一條 1px 邊線，這不是需求要的效果，已移除。

## 優化改進

- 「新增任務」條改為**無描邊的淺灰條**（`--bg-sidebar`），下方是純白背景，靠「淺灰 → 純白」的色差自然分隔，與滴答清單一致；懸停時整條再加深一檔。
- 空分組不再有整塊灰底，只有「暫無任務」文字，和一般欄位視覺一致。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.17-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.17-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.17-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.17-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.16 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改欄內配色與描邊，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 計算樣式實測：欄背景 `rgba(0, 0, 0, 0)`（透明）、`.add-block` 邊框 `0px`（無分割線）、「新增任務」條底色 `rgb(247, 247, 247)`、無描邊（`box-shadow: none`）、頁面底色 `rgb(255, 255, 255)`。
- 空欄模擬（加 `empty` 類）：同樣為透明背景，不再是整塊灰。
- 截圖核對：淺灰條與下方白色卡片之間有明確的白色間隔，無任何線條。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.17`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.17)
