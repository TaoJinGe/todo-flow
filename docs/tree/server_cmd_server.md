# TREE_MAP · server/cmd/server

> 覆盖服务端可执行入口。修改影响启动、关闭与容器健康检查。

server/cmd/server/main.go —— 服务端启动：配置、数据库、迁移、JWT、仓储、路由、监听与优雅退出（影响全部服务）
server/cmd/server/healthcheck.go —— 健康检查子命令：探测 /api/health 并返回退出码（影响容器检查）