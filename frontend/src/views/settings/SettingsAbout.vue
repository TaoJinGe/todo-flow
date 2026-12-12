<script setup lang="ts">
// 关于：应用与构建信息、仓库链接、许可证、第三方依赖与更新记录入口。
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import type { InfoItem } from "../../components/settings/catalog";
import GroupHead from "../../components/settings/GroupHead.vue";
import InfoGrid from "../../components/settings/InfoGrid.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import { isDesktop, platform } from "../../platform";
import { errorText } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import type { AppInfo } from "../../types";

const REPOSITORY = "https://github.com/TaoJinGe/todo-flow";
const RELEASES = `${REPOSITORY}/releases`;
const ISSUES = `${REPOSITORY}/issues`;
const LICENSE = `${REPOSITORY}/blob/main/LICENSE`;

const { t } = useI18n();
const ui = useUiStore();

const info = ref<AppInfo | null>(null);
const error = ref("");

onMounted(async () => {
  if (!isDesktop) return;
  try {
    info.value = await platform.desktop.info();
  } catch (err) {
    error.value = t("errors.generic", { message: errorText(err) });
  }
});

const dependencies = [
  { name: "Wails", version: "v3.1.0" },
  { name: "Go", version: "1.26" },
  { name: "Vue", version: "3.5" },
  { name: "Pinia", version: "3.0" },
  { name: "Vue Router", version: "4.6" },
  { name: "Vue I18n", version: "11.4" },
  { name: "SQLite (modernc.org/sqlite)", version: "1.44.3" },
  { name: "Vite", version: "7.3" },
  { name: "TypeScript", version: "5.9" },
  { name: "Vitest", version: "3.2" },
];

const appItems = computed<InfoItem[]>(() => [
  { label: t("about.name"), value: info.value?.name || "Todo Flow" },
  { label: t("about.version"), value: info.value?.version ? `v${info.value.version}` : t("about.unknown") },
  { label: t("about.developer"), value: t("about.developerName") },
  { label: t("about.license"), value: t("about.licenseName") },
]);

const buildItems = computed<InfoItem[]>(() => [
  { label: t("about.platform"), value: info.value?.platform || t("about.unknown") },
  {
    label: t("about.databaseVersion"),
    value: info.value ? String(info.value.databaseVersion) : t("about.unknown"),
  },
  { label: t("about.dataDir"), value: info.value?.dataDir || t("about.unknown"), mono: true },
]);

async function open(url: string) {
  try {
    if (isDesktop) await platform.desktop.openUrl(url);
    else window.open(url, "_blank", "noopener");
  } catch (err) {
    ui.toast(t("errors.generic", { message: errorText(err) }), "error", 5200);
  }
}

function openUpdates() {
  ui.openSettings("update");
}
</script>

<template>
  <SectionShell section="about">
    <div class="hero">
      <div class="logo"><AppIcon name="check" :size="20" /></div>
      <div class="hero-text">
        <h3>Todo Flow</h3>
        <p>{{ t("about.description") }}</p>
        <p class="muted small">{{ t("about.builtWith") }}</p>
      </div>
    </div>
    <p v-if="error" class="error">{{ error }}</p>

    <GroupHead :title="t('about.applicationInfo')" />
    <InfoGrid :items="appItems" />

    <GroupHead v-if="isDesktop" :title="t('about.buildInfo')" />
    <InfoGrid v-if="isDesktop" :items="buildItems" />

    <GroupHead :title="t('about.thirdParty')" :hint="t('about.dependenciesHint')" />
    <ul class="deps">
      <li v-for="dep in dependencies" :key="dep.name">
        <span class="dep-name">{{ dep.name }}</span>
        <span class="dep-version">{{ dep.version }}</span>
      </li>
    </ul>

    <GroupHead :title="t('about.issues')" :hint="t('about.feedbackHint')" />
    <div class="links">
      <button type="button" class="btn-ghost act" @click="open(REPOSITORY)">
        <AppIcon name="link" :size="13" />
        {{ t("about.repository") }}
      </button>
      <button type="button" class="btn-ghost act" @click="open(RELEASES)">
        <AppIcon name="external" :size="13" />
        {{ t("about.releases") }}
      </button>
      <button type="button" class="btn-ghost act" @click="open(ISSUES)">
        <AppIcon name="alert" :size="13" />
        {{ t("about.issues") }}
      </button>
      <button type="button" class="btn-ghost act" @click="open(LICENSE)">
        <AppIcon name="info" :size="13" />
        {{ t("about.licenseName") }}
      </button>
      <button v-if="isDesktop" type="button" class="btn-ghost act accent" @click="openUpdates">
        <AppIcon name="download" :size="13" />
        {{ t("about.viewUpdates") }}
      </button>
    </div>
  </SectionShell>
</template>

<style scoped>
.hero {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg-elevated);
}
.logo {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: color-mix(in srgb, var(--accent) 14%, transparent);
  color: var(--accent);
  flex: none;
}
.hero-text h3 {
  font-size: calc(14px * var(--fs-scale, 1));
}
.hero-text p {
  margin: 3px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.5;
  color: var(--text-secondary);
}
.hero-text .small {
  font-size: calc(11.5px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.error {
  margin: 8px 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
.deps {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px 16px;
  margin: 2px 0 0;
}
.deps li {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  padding: 4px 0;
  border-bottom: 1px solid var(--border);
}
.dep-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dep-version {
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: calc(11px * var(--fs-scale, 1));
  flex: none;
}
.links {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding-top: 6px;
}
.act {
  height: 30px;
  padding: 0 12px;
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.act.accent {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 40%, transparent);
}
</style>
