<script setup lang="ts">
import { useUiStore, type Toast } from "../../stores/ui";
import AppIcon from "./AppIcon.vue";

const ui = useUiStore();

async function runAction(toast: Toast) {
  try {
    await toast.action?.run();
  } finally {
    ui.dismissToast(toast.id);
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="toasts" aria-live="polite">
      <TransitionGroup name="toast">
        <div v-for="toast in ui.toasts" :key="toast.id" class="toast" :class="toast.type">
          <AppIcon :name="toast.type === 'error' ? 'alert' : toast.type === 'success' ? 'check' : 'info'" :size="16" />
          <span>{{ toast.message }}</span>
          <button v-if="toast.action" type="button" class="action" @click="runAction(toast)">
            {{ toast.action.label }}
          </button>
          <button type="button" class="dismiss" @click="ui.dismissToast(toast.id)">✕</button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.toasts {
  position: fixed;
  right: 18px;
  bottom: 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  z-index: 2000;
  max-width: 380px;
}
.toast {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  box-shadow: var(--shadow-md);
  color: var(--text);
  font-size: calc(13px * var(--fs-scale, 1));
}
.toast.error {
  border-color: color-mix(in srgb, var(--danger) 45%, var(--border));
  color: var(--danger);
}
.toast.success {
  border-color: color-mix(in srgb, var(--success) 45%, var(--border));
}
.toast span {
  flex: 1;
}
.action {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--accent);
  border: 1px solid var(--border);
  padding: 2px 8px;
}
.dismiss {
  color: var(--text-muted);
  padding: 0 4px;
}
.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.18s ease, transform 0.18s ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(6px);
}
</style>