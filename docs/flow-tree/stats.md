# FLOW_TREE —— 统计

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_time.md`（统计）。
> 覆盖页面：`/stats`。
> 事实来源：`frontend/src/views/StatsView.vue`、`frontend/src/components/stats/{StatCard,TrendChart}.vue`、`frontend/src/platform/desktop.ts`、`app/service/stats_service.go`、`app/store/stats.go`。
> 约定：所有数值由 Go 端聚合，前端只展示，不重算口径；只读。本文件 ≤300 行。

## STATS_OVERVIEW_001
- FLOW_ID：STATS_OVERVIEW_001
- 功能名称：加载统计概览卡片
- 入口页面：`/stats`。
- 触发点：页面挂载；点击“刷新”。
- 前端文件：`frontend/src/views/StatsView.vue`、`frontend/src/components/stats/StatCard.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`load()` → `platform.stats.overview()`；`cards` 计算属性映射 10 个指标。
- API/后端入口：Wails `StatsService.Overview()`。
- 后端核心文件：`app/service/stats_service.go`、`app/store/stats.go`（`Overview`/`completedByLocalDate`/`focusByLocalDate`/`habitSummary`）。
- 数据影响：只读 `tasks`（完成数、活跃、逾期）、`focus_sessions`（今日/本周分钟）、`habits`/`habit_logs`（习惯完成率/连续天数）；不写库、不产生 `changes`。
- 状态变化：`overview`、`loading`、`error` 更新；`cards` 展示今日/本周/本月完成、完成率、今日/本周专注、习惯完成率、连续天数、活跃、逾期。
- 关联功能：STATS_TREND_001、TASK_COMPLETE_001、FOCUS_SAVE_001、HABIT_CHECKIN_001。
- 风险等级：低
- 验证方式：完成 1 个任务、保存 1 条专注、打卡 1 个习惯后进入 `/stats`，断言今日完成数/专注分钟/习惯率与数据库聚合一致；点“刷新”断言重新请求且数值更新；后端不可用时断言错误与重试按钮。

## STATS_TREND_001
- FLOW_ID：STATS_TREND_001
- 功能名称：加载最近 30 天完成/专注/习惯趋势
- 入口页面：`/stats` 趋势图。
- 触发点：页面挂载；点击“刷新”；概览加载后并行请求。
- 前端文件：`frontend/src/views/StatsView.vue`、`frontend/src/components/stats/TrendChart.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`load()` → `platform.stats.trend(30)`；`hasTrend` 判断是否展示图表或空状态。
- API/后端入口：Wails `StatsService.Trend(days)`。
- 后端核心文件：`app/service/stats_service.go`、`app/store/stats.go`（`Trend`）、`app/db/schema.go`。
- 数据影响：只读 `tasks`（按本地完成日期聚合）、`focus_sessions`（按本地日期聚合分钟）、`habit_logs`（按日期聚合打卡数）；不写库、不产生 `changes`。
- 状态变化：`trend` 更新、`hasTrend` 决定显示 `TrendChart` 或空状态；`loading`/`error` 切换；图表点数固定 30。
- 关联功能：STATS_OVERVIEW_001、HABIT_HISTORY_001、FOCUS_SAVE_001。
- 风险等级：低
- 验证方式：连续 3 天有完成任务/专注记录时断言趋势图对应日期点非零、总点数为 30；全部为 0 时断言显示空状态；点击刷新断言重新请求且 `changes` 数量不变。