# TREE_MAP · frontend/src/components/layout

> 覆盖全局布局：最左侧图标栏与顶栏。应用已精简为单页看板，展开式侧栏（AppSidebar/SidebarNav/SidebarLists/SmartListModal/ListEditorModal）已删除。

frontend/src/components/layout/SidebarRail.vue —— 50px 图标栏：logo + 待办看板/日历/四象限/专注/习惯/统计 + 底部已完成/回收站/设置（今日与收集箱页面已移除）（影响全局布局与导航）
frontend/src/components/layout/TopBar.vue —— 顶部栏：页面标题、搜索与快捷入口（影响全站顶部）（关联 FLOW_ID：TASK_SEARCH_001）
