<script setup lang="ts">
// 通知与提醒：系统通知、提醒策略、免打扰与测试通知。
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingNumber from "../../components/settings/SettingNumber.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingSelect from "../../components/settings/SettingSelect.vue";
import SettingText from "../../components/settings/SettingText.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import { isDesktop, platform } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const settings = useSettingsStore();
const ui = useUiStore();

const testing = ref(false);

const soundOn = computed(() => settings.values["notifications.sound"] !== "false");
const digestOn = computed(() => settings.values["notifications.dailyDigest"] === "true");
const dndOn = computed(() => settings.values["notifications.dndEnabled"] === "true");

async function testNotification() {
  testing.value = true;
  try {
    await platform.desktop.testNotification();
    ui.toast(t("settings.notifyTestOk"), "success");
  } catch (err) {
    ui.toast(t("settings.notifyTestFailed", { message: errorText(err) }), "error", 6200);
  } finally {
    testing.value = false;
  }
}
</script>

<template>
  <SectionShell section="notifications">
    <GroupHead :title="t('settings.groups.notificationChannel')" />
    <SettingRow v-if="isDesktop" setting-key="notifications.enabled">
      <SettingToggle setting-key="notifications.enabled" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="notifications.sound">
      <SettingToggle setting-key="notifications.sound" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="notifications.soundName">
      <SettingSelect setting-key="notifications.soundName" options-key="soundName" :disabled="!soundOn" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="notifications.hideContent">
      <SettingToggle setting-key="notifications.hideContent" />
    </SettingRow>
    <SettingRow :label="t('settings.actions.testNotification')" :description="t('settings.notifyPermissionHint')">
      <button type="button" class="test-btn" :disabled="testing" @click="testNotification">
        {{ testing ? t("common.loading") : t("settings.actions.testNotification") }}
      </button>
    </SettingRow>

    <GroupHead :title="t('settings.groups.reminderPolicy')" />
    <SettingRow setting-key="notifications.defaultLeadMinutes">
      <SettingNumber
        setting-key="notifications.defaultLeadMinutes"
        :min="0"
        :max="10080"
        :step="5"
        unit-key="settings.units.minutes"
      />
    </SettingRow>
    <SettingRow setting-key="notifications.overdue">
      <SettingToggle setting-key="notifications.overdue" />
    </SettingRow>
    <SettingRow setting-key="notifications.dailyDigest">
      <SettingToggle setting-key="notifications.dailyDigest" />
    </SettingRow>
    <SettingRow setting-key="notifications.dailyDigestTime">
      <SettingText
        setting-key="notifications.dailyDigestTime"
        type="time"
        width="110px"
        :disabled="!digestOn"
      />
    </SettingRow>
    <SettingRow setting-key="notifications.habitReminder">
      <SettingToggle setting-key="notifications.habitReminder" />
    </SettingRow>
    <SettingRow v-if="isDesktop" setting-key="notifications.focusEnd">
      <SettingToggle setting-key="notifications.focusEnd" />
    </SettingRow>
    <SettingRow setting-key="notifications.repeatIntervalMinutes">
      <SettingNumber
        setting-key="notifications.repeatIntervalMinutes"
        :min="0"
        :max="240"
        :step="5"
        unit-key="settings.units.minutes"
      />
    </SettingRow>
    <SettingRow setting-key="notifications.snoozeMinutes">
      <SettingNumber
        setting-key="notifications.snoozeMinutes"
        :min="1"
        :max="120"
        :step="1"
        unit-key="settings.units.minutes"
      />
    </SettingRow>

    <GroupHead :title="t('settings.groups.dnd')" />
    <SettingRow setting-key="notifications.dndEnabled">
      <SettingToggle setting-key="notifications.dndEnabled" />
    </SettingRow>
    <SettingRow setting-key="notifications.dndStart">
      <SettingText setting-key="notifications.dndStart" type="time" width="110px" :disabled="!dndOn" />
    </SettingRow>
    <SettingRow setting-key="notifications.dndEnd">
      <SettingText setting-key="notifications.dndEnd" type="time" width="110px" :disabled="!dndOn" />
    </SettingRow>
  </SectionShell>
</template>

<style scoped>
.test-btn {
  height: 28px;
  padding: 0 12px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--accent);
  border: 1px solid color-mix(in srgb, var(--accent) 40%, transparent);
}
</style>