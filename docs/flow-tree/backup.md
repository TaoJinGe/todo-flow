# FLOW_TREE —— 备份 / 恢复 / 数据维护

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_data.md`（备份与恢复、数据维护与诊断）。
> 覆盖页面：`/settings/data`（存储信息、备份、导入导出、维护）。
> 事实来源：`frontend/src/views/settings/SettingsData.vue`、`frontend/src/components/settings/{BackupList,DataMaintenance}.vue`、`app/service/backup_service.go`、`app/backup/backup.go`、`app/db/*.go`。
> 约定：备份是 SQLite 文件级快照；恢复会替换整个数据库文件；诊断/缓存不触碰业务表。本文件 ≤300 行。

## BACKUP_CREATE_001
- FLOW_ID：BACKUP_CREATE_001
- 功能名称：手动创建本地数据库备份
- 入口页面：`/settings/data` 的“立即备份”。
- 触发点：点击“立即备份”。
- 前端文件：`frontend/src/views/settings/SettingsData.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`backupNow()` → `platform.backup.backupNow()` → `load()` 刷新信息与备份列表。
- API/后端入口：Wails `BackupService.BackupNow()`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/backup.go`（`Snapshot`/`Prune`/`Dir`）、`app/db/db.go`。
- 数据影响：用 `VACUUM INTO` 在备份目录生成 `todoflow-YYYYMMDD-HHmmss.db`；写 `sync_state.last_backup`；按 `data.backupKeep` 清理旧备份；不修改业务表。
- 状态变化：`backups` 列表刷新、`info.lastBackupAt` 更新；toast “备份完成: 文件名”；`hub.Notify` 推送应用内提示；备份目录不可写时报错。
- 关联功能：BACKUP_RESTORE_001、BACKUP_VERIFY_001、BACKUP_AUTO_001、BACKUP_DIR_001。
- 风险等级：中
- 验证方式：点击“立即备份”，断言备份目录新增 `.db` 文件、`sync_state.last_backup` 更新、列表出现该文件；连续备份断言文件名不覆盖；把 `data.backupKeep=2` 后连续备份 3 次断言只保留 2 个。

## BACKUP_RESTORE_001
- FLOW_ID：BACKUP_RESTORE_001
- 功能名称：用备份文件恢复整个本地数据库
- 入口页面：`/settings/data` 的备份列表“恢复”。
- 触发点：点击“恢复” → 危险确认对话框 → 确认。
- 前端文件：`frontend/src/views/settings/SettingsData.vue`、`frontend/src/components/settings/BackupList.vue`、`frontend/src/stores/ui.ts`。
- 前端函数或事件：`restore(path)` → `ui.askConfirm` → `platform.backup.restore(path)` → `load()`。
- API/后端入口：Wails `BackupService.RestoreBackup(path)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/backup.go`（`Restore`/`Verify`/`copyReplace`）、`app/db/db.go`（`Close`/`Reopen`）。
- 数据影响：先校验备份，再自动快照当前库；关闭数据库 → 用备份覆盖 `todoflow.db` → 删除 `-wal`/`-shm` → 重新打开；所有表（`tasks`/`lists`/`tags`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions`/`settings` 等）替换为备份时点内容。
- 状态变化：`info`/`backups` 重新加载；`tasks:changed`/`lists:changed`/`tags:changed` 广播，前端刷新列表、清单、标签；恢复前快照保留；失败时尝试重新打开原库并报错。
- 关联功能：BACKUP_CREATE_001、BACKUP_VERIFY_001、SYNC_PULL_001、DATA_INTEGRITY_001。
- 风险等级：高
- 验证方式：运行 `go test ./app/backup -run TestSnapshotAndRestore`；界面创建备份 → 修改数据 → 恢复该备份，断言任务/清单回到备份时点、恢复前自动生成新备份、`sync_state` 与设置同步恢复；用损坏文件恢复断言失败且原库仍可打开。

## BACKUP_VERIFY_001
- FLOW_ID：BACKUP_VERIFY_001
- 功能名称：校验备份文件是否可用
- 入口页面：`/settings/data` 的备份列表“校验”。
- 触发点：点击“校验”。
- 前端文件：`frontend/src/views/settings/SettingsData.vue`、`frontend/src/components/settings/BackupList.vue`。
- 前端函数或事件：`verify(path)` → `platform.backup.verify(path)`；成功/失败 toast。
- API/后端入口：Wails `BackupService.VerifyBackup(path)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/backup.go`（`Verify`）、`app/db/db.go`（`OpenReadOnly`/`IntegrityCheck`）。
- 数据影响：只读打开备份文件，执行完整性检查并确认存在 `tasks` 表；不修改备份或当前库、不产生 `changes`。
- 状态变化：`busy='verify'` 切换、成功/失败 toast；列表内容不变。
- 关联功能：BACKUP_CREATE_001、BACKUP_RESTORE_001。
- 风险等级：低
- 验证方式：点击正常备份“校验”断言成功 toast；手动截断/改坏备份文件后校验断言失败提示“备份文件完整性检查失败/无法打开”；确认当前 `todoflow.db` 未被修改。

## BACKUP_AUTO_001
- FLOW_ID：BACKUP_AUTO_001
- 功能名称：按周期自动备份
- 入口页面：`/settings/data` 的“自动备份/间隔/保留数量”设置；应用启动后台任务。
- 触发点：应用启动 2 秒后 `AutoBackupIfDue`；`data.autoBackup=true` 且距上次备份超过 `data.backupIntervalHours`。
- 前端文件：`frontend/src/views/settings/SettingsData.vue`、`frontend/src/components/settings/SettingToggle.vue`、`SettingNumber.vue`。
- 前端函数或事件：设置保存走 `SETTINGS_SAVE_001`；自动备份本身无前端按钮。
- API/后端入口：`main.go` 启动 goroutine → `BackupService.AutoBackupIfDue()`。
- 后端核心文件：`main.go`、`app/service/backup_service.go`、`app/backup/backup.go`（`AutoBackupIfDue`/`Snapshot`）。
- 数据影响：生成备份文件、写 `sync_state.last_backup`、按 `data.backupKeep` 清理；读 `settings` 的 `data.autoBackup`/`backupIntervalHours`/`backupKeep`；不修改业务表。
- 状态变化：启动后若到期则生成备份；失败通过 `hub.Notify("自动备份失败: ...")` 提示；`info.lastBackupAt` 更新。
- 关联功能：BACKUP_CREATE_001、SETTINGS_SAVE_001、BACKUP_DIR_001。
- 风险等级：中
- 验证方式：设置 `data.autoBackup=true`、间隔 1 小时，把 `sync_state.last_backup` 改为 2 小时前并重启应用，断言启动后新增备份；把 last_backup 改为当前时间重启，断言不新增；关闭自动备份后重复断言不新增。

## BACKUP_DIR_001
- FLOW_ID：BACKUP_DIR_001
- 功能名称：修改或重置备份目录
- 入口页面：`/settings/data` 的“备份目录”。
- 触发点：点击“更改备份目录”选择文件夹；“恢复默认目录”。
- 前端文件：`frontend/src/views/settings/SettingsData.vue`、`frontend/src/components/settings/useSettingControls.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`changeBackupDir()` → `platform.desktop.pickFolder()` → `save('data.backupDir', dir)` → `load()`；`resetBackupDir()` → `save('data.backupDir','')`。
- API/后端入口：Wails `DesktopService.PickFolder`、`SettingsService.SetMany`。
- 后端核心文件：`app/service/desktop_service.go`、`app/backup/backup.go`（`Dir`）、`app/store/settings.go`、`app/settings/schema.go`。
- 数据影响：写 `settings.data.backupDir`（ScopeLocal，不写 `changes`）；后续备份/列表/恢复使用新目录；重置为空时回到 `<数据目录>/backups`。
- 状态变化：`info.backupDir` 与 `backups` 列表刷新；取消选择不改变设置；目录不可写时备份失败提示。
- 关联功能：BACKUP_CREATE_001、BACKUP_AUTO_001、BACKUP_RESTORE_001。
- 风险等级：中
- 验证方式：选择新目录后断言 `settings.data.backupDir` 更新、`info.backupDir` 与新目录一致、备份文件写入新目录；点“恢复默认目录”断言设置值为空、目录回到 `<数据目录>/backups`；取消文件选择断言设置不变。

## DATA_INTEGRITY_001
- FLOW_ID：DATA_INTEGRITY_001
- 功能名称：执行 SQLite 完整性检查
- 入口页面：`/settings/data` 的“完整性检查”。
- 触发点：点击“检查”。
- 前端文件：`frontend/src/components/settings/DataMaintenance.vue`。
- 前端函数或事件：`checkIntegrity()` → `platform.backup.integrity()`；结果写入 `integrityText` 并 toast。
- API/后端入口：Wails `BackupService.IntegrityCheck()`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/backup.go`（`IntegrityCheck`）、`app/db/db.go`（`IntegrityCheck`）。
- 数据影响：只读执行 `PRAGMA integrity_check` 与 `PRAGMA foreign_key_check`；不写库、不产生 `changes`。
- 状态变化：`busy='integrity'`、`integrityText` 更新；结果以 `ok` 开头时成功 toast，否则失败 toast 并展示详情。
- 关联功能：BACKUP_VERIFY_001、DATA_DIAGNOSTICS_001。
- 风险等级：低
- 验证方式：点击“检查”断言返回 `ok` 并成功 toast；在测试库制造外键违规断言返回“存在外键违规”；检查前后 `changes` 数量不变。

## DATA_DIAGNOSTICS_001
- FLOW_ID：DATA_DIAGNOSTICS_001
- 功能名称：导出脱敏诊断日志
- 入口页面：`/settings/data` 的“导出诊断”。
- 触发点：点击“诊断”。
- 前端文件：`frontend/src/components/settings/DataMaintenance.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`exportDiagnostics()` → `platform.backup.diagnostics()` → `platform.desktop.openPath(path)`；toast 显示路径。
- API/后端入口：Wails `BackupService.Diagnostics()`。
- 后端核心文件：`app/service/backup_service.go`（`Diagnostics`/`safeSettings`）、`app/backup/backup.go`（`SchemaVersion`/`EntityCounts`）。
- 数据影响：读取 `tasks`/`lists`/`tags`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions` 计数与 `settings`（脱敏）；在数据目录写 `diagnostics-YYYYMMDD-HHmmss.json`；不写数据库。
- 状态变化：`busy='diagnostics'`、toast 路径、系统文件管理器打开该文件；失败提示错误。
- 关联功能：DATA_INTEGRITY_001、ABOUT_INFO_001、SETTINGS_SAVE_001。
- 风险等级：低
- 验证方式：点击“诊断”断言生成 JSON 文件并自动打开；检查文件不含 token/密码/`sync.serverURL`，包含各表计数；比对 `EntityCounts` 与数据库实际行数一致。

## DATA_CACHE_CLEAR_001
- FLOW_ID：DATA_CACHE_CLEAR_001
- 功能名称：清理本地缓存目录
- 入口页面：`/settings/data` 的“清理缓存”。
- 触发点：点击“清理缓存”。
- 前端文件：`frontend/src/components/settings/DataMaintenance.vue`、`frontend/src/components/settings/settingsFormat.ts`。
- 前端函数或事件：`clearCache()` → `platform.backup.clearCache()`；toast 显示释放字节数。
- API/后端入口：Wails `BackupService.ClearCache()`。
- 后端核心文件：`app/service/backup_service.go`（`ClearCache`）。
- 数据影响：删除 `<数据目录>/cache`；不触碰 `tasks`/`attachments`/`settings`/`todoflow.db` 或备份；目录不存在时返回 0。
- 状态变化：`busy='cache'`、成功 toast 释放大小；缓存目录随后不存在；业务数据与 `changes` 不变。
- 关联功能：BACKUP_CREATE_001、DATA_DIAGNOSTICS_001。
- 风险等级：中
- 验证方式：在 `<数据目录>/cache` 放入测试文件后点击“清理缓存”，断言目录被删除、toast 显示释放大小、任务/附件/备份仍在；再次点击断言返回 0 且不报错。