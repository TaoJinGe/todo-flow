# FLOW_TREE —— 任务生命周期 / 详情 / 搜索

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（任务生命周期、任务详情与关联数据、全局搜索）。
> 覆盖页面：`/today`、`/inbox`、`/tomorrow`、`/next7`、`/all`、`/completed`、`/list/:id`、`/trash`、`/search` 与全局快速添加弹层。
> 事实来源：`frontend/src/components/task/**`、`frontend/src/stores/tasks.ts`、`app/service/task_service.go`、`app/store/tasks_*.go`、`app/store/tags.go`、`app/db/schema.go`。
> 约定：桌面端链路没有 HTTP 路由，统一经 `frontend/src/platform/desktop.ts` 调用 Wails 绑定服务；`changes` 是本地 outbox。本文件 ≤300 行。

## TASK_CREATE_001
- FLOW_ID：TASK_CREATE_001
- 功能名称：用户创建任务（快速添加、列表/看板新建、子任务）
- 入口页面：任意页面顶栏“+”、`Ctrl+N`/`N`；列表头部“新建”；看板列“+”；任务详情“子任务”；日历日期格。
- 触发点：QuickAddModal 的“添加”按钮或回车；BoardColumn 输入回车；SubtaskList 输入回车；日历格点击后打开快速添加。
- 前端文件：`frontend/src/components/task/QuickAddModal.vue`、`frontend/src/components/board/BoardView.vue`、`frontend/src/components/task/SubtaskList.vue`、`frontend/src/stores/tasks.ts`、`frontend/src/utils/nl.ts`。
- 前端函数或事件：`QuickAddModal.submit()`、`BoardView.addTo()`、`SubtaskList.add()`、`tasksStore.create()`、`parseNatural()`。
- API/后端入口：Wails `TaskService.Create(model.TaskInput)`（`frontend/src/platform/desktop.ts` → `app/service/task_service.go`）。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`、`app/store/tasks_core.go`、`app/repeat/repeat.go`。
- 数据影响：写 `tasks`、`task_tags`（带标签时）、`reminders`（快速添加且 `tasks.defaultReminderMinutes > 0`、已设置日期时）、`changes`（entity=task/reminder）。
- 状态变化：`tasks.tasks` 刷新、`tasks.counts` 刷新、`ui.quickAddOpen=false`、toast 提示；`tasks:changed` 事件触发日历/四象限等视图刷新。
- 关联功能：TASK_UPDATE_001、TASK_SUBTASK_001、TAG_ASSIGN_001、REMINDER_CREATE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestTaskCreateAndQuery`；界面顶部“+”输入标题并回车，断言 `tasks.tasks` 增加一项、`tasks` 表新增一行且 `changes` 出现 entity='task'；输入空标题断言提示“标题不能为空”。

## TASK_UPDATE_001
- FLOW_ID：TASK_UPDATE_001
- 功能名称：在详情面板编辑任务标题、日期、优先级、清单、象限、标签与备注
- 入口页面：任意页面点击任务后弹出的任务详情浮窗（居中 + 遮罩）。
- 触发点：DetailTitle 失焦/回车；DetailSchedule 的日期、时间、优先级、清单、象限控件变更；NotesEditor 输入 500ms 防抖/失焦；TagPicker 勾选。
- 前端文件：`frontend/src/components/task/TaskDetail.vue`、`DetailTitle.vue`、`DetailSchedule.vue`、`NotesEditor.vue`、`TagPicker.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`saveTitle()`、`setDate()`、`setTime()`、`clearDate()`、`toggleAllDay()`、`setPriority()`、`setQuadrant()`、`updateTags()`、`scheduleSave()`/`save()`、`tasksStore.update()`/`patch()`。
- API/后端入口：Wails `TaskService.Update(model.TaskInput)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`updateTx`）、`app/store/tasks_core.go`（`applyDueReminders`）。
- 数据影响：写 `tasks`（title/notes/due_date/due_time/all_day/priority/list_id/quadrant_override/repeat_rule/repeat_until）、`task_tags`、`reminders`（日期或时间变化时重算相对提醒）、`changes`。
- 状态变化：`tasks.detail` 重新加载、`tasks.tasks` 刷新、`tasks.counts` 刷新；toast 保存提示；`tasks:changed` 广播到其他视图。
- 关联功能：TASK_REPEAT_001、TASK_MOVE_001、TAG_ASSIGN_001、REMINDER_CREATE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestOutboxRecordsChanges`；界面改标题回车，断言详情与列表标题同步、`tasks.updated_at` 变化、`changes` 新增；改日期后断言相对提醒的 `reminders.remind_at` 重算。

## TASK_COMPLETE_001
- FLOW_ID：TASK_COMPLETE_001
- 功能名称：完成或取消完成任务
- 入口页面：列表/看板/详情/日历/四象限/搜索中的任务勾选。
- 触发点：TaskCheckbox 点击；TaskRow 勾选；DetailTitle 勾选；CalendarTaskChip 勾选；QuadrantTaskItem 勾选；SearchView 勾选。
- 前端文件：`frontend/src/components/task/TaskCheckbox.vue`、`TaskRow.vue`、`DetailTitle.vue`、`frontend/src/components/calendar/CalendarTaskChip.vue`、`frontend/src/components/quadrant/QuadrantTaskItem.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`TaskRow` 的 `toggle` 事件、`tasksStore.toggleDone()` → `platform.tasks.setStatus()`；`tasks.confirmComplete` 开启时先 `ui.askConfirm`。
- API/后端入口：Wails `TaskService.SetStatus(id, done)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`SetStatus`/`updateTx`）、`app/store/tasks_core.go`（`generateNextOccurrence`）。
- 数据影响：写 `tasks.status`/`completed_at`/`updated_at`/`version`、`changes`；重复任务完成时新增下一次 `tasks` 行并复制相对提醒到 `reminders`。
- 状态变化：`tasks.tasks` 刷新、`tasks.counts` 刷新、`tasks.detail` 重载；取消完成会清空 `completed_at`；toast 提示。
- 关联功能：TASK_REPEAT_001、TASK_UPDATE_001、STATS_OVERVIEW_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestCompleteRepeatGeneratesNext`；界面勾选任务断言 `status='done'`、`completed_at` 非空、视图计数变化；重复任务完成后断言生成下一次实例。

## TASK_DELETE_001
- FLOW_ID：TASK_DELETE_001
- 功能名称：删除任务到回收站（软删除）
- 入口页面：任务详情“更多→删除”；`/trash` 行内“删除”。
- 触发点：TaskDetail.remove()；TrashView.purge()。
- 前端文件：`frontend/src/components/task/TaskDetail.vue`、`frontend/src/views/TrashView.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`remove()` → `tasksStore.remove()` → `platform.tasks.remove()`；`confirmDelete` 开启时先确认。
- API/后端入口：Wails `TaskService.Delete(id)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_trash.go`（`Delete`/`descendantIDs`）。
- 数据影响：写 `tasks.deleted_at`/`updated_at`/`version`（任务及所有子孙）、`changes`（每条 task upsert，payload 含 `deletedAt`）。
- 状态变化：`tasks.selectedId` 清空、`tasks.detail=null`、`tasks.tasks`/`tasks.counts` 刷新；toast 提示；回收站列表下次加载出现该任务。
- 关联功能：TASK_RESTORE_001、TASK_EMPTY_TRASH_001、SYNC_PUSH_001。
- 风险等级：高
- 验证方式：运行 `go test ./app/store -run TestDeleteRestoreTrash`；界面删除任务断言列表消失、`/trash` 出现、`tasks.deleted_at` 非空且 `changes` 新增；删除父任务断言子孙一起进入回收站。

## TASK_RESTORE_001
- FLOW_ID：TASK_RESTORE_001
- 功能名称：从回收站恢复任务
- 入口页面：`/trash` 行内“撤销”。
- 触发点：TrashView.restore()。
- 前端文件：`frontend/src/views/TrashView.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`restore()` → `tasksStore.restore()` → `platform.tasks.restore()`。
- API/后端入口：Wails `TaskService.Restore(id)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_trash.go`（`Restore`）。
- 数据影响：清空 `tasks.deleted_at`（任务及子孙）、更新 `updated_at`/`version`、写 `changes`。
- 状态变化：回收站 `tasks.tasks` 刷新、toast 提示；`tasks:changed` 触发列表/日历/四象限刷新。
- 关联功能：TASK_DELETE_001、TASK_EMPTY_TRASH_001。
- 风险等级：高
- 验证方式：运行 `go test ./app/store -run TestDeleteRestoreTrash`；界面删除后进入 `/trash` 点“撤销”，断言任务回到原清单、`tasks.deleted_at=''`、`changes` 新增。

## TASK_EMPTY_TRASH_001
- FLOW_ID：TASK_EMPTY_TRASH_001
- 功能名称：清空回收站（永久删除）
- 入口页面：`/trash` 顶部“清空回收站”。
- 触发点：TrashView.empty()。
- 前端文件：`frontend/src/views/TrashView.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`empty()` → `ui.askConfirm` → `tasksStore.emptyTrash()`。
- API/后端入口：Wails `TaskService.EmptyTrash()`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_trash.go`（`EmptyTrash`/`purgeWhere`）。
- 数据影响：删除 `tasks`、`task_tags`、`reminders`、`attachments` 行；为每个任务写 `changes`（op=delete）；payload 带 `hard=true`，其他设备收到后执行本地硬删除。
- 状态变化：回收站 `tasks.tasks` 清空、`tasks.counts` 刷新、toast 返回删除数量。
- 关联功能：TASK_DELETE_001、TASK_RESTORE_001、SYNC_PUSH_001。
- 风险等级：高
- 验证方式：界面先软删除 2 个任务，再清空回收站，断言 `/trash` 为空、`tasks` 表对应行不存在、`task_tags`/`reminders`/`attachments` 无残留、`changes` 新增 delete；运行 `go test ./app/store -run TestPurgeTaskWritesHardTombstone` 回归硬删除标记。

## TASK_BULK_001
- FLOW_ID：TASK_BULK_001
- 功能名称：批量完成任务与批量删除任务
- 入口页面：`/today`、`/inbox`、`/all`、`/list/:id` 等列表页的多选模式。
- 触发点：ListHeader 多选图标 → 勾选任务 → “完成所选”/“删除所选”。
- 前端文件：`frontend/src/views/ListView.vue`、`frontend/src/components/list/ListHeader.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`toggleSelection()`、`toggleSelect()`、`bulkComplete()`、`bulkDelete()`、`tasksStore.bulk()`、`tasksStore.remove()`。
- API/后端入口：Wails `TaskService.Bulk(ids, input)`；批量删除逐条 `TaskService.Delete(id)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`BulkUpdate`）、`app/store/tasks_trash.go`（`Delete`）。
- 数据影响：批量完成写 `tasks.status`/`completed_at`/`changes`；批量删除逐条软删除并写 `tasks`/`changes`（N 次调用，非单事务）。
- 状态变化：`tasks.tasks`/`tasks.counts` 刷新、`selected=[]`、toast 提示；删除后任务出现在回收站。
- 关联功能：TASK_COMPLETE_001、TASK_DELETE_001。
- 风险等级：高
- 验证方式：界面进入多选勾选 2 条 → “完成所选”，断言两条均 done 且 `completed_at` 非空；再勾选 2 条 → “删除所选”，断言进入 `/trash`；运行 `go test ./app/store -run TestTaskCreateAndQuery` 回归。

## TASK_DUPLICATE_001
- FLOW_ID：TASK_DUPLICATE_001
- 功能名称：复制任务及其子任务、标签与相对提醒
- 入口页面：任务详情“更多→复制”。
- 触发点：TaskDetail.duplicate()。
- 前端文件：`frontend/src/components/task/TaskDetail.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`duplicate()` → `tasksStore.duplicate()` → `platform.tasks.duplicate()`。
- API/后端入口：Wails `TaskService.Duplicate(id)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_ops.go`（`Duplicate`/`copySubtasks`/`copyReminders`）。
- 数据影响：插入新 `tasks` 行（标题追加“ (副本)”）、复制 `task_tags`、复制相对提醒到 `reminders`、复制子任务、写 `changes`。
- 状态变化：`tasks.tasks`/`tasks.counts` 刷新；toast 提示创建成功；当前详情仍指向原任务。
- 关联功能：TASK_CREATE_001、TASK_SUBTASK_001、REMINDER_CREATE_001。
- 风险等级：中
- 验证方式：界面打开任务详情 → 复制，断言列表出现标题带“ (副本)”的新任务、原任务标签/子任务/相对提醒被复制、`changes` 新增；运行 `go test ./app/store -run TestSubtaskProgress` 回归。

## TASK_REORDER_001
- FLOW_ID：TASK_REORDER_001
- 功能名称：列表内拖拽调整任务顺序
- 入口页面：`/list/:id`、`/today`、`/inbox`、`/all` 的列表模式。
- 触发点：任务行 `dragstart` → 目标行 `drop`（仅 `sortBy='manual'` 时生效）。
- 前端文件：`frontend/src/views/ListView.vue`、`frontend/src/components/task/TaskRow.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`onDragStart()`、`onDrop()` → `tasksStore.reorder(ids)` → `platform.tasks.reorder()`。
- API/后端入口：Wails `TaskService.Reorder(listId, ids)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_ops.go`（`Reorder`）。
- 数据影响：写 `tasks.sort_order`/`updated_at`/`version`、`changes`；不改标题/日期等其他字段。
- 状态变化：`tasks.tasks` 重新排序并刷新；拖拽结束后顺序立即反映在列表。
- 关联功能：TASK_CREATE_001、BOARD_DRAG_001。
- 风险等级：中
- 验证方式：界面切换手动排序，把第 3 条拖到第 1 条位置，刷新页面断言顺序保持；检查 `tasks.sort_order` 递增且 `changes` 新增多条 task upsert。

## TASK_MOVE_001
- FLOW_ID：TASK_MOVE_001
- 功能名称：把任务（含子孙）移动到其他清单
- 入口页面：任务详情“清单”下拉。
- 触发点：DetailSchedule 清单选择变更。
- 前端文件：`frontend/src/components/task/DetailSchedule.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`setList()` → `tasksStore.move(id, listId)` → `platform.tasks.move()`。
- API/后端入口：Wails `TaskService.Move(id, listId)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_ops.go`（`MoveToList`）、`app/store/tasks_core.go`（`ensureList`）。
- 数据影响：写 `tasks.list_id`（任务及子孙）、`updated_at`/`version`、`changes`；目标清单不存在时回退到 `inbox`。
- 状态变化：`tasks.tasks`/`tasks.counts` 刷新；当前清单计数变化；详情仍保持打开。
- 关联功能：TASK_UPDATE_001、LIST_CREATE_001、BOARD_DRAG_001。
- 风险等级：中
- 验证方式：界面打开任务详情切换清单，断言列表/侧栏计数变化、`tasks.list_id` 更新、子任务同步移动、`changes` 新增；用不存在的清单 ID 调用接口断言回退 `inbox`。

## TASK_REPEAT_001
- FLOW_ID：TASK_REPEAT_001
- 功能名称：设置重复规则并在完成时生成下一次任务
- 入口页面：任务详情“重复”行。
- 触发点：重复频率下拉、间隔数字、星期按钮、截止日期选择；任务完成时的后端生成逻辑。
- 前端文件：`frontend/src/components/task/DetailSchedule.vue`、`frontend/src/utils/repeat.ts`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`setRepeatFreq()`、`updateRepeat()`、`toggleWeekday()` → `tasks.patch({ repeatRule })`；`tasksStore.toggleDone()`。
- API/后端入口：Wails `TaskService.Update`；完成后由 `TaskStore.generateNextOccurrence` 生成。
- 后端核心文件：`app/store/tasks_write.go`（`updateTx`）、`app/store/tasks_core.go`（`generateNextOccurrence`）、`app/repeat/repeat.go`。
- 数据影响：写 `tasks.repeat_rule`/`repeat_until`/`changes`；完成时插入下一次 `tasks` 行并复制相对提醒到 `reminders`；同标题同日期已存在则跳过（幂等）。
- 状态变化：`tasks.detail` 重载、`tasks.tasks`/`counts` 刷新；重复规则清空后不再生成。
- 关联功能：TASK_COMPLETE_001、TASK_UPDATE_001、TASK_DUPLICATE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/repeat` 与 `go test ./app/store -run TestCompleteRepeatGeneratesNext`；界面设置“每天”完成一次，断言生成次日任务且相对提醒被复制；再次完成同标题同日期的任务断言不重复生成。

## TASK_SUBTASK_001
- FLOW_ID：TASK_SUBTASK_001
- 功能名称：新增、完成、删除子任务
- 入口页面：任务详情“子任务”区。
- 触发点：子任务输入回车；“+”按钮；子任务复选框；子任务行“×”。
- 前端文件：`frontend/src/components/task/SubtaskList.vue`、`TaskCheckbox.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`add()` → `tasksStore.create({ parentId, listId })`；`toggle()` → `tasksStore.toggleDone()`；`remove()` → `tasksStore.remove()`。
- API/后端入口：Wails `TaskService.Create`/`SetStatus`/`Delete`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`、`app/store/tasks_trash.go`、`app/store/tasks_meta.go`（`GetDetail`/子任务计数）。
- 数据影响：写 `tasks`（新增子任务、`status`、`deleted_at`）、`changes`；父任务列表读取 `subtask_done/subtask_total` 聚合。
- 状态变化：`tasks.detail` 重载；子任务进度 `done/total` 更新；父任务行显示子任务计数。
- 关联功能：TASK_CREATE_001、TASK_COMPLETE_001、TASK_DELETE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestSubtaskProgress`；界面添加 2 个子任务并完成 1 个，断言进度 1/2、父任务行计数更新、`tasks.parent_id` 正确；删除子任务断言进入回收站且进度回退。

## TASK_ATTACHMENT_001
- FLOW_ID：TASK_ATTACHMENT_001
- 功能名称：添加、打开、删除任务附件
- 入口页面：任务详情“附件”区。
- 触发点：“添加附件”按钮；附件名点击；附件行“×”。
- 前端文件：`frontend/src/components/task/AttachmentList.vue`、`frontend/src/stores/tasks.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`add()` → `platform.desktop.addAttachment(taskId)`；`open()` → `platform.desktop.openAttachment(id)`；`remove()` → `tasksStore.deleteAttachment(id)`。
- API/后端入口：Wails `DesktopService.AddAttachment/OpenAttachment/DeleteAttachment`。
- 后端核心文件：`app/service/desktop_service.go`、`app/store/tasks_reminders.go`（`AddAttachment`/`DeleteAttachment`/`GetAttachment`）、`app/platform/dialog.go`/`open.go`。
- 数据影响：写 `attachments`（元数据）与 `changes`（新增附件时）；文件复制到 `<数据目录>/attachments/<taskId>/<uuid>_<name>`；删除时软删除记录并删除本地文件（当前删除未写 `changes`，见报告）。
- 状态变化：`tasks.detail` 重载、附件列表刷新；文件选择取消不报错；超过 50MB 拒绝并提示。
- 关联功能：TASK_UPDATE_001、DATA_DIAGNOSTICS_001、BACKUP_RESTORE_001。
- 风险等级：中
- 验证方式：界面添加一个 <50MB 文件，断言附件出现、文件位于 `%LOCALAPPDATA%\\TodoFlow\\attachments\\<taskId>`、`attachments` 新增且 `changes` 有 attachment；点击附件断言系统默认程序打开；删除断言记录与文件均消失。

## TASK_SEARCH_001
- FLOW_ID：TASK_SEARCH_001
- 功能名称：按关键词搜索任务并过滤全部/未完成/已完成
- 入口页面：`/search`；顶栏搜索框；`Ctrl+K`/`Ctrl+F` 内部快捷键。
- 触发点：搜索框回车/“搜索”按钮；过滤按钮；顶栏搜索提交。
- 前端文件：`frontend/src/views/SearchView.vue`、`frontend/src/components/layout/TopBar.vue`、`frontend/src/composables/useAppBootstrap.ts`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`search()` → `tasksStore.load(taskQuery({ keyword, ... }))`；`submitSearch()`；`registerHotkeys()`；`setFilter()`。
- API/后端入口：Wails `TaskService.List`（`TaskStore.List` 的 `Keyword` 条件）；专注任务选择器另用 `TaskService.Search`（`KeywordSearch`，上限 200）。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_query.go`（title/notes LIKE）、`app/store/tasks_reminders.go`（`KeywordSearch`）。
- 数据影响：只读 `tasks`（标题、备注）；不写任何表，不产生 `changes`。
- 状态变化：`tasks.tasks` 被搜索结果替换、`tasks.lastQuery` 更新、`tasks.loading` 切换；`tasks.selectedId` 保持时可打开详情。
- 关联功能：TASK_CREATE_001、TASK_UPDATE_001、FOCUS_TASK_LINK_001。
- 风险等级：低
- 验证方式：界面创建标题含“周报”的任务后进入 `/search` 输入“周报”，断言只返回匹配项、结果数正确；切换“已完成”过滤断言只显示 done；记录 `changes` 数量前后不变。