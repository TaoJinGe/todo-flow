# Todo Flow v0.1.0

[简体中文](README.md) · [English](README.en.md) · [Español](README.es.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

> Release preparation draft. Actual publish date and assets are whatever the download page shows. Artifacts are built by the repository Release workflow.

## In this version

- Offline-first Windows desktop todo/time-management app. Data lives in local SQLite; no account is required.
- Views: Inbox, Today, Next 7 days, Calendar, Quadrants, Board, Focus, Habits, Stats, Search, Trash.
- Tasks: subtasks, tags, priorities, due dates/times, recurrence, reminders, attachments, Markdown notes.
- Experience: tray, global shortcut, autostart, notifications/DND, light/dark themes, settings center.
- Data: local backup/restore, TickTick CSV, JSON and ICS import/export, integrity check.
- Languages: Simplified Chinese, English, Spanish, Traditional Chinese, Japanese.
- Optional sync: Go + Gin + PostgreSQL server with record-level LWW, tombstones, idempotent mutations and paginated pull; Docker and Caddy TLS configs included.

## Download and install

- Windows installer / portable zip: see the assets on this Release page.
- Verification: `SHA256SUMS.txt` when provided. Updates require a checksum; if signing keys are not configured, updates are shown as unsigned.
- Data directory: `%LOCALAPPDATA%\TodoFlow`. Create a backup before upgrading.

## Server (optional)

```bash
cd docker
cp .env.example .env    # set DOMAIN / POSTGRES_PASSWORD / JWT_SECRET
docker compose --profile tls up -d
```

Set `ALLOW_REGISTRATION=true` only while creating the first account, then switch it back to `false` and restart.
See `docs/server-deployment.md` for deployment, reverse proxy, backup and security details.

## Verification scope

- Desktop Go tests, server Go tests, 61 frontend unit tests, type check and production build.
- 28 UI smoke assertions; real PostgreSQL 16 integration tests (migrations, idempotency, quota, login lock, token rotation).
- The development environment has no Docker daemon, so containers and Caddy certificate issuance were not executed locally. macOS/Linux were cross-compiled only.

## Known limitations

- This version does not provide macOS/Linux runtime support, only cross-compilation configuration.
- Update signing keys must be configured by the deployer.
- Tombstone retention for very-long-offline devices is still under review; see `docs/known-issues.md`.

## Links

- Repository: https://github.com/TaoJinGe/todo-flow
- Docs: `docs/`
- Issues: https://github.com/TaoJinGe/todo-flow/issues

[Back to Release](https://github.com/TaoJinGe/todo-flow/releases)