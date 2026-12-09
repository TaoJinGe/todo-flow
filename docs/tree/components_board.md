# TREE_MAP · frontend/src/components/board

> 覆盖看板视图组件。修改影响看板列、卡片与跨列拖拽。

frontend/src/components/board/BoardView.vue —— 看板容器：按状态/优先级分组列并处理拖放落点（影响看板视图）（关联 FLOW_ID：BOARD_LOAD_001、BOARD_DRAG_001）
frontend/src/components/board/BoardColumn.vue —— 单列容器：列头计数、活动任务卡片、列内新增入口，并把已完成任务折叠在列底部（影响看板列）（关联 FLOW_ID：BOARD_QUICK_ADD_001）