# FLOW_TREE —— 日历

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_time.md`（日历）。
> 覆盖页面：`/calendar`，日/周/月三种视图与工具栏。
> 事实来源：`frontend/src/views/CalendarView.vue`、`frontend/src/components/calendar/**`、`frontend/src/utils/{date,lunar,holidays}.ts`、`app/service/task_service.go`、`app/store/{tasks_query,tasks_write}.go`。
> 约定：桌面端链路经 Wails 绑定读任务；拖拽写库；农历/节假日是前端计算 + 设置开关。本文件 ≤300 行。

## CALENDAR_LOAD_001
- FLOW_ID：CALENDAR_LOAD_001
- 功能名称：加载日历范围任务并切换日/周/月与翻页
- 入口页面：`/calendar`；列表头部日历按钮。
- 触发点：页面挂载；切换日/周/月；上一页/下一页/今天；任务 store 变化后的自动刷新。
- 前端文件：`frontend/src/views/CalendarView.vue`、`frontend/src/components/calendar/useCalendar.ts`、`CalendarToolbar.vue`、`CalendarMonth.vue`、`CalendarWeek.vue`、`CalendarDay.vue`。
- 前端函数或事件：`useCalendar.load()`、`setMode()`、`shift()`、`goToday()`；`watch([rangeStart, rangeEnd])`、`watch(tasksStore.tasks)`。
- API/后端入口：Wails `TaskService.List(model.TaskQuery)`，参数 `view='all'`、`dateFrom`、`dateTo`、`includeCompleted=true`、`limit=1000`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_query.go`（按 `due_date` 范围过滤）、`app/store/tasks_read.go`。
- 数据影响：只读 `tasks`（含子任务标记但查询排除子任务）；不写库、不产生 `changes`。
- 状态变化：`mode`/`anchor`/`tasks`/`loading`/`error` 更新；`cells`、`title`、`count` 随范围重算；空结果显示 EmptyState；错误显示重试条。
- 关联功能：CALENDAR_DRAG_001、CALENDAR_QUICK_ADD_001、TASK_UPDATE_001。
- 风险等级：低
- 验证方式：进入 `/calendar` 断言月视图 6×7 格、`count` 等于范围内任务数；切到周/日视图断言日期列数分别为 7/1；点“今天”断言 `anchor=今天`；切月断言标题与任务范围变化。

## CALENDAR_DRAG_001
- FLOW_ID：CALENDAR_DRAG_001
- 功能名称：拖拽日历任务修改日期或具体时间
- 入口页面：`/calendar` 月视图日期格、周/日视图全天行与小时网格。
- 触发点：任务条 `dragstart` → 日期格/时间格 `drop`。
- 前端文件：`frontend/src/components/calendar/CalendarTaskChip.vue`、`CalendarMonth.vue`、`CalendarTimeGrid.vue`、`useTimeGrid.ts`、`useCalendar.ts`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`onDragStart()`；`onDrop()`（月视图）→ `dropTask({id,date})`；`onDropTimed()` → `{id,date,time}`；`onDropAllDay()` → `{id,date,allDay:true}`；`tasksStore.patch()`。
- API/后端入口：Wails `TaskService.Update(model.TaskInput)`（`dueDate`/`dueTime`/`allDay`）。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`updateTx`）、`app/store/tasks_core.go`（`applyDueReminders`）。
- 数据影响：写 `tasks.due_date`/`due_time`/`all_day`/`updated_at`/`version`、`changes`；相对提醒的 `reminders.remind_at` 重算（`offset_minutes>=0`）。
- 状态变化：`tasks.tasks` 刷新、日历 `watch(tasksStore.tasks)` 重新加载；任务条移动到新日期/时间段；`tasks.detail` 若打开同步更新。
- 关联功能：CALENDAR_LOAD_001、TASK_UPDATE_001、REMINDER_CREATE_001。
- 风险等级：中
- 验证方式：月视图把任务从今天拖到明天，断言任务出现在明天格、`tasks.due_date` 更新、`changes` 新增；周视图拖到 14:30 断言 `due_time='14:30'`、`all_day=0`；拖到全天行断言 `due_time=''`、`all_day=1`；相对提醒时间随新日期变化。

## CALENDAR_QUICK_ADD_001
- FLOW_ID：CALENDAR_QUICK_ADD_001
- 功能名称：在日历日期格快速新建任务
- 入口页面：`/calendar` 月视图日期格或格内“+”。
- 触发点：点击日期格空白处；点击格头“+”；打开快速添加弹层并预填日期。
- 前端文件：`frontend/src/components/calendar/CalendarMonth.vue`、`CalendarView.vue`、`useCalendar.ts`、`frontend/src/components/task/QuickAddModal.vue`、`frontend/src/stores/ui.ts`。
- 前端函数或事件：`emit('addTask', date)` → `openQuickAdd(date)` → `ui.openQuickAdd('', date)`；QuickAddModal `reset()` 读取 `ui.quickAddPresetDate`，`submit()` 创建任务。
- API/后端入口：Wails `TaskService.Create(model.TaskInput)`（实际创建由 `TASK_CREATE_001` 完成）。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`、`app/store/tasks_core.go`。
- 数据影响：写 `tasks`（含预填的 `due_date`）、`task_tags`/`reminders`（按快速添加表单与默认提醒设置）、`changes`。
- 状态变化：`ui.quickAddOpen=true`、`ui.quickAddPresetDate` 设置；创建后日历 `watch` 刷新出现新任务；toast 提示。
- 关联功能：TASK_CREATE_001、CALENDAR_LOAD_001、CALENDAR_DRAG_001。
- 风险等级：中
- 验证方式：点击 3 天后的日期格，断言快速添加弹层打开且日期预填；输入标题提交后断言任务出现在该日期格、`tasks.due_date` 等于该日期、`changes` 新增；取消弹层断言不创建。

## CALENDAR_DISPLAY_001
- FLOW_ID：CALENDAR_DISPLAY_001
- 功能名称：切换日历农历与节假日显示
- 入口页面：`/calendar` 工具栏“农历/节日”开关。
- 触发点：点击农历开关；点击节假日开关。
- 前端文件：`frontend/src/components/calendar/CalendarToolbar.vue`、`useCalendar.ts`、`dateNote.ts`、`frontend/src/utils/lunar.ts`、`frontend/src/utils/holidays.ts`。
- 前端函数或事件：`toggleLunar()`/`toggleHolidays()` → `settingsStore.set('datetime.showLunar'/'datetime.showHolidays', ...)`；`dateNote()` 根据开关组合角标。
- API/后端入口：Wails `SettingsService.SetMany`（设置保存链路见 `SETTINGS_SAVE_001`）。
- 后端核心文件：`app/service/settings_service.go`、`app/store/settings.go`、`app/settings/schema.go`。
- 数据影响：写 `settings` 的 `datetime.showLunar`/`datetime.showHolidays`（ScopeSynced）与 `changes`（setting）；不写任务表。
- 状态变化：`showLunar`/`showHolidays` 计算属性更新；月视图角标文本在节日/农历/空之间切换；设置中心同键同步。
- 关联功能：SETTINGS_SAVE_001、CALENDAR_LOAD_001。
- 风险等级：低
- 验证方式：开启农历断言日期格出现农历日/节日文本；开启节假日断言节日角标优先显示；关闭两者断言角标消失；检查 `settings` 值与 `changes` 新增；重启后断言状态保持。