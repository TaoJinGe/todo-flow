<script setup lang="ts">
defineProps<{ done: boolean; title?: string }>();
const emit = defineEmits<{ toggle: [] }>();
</script>

<template>
  <button
    type="button"
    class="checkbox"
    :class="{ completed: done }"
    :title="title"
    :aria-pressed="done"
    @click.stop="emit('toggle')"
  >
    <svg v-if="done" width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
      <path d="m5 13 4 4 10-11" stroke-linecap="round" stroke-linejoin="round" />
    </svg>
  </button>
</template>