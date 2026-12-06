// 日历视图的共享状态：范围计算、任务加载、拖拽写入与设置开关。
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { platform } from "../../platform";
import { useSettingsStore } from "../../stores/settings";
import { useTasksStore } from "../../stores/tasks";
import { useUiStore } from "../../stores/ui";
import type { Task } from "../../types";
import type { CalendarCell } from "../../utils/date";
import { addDays, monthGrid, parseDate, toDateString, todayString, weekDates } from "../../utils/date";
import { taskQuery } from "../../utils/inputs";

export type CalendarMode = "month" | "week" | "day";

export interface CalendarDropPayload {
  id: string;
  date: string;
  /** 周/日视图拖到时间轴时提供 HH:mm。 */
  time?: string;
  /** 拖到全天区域时置为 true，用于清除具体时间。 */
  allDay?: boolean;
}

function compareTasks(a: Task, b: Task): number {
  const aAllDay = a.allDay || !a.dueTime;
  const bAllDay = b.allDay || !b.dueTime;
  if (aAllDay !== bAllDay) return aAllDay ? -1 : 1;
  if (!aAllDay) {
    const byTime = a.dueTime.localeCompare(b.dueTime);
    if (byTime !== 0) return byTime;
  }
  if (a.priority !== b.priority) return b.priority - a.priority;
  return a.sortOrder - b.sortOrder;
}

function errText(err: unknown): string {
  if (typeof err === "string") return err;
  if (err && typeof err === "object" && "message" in err) {
    return String((err as { message: unknown }).message);
  }
  return String(err ?? "");
}

export function useCalendar() {
  const { t } = useI18n();
  const settings = useSettingsStore();
  const tasksStore = useTasksStore();
  const ui = useUiStore();

  const mode = ref<CalendarMode>("month");
  const anchor = ref(todayString());
  const tasks = ref<Task[]>([]);
  const loading = ref(false);
  const error = ref("");

  const weekStart = computed(() => {
    const value = Number(settings.values["datetime.weekStart"] || "1");
    return value >= 1 && value <= 7 ? value : 1;
  });
  const showLunar = computed(() => settings.values["datetime.showLunar"] === "true");
  const showHolidays = computed(() => settings.values["datetime.showHolidays"] !== "false");
  const timeFormat = computed<"12" | "24">(() =>
    settings.values["datetime.timeFormat"] === "12" ? "12" : "24",
  );
  const locale = computed(() => settings.language || "zh-CN");

  const cells = computed<CalendarCell[]>(() => {
    if (mode.value !== "month") return [];
    const date = parseDate(anchor.value);
    return monthGrid(date.getFullYear(), date.getMonth(), weekStart.value);
  });

  const dates = computed<string[]>(() => {
    if (mode.value === "month") return cells.value.map((cell) => cell.date);
    if (mode.value === "week") return weekDates(anchor.value, weekStart.value);
    return [anchor.value];
  });

  const rangeStart = computed(() => dates.value[0] ?? anchor.value);
  const rangeEnd = computed(() => dates.value[dates.value.length - 1] ?? anchor.value);
  const count = computed(() => tasks.value.length);

  const tasksByDate = computed(() => {
    const map = new Map<string, Task[]>();
    for (const task of tasks.value) {
      if (!task.dueDate) continue;
      const list = map.get(task.dueDate);
      if (list) list.push(task);
      else map.set(task.dueDate, [task]);
    }
    for (const list of map.values()) list.sort(compareTasks);
    return map;
  });

  function tasksFor(date: string): Task[] {
    return tasksByDate.value.get(date) ?? [];
  }

  function allDayTasksFor(date: string): Task[] {
    return tasksFor(date).filter((task) => task.allDay || !task.dueTime);
  }

  function timedTasksFor(date: string): Task[] {
    return tasksFor(date).filter((task) => !task.allDay && Boolean(task.dueTime));
  }

  function formatShort(value: string, withYear: boolean): string {
    try {
      return new Intl.DateTimeFormat(locale.value, {
        year: withYear ? "numeric" : undefined,
        month: "short",
        day: "numeric",
      }).format(parseDate(value));
    } catch {
      return value;
    }
  }

  function formatWeekday(value: string): string {
    try {
      return new Intl.DateTimeFormat(locale.value, { weekday: "long" }).format(parseDate(value));
    } catch {
      return value;
    }
  }

  function formatDayDate(value: string): string {
    try {
      return new Intl.DateTimeFormat(locale.value, {
        year: "numeric",
        month: "long",
        day: "numeric",
      }).format(parseDate(value));
    } catch {
      return value;
    }
  }

  const title = computed(() => {
    if (mode.value === "month") {
      const date = parseDate(anchor.value);
      return t("calendar.monthTitle", { year: date.getFullYear(), month: date.getMonth() + 1 });
    }
    if (mode.value === "week") {
      const from = dates.value[0] ?? anchor.value;
      const to = dates.value[dates.value.length - 1] ?? anchor.value;
      const crossYear = parseDate(from).getFullYear() !== parseDate(to).getFullYear();
      return t("calendar.weekTitle", {
        from: formatShort(from, crossYear),
        to: formatShort(to, crossYear),
      });
    }
    return t("calendar.dayTitle", {
      weekday: formatWeekday(anchor.value),
      date: formatDayDate(anchor.value),
    });
  });

  let requestSeq = 0;

  async function load(): Promise<void> {
    const seq = ++requestSeq;
    loading.value = true;
    try {
      const result = await platform.tasks.list(
        taskQuery({
          view: "all",
          dateFrom: rangeStart.value,
          dateTo: rangeEnd.value,
          includeCompleted: true,
          includeSubtasks: false,
          limit: 1000,
        }),
      );
      if (seq !== requestSeq) return;
      tasks.value = result.filter(
        (task) => task.dueDate >= rangeStart.value && task.dueDate <= rangeEnd.value,
      );
      error.value = "";
    } catch (err) {
      if (seq !== requestSeq) return;
      error.value = errText(err);
      tasks.value = [];
      ui.toast(t("calendar.loadFailed"), "error");
    } finally {
      if (seq === requestSeq) loading.value = false;
    }
  }

  watch([rangeStart, rangeEnd], () => void load(), { immediate: true });
  // 快速创建、详情编辑等操作会刷新任务 store；同步刷新当前日历范围。
  watch(
    () => tasksStore.tasks,
    () => void load(),
  );

  function setMode(next: CalendarMode) {
    mode.value = next;
  }

  function shift(delta: number) {
    if (mode.value === "month") {
      const date = parseDate(anchor.value);
      anchor.value = toDateString(new Date(date.getFullYear(), date.getMonth() + delta, 1));
      return;
    }
    anchor.value = addDays(anchor.value, mode.value === "week" ? delta * 7 : delta);
  }

  function goToday() {
    anchor.value = todayString();
  }

  async function toggleLunar() {
    try {
      await settings.set("datetime.showLunar", String(!showLunar.value));
    } catch {
      ui.toast(t("toast.failed"), "error");
    }
  }

  async function toggleHolidays() {
    try {
      await settings.set("datetime.showHolidays", String(!showHolidays.value));
    } catch {
      ui.toast(t("toast.failed"), "error");
    }
  }

  function openQuickAdd(date: string) {
    ui.openQuickAdd("", date);
  }

  function openTask(id: string) {
    void tasksStore.select(id);
  }

  async function toggleTask(task: Task) {
    try {
      await tasksStore.toggleDone(task);
      await load();
    } catch {
      ui.toast(t("toast.failed"), "error");
    }
  }

  async function dropTask(payload: CalendarDropPayload) {
    try {
      if (payload.time) {
        await tasksStore.patch(payload.id, {
          dueDate: payload.date,
          dueTime: payload.time,
          allDay: false,
        });
      } else if (payload.allDay) {
        await tasksStore.patch(payload.id, {
          dueDate: payload.date,
          dueTime: "",
          allDay: true,
        });
      } else {
        await tasksStore.patch(payload.id, { dueDate: payload.date });
      }
      await load();
    } catch {
      ui.toast(t("calendar.moveFailed"), "error");
    }
  }

  return {
    mode,
    anchor,
    tasks,
    loading,
    error,
    cells,
    dates,
    count,
    weekStart,
    showLunar,
    showHolidays,
    timeFormat,
    locale,
    title,
    tasksFor,
    allDayTasksFor,
    timedTasksFor,
    load,
    setMode,
    shift,
    goToday,
    toggleLunar,
    toggleHolidays,
    openQuickAdd,
    openTask,
    toggleTask,
    dropTask,
  };
}