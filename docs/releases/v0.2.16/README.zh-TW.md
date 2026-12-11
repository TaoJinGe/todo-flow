[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.ja.md)

# Todo Flow v0.2.16

「新增任務」條與下方任務區之間補上可見分割線，空欄裡也不再糊成一片。

## 新增功能

- 本版本沒有新增功能。

## 問題修復

- **新增任務與任務區之間沒有分隔**：上一版把「新增任務」條的底色改成 `#fafafa`，而空分組欄的底色是 `#f7f7f7`，兩者幾乎同色，條與下方區域完全糊在一起，看不出邊界。現在「新增任務」區塊帶一條下邊線，與任務清單明確分開；空欄裡的分割線再用深一檔的顏色，保證在淺灰底上也能看清。
- **新增任務條變窄**：上一版把它包進容器後，按鈕退化成依內容寬度顯示（約 100px），和下方卡片（266px）對不齊。現在容器是縱向 flex，條與卡片、輸入框寬度都回到 266px、左邊緣同為 68px。

## 優化改進

- 「新增任務」條的描邊由 65% 透明提升為完整 `--border`，在淺灰與純白兩種欄底上都能看出這是一條可點的列。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.16-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.16-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.16-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.16-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.15 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本只改清單版面與配色，任務資料、同步協定與設定項均未變動。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 分割線：`.add-block` 計算樣式為 `border-bottom: 1px solid rgb(236,236,236)`；模擬空欄（`#f7f7f7` 底）後為 `rgb(217,217,217)`，肉眼可辨。
- 寬度：新增條 `x=68 w=266`、卡片 `x=68 w=266`、容器 `x=68 w=266`，三者完全對齊。
- 截圖核對：條與下方第一張卡片之間有一條明確分隔線，空欄淺灰底上同樣看得見。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.16`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.16)
