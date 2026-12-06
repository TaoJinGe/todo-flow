<script setup lang="ts">
// 布尔开关：直接读写设置项，失败时保持原状态。
import { computed, ref } from "vue";
import { useSettingsStore } from "../../stores/settings";
import { useSaver } from "./useSettingControls";

const props = defineProps<{ settingKey: string; disabled?: boolean }>();

const settings = useSettingsStore();
const { save } = useSaver();
const busy = ref(false);

const checked = computed(() => settings.values[props.settingKey] === "true");
const disabledState = computed(() => Boolean(props.disabled) || busy.value);

async function toggle() {
  if (disabledState.value) return;
  busy.value = true;
  try {
    await save(props.settingKey, checked.value ? "false" : "true");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <button
    class="switch"
    :class="{ on: checked, disabled: disabledState }"
    type="button"
    role="switch"
    :aria-checked="checked"
    :aria-label="settingKey"
    :disabled="disabledState"
    @click="toggle"
  >
    <span class="knob" />
  </button>
</template>

<style scoped>
.switch {
  width: 38px;
  height: 22px;
  border-radius: 999px;
  border: 1px solid var(--border-strong);
  background: var(--bg-input);
  padding: 0;
  display: inline-flex;
  align-items: center;
  transition: background 0.15s ease, border-color 0.15s ease;
  flex: none;
}
.switch:hover:not(:disabled) {
  border-color: var(--accent);
}
.switch.on {
  background: var(--accent);
  border-color: var(--accent);
}
.switch.disabled {
  opacity: 0.55;
}
.knob {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--bg-elevated);
  box-shadow: var(--shadow-sm);
  transform: translateX(2px);
  transition: transform 0.15s ease;
}
.switch.on .knob {
  transform: translateX(18px);
}
</style>