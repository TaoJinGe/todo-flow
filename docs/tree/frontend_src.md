# TREE_MAP · frontend/src（根文件）

> 覆盖 `frontend/src/` 直接存放的入口与类型文件；子目录各有独立 TREE_MAP。

frontend/src/App.vue —— 全局布局骨架：三栏网格、侧栏/详情拖拽宽度与弹层挂载（影响全局布局与公共区域）
frontend/src/main.ts —— 创建应用并注册 Pinia、Router、i18n 与全局样式（影响启动链路）
frontend/src/types.ts —— 统一导出 Wails 类型与视图类型（影响全前端类型契约）
frontend/src/vite-env.d.ts —— Vite 客户端类型引用声明（影响 TS 环境类型）