<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useSettingsStore } from "../../stores/settings";
import { isOverdue } from "../../utils/date";
import TaskCheckbox from "./TaskCheckbox.vue";
import DueDateChip from "./DueDateChip.vue";
import AppIcon from "../common/AppIcon.vue";
import { useTaskMenu } from "../../composables/useTaskMenu";

const props = defineProps<{ task: Task; selected?: boolean }>();
const emit = defineEmits<{ toggle: []; select: [] }>();

const { t } = useI18n();
const settings = useSettingsStore();
const menu = useTaskMenu();

const done = computed(() => props.task.status === "done");
const overdue = computed(() => isOverdue(props.task));
const fields = computed(() => settings.cardFields);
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
    @contextmenu.prevent="menu.open(task, $event)"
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
    <DueDateChip v-if="fields.includes('date')" :task="task" />
  </div>
</template>

<style scoped>
.row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 16px;
  min-height: var(--row-height);
  border-bottom: 1px solid #f4f4f4;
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
/* 逾期只用日期文字变红表示，不再给行加左侧红条 */
.title {
  flex: 1;
  min-width: 0;
  font-size: calc(14px * var(--fs-scale, 1));
}
.meta {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.tag {
  font-size: calc(10px * var(--fs-scale, 1));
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
</style>
<style scoped>
.row:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
</style>
