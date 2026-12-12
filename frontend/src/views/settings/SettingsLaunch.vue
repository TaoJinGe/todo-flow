<script setup lang="ts">
// 启动方式：5 种窗口初始状态，与“开机自启”相互独立。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import SectionShell from "../../components/settings/SectionShell.vue";
import { useSettingText, useSaver } from "../../components/settings/useSettingControls";
import { useSettingsStore } from "../../stores/settings";

const { t, locale } = useI18n();
const settings = useSettingsStore();
const { labels, descriptions } = useSettingText();
const { save } = useSaver();

const modes = ["tray", "normal", "maximized", "minimized", "last"] as const;
const current = computed(() => settings.values["launch.mode"] || "normal");
const label = computed(() => {
  void locale.value;
  return labels.value["launch.mode"] || "launch.mode";
});
const desc = computed(() => {
  void locale.value;
  return descriptions.value["launch.mode"] || "";
});

async function choose(mode: string) {
  if (mode === current.value) return;
  await save("launch.mode", mode);
}
</script>

<template>
  <SectionShell section="launch">
    <div class="intro">
      <h3>{{ label }}</h3>
      <p>{{ desc }}</p>
    </div>
    <div class="modes" role="radiogroup" :aria-label="label">
      <button
        v-for="mode in modes"
        :key="mode"
        type="button"
        class="mode"
        :class="{ active: current === mode }"
        role="radio"
        :aria-checked="current === mode"
        @click="choose(mode)"
      >
        <span class="radio"><span v-if="current === mode" class="dot" /></span>
        <span class="text">{{ t(`settings.options.launchMode.${mode}`) }}</span>
      </button>
    </div>
    <p class="note">{{ t("settings.launchIndependentHint") }}</p>
  </SectionShell>
</template>

<style scoped>
.intro h3 {
  font-size: calc(13px * var(--fs-scale, 1));
  font-weight: 500;
}
.intro p {
  margin: 3px 0 12px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.modes {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}
.mode {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 42px;
  padding: 0 12px;
  border-radius: 0;
  border-bottom: 1px solid var(--border);
  color: var(--text-secondary);
  text-align: left;
}
.mode:last-child {
  border-bottom: none;
}
.mode.active {
  background: var(--bg-active);
  color: var(--text);
}
.radio {
  width: 15px;
  height: 15px;
  border-radius: 50%;
  border: 1.5px solid var(--border-strong);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.mode.active .radio {
  border-color: var(--accent);
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent);
}
.text {
  font-size: calc(13px * var(--fs-scale, 1));
}
.note {
  margin: 12px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
</style>