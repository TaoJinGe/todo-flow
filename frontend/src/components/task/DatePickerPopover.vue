<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useSettingsStore } from "../../stores/settings";
import { addDays, todayString, toDateString } from "../../utils/date";
import { intlLocale } from "../../i18n";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ value: string }>();
const emit = defineEmits<{ select: [date: string]; clear: []; close: [] }>();
const { t } = useI18n();
const settings = useSettingsStore();

const base = props.value ? new Date(`${props.value}T00:00:00`) : new Date();
const cursor = ref(new Date(base.getFullYear(), base.getMonth(), 1));
const today = todayString();

const monthLabel = computed(() =>
  cursor.value.toLocaleDateString(intlLocale(settings.language), { year: "numeric", month: "long" }),
);

const weekdays = computed(() => [
  t("common.weekdays.mon"),
  t("common.weekdays.tue"),
  t("common.weekdays.wed"),
  t("common.weekdays.thu"),
  t("common.weekdays.fri"),
  t("common.weekdays.sat"),
  t("common.weekdays.sun"),
]);

const cells = computed(() => {
  const year = cursor.value.getFullYear();
  const month = cursor.value.getMonth();
  const first = new Date(year, month, 1);
  const offset = (first.getDay() + 6) % 7;
  const total = new Date(year, month + 1, 0).getDate();
  const out: Array<{ date: string; day: number; inMonth: boolean } | null> = [];
  for (let i = 0; i < offset; i++) out.push(null);
  for (let day = 1; day <= total; day++) {
    out.push({ date: toDateString(new Date(year, month, day)), day, inMonth: true });
  }
  while (out.length % 7 !== 0) out.push(null);
  return out;
});

function shift(delta: number) {
  cursor.value = new Date(cursor.value.getFullYear(), cursor.value.getMonth() + delta, 1);
}

function pick(date: string) {
  emit("select", date);
}
</script>

<template>
  <div class="date-popover" @click.stop>
    <header class="head">
      <button type="button" class="nav" @click="shift(-1)"><AppIcon name="chevronLeft" :size="15" /></button>
      <strong>{{ monthLabel }}</strong>
      <button type="button" class="nav" @click="shift(1)"><AppIcon name="chevronRight" :size="15" /></button>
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
        :class="{ empty: !cell, today: cell?.date === today, selected: cell?.date === value }"
        :disabled="!cell"
        @click="cell && pick(cell.date)"
      >
        {{ cell?.day ?? "" }}
      </button>
    </div>
    <footer class="quick">
      <button type="button" @click="pick(today)">{{ t("common.today") }}</button>
      <button type="button" @click="pick(addDays(today, 1))">{{ t("common.tomorrow") }}</button>
      <button type="button" @click="pick(addDays(today, 7))">{{ t("nav.next7") }}</button>
      <button type="button" class="clear" @click="emit('clear')">{{ t('task.clearDate') }}</button>
    </footer>
  </div>
</template>

<style scoped>
.date-popover {
  position: absolute;
  z-index: 120;
  top: 30px;
  left: 0;
  width: 268px;
  padding: 10px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 9px;
  box-shadow: var(--shadow-md);
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 13px;
}
.nav {
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}
.weekdays,
.grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 1px;
}
.weekdays span {
  text-align: center;
  font-size: 11px;
  color: var(--text-muted);
  padding: 3px 0;
}
.day {
  height: 28px;
  font-size: 12px;
  color: var(--text);
  border-radius: 5px;
  padding: 0;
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
  color: #fff;
}
.day.empty {
  visibility: hidden;
}
.quick {
  display: flex;
  gap: 6px;
  margin-top: 8px;
  border-top: 1px solid var(--border);
  padding-top: 8px;
}
.quick button {
  font-size: 11px;
  padding: 3px 8px;
  border-radius: 10px;
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
.quick .clear {
  margin-left: auto;
  color: var(--danger);
}
</style>