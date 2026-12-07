<script setup lang="ts">
import TaskDetail from "./TaskDetail.vue";
</script>

<template>
  <aside class="panel">
    <TaskDetail />
  </aside>
</template>

<style scoped>
.panel {
  position: fixed;
  top: 64px;
  right: 24px;
  width: 440px;
  max-width: calc(100vw - 48px);
  max-height: calc(100vh - 88px);
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: var(--shadow-md);
  min-width: 0;
  overflow: hidden;
  z-index: 80;
}
@media (max-width: 720px) {
  .panel {
    top: 56px;
    right: 8px;
    left: 8px;
    width: auto;
    max-width: none;
    max-height: calc(100vh - 72px);
  }
}
</style>