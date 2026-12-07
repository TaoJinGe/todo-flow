# TREE_MAP · docker

> 覆盖自托管同步服务端容器化文件。修改影响服务端部署与运维（本机无 Docker，未实测）。

docker/docker-compose.yml —— server + PostgreSQL 编排：健康检查与网络隔离（影响部署拓扑）
docker/Dockerfile.server —— 服务端多阶段镜像：alpine 构建、distroless 运行（影响镜像）
docker/Dockerfile.server.dockerignore —— 裁剪构建上下文为 server/，避免泄露 .env 与前端依赖（影响构建上下文）
docker/.env.example —— 部署环境变量模板：数据库、JWT 密钥、CORS 与时区（影响部署配置）
docker/.gitignore —— 忽略本地 `.env` 等敏感文件（影响提交范围）
docker/README.md —— Docker 部署、反向代理、备份恢复与安全清单（影响运维）
docker/Caddyfile —— 内置 Caddy 反向代理：自动 HTTPS、HSTS、4 MiB 请求体与安全头
