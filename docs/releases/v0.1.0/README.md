# Todo Flow v0.1.0

[简体中文](README.md) · [English](README.en.md) · [Español](README.es.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

> 发布准备稿：实际发布日期与附件以下载页为准。产物由仓库的 Release 工作流生成。

## 本版内容

- 离线优先的 Windows 桌面待办/时间管理应用，数据保存在本机 SQLite，无需账号即可使用。
- 视图：收集箱、今天、最近 7 天、日历、四象限、看板、专注、习惯、统计、搜索、回收站。
- 任务：子任务、标签、优先级、截止时间、重复规则、提醒、附件、Markdown 备注。
- 体验：系统托盘、全局快捷键、开机自启、通知/DND、浅色/深色主题、设置中心。
- 数据：本地备份/恢复、TickTick CSV、JSON、ICS 导入导出、完整性检查。
- 语言：简体中文、English、Español、繁體中文、日本語。
- 可选同步：Go + Gin + PostgreSQL 服务端，记录级 LWW、墓碑、幂等 mutation、分页拉取；提供 Docker 与 Caddy TLS 配置。

## 下载与安装

- Windows 安装包 / 绿色版 zip：见本页 Releases 附件。
- 校验：`SHA256SUMS.txt`（若提供）。更新包默认要求校验和；未配置签名密钥时，更新会显示为未签名。
- 数据目录：`%LOCALAPPDATA%\TodoFlow`。升级前建议在“设置 → 数据”创建备份。

## 服务端（可选）

```bash
cd docker
cp .env.example .env    # 设置 DOMAIN / POSTGRES_PASSWORD / JWT_SECRET
docker compose --profile tls up -d
```

首次创建账号时临时设置 `ALLOW_REGISTRATION=true`，完成后改回 `false` 并重启。
完整步骤、反向代理、备份与安全清单见 `docs/server-deployment.md`。

## 验证范围

- 桌面端 Go 测试、服务端 Go 测试、前端 61 个单元测试、类型检查、生产构建。
- UI 冒烟 28 项；真实 PostgreSQL 16 集成测试（迁移、幂等、配额、登录锁定、令牌轮换）。
- 开发环境没有 Docker 守护进程，容器内运行与 Caddy 证书申请未在本机实跑；macOS/Linux 仅完成交叉编译验证。

## 已知限制

- 本版不提供 macOS/Linux 运行时支持，仅有源码交叉编译配置。
- 更新签名密钥需部署方自行配置。
- 长期离线设备的墓碑保留策略仍在评估；详见 `docs/known-issues.md`。

## 链接

- 仓库：https://github.com/TaoJinGe/todo-flow
- 文档：`docs/`
- 问题反馈：https://github.com/TaoJinGe/todo-flow/issues

[返回 Release](https://github.com/TaoJinGe/todo-flow/releases)