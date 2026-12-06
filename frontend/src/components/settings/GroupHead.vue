<script setup lang="ts">
// 分类内的小节标题。
defineProps<{ title: string; hint?: string }>();
</script>

<template>
  <div class="group-head">
    <h3>{{ title }}</h3>
    <span v-if="hint" class="hint">{{ hint }}</span>
  </div>
</template>

<style scoped>
.group-head {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 18px 0 4px;
}
.group-head h3 {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  letter-spacing: 0.02em;
}
.hint {
  font-size: 11px;
  color: var(--text-muted);
}
</style>