<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useUiStore } from "../../stores/ui";
import AppIcon from "../common/AppIcon.vue";

const route = useRoute();
const router = useRouter();
const tasks = useTasksStore();
const ui = useUiStore();
const { t } = useI18n();

interface NavItem {
  path: string;
  label: string;
  icon: string;
  countKey: string;
}

const primary = computed<NavItem[]>(() => [
  { path: "/today", label: t("nav.today"), icon: "today", countKey: "today" },
  { path: "/inbox", label: t("nav.inbox"), icon: "inbox", countKey: "inbox" },
  { path: "/tomorrow", label: t("nav.tomorrow"), icon: "calendar", countKey: "tomorrow" },
  { path: "/next7", label: t("nav.next7"), icon: "calendar", countKey: "next7" },
  { path: "/all", label: t("nav.all"), icon: "list", countKey: "all" },
  { path: "/completed", label: t("nav.completed"), icon: "check", countKey: "completed" },
  { path: "/trash", label: t("nav.trash"), icon: "trash", countKey: "trash" },
]);

const tools = computed(() => [
  { path: "/calendar", label: t("nav.calendar"), icon: "calendar" },
  { path: "/quadrant", label: t("nav.quadrant"), icon: "grid" },
  { path: "/focus", label: t("nav.focus"), icon: "focus" },
  { path: "/habits", label: t("nav.habits"), icon: "habit" },
  { path: "/stats", label: t("nav.stats"), icon: "chart" },
]);

const active = (path: string) => route.path === path;

function go(path: string) {
  router.push(path);
}

function countFor(item: NavItem): number {
  return tasks.counts[item.countKey] ?? 0;
}

function createTask() {
  ui.openQuickAdd(route.name === "list" ? String(route.params.id ?? "") : "");
}
</script>

<template>
  <nav class="nav">
    <button class="quick-add" type="button" @click="createTask">
      <AppIcon name="plus" :size="16" />
      <span>{{ t("task.new") }}</span>
      <kbd>N</kbd>
    </button>
    <button
      v-for="item in primary"
      :key="item.path"
      type="button"
      class="nav-item"
      :class="{ active: active(item.path) }"
      @click="go(item.path)"
    >
      <AppIcon :name="item.icon" :size="17" />
      <span class="label">{{ item.label }}</span>
      <span v-if="countFor(item) > 0" class="count">{{ countFor(item) }}</span>
    </button>
    <div class="section-label">{{ t("nav.workspace") }}</div>
    <button
      v-for="item in tools"
      :key="item.path"
      type="button"
      class="nav-item"
      :class="{ active: active(item.path) }"
      @click="go(item.path)"
    >
      <AppIcon :name="item.icon" :size="17" />
      <span class="label">{{ item.label }}</span>
    </button>
  </nav>
</template>

<style scoped>
.nav {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 6px 8px;
}
.quick-add {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  margin-bottom: 8px;
  border-radius: 7px;
  background: transparent;
  color: var(--accent);
  font-weight: 500;
}
.quick-add:hover {
  background: color-mix(in srgb, var(--accent) 86%, black);
}
.quick-add kbd {
  margin-left: auto;
  font-size: 11px;
  background: var(--bg-hover);
  border-radius: 4px;
  padding: 1px 5px;
  font-family: inherit;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 6px;
  color: var(--text-secondary);
  font-size: 13px;
  min-height: 36px;
  text-align: left;
}
.nav-item .label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.nav-item.active {
  background: var(--bg-active);
  color: var(--text);
  font-weight: 500;
}
.count {
  font-size: 11px;
  color: var(--text-muted);
  min-width: 18px;
  text-align: right;
}
.section-label {
  font-size: 11px;
  color: var(--text-muted);
  padding: 12px 10px 4px;
  letter-spacing: 0.04em;
}
</style>