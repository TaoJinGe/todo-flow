<script setup lang="ts">
// 设置中心：左侧分类导航、顶部设置搜索与 /settings/:section 路由。
import { computed, onMounted, watch } from "vue";
import type { Component } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import { SECTION_ICONS, SECTION_ORDER, isSection, type SectionKey } from "../../components/settings/catalog";
import { isDesktop } from "../../platform";
import SettingsSearch from "../../components/settings/SettingsSearch.vue";
import SettingsAbout from "./SettingsAbout.vue";
import SettingsAppearance from "./SettingsAppearance.vue";
import SettingsData from "./SettingsData.vue";
import SettingsDateTime from "./SettingsDateTime.vue";
import SettingsFocus from "./SettingsFocus.vue";
import SettingsGeneral from "./SettingsGeneral.vue";
import SettingsLaunch from "./SettingsLaunch.vue";
import SettingsNotifications from "./SettingsNotifications.vue";
import SettingsShortcuts from "./SettingsShortcuts.vue";
import SettingsSync from "./SettingsSync.vue";
import SettingsTasks from "./SettingsTasks.vue";
import SettingsUpdate from "./SettingsUpdate.vue";
import SettingsWindow from "./SettingsWindow.vue";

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

const route = useRoute();
const router = useRouter();
const { t } = useI18n();

const DESKTOP_ONLY: readonly SectionKey[] = ["launch", "window", "shortcuts", "data", "update"];

const section = computed<SectionKey>(() => {
  const raw = String(route.params.section ?? "");
  return isSection(raw) ? raw : "general";
});

/** Web 模式隐藏桌面专属分类（启动方式、窗口行为、快捷键、数据管理、软件更新）。 */
const visibleSections = computed(() =>
  SECTION_ORDER.filter((item) => isDesktop || !DESKTOP_ONLY.includes(item)),
);

const currentView = computed(() => VIEWS[section.value]);

function ensureAllowed() {
  const raw = String(route.params.section ?? "");
  if (!raw || !isSection(raw)) {
    router.replace("/settings/general");
    return;
  }
  if (!isDesktop && DESKTOP_ONLY.includes(raw)) router.replace("/settings/general");
}

watch(
  () => route.params.section,
  (raw) => {
    if (!raw || !isSection(String(raw))) router.replace("/settings/general");
    else if (!isDesktop && DESKTOP_ONLY.includes(String(raw) as SectionKey)) {
      router.replace("/settings/general");
    }
  },
  { immediate: true },
);

onMounted(() => {
  ensureAllowed();
});

function navigate(target: SectionKey) {
  if (section.value !== target) router.push(`/settings/${target}`);
}
</script>

<template>
  <div class="settings">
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
.settings {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.head {
  padding: 10px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
  z-index: 10;
}
.body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 206px minmax(0, 1fr);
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
  font-size: 13px;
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