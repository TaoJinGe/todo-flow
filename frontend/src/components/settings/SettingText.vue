<script setup lang="ts">
// 文本 / 时间输入：失焦或回车提交，失败回退原值。
import { computed, ref, watch } from "vue";
import { useSettingsStore } from "../../stores/settings";
import { useSaver } from "./useSettingControls";

const props = defineProps<{
  settingKey: string;
  type?: "text" | "time" | "url";
  placeholder?: string;
  width?: string;
  mono?: boolean;
  disabled?: boolean;
}>();

const settings = useSettingsStore();
const { save } = useSaver();

const stored = computed(() => settings.values[props.settingKey] ?? "");
const draft = ref(stored.value);
const saving = ref(false);
watch(stored, (value) => {
  draft.value = value;
});

async function commit() {
  if (saving.value) return;
  const next = draft.value.trim();
  if (next === stored.value) return;
  saving.value = true;
  try {
    const ok = await save(props.settingKey, next);
    if (!ok) draft.value = stored.value;
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <input
    v-model="draft"
    class="input"
    :class="{ mono }"
    :style="{ width: width ?? '180px' }"
    :type="type ?? 'text'"
    :placeholder="placeholder"
    :disabled="disabled"
    :aria-label="settingKey"
    spellcheck="false"
    autocomplete="off"
    @blur="commit"
    @change="type === 'time' && commit()"
    @keydown.enter.prevent="commit"
  />
</template>

<style scoped>
.input {
  height: 30px;
  padding: 4px 8px;
  font-size: calc(13px * var(--fs-scale, 1));
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: calc(12px * var(--fs-scale, 1));
}
</style>