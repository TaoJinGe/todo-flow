# FLOW_TREE —— 清单 / 文件夹 / 标签

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（清单、文件夹与标签）。
> 覆盖页面：左侧边栏“清单”区、清单编辑弹层、任务详情“标签”行。
> 事实来源：`frontend/src/components/layout/{SidebarLists,ListEditorModal}.vue`、`frontend/src/views/ListView.vue`、`frontend/src/components/task/TagPicker.vue`、`frontend/src/stores/{lists,tags,tasks}.ts`、`app/service/{list,tag}_service.go`、`app/store/{lists,tags}.go`。
> 约定：桌面端链路经 `frontend/src/platform/desktop.ts` 调用 Wails 绑定；`changes` 是本地 outbox。本文件 ≤300 行。

## LIST_CREATE_001
- FLOW_ID：LIST_CREATE_001
- 功能名称：新建清单或清单文件夹
- 入口页面：左侧边栏“清单”标题旁“+” → “新建清单/新建文件夹”。
- 触发点：侧栏添加菜单选择类型 → ListEditorModal 填写名称/颜色/图标/所属文件夹 → “保存”。
- 前端文件：`frontend/src/components/layout/SidebarLists.vue`、`frontend/src/components/layout/ListEditorModal.vue`、`frontend/src/stores/lists.ts`。
- 前端函数或事件：`openCreate(kind)`、`save()` → `listsStore.create()` → `platform.lists.create()`。
- API/后端入口：Wails `ListService.Create(model.ListInput)`。
- 后端核心文件：`app/service/list_service.go`、`app/store/lists.go`（`Create`/`EnsureBuiltins`）。
- 数据影响：写 `lists`（id/name/color/icon/kind/folder_id/sort_order/view_mode/sort_by/group_by/archived）、`changes`（entity=list）。
- 状态变化：`lists.lists` 重新加载、`lists.tree` 分组更新；新建成功后跳转 `/list/:id`；`lists:changed` 广播。
- 关联功能：LIST_UPDATE_001、LIST_DELETE_001、TASK_MOVE_001。
- 风险等级：中
- 验证方式：界面侧栏“+”新建清单“测试清单”，断言侧栏出现该清单、`lists` 表新增行且 `changes` 有 entity='list'；再新建文件夹断言 `kind='folder'` 且 `folder_id=''`。

## LIST_UPDATE_001
- FLOW_ID：LIST_UPDATE_001
- 功能名称：编辑清单/文件夹、归档与调整所属文件夹
- 入口页面：侧栏清单/文件夹行“更多”或双击；列表头部“编辑”按钮。
- 触发点：ListEditorModal 修改名称、颜色、图标、文件夹、归档复选框 → “保存”。
- 前端文件：`frontend/src/components/layout/ListEditorModal.vue`、`frontend/src/components/layout/SidebarLists.vue`、`frontend/src/views/ListView.vue`、`frontend/src/stores/lists.ts`。
- 前端函数或事件：`save()`（editing 分支）→ `listsStore.update()` → `platform.lists.update()`。
- API/后端入口：Wails `ListService.Update(model.ListInput)`。
- 后端核心文件：`app/service/list_service.go`、`app/store/lists.go`（`Update`/`applyListInput`）。
- 数据影响：写 `lists` 的 name/color/icon/kind/folder_id/archived/view_mode/sort_by/group_by/rule_json、`updated_at`/`version`、`changes`。
- 状态变化：`lists.lists` 重新加载、侧栏树与当前标题刷新；归档后默认列表查询不再返回该清单；`lists:changed` 广播。
- 关联功能：LIST_CREATE_001、LIST_VIEWMODE_001、TASK_UPDATE_001。
- 风险等级：中
- 验证方式：界面编辑清单改名并勾选归档，断言侧栏名称更新、`lists.archived=1`、`updated_at` 变化、`changes` 新增；取消归档后断言清单重新出现在默认侧栏。

## LIST_DELETE_001
- FLOW_ID：LIST_DELETE_001
- 功能名称：删除清单或清单文件夹
- 入口页面：ListEditorModal 底部“删除”按钮。
- 触发点：编辑弹层“删除”→ 确认对话框 → 确认。
- 前端文件：`frontend/src/components/layout/ListEditorModal.vue`、`frontend/src/stores/lists.ts`、`frontend/src/stores/ui.ts`。
- 前端函数或事件：`remove()` → `ui.askConfirm` → `listsStore.remove()` → `platform.lists.remove()`。
- API/后端入口：Wails `ListService.Delete(id)`。
- 后端核心文件：`app/service/list_service.go`、`app/store/lists.go`（`Delete`）。
- 数据影响：写 `lists.deleted_at` 与 `changes`（仅 list）；删除清单时把其未删除任务 `tasks.list_id` 改为 `inbox`；删除文件夹时把子清单 `lists.folder_id` 清空；收集箱不可删除；被移动的任务/子清单当前未逐条写 `changes`（见报告）。
- 状态变化：`lists.lists`/`tree` 刷新、`tasks.tasks`/`counts` 刷新（服务层同时触发 tasks/lists 变更事件）；侧栏移除该清单。
- 关联功能：LIST_CREATE_001、TASK_MOVE_001、SYNC_PUSH_001。
- 风险等级：高
- 验证方式：运行 `go test ./app/store -run TestListDeleteMovesTasksToInbox`；界面删除含任务的清单，断言清单消失、任务出现在收集箱、`lists.deleted_at` 非空；删除文件夹断言子清单回到根级。

## LIST_REORDER_001
- FLOW_ID：LIST_REORDER_001
- 功能名称：侧栏拖拽调整清单/文件夹顺序
- 入口页面：左侧边栏“清单”区。
- 触发点：清单/文件夹行 `dragstart` → 目标行 `drop`。
- 前端文件：`frontend/src/components/layout/SidebarLists.vue`、`frontend/src/stores/lists.ts`。
- 前端函数或事件：`onDragStart()`、`onDrop()`、`flatten()` → `listsStore.reorder(order)` → `platform.lists.reorder()`。
- API/后端入口：Wails `ListService.Reorder(ids)`。
- 后端核心文件：`app/service/list_service.go`、`app/store/lists.go`（`Reorder`）。
- 数据影响：写 `lists.sort_order`/`updated_at`/`version`、`changes`（每个清单一条 list upsert）。
- 状态变化：`lists.lists` 重新加载、侧栏顺序立即变化；文件夹与清单混排顺序持久化。
- 关联功能：LIST_CREATE_001、BOARD_LOAD_001。
- 风险等级：中
- 验证方式：界面拖动第 3 个清单到第 1 位，刷新页面断言顺序保持；检查 `lists.sort_order` 递增、`changes` 新增对应条数；运行 `go test ./app/store -run TestListDeleteMovesTasksToInbox` 回归。

## LIST_VIEWMODE_001
- FLOW_ID：LIST_VIEWMODE_001
- 功能名称：切换清单的列表/看板视图、排序与分组并持久化
- 入口页面：`/list/:id`、`/today` 等列表页头部工具条。
- 触发点：列表/看板切换按钮；排序下拉；分组下拉；显示/隐藏已完成。
- 前端文件：`frontend/src/views/ListView.vue`、`frontend/src/components/list/ListHeader.vue`、`frontend/src/stores/lists.ts`、`frontend/src/stores/settings.ts`。
- 前端函数或事件：`setMode()`、`changeSort()`、`changeGroup()` → `listsStore.setViewMode()` → `platform.lists.update()`；`toggleCompleted()` → `settings.set('appearance.showCompleted')`。
- API/后端入口：Wails `ListService.Update(model.ListInput)`；显示已完成走 `SettingsService.SetMany`。
- 后端核心文件：`app/service/list_service.go`、`app/store/lists.go`（`Update`）、`app/service/settings_service.go`、`app/store/settings.go`。
- 数据影响：写 `lists.view_mode`/`sort_by`/`group_by`、`changes`；`appearance.showCompleted` 写 `settings`，synced 作用域时写 `changes`（entity=setting）。
- 状态变化：`lists.lists` 刷新、`boardMode`/`sortBy`/`groupBy`/`showCompleted` 更新；仅对具体清单保存视图偏好，`/today` 等内置视图用全局设置。
- 关联功能：BOARD_LOAD_001、SETTINGS_SAVE_001、TASK_REORDER_001。
- 风险等级：中
- 验证方式：界面在 `/list/:id` 切换看板并改排序为“截止日期”，刷新页面断言视图与排序保持、`lists.view_mode='board'`、`sort_by='due'`；在 `/today` 切换只影响全局设置不写清单。

## TAG_CREATE_001
- FLOW_ID：TAG_CREATE_001
- 功能名称：在任务详情中新建标签
- 入口页面：任务详情“标签”行 → 标签选择器输入框。
- 触发点：TagPicker 输入名称 → “添加”或回车。
- 前端文件：`frontend/src/components/task/TagPicker.vue`、`frontend/src/stores/tags.ts`。
- 前端函数或事件：`createTag()` → `tagsStore.create()` → `platform.tags.create()`，随后 `emit('change', [...selected, created.id])`。
- API/后端入口：Wails `TagService.Create(model.TagInput)`。
- 后端核心文件：`app/service/tag_service.go`、`app/store/tags.go`（`Create`）。
- 数据影响：写 `tags`（name/color/created_at/updated_at/version）、`changes`（entity=tag）；新标签通常随即写入 `task_tags`。
- 状态变化：`tags.tags` 重新加载、标签选择器出现新标签并选中；`tags:changed` 广播；任务详情因 tagIds 变化重新加载。
- 关联功能：TAG_ASSIGN_001、TASK_UPDATE_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestTagsAndFilter`；界面在详情输入新标签名回车，断言 `tags` 表新增、选择器出现并选中、`changes` 有 entity='tag'；输入空名称断言不创建。

## TAG_ASSIGN_001
- FLOW_ID：TAG_ASSIGN_001
- 功能名称：给任务添加或移除标签
- 入口页面：任务详情“标签”行。
- 触发点：标签选择器勾选/取消勾选；已选标签 chip 点击“×”。
- 前端文件：`frontend/src/components/task/TagPicker.vue`、`frontend/src/components/task/DetailSchedule.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`toggle(id)` → `emit('change', ids)`；`updateTags(ids)` → `tasks.patch({ tagIds })` → `platform.tasks.update()`。
- API/后端入口：Wails `TaskService.Update(model.TaskInput)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`setTaskTags`）、`app/store/tasks_query.go`（按标签过滤）。
- 数据影响：写 `task_tags`（插入/删除关联）、`tasks.updated_at`/`version`、`changes`（task payload 含 tagIds）。
- 状态变化：`tasks.detail` 重载、标签 chip 更新、列表/看板任务卡标签展示刷新；按标签分组/过滤的视图重新查询。
- 关联功能：TAG_CREATE_001、TASK_UPDATE_001、BOARD_DRAG_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestTagsAndFilter`；界面给任务勾选 2 个标签再取消 1 个，断言 `task_tags` 只剩 1 条、详情 chip 正确、`changes` 新增 task；按标签过滤断言结果匹配。
## SMART_LIST_001
- FLOW_ID：SMART_LIST_001
- 功能名称：创建智能清单并按规则筛选任务
- 入口页面：侧栏「智能清单」→ 新建智能清单
- 触发点：保存按钮 / 侧栏清单点击
- 前端文件：frontend/src/components/layout/SmartListModal.vue、SidebarLists.vue、frontend/src/views/ListView.vue、frontend/src/utils/smartList.ts
- 前端函数或事件：save() → lists.create/update；ListView query → applySmartRule()
- API/后端入口：Wails ListService.Create / ListService.Update / TaskService.List
- 后端核心文件：app/service/list_service.go、app/store/lists.go、app/store/tasks_query.go
- 数据影响：lists.kind='smart'、lists.rule_json（优先级/标签/日期/关键词/是否含已完成）
- 状态变化：lists.lists 新增/更新；ListView 当前查询合并规则条件；路由 /list/{id}
- 关联功能：LIST_CREATE_001、LIST_UPDATE_001、TASK_SEARCH_001
- 风险等级：中
- 验证方式：UI 实测新建「智能测试清单」并自动进入该清单；运行 vitest src/utils/smartList.test.ts 5 个用例通过；规则包含优先级/标签/日期/关键词时查询条件生效
