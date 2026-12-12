<script setup lang="ts">
// 四象限页面：模式切换、规则说明、2x2 网格与跨象限拖拽。
import { computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../components/common/AppIcon.vue";
import QuadrantGrid from "../components/quadrant/QuadrantGrid.vue";
import { useQuadrant } from "../components/quadrant/useQuadrant";
import type { QuadrantKey } from "../components/quadrant/useQuadrant";

const { t } = useI18n();
const {
  mode,
  loading,
  error,
  groups,
  counts,
  total,
  load,
  setMode,
  moveTask,
  toggleTask,
  openTask,
} = useQuadrant();

const titles = computed<Record<QuadrantKey, string>>(() => ({
  1: t("quadrant.q1"),
  2: t("quadrant.q2"),
  3: t("quadrant.q3"),
  4: t("quadrant.q4"),
}));

const modeHint = computed(() =>
  mode.value === "auto" ? t("quadrant.autoHint") : t("quadrant.customHint"),
);

function onDrop(quadrant: QuadrantKey, id: string) {
  void moveTask(id, quadrant);
}

onMounted(() => void load());
</script>

<template>
  <div class="quadrant-view">
    <header class="head">
      <div class="row head-row">
        <div class="segmented" role="group" :aria-label="t('quadrant.rule')">
          <button
            type="button"
            :class="{ active: mode === 'auto' }"
            :aria-pressed="mode === 'auto'"
            @click="setMode('auto')"
          >
            {{ t("quadrant.modeAuto") }}
          </button>
          <button
            type="button"
            :class="{ active: mode === 'custom' }"
            :aria-pressed="mode === 'custom'"
            @click="setMode('custom')"
          >
            {{ t("quadrant.modeCustom") }}
          </button>
        </div>
        <span class="total muted">{{ t("quadrant.count", { n: total }) }}</span>
        <span v-if="loading" class="total muted">{{ t("common.loading") }}</span>
      </div>
      <p class="hint">
        <AppIcon name="info" :size="14" />
        <span>{{ t("quadrant.ruleHint") }}</span>
        <span class="mode-hint">{{ modeHint }}</span>
      </p>
    </header>

    <div v-if="error" class="error-bar">
      <span class="error-text text-truncate">{{ t("quadrant.loadFailed") }}：{{ error }}</span>
      <button class="retry" type="button" @click="load">{{ t("quadrant.retry") }}</button>
    </div>

    <QuadrantGrid
      :groups="groups"
      :counts="counts"
      :titles="titles"
      :draggable="mode === 'custom'"
      @open="openTask"
      @toggle="toggleTask"
      @drop="onDrop"
    />
  </div>
</template>

<style scoped>
.quadrant-view {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.head {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.head-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.segmented {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border-radius: 7px;
  background: var(--bg-hover);
}
.segmented button {
  height: 26px;
  padding: 0 10px;
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.segmented button.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.total {
  font-size: calc(12px * var(--fs-scale, 1));
}
.hint {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  margin: 0;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.5;
  color: var(--text-muted);
}
.hint svg {
  flex: none;
  margin-top: 2px;
}
.mode-hint {
  color: var(--text-secondary);
}
.error-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--danger) 10%, transparent);
  color: var(--danger);
  font-size: calc(12px * var(--fs-scale, 1));
}
.error-text {
  flex: 1;
  min-width: 0;
}
.retry {
  flex: none;
  padding: 2px 8px;
  border: 1px solid color-mix(in srgb, var(--danger) 45%, transparent);
  color: var(--danger);
  font-size: calc(12px * var(--fs-scale, 1));
}
@media (max-width: 900px) {
  .head {
    padding: 8px;
    gap: 4px;
  }
  .hint {
    font-size: calc(11px * var(--fs-scale, 1));
  }
}
</style>