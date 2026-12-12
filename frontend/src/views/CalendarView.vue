<script setup lang="ts">
// 日历页面：组合工具栏与日/周/月三种视图，负责空状态与错误提示。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import CalendarToolbar from "../components/calendar/CalendarToolbar.vue";
import CalendarMonth from "../components/calendar/CalendarMonth.vue";
import CalendarWeek from "../components/calendar/CalendarWeek.vue";
import CalendarDay from "../components/calendar/CalendarDay.vue";
import EmptyState from "../components/common/EmptyState.vue";
import { useCalendar } from "../components/calendar/useCalendar";

const { t } = useI18n();
const {
  mode,
  anchor,
  tasks,
  loading,
  error,
  cells,
  count,
  weekStart,
  showLunar,
  showHolidays,
  timeFormat,
  locale,
  title,
  tasksFor,
  allDayTasksFor,
  timedTasksFor,
  load,
  setMode,
  shift,
  goToday,
  toggleLunar,
  toggleHolidays,
  openQuickAdd,
  openTask,
  toggleTask,
  dropTask,
} = useCalendar();

const emptyTitle = computed(() => {
  if (mode.value === "month") return t("calendar.emptyMonth");
  if (mode.value === "week") return t("calendar.emptyWeek");
  return t("calendar.noEvents");
});
const emptyHint = computed(() =>
  mode.value === "month" ? t("calendar.emptyHint") : "",
);
</script>

<template>
  <div class="calendar-view">
    <CalendarToolbar
      :mode="mode"
      :title="title"
      :show-lunar="showLunar"
      :show-holidays="showHolidays"
      :loading="loading"
      :count="count"
      @set-mode="setMode"
      @prev="shift(-1)"
      @next="shift(1)"
      @today="goToday"
      @toggle-lunar="toggleLunar"
      @toggle-holidays="toggleHolidays"
    />

    <div class="body">
      <div v-if="error" class="error-bar">
        <span class="error-text text-truncate">{{ t("calendar.loadFailed") }}：{{ error }}</span>
        <button class="retry" type="button" @click="load">{{ t("calendar.retry") }}</button>
      </div>

      <CalendarMonth
        v-if="mode === 'month'"
        :cells="cells"
        :week-start="weekStart"
        :locale="locale"
        :show-lunar="showLunar"
        :show-holidays="showHolidays"
        :time-format="timeFormat"
        :tasks-for="tasksFor"
        @open-task="openTask"
        @toggle-task="toggleTask"
        @add-task="openQuickAdd"
        @drop-task="dropTask"
      />
      <CalendarWeek
        v-else-if="mode === 'week'"
        :anchor="anchor"
        :week-start="weekStart"
        :locale="locale"
        :time-format="timeFormat"
        :all-day-tasks-for="allDayTasksFor"
        :timed-tasks-for="timedTasksFor"
        @open-task="openTask"
        @toggle-task="toggleTask"
        @drop-task="dropTask"
      />
      <CalendarDay
        v-else
        :date="anchor"
        :locale="locale"
        :time-format="timeFormat"
        :all-day-tasks-for="allDayTasksFor"
        :timed-tasks-for="timedTasksFor"
        @open-task="openTask"
        @toggle-task="toggleTask"
        @drop-task="dropTask"
      />

      <div v-if="!loading && !error && tasks.length === 0" class="empty-overlay">
        <EmptyState icon="calendar" :title="emptyTitle" :hint="emptyHint" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.calendar-view {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.body {
  position: relative;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.error-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--danger) 10%, transparent);
  color: var(--danger);
  font-size: calc(12px * var(--fs-scale, 1));
}
.error-text {
  flex: 1;
  min-width: 0;
}
.retry {
  flex: none;
  padding: 2px 8px;
  border: 1px solid color-mix(in srgb, var(--danger) 45%, transparent);
  color: var(--danger);
  font-size: calc(12px * var(--fs-scale, 1));
}
.empty-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: none;
}
.empty-overlay :deep(.empty) {
  padding: 18px 26px;
  max-width: 360px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow-md);
  opacity: 0.97;
  pointer-events: none;
}
.empty-overlay :deep(.icon) {
  width: 42px;
  height: 42px;
}
</style>