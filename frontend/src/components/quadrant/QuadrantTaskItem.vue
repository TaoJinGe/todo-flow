<script setup lang="ts">
// 四象限中的任务条目：展示优先级、截止日期与拖拽源。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import type { Task } from "../../types";
import { dateLabel, isOverdue } from "../../utils/date";
import { useSettingsStore } from "../../stores/settings";

const props = withDefaults(defineProps<{ task: Task; draggable?: boolean }>(), {
  draggable: false,
});

const emit = defineEmits<{
  open: [id: string];
  toggle: [task: Task];
}>();

const { t } = useI18n();
const settings = useSettingsStore();

const done = computed(() => props.task.status === "done");
const overdue = computed(() => isOverdue(props.task));
const timeFormat = computed<"12" | "24">(() =>
  settings.values["datetime.timeFormat"] === "12" ? "12" : "24",
);
const dueText = computed(() =>
  props.task.dueDate
    ? dateLabel(props.task.dueDate, {
        locale: settings.language,
        labels: {
          today: t("common.today"),
          tomorrow: t("common.tomorrow"),
          yesterday: t("common.yesterday"),
          overdue: t("common.overdue"),
        },
        timeFormat: timeFormat.value,
        dateForPast: true,
      })
    : "",
);
const priorityLabel = computed(() => {
  if (props.task.priority >= 5) return t("task.priorityHigh");
  if (props.task.priority >= 3) return t("task.priorityMedium");
  if (props.task.priority >= 1) return t("task.priorityLow");
  return "";
});
const priorityClass = computed(() => {
  if (props.task.priority >= 5) return "high";
  if (props.task.priority >= 3) return "medium";
  if (props.task.priority >= 1) return "low";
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
    class="item"
    :class="{ done, draggable }"
    :draggable="draggable"
    :title="task.title"
    @dragstart="onDragStart"
    @click="emit('open', task.id)"
  >
    <button
      class="check"
      :class="{ completed: done }"
      type="button"
      :aria-label="done ? t('task.markIncomplete') : t('task.complete')"
      @click.stop="emit('toggle', task)"
    >
      <AppIcon v-if="done" name="check" :size="11" />
    </button>
    <div class="main">
      <div class="title text-truncate">{{ task.title }}</div>
      <div v-if="priorityLabel || dueText || task.pinned" class="meta">
        <span v-if="priorityLabel" class="badge" :class="priorityClass">
          <AppIcon name="flag" :size="10" />
          {{ priorityLabel }}
        </span>
        <span v-if="dueText" class="badge due" :class="{ overdue }">
          <AppIcon name="calendar" :size="10" />
          {{ dueText }}
        </span>
        <AppIcon v-if="task.pinned" name="pin" :size="11" class="muted" />
      </div>
    </div>
    <AppIcon v-if="draggable" name="drag" :size="12" class="grip" />
  </article>
</template>

<style scoped>
.item {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 5px 6px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-elevated);
  cursor: pointer;
}
.item:hover {
  background: var(--bg-hover);
}
.item.draggable {
  cursor: grab;
}
.item.draggable:active {
  cursor: grabbing;
}
.item.done .title {
  color: var(--text-muted);
  text-decoration: line-through;
}
.check {
  width: 15px;
  height: 15px;
  margin-top: 1px;
  padding: 0;
  flex: none;
  border: 1.5px solid var(--border-strong);
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--accent-contrast);
  background: transparent;
}
.check:hover:not(:disabled) {
  background: var(--bg-hover);
}
.check.completed {
  background: var(--accent);
  border-color: var(--accent);
}
.main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.title {
  font-size: calc(13px * var(--fs-scale, 1));
  line-height: 1.4;
}
.meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 8px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  white-space: nowrap;
}
.badge.high {
  color: var(--priority-high);
}
.badge.medium {
  color: var(--priority-medium);
}
.badge.low {
  color: var(--priority-low);
}
.badge.overdue {
  color: var(--danger);
}
.grip {
  flex: none;
  margin-top: 2px;
  color: var(--text-muted);
  opacity: 0.6;
}
</style>