# TREE_MAP · frontend/src/components/focus

> 覆盖专注（番茄钟）组件。修改影响专注计时、选任务与历史。

frontend/src/components/focus/FocusTimer.vue —— 番茄钟主界面：计时环、开始/暂停/结束与模式切换（影响专注操作）（关联 FLOW_ID：FOCUS_TIMER_001）
frontend/src/components/focus/FocusTaskPicker.vue —— 为本次专注选择关联任务（影响专注与任务关联）（关联 FLOW_ID：FOCUS_TASK_LINK_001）
frontend/src/components/focus/FocusHistory.vue —— 专注历史列表与时长统计（影响专注记录展示）（关联 FLOW_ID：FOCUS_DELETE_001）
frontend/src/components/focus/useFocusTimer.ts —— 计时状态机、秒表/番茄模式与记录保存（影响专注数据）（关联 FLOW_ID：FOCUS_SAVE_001）
frontend/src/components/focus/useFocusSessions.ts —— 专注记录加载、今日分钟数与时间格式（影响专注历史与统计）（关联 FLOW_ID：FOCUS_SAVE_001）