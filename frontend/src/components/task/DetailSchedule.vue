<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { useListsStore } from "../../stores/lists";
import { useSettingsStore } from "../../stores/settings";
import { parseRepeat, serializeRepeat, WEEKDAY_VALUES, type RepeatRule } from "../../utils/repeat";
import { addDays, formatTime, todayString } from "../../utils/date";
import TagPicker from "./TagPicker.vue";
import DatePickerPopover from "./DatePickerPopover.vue";
import TimePickerPopover from "./TimePickerPopover.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task }>();
const tasks = useTasksStore();
const lists = useListsStore();
const settings = useSettingsStore();
const { t } = useI18n();

const repeat = ref<RepeatRule | null>(parseRepeat(props.task.repeatRule));
const dateOpen = ref(false);
const timeOpen = ref(false);
const weekdayLabels = computed(() => [
  t("common.weekdays.mon"),
  t("common.weekdays.tue"),
  t("common.weekdays.wed"),
  t("common.weekdays.thu"),
  t("common.weekdays.fri"),
  t("common.weekdays.sat"),
  t("common.weekdays.sun"),
]);

watch(
  () => props.task.id,
  () => {
    repeat.value = parseRepeat(props.task.repeatRule);
  },
);

async function patch(partial: Partial<import("../../types").TaskInput>) {
  await tasks.patch(props.task.id, partial);
}

async function setList(event: Event) {
  const listId = (event.target as HTMLSelectElement).value;
  await tasks.move(props.task.id, listId);
}

async function setDate(value: string) {
  dateOpen.value = false;
  await patch({ dueDate: value, allDay: value ? !props.task.dueTime : false });
}

async function setTimeRange(value: { startTime: string; dueTime: string; allDay: boolean }) {
  timeOpen.value = false;
  await patch(value);
}

async function clearTime() {
  timeOpen.value = false;
  await patch({ startTime: "", dueTime: "", allDay: true });
}

async function quickDate(offset: number) {
  const value = offset === 0 ? todayString() : addDays(todayString(), offset);
  await patch({ dueDate: value, allDay: !props.task.dueTime });
}

async function clearDate() {
  dateOpen.value = false;
  await patch({ dueDate: "", dueTime: "", allDay: false });
}

async function toggleAllDay() {
  if (props.task.dueTime) {
    await patch({ dueTime: "" });
  } else {
    await patch({ allDay: !props.task.allDay });
  }
}

async function setPriority(value: number) {
  await patch({ priority: props.task.priority === value ? 0 : value });
}

async function setQuadrant(event: Event) {
  const value = Number((event.target as HTMLSelectElement).value);
  await patch({ quadrantOverride: value });
}

async function setRepeatFreq(event: Event) {
  const value = (event.target as HTMLSelectElement).value;
  if (value === "none") {
    repeat.value = null;
    await patch({ repeatRule: "" });
    return;
  }
  const next: RepeatRule = {
    freq: value as RepeatRule["freq"],
    interval: repeat.value?.interval ?? 1,
    byWeekday: repeat.value?.byWeekday ?? [],
    until: repeat.value?.until ?? "",
  };
  repeat.value = next;
  await patch({ repeatRule: serializeRepeat(next) });
}

async function updateRepeat(partial: Partial<RepeatRule>) {
  if (!repeat.value) return;
  repeat.value = { ...repeat.value, ...partial };
  await patch({ repeatRule: serializeRepeat(repeat.value) });
}

function toggleWeekday(day: number) {
  if (!repeat.value) return;
  const set = new Set(repeat.value.byWeekday);
  if (set.has(day)) set.delete(day);
  else set.add(day);
  updateRepeat({ byWeekday: Array.from(set).sort() });
}

async function updateTags(ids: string[]) {
  await patch({ tagIds: ids });
}

const timeLabel = computed(() => {
  if (!props.task.dueTime) return "";
  const format = settings.values["datetime.timeFormat"] === "12" ? "12" : "24";
  return formatTime(props.task.dueTime, format);
});
</script>

<template>
  <div class="schedule">
    <div class="row">
      <span class="label"><AppIcon name="list" :size="14" />{{ t("task.moveTo") }}</span>
      <select :value="task.listId" @change="setList">
        <option v-for="list in lists.taskLists" :key="list.id" :value="list.id">
          {{ list.id === "inbox" ? t("nav.inbox") : list.name }}
        </option>
      </select>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="calendar" :size="14" />{{ t("task.dueDate") }}</span>
      <div class="dates">
        <button type="button" class="date-button" @click="dateOpen = !dateOpen">
          {{ task.dueDate || t("task.dueDate") }}
        </button>
        <DatePickerPopover
          v-if="dateOpen"
          :value="task.dueDate"
          @select="setDate"
          @clear="clearDate"
        />
        <button type="button" class="time-button" :disabled="!task.dueDate" @click="timeOpen = !timeOpen">
          {{ task.allDay || !task.dueTime ? t("task.allDay") : (task.startTime ? task.startTime + "–" : "") + task.dueTime }}
        </button>
        <TimePickerPopover
          v-if="timeOpen"
          :start-time="task.startTime"
          :due-time="task.dueTime"
          :all-day="task.allDay"
          @save="setTimeRange"
          @clear="clearTime"
        />
        <button v-if="task.dueDate" type="button" class="clear" :title="t('task.clearDate')" @click="clearDate">
          <AppIcon name="x" :size="13" />
        </button>
      </div>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="flag" :size="14" />{{ t("task.priority") }}</span>
      <div class="segments">
        <button type="button" :class="{ active: task.priority === 5 }" @click="setPriority(5)">
          {{ t("task.priorityHigh") }}
        </button>
        <button type="button" :class="{ active: task.priority === 3 }" @click="setPriority(3)">
          {{ t("task.priorityMedium") }}
        </button>
        <button type="button" :class="{ active: task.priority === 1 }" @click="setPriority(1)">
          {{ t("task.priorityLow") }}
        </button>
        <button type="button" :class="{ active: task.priority === 0 }" @click="setPriority(0)">
          {{ t("task.priorityNone") }}
        </button>
      </div>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="repeat" :size="14" />{{ t("task.repeat") }}</span>
      <div class="repeat">
        <select :value="repeat?.freq ?? 'none'" @change="setRepeatFreq">
          <option value="none">{{ t("task.repeatNone") }}</option>
          <option value="daily">{{ t("task.repeatDaily") }}</option>
          <option value="weekday">{{ t("task.repeatWeekday") }}</option>
          <option value="weekly">{{ t("task.repeatWeekly") }}</option>
          <option value="monthly">{{ t("task.repeatMonthly") }}</option>
          <option value="yearly">{{ t("task.repeatYearly") }}</option>
        </select>
        <template v-if="repeat">
          <input
            type="number"
            min="1"
            max="99"
            class="interval"
            :value="repeat.interval"
            @change="updateRepeat({ interval: Number(($event.target as HTMLInputElement).value) || 1 })"
          />
          <div v-if="repeat.freq === 'weekly'" class="weekdays">
            <button
              v-for="day in WEEKDAY_VALUES"
              :key="day"
              type="button"
              :class="{ on: repeat.byWeekday.includes(day) }"
              @click="toggleWeekday(day)"
            >
              {{ weekdayLabels[day - 1] }}
            </button>
          </div>
          <input
            type="date"
            :value="repeat.until"
            :title="t('task.repeatUntil')"
            @change="updateRepeat({ until: ($event.target as HTMLInputElement).value })"
          />
        </template>
      </div>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="grid" :size="14" />{{ t("task.quadrant") }}</span>
      <select :value="task.quadrantOverride" @change="setQuadrant">
        <option :value="0">{{ t("task.quadrantAuto") }}</option>
        <option :value="1">{{ t("quadrant.q1") }}</option>
        <option :value="2">{{ t("quadrant.q2") }}</option>
        <option :value="3">{{ t("quadrant.q3") }}</option>
        <option :value="4">{{ t("quadrant.q4") }}</option>
      </select>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="tag" :size="14" />{{ t("task.tags") }}</span>
      <TagPicker :selected="task.tagIds ?? []" @change="updateTags" />
    </div>
  </div>
</template>

<style scoped>
.schedule {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 12px;
}
.label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--text-secondary);
  width: 78px;
  flex: none;
  padding-top: 3px;
}
.dates,
.repeat {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.dates input[type="date"],
.dates input[type="time"] {
  font-size: 12px;
}
.allday {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-secondary);
}
.clear {
  color: var(--text-muted);
  padding: 2px;
}
.segments {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}
.segments button {
  border: 1px solid var(--border);
  font-size: 12px;
  padding: 3px 8px;
  color: var(--text-secondary);
}
.segments button.active {
  border-color: var(--accent);
  background: var(--bg-active);
  color: var(--text);
}
.interval {
  width: 64px;
  font-size: 12px;
}
.weekdays {
  display: flex;
  gap: 3px;
}
.weekdays button {
  width: 26px;
  height: 24px;
  font-size: 11px;
  border: 1px solid var(--border);
  color: var(--text-secondary);
  padding: 0;
}
.weekdays button.on {
  background: var(--bg-active);
  border-color: var(--accent);
  color: var(--text);
}
select {
  font-size: 12px;
}
</style>
<style scoped>
.chip {
  font-size: 11px;
  padding: 2px 7px;
  border: 1px solid var(--border);
  border-radius: 12px;
  color: var(--text-secondary);
  background: transparent;
}
.chip:hover {
  border-color: var(--accent);
  color: var(--accent);
}
</style>

<style scoped>
.date-button {
  min-width: 104px;
  height: 28px;
  padding: 0 9px;
  font-size: 12px;
  text-align: left;
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--text);
  background: var(--bg-elevated);
}
.dates {
  position: relative;
}
</style>

<style scoped>
.time-button {
  min-width: 72px;
  height: 28px;
  padding: 0 9px;
  font-size: 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--text);
  background: var(--bg-elevated);
}
</style>
