<script setup lang="ts">
// 日期选择器：极简风格浮层，支持「日期 / 时间段」两个页签、快捷选择、日历与重复规则。
// 用 Teleport 挂到 body 并按锚点定位，避免被列表/看板的 overflow 裁切。
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { useSettingsStore } from "../../stores/settings";
import { addDays, toDateString, todayString } from "../../utils/date";
import { intlLocale } from "../../i18n";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task; anchor: HTMLElement | null }>();
const emit = defineEmits<{ close: [] }>();

const tasks = useTasksStore();
const settings = useSettingsStore();
const { t } = useI18n();

type Tab = "date" | "range";
const tab = ref<Tab>("date");
const draftDate = ref(props.task.dueDate || "");
const draftStart = ref(props.task.startTime || "");
const draftDue = ref(props.task.dueTime || "");
const draftAllDay = ref<boolean>(props.task.allDay ?? true);
const draftRepeat = ref(props.task.repeatRule || "");
const panel = ref<HTMLElement | null>(null);
const position = ref({ left: "0px", top: "0px" });

const today = todayString();
const base = draftDate.value ? new Date(`${draftDate.value}T00:00:00`) : new Date();
const cursor = ref(new Date(base.getFullYear(), base.getMonth(), 1));

const monthLabel = computed(() =>
  cursor.value.toLocaleDateString(intlLocale(settings.language), { year: "numeric", month: "long" }),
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
  const year = cursor.value.getFullYear();
  const month = cursor.value.getMonth();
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

function place() {
  const el = props.anchor;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  const width = Math.min(304, window.innerWidth - 16);
  const height = panel.value?.offsetHeight || 420;
  let left = Math.min(Math.max(8, rect.left), window.innerWidth - width - 8);
  let top = rect.bottom + 6;
  if (top + height > window.innerHeight - 8) {
    top = Math.max(8, rect.top - height - 6);
  }
  position.value = { left: `${left}px`, top: `${top}px` };
}

function shift(delta: number) {
  cursor.value = new Date(cursor.value.getFullYear(), cursor.value.getMonth() + delta, 1);
}

function pick(date: string) {
  draftDate.value = date;
}

async function apply() {
  await tasks.patch(props.task.id, {
    dueDate: draftDate.value,
    dueTime: draftAllDay.value ? "" : draftDue.value,
    startTime: draftAllDay.value ? "" : draftStart.value,
    allDay: draftAllDay.value,
    repeatRule: draftRepeat.value,
  });
  emit("close");
}

async function clear() {
  await tasks.patch(props.task.id, {
    dueDate: "",
    dueTime: "",
    startTime: "",
    allDay: false,
    repeatRule: "",
  });
  emit("close");
}

function onDocumentDown(event: MouseEvent) {
  const target = event.target as Node | null;
  if (!target) return;
  if (panel.value?.contains(target) || props.anchor?.contains(target)) return;
  emit("close");
}

onMounted(() => {
  place();
  window.addEventListener("resize", place);
  document.addEventListener("mousedown", onDocumentDown);
  requestAnimationFrame(place);
});
onBeforeUnmount(() => {
  window.removeEventListener("resize", place);
  document.removeEventListener("mousedown", onDocumentDown);
});
</script>

<template>
  <Teleport to="body">
    <div ref="panel" class="picker" :style="position" @click.stop>
      <div class="tabs">
        <button type="button" :class="{ on: tab === 'date' }" @click="tab = 'date'">{{ t("task.dueDate") }}</button>
        <button type="button" :class="{ on: tab === 'range' }" @click="tab = 'range'">{{ t("task.timeRange") }}</button>
      </div>

      <div class="quick">
        <button type="button" :title="t('common.today')" @click="pick(today)">
          <AppIcon name="sun" :size="17" />
          <span>{{ t("common.today") }}</span>
        </button>
        <button type="button" :title="t('common.tomorrow')" @click="pick(addDays(today, 1))">
          <AppIcon name="today" :size="17" />
          <span>{{ t("common.tomorrow") }}</span>
        </button>
        <button type="button" :title="t('task.nextWeek')" @click="pick(addDays(today, 7))">
          <AppIcon name="calendar" :size="17" />
          <span>{{ t("task.nextWeek") }}</span>
        </button>
        <button type="button" :title="t('task.pickDate')" @click="tab = 'date'">
          <AppIcon name="moon" :size="17" />
          <span>{{ t("task.pickDate") }}</span>
        </button>
      </div>

      <template v-if="tab === 'date'">
        <header class="month">
          <button type="button" class="nav" @click="shift(-1)"><AppIcon name="chevronLeft" :size="16" /></button>
          <strong>{{ monthLabel }}</strong>
          <button type="button" class="nav" @click="shift(1)"><AppIcon name="chevronRight" :size="16" /></button>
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
            :class="{ blank: !cell, today: cell?.date === today, selected: cell?.date === draftDate }"
            :disabled="!cell"
            @click="cell && pick(cell.date)"
          >
            {{ cell?.day ?? "" }}
          </button>
        </div>
      </template>

      <div v-else class="range">
        <label class="field">
          <span>{{ t("task.startTime") }}</span>
          <input v-model="draftStart" type="time" />
        </label>
        <label class="field">
          <span>{{ t("task.dueTime") }}</span>
          <input v-model="draftDue" type="time" />
        </label>
        <label class="allday">
          <input v-model="draftAllDay" type="checkbox" />
          <span>{{ t("task.allDay") }}</span>
        </label>
      </div>

      <button type="button" class="row" @click="tab = 'range'">
        <AppIcon name="clock" :size="15" />
        <span class="row-label">{{ t("task.dueTime") }}</span>
        <span class="row-value">
          {{ draftAllDay || (!draftStart && !draftDue) ? t("task.allDay") : `${draftStart || ""}${draftStart && draftDue ? "–" : ""}${draftDue}` }}
        </span>
        <AppIcon name="chevronRight" :size="14" />
      </button>

      <label class="row">
        <AppIcon name="repeat" :size="15" />
        <span class="row-label">{{ t("task.repeat") }}</span>
        <select v-model="draftRepeat" class="row-control">
          <option value="">{{ t("task.repeatNone") }}</option>
          <option value="daily">{{ t("task.repeatDaily") }}</option>
          <option value="weekday">{{ t("task.repeatWeekday") }}</option>
          <option value="weekly">{{ t("task.repeatWeekly") }}</option>
          <option value="monthly">{{ t("task.repeatMonthly") }}</option>
          <option value="yearly">{{ t("task.repeatYearly") }}</option>
        </select>
      </label>

      <footer class="actions">
        <button type="button" class="ok" @click="apply">{{ t("task.ok") }}</button>
        <button type="button" class="clear" @click="clear">{{ t("task.clear") }}</button>
      </footer>
    </div>
  </Teleport>
</template>

<style scoped>
.picker {
  position: fixed;
  z-index: 200;
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 304px;
  padding: 10px 12px 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow-md);
}
.tabs {
  display: flex;
  gap: 2px;
  background: var(--bg-hover);
  border-radius: 8px;
  padding: 2px;
}
.tabs button {
  flex: 1;
  height: 26px;
  font-size: 12px;
  border-radius: 6px;
  color: var(--text-muted);
}
.tabs button.on {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.quick {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 4px;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--border);
}
.quick button {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  padding: 5px 0;
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 10px;
}
.quick button:hover {
  background: var(--bg-hover);
  color: var(--accent);
}
.month {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
}
.nav {
  width: 26px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}
.weekdays,
.grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
}
.weekdays span {
  text-align: center;
  font-size: 10px;
  color: var(--text-muted);
  padding: 2px 0;
}
.day {
  height: 30px;
  font-size: 12px;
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
.range {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 4px 0;
}
.field {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-secondary);
}
.field input {
  width: 120px;
}
.allday {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text-secondary);
}
.row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  font-size: 12px;
  color: var(--text-secondary);
  padding: 5px 0;
  text-align: left;
}
.row-label {
  flex: none;
}
.row-value {
  flex: 1;
  text-align: right;
  color: var(--text);
}
.row-control {
  flex: 1;
  font-size: 12px;
  text-align: right;
}
.actions {
  display: flex;
  gap: 8px;
  padding-top: 2px;
}
.actions button {
  flex: 1;
  height: 30px;
  border-radius: 8px;
  font-size: 13px;
}
.actions .ok {
  background: var(--accent);
  color: var(--accent-contrast);
}
.actions .clear {
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
</style>
