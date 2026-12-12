<script setup lang="ts">
// 最近 N 天习惯热力图：按周排列，色阶表示当天打卡次数。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { HabitLog } from "../../types";
import { addDays, parseDate, todayString } from "../../utils/date";

const props = withDefaults(
  defineProps<{ logs?: HabitLog[]; color?: string; days?: number }>(),
  { logs: () => [], color: "", days: 30 },
);

const { t } = useI18n();

interface HeatCell {
  date: string;
  count: number;
  level: number;
}

function levelOf(count: number): number {
  if (count <= 0) return 0;
  return Math.min(4, count);
}

const cells = computed<HeatCell[]>(() => {
  const end = todayString();
  const start = addDays(end, -(props.days - 1));
  const counts = new Map<string, number>();
  for (const log of props.logs) {
    if (log.deletedAt || log.count <= 0) continue;
    counts.set(log.date, (counts.get(log.date) ?? 0) + log.count);
  }
  const lead = (parseDate(start).getDay() + 6) % 7;
  const result: HeatCell[] = [];
  for (let i = 0; i < lead; i++) result.push({ date: "", count: 0, level: 0 });
  for (let i = 0; i < props.days; i++) {
    const date = addDays(start, i);
    const count = counts.get(date) ?? 0;
    result.push({ date, count, level: levelOf(count) });
  }
  return result;
});

const hasLogs = computed(() => cells.value.some((cell) => cell.count > 0));

function cellStyle(cell: HeatCell): Record<string, string> | undefined {
  if (cell.level <= 0) return undefined;
  const base = props.color || "var(--accent)";
  return { background: `color-mix(in srgb, ${base} ${cell.level * 22}%, var(--bg-hover))` };
}
</script>

<template>
  <div class="heatmap">
    <div class="head">
      <span>{{ t("habits.recent30") }}</span>
      <span v-if="!hasLogs" class="muted">{{ t("habits.noLogs") }}</span>
    </div>
    <div class="grid">
      <span
        v-for="(cell, index) in cells"
        :key="cell.date || `blank-${index}`"
        class="cell"
        :class="{ blank: !cell.date }"
        :style="cellStyle(cell)"
        :title="cell.date ? `${cell.date} · ${cell.count}` : ''"
      />
    </div>
  </div>
</template>

<style scoped>
.heatmap {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 0 2px;
}
.head {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.head .muted {
  font-size: calc(10px * var(--fs-scale, 1));
}
.grid {
  display: grid;
  grid-template-rows: repeat(7, 13px);
  grid-auto-flow: column;
  grid-auto-columns: 13px;
  gap: 3px;
  overflow-x: auto;
  padding-bottom: 2px;
}
.cell {
  width: 13px;
  height: 13px;
  border-radius: 3px;
  background: var(--bg-hover);
}
.cell.blank {
  background: transparent;
}
</style>