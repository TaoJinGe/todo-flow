# FLOW_TREE —— 四象限

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_time.md`（四象限）。
> 覆盖页面：`/quadrant`；列表头部四象限按钮。
> 事实来源：`frontend/src/views/QuadrantView.vue`、`frontend/src/components/quadrant/**`、`frontend/src/stores/tasks.ts`、`app/service/task_service.go`、`app/store/tasks_write.go`、`app/store/tasks_core.go`。
> 约定：分组默认由前端规则计算，自定义模式使用 `quadrant_override`；拖拽写库。本文件 ≤300 行。

## QUADRANT_LOAD_001
- FLOW_ID：QUADRANT_LOAD_001
- 功能名称：加载未完成任务并按重要/紧急规则分组
- 入口页面：`/quadrant`。
- 触发点：页面挂载；任务 store 变化后的自动刷新；错误重试。
- 前端文件：`frontend/src/views/QuadrantView.vue`、`frontend/src/components/quadrant/useQuadrant.ts`、`QuadrantGrid.vue`、`QuadrantCell.vue`。
- 前端函数或事件：`onMounted(load)` → `load()` → `platform.tasks.list()`；`groups`/`counts` 计算属性；`watch(tasksStore.tasks)`。
- API/后端入口：Wails `TaskService.List(model.TaskQuery)`，参数 `view='all'`、`includeCompleted=false`、`limit=1000`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_query.go`、`app/store/tasks_core.go`（`Quadrant` 规则同源）。
- 数据影响：只读 `tasks`；不写库、不产生 `changes`。
- 状态变化：`tasks`/`groups`/`counts`/`total`/`loading`/`error` 更新；规则为 `priority>=3` 重要、`due_date<=今天` 紧急；已完成后端排除。
- 关联功能：QUADRANT_MODE_001、QUADRANT_MOVE_001、TASK_COMPLETE_001。
- 风险等级：低
- 验证方式：创建 4 个任务覆盖“重要且紧急/重要不紧急/紧急不重要/都不”四种组合，进入 `/quadrant` 断言分别落在 Q1–Q4、计数与总数正确；完成一个任务断言它从象限消失。

## QUADRANT_MODE_001
- FLOW_ID：QUADRANT_MODE_001
- 功能名称：切换四象限自动规则与自定义覆盖模式
- 入口页面：`/quadrant` 顶部“自动/自定义”分段按钮。
- 触发点：点击“自动”或“自定义”。
- 前端文件：`frontend/src/views/QuadrantView.vue`、`frontend/src/components/quadrant/useQuadrant.ts`。
- 前端函数或事件：`setMode(next)` → `mode.value=next` → `localStorage.setItem('tf.quadrantMode', next)`；`quadrantOf()` 决定是否使用 `quadrantOverride`。
- API/后端入口：无（纯前端状态 + localStorage）。
- 后端核心文件：无（规则与 `app/store/tasks_core.go` 的 `Quadrant()` 保持一致，但模式不写库）。
- 数据影响：只写浏览器 `localStorage['tf.quadrantMode']`；不写 SQLite、不产生 `changes`。
- 状态变化：`mode` 切换、`groups` 重新分组、`modeHint` 文案变化；自定义模式下任务可拖拽，自动模式下不可拖拽。
- 关联功能：QUADRANT_LOAD_001、QUADRANT_MOVE_001。
- 风险等级：低
- 验证方式：切到“自定义”后刷新页面断言仍为自定义（localStorage）；给任务设置 `quadrant_override=2` 断言它落在 Q2；切回“自动”断言按优先级/日期重新分组、override 不生效。

## QUADRANT_MOVE_001
- FLOW_ID：QUADRANT_MOVE_001
- 功能名称：拖拽任务到其他象限并写入自定义覆盖值
- 入口页面：`/quadrant` 自定义模式下的 2×2 网格。
- 触发点：任务条目 `dragstart` → 目标象限 `drop`。
- 前端文件：`frontend/src/components/quadrant/QuadrantTaskItem.vue`、`QuadrantCell.vue`、`QuadrantGrid.vue`、`useQuadrant.ts`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`onDragStart()`、`onDrop()` → `emit('drop', quadrant, id)` → `moveTask(id, quadrant)` → `tasksStore.moveToQuadrant()` → `platform.tasks.update({ quadrantOverride })`。
- API/后端入口：Wails `TaskService.Update(model.TaskInput)`（`quadrantOverride`）。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`applyInput` 写 `quadrant_override`）、`app/db/schema.go`。
- 数据影响：写 `tasks.quadrant_override`（1–4）、`updated_at`/`version`、`changes`；自动模式下 `moveTask` 直接返回，不写库。
- 状态变化：`tasks.groups`/`counts` 重新计算、任务移动到目标象限；`tasks.detail` 若打开同步更新；toast 失败提示。
- 关联功能：QUADRANT_MODE_001、QUADRANT_LOAD_001、TASK_UPDATE_001。
- 风险等级：中
- 验证方式：自定义模式把 Q4 任务拖到 Q1，断言任务落在 Q1、`tasks.quadrant_override=1`、`changes` 新增；刷新页面断言仍在 Q1；切到自动模式断言按规则重新落位，再切回自定义断言覆盖值仍生效。