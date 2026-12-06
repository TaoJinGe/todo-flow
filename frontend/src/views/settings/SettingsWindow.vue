<script setup lang="ts">
// 窗口行为：关闭、最小化、置顶、呼出激活与尺寸位置记忆。
import { useI18n } from "vue-i18n";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingSelect from "../../components/settings/SettingSelect.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";

const { t } = useI18n();
</script>

<template>
  <SectionShell section="window">
    <GroupHead :title="t('settings.groups.windowActions')" />
    <SettingRow setting-key="window.closeAction">
      <SettingSelect setting-key="window.closeAction" options-key="closeAction" />
    </SettingRow>
    <SettingRow setting-key="window.minimizeAction">
      <SettingSelect setting-key="window.minimizeAction" options-key="minimizeAction" />
    </SettingRow>

    <GroupHead :title="t('settings.groups.windowBehavior')" />
    <SettingRow setting-key="window.alwaysOnTop">
      <SettingToggle setting-key="window.alwaysOnTop" />
    </SettingRow>
    <SettingRow setting-key="window.activateOnShow">
      <SettingToggle setting-key="window.activateOnShow" />
    </SettingRow>
    <SettingRow setting-key="window.restoreLastState">
      <SettingToggle setting-key="window.restoreLastState" />
    </SettingRow>
    <SettingRow setting-key="window.rememberSize">
      <SettingToggle setting-key="window.rememberSize" />
    </SettingRow>
    <SettingRow setting-key="window.rememberPosition">
      <SettingToggle setting-key="window.rememberPosition" />
    </SettingRow>
    <SettingRow setting-key="window.showOnCurrentMonitor">
      <SettingToggle setting-key="window.showOnCurrentMonitor" />
    </SettingRow>
  </SectionShell>
</template>