<script setup lang="ts">
// 日期与时间：格式、周起始日、时区、农历节假日与工作时间。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingSelect from "../../components/settings/SettingSelect.vue";
import SettingText from "../../components/settings/SettingText.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import WorkdaysEditor from "../../components/settings/WorkdaysEditor.vue";
import { useSettingsStore } from "../../stores/settings";

const { t } = useI18n();
const settings = useSettingsStore();

const followSystem = computed(() => settings.values["datetime.followSystemTimezone"] !== "false");
</script>

<template>
  <SectionShell section="datetime">
    <GroupHead :title="t('settings.groups.dateFormat')" />
    <SettingRow setting-key="datetime.dateFormat">
      <SettingSelect setting-key="datetime.dateFormat" options-key="dateFormat" />
    </SettingRow>
    <SettingRow setting-key="datetime.timeFormat">
      <SettingSelect setting-key="datetime.timeFormat" options-key="timeFormat" />
    </SettingRow>
    <SettingRow setting-key="datetime.weekStart">
      <SettingSelect setting-key="datetime.weekStart" options-key="weekStart" />
    </SettingRow>

    <GroupHead :title="t('settings.groups.calendar')" />
    <SettingRow setting-key="datetime.followSystemTimezone">
      <SettingToggle setting-key="datetime.followSystemTimezone" />
    </SettingRow>
    <SettingRow setting-key="datetime.timezone">
      <SettingText
        setting-key="datetime.timezone"
        :placeholder="t('settings.timezonePlaceholder')"
        :disabled="followSystem"
        mono
      />
    </SettingRow>
    <SettingRow setting-key="datetime.showLunar">
      <SettingToggle setting-key="datetime.showLunar" />
    </SettingRow>
    <SettingRow setting-key="datetime.showHolidays">
      <SettingToggle setting-key="datetime.showHolidays" />
    </SettingRow>

    <GroupHead :title="t('settings.groups.workTime')" />
    <SettingRow setting-key="datetime.workdays" stacked>
      <WorkdaysEditor />
    </SettingRow>
    <SettingRow setting-key="datetime.workStart">
      <SettingText setting-key="datetime.workStart" type="time" width="110px" />
    </SettingRow>
    <SettingRow setting-key="datetime.workEnd">
      <SettingText setting-key="datetime.workEnd" type="time" width="110px" />
    </SettingRow>
    <p class="hint">{{ t("settings.timezoneHint") }}</p>
  </SectionShell>
</template>

<style scoped>
.hint {
  margin: 10px 0 0;
  font-size: calc(11.5px * var(--fs-scale, 1));
  color: var(--text-muted);
}
</style>