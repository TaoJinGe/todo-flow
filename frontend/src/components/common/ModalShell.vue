<script setup lang="ts">
// 通用弹层外壳：遮罩、ESC 关闭、焦点容器。
import { nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";

const props = withDefaults(defineProps<{ title?: string; width?: string; closeOnOverlay?: boolean }>(), {
  title: "",
  width: "560px",
  closeOnOverlay: true,
});
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
const modal = ref<HTMLElement | null>(null);
let previousFocus: HTMLElement | null = null;

function onKey(event: KeyboardEvent) {
  if (event.key === "Escape") {
    event.preventDefault();
    emit("close");
    return;
  }
  if (event.key !== "Tab") return;
  const focusable = Array.from(
    modal.value?.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ) ?? [],
  ).filter((element) => element.offsetParent !== null);
  if (focusable.length === 0) return;
  const first = focusable[0];
  const last = focusable[focusable.length - 1];
  const active = document.activeElement;
  if (!modal.value?.contains(active)) {
    event.preventDefault();
    first.focus();
    return;
  }
  if (event.shiftKey && active === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && active === last) {
    event.preventDefault();
    first.focus();
  }
}

onMounted(async () => {
  previousFocus = document.activeElement as HTMLElement | null;
  window.addEventListener("keydown", onKey);
  await nextTick();
  const first = modal.value?.querySelector<HTMLElement>("input, textarea, select, button");
  first?.focus();
});
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKey);
  previousFocus?.focus?.();
});

function overlayClick() {
  if (props.closeOnOverlay) emit("close");
}
</script>

<template>
  <Teleport to="body">
    <div class="overlay" @mousedown.self="overlayClick">
      <div ref="modal" class="modal" :style="{ width: `min(${width}, calc(100vw - 32px))` }" role="dialog" aria-modal="true" :aria-label="title || undefined">
        <header v-if="title || $slots.header" class="modal-header">
          <slot name="header">
            <h3>{{ title }}</h3>
          </slot>
          <button class="close" type="button" :aria-label="t('common.close')" @click="emit('close')">✕</button>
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
  font-size: calc(15px * var(--fs-scale, 1));
}
.close {
  color: var(--text-muted);
  font-size: calc(14px * var(--fs-scale, 1));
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