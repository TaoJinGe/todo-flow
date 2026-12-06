# TREE_MAP · server/internal/db

> 覆盖 PostgreSQL 连接与迁移执行。修改影响数据库启动与升级安全。

server/internal/db/db.go —— pgxpool 连接池创建与 ping（影响全部数据库访问）
server/internal/db/migrate.go —— 读取内嵌迁移、按版本排序执行并记录 schema_migrations（影响升级）
server/internal/db/migrate_test.go —— 内嵌迁移可加载性测试（影响回归保护）