<script setup lang="ts">
// 外观：主题、强调色、字体与缩放、密度、布局与看板显示。
import { useI18n } from "vue-i18n";
import CardFieldsEditor from "../../components/settings/CardFieldsEditor.vue";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingColor from "../../components/settings/SettingColor.vue";
import SettingNumber from "../../components/settings/SettingNumber.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingSelect from "../../components/settings/SettingSelect.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";

const { t } = useI18n();
</script>

<template>
  <SectionShell section="appearance">
    <GroupHead :title="t('settings.groups.display')" />
    <SettingRow setting-key="appearance.theme">
      <SettingSelect setting-key="appearance.theme" options-key="theme" />
    </SettingRow>
    <SettingRow setting-key="appearance.accent">
      <SettingColor setting-key="appearance.accent" />
    </SettingRow>
    <SettingRow setting-key="appearance.fontSize">
      <SettingNumber setting-key="appearance.fontSize" :min="12" :max="20" unit-key="settings.units.px" />
    </SettingRow>
    <SettingRow setting-key="appearance.zoom">
      <SettingNumber setting-key="appearance.zoom" :min="0.8" :max="1.5" :step="0.1" unit-key="settings.units.zoom" />
    </SettingRow>
    <SettingRow setting-key="appearance.density">
      <SettingSelect setting-key="appearance.density" options-key="density" />
    </SettingRow>

    <GroupHead :title="t('settings.groups.layout')" />
    <SettingRow setting-key="appearance.sidebarVisible">
      <SettingToggle setting-key="appearance.sidebarVisible" />
    </SettingRow>
    <SettingRow setting-key="appearance.detailVisible">
      <SettingToggle setting-key="appearance.detailVisible" />
    </SettingRow>
    <SettingRow setting-key="appearance.boardColumnWidth">
      <SettingNumber
        setting-key="appearance.boardColumnWidth"
        :min="220"
        :max="480"
        :step="10"
        unit-key="settings.units.px"
      />
    </SettingRow>
    <SettingRow setting-key="appearance.cardFields" stacked>
      <CardFieldsEditor />
    </SettingRow>
    <SettingRow setting-key="appearance.showTaskCounts">
      <SettingToggle setting-key="appearance.showTaskCounts" />
    </SettingRow>
    <SettingRow setting-key="appearance.showCompleted">
      <SettingToggle setting-key="appearance.showCompleted" />
    </SettingRow>
    <SettingRow setting-key="appearance.animations">
      <SettingToggle setting-key="appearance.animations" />
    </SettingRow>
  </SectionShell>
</template>