<script setup lang="ts">
// 设置悬浮窗：可拖动、点外部或 ✕ 关闭（模仿滴答清单的设置窗口）
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import SettingsPanel from "./SettingsPanel.vue";
import { useUiStore } from "../../stores/ui";

const ui = useUiStore();
const { t } = useI18n();

const pos = ref({ x: 0, y: 0 });
const moved = ref(false);
let dragging = false;
let offset = { x: 0, y: 0 };

const style = computed(() => {
  if (!moved.value) return {};
  return { left: `${pos.value.x}px`, top: `${pos.value.y}px`, transform: "none" };
});

function onHeaderPointerDown(event: PointerEvent) {
  if (event.button !== 0) return;
  if ((event.target as HTMLElement).closest("button, .search, input")) return;
  const panel = (event.currentTarget as HTMLElement).closest<HTMLElement>(".settings-window");
  if (!panel) return;
  const rect = panel.getBoundingClientRect();
  // 首次拖动先把居中的位置固化成绝对坐标，避免跳一下
  if (!moved.value) {
    pos.value = { x: rect.left, y: rect.top };
    moved.value = true;
  }
  dragging = true;
  offset = { x: event.clientX - rect.left, y: event.clientY - rect.top };
  window.addEventListener("pointermove", onPointerMove);
  window.addEventListener("pointerup", onPointerUp, { once: true });
}

function onPointerMove(event: PointerEvent) {
  if (!dragging) return;
  const width = Math.min(980, window.innerWidth * 0.92);
  const height = Math.min(660, window.innerHeight * 0.86);
  pos.value = {
    x: Math.min(Math.max(event.clientX - offset.x, 8), window.innerWidth - width - 8),
    y: Math.min(Math.max(event.clientY - offset.y, 8), window.innerHeight - height - 8),
  };
}

function onPointerUp() {
  dragging = false;
  window.removeEventListener("pointermove", onPointerMove);
}

function onKey(event: KeyboardEvent) {
  if (event.key === "Escape") ui.closeSettings();
}

onMounted(() => document.addEventListener("keydown", onKey));
onBeforeUnmount(() => {
  document.removeEventListener("keydown", onKey);
  window.removeEventListener("pointermove", onPointerMove);
});
</script>

<template>
  <Teleport to="body">
    <div class="settings-backdrop" @pointerdown.self="ui.closeSettings()">
      <section class="settings-window" :style="style" @pointerdown.stop>
        <header class="bar" @pointerdown="onHeaderPointerDown">
          <span class="title">{{ t("nav.settings") }}</span>
          <button type="button" class="close" :title="t('common.close')" @click="ui.closeSettings()">
            <AppIcon name="x" :size="15" />
          </button>
        </header>
        <div class="content">
          <SettingsPanel />
        </div>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.settings-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(15, 18, 22, 0.18);
  display: flex;
  align-items: center;
  justify-content: center;
}
.settings-window {
  position: fixed;
  width: min(980px, 92vw);
  height: min(660px, 86vh);
  display: flex;
  flex-direction: column;
  border-radius: 12px;
  background: var(--bg);
  border: 1px solid var(--border);
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.24);
  overflow: hidden;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
}
.bar {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 10px 0 14px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
  cursor: grab;
  user-select: none;
}
.bar:active {
  cursor: grabbing;
}
.title {
  font-size: calc(13px * var(--fs-scale, 1));
  font-weight: 600;
  color: var(--text);
}
.close {
  margin-left: auto;
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--text-muted);
}
.close:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
</style>
