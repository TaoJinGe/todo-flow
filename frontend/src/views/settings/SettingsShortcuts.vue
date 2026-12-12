<script setup lang="ts">
// 全局快捷键：启用开关、逐项录制、注册状态与单项 / 全部恢复默认。
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import ShortcutRecorder from "../../components/settings/ShortcutRecorder.vue";
import { useSettingText } from "../../components/settings/useSettingControls";
import { isDesktop, platform } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";

const ACTIONS = ["toggleMain", "quickAdd", "search", "settings"] as const;

const { t, locale } = useI18n();
const settings = useSettingsStore();
const ui = useUiStore();
const { labels } = useSettingText();

const registered = ref<Record<string, string>>({});
const loaded = ref(false);
const enabled = computed(() => settings.bool("shortcuts.enabled"));

async function refreshRegistered() {
  if (!isDesktop) {
    loaded.value = true;
    return;
  }
  try {
    registered.value = await platform.desktop.registeredShortcuts();
  } catch {
    registered.value = {};
  } finally {
    loaded.value = true;
  }
}

onMounted(refreshRegistered);

watch(enabled, () => {
  window.setTimeout(() => {
    void refreshRegistered();
  }, 150);
});

function accelFor(action: string): string {
  return settings.values[`shortcuts.global.${action}`] ?? "";
}

function isRegistered(action: string): boolean {
  const accel = accelFor(action);
  return Boolean(accel) && registered.value[action] === accel;
}

function statusText(action: string): string {
  if (!isDesktop) return "—";
  if (!loaded.value) return t("common.loading");
  if (!enabled.value) return t("common.disabled");
  return isRegistered(action) ? t("settings.status.registered") : t("settings.status.notRegistered");
}

const missing = computed<string[]>(() => {
  if (!enabled.value || !isDesktop || !loaded.value) return [];
  return ACTIONS.filter((action) => accelFor(action) && !isRegistered(action)).map((action) => {
    void locale.value;
    return labels.value[`shortcuts.global.${action}`] || action;
  });
});

async function resetOne(key: string) {
  try {
    await settings.reset([key]);
    await refreshRegistered();
    ui.toast(t("settings.resetDone"), "success");
  } catch (err) {
    ui.toast(t("settings.shortcutResetFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function disableOne(key: string) {
  try {
    await settings.set(key, "");
    await refreshRegistered();
    ui.toast(t("settings.actions.clear"), "success");
  } catch (err) {
    ui.toast(t("settings.shortcutResetFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function onSaved() {
  await refreshRegistered();
}
</script>

<template>
  <SectionShell section="shortcuts">
    <SettingRow setting-key="shortcuts.enabled">
      <SettingToggle setting-key="shortcuts.enabled" />
    </SettingRow>

    <div class="toolbar">
      <button type="button" class="btn-ghost act" @click="refreshRegistered">
        <AppIcon name="refresh" :size="13" />
        {{ t("settings.actions.refresh") }}
      </button>
    </div>

    <p v-if="!enabled" class="banner muted">{{ t("settings.shortcutDisabled") }}</p>
    <p v-else-if="missing.length" class="banner warn">
      {{ t("settings.shortcutMissing", { names: missing.join("、") }) }}
    </p>

    <div class="list">
      <SettingRow v-for="action in ACTIONS" :key="action" :setting-key="`shortcuts.global.${action}`">
        <span class="badge" :class="{ ok: isRegistered(action) && enabled }">{{ statusText(action) }}</span>
        <ShortcutRecorder
          :setting-key="`shortcuts.global.${action}`"
          :disabled="!enabled"
          @saved="onSaved"
        />
        <button
          type="button"
          class="icon-btn"
          :title="t('settings.actions.clear')"
          @click="disableOne(`shortcuts.global.${action}`)"
        >
          <AppIcon name="x" :size="14" />
        </button>
        <button
          type="button"
          class="icon-btn"
          :title="t('settings.actions.restoreItem')"
          @click="resetOne(`shortcuts.global.${action}`)"
        >
          <AppIcon name="reset" :size="14" />
        </button>
      </SettingRow>
    </div>
    <p class="hint">{{ t("settings.shortcutHint") }}</p>
  </SectionShell>
</template>

<style scoped>
.toolbar {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
  padding: 10px 0 2px;
}
.act {
  font-size: calc(12px * var(--fs-scale, 1));
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border);
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.banner {
  margin: 8px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 7px 10px;
  border-radius: 6px;
  line-height: 1.5;
}
.banner.warn {
  color: var(--warning);
  background: color-mix(in srgb, var(--warning) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--warning) 30%, transparent);
}
.banner.muted {
  color: var(--text-muted);
  background: var(--bg-hover);
}
.list {
  margin-top: 4px;
}
.badge {
  font-size: calc(10px * var(--fs-scale, 1));
  line-height: 16px;
  padding: 0 6px;
  border-radius: 999px;
  border: 1px solid var(--border);
  color: var(--text-muted);
  white-space: nowrap;
}
.badge.ok {
  color: var(--success);
  border-color: color-mix(in srgb, var(--success) 40%, transparent);
  background: color-mix(in srgb, var(--success) 10%, transparent);
}
.icon-btn {
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.hint {
  margin: 12px 0 0;
  font-size: calc(11.5px * var(--fs-scale, 1));
  color: var(--text-muted);
}
</style>