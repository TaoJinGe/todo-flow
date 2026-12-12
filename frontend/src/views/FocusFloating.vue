<script setup lang="ts">
// 专注悬浮窗：只显示计时状态，不持有业务计时逻辑。
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { platform, isDesktop } from "../platform";
import AppIcon from "../components/common/AppIcon.vue";

interface FocusState {
  time?: string;
  phase?: string;
  running?: boolean;
  mode?: string;
  progress?: number;
}

const { t } = useI18n();
const state = ref<FocusState>({ time: "00:00", phase: "focus", running: false, progress: 0 });
let dispose: (() => void) | undefined;

const phaseLabel = computed(() => {
  if (state.value.phase === "shortBreak") return t("focus.shortBreak");
  if (state.value.phase === "longBreak") return t("focus.longBreak");
  return t("focus.focusTime");
});

onMounted(() => {
  dispose = platform.events.on("focus:state", (data: FocusState) => {
    if (data) state.value = data;
  });
});

onBeforeUnmount(() => dispose?.());

function close() {
  if (isDesktop) void platform.desktop.closeFocusFloating();
}
</script>

<template>
  <div class="floating">
    <header>
      <span>{{ phaseLabel }}</span>
      <button type="button" @click="close"><AppIcon name="x" :size="13" /></button>
    </header>
    <strong>{{ state.time }}</strong>
    <div class="bar"><span :style="{ width: `${Math.round((state.progress ?? 0) * 100)}%` }" /></div>
    <small>{{ state.running ? t("focus.focusTime") : t("focus.pause") }}</small>
  </div>
</template>

<style scoped>
.floating {
  height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 12px 16px;
  background: var(--bg-elevated);
  color: var(--text);
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
header button {
  color: var(--text-muted);
  padding: 2px;
}
strong {
  font-size: calc(34px * var(--fs-scale, 1));
  font-variant-numeric: tabular-nums;
  text-align: center;
  letter-spacing: 0.02em;
}
.bar {
  height: 4px;
  background: var(--bg-hover);
  border-radius: 3px;
  overflow: hidden;
}
.bar span {
  display: block;
  height: 100%;
  background: var(--accent);
  transition: width 0.4s linear;
}
small {
  text-align: center;
  color: var(--text-muted);
  font-size: calc(11px * var(--fs-scale, 1));
}
</style>