# FLOW_TREE —— 导入 / 导出

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_data.md`（导入导出）。
> 覆盖页面：`/settings/data` 的“导入导出”区与导入预览弹层。
> 事实来源：`frontend/src/components/settings/{DataTransferPanel,ImportPreviewModal}.vue`、`frontend/src/views/settings/SettingsData.vue`、`app/service/backup_service.go`、`app/backup/{export,import_json,import_csv,import_ics}.go`。
> 约定：导出只读业务表并写文件；导入先预览、应用前自动快照，再事务写入。本文件 ≤300 行。

## EXPORT_JSON_001
- FLOW_ID：EXPORT_JSON_001
- 功能名称：导出全量数据为 JSON
- 入口页面：`/settings/data` 的“导出 JSON”。
- 触发点：点击“JSON”。
- 前端文件：`frontend/src/components/settings/DataTransferPanel.vue`、`frontend/src/components/settings/settingsFormat.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`exportAs('json')` → `platform.desktop.pickSaveFile(exportName('json'))` → `platform.backup.exportTo('json', path)`；成功 toast 字节数。
- API/后端入口：Wails `DesktopService.PickSaveFile`、`BackupService.ExportTo('json', path)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/export.go`（`Collect`/`ToJSON`）、`app/store/dump.go`。
- 数据影响：读取 `lists`/`tags`/`tasks`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions`/`settings`，写用户选择的 `.json` 文件；不写数据库、不产生 `changes`。
- 状态变化：文件选择取消则无动作；导出成功 toast；文件含版本号 `ExportVersion`、应用名、导出时间与各实体数组（含 settings，可能含同步邮箱/服务器地址，需注意分享范围）。
- 关联功能：EXPORT_CSV_001、EXPORT_ICS_001、IMPORT_JSON_001、BACKUP_CREATE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/backup -run TestExportImportJSON`；界面导出 JSON，断言文件可解析、`lists/tasks/habits/focus` 数组数量与数据库一致、`settings` 存在；取消保存对话框断言不生成文件、`changes` 不变。

## EXPORT_CSV_001
- FLOW_ID：EXPORT_CSV_001
- 功能名称：导出任务为 CSV
- 入口页面：`/settings/data` 的“导出 CSV”。
- 触发点：点击“CSV”。
- 前端文件：`frontend/src/components/settings/DataTransferPanel.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`exportAs('csv')` → `platform.desktop.pickSaveFile()` → `platform.backup.exportTo('csv', path)`。
- API/后端入口：Wails `BackupService.ExportTo('csv', path)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/export.go`（`ToCSV`）。
- 数据影响：读 `lists`/`tags`/`tasks`（含子任务、标签名、清单名），写 UTF-8 BOM 的 `.csv`；不写数据库。
- 状态变化：导出成功 toast 字节数；CSV 列固定为 Folder Name/List Name/Title/Content/Is Checked/Priority/Due Date/Is All Day/Tags/Status/Created At/Completed At/Repeat Rule/parentId；取消选择无动作。
- 关联功能：EXPORT_JSON_001、EXPORT_ICS_001、IMPORT_CSV_001。
- 风险等级：中
- 验证方式：导出后用 Excel/文本打开，断言表头 14 列、行数等于任务数、完成状态与优先级映射正确、标签以逗号连接；重新导入该 CSV 断言能识别表头并预览任务数。

## EXPORT_ICS_001
- FLOW_ID：EXPORT_ICS_001
- 功能名称：导出带截止日期的任务为 ICS 日历
- 入口页面：`/settings/data` 的“导出 ICS”。
- 触发点：点击“ICS”。
- 前端文件：`frontend/src/components/settings/DataTransferPanel.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`exportAs('ics')` → `platform.desktop.pickSaveFile()` → `platform.backup.exportTo('ics', path)`。
- API/后端入口：Wails `BackupService.ExportTo('ics', path)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/export.go`（`ToICS`/`escapeICS`）。
- 数据影响：只读 `tasks`，仅导出 `due_date` 非空的任务；写 `.ics` 文件；不写数据库。
- 状态变化：成功 toast；全天任务用 `DTSTART;VALUE=DATE`，定时任务用本地时间 `DTSTART`；完成状态写 `STATUS:COMPLETED`；无日期任务被跳过。
- 关联功能：EXPORT_JSON_001、EXPORT_CSV_001、IMPORT_ICS_001、CALENDAR_LOAD_001。
- 风险等级：中
- 验证方式：导出后检查 `BEGIN:VCALENDAR`/`VEVENT` 数量等于有日期任务数、标题/备注转义正确、完成状态存在；用系统日历导入断言事件日期时间一致；无日期任务不出现。

## IMPORT_JSON_001
- FLOW_ID：IMPORT_JSON_001
- 功能名称：预览并导入全量 JSON
- 入口页面：`/settings/data` 的“导入数据”按钮；导入预览弹层。
- 触发点：点击“选择文件”→ 输入完整路径 → 预览；预览弹层“导入”。
- 前端文件：`frontend/src/components/settings/DataTransferPanel.vue`、`ImportPreviewModal.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`previewImport()`（`window.prompt` 输入路径）→ `platform.backup.importFile(path,false)`；`applyImport()` → `platform.backup.importFile(path,true)`；成功后 emit `changed`。
- API/后端入口：Wails `BackupService.ImportFile(path, apply)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/import_json.go`（`ParseJSON`/`FromJSON`）、`app/store/dump.go`。
- 数据影响：预览只解析并统计；应用前自动 `Snapshot`，事务内 `INSERT OR IGNORE` 写 `lists`/`tags`/`tasks`/`task_tags`/`reminders`/`attachments`/`habits`/`habit_logs`/`focus_sessions`，仅导入 `ScopeSynced` 设置；重复主键跳过。JSON 导入当前不逐条写 `changes`（见报告）。
- 状态变化：`preview`/`previewPath`/`applying` 更新；应用后 `tasks:changed`/`lists:changed`/`tags:changed` 广播、数据页刷新；成功 toast 任务/清单数量；错误集中在预览弹层。
- 关联功能：EXPORT_JSON_001、BACKUP_CREATE_001、IMPORT_CSV_001、IMPORT_ICS_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/backup -run TestExportImportJSON`；界面导入导出的 JSON 预览断言任务/清单/习惯计数正确，点击导入断言数据出现、重复导入不新增、导入前生成备份；导入高版本文件断言被拒绝。

## IMPORT_CSV_001
- FLOW_ID：IMPORT_CSV_001
- 功能名称：预览并导入滴答清单/TickTick CSV
- 入口页面：`/settings/data` 的“导入数据”按钮；导入预览弹层。
- 触发点：选择 `.csv` 路径 → 预览 → “导入”。
- 前端文件：`frontend/src/components/settings/DataTransferPanel.vue`、`ImportPreviewModal.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`previewImport()`/`applyImport()` → `platform.backup.importFile(path, apply)`。
- API/后端入口：Wails `BackupService.ImportFile(path, apply)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/import_csv.go`（`ParseTickTickCSV`/`Import`）、`app/store/{lists,tags,tasks_*}.go`。
- 数据影响：识别 `Title` + `List Name/Due Date/Content` 表头；应用时创建缺失文件夹/清单/标签与任务，写 `lists`/`tags`/`tasks`/`task_tags`、`changes`（通过 Store 创建）；第二轮补 `parent_id`；重复导入会产生新 UUID 任务。
- 状态变化：预览返回 `Source='ticktick-csv'`、`Preview/Tasks` 数量；应用后任务/清单/标签变更事件、数据页刷新；解析错误/逐行错误在预览弹层展示。
- 关联功能：EXPORT_CSV_001、IMPORT_JSON_001、TASK_CREATE_001、LIST_CREATE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/backup -run TestTickTickCSVImport`；用含表头元信息与 3 行任务的 CSV 预览断言任务数 3，导入断言清单/标签/任务创建、父子关系正确、`changes` 有记录；重复导入断言生成重复任务（当前不去重）。

## IMPORT_ICS_001
- FLOW_ID：IMPORT_ICS_001
- 功能名称：预览并导入 ICS 日历事件为任务
- 入口页面：`/settings/data` 的“导入数据”按钮；导入预览弹层。
- 触发点：选择 `.ics` 路径 → 预览 → “导入”。
- 前端文件：`frontend/src/components/settings/DataTransferPanel.vue`、`ImportPreviewModal.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`previewImport()`/`applyImport()` → `platform.backup.importFile(path, apply)`。
- API/后端入口：Wails `BackupService.ImportFile(path, apply)`。
- 后端核心文件：`app/service/backup_service.go`、`app/backup/import_ics.go`（`ParseICS`/`Import`）、`app/store/{lists,tasks_*}.go`。
- 数据影响：解析 `VEVENT` 的 SUMMARY/DESCRIPTION/DTSTART/UID；应用时新建“导入日历”清单并逐条创建任务，写 `lists`/`tasks`/`changes`；全天事件写 `all_day=1`，定时事件写 `due_time`；无摘要事件跳过。
- 状态变化：预览 `Source='ics'`、`Preview/Tasks` 数量；应用后清单/任务变更事件、数据页刷新；每个事件失败单独累计错误。
- 关联功能：EXPORT_ICS_001、IMPORT_JSON_001、CALENDAR_LOAD_001、TASK_CREATE_001。
- 风险等级：中
- 验证方式：导入含 2 个 VEVENT（1 全天、1 定时）的 ICS，预览断言任务数 2；导入断言生成“导入日历”清单、任务日期/时间/全天标记正确、`changes` 有记录；重复导入断言再次生成新清单与任务。