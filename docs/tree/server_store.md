# TREE_MAP · server/internal/store

> 覆盖仓储接口层。修改影响内存/PostgreSQL 两种实现的契约。

server/internal/store/store.go —— 仓储接口与 ErrNotFound/ErrDuplicate 定义（影响服务层契约）