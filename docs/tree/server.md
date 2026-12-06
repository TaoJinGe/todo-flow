# TREE_MAP · server（模块根）

> 覆盖 `server/` 根目录文件。子包各有独立 TREE_MAP。

server/go.mod —— 服务端独立 module 定义与依赖版本（影响服务端构建）
server/go.sum —— 服务端依赖校验和（影响依赖可复现）