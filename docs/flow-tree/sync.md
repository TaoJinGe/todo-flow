# FLOW_TREE —— 同步 / 账号 / 设备

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_data.md`（同步账号、设备管理）。
> 覆盖页面：`/settings/sync`；顶栏同步按钮；侧栏同步状态；托盘“同步”。
> 事实来源：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/{SyncAccountForm,SyncStatusPanel,SyncDeviceList}.vue`、`frontend/src/stores/sync.ts`、`app/service/sync_service.go`、`app/sync/{engine,client,auto,protocol}.go`、`server/internal/{httpapi,service,store/postgres,synclogic}/**`。
> 约定：桌面端经 Wails 绑定；服务端 HTTP 入口统一 `/api/*`；token 存平台凭据，不写日志。本文件 ≤300 行。

## SYNC_LOGIN_001
- FLOW_ID：SYNC_LOGIN_001
- 功能名称：登录自建同步服务器账号
- 入口页面：`/settings/sync` 的账号表单；托盘“同步”仅触发同步，不登录。
- 触发点：填写服务器地址/邮箱/密码/设备名 → “登录”。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SyncAccountForm.vue`、`frontend/src/stores/sync.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`onSubmit({mode:'login'})` → `syncStore.login()` → `platform.sync.login()`；成功后 `settings.load()`、`loadDevices()`。
- API/后端入口：Wails `SyncService.Login` → `sync.Engine.Login` → `POST /api/auth/login`。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/engine.go`（`Login`/`persistAuth`）、`app/sync/client.go`、`app/platform/secret.go`；`server/internal/httpapi/auth_handler.go`、`server/internal/service/auth.go`、`server/internal/store/postgres/{users,devices}.go`。
- 数据影响：本地写 `settings` 的 `sync.enabled/serverURL/email/deviceName`，凭据写 `secrets.json` 的 `sync.access_token`/`sync.refresh_token`，`sync_state.device_id`；服务端写 `users`/`devices`。
- 状态变化：`sync.status.enabled/loggedIn/serverUrl/account/deviceName` 更新；登录后 `StartAuto()` 并后台 `SyncNow()`；失败时表单显示错误，不写凭据。
- 关联功能：SYNC_REGISTER_001、SYNC_PUSH_001、SYNC_PULL_001、SYNC_DEVICES_001、SYNC_LOGOUT_001。
- 风险等级：高
- 验证方式：运行 `cd server && go test ./internal/httpapi -run TestRegisterLoginRefreshLogout`；UI 登录本地服务，断言 `sync.status.loggedIn=true`、`settings` 的 sync 键写入、`sync_state.device_id` 非空、`secrets.json` 存在（禁止打印 token）；错误密码断言失败且无凭据写入。

## SYNC_REGISTER_001
- FLOW_ID：SYNC_REGISTER_001
- 功能名称：注册自建同步服务器账号并登录
- 入口页面：`/settings/sync` 的账号表单。
- 触发点：填写服务器地址/邮箱/密码/设备名 → “注册”。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SyncAccountForm.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`onSubmit({mode:'register'})` → `syncStore.register()` → `platform.sync.register()`；成功后 `settings.load()`、`loadDevices()`。
- API/后端入口：Wails `SyncService.Register` → `sync.Engine.Register` → `POST /api/auth/register`。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/engine.go`（`Register`/`persistAuth`）、`app/sync/client.go`；`server/internal/httpapi/auth_handler.go`、`server/internal/service/auth.go`、`server/internal/httpapi/validate.go`。
- 数据影响：本地写 sync 设置、`secrets.json`（注册响应当前只有 accessToken，refreshToken 为空，见报告）、`sync_state.device_id`；服务端写 `users`/`devices`；注册受服务端 `allowRegistration` 开关限制。
- 状态变化：`sync.status.loggedIn=true`；自动同步启动并后台首次同步；重复邮箱返回 `email_taken`；注册关闭返回 `registration_disabled`。
- 关联功能：SYNC_LOGIN_001、SYNC_PUSH_001、SYNC_DEVICES_001。
- 风险等级：高
- 验证方式：运行 `cd server && go test ./internal/httpapi -run 'TestRegisterLoginRefreshLogout|TestRegisterValidationAndDuplicateEmail|TestRegistrationCanBeDisabled'`；UI 注册新邮箱断言成功、服务端 `users`/`devices` 新增、本地 `sync_state.device_id` 非空；重复邮箱断言失败提示；注册后检查 refresh token 行为（当前为空，见报告）。

## SYNC_LOGOUT_001
- FLOW_ID：SYNC_LOGOUT_001
- 功能名称：退出同步账号
- 入口页面：`/settings/sync` 已登录状态的“退出登录”。
- 触发点：点击“退出登录”→ 危险确认。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`logout()` → `ui.askConfirm` → `syncStore.logout()` → `platform.sync.logout()`；随后 `settings.load()`。
- API/后端入口：Wails `SyncService.Logout` → `sync.Engine.Logout`（当前不调用服务端 `/api/auth/logout`，见报告）。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/engine.go`（`Logout`）、`app/platform/secret.go`、`app/store/settings.go`。
- 数据影响：清空 `secrets.json` 的 access/refresh token，`sync_state.device_id=''`，`settings.sync.enabled=false`；本地业务表保留；服务端 `devices` 对应设备被吊销。
- 状态变化：`sync.status.loggedIn=false`、`enabled=false`、`state=idle`；`sync.devices=[]`；自动同步循环因 `sync.enabled=false` 停止；UI 回到未登录表单。
- 关联功能：SYNC_LOGIN_001、DEVICE_REVOKE_001、SYNC_AUTOSYNC_001。
- 风险等级：高
- 验证方式：登录后退出，断言 `sync.status.loggedIn=false`、`secrets.json` token 为空、`sync.enabled=false`、本地任务仍在；断言服务端 `devices` 该设备 `revoked=true`；重新登录断言生成新设备记录。

## SYNC_PUSH_001
- FLOW_ID：SYNC_PUSH_001
- 功能名称：推送本地 outbox 变更到服务端
- 入口页面：手动同步按钮、自动同步循环。
- 触发点：`SyncNow` 的推送阶段；本地 `changes` 中存在 `synced=0`。
- 前端文件：`frontend/src/stores/sync.ts`、`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/layout/TopBar.vue`。
- 前端函数或事件：`syncStore.syncNow()` → `platform.sync.syncNow()` → `SyncService.SyncNow`。
- API/后端入口：`sync.Engine.push` → `POST /api/sync/push`。
- 后端核心文件：`app/sync/engine.go`（`push`/`changeTimestamp`）、`app/store/changes.go`（`Pending`/`MarkSynced`）；`server/internal/httpapi/sync_handler.go`（`Push`/`buildMutation`）、`server/internal/service/sync.go`、`server/internal/store/postgres/sync.go`、`server/internal/synclogic/decide.go`。
- 数据影响：本地读 `changes`（每批 100）并写 `synced=1`；服务端写 `entities`（JSONB 快照 + seq）与 `sync_mutations`（幂等 ID）；冲突时用服务端 payload 覆盖本地实体。
- 状态变化：`sync.status.state='syncing'` → `idle`/`error`、`pendingChanges` 减少、`lastSyncAt`（拉取成功后）更新；冲突采纳服务端版本并重新加载业务数据。
- 关联功能：SYNC_PULL_001、SYNC_NOW_001、SYNC_AUTOSYNC_001、TASK_UPDATE_001。
- 风险等级：高
- 验证方式：运行 `cd server && go test ./internal/httpapi -run 'TestPushIdempotencyConflictAndTombstone|TestPushCursorWithMultipleMutations|TestPushRejectsInvalidRequests'`；UI 修改任务后同步，断言 `changes.synced=1`、服务端 `entities`/`sync_mutations` 新增、`sync.status.pendingChanges=0`；制造旧 `updatedAt` 冲突断言服务端版本胜出。

## SYNC_PULL_001
- FLOW_ID：SYNC_PULL_001
- 功能名称：按游标拉取服务端增量并写入本地
- 入口页面：手动同步按钮、自动同步循环、登录后首次同步。
- 触发点：`SyncNow` 的拉取阶段；`sync_state.sync_cursor` 之后存在新 `seq`。
- 前端文件：`frontend/src/stores/sync.ts`、`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SyncStatusPanel.vue`。
- 前端函数或事件：`syncStore.syncNow()` → `platform.sync.syncNow()`；状态事件 `sync:status` 更新面板。
- API/后端入口：`sync.Engine.pull` → `GET /api/sync/pull?since=<seq>&limit=500`。
- 后端核心文件：`app/sync/engine.go`（`pull`/`getCursor`/`setCursor`）、`app/store/sync_apply.go`（`Apply`）；`server/internal/httpapi/sync_handler.go`（`Pull`）、`server/internal/httpapi/pull_params.go`、`server/internal/service/sync.go`、`server/internal/store/postgres/sync.go`。
- 数据影响：读服务端 `entities`（`seq > since`、按用户隔离）；本地写 `tasks`/`lists`/`tags`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions`/`settings`，写 `sync_state.sync_cursor`；**不写 `changes`**，避免回环；`hard=true` 墓碑硬删除，普通墓碑软删除。
- 状态变化：`sync.status.lastSyncAt` 更新、`tasks:changed` 触发列表/日历/四象限刷新；`sync.status.state` 回到 idle；拉取失败保留游标并进入 error/退避。
- 关联功能：SYNC_PUSH_001、SYNC_NOW_001、BACKUP_RESTORE_001、TASK_UPDATE_001。
- 风险等级：高
- 验证方式：运行 `cd server && go test ./internal/httpapi -run 'TestPullPaginationAndUserIsolation|TestMutationIDsAreScopedPerUser'`；两台设备登录同一账号，A 修改任务并同步，B 同步后断言任务更新、`sync_state.sync_cursor` 增大、`changes` 无新增；B 本地有未推送变更时断言不被远端覆盖。

## SYNC_NOW_001
- FLOW_ID：SYNC_NOW_001
- 功能名称：立即执行一次推送 + 拉取
- 入口页面：`/settings/sync`“立即同步”；顶栏同步按钮；托盘“同步”。
- 触发点：点击同步按钮；托盘菜单“同步”；登录/注册后的后台首次同步。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/layout/TopBar.vue`、`frontend/src/components/layout/AppSidebar.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`syncNow()` → `syncStore.syncNow()`（`busy` 防重入）→ `platform.sync.syncNow()`；托盘由 `desktop.OnSync` 直接调用 Go 端。
- API/后端入口：Wails `SyncService.SyncNow()` → `sync.Engine.SyncNow()` → push + pull。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/engine.go`（`SyncNow`）、`main.go`（`OnSync`）、`app/platform/tray.go`。
- 数据影响：写 `changes.synced`、`sync_state.sync_cursor/last_sync`；按 push/pull 结果写服务端 `entities`/`sync_mutations` 与本地业务表。
- 状态变化：`sync.status.state='syncing'` 防并发，成功回 `idle` 并刷新 `lastSyncAt/pendingChanges`；失败置 `error` 并保留 `lastError`；`sync.busy` 控制按钮 loading。
- 关联功能：SYNC_PUSH_001、SYNC_PULL_001、SYNC_AUTOSYNC_001、TRAY_MENU_001。
- 风险等级：高
- 验证方式：UI 点“立即同步”，断言按钮进入 loading、`sync.status.lastSyncAt` 更新、`pendingChanges=0`；同步中再次点击断言不会并发（busy/“同步正在进行中”）；断网同步断言 `state=error` 且本地 outbox 保留。

## SYNC_AUTOSYNC_001
- FLOW_ID：SYNC_AUTOSYNC_001
- 功能名称：按间隔自动同步并在失败时退避
- 入口页面：`/settings/sync` 的“自动同步/间隔秒数”。
- 触发点：`StartAuto` 后台循环；`sync.enabled=true`、`sync.autoSync=true`、存在 access token。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SettingToggle.vue`、`SettingNumber.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`setAutoSync(enabled, seconds)` → `platform.sync.setAutoSync()` → `SyncService.SetAutoSync`；设置保存同时更新 `sync.autoSync`/`sync.intervalSeconds`。
- API/后端入口：Wails `SyncService.SetAutoSync`；后台 `sync.Engine.StartAuto`。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/auto.go`、`app/sync/engine.go`（`SyncNow`）、`app/store/settings.go`。
- 数据影响：写 `settings.sync.autoSync`/`sync.intervalSeconds`（ScopeLocal）；每次自动同步写 `changes`/`sync_state`/业务表；不新增表。
- 状态变化：循环在禁用时每 20 秒检查；间隔最小 30 秒；失败指数退避 20s→40s→80s→160s→300s 上限；成功后恢复间隔；`sync.status.state` 随每次同步变化。
- 关联功能：SYNC_NOW_001、SETTINGS_SAVE_001、SYNC_LOGIN_001。
- 风险等级：高
- 验证方式：开启自动同步并把间隔设为 30 秒，修改任务后等待 ≤60 秒，断言 `changes.synced=1`、`sync.status.lastSyncAt` 更新；关闭自动同步后修改任务等待断言不再同步；断网后观察 `state=error` 且重试间隔递增。

## SYNC_DEVICES_001
- FLOW_ID：SYNC_DEVICES_001
- 功能名称：加载当前账号的设备列表
- 入口页面：`/settings/sync` 的“设备”区。
- 触发点：已登录页面挂载；点击刷新；登录/注册成功后。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SyncDeviceList.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`loadDevices()` → `syncStore.loadDevices()` → `platform.sync.devices()`；`refreshStatus()`。
- API/后端入口：Wails `SyncService.Devices()` → `sync.Engine.Devices()` → `GET /api/devices`。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/engine.go`（`Devices`）、`app/sync/client.go`；`server/internal/httpapi/device_handler.go`（`List`）、`server/internal/service/device.go`、`server/internal/store/postgres/devices.go`。
- 数据影响：只读服务端 `devices`（id/name/platform/created_at/last_seen_at/revoked）；不写本地数据库。
- 状态变化：`sync.devices` 更新、`devicesLoading` 切换；当前设备显示“当前设备”，已吊销显示“已吊销”；加载失败 toast。
- 关联功能：SYNC_LOGIN_001、DEVICE_REVOKE_001、SYNC_NOW_001。
- 风险等级：低
- 验证方式：运行 `cd server && go test ./internal/httpapi -run TestDeviceIsolationAndRevocation`；登录后进入 `/settings/sync` 断言设备列表含本机、名称/平台/最后活跃正确；服务端返回 `{"devices":[...]}`，客户端已按包裹结构解码并映射到 `sync.devices`。

## DEVICE_REVOKE_001
- FLOW_ID：DEVICE_REVOKE_001
- 功能名称：吊销其他同步设备
- 入口页面：`/settings/sync` 设备列表的“吊销”。
- 触发点：点击非当前、未吊销设备的“吊销”→ 危险确认。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SyncDeviceList.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`revoke(id)` → `ui.askConfirm` → `syncStore.revokeDevice(id)` → `loadDevices()`。
- API/后端入口：Wails `SyncService.RevokeDevice` → `sync.Engine.RevokeDevice` → `DELETE /api/devices/{id}`。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/engine.go`；`server/internal/httpapi/device_handler.go`（`Delete`）、`server/internal/service/device.go`（`Revoke`）、`server/internal/store/postgres/devices.go`。
- 数据影响：写服务端 `devices.revoked=true`；被吊销设备的 token 立即失效（鉴权中间件校验设备未吊销）；不写本地业务表。
- 状态变化：设备行变为“已吊销”、吊销按钮消失；被吊销设备下次请求返回未授权；当前设备不可吊销。
- 关联功能：SYNC_DEVICES_001、SYNC_LOGIN_001、SYNC_LOGOUT_001。
- 风险等级：高
- 验证方式：运行 `cd server && go test ./internal/httpapi -run TestDeviceIsolationAndRevocation`；UI 吊销第二台设备，断言其 `revoked=true`、该设备再同步返回 401；尝试吊销当前设备断言按钮不存在；吊销不存在/他人设备断言 404。

## SYNC_TEST_001
- FLOW_ID：SYNC_TEST_001
- 功能名称：测试同步服务器连接
- 入口页面：`/settings/sync` 账号表单“测试连接”。
- 触发点：点击“测试连接”。
- 前端文件：`frontend/src/views/settings/SettingsSync.vue`、`frontend/src/components/settings/SyncAccountForm.vue`、`frontend/src/stores/sync.ts`。
- 前端函数或事件：`onTest(serverUrl)` → `syncStore.testConnection()` → `platform.sync.testConnection()`。
- API/后端入口：Wails `SyncService.TestConnection()` → `sync.NewClient(url).Health()` → `GET /api/health`。
- 后端核心文件：`app/service/sync_service.go`、`app/sync/client.go`；`server/internal/httpapi/health_handler.go`、`server/internal/httpapi/router.go`。
- 数据影响：不写 `settings`/`sync_state` 或业务表；不保存地址或凭据；只发 HTTP 健康检查。
- 状态变化：`busy`/`error` 切换；成功 toast “连接正常”；失败显示“无法连接同步服务”及原因；空地址提示“请填写服务器地址”。
- 关联功能：SYNC_LOGIN_001、SYNC_REGISTER_001。
- 风险等级：低
- 验证方式：运行 `cd server && go test ./internal/httpapi -run TestHealthEndpoint`；UI 输入可用地址断言成功 toast、`GET /api/health` 返回 `{"status":"ok"}`；输入不可达地址断言失败提示；空地址断言前端拦截。