# TREE_MAP · server/internal/buildinfo

> 覆盖构建版本信息。修改影响版本号展示与健康检查响应。

server/internal/buildinfo/version.go —— 通过 ldflags 注入的版本/提交/构建时间字符串组装（影响版本展示）