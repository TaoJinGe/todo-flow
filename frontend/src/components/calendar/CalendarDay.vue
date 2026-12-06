<script setup lang="ts">
// 日视图：单日时间轴，复用周视图的时间网格。
import { computed } from "vue";
import CalendarTimeGrid from "./CalendarTimeGrid.vue";
import type { CalendarDropPayload } from "./useCalendar";
import type { Task } from "../../types";

const props = withDefaults(
  defineProps<{
    date: string;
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

const dates = computed(() => [props.date]);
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