# TREE_MAP · frontend/src/styles

> 覆盖全局样式。修改影响全站视觉与多个页面布局，改动前先确认页面私有样式无法满足。

frontend/src/styles/theme.css —— 全局主题变量：颜色/间距/字号/动效与明暗（影响全站样式）
frontend/src/styles/base.css —— 全局基础样式：重置、滚动条、通用布局与公共组件类（影响多个页面样式）
frontend/src/styles/board-column.css —— 看板单列样式（列头、添加任务首行、已办折叠区、列菜单），由 BoardColumn.vue 以 scoped src 引入（影响看板列）
frontend/src/styles/board-view.css —— 看板容器样式（横向滚动区、添加分组入口），由 BoardView.vue 以 scoped src 引入（影响看板视图）