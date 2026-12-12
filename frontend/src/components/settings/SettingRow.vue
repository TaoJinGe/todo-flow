<script setup lang="ts">
// 设置行：左侧标签 + 说明（可按设置键自动取文案），右侧放控件。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettingsStore } from "../../stores/settings";
import { restartForKey } from "./catalog";
import { useSettingText } from "./useSettingControls";

const props = defineProps<{
  settingKey?: string;
  label?: string;
  description?: string;
  stacked?: boolean;
}>();

const settings = useSettingsStore();
const { t } = useI18n();
const { labels, descriptions } = useSettingText();

const text = computed(() => {
  if (props.label) return props.label;
  if (!props.settingKey) return "";
  return labels.value[props.settingKey] || props.settingKey;
});

const hint = computed(() => {
  if (props.description !== undefined) return props.description;
  if (!props.settingKey) return "";
  return descriptions.value[props.settingKey] || "";
});

const restart = computed(() => (props.settingKey ? restartForKey(settings.schema, props.settingKey) : false));
</script>

<template>
  <div class="setting-row" :class="{ stacked }">
    <div class="meta">
      <div class="label-line">
        <span class="label">{{ text }}</span>
        <span v-if="restart" class="restart-badge" :title="t('settings.restartNowHint')">
          {{ t("settings.restartBadge") }}
        </span>
      </div>
      <p v-if="hint" class="hint">{{ hint }}</p>
    </div>
    <div class="control">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.setting-row {
  display: flex;
  align-items: center;
  gap: 16px;
  min-height: 44px;
  padding: 7px 0;
  border-bottom: 1px solid var(--border);
}
.setting-row:last-child {
  border-bottom: none;
}
.setting-row.stacked {
  align-items: flex-start;
  flex-direction: column;
  gap: 8px;
}
.meta {
  flex: 1;
  min-width: 0;
}
.label-line {
  display: flex;
  align-items: center;
  gap: 8px;
}
.label {
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text);
}
.hint {
  margin: 2px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.5;
  color: var(--text-muted);
}
.restart-badge {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--warning);
  border: 1px solid color-mix(in srgb, var(--warning) 40%, transparent);
  border-radius: 999px;
  padding: 0 7px;
  line-height: 17px;
  white-space: nowrap;
}
.control {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: none;
}
</style>