<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from "vue";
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
    listMode?: boolean;
    columnDragging?: boolean;
    draggingColumn?: boolean;
    dropSide?: "before" | "after" | "";
    children?: Record<string, import("../../types").Task[]>;
  }>(),
  { showCount: true, showCompleted: false, draggableColumn: false, collapsed: false, sectionMode: false, listMode: false, columnDragging: false, draggingColumn: false, dropSide: "" },
);
const emit = defineEmits<{
  dragStart: [taskId: string];
  dragEnd: [];
  dropTask: [];
  addTask: [title: string];
  toggle: [taskId: string];
  select: [taskId: string];
  columnDragStart: [key: string];
  columnDrop: [key: string, side: "before" | "after"];
  columnHover: [key: string, side: "before" | "after"];
  columnDragEnd: [];
  dropOnCard: [taskId: string];
  toggleCollapse: [key: string];
  renameSection: [id: string, name: string];
  removeSection: [id: string];
  clearSection: [id: string];
  hideColumn: [id: string];
}>();

const { t } = useI18n();
const adding = ref(false);
const draft = ref("");
const inputRef = ref<HTMLInputElement | null>(null);
const dropActive = ref(false);
const menuOpen = ref(false);
const renaming = ref(false);
const nameDraft = ref("");

// 只有真实分组（非系统分组）才允许改名
const canRename = computed(() => (props.sectionMode || props.listMode) && props.column.key !== "ungrouped");

async function beginRename() {
  if (!canRename.value) return;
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

function openMenuAt() {
  if (!canRename.value) return;
  menuOpen.value = true;
}

function remove() {
  menuOpen.value = false;
  emit("removeSection", props.column.key);
}

function hide() {
  menuOpen.value = false;
  emit("hideColumn", props.column.key);
}

function clear() {
  menuOpen.value = false;
  emit("clearSection", props.column.key);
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

// 滚动时短暂显示滚动条：鼠标停在别处也知道这一列在滚
const scrolling = ref(false);
let scrollTimer: ReturnType<typeof setTimeout> | null = null;
function markScrolling() {
  scrolling.value = true;
  if (scrollTimer) clearTimeout(scrollTimer);
  scrollTimer = setTimeout(() => {
    scrolling.value = false;
  }, 900);
}
onBeforeUnmount(() => {
  if (scrollTimer) clearTimeout(scrollTimer);
});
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
  // 拖列：不进入任务拖拽高亮，改为按左右半边给出吸附位置
  if (props.columnDragging) {
    event.preventDefault();
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const side: "before" | "after" = event.clientX < rect.left + rect.width / 2 ? "before" : "after";
    emit("columnHover", props.column.key, side);
    return;
  }
  event.preventDefault();
  dropActive.value = true;
}

function onDrop(event: DragEvent) {
  event.preventDefault();
  if (props.columnDragging) {
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const side: "before" | "after" = event.clientX < rect.left + rect.width / 2 ? "before" : "after";
    emit("columnDrop", props.column.key, side);
    return;
  }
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
  // 拖动时用列自身做拖影，宽度与真列一致，落点更直观
  const node = event.currentTarget as HTMLElement;
  if (node) event.dataTransfer?.setDragImage(node, 24, 16);
  emit("columnDragStart", props.column.key);
}

function onColumnDrop(event: DragEvent) {
  if (!props.draggableColumn) return;
  event.preventDefault();
  event.stopPropagation();
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
  const side = event.clientX < rect.left + rect.width / 2 ? "before" : "after";
  emit("columnDrop", props.column.key, side);
}

function onColumnDragEnd() {
  emit("columnDragEnd");
}
</script>

<template>
  <section
    class="column"
    :data-column-key="column.key"
    :class="{
      'drop-active': dropActive,
      collapsed: props.collapsed,
      empty: isEmpty,
      dragging: props.draggingColumn,
      'drop-before': props.dropSide === 'before',
      'drop-after': props.dropSide === 'after',
    }"
    :style="{ width: props.collapsed ? '56px' : `${width}px` }"
    @dragover="onDragOver"
    @dragleave="dropActive = false"
    @drop="onDrop"
  >
    <header
      class="col-head"
      :class="{ draggable: draggableColumn }"
      :draggable="draggableColumn"
      @contextmenu.prevent.stop="openMenuAt"
      @dragstart="onColumnDragStart"
      @dragend="onColumnDragEnd"
      @dragover.prevent
      @drop="onColumnDrop"
    >
      <input
        v-if="!props.collapsed && renaming"
        :data-rename="column.key"
        v-model="nameDraft"
        type="text"
        class="rename-input"
        @keydown.enter.prevent="submitRename"
        @keydown.esc="renaming = false"
        @blur="submitRename"
      />
      <span
        v-else-if="!props.collapsed"
        class="name"
        :class="{ editable: canRename }"
        :title="canRename ? t('common.edit') : undefined"
        @click.stop="beginRename"
      >{{ label }}</span>
      <span v-if="!props.collapsed && showCount" class="count">{{ activeTasks.length }}</span>
      <div
        v-if="!props.collapsed && (sectionMode || listMode) && column.key !== 'ungrouped'"
        class="col-menu-wrap"
        @click.stop
      >
        <button type="button" class="more" :title="t('common.more')" @click="menuOpen = !menuOpen">
          <AppIcon name="more" :size="15" />
        </button>
        <div v-if="menuOpen" class="col-menu">
          <button type="button" @click="beginRename">{{ t("common.edit") }}</button>
          <button v-if="listMode" type="button" @click="clear">{{ t("board.clearList") }}</button>
          <button v-if="listMode" type="button" @click="hide">{{ t("board.hideList") }}</button>
          <button type="button" class="danger" @click="remove">
            {{ listMode ? t("board.deleteList") : t("common.delete") }}
          </button>
        </div>
      </div>
      <button v-if="!props.collapsed" type="button" class="add" :title="t('board.addTask')" @click="beginAdd">
        <AppIcon name="plus" :size="15" />
      </button>
    </header>
    <div
      v-show="!props.collapsed"
      class="col-body scroll"
      :class="{ scrolling }"
      @wheel.passive="markScrolling"
      @scroll.passive="markScrolling"
    >
      <div class="add-block">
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
        <button v-else type="button" class="add-row" @click="beginAdd">
          <AppIcon name="plus" :size="14" /> {{ t("board.addTask") }}
        </button>
      </div>
      <div
        v-for="task in activeTasks"
        :key="task.id"
        class="drag-item"
        draggable="true"
        @dragstart="onDragStart($event, task.id)"
        @dragend="emit('dragEnd')"
      >
        <TaskCard
          :task="task"
          :preview="(props.children?.[task.id] ?? []).slice(0, 3)"
          @toggle="emit('toggle', task.id)"
          @select="emit('select', task.id)"
          @drop-on="emit('dropOnCard', task.id)"
        />
      </div>
      <p v-if="activeTasks.length === 0 && !adding && allDoneTasks.length === 0" class="empty-col">{{ t("board.emptyColumn") }}</p>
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

<style scoped src="../../styles/board-column.css"></style>
