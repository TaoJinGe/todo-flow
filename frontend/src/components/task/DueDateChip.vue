<script setup lang="ts">
// 可点击的到期日期胶囊：点击展开统一的日期选择器（列表行与看板卡片共用）。
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useSettingsStore } from "../../stores/settings";
import { dateLabel, formatTime, isOverdue } from "../../utils/date";
import { intlLocale } from "../../i18n";
import AppIcon from "../common/AppIcon.vue";
import DatePickerPopover from "./DatePickerPopover.vue";

const props = defineProps<{ task: Task; withIcon?: boolean; prominent?: boolean }>();

const settings = useSettingsStore();
const { t } = useI18n();
const open = ref(false);
const anchor = ref<HTMLElement | null>(null);

const overdue = computed(() => isOverdue(props.task));
const label = computed(() => {
  if (!props.task.dueDate) return t("task.setDate");
  const text = dateLabel(props.task.dueDate, {
    locale: intlLocale(settings.language),
    labels: {
      today: t("common.today"),
      tomorrow: t("common.tomorrow"),
      yesterday: t("common.yesterday"),
      overdue: t("common.overdue"),
    },
    timeFormat: "24",
    dateForPast: true,
  });
  if (!props.task.dueTime) return text;
  return `${text} ${formatTime(props.task.dueTime, settings.values["datetime.timeFormat"] === "12" ? "12" : "24")}`;
});

function toggle() {
  open.value = !open.value;
}
</script>

<template>
  <button
    ref="anchor"
    type="button"
    class="due"
    :class="{ late: overdue, prominent, empty: !task.dueDate }"
    :title="t('task.dueDate')"
    @click.stop="toggle"
  >
    <AppIcon v-if="withIcon" name="calendar" :size="12" />
    <span>{{ label }}</span>
  </button>
  <DatePickerPopover v-if="open" :task="task" :anchor="anchor" @close="open = false" />
</template>

<style scoped>
.due {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 0;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  white-space: nowrap;
  background: transparent;
  border: none;
}
.due:hover {
  color: var(--accent);
}
.due.late {
  color: var(--danger);
}
.due.empty {
  opacity: 0;
}
.due.prominent {
  height: 28px;
  padding: 0 10px;
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  border-radius: 7px;
  color: var(--text-secondary);
  background: var(--bg-elevated);
}
.due.prominent:hover {
  border-color: var(--accent);
  color: var(--accent);
}
</style>
