# 前端开发契约（供并行开发使用）

> 本文件描述 Todo Flow 前端已确定的共享接口。新增页面必须遵守，不得修改共享文件。

## 1. 技术栈与约束

- Vue 3 + TypeScript + Vite + Pinia + Vue I18n。不得引入新框架或大型 UI 组件库。
- 每个文件 ≤ 300 行，单一职责。
- 业务组件不得硬编码可见文案，必须使用 i18n；不得硬编码颜色，使用 CSS 变量。
- 仅使用 `frontend/src/platform` 适配层，不直接 import Wails bindings。
- 图标使用 `src/components/common/AppIcon.vue`（name 见该文件 paths）。
- 弹层使用 `src/components/common/ModalShell.vue`；空状态使用 `EmptyState.vue`。
- 日期工具：`src/utils/date.ts`；构造输入：`src/utils/inputs.ts`。

## 2. 共享 Store

### settings (`useSettingsStore`)
- `schema: SettingItem[]`、`values: Record<string,string>`、`loaded`
- getters：`language`、`themeMode`、`accent`、`fontSize`、`zoom`、`density`、`boardColumnWidth`、`cardFields`、`showTaskCounts`、`showCompleted`、`animations`、`naturalLanguage`、`confirmDelete`、`defaultView`
- actions：`load()`、`set(key,value)`、`setMany({})`、`reset(keys)`、`resetAll()`、`bool(key)`、`num(key)`、`json(key,fallback)`、`defaultValue(key)`、`applyPlatformEffects()`
- 设置项原始键（例：`appearance.theme`）通过 `platform.settings.schema()` 获得；标签文案在 `t('settings.labels["' + key + '"]')` 不可用时使用 `locale` 文件中的 `settings.labels` 对象（用 `tm('settings.labels')` 取值）。

### tasks (`useTasksStore`)
- state：`tasks`、`groups`、`counts`、`selectedId`、`detail`、`loading`、`error`、`mode`、`lastQuery`
- getters：`selected`、`visibleTasks`
- actions：`load(query, 'list'|'groups')`、`refresh()`、`loadCounts()`、`select(id)`、`clearSelection()`、`reloadSelection()`、`create(input)`、`update(input)`、`patch(id, partial)`、`toggleDone(task)`、`remove(id)`、`restore(id)`、`emptyTrash()`、`move(id,listId)`、`moveToQuadrant(id, 1|2|3|4)`、`reorder(ids)`、`duplicate(id)`、`bulk(ids, input)`、`addReminder`、`deleteReminder`、`search`、`loadTrash`、`addAttachment`、`deleteAttachment`

### lists / tags
- `useListsStore`：`lists`、`folders`、`taskLists`、`inbox`、`byId(id)`、`tree`、`load()`、`create(input)`、`update(input)`、`remove(id)`、`reorder(ids)`、`setViewMode(id, mode, sortBy?, groupBy?)`
- `useTagsStore`：`tags`、`byId(id)`、`load()`、`create({id:"",name,color})`、`update(...)`、`remove(id)`

### ui (`useUiStore`)
- `sidebarVisible`、`detailVisible`、`quickAddOpen`、`toasts`、`confirm`
- actions：`toast(message,type?,duration?)`、`askConfirm(options):Promise<boolean>`、`openQuickAdd(listId?,dueDate?)`、`closeQuickAdd()`、`toggleSidebar()`、`toggleDetail()`、`setSidebarWidth`、`setDetailWidth`

### sync (`useSyncStore`)
- `status: SyncStatus`、`devices`、`busy`
- actions：`load()`、`syncNow()`、`login(serverUrl,email,password,deviceName)`、`register(...)`、`logout()`、`loadDevices()`、`revokeDevice(id)`、`testConnection(url)`、`setAutoSync(enabled, seconds)`

## 3. Platform 适配层

`import { platform, isDesktop } from "../platform"`（按目录深度调整）

- `platform.tasks.*` / `lists.*` / `tags.*` / `settings.*` / `habits.*` / `focus.*` / `stats.*` / `sync.*` / `backup.*` / `update.*` / `desktop.*`
- `platform.events.on(name, cb): () => void`
- 方法签名见 `frontend/src/platform/types.ts`（权威）。

## 4. i18n

- 默认命名空间在 `frontend/src/locales/zh-CN.ts`，设置文案在 `zh-CN.settings.ts`。
- 已有命名空间：`common`、`nav`、`task`、`view`、`board`、`calendar`、`quadrant`、`focus`、`habits`、`stats`、`search`、`sync`、`data`、`update`、`about`、`settings`、`toast`、`errors`。
- **并行开发时不得修改 zh-CN 主文件**；需要新增键时写入自己的 `frontend/src/locales/additions/<feature>.ts`（`export default {...}`，结构同主文件，可覆盖同名键），主 Agent 会合并。
- 访问带点键：`const labels = tm('settings.labels') as Record<string,string>; labels['general.language']`。

## 5. 文件归属（并行期间不得越界修改）

| 模块 | 文件 |
| --- | --- |
| 主 Agent | `src/App.vue`、`src/main.ts`、`src/router/**`、`src/stores/**`、`src/platform/**`、`src/i18n/**`、`src/styles/**`、`src/composables/useAppBootstrap.ts`、`src/components/layout/**`、`src/components/task/**`、`src/components/board/**`、`src/views/ListView.vue`、`SearchView.vue`、`TrashView.vue`、`src/locales/zh-CN*` |
| 日历/四象限 | `src/views/CalendarView.vue`、`src/views/QuadrantView.vue`、`src/components/calendar/**`、`src/components/quadrant/**`、`src/utils/lunar.ts`、`src/utils/holidays.ts` |
| 专注/习惯/统计 | `src/views/FocusView.vue`、`src/views/HabitsView.vue`、`src/views/StatsView.vue`、`src/components/focus/**`、`src/components/habits/**`、`src/components/stats/**`、`src/utils/format.ts` |
| 设置中心 | `src/views/settings/**`、`src/components/settings/**` |
| 翻译 | `src/locales/en*.ts`、`es*.ts`、`zh-TW*.ts`、`ja*.ts` |

## 6. 视觉规范

- 背景/文本/边框/强调色全部使用 `theme.css` 变量。
- 容器间距 8/12/16px；圆角 8px；行高紧凑，避免大面积空白。
- 交互反馈：hover 用 `--bg-hover`；选中用 `--bg-active`；危险操作 `--danger`。
- 不使用图片背景、渐变大面积装饰或营销式 hero。