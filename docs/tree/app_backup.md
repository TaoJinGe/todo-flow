# TREE_MAP · app/backup

> 覆盖 `app/backup/`：备份、恢复与多格式导入导出。修改影响用户数据迁移与恢复安全。

app/backup/backup.go —— 备份管理器：VACUUM INTO 快照、列举、清理、校验与到期自动备份（影响备份文件生成与保留）（关联 FLOW_ID：BACKUP_CREATE_001、BACKUP_AUTO_001、BACKUP_VERIFY_001）
app/backup/backup_test.go —— 备份/恢复与导入导出的集成测试（影响回归保护）
app/backup/export.go —— 导出器：把全库收集为 JSON/CSV/ICS 并写文件（影响导出结果格式）（关联 FLOW_ID：EXPORT_JSON_001、EXPORT_CSV_001、EXPORT_ICS_001）
app/backup/import_csv.go —— 滴答清单 CSV 导入流程：落库、清单/标签匹配与优先级映射（影响外部数据迁入）
app/backup/import_csv_parse.go —— 滴答清单 CSV 解析与表头归一化（影响 CSV 导入字段识别）（关联 FLOW_ID：IMPORT_CSV_001）
app/backup/import_ics.go —— ICS 日历解析与导入（影响日历事件迁入）（关联 FLOW_ID：IMPORT_ICS_001）
app/backup/import_json.go —— 原生 JSON 备份解析与全量导入，含清单/标签/任务落库（影响恢复正确性）（关联 FLOW_ID：IMPORT_JSON_001）
app/backup/types.go —— 备份/导出/导入共用的数据结构定义（影响包内数据契约）
app/backup/transaction.go —— 导入前快照与失败整体回滚（影响导入一致性）
app/backup/transaction_test.go —— 回滚与 CSV 去重单测（影响导入回归）
app/backup/backup_restore_test.go —— 备份列表过滤、恢复自校验与 outbox/游标重置测试（影响恢复安全回归）
