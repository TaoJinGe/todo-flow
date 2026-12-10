# TREE_MAP · frontend/src/components/layout

> 覆盖全局布局：最左侧图标栏与顶栏。应用已精简为单页看板，展开式侧栏（AppSidebar/SidebarNav/SidebarLists/SmartListModal/ListEditorModal）已删除。

frontend/src/components/layout/RailIcon.vue —— 图标栏专用图标集：24 栅格线性图标（待办/日历/四象限/专注/习惯/统计/已完成/回收站/设置），默认 21px（影响左侧导航图标外观）
frontend/src/components/layout/SidebarRail.vue —— 50px 图标栏：顶部 logo（引用 assets/logo.svg）+ 待办看板/日历/四象限/专注/习惯/统计 + 底部已完成/回收站/设置；整列从窗口左上角贯穿到底部（今日与收集箱页面已移除）（影响全局布局与导航）
frontend/src/components/layout/TopBar.vue —— 顶部栏：页面标题 + 无边框窗口按钮（最小化/最大化/关闭）；无底色与分隔线与内容同色，整条为窗口拖拽区，双击最大化（影响全站顶部与窗口控制）（关联 FLOW_ID：WINDOW_CONTROL_001）
