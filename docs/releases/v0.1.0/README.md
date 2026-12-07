**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.ja.md)

# Todo Flow v0.1.0

首个正式版本：离线优先的 Windows 桌面待办与时间管理应用，可选自托管同步服务端。

## 新增功能

- **任务管理**：标题、Markdown 正文、优先级、标签、子任务、附件、提醒、重复规则。
- **自定义分组**：清单内可创建分组，列表按分组展示，看板列即分组；支持重命名、删除、拖拽跨组。
- **多视图**：收集箱、今天、最近 7 天、日历、四象限、看板、专注、习惯、统计、搜索、回收站。
- **任务详情**：浮动面板，自定义月历弹层（今天/明天/最近 7 天）与时间段弹层（开始/结束、全天、快捷时段）。
- **桌面集成**：系统托盘（含同步异常红点）、全局快捷键、单实例、开机自启、通知与免打扰、关闭行为可配。
- **数据能力**：本地 SQLite、自动/手动备份与恢复、JSON / CSV（TickTick）/ ICS 导入导出、完整性检查。
- **可选同步**：Go + Gin + PostgreSQL 服务端，记录级 LWW、墓碑、幂等 mutation、分页拉取；含 Docker 与 Caddy TLS 配置。
- **五语言界面**：简体中文、English、Español、繁體中文、日本語。

## 问题修复

- 修复同步冲突后未真正应用服务端版本的问题。
- 修复同一秒内多次写入被误判为冲突（改用固定宽度纳秒时间戳）。
- 修复删除清单时回收站任务未迁移、永久删除未清理子任务/标签/提醒/附件的问题。
- 修复回收站刷新被普通列表覆盖、备注切换任务丢失 500ms 内输入的问题。
- 修复 Web 端分组不显示、任务无法入组的问题。

## 优化改进

- 界面按桌面待办的信息架构重做：50px 图标栏 + 245px 侧栏、紧凑任务行、看板列 282px。
- 统一品牌 logo（蓝色圆角方块 + 白色对勾），托盘、任务栏、侧栏、登录页、浏览器标签页同源。
- 看板拖拽改用 Pointer Events，真实鼠标跨列拖拽可正确写库。
- 列表 200 条分批渲染 + 离屏渲染，降低长列表开销。
- 批量删除/恢复改为单事务，避免逐条写入。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.1.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.1.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端、Windows ARM64 安装包，这些平台未完成实机验证，不做发布。

## 安装说明

1. **安装版**：运行 `todoflow-0.1.0-windows-amd64-setup.exe`，按提示安装；支持静默安装与卸载。
2. **绿色版**：解压 `todoflow-0.1.0-windows-amd64.zip`，直接运行 `todoflow.exe`，无需安装。
3. 首次启动会在 `%LOCALAPPDATA%\TodoFlow` 创建数据库与配置；可选账号，纯本地即可使用。
4. 建议升级前在「设置 → 数据」创建一次备份。

## 更新说明

- 这是首个正式版本，无历史版本升级路径，直接安装即可。
- 后续版本通过 GitHub Releases 检查更新；本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256 完整性。
- 更新不会覆盖你的本地数据库；卸载默认保留用户数据目录。

## 安全提示

- 所有发布附件均为本机原生环境构建，`SHA256SUMS.txt` 覆盖全部附件，可自行校验。
- 同步服务端默认关闭注册（`ALLOW_REGISTRATION=false`），首次建号时临时开启，建号后请改回。
- 生产部署请务必用反向代理终止 TLS，不要把明文 HTTP 暴露到公网。
- 服务端 JWT 密钥请使用至少 32 字符随机值；`docker/.env` 不得提交。

## 验证范围

- Go 全部包 `go vet` / `go test` 通过；服务端全部包通过；`gofmt` 干净；`actionlint` 通过。
- 前端 `npm run typecheck` 通过、`vitest` 8 文件 61 测试通过、生产构建通过。
- 交叉编译 darwin/amd64、darwin/arm64、linux/amd64、linux/arm64、windows/arm64 全部成功（仅编译验证）。
- 真实 PostgreSQL 16 集成测试覆盖迁移、幂等、配额、登录锁定、令牌轮换。
- 安装包与绿色版在 Windows 10（19045）实机冒烟 28 项全部通过。
- **未验证**：Docker 容器实跑、macOS/Linux/ARM64 实机运行、更新签名（未配置密钥）。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0)
