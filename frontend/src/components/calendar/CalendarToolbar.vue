<script setup lang="ts">
// 日历工具栏：视图切换、翻页、回到今天与农历/节日显示开关。
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import type { CalendarMode } from "./useCalendar";

withDefaults(
  defineProps<{
    mode: CalendarMode;
    title: string;
    showLunar: boolean;
    showHolidays: boolean;
    loading?: boolean;
    count?: number;
  }>(),
  { loading: false, count: 0 },
);

defineEmits<{
  setMode: [mode: CalendarMode];
  prev: [];
  next: [];
  today: [];
  toggleLunar: [];
  toggleHolidays: [];
}>();

const { t } = useI18n();

const modes: Array<{ value: CalendarMode; label: string }> = [
  { value: "day", label: "calendar.day" },
  { value: "week", label: "calendar.week" },
  { value: "month", label: "calendar.month" },
];
</script>

<template>
  <header class="toolbar">
    <div class="group">
      <div class="pager">
        <button
          class="icon-btn"
          type="button"
          :aria-label="t('calendar.previous')"
          :title="t('calendar.previous')"
          @click="$emit('prev')"
        >
          <AppIcon name="chevronLeft" :size="16" />
        </button>
        <button class="today" type="button" @click="$emit('today')">{{ t("calendar.today") }}</button>
        <button
          class="icon-btn"
          type="button"
          :aria-label="t('calendar.next')"
          :title="t('calendar.next')"
          @click="$emit('next')"
        >
          <AppIcon name="chevronRight" :size="16" />
        </button>
      </div>
      <h2 class="title">{{ title }}</h2>
      <span class="count muted">{{ t("calendar.tasksInRange", { n: count }) }}</span>
      <span v-if="loading" class="loading muted">{{ t("common.loading") }}</span>
    </div>

    <div class="group controls">
      <div class="segmented" role="group" :aria-label="t('calendar.viewSwitch')">
        <button
          v-for="item in modes"
          :key="item.value"
          type="button"
          :class="{ active: mode === item.value }"
          :aria-pressed="mode === item.value"
          @click="$emit('setMode', item.value)"
        >
          {{ t(item.label) }}
        </button>
      </div>
      <button
        class="switch"
        :class="{ on: showLunar }"
        type="button"
        :aria-pressed="showLunar"
        :title="t('calendar.showLunar')"
        @click="$emit('toggleLunar')"
      >
        <AppIcon name="moon" :size="14" />
        <span>{{ t("calendar.lunar") }}</span>
      </button>
      <button
        class="switch"
        :class="{ on: showHolidays }"
        type="button"
        :aria-pressed="showHolidays"
        :title="t('calendar.showHolidays')"
        @click="$emit('toggleHolidays')"
      >
        <AppIcon name="star" :size="14" />
        <span>{{ t("calendar.holiday") }}</span>
      </button>
    </div>
  </header>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.group {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.group:first-child {
  flex: 1 1 auto;
  overflow: hidden;
}
.controls {
  margin-left: auto;
}
.pager {
  display: flex;
  align-items: center;
  gap: 2px;
}
.icon-btn {
  width: 28px;
  height: 28px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}
.today {
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: calc(13px * var(--fs-scale, 1));
}
.today:hover {
  border-color: var(--border-strong);
}
.title {
  font-size: calc(16px * var(--fs-scale, 1));
  font-weight: 600;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.count {
  font-size: calc(12px * var(--fs-scale, 1));
  white-space: nowrap;
}
.loading {
  font-size: calc(12px * var(--fs-scale, 1));
  white-space: nowrap;
}
.segmented {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  border-radius: 7px;
  background: var(--bg-hover);
}
.segmented button {
  min-width: 40px;
  height: 26px;
  padding: 0 10px;
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.segmented button.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.switch {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: 7px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.switch.on {
  background: var(--bg-active);
  border-color: color-mix(in srgb, var(--accent) 40%, transparent);
  color: var(--accent);
}
@media (max-width: 900px) {
  .toolbar {
    gap: 6px 8px;
    padding: 8px;
  }
  .count,
  .loading {
    display: none;
  }
  .segmented button {
    min-width: 34px;
    padding: 0 8px;
  }
}
</style>