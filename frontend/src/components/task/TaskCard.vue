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
    timeFormat: settings.values["datetime.timeFormat"] === "12" ? "12" : "24",
  });
  if (!props.task.dueTime) return label;
  return `${label} ${formatTime(props.task.dueTime, settings.values["datetime.timeFormat"] === "12" ? "12" : "24")}`;
});

const parts = computed(() => props.task.title.split(/(https?:\/\/[^\s]+)/g).filter(Boolean));
const hasLink = computed(() => parts.value.some((part) => /^https?:\/\//.test(part)));
</script>

<template>
  <article
    class="card"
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
    <div class="head">
      <TaskCheckbox :done="done" :title="t('task.complete')" @toggle="emit('toggle')" />
      <p class="title">
        <template v-for="(part, index) in parts" :key="index">
          <a
            v-if="hasLink && /^https?:\/\//.test(part)"
            :href="part"
            target="_blank"
            rel="noopener noreferrer"
            @click.stop
            >{{ part }}</a
          >
          <template v-else>{{ part }}</template>
        </template>
      </p>
    </div>
    <footer class="meta">
      <span v-if="fields.includes('date') && dueLabel" class="meta-item date" :class="{ late: overdue }">
        <AppIcon name="calendar" :size="12" />
        {{ dueLabel }}
      </span>
      <span v-if="fields.includes('priority') && task.priority > 0" class="meta-item" :class="`p${task.priority}`">
        <AppIcon name="flag" :size="12" />
        {{ task.priority === 5 ? t("task.priorityHigh") : task.priority === 3 ? t("task.priorityMedium") : t("task.priorityLow") }}
      </span>
      <span v-if="fields.includes('subtasks') && task.subtaskTotal > 0" class="meta-item">
        <AppIcon name="check" :size="12" />
        {{ task.subtaskDone }}/{{ task.subtaskTotal }}
      </span>
      <span
        v-for="tag in fields.includes('tags') ? (task.tags ?? []).slice(0, 2) : []"
        :key="tag.id"
        class="tag"
        :style="{ color: tag.color, borderColor: tag.color }"
        >{{ tag.name }}</span
      >
      <span v-if="task.repeatRule" class="meta-item"><AppIcon name="repeat" :size="12" /></span>
      <span v-if="task.pinned" class="meta-item"><AppIcon name="pin" :size="12" /></span>
    </footer>
  </article>
</template>

<style scoped>
.card {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-height: 50px;
  cursor: pointer;
  box-shadow: var(--shadow-sm);
  transition: border-color var(--motion, 0.12s) ease, background var(--motion, 0.12s) ease;
}
.card:hover {
  border-color: var(--border-strong);
}
.card.selected {
  border-color: var(--accent);
}
.card.done .title {
  text-decoration: line-through;
  color: var(--text-muted);
}
.card.overdue {
  border-left: 3px solid var(--danger);
}
.head {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.title {
  margin: 0;
  font-size: 14px;
  line-height: 1.35;
  word-break: break-word;
  white-space: pre-wrap;
}
.meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding-left: 26px;
}
.meta-item {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 11px;
  color: var(--text-muted);
}
.meta-item.date.late {
  color: var(--danger);
}
.meta-item.p5 {
  color: var(--priority-high);
}
.meta-item.p3 {
  color: var(--priority-medium);
}
.meta-item.p1 {
  color: var(--priority-low);
}
.tag {
  font-size: 10px;
  border: 1px solid;
  border-radius: 4px;
  padding: 0 4px;
  line-height: 15px;
  opacity: 0.9;
}
</style>
<style scoped>
.card:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
</style>
