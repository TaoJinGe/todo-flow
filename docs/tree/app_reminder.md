# TREE_MAP · app/reminder

> 覆盖 `app/reminder/`：本地提醒调度。修改影响提醒触达时机与去重。

app/reminder/scheduler.go —— 定时轮询任务提醒、逾期提醒、每日摘要与习惯提醒，推送事件到前端（影响提醒与通知）（关联 FLOW_ID：REMINDER_FIRE_001、REMINDER_OVERDUE_001、REMINDER_DIGEST_001、REMINDER_HABIT_001）
app/reminder/scheduler_test.go —— 提醒调度测试：触发时机、去重与摘要生成（影响回归保护）