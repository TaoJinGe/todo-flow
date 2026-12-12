<script setup lang="ts">
// 数字输入：范围与步进限制，失焦或回车提交，失败回退原值。
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useSettingsStore } from "../../stores/settings";
import { useSaver } from "./useSettingControls";

const props = defineProps<{
  settingKey: string;
  min?: number;
  max?: number;
  step?: number;
  unitKey?: string;
  width?: string;
  disabled?: boolean;
}>();

const settings = useSettingsStore();
const { t } = useI18n();
const { save } = useSaver();

const stored = computed(() => settings.values[props.settingKey] ?? "");
const draft = ref(stored.value);
const saving = ref(false);
watch(stored, (value) => {
  draft.value = value;
});

function normalize(raw: number): number {
  let value = raw;
  if (props.min !== undefined) value = Math.max(props.min, value);
  if (props.max !== undefined) value = Math.min(props.max, value);
  if (props.step && props.step > 0) value = Math.round(value / props.step) * props.step;
  return Number(value.toFixed(4));
}

async function commit(event: Event) {
  if (saving.value) return;
  const el = event.target as HTMLInputElement;
  const parsed = Number(el.value);
  if (!Number.isFinite(parsed)) {
    draft.value = stored.value;
    el.value = stored.value;
    return;
  }
  const next = String(normalize(parsed));
  draft.value = next;
  if (next === stored.value) {
    el.value = next;
    return;
  }
  saving.value = true;
  try {
    const ok = await save(props.settingKey, next);
    if (!ok) {
      draft.value = stored.value;
      el.value = stored.value;
    }
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <div class="number">
    <input
      v-model="draft"
      type="number"
      class="input"
      :style="{ width: width ?? '84px' }"
      :min="min"
      :max="max"
      :step="step ?? 1"
      :disabled="disabled"
      :aria-label="settingKey"
      @change="commit"
      @blur="commit"
      @keydown.enter="($event.target as HTMLInputElement).blur()"
    />
    <span v-if="unitKey" class="unit">{{ t(unitKey) }}</span>
  </div>
</template>

<style scoped>
.number {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.input {
  height: 30px;
  padding: 4px 8px;
  font-size: calc(13px * var(--fs-scale, 1));
  text-align: right;
}
.unit {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
  white-space: nowrap;
}
</style>