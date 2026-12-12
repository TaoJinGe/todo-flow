<script setup lang="ts">
// 月视图：6x7 网格、农历/节日角标、全天与定时任务、拖拽换日期。
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import CalendarTaskChip from "./CalendarTaskChip.vue";
import { dateNote } from "./dateNote";
import type { CalendarDropPayload } from "./useCalendar";
import type { Task } from "../../types";
import type { CalendarCell } from "../../utils/date";
import { parseDate, todayString, weekdayNames } from "../../utils/date";

const props = withDefaults(
  defineProps<{
    cells: CalendarCell[];
    weekStart: number;
    locale: string;
    showLunar: boolean;
    showHolidays: boolean;
    timeFormat: "12" | "24";
    tasksFor: (date: string) => Task[];
  }>(),
  { timeFormat: "24" },
);

const emit = defineEmits<{
  openTask: [id: string];
  toggleTask: [task: Task];
  addTask: [date: string];
  dropTask: [payload: CalendarDropPayload];
}>();

const { t } = useI18n();
const dragOver = ref("");
const today = todayString();

const weekdays = computed(() => weekdayNames(props.locale, props.weekStart));

function isWeekend(index: number): boolean {
  return index % 7 >= 5;
}

const displayCells = computed(() =>
  props.cells.map((cell) => ({
    ...cell,
    note: dateNote(cell.date, props.showHolidays, props.showLunar, t),
  })),
);

function dayNumber(date: string): number {
  return parseDate(date).getDate();
}

function onDragOver(event: DragEvent, date: string) {
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
  dragOver.value = date;
}

function onDragLeave(date: string) {
  if (dragOver.value === date) dragOver.value = "";
}

function onDrop(event: DragEvent, date: string) {
  event.preventDefault();
  dragOver.value = "";
  const id =
    event.dataTransfer?.getData("text/plain") ||
    event.dataTransfer?.getData("application/x-todo-flow-task") ||
    "";
  if (id) emit("dropTask", { id, date });
}
</script>

<template>
  <div class="month">
    <div class="weekdays">
      <span
        v-for="(name, index) in weekdays"
        :key="name"
        class="weekday"
        :class="{ weekend: isWeekend(index) }"
      >
        {{ name }}
      </span>
    </div>
    <div class="grid">
      <div
        v-for="(cell, index) in displayCells"
        :key="cell.date"
        class="cell"
        :class="{
          outside: !cell.inMonth,
          today: cell.date === today,
          weekend: isWeekend(index),
          'drag-over': dragOver === cell.date,
        }"
        @click="emit('addTask', cell.date)"
        @dragover="onDragOver($event, cell.date)"
        @dragleave="onDragLeave(cell.date)"
        @drop="onDrop($event, cell.date)"
      >
        <div class="cell-head">
          <span class="day-num">{{ dayNumber(cell.date) }}</span>
          <span v-if="cell.note.text" class="note" :class="{ holiday: cell.note.holiday }">
            {{ cell.note.text }}
          </span>
          <span class="spacer" />
          <button
            class="add"
            type="button"
            :aria-label="t('calendar.createOnDate', { date: cell.date })"
            :title="t('calendar.createOnDate', { date: cell.date })"
            @click.stop="emit('addTask', cell.date)"
          >
            <AppIcon name="plus" :size="13" />
          </button>
        </div>
        <div class="tasks scroll">
          <CalendarTaskChip
            v-for="task in tasksFor(cell.date)"
            :key="task.id"
            :task="task"
            :time-format="timeFormat"
            @open="emit('openTask', $event)"
            @toggle="emit('toggleTask', $event)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.month {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px;
}
.weekdays {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 2px;
  padding: 0 1px;
}
.weekday {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
  text-align: center;
  padding: 2px 0;
}
.weekday.weekend {
  color: var(--text-secondary);
}
.grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  grid-template-rows: repeat(6, minmax(0, 1fr));
  gap: 2px;
  padding: 2px;
  background: var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}
.cell {
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px;
  background: var(--bg-elevated);
  border-radius: 4px;
  cursor: pointer;
  transition: background var(--motion, 0.15s) ease;
}
.cell:hover {
  background: var(--bg-hover);
}
.cell.outside {
  background: var(--bg);
}
.cell.outside .day-num,
.cell.outside .note {
  color: var(--text-muted);
  opacity: 0.7;
}
.cell.weekend:not(.outside) {
  background: color-mix(in srgb, var(--text-muted) 4%, var(--bg-elevated));
}
.cell.drag-over {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
  background: var(--bg-active);
}
.cell-head {
  display: flex;
  align-items: center;
  gap: 4px;
  min-height: 20px;
}
.day-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  font-size: calc(12px * var(--fs-scale, 1));
  font-weight: 600;
  color: var(--text-secondary);
  border-radius: 50%;
}
.cell.today .day-num {
  background: var(--accent);
  color: var(--accent-contrast);
}
.note {
  font-size: calc(10px * var(--fs-scale, 1));
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.note.holiday {
  color: var(--accent);
  font-weight: 600;
}
.spacer {
  flex: 1;
}
.add {
  width: 20px;
  height: 20px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  opacity: 0;
}
.cell:hover .add,
.cell:focus-within .add {
  opacity: 1;
}
.add:hover {
  color: var(--accent);
}
.tasks {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow-y: auto;
  overflow-x: hidden;
}
@media (max-width: 900px) {
  .month {
    padding: 6px;
    gap: 3px;
  }
  .grid,
  .weekdays {
    gap: 1px;
  }
  .cell {
    padding: 3px;
    border-radius: 3px;
  }
  .cell-head {
    gap: 2px;
  }
  .note {
    font-size: calc(9px * var(--fs-scale, 1));
  }
}
</style>