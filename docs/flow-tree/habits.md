# FLOW_TREE —— 习惯

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_time.md`（习惯）。
> 覆盖页面：`/habits`；习惯编辑弹层。
> 事实来源：`frontend/src/views/HabitsView.vue`、`frontend/src/components/habits/{HabitItem,HabitEditor,HabitHeatmap,frequency}.ts`、`frontend/src/platform/desktop.ts`、`app/service/habit_service.go`、`app/store/{habits,habits_write}.go`。
> 约定：习惯与打卡经 Wails 绑定；打卡按 `(habit_id,date)` 唯一；热力图读取最近 30 天。本文件 ≤300 行。

## HABIT_CREATE_001
- FLOW_ID：HABIT_CREATE_001
- 功能名称：新建习惯
- 入口页面：`/habits` 顶部“新建习惯”；空状态按钮。
- 触发点：HabitEditor 填写名称/图标/颜色/频率/目标/提醒时间 → “保存”。
- 前端文件：`frontend/src/views/HabitsView.vue`、`frontend/src/components/habits/HabitEditor.vue`、`frontend/src/components/habits/frequency.ts`。
- 前端函数或事件：`openCreate()` → `save(payload)` → `platform.habits.create()` → `load()`。
- API/后端入口：Wails `HabitService.Create(model.Habit)`。
- 后端核心文件：`app/service/habit_service.go`、`app/store/habits_write.go`（`Create`）、`app/db/schema.go`（`habits`）。
- 数据影响：写 `habits`（name/icon/color/frequency/goal/reminder_time/archived/sort_order）、`changes`（entity=habit）。
- 状态变化：`habits` 重新加载、列表新增卡片；toast “习惯已创建”；服务层触发 `tasks:changed` 广播。
- 关联功能：HABIT_UPDATE_001、HABIT_CHECKIN_001、REMINDER_HABIT_001。
- 风险等级：中
- 验证方式：新建“每日阅读”习惯，断言列表出现、`habits` 表新增且 `changes` 有 habit；名称留空断言报错；选择每周频率但未选星期断言报错。

## HABIT_UPDATE_001
- FLOW_ID：HABIT_UPDATE_001
- 功能名称：编辑习惯名称、频率、目标与提醒时间
- 入口页面：`/habits` 习惯卡片“编辑”按钮。
- 触发点：HabitEditor 修改字段 → “保存”。
- 前端文件：`frontend/src/views/HabitsView.vue`、`frontend/src/components/habits/HabitEditor.vue`、`frontend/src/components/habits/HabitItem.vue`。
- 前端函数或事件：`openEdit(habit)` → `save(payload)` → `platform.habits.update()` → `load()`。
- API/后端入口：Wails `HabitService.Update(model.Habit)`。
- 后端核心文件：`app/service/habit_service.go`、`app/store/habits_write.go`（`Update`）。
- 数据影响：写 `habits.name/icon/color/frequency/goal/reminder_time/archived/sort_order`、`updated_at`/`version`、`changes`。
- 状态变化：`habits` 重新加载、卡片文案与进度刷新；提醒时间变化影响 `REMINDER_HABIT_001` 的触发时刻。
- 关联功能：HABIT_CREATE_001、HABIT_HISTORY_001、REMINDER_HABIT_001。
- 风险等级：中
- 验证方式：把目标从 1 改为 3、提醒时间改为 20:00，断言卡片显示新目标/提醒、`habits.goal=3`、`updated_at` 变化、`changes` 新增；把频率改为每周并选周一/周三，断言 `frequency` JSON 正确。

## HABIT_DELETE_001
- FLOW_ID：HABIT_DELETE_001
- 功能名称：删除习惯及其打卡记录
- 入口页面：`/habits` 习惯卡片“删除”按钮。
- 触发点：删除图标 → 确认对话框。
- 前端文件：`frontend/src/views/HabitsView.vue`、`frontend/src/components/habits/HabitItem.vue`、`frontend/src/stores/ui.ts`。
- 前端函数或事件：`remove(habit)` → `ui.askConfirm` → `platform.habits.remove(id)` → `load()`。
- API/后端入口：Wails `HabitService.Delete(id)`。
- 后端核心文件：`app/service/habit_service.go`、`app/store/habits_write.go`（`Delete`）。
- 数据影响：写 `habits.deleted_at` 与 `habit_logs.deleted_at`（该习惯全部打卡）、`updated_at`/`version`；当前未写 `changes`（见报告）。
- 状态变化：`habits` 重新加载、卡片消失、`expandedId` 清空；toast 删除成功；统计中的习惯完成率随之下一次刷新变化。
- 关联功能：HABIT_CREATE_001、HABIT_CHECKIN_001、STATS_OVERVIEW_001。
- 风险等级：高
- 验证方式：删除含打卡记录的习惯，断言列表消失、`habits.deleted_at` 与对应 `habit_logs.deleted_at` 非空、`/stats` 习惯数据刷新；检查 `changes` 当前无新增（已知缺口）；重启应用断言不再出现。

## HABIT_CHECKIN_001
- FLOW_ID：HABIT_CHECKIN_001
- 功能名称：习惯每日打卡或取消打卡
- 入口页面：`/habits` 习惯卡片左侧圆形勾选按钮。
- 触发点：点击勾选按钮。
- 前端文件：`frontend/src/views/HabitsView.vue`、`frontend/src/components/habits/HabitItem.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`toggle(habit)` → `platform.habits.toggle(habit.id, todayString())` → `load()`；展开时同步 `loadLogs()`。
- API/后端入口：Wails `HabitService.Toggle(habitId, date)`。
- 后端核心文件：`app/service/habit_service.go`（`Toggle`）、`app/store/habits_write.go`（`Log`）、`app/db/schema.go`（`habit_logs` 唯一索引）。
- 数据影响：写 `habit_logs`（新增 count=1 或更新为 count=0/deleted_at）、`changes`（entity=habit_log`）；唯一索引 `(habit_id,date) WHERE deleted_at=''` 防重复。
- 状态变化：`habits` 重新加载、今日进度/连续天数/完成率刷新；打卡成功 toast；热力图展开时刷新。
- 关联功能：HABIT_CREATE_001、HABIT_HISTORY_001、STATS_OVERVIEW_001、REMINDER_HABIT_001。
- 风险等级：中
- 验证方式：点击打卡断言 `habit_logs` 新增 count=1、卡片变为已完成、今日进度 +1；再次点击断言 count 变 0/记录软删除、进度回退；重复打卡断言不产生重复行；检查 `changes` 有 habit_log。

## HABIT_HISTORY_001
- FLOW_ID：HABIT_HISTORY_001
- 功能名称：加载并展示习惯最近 30 天热力图
- 入口页面：`/habits` 习惯卡片“图表”按钮。
- 触发点：展开/收起热力图；首次展开时加载历史。
- 前端文件：`frontend/src/components/habits/HabitItem.vue`、`HabitHeatmap.vue`、`frontend/src/views/HabitsView.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`toggleHistory(habit)` → `loadLogs(habitId)` → `platform.habits.logs(habitId, today-29, today)`；结果存 `logsById`。
- API/后端入口：Wails `HabitService.Logs(habitId, from, to)`。
- 后端核心文件：`app/service/habit_service.go`、`app/store/habits.go`（`Logs`）、`app/store/habits_write.go`（打卡后 `changes`）。
- 数据影响：只读 `habit_logs`（未删除、日期范围、按日期升序）；不写库、不产生 `changes`。
- 状态变化：`expandedId`、`logsById`、`loadingLogs` 更新；热力图按 count>0 着色；已加载过的习惯再次展开不重复请求。
- 关联功能：HABIT_CHECKIN_001、HABIT_UPDATE_001、STATS_TREND_001。
- 风险等级：低
- 验证方式：展开习惯断言最近 30 天格子数与打卡记录一致、有打卡的日期高亮；收起再展开断言不重复请求（`logsById` 复用）；打卡后若已展开断言热力图立即刷新。