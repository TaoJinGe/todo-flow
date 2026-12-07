# TREE_MAP · server/internal/store/memory

> 覆盖内存仓储实现（测试用）。修改影响处理器测试的稳定性。

server/internal/store/memory/store.go —— 内存仓储装配，聚合用户/设备/同步实现（影响测试）
server/internal/store/memory/users.go —— 内存用户创建与按邮箱/ID 查询（影响测试）
server/internal/store/memory/devices.go —— 内存设备创建、查询、吊销与活跃时间更新（影响测试）
server/internal/store/memory/sync.go —— 内存推送应用与按序拉取（影响测试）
server/internal/store/memory/login_guard.go —— 内存登录失败/锁定实现（影响认证测试）
server/internal/store/memory/sync_quota_test.go —— 单用户实体配额拒绝测试（影响容量安全）
