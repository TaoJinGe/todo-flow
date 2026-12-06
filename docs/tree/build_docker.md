# TREE_MAP · build/docker

> 覆盖 Wails 模板 Dockerfile。仅用于模板构建任务，非本项目服务端部署文件（部署用 `docker/Dockerfile.server`）。

build/docker/Dockerfile.server —— Wails 服务模式镜像模板：多阶段构建 + distroless 运行（影响模板镜像）
build/docker/Dockerfile.cross —— 交叉编译镜像：Zig/SDK 支持多平台构建（影响跨平台构建）