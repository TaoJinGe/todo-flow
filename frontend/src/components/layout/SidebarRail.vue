<script setup lang="ts">
// 最左侧图标栏：唯一主页（待办）+ 底部已完成/回收站/设置。
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import RailIcon from "./RailIcon.vue";
import AppLogo from "../common/AppLogo.vue";
import { useUiStore } from "../../stores/ui";

const route = useRoute();
const router = useRouter();
const { t } = useI18n();
const ui = useUiStore();

// 最左侧图标栏：待办看板 + 其余视图入口；底部为 已完成 / 回收站 / 设置。
// 今日与收集箱页面已移除，看板里已按清单分列展示。
const items = computed(() => [
  { path: "/", icon: "todo", label: t("nav.todo") },
  { path: "/calendar", icon: "calendar", label: t("nav.calendar") },
  { path: "/quadrant", icon: "quadrant", label: t("nav.quadrant") },
  { path: "/focus", icon: "focus", label: t("nav.focus") },
  { path: "/habits", icon: "habits", label: t("nav.habits") },
  { path: "/stats", icon: "stats", label: t("nav.stats") },
]);
const bottom = computed(() => [
  { path: "/completed", icon: "completed", label: t("nav.completed") },
  { path: "/trash", icon: "trash", label: t("nav.trash") },
  { path: "__settings__", icon: "settings", label: t("nav.settings") },
]);

function isActive(path: string) {
  if (path === "__settings__") return ui.settingsOpen;
  if (path === "/") return route.path === "/";
  return route.path === path || route.path.startsWith(`${path}/`);
}

function go(path: string) {
  // 设置不再是独立页面：点图标直接弹悬浮窗
  if (path === "__settings__") {
    ui.openSettings();
    return;
  }
  router.push(path);
}

// 原生 title 提示要等约 1 秒才出现；这里自绘一个挂到 body 上的提示，悬停立即显示。
const tip = ref<{ text: string; top: number } | null>(null);

function showTip(event: MouseEvent | FocusEvent, text: string) {
  const el = event.currentTarget as HTMLElement | null;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  tip.value = { text, top: rect.top + rect.height / 2 };
}

function hideTip() {
  tip.value = null;
}
</script>

<template>
  <nav class="rail">
    <div class="brand" :aria-label="t('nav.todo')" @click="go('/')" @mouseenter="showTip($event, t('nav.todo'))" @mouseleave="hideTip">
      <AppLogo :size="30" />
    </div>
    <button
      v-for="item in items"
      :key="item.path"
      type="button"
      class="rail-item"
      :class="{ active: isActive(item.path) }"
      :aria-label="item.label"
      @click="go(item.path)"
      @mouseenter="showTip($event, item.label)"
      @mouseleave="hideTip"
      @focus="showTip($event, item.label)"
      @blur="hideTip"
    >
      <RailIcon :name="item.icon" :size="21" />
    </button>
    <div class="spacer" />
    <button
      v-for="item in bottom"
      :key="item.path"
      type="button"
      class="rail-item"
      :class="{ active: isActive(item.path) }"
      :aria-label="item.label"
      @click="go(item.path)"
      @mouseenter="showTip($event, item.label)"
      @mouseleave="hideTip"
      @focus="showTip($event, item.label)"
      @blur="hideTip"
    >
      <RailIcon :name="item.icon" :size="21" />
    </button>
  </nav>
  <Teleport to="body">
    <div v-if="tip" class="rail-tip" :style="{ top: `${tip.top}px` }">{{ tip.text }}</div>
  </Teleport>
</template>

<style scoped>
.rail {
  width: 50px;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 8px 0 12px;
  background: var(--bg-sidebar);
  z-index: 75;
}
.brand {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 8px;
  padding: 0;
  cursor: pointer;
}
.rail-item {
  position: relative;
  width: 36px;
  height: 34px;
  border-radius: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.rail-item:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.rail-item.active {
  color: var(--accent);
  background: var(--bg-active);
}
.rail-item.active::before {
  content: "";
  position: absolute;
  left: -10px;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 2px;
  background: var(--accent);
}
.spacer {
  flex: 1;
}
/* 悬停提示：挂到 body 上，避免被窗口布局裁切；不加过渡，立即出现 */
.rail-tip {
  position: fixed;
  left: 56px;
  transform: translateY(-50%);
  z-index: 320;
  padding: 4px 9px;
  border-radius: 6px;
  background: rgba(23, 26, 31, 0.94);
  color: #fff;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.4;
  white-space: nowrap;
  pointer-events: none;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.18);
}
</style>
