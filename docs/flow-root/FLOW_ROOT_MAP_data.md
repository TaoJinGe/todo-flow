# FLOW_ROOT_MAP_data —— 备份恢复 / 导入导出 / 更新 / 同步 / 账号 / 设备

> 范围：桌面客户端的数据安全与跨端能力：本地备份与恢复、JSON/CSV/ICS 导入导出、软件更新、同步账号、推送拉取、设备管理、关于信息。
> 事实来源：`frontend/src/views/settings/Settings{Data,Sync,Update,About}.vue`、`frontend/src/components/settings/**`、`app/service/**`、`app/backup/**`、`app/sync/**`、`app/update/**`、`server/internal/**`。
> 使用方式：先按“功能域”定位本文件条目，再进入对应 `FLOW_TREE` 按 `FLOW_ID` 查触发点、前端函数、后端入口、数据与状态变化。
> 约束：本文件只做功能域导航，不写完整链路；`FLOW_ID` 的唯一定义在 `/docs/flow-tree/*.md`。本文件 ≤300 行。

## 备份与恢复
- 功能域：手动备份、备份列表、校验备份、恢复备份、自动备份、备份目录、存储信息。
- 功能范围说明：`BackupService.BackupNow` 用 `VACUUM INTO` 生成一致性 SQLite 快照；恢复前自动再备份当前库，校验通过后替换数据库文件并重新打开；启动 2 秒后按周期自动备份。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/backup.md`
- 主要入口页面：`/settings/data`。
- 高影响提示：写备份文件与 `sync_state.last_backup`；恢复会替换整个 `todoflow.db`（`tasks`/`lists`/`tags`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions`/`settings` 等全部数据），风险高，必须保留恢复前快照。
- 关联 FLOW_ID：BACKUP_CREATE_001、BACKUP_RESTORE_001、BACKUP_VERIFY_001、BACKUP_AUTO_001、BACKUP_DIR_001。

## 数据维护与诊断
- 功能域：SQLite 完整性检查、脱敏诊断日志、缓存清理。
- 功能范围说明：完整性检查执行 `PRAGMA integrity_check` 与外键检查；诊断日志写 `<数据目录>/diagnostics-*.json`，只含非敏感设置；缓存清理删除 `<数据目录>/cache`。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/backup.md`
- 主要入口页面：`/settings/data` 的“维护”区。
- 高影响提示：完整性检查只读；诊断日志写文件但不含 token/密码/同步地址；缓存清理删除本地缓存目录，不碰业务表。
- 关联 FLOW_ID：DATA_INTEGRITY_001、DATA_DIAGNOSTICS_001、DATA_CACHE_CLEAR_001。

## 导入导出
- 功能域：全量 JSON、任务 CSV、日历 ICS 导出；JSON、滴答清单 CSV、ICS 导入（先预览后应用）。
- 功能范围说明：导出前选择保存路径；导入按扩展名分派，`apply=false` 只统计预览，`apply=true` 先自动备份再事务写入；JSON 只导入 synced 作用域设置。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/transfer.md`
- 主要入口页面：`/settings/data` 的“导入导出”区；导入预览弹层。
- 高影响提示：导出读全量业务表；导入写 `lists`/`tags`/`tasks`/`task_tags`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions`/`settings`，应用前自动备份，重复数据按主键/唯一索引跳过。
- 关联 FLOW_ID：EXPORT_JSON_001、EXPORT_CSV_001、EXPORT_ICS_001、IMPORT_JSON_001、IMPORT_CSV_001、IMPORT_ICS_001。

## 同步账号
- 功能域：登录、注册、退出、立即同步、自动同步、测试连接、同步状态。
- 功能范围说明：登录/注册先探测 `/api/health`，成功后保存 token 到平台凭据、写 `sync.*` 设置与 `sync_state.device_id`，登录后后台推送再拉取；退出只清本地凭据与 `sync.enabled`。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/sync.md`
- 主要入口页面：`/settings/sync`；顶栏同步按钮；侧栏同步状态；托盘“同步”。
- 高影响提示：凭据写 `secrets.json`（Windows DPAPI），设置写 `settings`，游标写 `sync_state.sync_cursor`；推送标记 `changes.synced=1`，拉取直接写业务表且不回写 outbox；服务端写 `users`/`devices`/`entities`/`sync_mutations`。
- 关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_LOGOUT_001、SYNC_PUSH_001、SYNC_PULL_001、SYNC_NOW_001、SYNC_AUTOSYNC_001、SYNC_TEST_001、SYNC_DEVICES_001。

## 设备管理
- 功能域：同步设备列表展示与吊销。
- 功能范围说明：已登录后读取 `/api/devices`，展示设备名、平台、最后活跃、当前设备/已吊销标记；可吊销非当前、未吊销设备。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/sync.md`
- 主要入口页面：`/settings/sync` 的“设备”区。
- 高影响提示：读服务端 `devices`；吊销写 `devices.revoked=true` 并使该设备 token 失效，风险高；当前设备不可吊销。
- 关联 FLOW_ID：SYNC_DEVICES_001、DEVICE_REVOKE_001。

## 软件更新
- 功能域：版本读取、检查更新、下载、安装、启动/每日自动检查、打开发布页、签名状态。
- 功能范围说明：检查 GitHub Releases 最新版本并按平台/架构选择安装包；下载到 `<数据目录>/updates/` 并校验 `SHA256SUMS.txt`；安装启动 `.exe/.msi/.dmg/.AppImage/.deb`，压缩包打开所在目录；未配置签名公钥时如实显示不可用。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/updater.md`
- 主要入口页面：`/settings/update`；托盘“检查更新”；`/settings/general` 的启动检查开关。
- 高影响提示：写下载文件与 `settings`（`update.autoCheck`/`update.autoDownload`/`general.checkUpdateOnStart`）；安装会启动外部安装程序，风险高；不修改用户业务数据。
- 关联 FLOW_ID：UPDATE_CHECK_001、UPDATE_DOWNLOAD_001、UPDATE_INSTALL_001、UPDATE_AUTO_001、UPDATE_RELEASES_001、UPDATE_SIGNATURE_001。

## 关于
- 功能域：应用与构建信息展示、仓库/发布/问题/许可证链接、跳转更新页。
- 功能范围说明：读取 `DesktopService.Info` 展示应用名、版本、平台、数据库版本、数据目录；通过系统浏览器打开外部链接。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/about.md`
- 主要入口页面：`/settings/about`；侧栏底部“关于”。
- 高影响提示：只读，不写数据库；外部链接经 `DesktopService.OpenURL` 由系统浏览器打开。
- 关联 FLOW_ID：ABOUT_INFO_001、ABOUT_LINK_001。