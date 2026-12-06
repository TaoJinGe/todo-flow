<script setup lang="ts">
import { computed } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useUiStore } from "../../stores/ui";
import { useSyncStore } from "../../stores/sync";
import { useSettingsStore } from "../../stores/settings";
import { useTasksStore } from "../../stores/tasks";
import SidebarNav from "./SidebarNav.vue";
import SidebarLists from "./SidebarLists.vue";
import AppIcon from "../common/AppIcon.vue";

const ui = useUiStore();
const sync = useSyncStore();
const settings = useSettingsStore();
const tasks = useTasksStore();
const router = useRouter();
const { t } = useI18n();

const finishedToday = computed(() => tasks.counts["completed"] ?? 0);

const syncLabel = computed(() => {
  if (!sync.status.enabled) return t("sync.localMode");
  return t(sync.stateLabel);
});
</script>

<template>
  <aside class="sidebar">
    <header class="brand">
      <div class="mark"><AppIcon name="check" :size="15" /></div>
      <div class="name">
        <strong>{{ t("app.name") }}</strong>
        <span>{{ t("app.tagline") }}</span>
      </div>
      <button type="button" class="collapse" :title="t('nav.collapseSidebar')" @click="ui.toggleSidebar()">
        <AppIcon name="chevronLeft" :size="16" />
      </button>
    </header>
    <div class="scroll body">
      <SidebarNav />
      <SidebarLists />
    </div>
    <footer class="footer">
      <button type="button" class="status" @click="router.push('/settings/sync')">
        <span class="dot" :class="sync.status.state" />
        <span class="text-truncate">{{ syncLabel }}</span>
        <span v-if="sync.status.pendingChanges > 0" class="pending">{{ sync.status.pendingChanges }}</span>
      </button>
      <div class="stats">
        <span>{{ t("stats.completedToday") }} {{ finishedToday }}</span>
        <button type="button" @click="router.push('/settings/about')">{{ t("about.title") }}</button>
      </div>
    </footer>
  </aside>
</template>

<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--bg-sidebar);
  border-right: 1px solid var(--border);
  min-width: 0;
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 12px 8px;
}
.mark {
  width: 26px;
  height: 26px;
  border-radius: 7px;
  background: var(--accent);
  color: var(--accent-contrast);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.name {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
}
.name strong {
  font-size: 14px;
  font-weight: 600;
}
.name span {
  font-size: 10px;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.collapse {
  color: var(--text-muted);
  padding: 4px;
}
.body {
  flex: 1;
  min-height: 0;
}
.footer {
  border-top: 1px solid var(--border);
  padding: 8px 10px 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.status {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: var(--text-secondary);
  text-align: left;
  padding: 4px 6px;
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--text-muted);
  flex: none;
}
.dot.idle {
  background: var(--success);
}
.dot.syncing {
  background: var(--accent);
}
.dot.error {
  background: var(--danger);
}
.dot.disabled {
  background: var(--text-muted);
}
.pending {
  margin-left: auto;
  font-size: 11px;
  color: var(--text-muted);
}
.stats {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  color: var(--text-muted);
  padding: 0 6px;
}
.stats button {
  font-size: 11px;
  color: var(--text-muted);
  padding: 0;
}
</style>