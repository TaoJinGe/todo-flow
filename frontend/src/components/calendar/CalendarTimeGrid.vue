<script setup lang="ts">
// 周/日视图的时间轴：全天行 + 24 小时网格，支持拖拽到具体时间。
import { useI18n } from "vue-i18n";
import CalendarTaskChip from "./CalendarTaskChip.vue";
import { useTimeGrid } from "./useTimeGrid";
import type { CalendarDropPayload } from "./useCalendar";
import type { Task } from "../../types";

const props = withDefaults(
  defineProps<{
    dates: string[];
    locale: string;
    timeFormat: "12" | "24";
    allDayTasksFor: (date: string) => Task[];
    timedTasksFor: (date: string) => Task[];
  }>(),
  { timeFormat: "24" },
);

const emit = defineEmits<{
  openTask: [id: string];
  toggleTask: [task: Task];
  dropTask: [payload: CalendarDropPayload];
}>();

const { t } = useI18n();
const {
  HOUR_HEIGHT,
  today,
  dragOver,
  hours,
  totalHeight,
  gridStyle,
  minWidth,
  entriesFor,
  chipStyle,
  hourLabel,
  weekdayName,
  monthDay,
  onDragOver,
  onDragLeave,
  onDropAllDay,
  onDropTimed,
} = useTimeGrid(props, (payload) => emit("dropTask", payload));
</script>

<template>
  <div class="time-grid" :class="{ single: dates.length === 1 }">
    <div class="scroll-area scroll">
      <div class="inner" :style="{ minWidth: `${minWidth}px` }">
        <div class="head-row" :style="gridStyle">
          <div class="gutter head-gutter" />
          <div
            v-for="date in dates"
            :key="date"
            class="day-head"
            :class="{ today: date === today }"
          >
            <span class="weekday">{{ weekdayName(date) }}</span>
            <span class="month-day">{{ monthDay(date) }}</span>
          </div>
        </div>

        <div class="allday-row" :style="gridStyle">
          <div class="gutter allday-label">{{ t("calendar.allDay") }}</div>
          <div
            v-for="date in dates"
            :key="date"
            class="allday-col"
            :class="{ 'drag-over': dragOver === `${date}:all` }"
            @dragover="onDragOver($event, `${date}:all`)"
            @dragleave="onDragLeave(`${date}:all`)"
            @drop="onDropAllDay($event, date)"
          >
            <CalendarTaskChip
              v-for="task in allDayTasksFor(date)"
              :key="task.id"
              :task="task"
              :show-time="false"
              @open="emit('openTask', $event)"
              @toggle="emit('toggleTask', $event)"
            />
          </div>
        </div>

        <div class="body" :style="[gridStyle, { height: `${totalHeight}px` }]">
          <div class="hours">
            <span
              v-for="hour in hours"
              :key="hour"
              class="hour-label"
              :style="{ top: `${hour * HOUR_HEIGHT + 2}px` }"
            >
              {{ hourLabel(hour) }}
            </span>
          </div>
          <div
            v-for="date in dates"
            :key="date"
            class="day-col"
            :class="{ 'drag-over': dragOver === `${date}:time` }"
            @dragover="onDragOver($event, `${date}:time`)"
            @dragleave="onDragLeave(`${date}:time`)"
            @drop="onDropTimed($event, date)"
          >
            <CalendarTaskChip
              v-for="entry in entriesFor(date)"
              :key="entry.task.id"
              class="timed-chip"
              :style="chipStyle(entry)"
              :task="entry.task"
              :time-format="timeFormat"
              @open="emit('openTask', $event)"
              @toggle="emit('toggleTask', $event)"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.time-grid {
  flex: 1;
  min-height: 0;
  display: flex;
}
.scroll-area {
  flex: 1;
  min-height: 0;
}
.inner {
  position: relative;
  width: 100%;
}
.head-row {
  position: sticky;
  top: 0;
  z-index: 4;
  display: grid;
  height: 50px;
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
}
.allday-row {
  position: sticky;
  top: 50px;
  z-index: 3;
  display: grid;
  min-height: 30px;
  max-height: 110px;
  background: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
}
.day-head {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 1px;
  min-width: 0;
  padding: 4px 8px;
  border-left: 1px solid var(--border);
}
.day-head.today .month-day {
  color: var(--accent);
  font-weight: 600;
}
.weekday {
  font-size: 11px;
  color: var(--text-muted);
}
.month-day {
  font-size: 13px;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.gutter {
  position: sticky;
  left: 0;
  z-index: 5;
  background: var(--bg-elevated);
}
.allday-label {
  display: flex;
  align-items: flex-start;
  justify-content: flex-end;
  padding: 6px 6px 0 0;
  font-size: 11px;
  color: var(--text-muted);
  border-right: 1px solid var(--border);
}
.allday-col {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  padding: 3px;
  border-left: 1px solid var(--border);
  overflow-y: auto;
}
.allday-col.drag-over,
.day-col.drag-over {
  background: var(--bg-active);
  box-shadow: inset 0 0 0 2px var(--accent);
}
.body {
  display: grid;
  position: relative;
}
.hours {
  position: sticky;
  left: 0;
  z-index: 2;
  background: var(--bg-elevated);
  border-right: 1px solid var(--border);
}
.hour-label {
  position: absolute;
  right: 6px;
  font-size: 10px;
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
}
.day-col {
  position: relative;
  min-width: 0;
  border-left: 1px solid var(--border);
  background-image: repeating-linear-gradient(
    to bottom,
    var(--border) 0,
    var(--border) 1px,
    transparent 1px,
    transparent 48px
  );
}
.timed-chip {
  position: absolute;
  z-index: 1;
  box-shadow: var(--shadow-sm);
}
.timed-chip:hover {
  z-index: 2;
}
.single .day-head {
  align-items: flex-start;
}
@media (max-width: 900px) {
  .head-row {
    height: 46px;
  }
  .allday-row {
    top: 46px;
  }
  .day-head {
    padding: 3px 6px;
  }
  .month-day {
    font-size: 12px;
  }
}
</style>