# Todo Flow 技术架构

> 本文件与真实代码保持一致；新增模块时必须同步更新。索引见 `docs/root/` 与 `docs/tree/`。

## 1. 产品与技术决策

| 项目 | 决策 | 依据 |
| --- | --- | --- |
| 前端 | Vue 3 + TypeScript + Vite + Pinia + Vue Router + Vue I18n | 项目指定；组件化、长期可维护 |
| 桌面壳 | Wails 3（Go） | 项目指定；不使用 Electron；系统原生 WebView |
| 本地存储 | SQLite（`modernc.org/sqlite`，纯 Go） | 无 CGO 依赖，便于 Windows/macOS/Linux 构建 |
| 服务端 | Go 1.26 + Gin + PostgreSQL | 项目指定；模块化单体 |
| 同步 | 增量 outbox + 服务端序号游标 + 记录级 LWW + 墓碑 | 见 `docs/sync-protocol.md` |
| 拖拽 | 原生 HTML5 Drag & Drop | 避免引入重量级依赖 |
| 图表 | 手写 SVG | 统计页需求有限，避免大依赖 |
| 部署 | Docker / Docker Compose | 自托管，不依赖商业云 |

## 2. 环境验证记录（2026-12-06，Windows 10 19045）

| 工具 | 版本 | 说明 |
| --- | --- | --- |
| Go | go1.26.4 windows/amd64，CGO_ENABLED=0 | 全部 Go 包与测试通过 |
| Node.js | v24.14.1 | 前端依赖安装与构建 |
| npm | 11.11.0 | 使用 package-lock.json |
| Wails CLI | v3.1.0 | `wails3 generate bindings`、`go build -tags production` 通过 |
| WebView2 | 158.0.4370.61 | Wails Doctor 检测存在 |
| NSIS | 未安装 | 本地不能生成安装包，交由 CI（windows-latest 自带）验证 |
| Docker | 未安装 | 容器只能做静态校验，未在本机启动验证 |

已验证的桌面能力（真实运行结果）：

- 全局快捷键 `Ctrl+Shift+Space`：窗口可见 → 隐藏 → 再次显示，进程不退出、界面不重载。
- 单实例：第二次启动进程立即退出，仅保留一个窗口进程。
- 托盘初始化：运行时状态文件 `runtime-status.json` 记录 `trayReady=true`。
- 六个全局快捷键全部注册成功：toggleMain / quickAdd / inbox / today / search / settings。
- 启动方式 `launch.mode=tray`：启动后无可见窗口；按快捷键可呼出。
- 关闭按钮行为 `window.closeAction=tray`：关闭后窗口隐藏、进程存活。
- 开机自启：`general.startAtLogin=true` 时注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\todo-flow` 写入；设为 false 后移除此值。
- 双设备同步：使用临时 PostgreSQL 16 实例 + 真实服务端 + 两个独立客户端数据库，验证注册、推送、拉取、跨设备删除墓碑、重复同步幂等全部通过（`scripts/sync-e2e`）。
- 桌面端同步 UI：在真实服务端注册/登录，设置中心即时切换为已登录状态，设备列表与最后同步时间正确；在 UI 创建任务并点击“立即同步”，PostgreSQL `entities` 查询到任务（已实测）。
- Docker 配置：官方 `docker compose config`（v5.8.1）解析通过；本机无 Docker 守护进程，容器启动与镜像构建未实测。
- 数据量与后台：5000 任务列表查询 79 ms、关键词搜索 2 ms；隐藏窗口 10 秒 CPU 增量 0 ms、工作集约 40 MB；导入失败整体回滚与 CSV 标题+日期去重均有单测。
- 设置生效：94 个设置键全部有读取方；关闭“跟随系统时区”后进程时区应用为 `America/New_York`（单测）；周视图按工作日与 09:00–18:00 绘制 5 条工作时间带、周末置灰；快捷键录制/单项禁用/恢复默认即时重注册。
- 托盘与事件：向托盘消息窗口发送真实菜单命令，逐项验证打开/隐藏窗口、今日、设置、快速添加、手动同步（服务端离线时提示真实错误）、退出；修复 Wails 事件参数解包后，`app:navigate`、`app:notify` 等事件恢复生效。
- 系统通知：触发测试通知后，Windows `wpndatabase.db` 中可查询到 `Todo Flow / 任务提醒` 的 Toast 记录（含应用图标），确认通知真实进入通知中心。
- 时间管理闭环：到期提醒 7 秒内写 `sent=1` 并弹出含任务标题的 Toast；日历拖拽 00:10→10:00、四象限拖拽到“重要不紧急”均刷新后保持；习惯打卡 1/1、连续 1 天；1 分钟专注完成并写入第 2 条会话。
- 数据闭环：UI 备份生成快照并经原生文件选择器恢复，提示“恢复完成”、任务数保持；JSON 导出 20033 字节（18 任务/1 习惯）；CSV 导入预览 1 条、确认后落库。
- Web 离线闭环：真实服务端下在线创建任务后 outbox=0；断网创建任务后 outbox=1、服务端仍只有 1 条；恢复网络后 outbox=0，服务端查询到 2 条任务。
- 免打扰：DND 窗口内到期提醒不发送、不标记 sent；关闭 DND 后下一轮扫描（≤30 秒）补发并置 sent=1（单测 + 真实计时验证）。
- 自动备份：把 `last_backup` 置为 2020 年后启动应用，启动检查立即生成新快照，备份目录文件数 4→5。
- 同步冲突：Web 端断网编辑后，由第二个设备推送较新版本；恢复联网后服务端返回 conflict，客户端显示“同步冲突 1 条”，采纳服务端标题并即时刷新详情（新增 `tasks:changed` 通知与详情重载）。
- UI 验收：通过 WebView2 CDP 驱动真实窗口，验证 11 个路由页面、五语言切换、深色主题、侧栏折叠、看板/列表切换、快速添加任务、打开详情、勾选完成，运行期间无未捕获异常（`scripts/ui-smoke.mjs`）。
- Web 验收：无头 Chrome + 真实 Go/PostgreSQL 服务端，注册/登录、创建任务、IndexedDB 持久化、刷新保持、任务同步到服务端 `entities` 表。
- 安装包：NSIS 静默安装、启动、卸载实测；绿色版 zip 与 SHA256SUMS 生成。
- 交叉编译：`production,purego` 标签下 darwin/amd64、darwin/arm64、linux/amd64、linux/arm64、windows/arm64 构建成功（未在目标平台实机运行）。
- 交互补充验证：看板跨列拖拽（CDP 合成 DnD，刷新后保持）；看板列拖拽排序立即生效并持久化；列折叠 56px/恢复、隐藏空列 4→2→4；列表手动拖拽排序刷新后保持；设置搜索（输入“主题”出现“外观”结果）；分类恢复默认不丢任务；快捷键录制 Ctrl+Alt+J、单项清除与恢复默认均即时重注册；专注开始后打开独立悬浮窗 `/#/focus-floating`，结束后写入 `focus_sessions`；附件增删改查仓储测试通过（文件对话框需人工）。

## 3. 进程与模块

```text
Windows 桌面进程 (todoflow.exe)
├─ Wails 应用与 WebView2
│  └─ Vue 3 前端（frontend/dist 嵌入二进制）
├─ app/platform      窗口 / 托盘 / 全局快捷键 / 自启 / 通知 / 凭据 / 专注悬浮窗 / 状态
├─ app/service       Wails 绑定服务（任务、清单、标签、设置、习惯、专注、统计、备份、同步、更新、桌面）
├─ app/store         SQLite 仓储（任务、清单、标签、习惯、专注、设置、变更日志、同步应用）
├─ app/db            连接、PRAGMA、版本化迁移
├─ app/sync          同步客户端、协议、引擎、自动同步
├─ app/reminder      提醒调度器（任务提醒 / 每日摘要 / 习惯提醒）
├─ app/backup        备份、恢复、JSON/CSV/ICS 导出、CSV/ICS 导入
└─ app/update        GitHub Releases 检查、下载、SHA256 校验
```

服务端为独立 Go module（`server/`），与桌面端仅通过 HTTP 协议交互。

### 3.1 Web 客户端

`frontend/src/platform/web/` 是浏览器端平台层，复用同一套 Vue 视图：

- 本地事实源为 IndexedDB（`todoflow-web`：tasks/lists/tags/settings/outbox/meta/reminders/habits/habitLogs/focusSessions）。
- 写操作与 outbox 在同一事务；同步引擎按 `docs/sync-protocol.md` 推送/拉取，服务端不新增 CRUD 接口。
- 消息合并、查询、重复规则、统计为纯函数并有 Vitest 覆盖；登录凭据只写 IndexedDB。
- 浏览器专属限制（无托盘/快捷键/自动更新/本地备份/后台提醒/附件）在界面隐藏或明确提示，见 `docs/web-client.md`。
- 平台判定同步依据 WebView2 `window.chrome.webview`、WebKit `messageHandlers` 或 `wails.localhost`，避免 Wails 运行时异步注入 `_wails.environment` 造成误判。

## 4. 本地数据

- 数据库路径：`<用户数据目录>/TodoFlow/todoflow.db`（Windows 为 `%LOCALAPPDATA%\TodoFlow`）。
- 附件：`<数据目录>/attachments/<taskId>/`。
- 备份：默认 `<数据目录>/backups/`，可在设置中修改；使用 `VACUUM INTO` 生成一致性快照。
- 凭据：Windows 使用 DPAPI（当前用户）加密后保存于 `secrets.json`；其他平台为 0600 权限文件（平台限制，已在文档说明）。
- 主要表：`lists`、`tasks`（父子任务共用）、`tags`、`task_tags`、`reminders`、`attachments`、`habits`、`habit_logs`、`focus_sessions`、`settings`、`sync_state`、`changes`（outbox）、`schema_migrations`。
- 时间约定：时间戳为 UTC RFC3339；日期为本地日历日 `YYYY-MM-DD`；时间 `HH:mm`。

### 4.1 变更日志（outbox）

所有业务写操作在事务内追加 `changes` 记录（实体、实体 ID、操作、JSON 快照、时间），包括删除、标记已发送、导入与列表级联移动。同步引擎按 `id` 升序推送并标记 `synced=1`；拉取到的远端变更直接写库且不产生 outbox，避免回环。仅本机作用域设置与同步应用本身不写入 outbox。

## 5. 设置

- 权威 schema：`app/settings/schema.go`（键、类型、默认值、scope、分类）。前端通过 `SettingsService.Schema()` 获取，不重复维护默认值。
- 存储：`settings(key,value,updated_at)`；读取时与默认值合并。
- 校验：boolean / number / json 类型在写入前校验；未知键拒绝。
- 立即生效：`SettingsService.SetMany` 成功后调用平台层 `Apply(keys)`；快捷键注册失败会回滚设置并返回错误。
- 设备级（local）与跨设备（synced）分离，后者写入 outbox。
- 设置版本迁移：数据库迁移版本 + 缺省值合并；未来新增版本在 `app/db/migrate.go` 与 `app/db/schema.go` 中追加迁移。

## 6. 同步

- 协议细节：`docs/sync-protocol.md`。
- 服务端保存实体 JSON 快照 + 服务端序号 `seq`；客户端按游标增量拉取。
- 删除使用墓碑，永久删除使用 `hard` 标记；客户端只有在没有未推送本地变更时才接受远端版本。
- 冲突：服务端 LWW 保留较新版本，冲突结果回传客户端，客户端采纳服务端版本。

## 6.1 多设备提醒策略

- 提醒数据（`reminders`）随任务同步，但**触发与通知完全在设备本地执行**，服务端不推送、不发通知。
- 因此只有正在运行（含隐藏到托盘）且开启系统通知的设备会弹出提醒；同一账号多台设备同时运行可能各弹一次。
- 调度器每 30 秒扫描一次 `remind_at <= now AND sent=0`，触发后写 `sent=1` 并把该变更放入 outbox；其它设备拉到后不会重复提醒（sent 已为 1）。
- 若设备在提醒触发前离线，联网拉取后会看到 `sent=1`，避免“补发历史提醒”；未触发的提醒仍会按本地时间触发。
- 该策略避免服务端保存设备推送凭据，也避免跨设备重复轰炸；代价是多设备同时在线时可能重复一次，属于已知取舍。

## 7. 平台差异与限制

| 能力 | Windows | macOS / Linux |
| --- | --- | --- |
| 全局快捷键 | 已验证 | Wails 支持，未实测 |
| 托盘 | 已验证初始化 | Wails 支持，未实测 |
| 开机自启 | 已验证注册表 | Wails 支持（LaunchAgent / .desktop），未实测 |
| DPAPI 凭据加密 | 已验证 | 回退为 0600 文件，未实测 |
| 安装包 | NSIS 由 CI 构建 | 未配置签名与打包流水线 |
| 自动更新 | 检查 + 下载 + SHA256 校验；安装启动安装器 | 同左，未实测 |

不宣称未验证的平台行为。

## 8. 依赖与许可证

| 依赖 | 版本 | 许可证 |
| --- | --- | --- |
| github.com/wailsapp/wails/v3 | v3.1.0 | MIT |
| modernc.org/sqlite | v1.44.x | BSD-3-Clause |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| github.com/gen2brain/beeep | v0.12.0 | MIT |
| vue | 3.5.x | MIT |
| pinia | 3.x | MIT |
| vue-router | 4.x | MIT |
| vue-i18n | 11.x | MIT |
| vite | 7.x | MIT |
| typescript | 5.9.x | Apache-2.0 |
| gin-gonic/gin（服务端） | 见 server/go.mod | MIT |
| jackc/pgx（服务端） | 见 server/go.mod | MIT |

完整清单在发布时由 `go list -m all` 与 `npm ls` 复核。

## 9. 禁止事项

- 不复制滴答清单闭源代码、商标或专有资源；仅参考公开的功能与交互设计。
- 不在浏览器端直接调用桌面 API；统一走 `frontend/src/platform` 适配层。
- 不引入 React/Angular 等其它前端框架。
- 不硬编码密钥；样例配置不得包含真实凭据。
- 不提交用户数据库、备份、附件或诊断日志。