<script setup lang="ts">
// 通用弹层外壳：遮罩、ESC 关闭、焦点容器。
import { onBeforeUnmount, onMounted } from "vue";

const props = withDefaults(defineProps<{ title?: string; width?: string; closeOnOverlay?: boolean }>(), {
  title: "",
  width: "560px",
  closeOnOverlay: true,
});
const emit = defineEmits<{ close: [] }>();

function onKey(event: KeyboardEvent) {
  if (event.key === "Escape") emit("close");
}

onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));

function overlayClick() {
  if (props.closeOnOverlay) emit("close");
}
</script>

<template>
  <Teleport to="body">
    <div class="overlay" @mousedown.self="overlayClick">
      <div class="modal" :style="{ width }" role="dialog" aria-modal="true">
        <header v-if="title || $slots.header" class="modal-header">
          <slot name="header">
            <h3>{{ title }}</h3>
          </slot>
          <button class="close" type="button" @click="emit('close')">✕</button>
        </header>
        <div class="modal-body scroll">
          <slot />
        </div>
        <footer v-if="$slots.footer" class="modal-footer">
          <slot name="footer" />
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.45);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 8vh 16px 16px;
  z-index: 1000;
}
.modal {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: var(--shadow-md);
  max-height: 82vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.modal-header {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.modal-header h3 {
  flex: 1;
  font-size: 15px;
}
.close {
  color: var(--text-muted);
  font-size: 14px;
}
.modal-body {
  padding: 16px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
}
</style>