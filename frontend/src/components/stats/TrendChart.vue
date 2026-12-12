<script setup lang="ts">
// 趋势图：纯 SVG 折线 + 面积，可在完成任务 / 专注分钟 / 习惯打卡之间切换，不引入图表库。
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { TrendPoint } from "../../types";
import { shortDate } from "../../utils/format";

type Metric = "done" | "focus" | "habits";

const props = defineProps<{ points: TrendPoint[] }>();
const { t } = useI18n();

const WIDTH = 720;
const HEIGHT = 240;
const PAD = { left: 34, right: 10, top: 12, bottom: 26 };
const innerW = WIDTH - PAD.left - PAD.right;
const innerH = HEIGHT - PAD.top - PAD.bottom;

const metric = ref<Metric>("done");
const METRICS = computed<Array<{ key: Metric; label: string; color: string }>>(() => [
  { key: "done", label: t("stats.done"), color: "var(--accent)" },
  { key: "focus", label: t("stats.focus"), color: "var(--warning)" },
  { key: "habits", label: t("stats.habits"), color: "var(--success)" },
]);

const seriesColor = computed(
  () => METRICS.value.find((item) => item.key === metric.value)?.color ?? "var(--accent)",
);
const unitLabel = computed(() =>
  metric.value === "focus" ? t("stats.minutes") : t("stats.units.count"),
);
const values = computed(() => props.points.map((point) => Math.max(0, Number(point[metric.value]) || 0)));
const maxValue = computed(() => Math.max(1, ...values.value));

function niceStep(raw: number): number {
  const safe = Math.max(raw, 1e-6);
  const exponent = Math.floor(Math.log10(safe));
  const base = Math.pow(10, exponent);
  const normalized = safe / base;
  const factor = normalized <= 1 ? 1 : normalized <= 2 ? 2 : normalized <= 5 ? 5 : 10;
  return factor * base;
}

const step = computed(() => Math.max(1, niceStep(maxValue.value / 3)));
const yMax = computed(() => Math.max(step.value, Math.ceil(maxValue.value / step.value) * step.value));
const ticks = computed(() => {
  const result: number[] = [];
  for (let value = 0; value <= yMax.value + 1e-6; value += step.value) result.push(Math.round(value));
  return result;
});

function xAt(index: number): number {
  const count = values.value.length;
  return PAD.left + (count <= 1 ? innerW / 2 : (index / (count - 1)) * innerW);
}

function yAt(value: number): number {
  return PAD.top + innerH - (value / yMax.value) * innerH;
}

const linePoints = computed(() =>
  values.value.map((value, index) => `${xAt(index).toFixed(1)},${yAt(value).toFixed(1)}`).join(" "),
);

const areaPath = computed(() => {
  const count = values.value.length;
  if (count === 0) return "";
  const bottom = PAD.top + innerH;
  const head = `M ${xAt(0).toFixed(1)} ${bottom}`;
  const body = values.value.map((value, index) => `L ${xAt(index).toFixed(1)} ${yAt(value).toFixed(1)}`).join(" ");
  return `${head} ${body} L ${xAt(count - 1).toFixed(1)} ${bottom} Z`;
});

const xLabels = computed(() => {
  const count = props.points.length;
  if (count === 0) return [];
  const positions = [0, Math.round((count - 1) / 4), Math.round((count - 1) / 2), Math.round((count - 1) * 0.75), count - 1];
  return [...new Set(positions)].filter((index) => index >= 0 && index < count);
});
</script>

<template>
  <section class="trend">
    <header>
      <div class="titles">
        <h3>{{ t("stats.trend") }}</h3>
        <span class="muted">{{ points.length }} {{ t("stats.units.days") }}</span>
      </div>
      <div class="legend">
        <button
          v-for="item in METRICS"
          :key="item.key"
          type="button"
          class="legend-item"
          :class="{ active: metric === item.key }"
          @click="metric = item.key"
        >
          <span class="dot" :style="{ background: item.color }" />
          {{ item.label }}
        </button>
      </div>
    </header>

    <svg
      class="chart"
      :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
      role="img"
      :aria-label="t('stats.trend')"
    >
      <g class="grid">
        <line
          v-for="tick in ticks"
          :key="`grid-${tick}`"
          :x1="PAD.left"
          :x2="WIDTH - PAD.right"
          :y1="yAt(tick)"
          :y2="yAt(tick)"
        />
      </g>
      <g class="axis">
        <text
          v-for="tick in ticks"
          :key="`y-${tick}`"
          :x="PAD.left - 6"
          :y="yAt(tick) + 3"
          text-anchor="end"
        >
          {{ tick }}
        </text>
        <text
          v-for="index in xLabels"
          :key="`x-${index}`"
          :x="xAt(index)"
          :y="HEIGHT - 8"
          text-anchor="middle"
        >
          {{ shortDate(points[index]?.date ?? "") }}
        </text>
      </g>
      <path class="area" :d="areaPath" :style="{ color: seriesColor }" />
      <polyline class="line" :points="linePoints" :style="{ stroke: seriesColor }" />
      <g class="points">
        <circle
          v-for="(value, index) in values"
          :key="`point-${index}`"
          :cx="xAt(index)"
          :cy="yAt(value)"
          r="2.4"
          :style="{ fill: seriesColor }"
        >
          <title>{{ points[index]?.date }} · {{ value }} {{ unitLabel }}</title>
        </circle>
      </g>
    </svg>
  </section>
</template>

<style scoped>
.trend {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 10px;
}
header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.titles {
  display: flex;
  align-items: baseline;
  gap: 8px;
}
.titles h3 {
  font-size: calc(13px * var(--fs-scale, 1));
}
.titles .muted {
  font-size: calc(11px * var(--fs-scale, 1));
}
.legend {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  background: var(--bg-hover);
  border-radius: 7px;
}
.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-secondary);
  padding: 3px 8px;
  border-radius: 5px;
}
.legend-item.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
}
.chart {
  width: 100%;
  height: 220px;
  overflow: visible;
}
.grid line {
  stroke: var(--border);
  stroke-width: 1;
}
.axis text {
  fill: var(--text-muted);
  font-size: calc(10px * var(--fs-scale, 1));
}
.area {
  fill: currentColor;
  opacity: 0.14;
}
.line {
  fill: none;
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
}
.points circle {
  stroke: var(--bg-elevated);
  stroke-width: 1;
}
</style>