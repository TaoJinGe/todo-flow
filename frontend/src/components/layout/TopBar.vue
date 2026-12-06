<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useUiStore } from "../../stores/ui";
import { useTasksStore } from "../../stores/tasks";
import { useSyncStore } from "../../stores/sync";
import { platform, isDesktop } from "../../platform";
import AppIcon from "../common/AppIcon.vue";

defineProps<{ title: string }>();

const ui = useUiStore();
const tasks = useTasksStore();
const sync = useSyncStore();
const router = useRouter();
const { t } = useI18n();
const searchText = ref("");

function submitSearch() {
  const q = searchText.value.trim();
  if (!q) return;
  router.push({ path: "/search", query: { q } });
  searchText.value = "";
}

function addTask() {
  const listId = tasks.lastQuery.listId || "";
  ui.openQuickAdd(listId);
}

function syncNow() {
  sync.syncNow().then(
    () => ui.toast(t("toast.syncDone"), "success"),
    (err) => ui.toast(String(err), "error", 5000),
  );
}

function openSettings() {
  router.push("/settings/general");
}

function hideWindow() {
  if (isDesktop) platform.desktop.hideWindow();
}
</script>

<template>
  <header class="topbar">
    <button v-if="!ui.sidebarVisible" class="icon-btn" type="button" :title="t('nav.workspace')" @click="ui.toggleSidebar()">
      <AppIcon name="list" />
    </button>
    <h1 class="title">{{ title }}</h1>
    <div class="search">
      <AppIcon name="search" :size="15" />
      <input
        v-model="searchText"
        type="search"
        :placeholder="t('search.placeholder')"
        @keydown.enter.prevent="submitSearch"
      />
    </div>
    <div class="spacer" />
    <button class="icon-btn add" type="button" :title="t('task.new')" @click="addTask">
      <AppIcon name="plus" />
    </button>
    <button
      v-if="sync.status.enabled"
      class="icon-btn sync"
      :class="sync.status.state"
      type="button"
      :title="sync.status.lastError || t('sync.syncNow')"
      @click="syncNow"
    >
      <AppIcon :name="sync.status.state === 'error' ? 'alert' : 'refresh'" />
    </button>
    <button class="icon-btn" type="button" :title="t('nav.settings')" @click="openSettings">
      <AppIcon name="settings" />
    </button>
    <button v-if="isDesktop" class="icon-btn" type="button" :title="t('nav.hide')" @click="hideWindow">
      <AppIcon name="minus" />
    </button>
  </header>
</template>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
  min-height: 52px;
}
.title {
  font-size: 16px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 220px;
}
.search {
  display: flex;
  align-items: center;
  gap: 6px;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 7px;
  padding: 4px 8px;
  width: min(380px, 34vw);
  color: var(--text-muted);
}
.search input {
  border: none;
  background: transparent;
  flex: 1;
  padding: 2px 0;
  box-shadow: none;
}
.search input:focus {
  box-shadow: none;
}
.icon-btn {
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}
.icon-btn.add {
  background: var(--accent);
  color: var(--accent-contrast);
}
.icon-btn.add:hover {
  background: color-mix(in srgb, var(--accent) 85%, black);
}
.icon-btn.error {
  color: var(--danger);
}
.icon-btn.syncing {
  color: var(--accent);
}
</style>