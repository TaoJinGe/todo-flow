[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.ja.md)

# Todo Flow v0.2.35

修掉 v0.2.34 帶來的兩個回歸：設定懸浮窗背後看不到頁面、以及欄選單點任何一項都沒反應（含空欄刪除）。

## 問題修復

- **設定視窗四周是純白、看不到目前頁面**：上一版把 `<SettingsOverlay>` 插在 `v-if="!ready"` 與 `v-else` 之間，打斷了 Vue 的 `v-if/v-else` 鏈——設定一打開，背後的 `.app` 就不再渲染。現在浮層移到 `.app` 內部末尾，頁面照常渲染，只蓋一層 18% 的暗色遮罩（與滴答清單一致）：背後看得見，但點一下就退出設定。
- **欄選單點了沒反應**：選單元件的 `run()` 先發 `close` 再發動作事件，父級收到 `close` 就清空 `colMenu`，動作讀到的 key 變成空字串直接返回——所以「編輯／清空本欄／隱藏本欄／刪除本欄」全部無效，空欄刪除自然也失效。現在先派發動作、再關閉選單。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.35-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.35-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.35-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.35-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.34 或更早版本：直接覆蓋安裝，資料不受影響。
- 只改浮層掛載位置與選單事件順序，任務資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 設定浮層：開啟後 `.app` 仍在 DOM（`appBehind: true`），背後看板 4 欄可見，遮罩為 `rgba(15,18,22,0.18)`；點背後關閉、按 `Esc` 關閉均實測通過。
- 欄選單：新建空欄（0 條任務）→ 右鍵選單 `["編輯","清空本欄","隱藏本欄","刪除本欄"]` → 點「刪除本欄」彈出「將刪除清單「tf空列測試」及其中的 0 條任務（進回收站，可恢復）」→ 確認後該欄消失（`stillThere: false`）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 個 vitest 用例、前端生產建置全部通過；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.35)
