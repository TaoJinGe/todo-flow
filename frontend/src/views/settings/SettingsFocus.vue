<script setup lang="ts">
// 专注：番茄钟、短 / 长休息、长休息周期、自动切换与悬浮窗。
import { useI18n } from "vue-i18n";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingNumber from "../../components/settings/SettingNumber.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import { isDesktop } from "../../platform";

const { t } = useI18n();
</script>

<template>
  <SectionShell section="focus">
    <GroupHead :title="t('settings.groups.focusDuration')" />
    <SettingRow setting-key="focus.pomodoroMinutes">
      <SettingNumber
        setting-key="focus.pomodoroMinutes"
        :min="5"
        :max="120"
        :step="1"
        unit-key="settings.units.minutes"
      />
    </SettingRow>
    <SettingRow setting-key="focus.shortBreakMinutes">
      <SettingNumber
        setting-key="focus.shortBreakMinutes"
        :min="1"
        :max="60"
        :step="1"
        unit-key="settings.units.minutes"
      />
    </SettingRow>
    <SettingRow setting-key="focus.longBreakMinutes">
      <SettingNumber
        setting-key="focus.longBreakMinutes"
        :min="1"
        :max="90"
        :step="1"
        unit-key="settings.units.minutes"
      />
    </SettingRow>
    <SettingRow setting-key="focus.longBreakEvery">
      <SettingNumber
        setting-key="focus.longBreakEvery"
        :min="1"
        :max="12"
        :step="1"
        unit-key="settings.units.times"
      />
    </SettingRow>
    <SettingRow setting-key="focus.autoNext">
      <SettingToggle setting-key="focus.autoNext" />
    </SettingRow>
    <SettingRow setting-key="focus.sound">
      <SettingToggle setting-key="focus.sound" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="focus.floatingWindow">
      <SettingToggle setting-key="focus.floatingWindow" />
    </SettingRow>
  </SectionShell>
</template>