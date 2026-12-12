# TREE_MAP · frontend/src/components/board

> 覆盖看板视图组件。修改影响看板列、卡片与跨列拖拽。

frontend/src/components/board/BoardView.vue —— 看板容器：按分组维度生成列并处理拖放落点；主页面固定 groupBy=list（一列一清单）；「添加分组」点击后原地变输入框；空白区域按住可拖动平移、底部横向滚动条按需显示（关联 FLOW_ID：BOARD_LOAD_001、BOARD_DRAG_001、BOARD_SECTION_001、BOARD_PAN_001）
frontend/src/components/board/BoardColumn.vue —— 单列容器：列头（点击标题原地改名、••• 菜单删除）、添加任务固定在列体第一行、活动任务卡片，并把已完成任务折叠在列底部（影响看板列）（关联 FLOW_ID：BOARD_QUICK_ADD_001、BOARD_SECTION_001）
frontend/src/components/board/BoardColumnMenu.vue —— 列右键/⋯ 菜单：Teleport 到 body 的 fixed 菜单，视口夹取，整套看板同一时刻只开一个（关联 FLOW_ID：BOARD_MENU_001）
