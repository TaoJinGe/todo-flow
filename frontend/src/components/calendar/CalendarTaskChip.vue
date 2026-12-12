<script setup lang="ts">
// 日历中的单个任务条目：负责展示、完成勾选与拖拽源，不处理数据写入。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import type { Task } from "../../types";
import { formatTime } from "../../utils/date";

const props = withDefaults(
  defineProps<{
    task: Task;
    timeFormat?: "12" | "24";
    showTime?: boolean;
  }>(),
  { timeFormat: "24", showTime: true },
);

defineEmits<{
  open: [id: string];
  toggle: [task: Task];
}>();

const { t } = useI18n();
const isAllDay = computed(() => props.task.allDay || !props.task.dueTime);
const done = computed(() => props.task.status === "done");
const priorityClass = computed(() => {
  const p = props.task.priority;
  if (p >= 5) return "p-high";
  if (p >= 3) return "p-medium";
  if (p >= 1) return "p-low";
  return "";
});

function onDragStart(event: DragEvent) {
  if (!event.dataTransfer) return;
  event.dataTransfer.effectAllowed = "move";
  event.dataTransfer.setData("text/plain", props.task.id);
  event.dataTransfer.setData("application/x-todo-flow-task", props.task.id);
}
</script>

<template>
  <article
    class="chip"
    :class="[priorityClass, { done, timed: !isAllDay }]"
    draggable="true"
    :title="task.title"
    @dragstart="onDragStart"
    @click.stop="$emit('open', task.id)"
  >
    <button
      class="checkbox"
      :class="{ completed: done }"
      type="button"
      :aria-label="done ? t('task.markIncomplete') : t('task.complete')"
      @click.stop="$emit('toggle', task)"
    >
      <AppIcon v-if="done" name="check" :size="11" />
    </button>
    <span v-if="!isAllDay && showTime" class="time">{{ formatTime(task.dueTime, timeFormat) }}</span>
    <span class="title text-truncate">{{ task.title }}</span>
  </article>
</template>

<style scoped>
.chip {
  display: flex;
  align-items: center;
  gap: 4px;
  min-height: 21px;
  padding: 1px 4px;
  border-radius: 5px;
  border: 1px solid transparent;
  border-left: 2px solid var(--border-strong);
  background: var(--bg-elevated);
  cursor: pointer;
  user-select: none;
}
.chip:hover {
  background: var(--bg-hover);
  border-color: var(--border);
  border-left-color: var(--border-strong);
}
.chip.p-high {
  border-left-color: var(--priority-high);
}
.chip.p-medium {
  border-left-color: var(--priority-medium);
}
.chip.p-low {
  border-left-color: var(--priority-low);
}
.chip.done .title {
  color: var(--text-muted);
  text-decoration: line-through;
}
.checkbox {
  width: 13px;
  height: 13px;
  box-sizing: border-box;
  padding: 0;
  border-radius: 4px;
  border: 1.5px solid var(--border-strong);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  background: transparent;
  color: var(--accent-contrast);
}
.checkbox svg {
  flex: none;
}
.checkbox:hover:not(:disabled) {
  background: var(--bg-hover);
}
.checkbox.completed {
  background: var(--accent);
  border-color: var(--accent);
}
.time {
  flex: none;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
}
.title {
  flex: 1;
  min-width: 0;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.5;
}
</style>
