# Todo Flow v0.1.0

[简体中文](README.md) · [English](README.en.md) · [Español](README.es.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

> 發佈準備稿：實際日期與附件以下載頁為準。產物由倉庫的 Release 工作流程產生。

## 本版內容

- 離線優先的 Windows 桌面待辦／時間管理應用，資料保存在本機 SQLite，無需帳號即可使用。
- 檢視：收集箱、今天、未來 7 天、行事曆、四象限、看板、專注、習慣、統計、搜尋、回收筒。
- 任務：子任務、標籤、優先級、截止時間、重複規則、提醒、附件、Markdown 備註。
- 體驗：系統匣、全域快捷鍵、開機自動啟動、通知／勿擾、淺色／深色主題、設定中心。
- 資料：本機備份／還原、TickTick CSV、JSON、ICS 匯入匯出、完整性檢查。
- 語言：簡體中文、English、Español、繁體中文、日本語。
- 可選同步：Go + Gin + PostgreSQL 伺服器，記錄級 LWW、墓碑、冪等 mutation、分頁拉取；提供 Docker 與 Caddy TLS 設定。

## 下載與安裝

- Windows 安裝包／免安裝 zip：見本頁 Releases 附件。
- 驗證：`SHA256SUMS.txt`（若有提供）。更新預設要求校驗和；未設定簽章金鑰時，更新會顯示為未簽章。
- 資料目錄：`%LOCALAPPDATA%\TodoFlow`。升級前建議在「設定 → 資料」建立備份。

## 伺服器（選用）

```bash
cd docker
cp .env.example .env    # 設定 DOMAIN / POSTGRES_PASSWORD / JWT_SECRET
docker compose --profile tls up -d
```

首次建立帳號時暫時設定 `ALLOW_REGISTRATION=true`，完成後改回 `false` 並重新啟動。
完整步驟、反向代理、備份與安全清單見 `docs/server-deployment.md`。

## 驗證範圍

- 桌面端 Go 測試、伺服器 Go 測試、前端 61 個單元測試、型別檢查、生產建置。
- UI 冒煙 28 項；真實 PostgreSQL 16 整合測試（遷移、冪等、配額、登入鎖定、權杖輪換）。
- 開發環境沒有 Docker 常駐程式，容器內執行與 Caddy 憑證申請未在本機實跑；macOS/Linux 僅完成交叉編譯驗證。

## 已知限制

- 本版不提供 macOS/Linux 執行環境支援，僅有原始碼交叉編譯設定。
- 更新簽章金鑰需由部署方自行設定。
- 長期離線裝置的墓碑保留策略仍在評估；詳見 `docs/known-issues.md`。

## 連結

- 倉庫：https://github.com/TaoJinGe/todo-flow
- 文件：`docs/`
- 問題回報：https://github.com/TaoJinGe/todo-flow/issues

[返回 Release](https://github.com/TaoJinGe/todo-flow/releases)