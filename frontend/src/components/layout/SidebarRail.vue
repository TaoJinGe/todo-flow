<script setup lang="ts">
// 最左侧图标栏：唯一主页（待办）+ 底部已完成/回收站/设置。
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import AppLogo from "../common/AppLogo.vue";

const route = useRoute();
const router = useRouter();
const { t } = useI18n();

// 最左侧图标栏：待办看板 + 各视图入口；底部为 已完成 / 回收站 / 设置。
const items = computed(() => [
  { path: "/", icon: "board", label: t("nav.todo") },
  { path: "/today", icon: "today", label: t("nav.today") },
  { path: "/inbox", icon: "inbox", label: t("nav.inbox") },
  { path: "/calendar", icon: "calendar", label: t("nav.calendar") },
  { path: "/quadrant", icon: "grid", label: t("nav.quadrant") },
  { path: "/focus", icon: "focus", label: t("nav.focus") },
  { path: "/habits", icon: "habit", label: t("nav.habits") },
  { path: "/stats", icon: "chart", label: t("nav.stats") },
]);
const bottom = computed(() => [
  { path: "/completed", icon: "check", label: t("nav.completed") },
  { path: "/trash", icon: "trash", label: t("nav.trash") },
  { path: "/settings/general", icon: "settings", label: t("nav.settings") },
]);

function isActive(path: string) {
  if (path === "/") return route.path === "/";
  return route.path === path || route.path.startsWith(`${path}/`);
}

function go(path: string) {
  router.push(path);
}
</script>

<template>
  <nav class="rail">
    <div class="brand" :title="t('nav.todo')" @click="go('/')">
      <AppLogo :size="30" />
    </div>
    <button
      v-for="item in items"
      :key="item.path"
      type="button"
      class="rail-item"
      :class="{ active: isActive(item.path) }"
      :title="item.label"
      :aria-label="item.label"
      @click="go(item.path)"
    >
      <AppIcon :name="item.icon" :size="19" />
    </button>
    <div class="spacer" />
    <button
      v-for="item in bottom"
      :key="item.path"
      type="button"
      class="rail-item"
      :class="{ active: isActive(item.path) }"
      :title="item.label"
      :aria-label="item.label"
      @click="go(item.path)"
    >
      <AppIcon :name="item.icon" :size="19" />
    </button>
  </nav>
</template>

<style scoped>
.rail {
  width: 50px;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 10px 0 12px;
  background: var(--bg-sidebar);
  border-right: 1px solid #f0f0f0;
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
</style>
