# TREE_MAP · frontend/src/router

> 覆盖前端路由。修改影响页面可达性与默认落地页。

frontend/src/router/index.ts —— 哈希路由表：`/` 为待办主页，保留已完成/回收站/搜索/设置/登录/专注悬浮窗，其余旧路径一律兜底回 `/`（影响页面导航）