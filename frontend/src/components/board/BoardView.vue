<script setup lang="ts">
// 看板视图：列由后端 Groups 接口返回，拖拽写库。
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useSettingsStore } from "../../stores/settings";
import { useListsStore } from "../../stores/lists";
import { useUiStore } from "../../stores/ui";
import type { TaskQuery } from "../../types";
import { taskInput, taskQuery } from "../../utils/inputs";
import BoardColumn from "./BoardColumn.vue";
import EmptyState from "../common/EmptyState.vue";

const props = defineProps<{
  view: string;
  listId: string;
  showCompleted: boolean;
  groupBy: string;
  sortBy: string;
}>();

const tasks = useTasksStore();
const settings = useSettingsStore();
const lists = useListsStore();
const ui = useUiStore();
const { t } = useI18n();

const dragTaskId = ref("");
const columnDragKey = ref("");
const hideEmpty = ref(false);
const collapsed = ref<Record<string, boolean>>({});

function toggleCollapse(key: string) {
  collapsed.value = { ...collapsed.value, [key]: !collapsed.value[key] };
}

const query = computed<TaskQuery>(() =>
  taskQuery({
    view: props.view,
    listId: props.listId,
    includeCompleted: props.showCompleted,
    completedOnly: props.view === "completed",
    sortBy: props.sortBy,
    groupBy: props.groupBy,
    limit: 2000,
  }),
);

async function reload() {
  await tasks.load(query.value, "groups");
}

onMounted(reload);
watch(query, reload, { deep: true });

function startDrag(taskId: string) {
  dragTaskId.value = taskId;
}

async function dropTo(columnKey: string) {
  const id = dragTaskId.value;
  dragTaskId.value = "";
  if (!id) return;
  if (props.groupBy === "list") {
    await tasks.move(id, columnKey);
    return;
  }
  if (props.groupBy === "due") {
    const today = new Date();
    const iso = (d: Date) => d.toISOString().slice(0, 10);
    const map: Record<string, string> = {
      overdue: iso(today),
      today: iso(today),
      tomorrow: iso(new Date(today.getTime() + 86400000)),
      next7: iso(new Date(today.getTime() + 3 * 86400000)),
      later: iso(new Date(today.getTime() + 14 * 86400000)),
      none: "",
    };
    await tasks.patch(id, { dueDate: map[columnKey] ?? "" });
    return;
  }
  if (props.groupBy === "priority") {
    await tasks.patch(id, { priority: Number(columnKey) });
    return;
  }
  if (props.groupBy === "tag") {
    if (columnKey === "none") return;
    const task = tasks.visibleTasks.find((item) => item.id === id);
    if (!task) return;
    const tagIds = Array.from(new Set([...(task.tagIds ?? []), columnKey]));
    await tasks.update(taskInput({ id, tagIds }));
  }
}

async function addTo(columnKey: string, title: string) {
  if (!title.trim()) return;
  let listId = props.listId;
  if (props.groupBy === "list") listId = columnKey;
  if (!listId) listId = lists.inbox?.id ?? "inbox";
  const created = await tasks.create(
    taskInput({
      title: title.trim(),
      listId,
      priority: props.groupBy === "priority" ? Number(columnKey) : null,
    }),
  );
  if (props.groupBy === "tag" && columnKey !== "none") {
    await tasks.update(taskInput({ id: created.id, tagIds: [columnKey] }));
  }
  ui.toast(t("toast.taskCreated"), "success");
}

async function toggle(taskId: string) {
  const task = tasks.visibleTasks.find((item) => item.id === taskId);
  if (task) await tasks.toggleDone(task);
}

const columns = computed(() => tasks.groups);

const visibleColumns = computed(() =>
  columns.value.filter((column) => !hideEmpty.value || (column.tasks ?? []).length > 0),
);

async function onColumnDrop(targetKey: string) {
  const source = columnDragKey.value;
  columnDragKey.value = "";
  if (!source || source === targetKey || props.groupBy !== "list") return;
  const order = columns.value.map((column) => column.key).filter((key) => key !== source);
  const index = order.indexOf(targetKey);
  order.splice(index < 0 ? order.length : index, 0, source);
  await lists.reorder(order);
  await reload();
}
</script>

<template>
  <div class="board">
    <div class="board-tools">
      <button type="button" @click="hideEmpty = !hideEmpty">
        {{ hideEmpty ? t("board.showEmpty") : t("board.hideEmpty") }}
      </button>
    </div>
    <div class="scroller">
      <BoardColumn
        v-for="column in visibleColumns"
        :key="column.key"
        :column="column"
        :width="settings.boardColumnWidth"
        :show-completed="showCompleted"
        :show-count="settings.showTaskCounts"
        :draggable-column="groupBy === 'list'"
        :collapsed="Boolean(collapsed[column.key])"
        @drag-start="startDrag"
        @drop-task="dropTo(column.key)"
        @column-drag-start="columnDragKey = $event"
        @column-drop="onColumnDrop"
        @toggle-collapse="toggleCollapse"
        @add-task="(title) => addTo(column.key, title)"
        @toggle="toggle"
        @select="tasks.select($event)"
      />
      <div v-if="visibleColumns.length === 0" class="empty">
        <EmptyState :title="t('task.noTasks')" :hint="t('task.noTasksHint')" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.board {
  height: 100%;
  display: flex;
  min-height: 0;
  position: relative;
}
.board-tools {
  position: absolute;
  right: 18px;
  top: 6px;
  z-index: 6;
}
.board-tools button {
  font-size: 11px;
  color: var(--text-secondary);
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  padding: 3px 8px;
}
.scroller {
  display: flex;
  gap: 12px;
  padding: 12px 14px 14px;
  overflow-x: auto;
  overflow-y: hidden;
  height: 100%;
  align-items: flex-start;
}
.empty {
  flex: 1;
}
</style>