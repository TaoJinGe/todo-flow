<script setup lang="ts">
// 日期选择器：极简风格浮层，支持「日期 / 时间段」两个页签、快捷选择、月历与重复规则。
// 用 Teleport 挂到 body 并按锚点定位，避免被列表/看板的 overflow 裁切。
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { parseRepeat, serializeRepeat } from "../../utils/repeat";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { addDays, todayString } from "../../utils/date";
import AppIcon from "../common/AppIcon.vue";
import DateCalendarGrid from "./DateCalendarGrid.vue";

const props = defineProps<{ task: Task; anchor: HTMLElement | null }>();
const emit = defineEmits<{ close: [] }>();

const tasks = useTasksStore();
const { t } = useI18n();

type Tab = "date" | "range";
const tab = ref<Tab>("date");
const draftDate = ref(props.task.dueDate || "");
const draftStart = ref(props.task.startTime || "");
const draftDue = ref(props.task.dueTime || "");
const draftAllDay = ref<boolean>(props.task.allDay ?? true);
const draftRepeat = ref(parseRepeat(props.task.repeatRule)?.freq ?? "");
const panel = ref<HTMLElement | null>(null);
const position = ref({ left: "0px", top: "0px" });

const today = todayString();
const base = draftDate.value ? new Date(`${draftDate.value}T00:00:00`) : new Date();
const cursor = ref(new Date(base.getFullYear(), base.getMonth(), 1));

function place() {
  const el = props.anchor;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  const width = Math.min(304, window.innerWidth - 16);
  const height = panel.value?.offsetHeight || 420;
  const left = Math.min(Math.max(8, rect.left), window.innerWidth - width - 8);
  let top = rect.bottom + 6;
  if (top + height > window.innerHeight - 8) {
    top = Math.max(8, rect.top - height - 6);
  }
  position.value = { left: `${left}px`, top: `${top}px` };
}

function shift(delta: number) {
  cursor.value = new Date(cursor.value.getFullYear(), cursor.value.getMonth() + delta, 1);
}

async function apply() {
  await tasks.patch(props.task.id, {
    dueDate: draftDate.value,
    dueTime: draftAllDay.value ? "" : draftDue.value,
    startTime: draftAllDay.value ? "" : draftStart.value,
    allDay: draftAllDay.value,
    repeatRule: draftRepeat.value
      ? serializeRepeat({ freq: draftRepeat.value as "daily", interval: 1, byWeekday: [], until: "" })
      : "",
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
        <button type="button" :title="t('common.today')" @click="draftDate = today">
          <AppIcon name="sun" :size="17" />
          <span>{{ t("common.today") }}</span>
        </button>
        <button type="button" :title="t('common.tomorrow')" @click="draftDate = addDays(today, 1)">
          <AppIcon name="today" :size="17" />
          <span>{{ t("common.tomorrow") }}</span>
        </button>
        <button type="button" :title="t('task.nextWeek')" @click="draftDate = addDays(today, 7)">
          <AppIcon name="calendar" :size="17" />
          <span>{{ t("task.nextWeek") }}</span>
        </button>
        <button type="button" :title="t('task.pickDate')" @click="tab = 'date'">
          <AppIcon name="moon" :size="17" />
          <span>{{ t("task.pickDate") }}</span>
        </button>
      </div>

      <DateCalendarGrid v-if="tab === 'date'" :cursor="cursor" :value="draftDate" @pick="draftDate = $event" @shift="shift" />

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
  font-size: calc(12px * var(--fs-scale, 1));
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
  font-size: calc(10px * var(--fs-scale, 1));
}
.quick button:hover {
  background: var(--bg-hover);
  color: var(--accent);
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
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.field input {
  width: 120px;
}
.allday {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  font-size: calc(12px * var(--fs-scale, 1));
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
  font-size: calc(12px * var(--fs-scale, 1));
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
  font-size: calc(13px * var(--fs-scale, 1));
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
