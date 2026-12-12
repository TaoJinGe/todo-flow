<script setup lang="ts">
// 常规：语言、开机自启、单实例、后台常驻与默认打开位置。
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import type { SelectOption } from "../../components/settings/catalog";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingSelect from "../../components/settings/SettingSelect.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import { isDesktop, platform } from "../../platform";
import { useListsStore } from "../../stores/lists";
import { useSettingsStore } from "../../stores/settings";
import type { AppInfo } from "../../types";

const { t } = useI18n();
const settings = useSettingsStore();
const lists = useListsStore();

const info = ref<AppInfo | null>(null);
const infoError = ref("");

async function refreshInfo() {
  if (!isDesktop) return;
  try {
    info.value = await platform.desktop.info();
    infoError.value = "";
  } catch (err) {
    infoError.value = String(err);
  }
}

onMounted(async () => {
  if (!lists.lists.length) await lists.load();
  await refreshInfo();
});

watch(
  () => settings.values["general.startAtLogin"],
  () => {
    void refreshInfo();
  },
);

const listOptions = computed<SelectOption[]>(() =>
  lists.lists.filter((item) => item.kind === "list").map((item) => ({ value: item.id, label: item.name })),
);

const autostartLabel = computed(() => {
  if (!isDesktop) return t("settings.desktopOnly");
  if (infoError.value) return t("settings.autostartUnknown");
  if (!info.value) return t("common.loading");
  return info.value.autostart ? t("common.enabled") : t("common.disabled");
});
</script>

<template>
  <SectionShell section="general">
    <GroupHead :title="t('settings.groups.startup')" />
    <SettingRow setting-key="general.language">
      <SettingSelect setting-key="general.language" options-key="languages" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="general.startAtLogin">
      <SettingToggle setting-key="general.startAtLogin" />
    </SettingRow>
    <SettingRow v-if="isDesktop" :label="t('settings.autostartState')" :description="info?.autostartPath || infoError">
      <span class="state" :class="{ on: info?.autostart }">{{ autostartLabel }}</span>
      <button class="icon-btn" type="button" :title="t('settings.actions.refresh')" @click="refreshInfo">
        <AppIcon name="refresh" :size="14" />
      </button>
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="general.singleInstance">
      <SettingToggle setting-key="general.singleInstance" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="general.backgroundPersist">
      <SettingToggle setting-key="general.backgroundPersist" />
    </SettingRow>

    <GroupHead :title="t('settings.groups.defaults')" />
    <SettingRow setting-key="general.defaultPage">
      <SettingSelect setting-key="general.defaultPage" options-key="defaultPage" />
    </SettingRow>
    <SettingRow setting-key="general.defaultListId">
      <SettingSelect setting-key="general.defaultListId" :options="listOptions" />
    </SettingRow>
    <SettingRow setting-key="general.defaultView">
      <SettingSelect setting-key="general.defaultView" options-key="viewMode" />
    </SettingRow>
    <SettingRow setting-key="general.restoreLastLocation">
      <SettingToggle setting-key="general.restoreLastLocation" />
    </SettingRow>
    <SettingRow setting-key="general.restoreLastList">
      <SettingToggle setting-key="general.restoreLastList" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="general.checkUpdateOnStart">
      <SettingToggle setting-key="general.checkUpdateOnStart" />
    </SettingRow>
  </SectionShell>
</template>

<style scoped>
.state {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.state.on {
  color: var(--success);
}
.icon-btn {
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
</style>