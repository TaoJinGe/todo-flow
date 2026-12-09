# TREE_MAP · frontend/src/components/layout

> 覆盖全局布局：侧边栏、导航、清单树、顶栏与清单编辑弹窗。修改影响所有页面的公共区域。

frontend/src/components/layout/AppSidebar.vue —— 全局侧边栏容器：导航区与清单区组合（影响全站左侧结构）
frontend/src/components/layout/SidebarNav.vue —— 侧栏主导航：只保留一个“待办”总入口（跳转 `/all`），其余视图入口不再放在侧栏（影响页面跳转）
frontend/src/components/layout/SidebarLists.vue —— 清单树与文件夹分组、展开折叠与拖拽排序（影响清单导航）（关联 FLOW_ID：LIST_REORDER_001）
frontend/src/components/layout/ListEditorModal.vue —— 清单/文件夹新建与编辑弹窗（影响清单管理）（关联 FLOW_ID：LIST_CREATE_001、LIST_UPDATE_001）
frontend/src/components/layout/TopBar.vue —— 顶部栏：页面标题、搜索与快捷入口（影响全站顶部）（关联 FLOW_ID：TASK_SEARCH_001）
frontend/src/components/layout/SmartListModal.vue —— 智能清单规则编辑器（名称/优先级/标签/日期/关键词），影响筛选结果与清单导航（关联 FLOW_ID：SMART_LIST_001）
frontend/src/components/layout/SidebarRail.vue —— 62px 图标导航栏与侧栏展开入口（影响全局布局）
