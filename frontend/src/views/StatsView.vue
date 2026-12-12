<script setup lang="ts">
// 统计视图：概览卡片与 30 天趋势，全部数值直接使用后端返回，不在前端重算口径。
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { platform } from "../platform";
import { errorText } from "../stores/settings";
import type { StatsOverview, TrendPoint } from "../types";
import { formatPercent } from "../utils/format";
import StatCard from "../components/stats/StatCard.vue";
import TrendChart from "../components/stats/TrendChart.vue";
import EmptyState from "../components/common/EmptyState.vue";
import AppIcon from "../components/common/AppIcon.vue";

interface StatCardModel {
  label: string;
  value: string;
  unit?: string;
  icon: string;
  tone: "accent" | "success" | "warning" | "danger" | "muted";
}

const { t } = useI18n();
const overview = ref<StatsOverview | null>(null);
const trend = ref<TrendPoint[]>([]);
const loading = ref(true);
const error = ref("");

const cards = computed<StatCardModel[]>(() => {
  const data = overview.value;
  if (!data) return [];
  return [
    { label: t("stats.completedToday"), value: String(data.completedToday), icon: "check", tone: "accent" },
    { label: t("stats.completedWeek"), value: String(data.completedThisWeek), icon: "calendar", tone: "accent" },
    { label: t("stats.completedMonth"), value: String(data.completedThisMonth), icon: "chart", tone: "accent" },
    { label: t("stats.completionRate"), value: formatPercent(data.completionRate), icon: "chartPie", tone: "success" },
    { label: t("stats.focusToday"), value: String(data.focusMinutesToday), unit: t("stats.minutes"), icon: "focus", tone: "warning" },
    { label: t("stats.focusWeek"), value: String(data.focusMinutesWeek), unit: t("stats.minutes"), icon: "focus", tone: "warning" },
    { label: t("stats.habitRate"), value: formatPercent(data.habitRate), icon: "habit", tone: "success" },
    { label: t("stats.streak"), value: String(data.streakDays), unit: t("common.days"), icon: "star", tone: "success" },
    { label: t("stats.active"), value: String(data.active), icon: "list", tone: "muted" },
    { label: t("stats.overdue"), value: String(data.overdue), icon: "alert", tone: "danger" },
  ];
});

const hasTrend = computed(() =>
  trend.value.some((point) => point.done > 0 || point.focus > 0 || point.habits > 0),
);

async function load() {
  loading.value = true;
  try {
    const [summary, points] = await Promise.all([
      platform.stats.overview(),
      platform.stats.trend(30),
    ]);
    overview.value = summary;
    trend.value = points;
    error.value = "";
  } catch (err) {
    error.value = errorText(err);
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="stats-view scroll">
    <header class="toolbar">
      <span class="muted">{{ t("stats.trend") }}</span>
      <button type="button" :disabled="loading" @click="load">
        <AppIcon name="refresh" :size="15" />
        {{ loading ? t("common.loading") : t("stats.refresh") }}
      </button>
    </header>

    <p v-if="error" class="error">
      {{ t("stats.loadFailed") }}：{{ error }}
      <button type="button" class="linkish" @click="load">{{ t("common.retry") }}</button>
    </p>

    <template v-if="overview">
      <div class="cards">
        <StatCard v-for="card in cards" :key="card.label" v-bind="card" />
      </div>
      <TrendChart v-if="hasTrend" :points="trend" />
      <EmptyState v-else icon="chart" :title="t('stats.noData')" :hint="t('stats.emptyHint')" />
    </template>

    <p v-else-if="loading" class="muted">{{ t("common.loading") }}</p>
  </div>
</template>

<style scoped>
.stats-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  min-height: 0;
  padding: 16px;
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: calc(12px * var(--fs-scale, 1));
}
.toolbar button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: calc(12px * var(--fs-scale, 1));
}
.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
  gap: 8px;
}
.error {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
</style>