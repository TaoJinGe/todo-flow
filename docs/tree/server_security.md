# TREE_MAP · server/internal/security

> 覆盖认证与限流安全原语。修改影响登录态、密码存储与抗爆破。

server/internal/security/jwt.go —— HS256 访问/刷新令牌签发、解析与过期校验（影响登录态）（关联 FLOW_ID：SYNC_LOGIN_001）
server/internal/security/password.go —— Argon2id 哈希生成与校验（影响密码存储）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001）
server/internal/security/ratelimit.go —— 基于 IP 的滑动时间窗限流器（影响登录限流）（关联 FLOW_ID：SYNC_LOGIN_001）
server/internal/security/jwt_test.go —— 令牌签发/过期/非法与短密钥测试（影响回归保护）
server/internal/security/password_test.go —— 哈希随机盐与畸形哈希测试（影响回归保护）
server/internal/security/ratelimit_test.go —— 限流窗口滑动与键隔离测试（影响回归保护）