<p align="center">
  <a href="./README.md">简体中文（默认）</a> ·
  <b>English</b> ·
  <a href="./README.es.md">Español</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

# Todo Flow

> An offline-first desktop to-do and personal time-management app. Information architecture inspired by TickTick; independent brand, design, and implementation.

Todo Flow uses local SQLite as its source of truth, so it remains fully usable offline. For multi-device use, it can connect to a self-hosted Go + PostgreSQL sync server. The desktop app is built with Wails 3 and Vue 3; the main verification was performed on Windows 10 (19045), and Windows 10/11 are the target platforms.

## Features

### Tasks and organization

- Tasks, subtasks, tags, priority, dates and times, recurrence rules, reminders, attachments, and trash.
- List and board views: manual drag-and-drop ordering in lists; multi-column grouping, cross-column drag-and-drop, and adjustable column width on boards.
- Calendar: day, week, and month views; lunar-calendar and holiday markers; drag tasks to reschedule.
- Four quadrants: automatic grouping by priority and due date, with optional manual quadrant overrides.
- Built-in views for Today, Inbox, Next 7 Days, and Completed; custom lists and folders.

### Desktop integration

- Global shortcuts: `Ctrl+Shift+Space` by default to show or hide the main window; a new combination can be recorded in Settings. Registration detects conflicts and rolls back to the last working configuration on failure.
- System tray, window close and minimize behavior, launch at login, and single-instance mode.

### Settings Center

- 13 sections: General, Launch, Window, Shortcuts, Appearance, Tasks, Date & time, Notifications, Focus, Sync, Data, Update, and About (About is a read-only information page; the other 12 sections contain persistent settings).
- Settings are persisted in SQLite and applied by the platform layer; items that require a restart are marked in the UI.

### Focus, habits, and statistics

- Focus timer: Pomodoro, stopwatch, and countdown.
- Habit check-ins and statistics trends.

### Data

- Backup and restore; JSON, CSV, and ICS export; generic JSON and ICS import plus TickTick CSV import; redacted diagnostic logs.

### Sync

- Optional self-hosted sync server written in Go + PostgreSQL; incremental multi-device sync; Docker Compose deployment configuration.

### Web client

- The same Vue frontend runs in a browser with IndexedDB local-first storage and syncs through your self-hosted server.
- Sign-in/registration, tasks, lists, board, search, focus, habits, statistics, and five UI languages are supported. Desktop-only features (shortcuts, tray, backup, updates, attachments) are hidden or explicitly reported as unsupported.
- Build and host the static files with `cd frontend && npm run build`; see [docs/web-client.md](docs/web-client.md).

### Interface languages

- Simplified Chinese, English, Spanish, Traditional Chinese, and Japanese.
- All five languages (Simplified Chinese, English, Spanish, Traditional Chinese, Japanese) ship complete interface translations; any missing key falls back to Simplified Chinese.

## Tech stack

| Layer | Technology |
| --- | --- |
| Desktop shell | Wails 3.1.0 (system WebView; no Electron) |
| Desktop language | Go 1.26 |
| Frontend | Vue 3 + TypeScript + Vite (Pinia, Vue Router, Vue I18n) |
| Local storage | SQLite (modernc.org/sqlite, pure Go, no CGO) |
| Sync server | Go 1.26 + Gin + PostgreSQL |
| Sync model | Incremental outbox, server sequence cursor, record-level LWW, tombstones |

## Installation and running

### Install from Releases (Windows)

Todo Flow targets Windows 10/11; the main verification was performed on Windows 10 (19045). It requires the WebView2 Runtime (usually included with Windows 11).

Get the installer or portable build from [GitHub Releases](https://github.com/TaoJinGe/todo-flow/releases). Official releases are defined by the assets actually attached to the Releases page. The repository's packaging scripts can produce an NSIS installer and a portable zip; the exact file names, version, and availability are determined by that page. If no official release exists yet, build from source below. If the page provides `SHA256SUMS.txt`, you can verify the download against it.

macOS and Linux have not been verified on the development machine; this README does not provide installation packages for them.

### Build from source

Requirements: Go 1.26, Node.js 24 with npm, and Wails CLI v3.1.0. On Windows, WebView2 is also required.

Run from the repository root in PowerShell:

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

Bindings are generated first, then the frontend is built, and finally the Go binary is compiled; this order matches CI. `task build:desktop` wraps the same steps. The output is `bin/todoflow.exe`.

### Tests

```powershell
go test ./...
cd frontend
npm run typecheck
npm run test
```

Alternatively, run `task test`, which executes the Go tests and then the frontend type check and unit tests.

## Self-hosting the sync server

Sync is optional. For environment variables, API endpoints, database migrations, security, and verification status, see [docs/server-deployment.md](./docs/server-deployment.md).

Minimal Docker Compose start:

```bash
cd docker
cp .env.example .env
docker compose up -d
```

Before starting, edit `.env` and set `POSTGRES_PASSWORD` and `JWT_SECRET` (at least 32 characters). Use URL-safe characters for the database password, for example `openssl rand -hex 24`.

Note: Docker was not installed on the development machine. `docker build` and `docker compose up` have not been verified locally; the Compose file and Dockerfile in `docker/` are deployment configuration documentation. Validate migrations, registration/login, push/pull, and backup/restore in a test environment before the first production deployment. PostgreSQL-specific behavior has passed integration tests against PostgreSQL 16.14; end-to-end two-device sync between the desktop app and a real database has not been verified.

## Data and privacy

- Local mode requires no sign-in. On Windows, data is stored under `%LOCALAPPDATA%\TodoFlow`; attachments and backups live in the same data directory.
- Sync tokens and other credentials use the system's secure storage. Windows uses current-user DPAPI; other platforms fall back to a file with 0600 permissions, a documented platform limitation.
- No telemetry or third-party analytics reporting. No user data is uploaded to the project authors by default. When sync is enabled, data is sent only to the self-hosted server the user configures.
- Server logs record only method, path, status code, duration, and client IP; they do not log request bodies, passwords, tokens, or task content.
- Diagnostic logs are generated locally and redacted; they leave the device only when the user exports them.
- Databases, attachments, and backups contain personal data. Protect them and never commit them to version control.

## Project structure

```text
todo-flow/
├─ app/           # Go desktop: platform, services, SQLite repositories, sync, reminders, backup
├─ frontend/      # Vue 3 + TypeScript frontend and localized copy
├─ server/        # Go + Gin sync server (independent Go module)
├─ docker/        # Server Dockerfile, Compose file, and deployment notes
├─ docs/          # Architecture, sync protocol, deployment, release, and development rules
├─ build/         # Wails build assets and per-platform packaging scripts
├─ main.go        # Desktop entry point
├─ Taskfile.yml   # Build, test, and packaging tasks
└─ go.mod
```

## Development rules and documentation

- [AGENTS.md](./AGENTS.md): project-level agent entry point; defines reading rules and indexes and writing indexes back.
- [docs/AI_SYSTEM_RULES.md](./docs/AI_SYSTEM_RULES.md): the single rule file for indexes, TODOs, and the development workflow.
- [docs/architecture.md](./docs/architecture.md): actual tech stack, verified capabilities, platform differences, and limitations.

Additional docs: [sync protocol](./docs/sync-protocol.md), [server deployment](./docs/server-deployment.md), [frontend contract](./docs/frontend-contract.md), and [release process](./docs/release-guide.md). If documentation and code disagree, the actual code and architecture document take precedence.

## Build and CI

The GitHub Actions [CI workflow](./.github/workflows/ci.yml) runs on pushes to `main` and pull requests targeting `main`: Go tests and static checks, server tests, frontend type check/tests/build, and a Windows desktop build. This README intentionally shows no build-status badge that has not actually run.

## License

This project is licensed under the MIT License; see [LICENSE](./LICENSE).

The third-party dependency and license list is in the [dependency table in docs/architecture.md](./docs/architecture.md#8-依赖与许可证); it is reviewed with `go list -m all` and `npm ls` before release. TickTick / 滴答清单 is a trademark of its respective owner; this project only references its public information architecture and is not affiliated with it.
