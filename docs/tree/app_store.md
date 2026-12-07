# TREE_MAP · app/store

> 覆盖 `app/store/`：SQLite 仓储与 outbox。每个文件一个实体或一类操作。修改影响本地数据与增量同步。

app/store/changes.go —— outbox 变更日志写入、待推送查询、标记已同步与清理（影响增量同步）（关联 FLOW_ID：SYNC_PUSH_001）
app/store/dump.go —— 全库导出读取：任务/清单/标签/提醒/附件/习惯等快照（影响导出内容）（关联 FLOW_ID：EXPORT_JSON_001）
app/store/focus.go —— 专注记录保存、查询与删除（影响专注历史与统计）（关联 FLOW_ID：FOCUS_SAVE_001、FOCUS_DELETE_001）
app/store/focus_test.go —— 专注记录仓储测试：本地时间口径与增删查（影响回归保护）
app/store/habits.go —— 习惯读取、连续天数/完成率计算与到期判断（影响习惯页展示）（关联 FLOW_ID：HABIT_HISTORY_001、HABIT_CHECKIN_001）
app/store/habits_write.go —— 习惯增删改与打卡写入（影响习惯数据）（关联 FLOW_ID：HABIT_CHECKIN_001、HABIT_UPDATE_001）
app/store/json.go —— JSON 序列化/反序列化小工具（影响快照字段编解码）
app/store/lists.go —— 清单与文件夹 CRUD、内置清单初始化与排序（影响侧边栏结构）（关联 FLOW_ID：LIST_CREATE_001、LIST_UPDATE_001、LIST_DELETE_001）
app/store/settings.go —— 设置读写、默认值合并、类型校验与重置（影响设置持久化）（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_RESET_001）
app/store/stats.go —— 统计聚合：完成数、专注时长、习惯完成情况（影响统计页数据）（关联 FLOW_ID：STATS_OVERVIEW_001、STATS_TREND_001）
app/store/sync_apply.go —— 应用远端变更到本地，含墓碑/硬删除与冲突保护（影响同步结果）（关联 FLOW_ID：SYNC_PULL_001）
app/store/tags.go —— 标签 CRUD、使用计数与变更记录（影响标签数据）（关联 FLOW_ID：TAG_CREATE_001、TAG_ASSIGN_001）
app/store/tasks_core.go —— 任务核心：建表扫描、校验、象限映射与 outbox 记录（影响任务读写基础）（关联 FLOW_ID：TASK_CREATE_001、TASK_COMPLETE_001）
app/store/tasks_meta.go —— 任务扩展读取：标签、子任务计数、详情组装与提醒复制（影响任务详情）（关联 FLOW_ID：TASK_UPDATE_001）
app/store/tasks_ops.go —— 任务排序、跨清单移动与复制（影响拖拽与快捷操作）（关联 FLOW_ID：TASK_REORDER_001、TASK_MOVE_001、TASK_DUPLICATE_001）
app/store/tasks_query.go —— 任务查询条件与排序拼装（影响列表/看板筛选）（关联 FLOW_ID：TASK_SEARCH_001）
app/store/tasks_read.go —— 任务分组（按清单/优先级/日期/标签）与计数（影响分组视图）（关联 FLOW_ID：BOARD_LOAD_001、QUADRANT_LOAD_001）
app/store/tasks_reminders.go —— 提醒与附件元数据的增删查（影响提醒与附件）（关联 FLOW_ID：REMINDER_CREATE_001、REMINDER_DELETE_001、TASK_ATTACHMENT_001）
app/store/tasks_trash.go —— 软删除、恢复、清空回收站与超期清理（影响回收站）（关联 FLOW_ID：TASK_DELETE_001、TASK_RESTORE_001、TASK_EMPTY_TRASH_001）
app/store/tasks_write.go —— 任务创建/更新/完成状态与批量写入事务（影响任务数据一致性）（关联 FLOW_ID：TASK_CREATE_001、TASK_UPDATE_001、TASK_COMPLETE_001、TASK_BULK_001）
app/store/tasks_test.go —— 仓储层集成测试：创建、重复任务、回收站、标签与设置回滚（影响回归保护）
app/store/perf_test.go —— 2000 任务列表/搜索性能回归测试（影响大数据量查询性能）

app/store/lists_delete.go —— 清单/文件夹删除与任务迁移、同步变更记录（影响清单删除与任务归属）
app/store/sync_apply_test.go —— 远端设置作用域/类型过滤测试（影响同步安全回归）
app/store/sync_apply_remote_test.go —— 冲突强制应用服务端版本测试（影响同步一致性回归）
app/store/tasks_tree.go —— 任务树/子任务递归收集（影响硬删除级联）
app/store/ics_imports.go —— ICS UID 已导入查询与记录（影响重复导入）
app/store/settings_reset_test.go —— 全部恢复默认且保留任务数据的单测（影响设置中心回归）
app/store/settings_persist_test.go —— 全部 94 个设置键跨库重开持久化单测（影响设置中心验收）
app/store/sections.go —— 任务分组 CRUD、排序、删除后移回未分组与 outbox 记录
app/store/sections_test.go —— 分组创建/分组查询/删除迁移任务单测
