<p align="center">
  <a href="./README.md">简体中文（默认）</a> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.es.md">Español</a> ·
  <b>繁體中文</b> ·
  <a href="./README.ja.md">日本語</a>
</p>

# Todo Flow

> 離線優先的桌面待辦與個人時間管理軟體。資訊架構參考滴答清單，品牌、設計與實作皆獨立。

Todo Flow 以本機 SQLite 為事實來源，斷網時仍可完整使用；需要多裝置時，可連線自建的 Go + PostgreSQL 同步伺服器。桌面端採用 Wails 3 + Vue 3，主要驗證於 Windows 10（19045），目標平台為 Windows 10/11。

## 功能

### 任務與組織

- 任務、子任務、標籤、優先級、日期與時間、重複規則、提醒、附件、回收站。
- 清單與看板：清單內可拖曳排序；看板支援多欄分組、跨欄拖曳移動與可調欄寬。
- 行事曆：日/週/月檢視，農曆與節日標記，拖曳任務改期。
- 四象限：依優先級與到期日自動分組，也支援自訂象限覆寫。
- 今天、收集箱、最近七天、已完成等內建檢視；支援自訂清單與資料夾。

### 桌面整合

- 全域快速鍵：預設 `Ctrl+Shift+Space` 呼出/隱藏主視窗，可在設定中錄製修改；註冊時偵測衝突，失敗會復原至上一組可用設定。
- 系統匣、視窗關閉與最小化行為、開機自啟、單一執行個體模式。

### 設定中心

- 13 個分類：一般、啟動、視窗、快速鍵、外觀、任務、日期與時間、通知、專注、同步、資料、更新、關於（「關於」為唯讀資訊頁，其餘 12 類為可持久化設定）。
- 設定項目持久化到 SQLite 並由平台層套用；需要重新啟動的項目會在介面標示。

### 專注、習慣與統計

- 專注計時：番茄鐘、正計時、倒數計時。
- 習慣打卡與統計趨勢。

### 資料

- 備份與還原；JSON、CSV、ICS 匯出；通用 JSON、ICS 與滴答清單 CSV 匯入；去識別化診斷日誌。

### 同步

- 可選的自建 Go + PostgreSQL 同步伺服器；多裝置增量同步；Docker Compose 部署設定。

### Web 用戶端

- 同一套 Vue 前端可部署到瀏覽器，使用 IndexedDB 本地優先儲存，並透過自架服務端同步。
- 支援登入/註冊、任務/清單/看板/搜尋、專注/習慣/統計與五語言介面；快捷鍵、托盤、備份、更新、附件等桌面專屬能力在 Web 端隱藏或明確提示。
- 建置並靜態託管：`cd frontend && npm run build`，詳見 [docs/web-client.md](docs/web-client.md)。

### 介面語言

- 簡體中文、English、Español、繁體中文、日本語。
- 五種語言（簡體中文、English、Español、繁體中文、日本語）均提供完整介面文案；個別缺少的鍵會回退到簡體中文。

## 技術堆疊

| 層級 | 技術 |
| --- | --- |
| 桌面殼 | Wails 3.1.0（系統 WebView，不使用 Electron） |
| 桌面語言 | Go 1.26 |
| 前端 | Vue 3 + TypeScript + Vite（Pinia、Vue Router、Vue I18n） |
| 本機儲存 | SQLite（modernc.org/sqlite，純 Go、無 CGO） |
| 同步伺服器 | Go 1.26 + Gin + PostgreSQL |
| 同步模型 | 增量 outbox、伺服器序號游標、記錄級 LWW、墓碑 |

## 安裝與執行

### 從 Releases 安裝（Windows）

Todo Flow 的目標平台為 Windows 10/11；開發機在 Windows 10（19045）上完成主要驗證。執行需要 WebView2 Runtime（Windows 11 通常已內建）。

從 [GitHub Releases](https://github.com/TaoJinGe/todo-flow/releases) 取得安裝程式或免安裝版。正式版本以 Releases 頁面實際附件為準；儲存庫的打包指令碼可產生 NSIS 安裝程式與免安裝 zip，但實際檔名、版本與是否提供以該頁面為準。若 Releases 尚無正式版本，請使用下方的原始碼建置。下載後若頁面提供 `SHA256SUMS.txt`，可自行驗證。

macOS 與 Linux 未在開發機驗證，本文不提供這兩個平台的安裝程式說明。

### 從原始碼建置

相依性：Go 1.26、Node.js 24（npm）、Wails CLI v3.1.0；Windows 還需要 WebView2。

在儲存庫根目錄使用 PowerShell 執行：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0

cd frontend
npm ci
cd ..

wails3 generate bindings -ts -i

cd frontend
npm run build
cd ..

New-Item -ItemType Directory -Force bin | Out-Null
go build -tags production -ldflags "-X main.version=0.1.0" -o bin/todoflow.exe .
```

先產生 Wails 繫結，再建置前端，最後編譯 Go 二進位檔；順序與 CI 一致。`task build:desktop` 封裝了相同的建置步驟。產物為 `bin/todoflow.exe`。

### 測試

```powershell
go test ./...
cd frontend
npm run typecheck
npm run test
```

也可以執行 `task test`，它會依序執行 Go 測試與前端型別檢查、單元測試。

## 伺服器自架部署

同步是選用能力。完整的環境變數、介面、資料庫遷移、安全性說明與驗證狀態見 [docs/server-deployment.md](./docs/server-deployment.md)。

最小 Docker Compose 啟動：

```bash
cd docker
cp .env.example .env
docker compose up -d
```

啟動前必須修改 `.env` 中的 `POSTGRES_PASSWORD` 與 `JWT_SECRET`（至少 32 字元）。資料庫密碼建議使用 URL 安全字元，例如 `openssl rand -hex 24`。

注意：開發機未安裝 Docker，`docker build` 與 `docker compose up` 未在本機驗證；`docker/` 中的 Compose 檔案與 Dockerfile 屬於部署設定說明。首次部署請在測試環境驗證遷移、註冊/登入、push/pull 與備份還原。伺服器 PostgreSQL 行為已在 PostgreSQL 16.14 上通過整合測試；桌面端與真實資料庫的雙裝置聯調尚未驗證。

## 資料與隱私

- 本機模式無需登入。Windows 資料保存在 `%LOCALAPPDATA%\TodoFlow`，附件與備份也位於該資料目錄。
- 同步權杖等憑證使用系統安全儲存：Windows 為目前使用者範圍的 DPAPI；其他平台回退為 0600 權限檔案，這是已記錄的平台限制。
- 不含遙測或第三方統計上報，預設不向專案作者上傳任何使用者資料。啟用同步後，資料只會傳送到使用者自行設定的伺服器。
- 伺服器日誌只記錄方法、路徑、狀態碼、耗時與用戶端 IP，不記錄請求內容、密碼、權杖或任務內容。
- 診斷日誌在本機產生並去識別化，只有使用者主動匯出時才會離開裝置。
- 資料庫、附件與備份包含個人資料，請自行保護，不要提交到版本庫。

## 專案結構

```text
todo-flow/
├─ app/           # Go 桌面端：平台適配、服務、SQLite 儲存庫、同步、提醒、備份
├─ frontend/      # Vue 3 + TypeScript 前端與多語言文案
├─ server/        # Go + Gin 同步伺服器（獨立 Go module）
├─ docker/        # 伺服器 Dockerfile、Compose 與部署說明
├─ docs/          # 架構、同步協定、部署、發佈與開發規範
├─ build/         # Wails 建置資源與各平台打包指令碼
├─ main.go        # 桌面端進入點
├─ Taskfile.yml   # 建置、測試與打包任務
└─ go.mod
```

## 開發規範與文件

- [AGENTS.md](./AGENTS.md)：專案級 Agent 進入點，規定讀規則、讀索引與回寫索引的流程。
- [docs/AI_SYSTEM_RULES.md](./docs/AI_SYSTEM_RULES.md)：唯一規則檔，定義索引、TODO 與開發流程。
- [docs/architecture.md](./docs/architecture.md)：真實技術堆疊、已驗證能力、平台差異與限制。

其他文件：[同步協定](./docs/sync-protocol.md)、[伺服器部署](./docs/server-deployment.md)、[前端約定](./docs/frontend-contract.md)、[發佈流程](./docs/release-guide.md)。文件與程式碼不一致時，以真實程式碼與架構文件為準。

## 建置與驗證

GitHub Actions [CI workflow](./.github/workflows/ci.yml) 在推送到 `main` 或向 `main` 提交 Pull Request 時執行：Go 測試與靜態檢查、伺服器測試、前端型別檢查/測試/建置、Windows 桌面建置。本 README 不展示未經實際執行的建置狀態徽章。

## 授權

本專案使用 MIT 授權，見 [LICENSE](./LICENSE)。

第三方相依性與授權清單見 [docs/architecture.md 的相依性表](./docs/architecture.md#8-依赖与许可证)；發佈前會使用 `go list -m all` 與 `npm ls` 複核。滴答清單 / TickTick 為其權利人的商標，本專案僅參考公開的資訊架構，與其無隸屬關係。
