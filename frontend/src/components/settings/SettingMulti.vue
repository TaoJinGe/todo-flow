<script setup lang="ts">
// 多选设置：值以 JSON 数组存储，可用于字符串或数字数组。
import { computed } from "vue";
import { useSettingsStore } from "../../stores/settings";
import type { MultiOption } from "./catalog";
import { parseArray, useSaver } from "./useSettingControls";

const props = defineProps<{
  settingKey: string;
  options: MultiOption[];
  numeric?: boolean;
  disabled?: boolean;
}>();

const settings = useSettingsStore();
const { save } = useSaver();

const selected = computed(() => new Set(parseArray(settings.values[props.settingKey] ?? "")));

async function toggle(value: string) {
  if (props.disabled) return;
  const next = new Set(selected.value);
  if (next.has(value)) next.delete(value);
  else next.add(value);
  const ordered = props.options.filter((item) => next.has(item.value)).map((item) => item.value);
  const payload = props.numeric ? ordered.map(Number) : ordered;
  await save(props.settingKey, JSON.stringify(payload));
}
</script>

<template>
  <div class="multi" role="group" :aria-label="settingKey">
    <button
      v-for="item in options"
      :key="item.value"
      type="button"
      class="chip"
      :class="{ on: selected.has(item.value), disabled }"
      role="checkbox"
      :aria-checked="selected.has(item.value)"
      :disabled="disabled"
      @click="toggle(item.value)"
    >
      <span class="box">{{ selected.has(item.value) ? "✓" : "" }}</span>
      {{ item.label }}
    </button>
  </div>
</template>

<style scoped>
.multi {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  justify-content: flex-end;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 10px;
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--text-secondary);
  background: var(--bg-input);
}
.chip:hover:not(:disabled) {
  border-color: var(--accent);
}
.chip.on {
  border-color: var(--accent);
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 12%, transparent);
}
.box {
  width: 12px;
  display: inline-block;
  text-align: center;
}
.chip.disabled {
  opacity: 0.55;
}
</style>