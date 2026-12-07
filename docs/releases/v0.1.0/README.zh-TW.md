[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.ja.md)

# Todo Flow v0.1.0

首個正式版本：離線優先的 Windows 桌面待辦與時間管理應用，可選自架同步伺服器。

## 新增功能

- **任務管理**：標題、Markdown 正文、優先級、標籤、子任務、附件、提醒、重複規則。
- **自訂分組**：清單內可建立分組，清單檢視依分組呈現，看板欄即分組；支援重新命名、刪除、拖曳跨組。
- **多檢視**：收集箱、今天、最近 7 天、行事曆、四象限、看板、專注、習慣、統計、搜尋、回收筒。
- **任務詳情**：浮動面板，自訂月曆彈層（今天／明天／最近 7 天）與時間段彈層（開始／結束、全天、快捷時段）。
- **桌面整合**：系統匣（同步異常顯示紅點）、全域快捷鍵、單一實例、開機自動啟動、通知與勿擾、關閉行為可設定。
- **資料能力**：本機 SQLite、自動／手動備份與還原、JSON / CSV（TickTick）/ ICS 匯入匯出、完整性檢查。
- **可選同步**：Go + Gin + PostgreSQL 伺服器，記錄級 LWW、墓碑、冪等 mutation、分頁拉取；含 Docker 與 Caddy TLS 設定。
- **五語言介面**：簡體中文、English、Español、繁體中文、日本語。

## 問題修正

- 修正同步衝突後未真正套用伺服器版本的問題。
- 修正同一秒內多次寫入被誤判為衝突（改用固定寬度奈秒時間戳）。
- 修正刪除清單時回收筒任務未遷移、永久刪除未清理子任務／標籤／提醒／附件的問題。
- 修正回收筒重新整理被一般清單覆蓋、備註切換任務遺失 500ms 內輸入的問題。
- 修正 Web 端分組不顯示、任務無法入組的問題。

## 最佳化改進

- 介面依桌面待辦的資訊架構重做：50px 圖示列 + 245px 側欄、緊湊任務列、看板欄 282px。
- 統一品牌標誌（藍色圓角方塊 + 白色對勾），系統匣、工作列、側欄、登入頁、瀏覽器分頁同源。
- 看板拖曳改用 Pointer Events，真實滑鼠跨欄拖曳可正確寫入資料庫。
- 清單以 200 筆分批渲染並啟用離屏渲染，降低長清單開銷。
- 批次刪除／還原改為單一交易，避免逐筆寫入。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **建議**：安裝版（NSIS） | [todoflow-0.1.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64-setup.exe) |
| Windows x64 | 免安裝版（zip） | [todoflow-0.1.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64.zip) |
| 伺服器 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-windows-amd64.exe) |
| 伺服器 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-linux-amd64) |
| 驗證 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端與 Windows ARM64 安裝包，這些平台尚未完成實機驗證，因此不發布。

## 安裝說明

1. **安裝版**：執行 `todoflow-0.1.0-windows-amd64-setup.exe`，依提示安裝；支援靜默安裝與解除安裝。
2. **免安裝版**：解壓 `todoflow-0.1.0-windows-amd64.zip`，直接執行 `todoflow.exe`，無需安裝。
3. 首次啟動會在 `%LOCALAPPDATA%\TodoFlow` 建立資料庫與設定；帳號為選用，純本機即可使用。
4. 升級前建議在「設定 → 資料」建立一次備份。

## 更新說明

- 這是首個正式版本，沒有舊版升級路徑，直接安裝即可。
- 後續版本透過 GitHub Releases 檢查更新；本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章，僅驗證 SHA-256 完整性。
- 更新不會覆寫你的本機資料庫；解除安裝預設保留使用者資料目錄。

## 安全提示

- 所有發布附件均於本機原生環境建置，`SHA256SUMS.txt` 涵蓋全部附件，可自行驗證。
- 同步伺服器預設關閉註冊（`ALLOW_REGISTRATION=false`），首次建立帳號時暫開啟，完成後請改回。
- 正式部署請務必以反向代理終止 TLS，不要將明文 HTTP 暴露到公網。
- 伺服器 JWT 金鑰請使用至少 32 字元隨機值；`docker/.env` 不得提交。

## 驗證範圍

- Go 全部套件 `go vet` / `go test` 通過；伺服器全部套件通過；`gofmt` 乾淨；`actionlint` 通過。
- 前端 `npm run typecheck` 通過、`vitest` 8 個檔案 61 項測試通過、生產建置通過。
- 交叉編譯 darwin/amd64、darwin/arm64、linux/amd64、linux/arm64、windows/arm64 全部成功（僅編譯驗證）。
- 真實 PostgreSQL 16 整合測試涵蓋遷移、冪等、配額、登入鎖定、權杖輪換。
- 安裝包與免安裝版於 Windows 10（19045）實機冒煙 28 項全部通過。
- **未驗證**：Docker 容器實跑、macOS/Linux/ARM64 實機執行、更新簽章（未設定金鑰）。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0)
