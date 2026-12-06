# TREE_MAP · frontend/src/components/calendar

> 覆盖日历组件：月/周/日视图、时间网格、工具栏与日期计算。修改影响日历页全部交互。

frontend/src/components/calendar/CalendarMonth.vue —— 月视图网格：日期格、任务条与跨日排布（影响月历）（关联 FLOW_ID：CALENDAR_LOAD_001、CALENDAR_QUICK_ADD_001）
frontend/src/components/calendar/CalendarWeek.vue —— 周视图容器，组合时间网格与全天任务（影响周日历）（关联 FLOW_ID：CALENDAR_LOAD_001）
frontend/src/components/calendar/CalendarDay.vue —— 日视图容器，组合时间网格与当天任务（影响日日历）（关联 FLOW_ID：CALENDAR_LOAD_001）
frontend/src/components/calendar/CalendarTimeGrid.vue —— 周/日共用时间网格：时段刻度、任务块与拖拽（影响时间轴交互）（关联 FLOW_ID：CALENDAR_DRAG_001、CALENDAR_QUICK_ADD_001）
frontend/src/components/calendar/CalendarToolbar.vue —— 日历工具栏：前后翻页、今天、视图切换与筛选（影响日历导航）（关联 FLOW_ID：CALENDAR_LOAD_001）
frontend/src/components/calendar/CalendarTaskChip.vue —— 日历内任务条：颜色、完成态与点击打开详情（影响任务打开入口）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/calendar/useCalendar.ts —— 日历状态：当前日期、视图模式、视图切换与日期计算（影响日历数据组织）（关联 FLOW_ID：CALENDAR_LOAD_001）
frontend/src/components/calendar/useTimeGrid.ts —— 时间网格定位与拖拽换算工具（影响时间块交互）（关联 FLOW_ID：CALENDAR_DRAG_001）
frontend/src/components/calendar/dateNote.ts —— 日期备注：农历与节假日短标签（影响日历格注释）（关联 FLOW_ID：CALENDAR_DISPLAY_001）