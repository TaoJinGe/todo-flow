# TREE_MAP · server/migrations

> 覆盖内嵌数据库迁移。修改影响服务端 schema 与升级。

server/migrations/0001_init.sql —— 初始 schema：users/devices/entities/sync_mutations（影响库结构）
server/migrations/embed.go —— go:embed 暴露 SQL 迁移文件系统（影响迁移加载）
server/migrations/0002_device_token_version.sql —— 设备令牌版本字段（refresh token 轮换/重放拒绝；影响认证安全）
server/migrations/0003_login_failures.sql —— 登录失败计数与临时锁定表（影响账号防爆破）
