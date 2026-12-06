# TREE_MAP · frontend/src/stores

> 覆盖 Pinia 状态。修改影响跨页面共享状态与后端调用。

frontend/src/stores/tasks.ts —— 任务状态与动作：查询、选中、增删改、完成、移动、批量与回收站（影响任务全链路）（关联 FLOW_ID：TASK_CREATE_001、TASK_BULK_001、TASK_MOVE_001）
frontend/src/stores/lists.ts —— 清单/文件夹状态：树结构、内置清单与排序（影响侧边栏与清单页）（关联 FLOW_ID：LIST_CREATE_001、LIST_REORDER_001）
frontend/src/stores/tags.ts —— 标签状态与增删改（影响标签筛选）（关联 FLOW_ID：TAG_CREATE_001、TAG_ASSIGN_001）
frontend/src/stores/settings.ts —— 设置状态：schema/值、getter 与平台副作用（影响主题、语言、快捷键）（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_LANGUAGE_001）
frontend/src/stores/ui.ts —— 界面状态：侧栏/详情宽窄、快速添加、Toast 与确认框（影响全局交互）
frontend/src/stores/sync.ts —— 同步状态：登录/注册/退出、状态轮询与设备管理（影响同步页）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_NOW_001）