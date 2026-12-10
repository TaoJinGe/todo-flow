# TREE_MAP · frontend/src/components/common

> 覆盖全站基座组件。修改影响所有页面的弹层、提示与空状态。

frontend/src/components/common/AppLogo.vue —— 品牌标志，直接引用 `frontend/src/assets/logo.svg`（与托盘/任务栏图标同源）
frontend/src/components/common/AppIcon.vue —— 统一 SVG 图标组件，name 对应内置 path 集合；`svg { flex: none }` 防止作为 flex 子项时宽度塌陷（影响全站图标）
frontend/src/components/common/ConfirmDialog.vue —— 全局确认框，承接 ui.askConfirm 异步结果（影响所有危险操作确认）
frontend/src/components/common/EmptyState.vue —— 通用空状态占位（影响各列表空态展示）
frontend/src/components/common/ModalShell.vue —— 通用弹层外壳：遮罩、ESC 关闭、焦点与尺寸（影响所有弹窗）
frontend/src/components/common/ToastHost.vue —— 全局 Toast 容器与停留时长（影响操作反馈）
frontend/src/components/common/AppLogo.vue —— 内联 SVG 品牌标志组件（侧栏/登录页使用，尺寸可配、渐变 id 唯一）
