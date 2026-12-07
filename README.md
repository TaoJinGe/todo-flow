<p align="center">
  <b>简体中文（默认）</b> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.es.md">Español</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

# Todo Flow

> 离线优先的桌面待办与个人时间管理软件。信息架构参考滴答清单，品牌、设计与实现均独立。

Todo Flow 以本地 SQLite 为事实源，断网也能完整使用；需要多设备时，可连接自建的 Go + PostgreSQL 同步服务。桌面端基于 Wails 3 + Vue 3，主要验证于 Windows 10（19045），目标平台为 Windows 10/11。

## 功能

### 任务与组织

- 任务、子任务、标签、优先级、日期与时间、重复规则、提醒、附件、回收站。
- 列表与看板：列表内拖拽排序；看板支持多列分组、跨列拖拽移动与可调列宽。
- 日历：日/周/月视图，农历与节日标记，拖拽任务改期。
- 四象限：按优先级与到期日自动分组，也支持自定义象限覆盖。
- 今天、收集箱、最近七天、已完成等内置视图；支持自定义清单与文件夹。

### 桌面集成

- 全局快捷键：默认 `Ctrl+Shift+Space` 呼出/隐藏主窗口，可在设置中录制修改；注册时检测冲突，失败会回滚到上一组可用配置。
- 系统托盘、窗口关闭与最小化行为、开机自启、单实例模式。

### 设置中心

- 13 个分类：常规、启动、窗口、快捷键、外观、任务、日期与时间、通知、专注、同步、数据、更新、关于（「关于」为只读信息页，其余 12 类为可持久化设置）。
- 设置项持久化到 SQLite 并由平台层应用；需要重启的项会在界面标注。

### 专注、习惯与统计

- 专注计时：番茄钟、正计时、倒计时。
- 习惯打卡与统计趋势。

### 数据

- 备份与恢复；JSON、CSV、ICS 导出；通用 JSON、ICS 与滴答清单 CSV 导入；脱敏诊断日志。

### 同步

- 可选的自建 Go + PostgreSQL 同步服务端；多设备增量同步；Docker Compose 部署配置。

### Web 客户端

- 同一套 Vue 前端可部署到浏览器，使用 IndexedDB 本地优先存储，并通过自建服务端同步。
- 支持登录/注册、任务/清单/看板/搜索、专注/习惯/统计与五语言界面；快捷键、托盘、备份、更新、附件等桌面专属能力在 Web 端隐藏或明确提示。
- 构建并静态托管：`cd frontend && npm run build`，详见 [docs/web-client.md](docs/web-client.md)。

### 界面语言

- 简体中文、English、Español、繁體中文、日本語。
- 五种语言（简体中文、English、Español、繁體中文、日本語）均提供完整界面文案；个别缺失键会回退到简体中文。

## 技术栈

| 层级 | 技术 |
| --- | --- |
| 桌面壳 | Wails 3.1.0（系统 WebView，不使用 Electron） |
| 桌面语言 | Go 1.26 |
| 前端 | Vue 3 + TypeScript + Vite（Pinia、Vue Router、Vue I18n） |
| 本地存储 | SQLite（modernc.org/sqlite，纯 Go、无 CGO） |
| 同步服务端 | Go 1.26 + Gin + PostgreSQL |
| 同步模型 | 增量 outbox、服务端序号游标、记录级 LWW、墓碑 |

## 安装与运行

### 从 Releases 安装（Windows）

Todo Flow 的目标平台为 Windows 10/11；开发机在 Windows 10（19045）上完成主要验证。运行需要 WebView2 Runtime（Windows 11 通常已内置）。

从 [GitHub Releases](https://github.com/TaoJinGe/todo-flow/releases) 获取安装包或绿色版。正式版本以 Releases 页面实际附件为准；仓库的打包脚本可生成 NSIS 安装包与绿色版 zip，但具体文件名、版本和是否提供以该页面为准。若 Releases 尚无正式版本，请使用下面的源码构建。下载后如页面提供 `SHA256SUMS.txt`，可自行校验。

macOS 与 Linux 未在开发机验证，本文不提供这两个平台的安装包说明。

### 从源码构建

依赖：Go 1.26、Node.js 24（npm）、Wails CLI v3.1.0；Windows 还需要 WebView2。

在仓库根目录使用 PowerShell 执行：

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

先生成 Wails 绑定，再构建前端，最后编译 Go 二进制；顺序与 CI 一致。`task build:desktop` 封装了同样的构建步骤。产物为 `bin/todoflow.exe`。

### 测试

```powershell
go test ./...
cd frontend
npm run typecheck
npm run test
```

也可以执行 `task test`，它会依次运行 Go 测试与前端类型检查、单元测试。

## 服务端自部署

同步是可选能力。完整的环境变量、接口、数据库迁移、安全说明与验证状态见 [docs/server-deployment.md](./docs/server-deployment.md)。

最小 Docker Compose 启动：

```bash
cd docker
cp .env.example .env
docker compose up -d
```

启动前必须修改 `.env` 中的 `POSTGRES_PASSWORD` 与 `JWT_SECRET`（至少 32 字符）。数据库密码建议使用 URL 安全字符，例如 `openssl rand -hex 24`。

注意：开发机未安装 Docker，`docker build` 与 `docker compose up` 未在本机验证；`docker/` 中的 Compose 文件与 Dockerfile 属于部署配置说明。首次部署请在测试环境验证迁移、注册/登录、push/pull 与备份恢复。服务端 PostgreSQL 行为已在 PostgreSQL 16.14 上通过集成测试；桌面端与真实数据库的双设备联调尚未验证。

## 数据与隐私

- 本地模式无需登录。Windows 数据保存在 `%LOCALAPPDATA%\TodoFlow`，附件与备份也位于该数据目录。
- 同步令牌等凭据使用系统安全存储：Windows 为当前用户范围的 DPAPI；其他平台回退为 0600 权限文件，这是已记录的平台限制。
- 不包含遥测或第三方统计上报，默认不向项目作者上传任何用户数据。启用同步后，数据只会发送到用户自行配置的服务端。
- 服务端日志只记录方法、路径、状态码、耗时和客户端 IP，不记录请求体、密码、token 或任务内容。
- 诊断日志在本地生成并脱敏，只有用户主动导出时才会离开设备。
- 数据库、附件与备份包含个人数据，请自行保护，不要提交到版本库。

## 项目结构

```text
todo-flow/
├─ app/           # Go 桌面端：平台适配、服务、SQLite 仓储、同步、提醒、备份
├─ frontend/      # Vue 3 + TypeScript 前端与多语言文案
├─ server/        # Go + Gin 同步服务端（独立 Go module）
├─ docker/        # 服务端 Dockerfile、Compose 与部署说明
├─ docs/          # 架构、同步协议、部署、发布与开发规范
├─ build/         # Wails 构建资源与各平台打包脚本
├─ main.go        # 桌面端入口
├─ Taskfile.yml   # 构建、测试与打包任务
└─ go.mod
```

## 开发规范与文档

- [AGENTS.md](./AGENTS.md)：项目级 Agent 入口，规定读规则、读索引与回写索引的流程。
- [docs/AI_SYSTEM_RULES.md](./docs/AI_SYSTEM_RULES.md)：唯一规则文件，定义索引、TODO 与开发流程。
- [docs/architecture.md](./docs/architecture.md)：真实技术栈、已验证能力、平台差异与限制。

其他文档：[同步协议](./docs/sync-protocol.md)、[服务端部署](./docs/server-deployment.md)、[前端约定](./docs/frontend-contract.md)、[发布流程](./docs/release-guide.md)。文档与代码不一致时，以真实代码和架构文档为准。

## 构建与验证

GitHub Actions [CI workflow](./.github/workflows/ci.yml) 在推送到 `main` 或向 `main` 提交 Pull Request 时运行：Go 测试与静态检查、服务端测试、前端类型检查/测试/构建、Windows 桌面构建。本 README 不展示未经实际运行的构建状态徽章。

## 许可证

本项目使用 MIT 许可证，见 [LICENSE](./LICENSE)。

第三方依赖及许可证清单见 [docs/architecture.md 的依赖表](./docs/architecture.md#8-依赖与许可证)；发布前会使用 `go list -m all` 与 `npm ls` 复核。滴答清单 / TickTick 是其权利人的商标，本项目仅参考公开的信息架构，与其无隶属关系。
