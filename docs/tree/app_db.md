# TREE_MAP · app/db

> 覆盖 `app/db/`：SQLite 连接、PRAGMA、版本化迁移与建表 DDL。修改影响全部本地数据读写。

app/db/db.go —— 连接打开、PRAGMA、只读/替换打开、完整性检查与事务封装（影响所有仓储）
app/db/migrate.go —— 按版本顺序执行迁移并记录 schema_migrations（影响升级与数据兼容）
app/db/schema.go —— V1 全量建表 DDL，本地数据结构唯一来源（影响表结构与同步负载）
app/db/integrity_test.go —— 孤儿数据完整性检查单测（影响诊断回归）
app/db/migrations_v2.go —— 本地 schema v2：ICS 导入 UID 去重表（影响导入幂等）
app/db/migrations_v3.go —— 任务自定义分组表与 tasks.section_id 迁移
app/db/migrations_v4.go —— 既有清单默认按自定义分组显示
