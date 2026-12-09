[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.ja.md)

# Todo Flow v0.2.0

介面精簡版：應用收斂為「待辦」單頁看板，並修復系統匣重複圖示與勾選框比例。資料格式、同步協定與資料庫結構未變更。

## 新增功能

- **單頁待辦看板**：開啟即進入「待辦」頁，看板一欄 = 一個清單，欄內仍是任務卡片；頂部工具列可切換分組維度、排序與清單/看板模式。
- **安裝完成頁可勾選啟動**：安裝精靈最後一步新增「立即執行 Todo Flow」勾選項，預設不勾選；勾選後按完成會直接啟動程式。

## 問題修復

- 修復系統匣同時出現兩個圖示：建立視窗時已建立系統匣，接著套用全部設定時 `general.language` 又觸發重建，而 Wails 的系統匣註冊延遲到 `app.Run`，先銷毀再新建立會殘留一個無法移除的圖示。現改為語言未變更時不重建（實測啟動只建立一次）。
- 修復任務勾選框偏扁：`box-sizing: border-box` 後恢復 18×18（先前實際為 21.6×18）。

## 優化改進

- 左側僅保留 50px 圖示列：logo、待辦、底部 已完成 / 回收筒 / 設定；展開式側欄整體移除。
- 今天 / 明天 / 最近七天 / 行事曆 / 四象限 / 專注 / 習慣 / 統計等入口從介面移除，舊路徑一律導回待辦頁；對應檢視程式碼保留。
- 新增任務改用頂欄 **+** 與快捷鍵 **N**；同步狀態在「設定」中查看。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.0-windows-amd64-setup.exe`。
2. 選擇安裝語言，於目錄頁確認位置（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁可視需要勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.0-windows-amd64-setup.exe /S`。
5. 綠色版：解壓縮後執行 `todoflow.exe`。

## 更新說明

- 從 v0.1.x 升級：直接安裝覆蓋即可，`InstallLocation` 與本機資料不受影響。
- **介面變化較大**：側欄與多檢視入口已移除，所有任務改為在同一個看板中按清單分欄顯示；資料未刪除、未遷移。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。
- 生產部署請用反向代理終止 TLS，JWT 金鑰使用 32 字元以上隨機值。

## 驗證範圍

- 介面（CDP）：路由 `/`、看板 4 欄、側欄不存在、圖示列 4 個按鈕、勾選框實測 18×18。
- 系統匣：修復前啟動記錄兩次建立，修復後僅一次。
- 安裝程式：完成頁出現勾選項且預設未勾；未勾選按完成行程數為 0，勾選後為 1。
- `vue-tsc` 0 錯誤、`vitest` 61 測試通過、生產建置通過、`go vet`/`go test` 通過、雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.0)
