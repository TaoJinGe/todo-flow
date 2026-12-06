# FLOW_TREE —— Web 客户端

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（Web 客户端链路）。
> 实现位置：`frontend/src/platform/web/`，复用 `frontend/src/views` 与 `components`。数据本地位于 IndexedDB `todoflow-web`。

## WEB_LOGIN_001
- FLOW_ID：WEB_LOGIN_001
- 功能名称：浏览器登录/注册自建服务器
- 入口页面：`/login`（Web 未登录时自动显示）
- 触发点：“登录并进入”/“注册并进入”/“测试连接”
- 前端文件：`frontend/src/views/web/WebLoginView.vue`、`frontend/src/components/web/WebLoginForm.vue`、`frontend/src/platform/web/api.ts`、`session.ts`
- 前端函数或事件：`submit()` → `api.login/register` → `saveSession()`；`testConnection()` → `/api/health`
- API/后端入口：`POST /api/auth/login`、`POST /api/auth/register`、`GET /api/health`、`POST /api/auth/logout`
- 后端核心文件：`server/internal/httpapi/auth_handler.go`、`server/internal/service/auth.go`、`server/internal/security/jwt.go`
- 数据影响：IndexedDB `meta` 保存 session（access/refresh token、serverUrl、deviceId）；服务端写 `users`、`devices`
- 状态变化：`isWeb` 登录态切换，登录页 → 应用；退出清除 session 但保留本地任务
- 关联功能：SYNC_LOGIN_001、WEB_SYNC_PUSH_001、WEB_OFFLINE_QUEUE_001
- 风险等级：高
- 验证方式：真实 PostgreSQL + Go 服务端 + 无头 Chrome 注册/登录成功；刷新后仍登录；退出后回到登录页且 IndexedDB 任务保留（已实测）

## WEB_TASK_CREATE_001
- FLOW_ID：WEB_TASK_CREATE_001
- 功能名称：Web 端创建任务并写入本地与 outbox
- 入口页面：任意视图顶部“新建任务”
- 触发点：快速添加弹层“添加”/回车
- 前端文件：`frontend/src/components/task/QuickAddModal.vue`、`frontend/src/platform/web/task_write.ts`、`repo.ts`、`outbox.ts`
- 前端函数或事件：`tasks.create()` → `task_write.create` → 同一 IndexedDB 事务写 `tasks` 与 `outbox`
- API/后端入口：无直接 HTTP；由同步引擎 `POST /api/sync/push`
- 后端核心文件：`app/sync/engine.go` 对应的服务端 `server/internal/httpapi/sync_handler.go`
- 数据影响：IndexedDB `tasks`、`outbox`；同步后服务端 `entities`
- 状态变化：任务列表与计数刷新；outbox +1；2 秒防抖后推送
- 关联功能：TASK_CREATE_001、WEB_OFFLINE_QUEUE_001、WEB_SYNC_PUSH_001
- 风险等级：中
- 验证方式：无头 Chrome 输入标题提交后，IndexedDB `tasks` 出现记录、`outbox` 出现 mutation，2 秒后 push 成功；刷新页面任务仍在（已实测）

## WEB_SYNC_PUSH_001
- FLOW_ID：WEB_SYNC_PUSH_001
- 功能名称：Web 端推送本地变更
- 入口页面：后台自动（写后防抖 / 60 秒 / online 事件）
- 触发点：同步引擎 flush
- 前端文件：`frontend/src/platform/web/sync.ts`、`sync_transfer.ts`、`outbox.ts`
- 前端函数或事件：`syncNow()` → `pushBatch()`（每批 ≤100）→ `POST /api/sync/push`
- API/后端入口：`POST /api/sync/push`
- 后端核心文件：`server/internal/httpapi/sync_handler.go`、`server/internal/service/sync.go`
- 数据影响：服务端 `entities`、`sync_mutations`；成功后清理本地 outbox 并推进游标
- 状态变化：同步状态 syncing → idle；失败指数退避 10s→300s 并提示
- 关联功能：WEB_OFFLINE_QUEUE_001、WEB_SYNC_PULL_001、SYNC_PUSH_001
- 风险等级：高
- 验证方式：真实服务端下创建 2 条任务，outbox 清零；PostgreSQL `entities` 查询到 2 条 task（已实测）

## WEB_SYNC_PULL_001
- FLOW_ID：WEB_SYNC_PULL_001
- 功能名称：Web 端按游标拉取远端变更
- 入口页面：后台自动 / 手动“立即同步”
- 触发点：同步引擎 pull
- 前端文件：`frontend/src/platform/web/sync_transfer.ts`、`apply.ts`、`merge.ts`
- 前端函数或事件：`pullAll()` → `GET /api/sync/pull?since=` → `applyRemote()`
- API/后端入口：`GET /api/sync/pull`
- 后端核心文件：`server/internal/httpapi/sync_handler.go`、`server/internal/store/postgres/sync.go`
- 数据影响：IndexedDB 各实体仓库与 `meta` 游标
- 状态变化：本地实体更新/删除；同步状态与最后同步时间刷新
- 关联功能：WEB_SYNC_PUSH_001、SYNC_PULL_001
- 风险等级：高
- 验证方式：`merge.test.ts` 覆盖远端较新/本地待推送/墓碑/硬删除；真实服务端刷新后数据保持（已实测）

## WEB_OFFLINE_QUEUE_001
- FLOW_ID：WEB_OFFLINE_QUEUE_001
- 功能名称：Web 端离线操作入队与恢复同步
- 入口页面：断网状态下任意写操作
- 触发点：实体写入后追加 outbox；`online` 事件恢复
- 前端文件：`frontend/src/platform/web/outbox.ts`、`sync.ts`、`session.ts`
- 前端函数或事件：`enqueue()`、`online` 监听、退避定时器
- API/后端入口：恢复后 `POST /api/sync/push`
- 后端核心文件：`server/internal/httpapi/sync_handler.go`
- 数据影响：IndexedDB `outbox` 与实体；服务端 `entities`
- 状态变化：同步状态 offline → syncing → idle；待同步数显示
- 关联功能：WEB_SYNC_PUSH_001、WEB_SYNC_PULL_001
- 风险等级：高
- 验证方式：无头 Chrome 断网创建任务（outbox=1、push 次数不变），恢复网络后自动推送并清零（子 Agent mock 实测）；真实服务端断网路径待人工复核

## WEB_SETTINGS_001
- FLOW_ID：WEB_SETTINGS_001
- 功能名称：Web 端设置读写与桌面专属项隐藏
- 入口页面：`/settings/:section`
- 触发点：设置项修改/恢复默认
- 前端文件：`frontend/src/views/settings/SettingsView.vue`、`frontend/src/platform/web/schema.ts`、`settings-schema.json`、`../stores/settings.ts`
- 前端函数或事件：`settings.set()` → IndexedDB `settings`；synced scope 写 outbox
- API/后端入口：同步协议 `setting` 实体
- 后端核心文件：`app/sync/engine.go`、`server/internal/httpapi/sync_handler.go`
- 数据影响：IndexedDB `settings`；跨设备设置进入 `entities`
- 状态变化：界面即时生效；桌面专属分类（启动/窗口/快捷键/数据/更新）隐藏
- 关联功能：SETTINGS_SAVE_001、WEB_SYNC_PUSH_001
- 风险等级：中
- 验证方式：schema 由 `go run ./tools/gen-web-schema` 生成 94 项；无头 Chrome 访问 `#/settings/launch` 自动回退 `#/settings/general`，导航仅显示 8 个 Web 可用分类（已实测）