# TREE_MAP · frontend/src/components/habits

> 覆盖习惯组件。修改影响习惯编辑、打卡与热力图。

frontend/src/components/habits/HabitEditor.vue —— 新建/编辑习惯表单：名称、频率、目标与颜色（影响习惯数据）（关联 FLOW_ID：HABIT_CREATE_001、HABIT_UPDATE_001）
frontend/src/components/habits/HabitItem.vue —— 单个习惯行：打卡按钮、连续天数与操作菜单（影响打卡入口）（关联 FLOW_ID：HABIT_CHECKIN_001、HABIT_DELETE_001）
frontend/src/components/habits/HabitHeatmap.vue —— 习惯打卡热力图（影响习惯历史可视）（关联 FLOW_ID：HABIT_HISTORY_001）
frontend/src/components/habits/frequency.ts —— 习惯频率解析与文案生成工具（影响习惯展示）