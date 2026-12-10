# ROOT_MAP · frontend/

> 覆盖 `frontend/`：Vue 3 + TypeScript + Vite 单页前端（由 Wails 嵌入桌面壳）。每条：路径 —— 职责（影响范围）。
> 忽略：`frontend/node_modules/`（依赖）、`frontend/dist/`（构建产物）、`frontend/bindings/`（Wails 自动生成 TS 绑定，禁止手改，重新生成即可）。
> 二级明细见 `docs/tree/frontend.md`、`docs/tree/frontend_src.md`、`docs/tree/components_*.md`、`docs/tree/views*.md` 等。

## 一、前端根配置

frontend/ —— 前端根目录：Vite 配置与源码入口（影响前端整体构建）
frontend/public/ —— 静态资源目录，构建时原样复制（当前为空目录，影响静态资源）
frontend/index.html —— Vite 挂载入口，唯一页面 shell（影响应用启动与标题）
frontend/package.json —— 依赖与脚本：dev/build/typecheck/test（影响构建与检查命令）
frontend/package-lock.json —— npm 依赖锁定（影响依赖可复现）
frontend/tsconfig.json —— TypeScript 编译配置（影响类型检查范围）
frontend/vite.config.ts —— Vite 开发端口/插件配置，含 Wails 绑定插件（影响开发与构建）

## 二、src/ 目录总览

frontend/src/ —— 前端源码根，按职责分为入口、组件、路由、状态、样式、工具、视图（影响全前端）
frontend/src/App.vue —— 全局布局骨架：侧栏 + 主区 + 详情面板 + 弹层（影响全局布局）
frontend/src/main.ts —— 应用挂载，注册 Pinia/Router/i18n 与全局样式（影响启动）
frontend/src/types.ts —— 统一导出 Wails 领域类型与视图类型（影响全前端类型契约）
frontend/src/vite-env.d.ts —— Vite 客户端类型声明（影响 TS 环境类型）
frontend/src/components/ —— 复用组件，按业务域分子目录（影响各页面 UI）
frontend/src/components/board/ —— 看板视图组件（影响看板列与卡片）
frontend/src/components/calendar/ —— 日历月/周/日与时间网格组件（影响日历页）
frontend/src/components/common/ —— 图标、弹层、空状态、Toast、确认框等基座组件（影响全站 UI 基座）
frontend/src/components/focus/ —— 专注计时、任务选择与历史组件（影响专注页）
frontend/src/components/habits/ —— 习惯编辑、条目与热力图组件（影响习惯页）
frontend/src/components/layout/ —— 侧边栏、导航、顶部栏与清单编辑弹窗（影响全局框架）
frontend/src/components/list/ —— 列表页头部组件（影响列表视图头部）
frontend/src/components/quadrant/ —— 四象限网格与任务项组件（影响四象限页）
frontend/src/components/settings/ —— 设置控件、字段编辑器与同步/更新面板（影响设置中心）
frontend/src/components/stats/ —— 统计卡片与趋势图（影响统计页）
frontend/src/components/task/ —— 任务详情、卡片、行、子任务、提醒与快速添加组件（影响任务全链路）
frontend/src/composables/ —— 应用级组合式函数（影响启动、事件与快捷键）
frontend/src/i18n/ —— vue-i18n 实例、语言切换与消息合并（影响全部界面文案）
frontend/src/locales/ —— 五种语言文案资源（影响界面文案）
frontend/src/locales/additions/ —— 功能模块补充文案，合并进 zh-CN（影响界面文案）
frontend/src/platform/ —— 桌面/Web 平台适配层，页面只依赖此层（影响全部 API 调用）
frontend/src/router/ —— 哈希路由表（影响页面可达性）
frontend/src/stores/ —— Pinia 状态：任务/清单/标签/设置/UI/同步（影响全局状态）
frontend/src/styles/ —— 全局样式与主题变量（影响全站视觉）
frontend/src/utils/ —— 日期、格式、农历、节假日、Markdown、自然语言等工具（影响各页面逻辑）
frontend/src/views/ —— 页面级视图（影响路由页面）
frontend/src/views/settings/ —— 设置中心分区页面（影响设置页）

## 三、高影响文件

frontend/src/styles/theme.css —— 全局主题 CSS 变量（颜色/间距/字号/动效），修改影响全站样式
frontend/src/styles/base.css —— 全局基础样式与通用布局，修改影响多个页面
frontend/src/styles/board-column.css —— 看板单列样式（列头 / 添加任务首行 / 已办折叠），由 BoardColumn.vue 引入，修改影响看板列
frontend/src/styles/board-view.css —— 看板容器样式（横向滚动 / 添加分组），由 BoardView.vue 引入，修改影响看板视图
frontend/src/components/layout/AppSidebar.vue —— 全局侧边栏容器，修改影响所有页面左侧结构
frontend/src/components/layout/TopBar.vue —— 全局顶栏：标题 + 无边框窗口按钮 + 拖拽区，修改影响所有页面顶部与窗口控制（关联 FLOW_ID：WINDOW_CONTROL_001）
frontend/src/components/common/ModalShell.vue —— 全局弹层外壳，修改影响所有弹窗
frontend/src/components/task/TaskDetail.vue —— 任务详情主体，修改影响任务编辑全流程（关联 FLOW_ID：TASK_UPDATE_001）
frontend/src/components/task/QuickAddModal.vue —— 快速添加弹窗与自然语言输入（影响任务创建入口）（关联 FLOW_ID：TASK_CREATE_001）
frontend/src/stores/tasks.ts —— 任务全局状态与动作，修改影响列表/看板/详情/搜索（关联 FLOW_ID：TASK_CREATE_001、TASK_BULK_001、TASK_MOVE_001）
frontend/src/stores/settings.ts —— 设置状态与平台副作用，修改影响主题、语言、快捷键与默认视图（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_LANGUAGE_001）
frontend/src/platform/types.ts —— 平台适配层方法签名权威定义，修改影响全部页面调用
frontend/src/locales/zh-CN.ts —— 简体中文主文案基准，新增键需同步其他语言
frontend/src/platform/web/ —— Web 客户端平台层：IndexedDB 仓储、同步引擎、查询与适配器（影响浏览器端离线与同步）
frontend/src/components/web/ —— Web 登录与同步状态组件（影响浏览器端入口）
frontend/src/views/web/ —— Web 登录页面容器（影响浏览器端路由）
