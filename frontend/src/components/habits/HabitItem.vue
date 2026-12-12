<script setup lang="ts">
// 单个习惯卡片：今日进度、连续天数、完成率、热力图入口与操作按钮。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { Habit, HabitLog } from "../../types";
import { parseFrequency } from "./frequency";
import HabitHeatmap from "./HabitHeatmap.vue";
import AppIcon from "../common/AppIcon.vue";

const props = withDefaults(
  defineProps<{ habit: Habit; logs?: HabitLog[]; expanded?: boolean; loadingLogs?: boolean }>(),
  { logs: undefined, expanded: false, loadingLogs: false },
);
const emit = defineEmits<{
  toggle: [];
  edit: [];
  remove: [];
  "toggle-history": [];
}>();

const { t } = useI18n();

const DAY_KEYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"] as const;

const done = computed(() => props.habit.todayCount > 0);
const progressPct = computed(() => {
  const goal = Math.max(1, props.habit.goal);
  return Math.min(100, Math.round((props.habit.todayCount / goal) * 100));
});
const frequencyText = computed(() => {
  const frequency = parseFrequency(props.habit.frequency);
  if (frequency.type === "weekly") {
    const days = frequency.days
      .map((day) => t(`common.weekdays.${DAY_KEYS[day - 1]}`))
      .join(" ");
    return days ? t("habits.weeklyOn", { days }) : t("habits.daily");
  }
  if (frequency.type === "interval") return t("habits.everyDays", { n: frequency.interval });
  return t("habits.daily");
});
</script>

<template>
  <article class="habit" :class="{ archived: habit.archived }">
    <button
      type="button"
      class="check"
      :class="{ done }"
      :title="done ? t('habits.checked') : t('habits.checkIn')"
      @click="emit('toggle')"
    >
      <AppIcon :name="done ? 'check' : 'plus'" :size="16" />
    </button>

    <div class="body">
      <div class="head">
        <span class="dot" :style="{ background: habit.color }" />
        <AppIcon class="icon" :name="habit.icon" :size="15" />
        <span class="name text-truncate">{{ habit.name }}</span>
        <span v-if="habit.archived" class="badge">{{ t("habits.archived") }}</span>
        <span class="freq">{{ frequencyText }}</span>
        <span v-if="habit.reminderTime" class="reminder">
          <AppIcon name="bell" :size="12" />{{ habit.reminderTime }}
        </span>
        <span class="spacer" />
        <button
          type="button"
          class="action"
          :title="expanded ? t('habits.collapse') : t('habits.expand')"
          @click="emit('toggle-history')"
        >
          <AppIcon name="chart" :size="14" />
        </button>
        <button type="button" class="action" :title="t('common.edit')" @click="emit('edit')">
          <AppIcon name="edit" :size="14" />
        </button>
        <button
          type="button"
          class="action danger"
          :title="t('habits.delete')"
          @click="emit('remove')"
        >
          <AppIcon name="trash" :size="14" />
        </button>
      </div>

      <div class="metrics">
        <span>{{ t("habits.todayProgress", { done: habit.todayCount, goal: habit.goal }) }}</span>
        <span>{{ t("habits.streak", { n: habit.streak }) }}</span>
        <span>{{ t("habits.completion", { n: Math.round(habit.completionRate) }) }}</span>
        <span>{{ t("habits.total", { n: habit.totalDone }) }}</span>
      </div>

      <div class="progress">
        <span :style="{ width: `${progressPct}%` }" />
      </div>

      <HabitHeatmap v-if="expanded && logs" :logs="logs" :color="habit.color" />
      <p v-else-if="expanded && loadingLogs" class="muted loading">{{ t("common.loading") }}</p>
    </div>
  </article>
</template>

<style scoped>
.habit {
  display: flex;
  gap: 10px;
  padding: 10px 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
}
.habit:hover {
  border-color: var(--border-strong);
}
.habit.archived {
  opacity: 0.7;
}
.check {
  flex: none;
  width: 34px;
  height: 34px;
  margin-top: 1px;
  border-radius: 50%;
  border: 1.5px solid var(--border-strong);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}
.check:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}
.check.done {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-contrast);
}
.body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.head {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
}
.icon {
  color: var(--text-secondary);
  flex: none;
}
.name {
  font-size: calc(13px * var(--fs-scale, 1));
  font-weight: 500;
  min-width: 0;
}
.badge {
  font-size: calc(10px * var(--fs-scale, 1));
  color: var(--text-muted);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 0 4px;
}
.freq {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  white-space: nowrap;
}
.reminder {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.progress {
  height: 4px;
  border-radius: 3px;
  background: var(--bg-hover);
  overflow: hidden;
}
.progress span {
  display: block;
  height: 100%;
  background: var(--accent);
  border-radius: 3px;
  transition: width 0.2s ease;
}
.action {
  padding: 3px;
  color: var(--text-muted);
}
.action:hover {
  color: var(--text);
}
.action.danger:hover {
  color: var(--danger);
}
.loading {
  font-size: calc(11px * var(--fs-scale, 1));
  padding: 2px 0;
}
</style>