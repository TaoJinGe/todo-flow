<script setup lang="ts">
// 月历网格：只负责渲染某个月的日期格与翻页，选择与状态由父组件持有。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettingsStore } from "../../stores/settings";
import { toDateString, todayString } from "../../utils/date";
import { intlLocale } from "../../i18n";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ cursor: Date; value: string }>();
const emit = defineEmits<{ pick: [date: string]; shift: [delta: number] }>();

const settings = useSettingsStore();
const { t } = useI18n();
const today = todayString();

const monthLabel = computed(() =>
  props.cursor.toLocaleDateString(intlLocale(settings.language), { year: "numeric", month: "long" }),
);
const weekdays = computed(() => [
  t("common.weekdays.sun"),
  t("common.weekdays.mon"),
  t("common.weekdays.tue"),
  t("common.weekdays.wed"),
  t("common.weekdays.thu"),
  t("common.weekdays.fri"),
  t("common.weekdays.sat"),
]);
const cells = computed(() => {
  const year = props.cursor.getFullYear();
  const month = props.cursor.getMonth();
  const offset = new Date(year, month, 1).getDay();
  const total = new Date(year, month + 1, 0).getDate();
  const out: Array<{ date: string; day: number } | null> = [];
  for (let i = 0; i < offset; i++) out.push(null);
  for (let day = 1; day <= total; day++) {
    out.push({ date: toDateString(new Date(year, month, day)), day });
  }
  while (out.length % 7 !== 0) out.push(null);
  return out;
});
</script>

<template>
  <div class="calendar">
    <header class="month">
      <button type="button" class="nav" @click="emit('shift', -1)">
        <AppIcon name="chevronLeft" :size="16" />
      </button>
      <strong>{{ monthLabel }}</strong>
      <button type="button" class="nav" @click="emit('shift', 1)">
        <AppIcon name="chevronRight" :size="16" />
      </button>
    </header>
    <div class="weekdays">
      <span v-for="label in weekdays" :key="label">{{ label }}</span>
    </div>
    <div class="grid">
      <button
        v-for="(cell, index) in cells"
        :key="index"
        type="button"
        class="day"
        :class="{ blank: !cell, today: cell?.date === today, selected: cell?.date === value }"
        :disabled="!cell"
        @click="cell && emit('pick', cell.date)"
      >
        {{ cell?.day ?? "" }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.calendar {
  display: flex;
  flex-direction: column;
}
.month {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: calc(13px * var(--fs-scale, 1));
}
.nav {
  width: 28px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text);
  border-radius: 6px;
}
.nav:hover {
  background: var(--bg-hover);
}
.weekdays,
.grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
}
.weekdays span {
  text-align: center;
  font-size: calc(10px * var(--fs-scale, 1));
  color: var(--text-muted);
  padding: 2px 0;
}
.day {
  height: 30px;
  font-size: calc(12px * var(--fs-scale, 1));
  border-radius: 6px;
  color: var(--text);
}
.day:hover:not(:disabled) {
  background: var(--bg-hover);
}
.day.today {
  color: var(--accent);
  font-weight: 600;
}
.day.selected {
  background: var(--accent);
  color: var(--accent-contrast);
  font-weight: 600;
}
.day.blank {
  visibility: hidden;
}
</style>
