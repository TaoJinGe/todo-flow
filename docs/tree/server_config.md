# TREE_MAP · server/internal/config

> 覆盖服务端环境配置。修改影响部署参数与启动校验。

server/internal/config/config.go —— 环境变量配置加载与校验，缺失必填即退出（影响部署）
server/internal/config/config_test.go —— 配置默认值、覆盖与必填校验测试（影响回归保护）