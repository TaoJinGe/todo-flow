<script setup lang="ts">
// 单个象限卡片：标题、计数、任务列表与跨象限拖放目标。
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import EmptyState from "../common/EmptyState.vue";
import QuadrantTaskItem from "./QuadrantTaskItem.vue";
import type { QuadrantKey } from "./useQuadrant";
import type { Task } from "../../types";

const props = withDefaults(
  defineProps<{
    quadrant: QuadrantKey;
    title: string;
    count: number;
    tasks: Task[];
    draggable?: boolean;
  }>(),
  { draggable: false },
);

const emit = defineEmits<{
  open: [id: string];
  toggle: [task: Task];
  drop: [quadrant: QuadrantKey, id: string];
}>();

const { t } = useI18n();
const dragOver = ref(false);

function readId(event: DragEvent): string {
  return (
    event.dataTransfer?.getData("text/plain") ||
    event.dataTransfer?.getData("application/x-todo-flow-task") ||
    ""
  );
}

function onDragOver(event: DragEvent) {
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
  dragOver.value = true;
}

function onDragLeave(event: DragEvent) {
  const next = event.relatedTarget as Node | null;
  if (next && (event.currentTarget as HTMLElement).contains(next)) return;
  dragOver.value = false;
}

function onDrop(event: DragEvent) {
  event.preventDefault();
  dragOver.value = false;
  const id = readId(event);
  if (id) emit("drop", props.quadrant, id);
}
</script>

<template>
  <section
    class="cell"
    :class="[`q${quadrant}`, { 'drag-over': dragOver }]"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop"
  >
    <header class="cell-head">
      <span class="dot" />
      <h3 class="name">{{ title }}</h3>
      <span class="count">{{ t("quadrant.count", { n: count }) }}</span>
    </header>
    <div class="list scroll">
      <QuadrantTaskItem
        v-for="task in tasks"
        :key="task.id"
        :task="task"
        :draggable="draggable"
        @open="emit('open', $event)"
        @toggle="emit('toggle', $event)"
      />
      <EmptyState
        v-if="tasks.length === 0"
        icon="inbox"
        :title="t('quadrant.empty')"
        :hint="t('quadrant.emptyHint')"
      />
    </div>
  </section>
</template>

<style scoped>
.cell {
  --q-color: var(--text-muted);
  --q-bg: var(--bg-elevated);
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--border);
  border-top: 3px solid var(--q-color);
  border-radius: var(--radius);
  background: var(--q-bg);
  overflow: hidden;
}
.cell.q1 {
  --q-color: var(--danger);
  --q-bg: color-mix(in srgb, var(--danger) 7%, var(--bg-elevated));
}
.cell.q2 {
  --q-color: var(--accent);
  --q-bg: color-mix(in srgb, var(--accent) 7%, var(--bg-elevated));
}
.cell.q3 {
  --q-color: var(--warning);
  --q-bg: color-mix(in srgb, var(--warning) 8%, var(--bg-elevated));
}
.cell.q4 {
  --q-color: var(--text-muted);
  --q-bg: color-mix(in srgb, var(--text-muted) 7%, var(--bg-elevated));
}
.cell.drag-over {
  background: var(--bg-active);
  box-shadow: inset 0 0 0 2px var(--accent);
}
.cell-head {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--q-color);
  flex: none;
}
.name {
  flex: 1;
  min-width: 0;
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.count {
  flex: none;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
}
.list {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 8px;
}
.cell :deep(.empty) {
  padding: 18px 10px;
  gap: 4px;
}
.cell :deep(.empty .icon) {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  margin-bottom: 2px;
}
.cell :deep(.empty .title) {
  font-size: calc(12px * var(--fs-scale, 1));
}
.cell :deep(.empty .hint) {
  font-size: calc(11px * var(--fs-scale, 1));
  max-width: 220px;
}
@media (max-width: 900px) {
  .cell-head {
    padding: 6px 8px;
  }
  .list {
    padding: 6px;
    gap: 4px;
  }
}
</style>