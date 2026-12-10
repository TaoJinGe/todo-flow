<script setup lang="ts">
defineProps<{ title: string }>();
</script>

<template>
  <header class="topbar">
    <h1 class="title">{{ title }}</h1>
  </header>
</template>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
  min-height: 48px;
}
.title {
  font-size: 18px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 320px;
}
</style>
