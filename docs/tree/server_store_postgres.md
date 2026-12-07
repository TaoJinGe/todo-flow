# TREE_MAP · server/internal/store/postgres

> 覆盖 PostgreSQL 仓储实现。修改影响生产数据读写与同步一致性。

server/internal/store/postgres/store.go —— PostgreSQL 仓储装配，聚合用户/设备/同步实现（影响生产仓储）
server/internal/store/postgres/users.go —— 用户创建与按邮箱/ID 查询（影响账号数据）（关联 FLOW_ID：SYNC_REGISTER_001）
server/internal/store/postgres/devices.go —— 设备创建、查询、列举、吊销与活跃更新（影响设备数据）（关联 FLOW_ID：SYNC_DEVICES_001、DEVICE_REVOKE_001）
server/internal/store/postgres/sync.go —— 事务内应用 mutation、写实体快照与分页拉取（影响同步数据一致性）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/store/postgres/integration_test.go —— 真实 PostgreSQL 集成测试（影响回归保护）
server/internal/store/postgres/login_guard.go —— PostgreSQL 登录失败计数/锁定（影响账号安全）
