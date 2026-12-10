<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { TaskGroup } from "../../types";
import TaskCard from "../task/TaskCard.vue";
import AppIcon from "../common/AppIcon.vue";

const props = withDefaults(
  defineProps<{
    column: TaskGroup;
    width: number;
    showCount: boolean;
    showCompleted?: boolean;
    draggableColumn?: boolean;
    collapsed?: boolean;
    sectionMode?: boolean;
  }>(),
  { showCount: true, showCompleted: false, draggableColumn: false, collapsed: false, sectionMode: false },
);
const emit = defineEmits<{
  dragStart: [taskId: string];
  dropTask: [];
  addTask: [title: string];
  toggle: [taskId: string];
  select: [taskId: string];
  columnDragStart: [key: string];
  columnDrop: [key: string];
  toggleCollapse: [key: string];
  renameSection: [id: string, name: string];
  removeSection: [id: string];
}>();

const { t } = useI18n();
const adding = ref(false);
const draft = ref("");
const inputRef = ref<HTMLInputElement | null>(null);
const dropActive = ref(false);
const menuOpen = ref(false);
const renaming = ref(false);
const nameDraft = ref("");

async function beginRename() {
  menuOpen.value = false;
  renaming.value = true;
  nameDraft.value = props.column.label;
  await nextTick();
  (document.querySelector(`[data-rename="${props.column.key}"]`) as HTMLInputElement | null)?.focus();
}

function submitRename() {
  const name = nameDraft.value.trim();
  renaming.value = false;
  if (name && name !== props.column.label) emit("renameSection", props.column.key, name);
}

function remove() {
  menuOpen.value = false;
  emit("removeSection", props.column.key);
}

const label = computed(() => {
  const key = props.column.label;
  const known: Record<string, string> = {
    overdue: t("common.overdue"),
    today: t("common.today"),
    tomorrow: t("common.tomorrow"),
    next7: t("nav.next7"),
    later: t("common.more"),
    none: t("common.none"),
    "5": t("task.priorityHigh"),
    "3": t("task.priorityMedium"),
    "1": t("task.priorityLow"),
    "0": t("task.priorityNone"),
    all: t("common.all"),
  };
  if (key === "ungrouped") return t("board.ungrouped");
  return known[key] ?? props.column.label ?? key;
});

const visibleTasks = computed(() => props.column.tasks ?? []);
// 已完成任务不混在待办里，收进分组底部的折叠区；按完成时间倒序，最多展示 20 条
const activeTasks = computed(() => visibleTasks.value.filter((task) => task.status !== "done"));
const allDoneTasks = computed(() =>
  visibleTasks.value
    .filter((task) => task.status === "done")
    .sort((a, b) => String(b.completedAt ?? "").localeCompare(String(a.completedAt ?? ""))),
);
const doneTasks = computed(() => allDoneTasks.value.slice(0, 20));
const doneOpen = ref(false);
const isEmpty = computed(() => visibleTasks.value.length === 0);

async function beginAdd() {
  adding.value = true;
  await nextTick();
  inputRef.value?.focus();
}

function submit() {
  const value = draft.value.trim();
  if (!value) {
    adding.value = false;
    return;
  }
  emit("addTask", value);
  draft.value = "";
}

function onDragOver(event: DragEvent) {
  event.preventDefault();
  dropActive.value = true;
}

function onDrop(event: DragEvent) {
  event.preventDefault();
  dropActive.value = false;
  emit("dropTask");
}

function onDragStart(event: DragEvent, taskId: string) {
  event.dataTransfer?.setData("text/plain", taskId);
  event.dataTransfer!.effectAllowed = "move";
  emit("dragStart", taskId);
}

function onColumnDragStart(event: DragEvent) {
  if (!props.draggableColumn) return;
  event.dataTransfer?.setData("text/plain", `column:${props.column.key}`);
  event.dataTransfer!.effectAllowed = "move";
  emit("columnDragStart", props.column.key);
}

function onColumnDrop(event: DragEvent) {
  if (!props.draggableColumn) return;
  event.preventDefault();
  event.stopPropagation();
  emit("columnDrop", props.column.key);
}
</script>

<template>
  <section
    class="column"
    :data-column-key="column.key"
    :class="{ 'drop-active': dropActive, collapsed: props.collapsed, empty: isEmpty }"
    :style="{ width: props.collapsed ? '56px' : `${width}px` }"
    @dragover="onDragOver"
    @dragleave="dropActive = false"
    @drop="onDrop"
  >
    <header
      class="col-head"
      :class="{ draggable: draggableColumn }"
      :draggable="draggableColumn"
      @dragstart="onColumnDragStart"
      @dragover.prevent
      @drop="onColumnDrop"
    >
      <button
        type="button"
        class="collapse"
        :title="props.collapsed ? t('view.expandAll') : t('view.collapseAll')"
        @click.stop="emit('toggleCollapse', column.key)"
      >
        <AppIcon :name="props.collapsed ? 'chevronRight' : 'chevronDown'" :size="13" />
      </button>
      <span v-if="!props.collapsed && renaming" class="name">
        <input
          :data-rename="column.key"
          v-model="nameDraft"
          class="rename-input"
          @keydown.enter.prevent="submitRename"
          @keydown.esc="renaming = false"
          @blur="submitRename"
        />
      </span>
      <span v-else-if="!props.collapsed" class="name text-truncate">{{ label }}</span>
      <span v-if="!props.collapsed && showCount" class="count">{{ activeTasks.length }}</span>
      <div v-if="!props.collapsed && sectionMode && column.key !== 'ungrouped'" class="col-menu-wrap" @click.stop>
        <button type="button" class="more" :title="t('common.more')" @click="menuOpen = !menuOpen">
          <AppIcon name="more" :size="15" />
        </button>
        <div v-if="menuOpen" class="col-menu">
          <button type="button" @click="beginRename">{{ t("common.edit") }}</button>
          <button type="button" class="danger" @click="remove">{{ t("common.delete") }}</button>
        </div>
      </div>
      <button v-if="!props.collapsed" type="button" class="add" :title="t('board.addTask')" @click="beginAdd">
        <AppIcon name="plus" :size="15" />
      </button>
    </header>
    <div v-show="!props.collapsed" class="col-body scroll">
      <div v-if="adding" class="quick-add">
        <input
          ref="inputRef"
          v-model="draft"
          type="text"
          :placeholder="t('task.titlePlaceholder')"
          @keydown.enter.prevent="submit"
          @keydown.esc="adding = false"
          @blur="submit"
        />
      </div>
      <div
        v-for="task in activeTasks"
        :key="task.id"
        class="drag-item"
      >
        <TaskCard
          :task="task"
          @toggle="emit('toggle', task.id)"
          @select="emit('select', task.id)"
        />
      </div>
      <p v-if="activeTasks.length === 0 && !adding && allDoneTasks.length === 0" class="empty-col">{{ t("board.emptyColumn") }}</p>
      <button v-if="!adding" type="button" class="add-row" @click="beginAdd">
        <AppIcon name="plus" :size="14" /> {{ t("board.addTask") }}
      </button>
      <div v-if="allDoneTasks.length > 0" class="done-block">
        <button type="button" class="done-toggle" @click="doneOpen = !doneOpen">
          <AppIcon :name="doneOpen ? 'chevronDown' : 'chevronRight'" :size="12" />
          <span>{{ t("nav.completed") }}</span>
          <span class="done-count">{{ allDoneTasks.length }}</span>
        </button>
        <template v-if="doneOpen">
          <div v-for="task in doneTasks" :key="task.id" class="drag-item done-item">
            <TaskCard
              :task="task"
              @toggle="emit('toggle', task.id)"
              @select="emit('select', task.id)"
            />
          </div>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.column {
  flex: none;
  display: flex;
  flex-direction: column;
  max-height: 100%;
  background: transparent;
  border: none;
  border-radius: 0;
  min-height: 0;
}
.column.empty {
  /* 空分组用与页面背景不同的浅底，便于看出"这列还没有任务" */
  background: var(--bg-sidebar);
  border-radius: 10px;
  padding-bottom: 8px;
}
.column.empty .col-head {
  padding-left: 10px;
}
.column.drop-active {
  border-color: var(--accent);
  background: var(--bg-active);
}
.col-head {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
}
.col-head.draggable {
  cursor: grab;
}
.collapse {
  color: var(--text-muted);
  padding: 1px;
  flex: none;
}
.column.collapsed .col-head {
  justify-content: center;
  padding: 9px 4px;
}
.name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
  text-transform: none;
}
.count {
  font-size: 12px;
  font-weight: 400;
  color: var(--text-muted);
  background: transparent;
  border-radius: 0;
  padding: 0;
}
.add {
  margin-left: auto;
  color: var(--text-muted);
  padding: 2px 4px;
}
.col-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 2px 8px 8px;
  overflow-y: auto;
  min-height: 60px;
}
.drag-item {
  cursor: grab;
  touch-action: none;
}
.quick-add input {
  width: 100%;
}
.empty-col {
  color: var(--text-muted);
  font-size: 12px;
  text-align: center;
  margin: 10px 0;
}
.add-row {
  display: flex;
  align-items: center;
  gap: 5px;
  justify-content: center;
  color: var(--text-muted);
  font-size: 12px;
  padding: 5px;
  border-radius: 6px;
}
.add-row:hover {
  background: var(--bg-hover);
  color: var(--text-secondary);
}
.done-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 2px;
  padding-top: 4px;
  border-top: 1px solid var(--border);
}
.done-toggle {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--text-muted);
  padding: 4px 2px;
  text-align: left;
}
.done-toggle:hover {
  color: var(--text-secondary);
}
.done-count {
  font-size: 11px;
  color: var(--text-muted);
}
.done-item {
  cursor: pointer;
}
</style>
<style scoped>
.col-menu-wrap {
  position: relative;
}
.more {
  color: var(--text-muted);
  padding: 2px 3px;
}
.col-menu {
  position: absolute;
  right: 0;
  top: 24px;
  z-index: 20;
  min-width: 110px;
  padding: 4px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 7px;
  box-shadow: var(--shadow-md);
}
.col-menu button {
  display: block;
  width: 100%;
  text-align: left;
  font-size: 12px;
  padding: 6px 8px;
}
.col-menu button.danger {
  color: var(--danger);
}
.rename-input {
  width: 120px;
  height: 26px;
  font-size: 14px;
  font-weight: 600;
}
</style>
