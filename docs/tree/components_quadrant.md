# TREE_MAP · frontend/src/components/quadrant

> 覆盖四象限组件。修改影响象限分组、拖拽与任务项。

frontend/src/components/quadrant/QuadrantGrid.vue —— 四象限网格布局容器（影响四象限页结构）（关联 FLOW_ID：QUADRANT_LOAD_001）
frontend/src/components/quadrant/QuadrantCell.vue —— 单个象限列：标题、计数与拖放目标（影响象限拖拽）（关联 FLOW_ID：QUADRANT_MOVE_001）
frontend/src/components/quadrant/QuadrantTaskItem.vue —— 象限内任务项：勾选、标题与快捷操作（影响象限任务交互）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/quadrant/useQuadrant.ts —— 象限判定、分组与拖拽移动逻辑（影响任务优先级归类）（关联 FLOW_ID：QUADRANT_MODE_001）