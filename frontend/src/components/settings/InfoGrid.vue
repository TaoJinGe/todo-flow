<script setup lang="ts">
// 只读信息列表：标签与值成对展示，用于数据、同步与关于页面。
import type { InfoItem } from "./catalog";

defineProps<{ items: InfoItem[] }>();
</script>

<template>
  <dl class="info">
    <div v-for="(item, index) in items" :key="index" class="info-row">
      <dt>{{ item.label }}</dt>
      <dd :class="{ mono: item.mono }" :title="item.hint || item.value">{{ item.value || "—" }}</dd>
    </div>
  </dl>
</template>

<style scoped>
.info {
  margin: 0;
}
.info-row {
  display: flex;
  align-items: baseline;
  gap: 16px;
  padding: 7px 0;
  border-bottom: 1px solid var(--border);
}
.info-row:last-child {
  border-bottom: none;
}
dt {
  flex: none;
  width: 132px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
dd {
  margin: 0;
  flex: 1;
  min-width: 0;
  font-size: calc(12.5px * var(--fs-scale, 1));
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
dd.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: calc(12px * var(--fs-scale, 1));
}
</style>