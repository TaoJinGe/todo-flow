[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.ja.md)

# Todo Flow v0.2.38

「設定 → 外觀 → 字型大小」現在真的能改整個介面的字級了，主頁面也會同步變化。

## 問題修復

- **字型大小設定對主頁面幾乎無效**：之前這個設定只改了 `body` 的 `font-size`，而介面裡 **258 處字級是寫死的 px**（12px / 11px / 13px …），所以看板卡片標題、欄名、日期、按鈕文字全都紋絲不動。
  - 現在所有寫死的字級統一改成 `font-size: calc(Xpx * var(--fs-scale, 1))`；
  - `--fs-scale` 由設定推導：`字級 / 14`，例如選 18px 時整體放大 1.286 倍；
  - 基準值仍是 14px，選 14 時與之前完全一致，不會突然變形。
- **改完不立即生效**：`setMany()` 現在儲存後立刻套用視覺設定，不必等後端廣播 `settings:changed` 事件或重啟。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.38-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.38-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.38-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.38-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.37 或更早版本：直接覆蓋安裝，資料不受影響。
- 字級範圍仍是 12～20px，預設 14px；設定項鍵名與儲存格式未變，舊值繼續生效。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 縮放實測：把 `--fs-scale` 設為 `18/14`，看板卡片標題、欄標題由 `14px` 變為 `18px`，日期、按鈕等小字級同步放大；還原為 `1` 後回到 `14px`。
- 共替換 **78 個檔案、258 處** `font-size: Npx` 為 `calc(Npx * var(--fs-scale, 1))`，基準 1 時計算值與原值完全相等（已逐項核對 `11px`、`12px`、`14px` 等）。
- 視覺核對：14px 與 18px 兩版截圖對比，卡片、欄名、日期、新增任務按鈕全部等比放大，卡片高度自適應、無截斷。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：20px 最大值下極窄視窗的換行表現；程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.38)
