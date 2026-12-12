<script setup lang="ts">
// 专注视图：组合计时器、任务关联与今日记录持久化。
import { onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { platform, isDesktop } from "../platform";
import { errorText, useSettingsStore } from "../stores/settings";
import { useUiStore } from "../stores/ui";
import { useFocusTimer, type FocusSessionResult } from "../components/focus/useFocusTimer";
import { useFocusSessions } from "../components/focus/useFocusSessions";
import FocusTimer from "../components/focus/FocusTimer.vue";
import FocusTaskPicker from "../components/focus/FocusTaskPicker.vue";
import FocusHistory from "../components/focus/FocusHistory.vue";
import AppIcon from "../components/common/AppIcon.vue";

const { t } = useI18n();
const ui = useUiStore();
const settings = useSettingsStore();
const selectedTaskId = ref("");

const {
  sessions,
  taskTitles,
  loading,
  error,
  todayMinutes,
  timeFormat,
  loadSessions,
  toSession,
} = useFocusSessions(selectedTaskId);

const {
  mode,
  phase,
  running,
  plannedMinutes,
  round,
  progress,
  displayTime,
  hasActivity,
  setMode,
  start,
  pause,
  stop,
  complete,
  reset,
} = useFocusTimer({ onFinished });

function playChime() {
  try {
    const audioWindow = window as unknown as {
      AudioContext?: typeof AudioContext;
      webkitAudioContext?: typeof AudioContext;
    };
    const Ctor = audioWindow.AudioContext ?? audioWindow.webkitAudioContext;
    if (!Ctor) return;
    const context = new Ctor();
    const oscillator = context.createOscillator();
    const gain = context.createGain();
    oscillator.type = "sine";
    oscillator.frequency.value = 880;
    gain.gain.setValueAtTime(0.0001, context.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.16, context.currentTime + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, context.currentTime + 0.6);
    oscillator.connect(gain);
    gain.connect(context.destination);
    oscillator.start();
    oscillator.stop(context.currentTime + 0.65);
    oscillator.onended = () => void context.close();
  } catch {
    // 音频不可用时静默跳过，不影响计时。
  }
}

async function onFinished(result: FocusSessionResult) {
  if (result.phase !== "focus") {
    if (result.completed) {
      ui.toast(t("focus.breakDone"), "success");
      if (settings.bool("focus.sound")) playChime();
      if (isDesktop && settings.bool("notifications.focusEnd")) {
        void platform.desktop.notify(t("focus.title"), t("focus.breakDone"));
      }
    }
    return;
  }
  if (result.actualSeconds >= 1) {
    try {
      await platform.focus.save(toSession(result));
      ui.toast(result.completed ? t("focus.sessionDone") : t("toast.focusSaved"), "success");
      if (result.completed && settings.bool("focus.sound")) playChime();
      if (isDesktop && result.completed && settings.bool("notifications.focusEnd")) {
        void platform.desktop.notify(t("focus.title"), t("focus.sessionDone"));
      }
    } catch (err) {
      ui.toast(t("errors.generic", { message: errorText(err) }), "error");
    }
  }
  await loadSessions();
}

async function removeSession(id: string) {
  const confirmed = await ui.askConfirm({
    title: t("focus.deleteRecord"),
    message: t("focus.deleteConfirm"),
    confirmText: t("common.delete"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!confirmed) return;
  try {
    await platform.focus.remove(id);
    ui.toast(t("toast.focusDeleted"), "success");
    await loadSessions();
  } catch (err) {
    ui.toast(t("errors.generic", { message: errorText(err) }), "error");
  }
}

onMounted(loadSessions);

// 把计时状态广播给专注悬浮窗（同一应用的另一个窗口）。
function broadcast() {
  void platform.events.emit("focus:state", {
    time: displayTime.value,
    phase: phase.value,
    running: running.value,
    mode: mode.value,
    progress: progress.value,
  });
}

watch([displayTime, phase, running, mode, progress], broadcast);

function handleStart() {
  start();
  if (isDesktop && settings.bool("focus.floatingWindow")) {
    void platform.desktop.openFocusFloating();
  }
  broadcast();
}

watch(
  () => settings.bool("focus.floatingWindow"),
  (enabled) => {
    if (!isDesktop) return;
    if (!enabled) void platform.desktop.closeFocusFloating();
    else if (running.value) void platform.desktop.openFocusFloating();
  },
);
</script>

<template>
  <div class="focus-view">
    <div class="main-col scroll">
      <FocusTimer
        :mode="mode"
        :phase="phase"
        :running="running"
        :display="displayTime"
        :progress="progress"
        :round="round"
        :planned-minutes="plannedMinutes"
        :has-activity="hasActivity"
        @update:mode="setMode"
        @start="handleStart"
        @pause="pause"
        @stop="stop"
        @complete="complete"
        @reset="reset"
      />

      <FocusTaskPicker v-model="selectedTaskId" />

      <div class="summary">
        <span class="today">
          <AppIcon name="focus" :size="15" />
          {{ t("focus.todayMinutes", { n: todayMinutes }) }}
        </span>
        <span class="muted">{{ t("focus.settingsHint") }}</span>
      </div>

      <p v-if="error" class="error">
        {{ t("focus.loadFailed") }}：{{ error }}
        <button type="button" class="linkish" @click="loadSessions">{{ t("common.retry") }}</button>
      </p>
      <p v-else-if="loading" class="muted">{{ t("common.loading") }}</p>
    </div>

    <aside class="history-col">
      <FocusHistory
        :sessions="sessions"
        :titles="taskTitles"
        :time-format="timeFormat"
        @remove="removeSession"
      />
    </aside>
  </div>
</template>

<style scoped>
.focus-view {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(280px, 360px);
  gap: 16px;
  height: 100%;
  min-height: 0;
  padding: 16px;
}
.main-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  min-height: 0;
  padding-bottom: 8px;
}
.history-col {
  min-height: 0;
}
.summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 8px 14px;
  width: 100%;
  max-width: 520px;
  padding: 10px 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: calc(12px * var(--fs-scale, 1));
}
.today {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--text);
  font-weight: 500;
}
.summary .muted {
  font-size: calc(11px * var(--fs-scale, 1));
}
.error {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
@media (max-width: 960px) {
  .focus-view {
    grid-template-columns: minmax(0, 1fr);
    overflow: auto;
  }
  .history-col {
    min-height: 320px;
  }
}
</style>