# TREE_MAP · frontend/src/views

> 覆盖页面级视图。修改影响路由页面整体行为（`views/settings/` 另有独立 TREE_MAP）。

frontend/src/views/ListView.vue —— 列表视图：今天/收件箱/清单/已完成等视图的任务列表与批量操作；看板模式下查询始终包含已完成任务（交由每列底部折叠展示）（影响主工作区）（关联 FLOW_ID：TASK_CREATE_001、TASK_BULK_001）
frontend/src/views/CalendarView.vue —— 日历页：视图切换、日期导航与任务排期（影响日历页）（关联 FLOW_ID：CALENDAR_LOAD_001）
frontend/src/views/QuadrantView.vue —— 四象限页：任务按优先级归类与拖拽（影响四象限页）（关联 FLOW_ID：QUADRANT_LOAD_001）
frontend/src/views/FocusView.vue —— 专注页：计时、任务选择、历史与统计（影响专注页）（关联 FLOW_ID：FOCUS_TIMER_001）
frontend/src/views/HabitsView.vue —— 习惯页：习惯列表、打卡与热力图（影响习惯页）（关联 FLOW_ID：HABIT_CHECKIN_001）
frontend/src/views/StatsView.vue —— 统计页：完成趋势、专注与习惯指标（影响统计页）（关联 FLOW_ID：STATS_OVERVIEW_001）
frontend/src/views/SearchView.vue —— 搜索页：关键词检索任务并打开详情（影响搜索入口）（关联 FLOW_ID：TASK_SEARCH_001）
frontend/src/views/TrashView.vue —— 回收站：恢复、彻底删除与清空（影响删除恢复）（关联 FLOW_ID：TASK_RESTORE_001、TASK_EMPTY_TRASH_001）
frontend/src/views/FocusFloating.vue —— 专注悬浮窗：只展示计时状态与操作，不持有业务计时逻辑（影响专注悬浮窗）
frontend/src/views/web/WebLoginView.vue —— Web 登录页容器与登录后跳转（影响浏览器端入口）
