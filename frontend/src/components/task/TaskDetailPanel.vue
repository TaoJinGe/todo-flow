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
  background: var(--bg-elevated);
  border-left: 1px solid var(--border);
  min-width: 0;
  height: 100%;
  overflow: hidden;
}
</style>