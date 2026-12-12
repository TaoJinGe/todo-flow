<script setup lang="ts">
// 快捷键录制：捕获组合键 → 平台校验 → 写入设置；失败保留原值并提示。
import { computed, onBeforeUnmount, ref } from "vue";
import { useI18n } from "vue-i18n";
import { isDesktop, platform } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import AppIcon from "../common/AppIcon.vue";
import { useSaver } from "./useSettingControls";

const props = defineProps<{ settingKey: string; disabled?: boolean }>();
const emit = defineEmits<{ saved: [] }>();

const { t } = useI18n();
const settings = useSettingsStore();
const { save } = useSaver();

const recording = ref(false);
const error = ref("");
const current = computed(() => settings.values[props.settingKey] ?? "");

const namedKeys: Record<string, string> = {
  Escape: "Escape",
  Enter: "Return",
  Tab: "Tab",
  Backspace: "Backspace",
  Delete: "Delete",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  Home: "Home",
  End: "End",
  PageUp: "Page Up",
  PageDown: "Page Down",
  Insert: "Insert",
  " ": "Space",
};

/** 把 KeyboardEvent.key 转为 Wails 可解析的键名。 */
function keyName(event: KeyboardEvent): string {
  if (namedKeys[event.key]) return namedKeys[event.key];
  if (/^F\d{1,2}$/.test(event.key)) return event.key;
  if (event.key === "+") return "Plus";
  if (event.key.length === 1) return event.key.toUpperCase();
  return "";
}

function stop() {
  recording.value = false;
  window.removeEventListener("keydown", onKeydown, true);
}

function start() {
  if (props.disabled) return;
  error.value = "";
  recording.value = true;
  window.addEventListener("keydown", onKeydown, true);
}

function toggleRecord() {
  if (recording.value) stop();
  else start();
}

async function apply(accel: string) {
  if (isDesktop) {
    try {
      await platform.desktop.validateShortcut(accel);
    } catch (err) {
      error.value = t("settings.shortcutValidateFailed", { message: errorText(err) });
      return;
    }
  }
  const ok = await save(props.settingKey, accel);
  if (!ok) return;
  error.value = "";
  emit("saved");
}

async function onKeydown(event: KeyboardEvent) {
  if (!recording.value) return;
  event.preventDefault();
  event.stopPropagation();
  if (event.repeat) return;
  if (event.key === "Escape") {
    stop();
    return;
  }
  const key = keyName(event);
  if (!key) return;
  const modifiers: string[] = [];
  if (event.ctrlKey) modifiers.push("Ctrl");
  if (event.altKey) modifiers.push("Alt");
  if (event.shiftKey) modifiers.push("Shift");
  if (modifiers.length === 0) {
    error.value = t("settings.status.invalid");
    return;
  }
  const accel = [...modifiers, key].join("+");
  stop();
  await apply(accel);
}

onBeforeUnmount(stop);
</script>

<template>
  <div class="recorder">
    <button
      class="accel"
      :class="{ recording, disabled }"
      type="button"
      :disabled="disabled"
      :title="t('settings.shortcutHint')"
      @click="toggleRecord"
    >
      <AppIcon name="edit" :size="13" />
      <kbd :class="{ empty: !current }">
        {{ recording ? t("settings.actions.recording") : current || t("settings.shortcutEmpty") }}
      </kbd>
    </button>
    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>

<style scoped>
.recorder {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 2px;
  max-width: 250px;
}
.accel {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 9px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-input);
  color: var(--text-secondary);
  max-width: 240px;
}
.accel:hover:not(:disabled) {
  border-color: var(--accent);
}
.accel.recording {
  border-color: var(--accent);
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 10%, transparent);
}
.accel.disabled {
  opacity: 0.55;
}
.accel kbd {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: calc(12px * var(--fs-scale, 1));
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.accel kbd.empty {
  font-family: inherit;
  color: var(--text-muted);
}
.error {
  margin: 0;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--danger);
  max-width: 240px;
  text-align: right;
  line-height: 1.4;
}
</style>