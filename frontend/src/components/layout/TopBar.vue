<script setup lang="ts">
// 顶部标题栏：无边框窗口下同时承担拖拽区与窗口按钮。
import { computed } from "vue";
import { isDesktop, platform } from "../../platform";
import AppIcon from "../common/AppIcon.vue";

defineProps<{ title: string }>();

// macOS 保留系统红绿灯，只有 Windows/Linux 需要自绘按钮。
const showControls = computed(() => isDesktop && !/Mac/i.test(navigator.platform || navigator.userAgent));

function minimise() {
  void platform.desktop.minimise();
}
function toggleMaximise() {
  void platform.desktop.toggleMaximise();
}
function close() {
  void platform.desktop.closeWindow();
}
</script>

<template>
  <header class="topbar" @dblclick="toggleMaximise">
    <h1 class="title">{{ title }}</h1>
    <div class="spacer" />
    <div v-if="showControls" class="win-controls">
      <button type="button" class="win-btn" title="最小化" @click="minimise">
        <AppIcon name="minus" :size="14" />
      </button>
      <button type="button" class="win-btn" title="最大化/还原" @click="toggleMaximise">
        <AppIcon name="square" :size="12" />
      </button>
      <button type="button" class="win-btn danger" title="关闭" @click="close">
        <AppIcon name="x" :size="14" />
      </button>
    </div>
  </header>
</template>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 6px 4px 14px;
  /* 与内容区同色、不画分隔线：避免出现「网页标题栏」那种框感 */
  background: transparent;
  min-height: 44px;
  /* 无边框窗口：整条标题栏可拖动 */
  --wails-draggable: drag;
  user-select: none;
}
.title {
  font-size: calc(18px * var(--fs-scale, 1));
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 320px;
  pointer-events: none;
}
.spacer {
  flex: 1;
}
.win-controls {
  display: flex;
  align-items: center;
  gap: 2px;
  --wails-draggable: no-drag;
}
.win-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 30px;
  border-radius: 6px;
  color: var(--text-muted);
}
.win-btn:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.win-btn.danger:hover {
  background: #e81123;
  color: #fff;
}
</style>
