<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useUiStore } from "../../stores/ui";
import AppIcon from "../common/AppIcon.vue";
import AppLogo from "../common/AppLogo.vue";

const route = useRoute();
const router = useRouter();
const ui = useUiStore();
const { t } = useI18n();

const items = computed(() => [
  { path: "/today", icon: "today", label: t("nav.today") },
  { path: "/inbox", icon: "inbox", label: t("nav.inbox") },
  { path: "/calendar", icon: "calendar", label: t("nav.calendar") },
  { path: "/quadrant", icon: "grid", label: t("nav.quadrant") },
  { path: "/focus", icon: "focus", label: t("nav.focus") },
  { path: "/habits", icon: "habit", label: t("nav.habits") },
  { path: "/stats", icon: "chart", label: t("nav.stats") },
]);

function isActive(path: string) {
  return route.path === path || route.path.startsWith(`${path}/`);
}

function go(path: string) {
  router.push(path);
}
</script>

<template>
  <nav class="rail">
    <button type="button" class="brand" :title="t('nav.expandSidebar')" @click="ui.toggleSidebar()">
      <AppLogo :size="30" />
    </button>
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
    <button type="button" class="rail-item" :title="t('nav.settings')" @click="router.push('/settings/general')">
      <AppIcon name="settings" :size="19" />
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