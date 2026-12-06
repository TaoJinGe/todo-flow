// 专注计时状态机：真实时间差计时（不依赖 tick 累加）、番茄轮次与休息切换。
// 只负责计时与阶段流转，不保存记录、不弹提示，避免与 UI/持久化耦合。
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useSettingsStore } from "../../stores/settings";
import { durationClock } from "../../utils/format";

export type FocusMode = "pomodoro" | "stopwatch" | "countdown";
export type FocusPhase = "focus" | "shortBreak" | "longBreak";

export interface FocusSessionResult {
  phase: FocusPhase;
  mode: FocusMode;
  plannedSeconds: number;
  actualSeconds: number;
  /** 首次开始的毫秒时间戳（阶段开始）。 */
  startedAt: number;
  /** 结束的毫秒时间戳。 */
  endedAt: number;
  completed: boolean;
  round: number;
}

export interface FocusTimerOptions {
  onFinished?: (result: FocusSessionResult) => void;
}

const FALLBACK = { pomodoro: 25, short: 5, long: 15, every: 4 };

export function useFocusTimer(options: FocusTimerOptions = {}) {
  const settings = useSettingsStore();
  const mode = ref<FocusMode>("pomodoro");
  const phase = ref<FocusPhase>("focus");
  const running = ref(false);
  const elapsedSec = ref(0);
  const plannedSec = ref(0);
  const rounds = ref(0);
  const startedAtMs = ref(0);

  // baseMs：已累计的暂停时长；anchorMs：本次运行起点。
  let baseMs = 0;
  let anchorMs = 0;
  let ticker: number | undefined;

  function settingMinutes(key: string, fallback: number): number {
    const value = settings.num(key);
    return value > 0 ? value : fallback;
  }

  const durations = computed(() => ({
    pomodoro: settingMinutes("focus.pomodoroMinutes", FALLBACK.pomodoro) * 60,
    shortBreak: settingMinutes("focus.shortBreakMinutes", FALLBACK.short) * 60,
    longBreak: settingMinutes("focus.longBreakMinutes", FALLBACK.long) * 60,
    every: Math.max(1, Math.round(settingMinutes("focus.longBreakEvery", FALLBACK.every))),
  }));
  const autoNext = computed(() => settings.values["focus.autoNext"] === "true");

  const isBreak = computed(() => phase.value !== "focus");
  const remainingSec = computed(() =>
    plannedSec.value > 0 ? Math.max(0, plannedSec.value - elapsedSec.value) : 0,
  );
  const plannedMinutes = computed(() => Math.round(plannedSec.value / 60));
  const progress = computed(() =>
    plannedSec.value > 0 ? Math.min(1, elapsedSec.value / plannedSec.value) : 0,
  );
  const displayTime = computed(() =>
    durationClock(plannedSec.value > 0 ? remainingSec.value : elapsedSec.value),
  );
  const round = computed(() => (phase.value === "focus" ? rounds.value + 1 : Math.max(1, rounds.value)));
  const hasActivity = computed(() => running.value || elapsedSec.value > 0);

  function durationFor(next: FocusPhase): number {
    if (next === "shortBreak") return durations.value.shortBreak;
    if (next === "longBreak") return durations.value.longBreak;
    return mode.value === "stopwatch" ? 0 : durations.value.pomodoro;
  }

  function stopTicker() {
    if (ticker !== undefined) {
      window.clearInterval(ticker);
      ticker = undefined;
    }
  }

  /** 当前阶段已进行的毫秒数：暂停累计 + 本次运行的真实时间差。 */
  function elapsedMs(): number {
    return Math.max(0, baseMs + (running.value ? Date.now() - anchorMs : 0));
  }

  function refresh() {
    elapsedSec.value = Math.floor(elapsedMs() / 1000);
  }

  function snapshot(completed: boolean): FocusSessionResult {
    const endedAt = Date.now();
    const actualSeconds = Math.floor(elapsedMs() / 1000);
    return {
      phase: phase.value,
      mode: mode.value,
      plannedSeconds: plannedSec.value,
      actualSeconds,
      startedAt: startedAtMs.value || endedAt - actualSeconds * 1000,
      endedAt,
      completed,
      round: round.value,
    };
  }

  function prepare(next: FocusPhase, autoStart: boolean) {
    stopTicker();
    running.value = false;
    baseMs = 0;
    anchorMs = 0;
    startedAtMs.value = 0;
    elapsedSec.value = 0;
    phase.value = next;
    plannedSec.value = durationFor(next);
    if (autoStart) start();
  }

  function reset() {
    prepare(phase.value, false);
  }

  function tick() {
    if (!running.value) return;
    refresh();
    if (plannedSec.value > 0 && elapsedSec.value >= plannedSec.value) {
      elapsedSec.value = plannedSec.value;
      endPhase(true);
    }
  }

  function startTicker() {
    stopTicker();
    ticker = window.setInterval(tick, 1000);
  }

  function start() {
    if (running.value) return;
    if (plannedSec.value <= 0 && phase.value !== "focus" && mode.value !== "stopwatch") {
      plannedSec.value = durationFor(phase.value);
    }
    running.value = true;
    anchorMs = Date.now();
    if (!startedAtMs.value) startedAtMs.value = anchorMs;
    startTicker();
    refresh();
  }

  function pause() {
    if (!running.value) return;
    baseMs += Date.now() - anchorMs;
    running.value = false;
    stopTicker();
    refresh();
  }

  function toggle() {
    if (running.value) pause();
    else start();
  }

  function finishClock() {
    if (running.value) baseMs += Date.now() - anchorMs;
    running.value = false;
    stopTicker();
    refresh();
  }

  /** 正常结束阶段：专注结束进入休息，休息结束回到专注。 */
  function endPhase(completed: boolean) {
    if (!hasActivity.value) return;
    const result = snapshot(completed);
    finishClock();
    if (result.phase === "focus") {
      if (result.mode === "pomodoro") {
        rounds.value += 1;
        const long = rounds.value % durations.value.every === 0;
        prepare(long ? "longBreak" : "shortBreak", autoNext.value);
      } else {
        prepare("focus", false);
      }
    } else {
      if (result.phase === "longBreak") rounds.value = 0;
      prepare("focus", autoNext.value);
    }
    options.onFinished?.(result);
  }

  /** 手动“结束”：专注阶段按未完成记录，休息阶段直接放弃；之后回到当前模式起始状态。 */
  function stop() {
    if (!hasActivity.value) return;
    const result = snapshot(false);
    finishClock();
    prepare("focus", false);
    options.onFinished?.(result);
  }

  /** 手动“完成并记录”：推进阶段，专注阶段标记为完成。 */
  function complete() {
    if (!hasActivity.value) return;
    endPhase(true);
  }

  function setMode(next: FocusMode) {
    if (running.value || elapsedSec.value > 0) return;
    mode.value = next;
    rounds.value = 0;
    prepare("focus", false);
  }

  /** 后台标签页同样使用真实时间差；回到前台立即补算是否到点。 */
  function onVisibility() {
    if (document.hidden) refresh();
    else tick();
  }

  document.addEventListener("visibilitychange", onVisibility);
  watch(
    () => [durations.value.pomodoro, durations.value.shortBreak, durations.value.longBreak],
    () => {
      if (!running.value && elapsedSec.value === 0) plannedSec.value = durationFor(phase.value);
    },
  );
  onBeforeUnmount(() => {
    document.removeEventListener("visibilitychange", onVisibility);
    stopTicker();
  });

  prepare("focus", false);

  return {
    mode,
    phase,
    running,
    elapsedSec,
    plannedSec,
    plannedMinutes,
    rounds,
    round,
    isBreak,
    remainingSec,
    progress,
    displayTime,
    autoNext,
    hasActivity,
    durations,
    start,
    pause,
    toggle,
    stop,
    complete,
    reset,
    setMode,
  };
}