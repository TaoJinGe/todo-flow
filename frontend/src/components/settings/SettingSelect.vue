<script setup lang="ts">
// 下拉选择：选项可来自 i18n options 表，也可由页面传入动态列表。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettingsStore } from "../../stores/settings";
import type { SelectOption } from "./catalog";
import { useSaver } from "./useSettingControls";

const props = defineProps<{
  settingKey: string;
  optionsKey?: string;
  options?: SelectOption[];
  disabled?: boolean;
  width?: string;
}>();

const settings = useSettingsStore();
const { t, tm, locale } = useI18n();
const { save } = useSaver();

const current = computed(() => settings.values[props.settingKey] ?? "");

const items = computed<SelectOption[]>(() => {
  void locale.value;
  let list: SelectOption[] = [];
  if (props.options) {
    list = props.options;
  } else if (props.optionsKey) {
    const table = (tm(`settings.options.${props.optionsKey}`) ?? {}) as unknown as Record<string, string>;
    list = Object.keys(table).map((value) => ({ value, label: table[value] }));
  }
  if (current.value && !list.some((item) => item.value === current.value)) {
    return [{ value: current.value, label: current.value }, ...list];
  }
  return list;
});

function placeholder(): string {
  return t("common.none");
}

async function onChange(event: Event) {
  const el = event.target as HTMLSelectElement;
  const next = el.value;
  if (next === current.value) return;
  const ok = await save(props.settingKey, next);
  if (!ok) el.value = current.value;
}
</script>

<template>
  <select
    class="setting-select"
    :style="{ width }"
    :value="current"
    :disabled="disabled"
    :aria-label="settingKey"
    @change="onChange"
  >
    <option v-if="!current" value="" disabled>{{ placeholder() }}</option>
    <option v-for="item in items" :key="item.value" :value="item.value">{{ item.label }}</option>
  </select>
</template>

<style scoped>
.setting-select {
  min-width: 132px;
  max-width: 240px;
  height: 30px;
  padding: 4px 8px;
  font-size: calc(13px * var(--fs-scale, 1));
}
</style>