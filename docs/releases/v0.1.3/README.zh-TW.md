[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.ja.md)

# Todo Flow v0.1.3

本版本精簡介面並修復「已完成任務不顯示」的問題。資料格式、同步協定與資料庫結構未變更。

## 新增功能

- **側欄只保留一個入口**：主導覽精簡為「待辦」一項，點擊直接進入全部任務；不再放今天／最近七天／收件匣／明天等重複入口。清單樹與底部「已完成／回收筒／同步狀態」保留。
- **分組內已完成折疊**：看板每一列在待辦之後增加分隔線與「已完成 N」，預設收起；展開後依完成時間倒序顯示（最多 20 筆），列頭計數只統計未完成任務。
- **任務詳情改為浮窗**：點擊任務彈出置中浮窗（寬 560px）並帶半透明遮罩，支援右上角關閉、Esc 與點遮罩關閉；不再是右側窄面板。

## 問題修復

- 修復「收件匣／今天／明天／最近七天」檢視無法顯示已完成任務的問題：這些查詢分支把 `status = 'todo'` 寫死，忽略「包含已完成」參數，導致看板底部永遠拿不到已完成任務。現已依參數決定。

## 優化改進

- 看板每列的已完成區只渲染最近 20 筆，避免歷史任務過多拖慢渲染；計數仍顯示該列已完成總數。
- 任務詳情浮窗沿用原有詳情元件，編輯、子任務、提醒、附件等功能不變。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.1.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.1.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端與 Windows ARM64 安裝包。

## 安裝說明

1. 執行 `todoflow-0.1.3-windows-amd64-setup.exe`。
2. 首頁選擇安裝語言（預設跟隨系統語言）。
3. 於「選擇目標位置」確認安裝目錄，預設 `C:\Program Files (x86)\Todo Flow`。
4. 按「安裝」；安裝程式需要系統管理員權限。
5. 靜默安裝：`todoflow-0.1.3-windows-amd64-setup.exe /S`。
6. 綠色版：解壓縮 `todoflow-0.1.3-windows-amd64.zip`，直接執行 `todoflow.exe`。
7. 首次啟動會在 `%LOCALAPPDATA%\TodoFlow` 建立資料庫與設定。

## 更新說明

- 從 v0.1.2 / v0.1.1 升級：直接安裝本版覆蓋即可，安裝目錄沿用上次記錄的 `InstallLocation`，本機任務資料不受影響。
- 從 v0.1.0 升級：舊版安裝在 `C:\Program Files\Todo Flow\Todo Flow`，建議先在「應用程式與功能」解除安裝舊版。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生環境建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。
- 同步伺服端預設關閉註冊（`ALLOW_REGISTRATION=false`）。
- 生產部署請用反向代理終止 TLS；JWT 金鑰請使用至少 32 字元隨機值。

## 驗證範圍

- 以應用內建 WebView2 CDP 通道驅動真實桌面介面並斷言：側欄導覽項為 1 且文案為「待辦」；收件匣欄底部出現「已完成 N」且展開內容正確；點擊任務後浮窗顯示、遮罩為 `rgba(17, 20, 26, 0.28)`、寬 560px；按關閉與 Esc 後隱藏。
- `vue-tsc --noEmit` 0 錯誤、`vitest` 8 檔 61 測試通過、生產建置通過；`go vet` 與 `go test ./app/...` 全部通過。
- 實機靜默安裝後 `todoflow.exe` 為 `0.1.3`，登錄值正確；靜默解除安裝後目錄、登錄、捷徑全部清除。
- 雲端 CI（GitHub Actions）於發布提交上五個 job 全部通過。
- **未驗證**：安裝程式程式碼簽章、Docker 容器實際執行、macOS/Linux/ARM64 實機執行。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.3)
