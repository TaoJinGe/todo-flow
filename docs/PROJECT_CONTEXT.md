# Todo Flow 项目上下文与交接总结

> 生成时间：2026-12-07（Asia/Shanghai）
> 仓库：`C:\Users\Administrator\Desktop\project\todo-flow`
> GitHub：`https://github.com/TaoJinGe/todo-flow`（私有）
> 最新提交：`a454a1f docs: 收口总任务进度与外部阻塞说明`
> 当前状态：功能与验证基本完成；Docker 容器实跑、GitHub Actions 云端实跑、正式 Release 三项受外部条件阻塞。
> 安全/完整性未完成项与回归清单见 `docs/known-issues.md`。

## 1. 项目目标

从零开发一款可日常使用的桌面待办/时间管理软件 Todo Flow，作为滴答清单/TickTick 的替代：

- Wails 3 + Go + SQLite 桌面端
- Vue 3 + TypeScript + Vite + Pinia + Vue I18n 前端
- Go + Gin + PostgreSQL 同步服务端（Docker 部署）
- 浏览器 Web 客户端（IndexedDB 本地优先）
- 五语言界面与五语言 README
- 文件索引、功能链路索引、TODO 清单、CI 与发布配置
- 所有功能真实可用，不造假数据、假按钮、假设置

项目属性：桌面软件 / Web 应用 / 后端服务；SEO 禁用；新标签页导航禁用；GitHub 文档国际化启用；安装包发布启用；自动更新启用；界面国际化启用。

## 2. 当前交付状态

### 已完成并可验证

- Windows 桌面端完整可用：任务、子任务、清单/文件夹、标签、优先级、日期/时间、重复、提醒、附件、回收站
- 列表 / 看板 / 日历 / 四象限四种视图，拖拽排序、跨列移动、日历改期、象限覆盖
- 全局快捷键（默认、录制、单项禁用、恢复默认、冲突回退）
- 托盘菜单全部命令、单实例、开机自启、关闭/最小化/启动方式、置顶、窗口状态
- 系统通知、提醒调度、免打扰延迟补发、专注悬浮窗
- 专注（番茄/正计时/倒计时）、习惯打卡、统计趋势
- 设置中心 13 类、94 个设置键全部有真实读取方
- 备份/恢复、自动备份、JSON/CSV/ICS 导入导出、滴答清单 CSV、导入失败整体回滚、CSV 去重
- Web 客户端：登录/注册、IndexedDB 本地优先、离线队列、恢复同步、同步冲突提示
- 服务端：Argon2id、JWT、设备管理、幂等 push、游标 pull、LWW、墓碑、Docker/Compose
- 五语言界面、五语言 README、Web 客户端文档
- Windows 安装包（NSIS）、绿色版 zip、服务端二进制、SHA256SUMS
- 四类索引：4 ROOT_MAP / 66 TREE_MAP / 3 FLOW_ROOT / 17 FLOW_TREE（约 99 个 FLOW_ID）
- CI 与 Release 工作流（actionlint 通过）

### 未完成 / 受外部条件阻塞

- Docker 容器实际启动、镜像实际构建
- GitHub Actions 云端运行
- 正式 Release 与五语言发布说明（需要用户授权）
- macOS/Linux/ARM64 实机运行（仅交叉编译通过）
- 更新签名密钥未配置（代码与工具已完成，仓库无 Secret）
- 少量人工验收：托盘语言/同步状态图标、通知权限拒绝、同列手动拖拽边界

## 3. 技术栈与运行环境

| 项 | 版本/位置 |
| --- | --- |
| OS | Windows 10 19045 |
| Go | 1.26.4（CGO_ENABLED=0） |
| Wails | v3.1.0 |
| WebView2 | 158.0.4370.61 |
| Node | v24.x |
| 前端 | Vue 3 + TS + Vite + Pinia + Vue I18n |
| 桌面数据库 | SQLite（`modernc.org/sqlite`，WAL） |
| 服务端 | Go + Gin + pgx v5 + PostgreSQL 16/17 |
| PostgreSQL 本地 | `C:\Program Files\PostgreSQL\16\bin`（系统服务运行中） |
| NSIS | `C:\Program Files (x86)\NSIS` |
| Docker CLI/Compose | 已通过 winget 安装 Compose v5.8.1；无 Docker 守护进程 |

Go 构建需设置：

```powershell
$env:GOPROXY="https://goproxy.cn,direct"
$env:GOSUMDB="off"
```

## 4. 目录与关键文件

```text
main.go / cli.go / app_options.go / shortcuts_guard.go
app/
  platform/   窗口、托盘、快捷键、自启、通知、DPAPI、悬浮窗、语言
  store/      任务/清单/标签/习惯/专注/统计/设置/changes/同步应用
  service/    Wails 绑定服务
  sync/       同步协议、客户端、引擎、自动同步、冲突
  reminder/   提醒调度
  backup/     备份、恢复、JSON/CSV/ICS 导入导出、回滚
  update/     检查更新、下载、Ed25519 验签
  db/         连接、迁移、WAL
frontend/
  src/platform/desktop.ts     桌面适配器（Wails 绑定）
  src/platform/web/           Web 适配器（IndexedDB/同步协议）
  src/views/                  页面
  src/components/             布局/任务/看板/日历/设置/Web
  src/locales/                五语言资源
server/                       Go module（cmd/server, internal/*）
docker/                       Dockerfile.server、compose、.env.example
scripts/ui-smoke.mjs          CDP 界面冒烟（28 项）
scripts/sync-e2e/main.go      双设备同步 e2e
scripts/checksums.ps1         发布校验
tools/gen-web-schema         生成 Web 设置 schema
tools/sign-update            Ed25519 发布签名
docs/                        架构、同步协议、Web、发布、索引、TODO
```

关键文档：

- `docs/architecture.md`：架构、数据模型、设置、同步、平台差异、实测记录
- `docs/sync-protocol.md`：同步协议
- `docs/frontend-contract.md`：前端契约
- `docs/web-client.md`：Web 客户端使用与限制
- `docs/research.md`：竞品与许可证调研
- `docs/release-guide.md`、`docs/releases/README.md`：发布流程
- `docs/server-deployment.md`：服务端部署
- `docs/todo/`：总任务与 11 个子任务；`docs/todo/completed/` 归档
- `docs/root` / `docs/tree` / `docs/flow-root` / `docs/flow-tree`：四类索引

## 5. 架构要点

- 桌面端本地 SQLite 为事实源，所有写操作同时写 outbox（`changes` 表）。
- 同步：记录级 LWW + 墓碑 + `hard` 硬删除 + 幂等 mutationId + 游标 pull。
- 设置 schema 权威在 Go（`app/settings/schema.go`），Web 通过 `tools/gen-web-schema` 生成 JSON 镜像。
- Web 端不新增后端 CRUD：任务/清单/设置写入 IndexedDB + outbox，按同步协议推拉。
- 平台判定：WebView2 `window.chrome.webview`、WebKit `messageHandlers`、`wails.localhost`；避免 Wails 异步注入 `_wails.environment` 误判。
- Wails 事件回调参数是 `WailsEvent`，桌面适配器统一解包 `event.data`。
- 提醒：调度器 30 秒扫描；DND/通知关闭时**不消费**提醒，恢复后补发；触发后写 `sent=1` 并记录 outbox。

## 6. 真实验证证据

### 性能

- 5000 任务：列表查询 79 ms，搜索 2 ms
- 冷启动 538 ms；快捷键响应约 125 ms
- 隐藏窗口 10 秒 CPU 增量 0 ms，工作集约 40 MB

### 桌面 UI

- `scripts/ui-smoke.mjs` 28 项全部通过：11 个路由、五语言切换、深色主题、侧栏折叠、看板/列表切换、快速添加、详情、完成
- 看板：任务跨列拖拽、列头排序、列折叠（56px）、隐藏空列（4→2→4）
- 列表：手动拖拽排序刷新后保持
- 设置：搜索“主题”出现“外观”；恢复本页默认不丢任务；默认页面/清单/视图重启生效
- 时区：关闭跟随系统后应用 `America/New_York`（单测）
- 工作时间：周视图 5 条工作时间带、周末置灰、09:00–18:00 高亮 432px
- 快捷键：录制 `Ctrl+Alt+J`、单项清除、恢复默认均即时重注册

### 时间管理与通知

- 提醒：到期后 7 秒写 `sent=1`，Windows 通知中心出现“任务提醒 + 任务标题”
- DND：窗口内 `sent=0`；关闭 DND 后 30 秒内补发 `sent=1`
- 系统通知：`wpndatabase.db` 中查到 `Todo Flow / 任务提醒` Toast
- 日历拖拽：00:10 → 10:00，刷新保持
- 四象限拖拽：移动到“重要不紧急”，刷新保持
- 习惯：创建/打卡 1/1、连续 1 天、累计 1 次
- 专注：1 分钟番茄完成，`focus_sessions` +1

### 数据

- UI 备份生成快照；UI 恢复成功，18 个任务保持
- 自动备份：`last_backup=2020` 启动后备份文件 4→5
- JSON 导出 20033 字节（18 任务/1 习惯）
- CSV 导入：预览 1 条，确认后落库
- ICS 导出：Python `icalendar` 独立解析出 16 个 VEVENT
- ICS 导入：Python 生成的事件导入为任务，日期 2026-12-09 正确
- 批量完成 2 项后撤销，待办数 15→17

### 同步

- 双设备 e2e（真实 PostgreSQL + 服务端）：注册/推送/拉取/墓碑/幂等全部通过
- 桌面端设置中心对真实服务端注册/登录/手动同步，PostgreSQL `entities` 查到任务
- Web 登录/创建/刷新/同步：真实服务端下 2 条任务落库
- Web 离线：断网 outbox=1、服务端仍 1 条；恢复后 outbox=0、服务端 2 条
- 冲突：本地离线编辑 + 第二设备较新版本 → Toast“同步冲突 1 条”，采纳服务端标题并即时刷新详情

### 构建与发布

- NSIS 安装包静默安装 → 启动（标题 Todo Flow）→ 卸载
- 绿色版 zip、SHA256SUMS
- 交叉编译：darwin amd64/arm64、linux amd64/arm64、windows arm64（仅编译）
- Ed25519 签名工具与验签单测通过
- `actionlint` 通过；`docker compose config` 通过

## 7. 本轮修复的关键缺陷（防止回归）

1. Wails 事件未解包 `WailsEvent.data` → 托盘导航、通知、同步状态、提醒事件失效
2. WebView2 不支持 `window.prompt` → 导入“选择文件”无反应；改为原生 `PickImportFile`
3. 桌面/浏览器判定误判 → 依据 WebView2/WebKit 标记
4. DND/通知关闭时先标记 sent 再发通知 → 提醒永久丢失；改为压制期间不消费
5. 同步冲突后详情不刷新 → 补发 `tasks:changed` + `reloadSelection` + 标题 watcher
6. Web 冲突路径未广播刷新事件
7. 导入失败无整体回滚 / CSV 重复 → `ApplyWithRollback` + 标题+日期去重
8. 删除墓碑缺 `hard`、设备列表解码、登出未吊销等（更早已修）

## 8. 阻塞条件（需要用户处理）

### Docker

尝试过：

- 安装 Docker Compose CLI（winget）
- `docker compose config` 通过
- 安装 WSL2 内核 MSI：返回 **1603**
- 解包 kernel 并配置 `.wslconfig`：`wsl --import` 仍失败
- 检查：无管理员权限；CPU 虚拟化固件/SLAT 不可用

结论：本机无法运行 Docker 守护进程；需一台可运行 Docker 的机器或远程 Docker 主机。

### GitHub Actions

- 工作流已通过 actionlint 与本地等价命令
- `gh run view` 显示任务未启动，注解：账户付款失败或消费限额
- 需要修复 GitHub 计费/限额，或将仓库设为公开（需用户决定）

### Release

- 未发布任何正式版本；五语言发布说明未创建
- 规则要求发布必须获得用户明确授权
- Release 工作流会校验 `docs/releases/vX.Y.Z/` 五语言文件、构建 Windows 安装包/zip、服务端、Docker 镜像、SHA256SUMS

## 9. 继续任务时的建议顺序

1. 用户提供 Docker 环境 → 运行 `docker compose up -d --build`，验证健康检查/Web 登录
2. 修复 Actions 计费 → 推送触发 CI，确认全部 job 通过
3. 用户授权发布 → 补五语言发布说明、打 tag、执行 Release
4. 人工收尾：托盘语言/同步状态图标、通知权限拒绝、macOS/Linux 实机
5. 可选增强：PWA/Service Worker、Go 错误码本地化、智能清单更多规则

## 10. 常用命令

```powershell
# 依赖/构建
$env:GOPROXY="https://goproxy.cn,direct"; $env:GOSUMDB="off"
wails3 generate bindings -ts -i -clean=true
cd frontend; npm run build; cd ..
go build -tags production -trimpath -ldflags "-w -s -H windowsgui" -o bin/todoflow.exe .

# 测试
go test ./... -count=1
cd server; go test ./...; go build -trimpath -o ..\bin\todoflow-server.exe ./cmd/server
cd frontend; npx vue-tsc --noEmit; npx vitest run; npm run build

# UI 冒烟
$env:TF_DEBUG_CDP="1"; Start-Process .\bin\todoflow.exe
node scripts\ui-smoke.mjs

# 打包（需 NSIS 在 PATH）
$env:Path="C:\Program Files (x86)\NSIS;"+$env:Path
wails3 task windows:create:nsis:installer ARCH=amd64
wails3 task package:zip
wails3 task checksums
```

服务端本地运行：

```powershell
$env:DATABASE_URL="postgres://postgres@127.0.0.1:5432/todo_flow?sslmode=disable"
$env:JWT_SECRET="至少32字符的密钥"
$env:PORT="8080"
$env:ALLOW_REGISTRATION="true"
.\bin\todoflow-server.exe
```

## 11. 环境与操作注意事项

- PowerShell 禁止 `.ps1` shim 时用 `cmd /c "npm ..."` / `pnpm.cmd`
- go-task 内 `pwsh` 可能不在 PATH，Taskfile 已改用 `powershell`
- `wails3 task` 需要 PATH 含 NSIS 才能打安装包
- 本地测试数据位于 `%LOCALAPPDATA%\TodoFlow`（当前含 QA 数据：任务 22、清单 6、习惯 1、专注 2 等）；交付给最终用户前可清空
- 临时 PostgreSQL 测试集群使用 5543x 端口；服务端测试使用 1808x 端口；Web 预览 417x；Chrome CDP 933x
- 索引审计：`FILES=417 INDEXED=489 MISSING=0`（EXTRA 为索引文件本身）
- 单文件 ≤300 行；`settings-schema.json` 为生成文件例外

## 12. 项目规则提醒

- 修改前先读 `docs/AI_SYSTEM_RULES.md`、补充指南、相关 ROOT/TREE/FLOW 索引
- 改文件/按钮/API/状态后同步四类索引
- TODO 验证后才打钩；完成后归档到 `docs/todo/completed/`
- 新文件必须进入 TREE_MAP，否则审计 MISSING
- 提交信息用中文；正式发布需单独授权

## 13. 结论

Todo Flow 已具备日常使用的完整功能与可复现验证记录，Windows 安装包与服务端二进制已生成。唯一未闭环的是外部环境相关的 Docker 云端实跑、GitHub Actions 实跑和正式 Release。拿到 Docker 环境、修复 Actions 计费并明确授权发布后，即可完成最后三项并收尾。
## 14. 2026-12-07 审查修复追加

- 完成三轮只读审计（安全、前端体验、数据完整性），问题与状态见 `docs/known-issues.md`。
- 已修复：打开路径命令注入、附件路径穿越、远端设置越权、备份恢复源校验与 outbox/游标重置、更新校验/安装路径、同步 HTTPS/重定向、冲突强制应用、habit_log 同日合并、墓碑 updatedAt、删除清单迁移回收站任务、CSV 按清单去重、复制任务 outbox、重复实例去重。
- 前端修复：回收站刷新覆盖、备注切换落盘、请求竞态、弹层窄屏/Esc、快速添加防重复、看板日期本地化、12/24 小时制、托盘同步状态与语言。
- 单测新增：SafeJoin、附件/设置作用域、备份恢复、更新下载/安装路径、同步 URL、冲突应用、habit_log 合并、复制 outbox 等。
- 仍未完成的高优先级项见 known-issues 第 1 节（恢复并发隔离、refresh token 重放、外键/孤儿、ICS UID、亚秒时间戳）。

## 15. 滴答清单 UI 对齐（2026-12-07）

- 实测方式：Windows UI Automation + OCR + 鼠标点击本机 TickTick；基准见 `docs/todo/002-滴答清单UI复刻.md`。
- 已完成：白底/橙色主题、紧凑侧栏、顶栏搜索图标化、50px 任务行、38px 看板列头、浮动详情面板、五语言“未分组”。
- 已完成自定义分组全链路：SQLite v3/v4 迁移（`task_sections` + `tasks.section_id`）、分组 CRUD/排序、列表/看板按分组展示、列表与看板新建分组、任务落入分组、拖拽写 sectionId、备份恢复包含分组、`task_section` 同步实体、Web IndexedDB 分组。
- 验证：分组单测、列表新建分组/组内任务/拖拽到未分组后 SQLite 检查、UI 冒烟 28 项、索引 MISSING=0。
- 仍待：详情内部日期/时间段面板、62px 图标栏 + 浮层侧栏、分组重命名/删除 UI、Web 分组运行时验证、真实鼠标拖拽复核。

## 16. 品牌 logo 统一（2026-12-07）

- 唯一源文件：`frontend/src/assets/logo.svg`（蓝色圆角方块 `#5A97FF→#1B45C9`、白色对勾、半透明 flow 弧线）。
- 由该 SVG 经无头 Chrome 渲染 1024px，再用 Pillow LANCZOS 生成 16/24/32/48/64/128/256 七档并打包：
  - `build/appicon.png`（1024，用于应用/通知图标）
  - `build/windows/icon.ico`（多尺寸，用于窗口、任务栏、托盘、安装包）
- 界面侧：`frontend/src/components/common/AppLogo.vue` 内联同一组路径，用于 50px 图标栏、展开侧栏、Web 登录页；`frontend/public/logo.svg` 作为 favicon。
- 验证：exe 内嵌全部 7 档 ICO 与 appicon.png；安装包图标已提取确认为新 logo；主窗口左上角/标题栏/侧栏截图确认为新 logo；UI 冒烟 28 项通过。
- 注意：Windows 11 默认把新托盘图标放进“显示隐藏的图标”溢出区，需用户在任务栏设置里固定才常驻可见。
