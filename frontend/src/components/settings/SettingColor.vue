<script setup lang="ts">
// 颜色选择：取色器 + 十六进制输入，仅接受 #RRGGBB。
import { computed, ref, watch } from "vue";
import { useSettingsStore } from "../../stores/settings";
import { useSaver } from "./useSettingControls";

const props = defineProps<{ settingKey: string; disabled?: boolean }>();

const settings = useSettingsStore();
const { save } = useSaver();

const stored = computed(() => settings.values[props.settingKey] ?? "");
const normalized = computed(() => (/^#[0-9a-fA-F]{6}$/.test(stored.value) ? stored.value : "#3b82f6"));
const hex = ref(normalized.value);
watch(normalized, (value) => {
  hex.value = value;
});

async function saveColor(value: string): Promise<boolean> {
  const ok = await save(props.settingKey, value);
  if (!ok) hex.value = normalized.value;
  return ok;
}

async function onPick(event: Event) {
  const el = event.target as HTMLInputElement;
  const value = el.value;
  if (!/^#[0-9a-fA-F]{6}$/.test(value) || value === normalized.value) return;
  await saveColor(value);
}

async function onHex() {
  const value = hex.value.trim().toLowerCase();
  if (value === normalized.value.toLowerCase()) {
    hex.value = normalized.value;
    return;
  }
  if (!/^#[0-9a-fA-F]{6}$/.test(value)) {
    hex.value = normalized.value;
    return;
  }
  await saveColor(value);
}
</script>

<template>
  <div class="color">
    <input
      class="swatch"
      type="color"
      :value="normalized"
      :disabled="disabled"
      :aria-label="settingKey"
      @change="onPick"
    />
    <input
      v-model="hex"
      class="hex"
      type="text"
      spellcheck="false"
      autocomplete="off"
      :disabled="disabled"
      maxlength="7"
      @change="onHex"
      @keydown.enter.prevent="onHex"
    />
  </div>
</template>

<style scoped>
.color {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.swatch {
  width: 34px;
  height: 28px;
  padding: 2px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-input);
  cursor: pointer;
}
.hex {
  width: 82px;
  height: 30px;
  padding: 4px 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: calc(12px * var(--fs-scale, 1));
  text-transform: lowercase;
}
</style>