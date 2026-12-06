# TREE_MAP · app/service

> 覆盖 `app/service/`：暴露给前端的 Wails 绑定服务，每个文件一个业务域。修改影响页面 API 与前端状态。

app/service/task_service.go —— 任务查询/分组/增删改/批量/移动/排序/复制/提醒/回收站绑定入口（影响任务全链路）（关联 FLOW_ID：TASK_CREATE_001、TASK_UPDATE_001、TASK_DELETE_001、TASK_BULK_001）
app/service/list_service.go —— 清单与文件夹的查询、增删改、排序绑定入口（影响侧边栏与清单视图）（关联 FLOW_ID：LIST_CREATE_001、LIST_UPDATE_001、LIST_DELETE_001）
app/service/tag_service.go —— 标签查询与增删改绑定入口（影响标签选择与筛选）（关联 FLOW_ID：TAG_CREATE_001、TAG_ASSIGN_001）
app/service/settings_service.go —— 设置 schema/读取/批量写入/重置与平台即时生效（影响设置中心全部操作）（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_RESET_001）
app/service/habit_service.go —— 习惯增删改、打卡与日志查询入口（影响习惯页）（关联 FLOW_ID：HABIT_CREATE_001、HABIT_CHECKIN_001、HABIT_DELETE_001）
app/service/focus_service.go —— 专注记录保存、查询与删除入口（影响专注页与统计）（关联 FLOW_ID：FOCUS_SAVE_001、FOCUS_DELETE_001）
app/service/stats_service.go —— 统计总览与趋势查询入口（影响统计页图表）（关联 FLOW_ID：STATS_OVERVIEW_001、STATS_TREND_001）
app/service/backup_service.go —— 备份/恢复/校验/导入导出/诊断/缓存清理入口（影响数据安全操作）（关联 FLOW_ID：BACKUP_CREATE_001、BACKUP_RESTORE_001、DATA_INTEGRITY_001）
app/service/sync_service.go —— 同步登录/注册/退出、状态、立即同步与设备管理入口（影响多端同步）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_NOW_001、DEVICE_REVOKE_001）
app/service/update_service.go —— 版本检查、下载、签名校验与安装入口（影响自动更新）（关联 FLOW_ID：UPDATE_CHECK_001、UPDATE_AUTO_001、UPDATE_SIGNATURE_001）
app/service/desktop_service.go —— 窗口控制、通知、附件、文件选择、自启与数据目录入口（影响系统交互）（关联 FLOW_ID：WINDOW_CLOSE_001、TASK_ATTACHMENT_001、NOTIFY_TEST_001）