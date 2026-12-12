<script setup lang="ts">
// 专注计时面板：只负责展示与转发操作，计时状态由 useFocusTimer 维护。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import type { FocusMode, FocusPhase } from "./useFocusTimer";

const props = defineProps<{
  mode: FocusMode;
  phase: FocusPhase;
  running: boolean;
  display: string;
  progress: number;
  round: number;
  plannedMinutes: number;
  hasActivity: boolean;
}>();
const emit = defineEmits<{
  start: [];
  pause: [];
  stop: [];
  complete: [];
  reset: [];
  "update:mode": [value: FocusMode];
}>();

const { t } = useI18n();
const CIRC = 2 * Math.PI * 88;

const isBreak = computed(() => props.phase !== "focus");
const phaseLabel = computed(() => {
  if (props.phase === "shortBreak") return t("focus.shortBreak");
  if (props.phase === "longBreak") return t("focus.longBreak");
  return t("focus.focusTime");
});
const subLabel = computed(() => {
  if (isBreak.value) return t("focus.breakHint", { n: props.plannedMinutes });
  if (props.plannedMinutes > 0) return t("focus.planned", { n: props.plannedMinutes });
  return t("focus.stopwatchHint");
});
const modeOptions = computed<Array<{ value: FocusMode; label: string; icon: string }>>(() => [
  { value: "pomodoro", label: t("focus.pomodoro"), icon: "focus" },
  { value: "stopwatch", label: t("focus.stopwatch"), icon: "clock" },
  { value: "countdown", label: t("focus.countdown"), icon: "clock" },
]);
</script>

<template>
  <section class="timer" :class="{ break: isBreak }">
    <div class="modes" role="tablist">
      <button
        v-for="option in modeOptions"
        :key="option.value"
        type="button"
        class="mode"
        :class="{ active: mode === option.value }"
        :disabled="hasActivity"
        :title="hasActivity ? t('focus.modeLocked') : option.label"
        @click="emit('update:mode', option.value)"
      >
        <AppIcon :name="option.icon" :size="14" />
        <span>{{ option.label }}</span>
      </button>
    </div>

    <div class="dial">
      <svg class="ring" viewBox="0 0 200 200" aria-hidden="true">
        <circle class="track" cx="100" cy="100" r="88" />
        <circle
          class="bar"
          cx="100"
          cy="100"
          r="88"
          :stroke-dasharray="CIRC"
          :stroke-dashoffset="CIRC * (1 - progress)"
        />
      </svg>
      <div class="center">
        <span class="phase">{{ phaseLabel }}</span>
        <strong class="time">{{ display }}</strong>
        <span class="sub">{{ subLabel }}</span>
        <span v-if="phase === 'focus'" class="round">{{ t("focus.round", { n: round }) }}</span>
      </div>
    </div>

    <div class="actions">
      <button type="button" class="btn-primary" @click="running ? emit('pause') : emit('start')">
        <AppIcon :name="running ? 'pause' : 'play'" :size="15" />
        {{ running ? t("focus.pause") : hasActivity ? t("focus.resume") : t("focus.start") }}
      </button>
      <button v-if="phase === 'focus' && hasActivity" type="button" @click="emit('complete')">
        <AppIcon name="check" :size="15" />
        {{ t("focus.completeSession") }}
      </button>
      <button v-if="hasActivity" type="button" @click="emit('stop')">
        <AppIcon name="stop" :size="15" />
        {{ t("focus.stop") }}
      </button>
      <button v-if="hasActivity" type="button" class="ghost" @click="emit('reset')">
        <AppIcon name="reset" :size="15" />
        {{ t("focus.reset") }}
      </button>
    </div>
  </section>
</template>

<style scoped>
.timer {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  width: 100%;
  max-width: 520px;
  padding: 16px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: var(--shadow-sm);
}
.modes {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  background: var(--bg-hover);
  border-radius: 8px;
}
.mode {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  padding: 5px 10px;
}
.mode.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.dial {
  position: relative;
  width: 216px;
  height: 216px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.ring {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
}
.ring circle {
  fill: none;
  stroke-width: 6;
}
.track {
  stroke: var(--border);
}
.bar {
  stroke: var(--accent);
  stroke-linecap: round;
  transition: stroke-dashoffset 0.4s linear;
}
.timer.break .bar {
  stroke: var(--success);
}
.center {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}
.phase {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.time {
  font-size: calc(40px * var(--fs-scale, 1));
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  letter-spacing: 0.5px;
}
.sub {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  max-width: 150px;
  text-align: center;
  line-height: 1.4;
}
.round {
  margin-top: 2px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-secondary);
  background: var(--bg-hover);
  border-radius: 10px;
  padding: 1px 8px;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}
.actions button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: calc(12px * var(--fs-scale, 1));
}
.actions .ghost {
  color: var(--text-muted);
}
</style>