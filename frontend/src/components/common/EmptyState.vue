<script setup lang="ts">
import AppIcon from "./AppIcon.vue";

withDefaults(defineProps<{ icon?: string; title: string; hint?: string }>(), {
  icon: "inbox",
  hint: "",
});
</script>

<template>
  <div class="empty">
    <div class="icon"><AppIcon :name="icon" :size="28" /></div>
    <p class="title">{{ title }}</p>
    <p v-if="hint" class="hint">{{ hint }}</p>
    <slot />
  </div>
</template>

<style scoped>
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 64px 24px;
  color: var(--text-muted);
  text-align: center;
}
.icon {
  width: 52px;
  height: 52px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-hover);
  margin-bottom: 6px;
}
.title {
  margin: 0;
  color: var(--text-secondary);
  font-size: calc(14px * var(--fs-scale, 1));
}
.hint {
  margin: 0;
  font-size: calc(12px * var(--fs-scale, 1));
  max-width: 360px;
  line-height: 1.5;
}
</style>