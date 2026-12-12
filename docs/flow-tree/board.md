# FLOW_TREE —— 看板

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（看板视图）。
> 覆盖页面：`/today`、`/inbox`、`/all`、`/list/:id` 切换到看板模式后的列视图。
> 事实来源：`frontend/src/components/board/{BoardView,BoardColumn}.vue`、`frontend/src/components/task/TaskCard.vue`、`frontend/src/stores/tasks.ts`、`app/service/task_service.go`、`app/store/tasks_read.go`。
> 约定：桌面端链路经 `frontend/src/platform/desktop.ts` 调用 Wails 绑定；`changes` 是本地 outbox。本文件 ≤300 行。

## BOARD_LOAD_001
- FLOW_ID：BOARD_LOAD_001
- 功能名称：加载看板分组列与列内任务
- 入口页面：列表页头部切换到看板模式；默认视图为看板时直接进入。
- 触发点：BoardView 挂载、查询参数变化、任务/清单/标签变更事件后的刷新。
- 前端文件：`frontend/src/components/board/BoardView.vue`、`frontend/src/components/board/BoardColumn.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`reload()` → `tasksStore.load(query, 'groups')` → `platform.tasks.groups()`；`watch(query, reload)`。
- API/后端入口：Wails `TaskService.Groups(model.TaskQuery)`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_read.go`（`Groups`/`groupByList`/`groupByPriority`/`groupByDue`/`groupByTag`）。
- 数据影响：只读 `tasks`、`lists`、`tags`、`task_tags`；不写库、不产生 `changes`。
- 状态变化：`tasks.groups` 更新、`tasks.tasks` 由分组扁平化得到、`tasks.mode='groups'`、`tasks.loading` 切换；列计数来自 `TaskGroup.Count`。
- 关联功能：LIST_VIEWMODE_001、BOARD_DRAG_001、BOARD_QUICK_ADD_001。
- 风险等级：低
- 验证方式：界面切换到看板，断言列数与 `group_by` 匹配（list/priority/due/tag/none）、每列任务数与 `TaskGroup.count` 一致；切换清单/分组后断言列与任务重新加载且 `changes` 数量不变。

## BOARD_DRAG_001
- FLOW_ID：BOARD_DRAG_001
- 功能名称：看板拖拽任务改变清单、优先级、截止日期或标签
- 入口页面：看板模式各列。
- 触发点：任务卡 `dragstart` → 目标列 `drop`。
- 前端文件：`frontend/src/components/board/BoardView.vue`、`frontend/src/components/board/BoardColumn.vue`、`frontend/src/components/task/TaskCard.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`startDrag()`、`dropTo(columnKey)` → `tasksStore.move()`（按清单分组）、`tasksStore.patch({ dueDate/priority })`（按日期/优先级分组）、`tasksStore.update({ tagIds })`（按标签分组）。
- API/后端入口：Wails `TaskService.Move`/`TaskService.Update`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_ops.go`（`MoveToList`）、`app/store/tasks_write.go`（`updateTx`/`applyDueReminders`）。
- 数据影响：按清单分组写 `tasks.list_id`；按日期分组写 `tasks.due_date`（并可能重算 `reminders.remind_at`）；按优先级写 `tasks.priority`；按标签分组写 `task_tags`；均写 `changes`。
- 状态变化：`tasks.groups`/`tasks.tasks`/`tasks.counts` 刷新；任务卡移动到目标列；按日期分组时只写映射后的日期（逾期/今天为今天，明天 +1 天，next7 +3 天，later +14 天，none 清空）。
- 关联功能：BOARD_LOAD_001、TASK_MOVE_001、TASK_UPDATE_001、TAG_ASSIGN_001。
- 风险等级：中
- 验证方式：分别以清单/优先级/日期/标签分组拖拽一张卡到另一列，断言任务卡落在目标列、`tasks` 对应字段变化、相对提醒按新日期重算、`changes` 新增；拖到同列或空卡断言无写入。

## BOARD_QUICK_ADD_001
- FLOW_ID：BOARD_QUICK_ADD_001
- 功能名称：在看板列内直接新建任务
- 入口页面：看板列头部“+”或列体第一行“添加任务”。
- 触发点：点击“+”出现输入框 → 输入标题 → 回车或失焦。
- 前端文件：`frontend/src/components/board/BoardColumn.vue`、`frontend/src/components/board/BoardView.vue`、`frontend/src/stores/tasks.ts`。
- 前端函数或事件：`beginAdd()`、`submit()` → `emit('addTask', title)` → `BoardView.addTo(columnKey, title)` → `tasksStore.create()`；标签分组时创建后再 `tasksStore.update({ tagIds })`。
- API/后端入口：Wails `TaskService.Create`；标签分组追加 `TaskService.Update`。
- 后端核心文件：`app/service/task_service.go`、`app/store/tasks_write.go`（`Create`/`Update`）、`app/store/tasks_core.go`（`nextSortOrder`）。
- 数据影响：写 `tasks`（list_id/title/priority，标签分组时再写 `task_tags`）、`changes`；默认清单为空时回退 `inbox`；按优先级分组时把列 key 写成 `priority`。
- 状态变化：`tasks.groups` 刷新、目标列新增卡片、`tasks.counts` 刷新；输入框清空并保持焦点；toast 提示创建成功。
- 关联功能：TASK_CREATE_001、BOARD_LOAD_001、TAG_ASSIGN_001。
- 风险等级：中
- 验证方式：在看板“高优先级”列点“+”输入“测试看板任务”回车，断言卡片出现在该列、`tasks.priority=5`、`tasks.list_id` 为当前清单或 `inbox`、`changes` 有 task；空标题回车断言不创建。
## BOARD_SECTION_001
- FLOW_ID：BOARD_SECTION_001
- 功能名称：自定义分组创建、列展示与任务跨组拖拽
- 入口页面：`/inbox`、`/list/:id` 的列表/看板模式；头部或右上“+ 分组”。
- 触发点：分组输入回车/失焦 → `TaskService.CreateSection`；点击列头标题原地改名 → `TaskService.RenameSection`；卡片拖到目标列 → `tasks.patch({sectionId})`。
- 前端文件：`frontend/src/components/board/BoardView.vue`、`BoardColumn.vue`、`components/list/ListHeader.vue`、`TaskRows.vue`、`stores/tasks.ts`。
- API/后端入口：Wails `TaskService.Sections/CreateSection/RenameSection/DeleteSection/ReorderSections`、`TaskService.Update`。
- 后端核心文件：`app/store/sections.go`、`app/store/tasks_read.go`（`groupBySection`）、`app/store/tasks_write.go`（section_id 更新）。
- 数据影响：`task_sections` 增删改；`tasks.section_id`；`changes` 记录 `task_section` 与 task。
- 状态变化：列=分组；未分组固定首列；删除分组后任务回未分组；列表分组头同步显示。
- 风险等级：中
- 验证方式：`go test ./app/store -run TestTaskSections`；UI 创建分组、向组内添加任务、拖到未分组后查 SQLite `section_id`。
## BOARD_PAN_001
- FLOW_ID：BOARD_PAN_001
- 功能名称：看板空白处按住拖动平移 + 底部横向滚动条按需显示
- 入口页面：看板视图（所有列组合）
- 触发点：列间缝隙/列体空白处按下并拖动；鼠标靠近看板底部 56px；Shift+滚轮；正在平移
- 前端文件：`frontend/src/components/board/BoardView.vue`、`frontend/src/styles/board-view.css`
- 前端函数或事件：`onPointerDown()` → `isBlankBoardArea()` → `beginBoardPan()`/`moveBoardPan()`/`endBoardPan()`；`onBoardPointerMove()`、`onBoardWheel()` 控制 `.bar-visible`、`.panning`
- API/后端入口：无（纯前端滚动与视觉）
- 后端核心文件：无
- 数据影响：不读写数据库，不产生 `changes`
- 状态变化：`.scroller.scrollLeft` 变化；`barVisible`/`panning` 切换；拖动中 `body.cursor = grabbing`
- 关联功能：BOARD_LOAD_001、BOARD_DRAG_001
- 风险等级：低
- 验证方式：在列间缝隙按下并向左拖 220px，断言 `scrollLeft` 由 0 增大并被 `scrollWidth-clientWidth` 夹住；鼠标在中部断言无 `bar-visible`，靠近底部/触发 Shift+滚轮断言有；`pointerleave` 后断言隐藏。
## BOARD_EDGE_SCROLL_001
- FLOW_ID：BOARD_EDGE_SCROLL_001
- 功能名称：拖动列到看板左右边缘时自动横向滚动
- 入口页面：看板视图（拖列进行中）
- 触发点：列拖拽 `pointermove` 进入看板左右 80px 敏感区；`pointerup`/`Esc` 退出
- 前端文件：`frontend/src/components/board/BoardView.vue`
- 前端函数或事件：`moveColumnDrag()` → `updateAutoScroll()` → `startAutoScroll()`/`stopAutoScroll()`；每帧 `scrollLeft += dir * speed`，随后 `updateDropPreview()` 重算落点
- API/后端入口：无（仅前端滚动，落库仍走 `lists.reorder` / `sections.reorder`）
- 后端核心文件：无
- 数据影响：滚动本身不写库；松手时按预览顺序写列排序
- 状态变化：`.scroller.scrollLeft` 变化；`previewOrder` 随滚动实时更新；`autoScrollRaf` 帧循环启停
- 关联功能：BOARD_DRAG_001、BOARD_PAN_001
- 风险等级：中
- 验证方式：把最右列拖到左边缘悬停 1.2s，断言 `scrollLeft` 由最大值降到 0、虚位变成第 1 位、松手后顺序落库；再拖到右边缘，断言松手后 600ms `scrollLeft` 不再变化。
