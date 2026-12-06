# FLOW_ROOT_MAP_time —— 日历 / 四象限 / 专注 / 习惯 / 统计

> 范围：桌面客户端的时间管理与复盘类功能：日历、四象限、专注计时、习惯打卡、统计图表。
> 事实来源：`frontend/src/views/{Calendar,Quadrant,Focus,Habits,Stats}View.vue`、`frontend/src/components/{calendar,quadrant,focus,habits,stats}/**`、`app/service/**`、`app/store/**`。
> 使用方式：先按“功能域”定位本文件条目，再进入对应 `FLOW_TREE` 按 `FLOW_ID` 查触发点、前端函数、后端入口、数据与状态变化。
> 约束：本文件只做功能域导航，不写完整链路；`FLOW_ID` 的唯一定义在 `/docs/flow-tree/*.md`。本文件 ≤300 行。

## 日历
- 功能域：日历日/周/月视图、范围加载、翻页、回到今天、任务拖拽改期/改时间、按日期快速新建、农历与节假日显示。
- 功能范围说明：按当前范围调用 `TaskService.List` 读取有 `due_date` 的任务；月视图单元格点击创建、任务条拖拽改日期；周/日时间轴拖拽写 `due_date`/`due_time`/`all_day`；工具栏切换农历/节假日。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/calendar.md`
- 主要入口页面：`/calendar`；列表头部日历按钮。
- 高影响提示：读 `tasks`；拖拽写 `tasks.due_date`、`tasks.due_time`、`tasks.all_day`，并触发 `TaskStore.applyDueReminders` 重算相对提醒；农历/节假日开关写 `settings`（synced 作用域）。
- 关联 FLOW_ID：CALENDAR_LOAD_001、CALENDAR_DRAG_001、CALENDAR_QUICK_ADD_001、CALENDAR_DISPLAY_001。

## 四象限
- 功能域：四象限加载、自动/自定义规则切换、跨象限拖拽覆盖。
- 功能范围说明：加载未完成任务并按“优先级 ≥3 为重要、今天及以前到期为紧急”分组；自定义模式优先使用 `quadrantOverride`；拖拽写覆盖值并重新分组。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/quadrant.md`
- 主要入口页面：`/quadrant`；列表头部四象限按钮。
- 高影响提示：读 `tasks`；拖拽写 `tasks.quadrant_override` 与 `changes`；模式选择仅存 `localStorage["tf.quadrantMode"]`，不写数据库。
- 关联 FLOW_ID：QUADRANT_LOAD_001、QUADRANT_MODE_001、QUADRANT_MOVE_001。

## 专注
- 功能域：番茄钟/正计时/倒计时、开始/暂停/结束、阶段切换、关联任务、专注记录保存与删除、结束提示音/系统通知。
- 功能范围说明：前端计时状态机按真实时间差计时；专注阶段结束或有实际时长时保存 `focus_sessions`；页面加载今日记录；可删除记录；可选关联任务。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/focus.md`
- 主要入口页面：`/focus`；设置中心 `/settings/focus`。
- 高影响提示：写 `focus_sessions` 与 `changes`；删除专注记录当前只做软删除且未写 outbox（见报告中的源码/文档不一致）；时长来自 `focus.*` 设置；结束通知受 `notifications.focusEnd` 与 `focus.sound` 控制。
- 关联 FLOW_ID：FOCUS_TIMER_001、FOCUS_SAVE_001、FOCUS_DELETE_001、FOCUS_TASK_LINK_001。

## 习惯
- 功能域：习惯新建/编辑/删除、每日打卡/取消、今日进度、连续天数、完成率、30 天热力图历史。
- 功能范围说明：习惯支持 daily/weekly/interval 频率、目标次数、图标/颜色、提醒时间；列表返回今日打卡与统计；展开时按 30 天区间加载 `habit_logs`。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/habits.md`
- 主要入口页面：`/habits`；习惯编辑弹层。
- 高影响提示：写 `habits`/`habit_logs`/`changes`；打卡按 `(habit_id,date)` 唯一索引切换 0/1；删除习惯会软删除其全部打卡记录，但当前未写 outbox（见报告）。
- 关联 FLOW_ID：HABIT_CREATE_001、HABIT_UPDATE_001、HABIT_DELETE_001、HABIT_CHECKIN_001、HABIT_HISTORY_001。

## 统计
- 功能域：统计概览卡片与最近 30 天趋势图。
- 功能范围说明：概览返回今日/本周/本月完成数、完成率、今日/本周专注分钟、习惯完成率、连续天数、活跃与逾期数；趋势按天返回完成数、专注分钟、习惯打卡数。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/stats.md`
- 主要入口页面：`/stats`。
- 高影响提示：只读聚合，读取 `tasks`、`focus_sessions`、`habit_logs`；不写库、不产生 `changes`；刷新按钮重新调用 `StatsService.Overview`/`Trend`。
- 关联 FLOW_ID：STATS_OVERVIEW_001、STATS_TREND_001。