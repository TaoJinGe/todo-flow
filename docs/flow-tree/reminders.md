# FLOW_TREE —— 提醒与通知

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（提醒与通知）。
> 覆盖页面：任务详情“提醒”区、`/settings/notifications`、应用内提醒 toast、系统通知。
> 事实来源：`frontend/src/components/task/ReminderList.vue`、`frontend/src/views/settings/SettingsNotifications.vue`、`frontend/src/composables/useAppBootstrap.ts`、`app/reminder/scheduler.go`、`app/store/tasks_reminders.go`、`app/platform/{desktop,notify,autostart}.go`、`app/service/desktop_service.go`。
> 约定：提醒的创建/删除走 Wails 绑定；触发是桌面端后台调度，没有前端定时器。本文件 ≤300 行。

## REMINDER_CREATE_001
- FLOW_ID：REMINDER_CREATE_001
- 功能名称：给任务添加相对或绝对时间提醒
- 入口页面：任务详情“提醒”区。
- 触发点：“添加提醒”菜单中的“到期时/提前 5/10/30/60/1440 分钟”；自定义日期时间 + “添加”。
- 前端文件：`frontend/src/components/task/ReminderList.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`addPreset(minutes)`/`addCustom()` → `tasksStore.addReminder(taskId, offsetMinutes, absolute)` → `platform.tasks.addReminder()`；随后 `reloadSelection()`。
- API/后端入口：Wails `TaskService.AddReminder(taskId, offsetMinutes, absolute)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_reminders.go`（`AddReminder`）、`app/util/dates.go`（`RemindAtFrom`）。
- 数据影响：写 `reminders`（id/task_id/remind_at/offset_minutes/sent=0/version）与 `changes`（entity=reminder）；相对提醒必须已有 `due_date` 或 `due_time`，否则报错。
- 状态变化：`tasks.detail.reminders` 重新加载、提醒 chip 出现；toast 保存成功；`tasks:changed` 广播；`reminders.sent` 初始为 0。
- 关联功能：TASK_UPDATE_001、REMINDER_FIRE_001、REMINDER_DELETE_001、REMINDER_SNOOZE_001。
- 风险等级：中
- 验证方式：界面给有截止时间的任务添加“提前 10 分钟”，断言 `reminders.remind_at = 截止时间 - 10 分钟`、`offset_minutes=10`、`sent=0`、`changes` 新增；无截止时间时添加相对提醒断言报错；自定义提醒断言 `offset_minutes=-1`。

## REMINDER_DELETE_001
- FLOW_ID：REMINDER_DELETE_001
- 功能名称：删除任务提醒
- 入口页面：任务详情“提醒”区已添加的提醒 chip。
- 触发点：提醒 chip 的“×”。
- 前端文件：`frontend/src/components/task/ReminderList.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`remove(reminder)` → `tasksStore.deleteReminder(id)` → `platform.tasks.deleteReminder()`；随后 `reloadSelection()`。
- API/后端入口：Wails `TaskService.DeleteReminder(id)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_reminders.go`（`DeleteReminder`）。
- 数据影响：写 `reminders.deleted_at`/`updated_at`/`version` 与 `changes`（entity=reminder，payload 含 `deletedAt`）。
- 状态变化：`tasks.detail.reminders` 重新加载、chip 消失；调度器不再扫描到该提醒（`deleted_at` 非空）。
- 关联功能：REMINDER_CREATE_001、REMINDER_FIRE_001。
- 风险等级：中
- 验证方式：界面删除提醒，断言 chip 消失、`reminders.deleted_at` 非空、`changes` 新增；等待调度器下一轮（≤30 秒）断言不再弹该提醒；`go test ./app/store -run TestTaskCreateAndQuery` 回归。

## REMINDER_FIRE_001
- FLOW_ID：REMINDER_FIRE_001
- 功能名称：到期提醒触发系统通知并标记已发送
- 入口页面：无页面入口（后台调度）；通知弹出在系统通知中心。
- 触发点：`app/reminder/scheduler.go` 的 30 秒 ticker。
- 前端文件：`frontend/src/composables/useAppBootstrap.ts`（监听 `reminder:fired` 显示 toast 与“稍后”动作）。
- 前端函数或事件：`events.on('reminder:fired')` → `ui.toast(...)`，动作按钮调用 `platform.tasks.addReminder`。
- API/后端入口：无 HTTP；`Scheduler.fireTaskReminders()` 直接查库与发通知。
- 后端核心文件：`app/reminder/scheduler.go`（`Start`/`tick`/`fireTaskReminders`）、`app/platform/desktop.go`（`Notify`）、`app/platform/notify.go`。
- 数据影响：读 `reminders`/`tasks`；写 `reminders.sent=1`/`updated_at`；若 `notifications.repeatIntervalMinutes > 0` 追加一条新 `reminders` 行（当前直插，不写 `changes`，见报告）。
- 状态变化：系统通知（受 `notifications.enabled`/免打扰/内容隐藏/声音控制）；`reminder:fired` 事件携带 `taskId/title`；前端 toast 显示提醒与“稍后”；`Sent=true` 后不再重复触发。
- 关联功能：REMINDER_CREATE_001、REMINDER_SNOOZE_001、NOTIFY_TEST_001、SETTINGS_SAVE_001。
- 风险等级：中
- 验证方式：创建 1 分钟后到期的提醒并保持应用运行，断言 ≤30 秒后系统通知出现、前端 toast 出现、`reminders.sent=1`；再次等待断言不重复通知；开启 `repeatIntervalMinutes=5` 后断言生成下一条提醒。

## REMINDER_SNOOZE_001
- FLOW_ID：REMINDER_SNOOZE_001
- 功能名称：在提醒 toast 中稍后提醒
- 入口页面：应用内提醒 toast 的“稍后”按钮。
- 触发点：`reminder:fired` 事件触发的 toast 动作。
- 前端文件：`frontend/src/composables/useAppBootstrap.ts`、`frontend/src/stores/ui.ts`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：toast action `run()` → `platform.tasks.addReminder(taskId, -1, at)`；`at = now + notifications.snoozeMinutes * 60000`；随后 `tasks.reloadSelection()`。
- API/后端入口：Wails `TaskService.AddReminder`。
- 后端核心文件：`app/store/tasks_reminders.go`（`AddReminder` 绝对时间分支）。
- 数据影响：新增 `reminders` 行（`offset_minutes=-1`、`remind_at=稍后时间`、`sent=0`）与 `changes`。
- 状态变化：toast 关闭、`tasks.detail.reminders` 重新加载（若当前任务打开）、`settings.values['notifications.snoozeMinutes']` 决定延迟分钟数（默认 10）。
- 关联功能：REMINDER_FIRE_001、REMINDER_CREATE_001、SETTINGS_SAVE_001。
- 风险等级：中
- 验证方式：把 `notifications.snoozeMinutes` 设为 1，触发提醒后点“稍后”，断言新增 `reminders` 行 `remind_at≈now+1min`、`offset_minutes=-1`，1 分钟后再次触发；把该设置设为 0 时断言回退 10 分钟。

## REMINDER_OVERDUE_001
- FLOW_ID：REMINDER_OVERDUE_001
- 功能名称：每日逾期任务提醒
- 入口页面：无页面入口；系统通知。
- 触发点：调度器 tick；`notifications.overdue=true`。
- 前端文件：无（前端只显示系统通知）。
- 前端函数或事件：无。
- API/后端入口：`Scheduler.fireOverdueReminders()`。
- 后端核心文件：`app/reminder/scheduler.go`、`app/platform/desktop.go`（`Notify`）。
- 数据影响：读 `tasks`（未删除、无父任务、status='todo'、`due_date < 今天`）；写 `sync_state` 键 `overdue:<YYYY-MM-DD>` 去重；不写 `changes`。
- 状态变化：当天首次 tick 发一次通知，内容受 `notifications.hideContent` 影响；`sync_state` 标记后当天不再重复。
- 关联功能：REMINDER_DIGEST_001、SETTINGS_SAVE_001、STATS_OVERVIEW_001。
- 风险等级：低
- 验证方式：创建一个昨天到期的未完成任务，开启 `notifications.overdue`，重启应用后断言收到一次逾期通知；检查 `sync_state` 存在 `overdue:<今天>` 且值为 1；同日再次 tick 断言不重复。

## REMINDER_DIGEST_001
- FLOW_ID：REMINDER_DIGEST_001
- 功能名称：每日待办摘要提醒
- 入口页面：`/settings/notifications` 的“每日摘要”开关与时间。
- 触发点：调度器 tick；`notifications.dailyDigest=true` 且当前时间 ≥ `dailyDigestTime`。
- 前端文件：`frontend/src/views/settings/SettingsNotifications.vue`、`frontend/src/components/settings/SettingToggle.vue`、`SettingText.vue`。
- 前端函数或事件：设置保存走 `SETTINGS_SAVE_001`；无独立前端动作。
- API/后端入口：`Scheduler.fireDailyDigest()`。
- 后端核心文件：`app/reminder/scheduler.go`、`app/platform/desktop.go`（`Notify`）。
- 数据影响：读 `tasks`（未删除、无父任务、todo、`due_date <= 今天`）；写 `sync_state` 键 `digest:<YYYY-MM-DD>`；不写 `changes`。
- 状态变化：达标当天发送一次摘要通知；`hideContent` 开启时不显示数量；`sync_state` 标记防重。
- 关联功能：REMINDER_OVERDUE_001、SETTINGS_SAVE_001。
- 风险等级：低
- 验证方式：开启每日摘要并把时间设为当前时间前 1 分钟，断言下一轮 tick 收到摘要通知；检查 `sync_state` 的 `digest:<今天>`；同日重复 tick 断言不重复；关闭开关断言不再发送。

## REMINDER_HABIT_001
- FLOW_ID：REMINDER_HABIT_001
- 功能名称：未打卡习惯的定时提醒
- 入口页面：`/settings/notifications` 的“习惯提醒”开关；习惯编辑器的提醒时间。
- 触发点：调度器 tick；`notifications.habitReminder=true`；习惯 `reminder_time` 已到且当天未打卡。
- 前端文件：`frontend/src/views/settings/SettingsNotifications.vue`、`frontend/src/components/habits/HabitEditor.vue`。
- 前端函数或事件：设置保存走 `SETTINGS_SAVE_001`；习惯提醒时间随 `HABIT_CREATE_001`/`HABIT_UPDATE_001` 写入。
- API/后端入口：`Scheduler.fireHabitReminders()`。
- 后端核心文件：`app/reminder/scheduler.go`、`app/store/habits.go`、`app/platform/desktop.go`（`Notify`）。
- 数据影响：读 `habits`（未删除、未归档、`reminder_time<>''`）与 `habit_logs`（当天 count>0）；写 `sync_state` 键 `habit:<habitId>:<date>`；不写 `changes`。
- 状态变化：当天到点且未打卡时发一次通知；已打卡或已提醒过则跳过；`sync_state` 去重。
- 关联功能：HABIT_CREATE_001、HABIT_UPDATE_001、HABIT_CHECKIN_001、SETTINGS_SAVE_001。
- 风险等级：低
- 验证方式：创建提醒时间为当前时间前 1 分钟的习惯并保持未打卡，断言下一轮 tick 收到通知；检查 `sync_state` 的 `habit:<id>:<今天>`；打卡后次日再测断言不再提醒。

## NOTIFY_TEST_001
- FLOW_ID：NOTIFY_TEST_001
- 功能名称：发送测试系统通知
- 入口页面：`/settings/notifications` 的“测试通知”按钮。
- 触发点：点击“测试通知”。
- 前端文件：`frontend/src/views/settings/SettingsNotifications.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`testNotification()` → `platform.desktop.testNotification()`；成功后 toast，失败显示错误。
- API/后端入口：Wails `DesktopService.TestNotification()`。
- 后端核心文件：`app/service/desktop_service.go`、`app/platform/notify.go`、`app/platform/i18n.go`。
- 数据影响：只读 `settings.notifications.enabled`；不写数据库、不产生 `changes`；仅调用系统通知 API。
- 状态变化：`testing` 按钮状态、成功/失败 toast；`notifications.enabled=false` 时返回“系统通知已在设置中禁用”。
- 关联功能：REMINDER_FIRE_001、SETTINGS_SAVE_001。
- 风险等级：低
- 验证方式：点击“测试通知”断言系统通知出现且 toast 提示成功；关闭 `notifications.enabled` 后再次点击断言提示已被禁用；检查 `changes` 与 `settings` 无写入。