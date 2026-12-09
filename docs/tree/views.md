# TREE_MAP · frontend/src/views

> 覆盖页面级视图。修改影响路由页面整体行为（`views/settings/` 另有独立 TREE_MAP）。
> 应用当前只有「待办」一个主页面（看板，列 = 清单）；下列标注「无路由入口」的视图实现仍保留，但入口已移除。

frontend/src/views/ListView.vue —— 待办主页（`/`）：看板列 = 清单，列内一行行任务卡片；同时承担已完成页（影响主工作区）（关联 FLOW_ID：TASK_CREATE_001、TASK_BULK_001）
frontend/src/views/TrashView.vue —— 回收站：恢复、彻底删除与清空（影响删除恢复）（关联 FLOW_ID：TASK_RESTORE_001、TASK_EMPTY_TRASH_001）
frontend/src/views/SearchView.vue —— 搜索页：关键词检索任务并打开详情（影响搜索入口）（关联 FLOW_ID：TASK_SEARCH_001）
frontend/src/views/FocusFloating.vue —— 专注悬浮窗：只展示计时状态与操作，不持有业务计时逻辑（影响专注悬浮窗）
frontend/src/views/web/WebLoginView.vue —— Web 登录页容器与登录后跳转（影响浏览器端入口）
frontend/src/views/CalendarView.vue —— 日历页（当前无路由入口，实现保留）
frontend/src/views/QuadrantView.vue —— 四象限页（当前无路由入口，实现保留）
frontend/src/views/FocusView.vue —— 专注页（当前无路由入口，实现保留）
frontend/src/views/HabitsView.vue —— 习惯页（当前无路由入口，实现保留）
frontend/src/views/StatsView.vue —— 统计页（当前无路由入口，实现保留）
