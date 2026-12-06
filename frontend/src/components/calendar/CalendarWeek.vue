<script setup lang="ts">
// 周视图：计算当前周日期，交给时间轴网格渲染。
import { computed } from "vue";
import CalendarTimeGrid from "./CalendarTimeGrid.vue";
import type { CalendarDropPayload } from "./useCalendar";
import type { Task } from "../../types";
import { weekDates } from "../../utils/date";

const props = withDefaults(
  defineProps<{
    anchor: string;
    weekStart: number;
    locale: string;
    timeFormat: "12" | "24";
    allDayTasksFor: (date: string) => Task[];
    timedTasksFor: (date: string) => Task[];
  }>(),
  { timeFormat: "24" },
);

defineEmits<{
  openTask: [id: string];
  toggleTask: [task: Task];
  dropTask: [payload: CalendarDropPayload];
}>();

const dates = computed(() => weekDates(props.anchor, props.weekStart));
</script>

<template>
  <CalendarTimeGrid
    :dates="dates"
    :locale="locale"
    :time-format="timeFormat"
    :all-day-tasks-for="allDayTasksFor"
    :timed-tasks-for="timedTasksFor"
    @open-task="$emit('openTask', $event)"
    @toggle-task="$emit('toggleTask', $event)"
    @drop-task="$emit('dropTask', $event)"
  />
</template>