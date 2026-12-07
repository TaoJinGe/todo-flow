<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useSettingsStore } from "../../stores/settings";
import { dateLabel, formatTime, isOverdue } from "../../utils/date";
import { intlLocale } from "../../i18n";
import TaskCheckbox from "./TaskCheckbox.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task; selected?: boolean }>();
const emit = defineEmits<{ toggle: []; select: [] }>();

const { t } = useI18n();
const settings = useSettingsStore();

const done = computed(() => props.task.status === "done");
const overdue = computed(() => isOverdue(props.task));
const fields = computed(() => settings.cardFields);
const dueLabel = computed(() => {
  if (!props.task.dueDate) return "";
  const label = dateLabel(props.task.dueDate, {
    locale: intlLocale(settings.language),
    labels: {
      today: t("common.today"),
      tomorrow: t("common.tomorrow"),
      yesterday: t("common.yesterday"),
      overdue: t("common.overdue"),
    },
    timeFormat: "24",
  });
  if (!props.task.dueTime) return label;
  const format = settings.values["datetime.timeFormat"] === "12" ? "12" : "24";
  return `${label} ${formatTime(props.task.dueTime, format)}`;
});
</script>

<template>
  <div
    class="row"
    :class="{ done, selected, overdue }"
    draggable="true"
    :data-task-id="task.id"
    tabindex="0"
    role="button"
    :aria-label="task.title"
    @click="emit('select')"
    @keydown.enter.prevent="emit('select')"
    @keydown.space.prevent="emit('select')"
  >
    <TaskCheckbox :done="done" :title="t('task.complete')" @toggle="emit('toggle')" />
    <span class="title text-truncate">{{ task.title }}</span>
    <span v-if="fields.includes('subtasks') && task.subtaskTotal > 0" class="meta">
      <AppIcon name="check" :size="12" /> {{ task.subtaskDone }}/{{ task.subtaskTotal }}
    </span>
    <span
      v-for="tag in fields.includes('tags') ? (task.tags ?? []).slice(0, 2) : []"
      :key="tag.id"
      class="tag"
      :style="{ color: tag.color, borderColor: tag.color }"
      >{{ tag.name }}</span
    >
    <span v-if="fields.includes('priority') && task.priority > 0" class="priority" :class="`p${task.priority}`">
      <AppIcon name="flag" :size="13" />
    </span>
    <span v-if="fields.includes('date') && dueLabel" class="date" :class="{ late: overdue }">{{ dueLabel }}</span>
    <button type="button" class="open" :title="t('task.detail')" @click.stop="emit('select')">
      <AppIcon name="chevronRight" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 12px;
  min-height: var(--row-height);
  border-bottom: 1px solid var(--border);
  cursor: pointer;
  background: var(--bg-elevated);
}
.row:hover {
  background: var(--bg-hover);
}
.row.selected {
  background: var(--bg-active);
}
.row.done .title {
  text-decoration: line-through;
  color: var(--text-muted);
}
.row.overdue {
  box-shadow: inset 3px 0 0 var(--danger);
}
.title {
  flex: 1;
  min-width: 0;
  font-size: 13px;
}
.meta {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 11px;
  color: var(--text-muted);
}
.tag {
  font-size: 10px;
  border: 1px solid;
  border-radius: 4px;
  padding: 0 4px;
  line-height: 15px;
}
.priority.p5 {
  color: var(--priority-high);
}
.priority.p3 {
  color: var(--priority-medium);
}
.priority.p1 {
  color: var(--priority-low);
}
.date {
  font-size: 11px;
  color: var(--text-muted);
  white-space: nowrap;
}
.date.late {
  color: var(--danger);
}
.open {
  color: var(--text-muted);
  padding: 2px;
  opacity: 0;
}
.row:hover .open {
  opacity: 1;
}
</style>
<style scoped>
.row:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
</style>
