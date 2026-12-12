<script setup lang="ts">
// 统计概览卡片：单一指标展示，数值口径完全来自后端。
import AppIcon from "../common/AppIcon.vue";

withDefaults(
  defineProps<{
    label: string;
    value: string;
    unit?: string;
    icon?: string;
    tone?: "accent" | "success" | "warning" | "danger" | "muted";
  }>(),
  { unit: "", icon: "chart", tone: "accent" },
);
</script>

<template>
  <div class="card" :class="`tone-${tone}`">
    <span class="icon"><AppIcon :name="icon" :size="16" /></span>
    <div class="text">
      <span class="value">
        {{ value }}<span v-if="unit" class="unit">{{ unit }}</span>
      </span>
      <span class="label">{{ label }}</span>
    </div>
  </div>
</template>

<style scoped>
.card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  min-width: 0;
}
.tone-accent {
  --tone: var(--accent);
}
.tone-success {
  --tone: var(--success);
}
.tone-warning {
  --tone: var(--warning);
}
.tone-danger {
  --tone: var(--danger);
}
.tone-muted {
  --tone: var(--text-muted);
}
.icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  flex: none;
  border-radius: 8px;
  color: var(--tone);
  background: color-mix(in srgb, var(--tone) 14%, transparent);
}
.text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}
.value {
  font-size: calc(18px * var(--fs-scale, 1));
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.unit {
  margin-left: 2px;
  font-size: calc(11px * var(--fs-scale, 1));
  font-weight: 400;
  color: var(--text-muted);
}
.label {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>