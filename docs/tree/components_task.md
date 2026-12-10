# TREE_MAP · frontend/src/components/task

> 覆盖任务组件：详情、卡片、行、子任务、提醒、附件与快速添加。修改影响任务全链路 UI。

frontend/src/components/task/TaskDetail.vue —— 任务详情主体：标题 → 常驻日期行 → 备注 → 子任务 → 提醒 → 附件 → 属性（极简风格）（影响任务编辑全流程）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/TaskDetailPanel.vue —— 任务详情浮窗外壳：居中弹窗 + 半透明遮罩，Esc/点遮罩/关闭按钮关闭（影响任务详情交互）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/DetailTitle.vue —— 详情标题编辑与完成勾选（影响任务标题保存）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/DetailSchedule.vue —— 详情属性区：移动到清单 / 优先级 / 四象限 / 标签（日期、时间与重复已迁到 DatePickerPopover）（影响任务排期）（关联 FLOW_ID：TASK_UPDATE_001、TASK_REPEAT_001）
frontend/src/components/task/NotesEditor.vue —— Markdown 备注编辑器与预览（影响任务备注）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/SubtaskList.vue —— 子任务清单：新增、勾选与删除（影响子任务数据）（关联 FLOW_ID：TASK_SUBTASK_001）
frontend/src/components/task/ReminderList.vue —— 任务提醒的添加与删除（影响提醒数据）（关联 FLOW_ID：REMINDER_CREATE_001、REMINDER_DELETE_001）
frontend/src/components/task/AttachmentList.vue —— 附件列表、上传、打开与删除（影响附件数据）（关联 FLOW_ID：TASK_ATTACHMENT_001）
frontend/src/components/task/TagPicker.vue —— 标签选择与新建入口（影响任务标签）（关联 FLOW_ID：TAG_ASSIGN_001）
frontend/src/components/task/TaskContextMenu.vue —— 任务右键菜单：优先级/日期/移动清单/完成/复制/详情/删除，Teleport 到 body（影响任务卡片与列表行的右键操作）
frontend/src/components/task/TaskCard.vue —— 看板任务卡片：标题、元信息与可点击日期胶囊（影响看板卡片）（关联 FLOW_ID：BOARD_DRAG_001、TASK_UPDATE_001）
frontend/src/components/task/TaskRow.vue —— 列表任务行：勾选、标题、可点击日期胶囊与快捷操作（影响列表展示）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/TaskCheckbox.vue —— 任务完成勾选框（影响完成状态切换）（关联 FLOW_ID：TASK_COMPLETE_001）
frontend/src/components/task/QuickAddModal.vue —— 快速添加弹窗：自然语言解析、清单与日期选择（影响任务创建入口）（关联 FLOW_ID：TASK_CREATE_001）
frontend/src/components/task/DatePickerPopover.vue —— 统一日期选择器：日期/时间段页签、快捷选择、月历、时间与重复行、确定/清除；Teleport + 固定定位避免被裁切（影响详情与列表行的改期）（关联 FLOW_ID：TASK_UPDATE_001、TASK_REPEAT_001）
frontend/src/components/task/DateCalendarGrid.vue —— 月历网格：月标题、翻页与日期格（选择状态由父组件持有）（影响日期选择器）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/DueDateChip.vue —— 可点击到期日期胶囊，列表行与看板卡片共用，点击展开统一选择器（影响改期入口）（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/TimePickerPopover.vue —— 开始/结束时间、全天与快捷时段弹层（影响详情时间设置）
