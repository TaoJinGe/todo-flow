# FLOW_TREE —— 专注

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_time.md`（专注）。
> 覆盖页面：`/focus`；`/settings/focus`。
> 事实来源：`frontend/src/views/FocusView.vue`、`frontend/src/components/focus/{FocusTimer,FocusTaskPicker,FocusHistory}.vue`、`frontend/src/components/focus/useFocusTimer.ts`、`app/service/focus_service.go`、`app/store/focus.go`。
> 约定：计时完全在前端，结束或手动停止时保存 `focus_sessions`；桌面端经 Wails 绑定。本文件 ≤300 行。

## FOCUS_TIMER_001
- FLOW_ID：FOCUS_TIMER_001
- 功能名称：开始、暂停、继续、完成或结束专注计时
- 入口页面：`/focus` 计时面板。
- 触发点：模式切换（番茄钟/正计时/倒计时）；开始/暂停/继续；完成并记录；结束；重置。
- 前端文件：`frontend/src/components/focus/FocusTimer.vue`、`frontend/src/components/focus/useFocusTimer.ts`、`frontend/src/views/FocusView.vue`。
- 前端函数或事件：`start()`、`pause()`、`stop()`、`complete()`、`reset()`、`setMode()`；内部 1 秒 ticker 与 `visibilitychange` 补算。
- API/后端入口：无（计时不写库）；结束时通过 `onFinished` 回调进入 `FOCUS_SAVE_001`。
- 后端核心文件：无（时长来源为 `app/settings/schema.go` 的 `focus.*` 设置）。
- 数据影响：只读 `settings` 的 `focus.*` 时长；不写数据库、不产生 `changes`；只在内存维护计时状态。
- 状态变化：`mode`/`phase`/`running`/`elapsedSec`/`plannedSec`/`rounds` 更新；专注结束进入短/长休息（番茄钟每 `longBreakEvery` 次长休息）；`focus.autoNext` 决定自动开始下一阶段；模式在有活动时锁定。
- 关联功能：FOCUS_SAVE_001、FOCUS_TASK_LINK_001、SETTINGS_SAVE_001。
- 风险等级：低
- 验证方式：开始番茄钟等待倒计时归零，断言阶段切到短休息且轮次 +1；暂停后等待断言剩余时间不变；正计时模式结束断言按实际时长记录；切换模式在有活动时断言按钮禁用。

## FOCUS_SAVE_001
- FLOW_ID：FOCUS_SAVE_001
- 功能名称：专注阶段结束或手动结束时保存专注记录
- 入口页面：`/focus` 计时面板结束/完成动作。
- 触发点：专注阶段自然结束；点击“完成并记录”；点击“结束”；实际时长 ≥1 秒（休息阶段不落库）。
- 前端文件：`frontend/src/views/FocusView.vue`、`frontend/src/components/focus/useFocusTimer.ts`、`frontend/src/utils/format.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`useFocusTimer.onFinished(result)` → `toSession()` → `platform.focus.save()`；随后 `loadSessions()`；完成时按设置 `playChime()` 与 `platform.desktop.notify()`。
- API/后端入口：Wails `FocusService.Save(model.FocusSession)`。
- 后端核心文件：`app/service/focus_service.go`、`app/store/focus.go`（`Save`）、`app/db/schema.go`（`focus_sessions`）。
- 数据影响：写 `focus_sessions`（task_id/mode/planned_seconds/actual_seconds/started_at/ended_at/completed/note）与 `changes`（entity=focus_session）；仅专注阶段记录，休息阶段不写库。
- 状态变化：`sessions` 重新加载、`todayMinutes` 更新、历史列表新增记录；番茄钟完成时切换短/长休息；toast 提示保存/完成；保存失败显示错误。
- 关联功能：FOCUS_TIMER_001、FOCUS_DELETE_001、STATS_OVERVIEW_001、REMINDER_FIRE_001。
- 风险等级：中
- 验证方式：专注 65 秒后点“结束”，断言 `focus_sessions` 新增 `actual_seconds≈65`、`completed=0`、`changes` 有 focus_session；完成一个番茄钟断言 `completed=1` 且今日分钟数增加；关闭应用前未结束的计时不产生记录。

## FOCUS_DELETE_001
- FLOW_ID：FOCUS_DELETE_001
- 功能名称：删除今日专注记录
- 入口页面：`/focus` 右侧“今日记录”列表。
- 触发点：记录行删除图标 → 确认对话框。
- 前端文件：`frontend/src/components/focus/FocusHistory.vue`、`frontend/src/views/FocusView.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`removeSession(id)` → `ui.askConfirm` → `platform.focus.remove(id)` → `loadSessions()`。
- API/后端入口：Wails `FocusService.Delete(id)`。
- 后端核心文件：`app/service/focus_service.go`、`app/store/focus.go`（`Delete`）。
- 数据影响：写 `focus_sessions.deleted_at`/`updated_at`/`version`（软删除）；当前未写 `changes`（见报告），同步端不会收到该删除。
- 状态变化：`sessions` 重新加载、`todayMinutes` 减少、列表行消失；toast 删除成功。
- 关联功能：FOCUS_SAVE_001、STATS_OVERVIEW_001、SYNC_PUSH_001。
- 风险等级：中
- 验证方式：删除一条今日记录，断言列表消失、`focus_sessions.deleted_at` 非空、今日分钟数减少；检查 `changes` 当前无新增（记录为已知缺口）；刷新页面断言记录不再出现。

## FOCUS_TASK_LINK_001
- FLOW_ID：FOCUS_TASK_LINK_001
- 功能名称：为专注记录选择关联任务
- 入口页面：`/focus` 的“关联任务”选择器。
- 触发点：搜索框输入关键词；下拉选择任务。
- 前端文件：`frontend/src/components/focus/FocusTaskPicker.vue`、`frontend/src/views/FocusView.vue`、`frontend/src/stores/tasks.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`loadFallback()` → `platform.tasks.list()`；`onSearch()` 防抖 → `platform.tasks.search()`；`onChange()` → `v-model selectedTaskId`。
- API/后端入口：Wails `TaskService.List`/`TaskService.Search`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_query.go`、`app/store/tasks_reminders.go`（`KeywordSearch`）。
- 数据影响：只读 `tasks`；选择结果写入后续 `focus_sessions.task_id`（在 `FOCUS_SAVE_001` 中持久化）。
- 状态变化：`selectedTaskId` 更新；保存后的记录在历史列表显示任务标题；无匹配时只显示“无关联任务”。
- 关联功能：FOCUS_SAVE_001、TASK_SEARCH_001。
- 风险等级：低
- 验证方式：在关联任务搜索框输入任务关键词，断言下拉出现匹配任务；选择后开始并结束专注，断言 `focus_sessions.task_id` 等于所选任务、历史列表显示任务标题；清空选择断言保存 `task_id=''`。