<script setup lang="ts">
// 设置内容面板：左侧分类导航 + 右侧分区内容（原 /settings 页面里抽出来的部分）
import { computed } from "vue";
import type { Component } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import { SECTION_ICONS, SECTION_ORDER, isSection, type SectionKey } from "../settings/catalog";
import { isDesktop } from "../../platform";
import SettingsSearch from "../settings/SettingsSearch.vue";
import { useUiStore } from "../../stores/ui";
import SettingsAbout from "../../views/settings/SettingsAbout.vue";
import SettingsAppearance from "../../views/settings/SettingsAppearance.vue";
import SettingsData from "../../views/settings/SettingsData.vue";
import SettingsDateTime from "../../views/settings/SettingsDateTime.vue";
import SettingsFocus from "../../views/settings/SettingsFocus.vue";
import SettingsGeneral from "../../views/settings/SettingsGeneral.vue";
import SettingsLaunch from "../../views/settings/SettingsLaunch.vue";
import SettingsNotifications from "../../views/settings/SettingsNotifications.vue";
import SettingsShortcuts from "../../views/settings/SettingsShortcuts.vue";
import SettingsSync from "../../views/settings/SettingsSync.vue";
import SettingsTasks from "../../views/settings/SettingsTasks.vue";
import SettingsUpdate from "../../views/settings/SettingsUpdate.vue";
import SettingsWindow from "../../views/settings/SettingsWindow.vue";

const VIEWS: Record<SectionKey, Component> = {
  general: SettingsGeneral,
  launch: SettingsLaunch,
  window: SettingsWindow,
  shortcuts: SettingsShortcuts,
  appearance: SettingsAppearance,
  tasks: SettingsTasks,
  datetime: SettingsDateTime,
  notifications: SettingsNotifications,
  focus: SettingsFocus,
  sync: SettingsSync,
  data: SettingsData,
  update: SettingsUpdate,
  about: SettingsAbout,
};

const DESKTOP_ONLY: readonly SectionKey[] = ["launch", "window", "shortcuts", "data", "update"];

const ui = useUiStore();
const { t } = useI18n();

const visibleSections = computed(() =>
  SECTION_ORDER.filter((item) => isDesktop || !DESKTOP_ONLY.includes(item)),
);

const section = computed<SectionKey>(() => {
  const raw = ui.settingsSection;
  if (!isSection(raw)) return "general";
  if (!isDesktop && DESKTOP_ONLY.includes(raw)) return "general";
  return raw;
});

const currentView = computed(() => VIEWS[section.value]);

function navigate(target: string) {
  if (!isSection(target)) return;
  ui.openSettings(target);
}
</script>

<template>
  <div class="panel">
    <header class="head">
      <SettingsSearch @navigate="navigate" />
    </header>
    <div class="body">
      <aside class="nav">
        <button
          v-for="item in visibleSections"
          :key="item"
          type="button"
          class="nav-item"
          :class="{ active: section === item }"
          @click="navigate(item)"
        >
          <AppIcon :name="SECTION_ICONS[item]" :size="15" />
          <span>{{ t(`settings.sections.${item}.title`) }}</span>
        </button>
      </aside>
      <div class="content scroll">
        <component :is="currentView" :key="section" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.panel {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.head {
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 186px minmax(0, 1fr);
}
.nav {
  border-right: 1px solid var(--border);
  background: var(--bg-sidebar);
  padding: 8px;
  overflow: auto;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 9px;
  border-radius: 6px;
  color: var(--text-secondary);
  font-size: calc(13px * var(--fs-scale, 1));
  text-align: left;
}
.nav-item:hover {
  background: var(--bg-hover);
}
.nav-item.active {
  background: var(--bg-active);
  color: var(--text);
  font-weight: 500;
}
.content {
  min-height: 0;
  overflow: auto;
}
</style>
