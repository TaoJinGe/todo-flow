// 统计口径：对齐 app/store/stats.go（本地日期、完成率、专注分钟与习惯趋势）。
import type { FocusSession, Habit, HabitLog, StatsOverview, Task, TrendPoint } from "../../types";
import type { PlatformAdapter } from "../types";
import { addDays, parseDate, toDateString, todayString } from "../../utils/date";
import { enrichHabit } from "./habits";
import { readFocusSessions, readHabitLogs, readHabits, readTasks } from "./repo";

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

/** RFC3339 时间戳转换为本地日历日。 */
export function localDateOf(timestamp: string): string {
  const parsed = new Date(timestamp);
  return Number.isNaN(parsed.getTime()) ? "" : toDateString(parsed);
}

/** 本地某日 00:00 对应的 UTC RFC3339 字符串。 */
export function localStartIso(date: string): string {
  const parsed = parseDate(date);
  return parsed.toISOString().replace(/\.\d{3}Z$/, "Z");
}

/** 所在周起始日（1=周一 … 7=周日）。 */
export function weekStartOf(date: string, weekStart = 1): string {
  const parsed = parseDate(date);
  const weekday = parsed.getDay() === 0 ? 7 : parsed.getDay();
  const offset = (weekday - weekStart + 7) % 7;
  return addDays(date, -offset);
}

function completedByDate(tasks: Task[], from: string): Map<string, number> {
  const counts = new Map<string, number>();
  const boundary = localStartIso(from);
  for (const task of tasks) {
    if (task.deletedAt !== "" || task.status !== "done" || !task.completedAt) continue;
    if (task.completedAt < boundary) continue;
    const date = localDateOf(task.completedAt);
    if (date) counts.set(date, (counts.get(date) ?? 0) + 1);
  }
  return counts;
}

function focusByDate(sessions: FocusSession[], from: string): Map<string, number> {
  const counts = new Map<string, number>();
  const boundary = localStartIso(from);
  for (const session of sessions) {
    if (session.deletedAt !== "" || !session.startedAt || session.startedAt < boundary) continue;
    const date = localDateOf(session.startedAt);
    if (!date) continue;
    counts.set(date, (counts.get(date) ?? 0) + Math.floor((session.actualSeconds || 0) / 60));
  }
  return counts;
}

function habitsByDate(logs: HabitLog[], from: string, to: string): Map<string, number> {
  const counts = new Map<string, number>();
  for (const log of logs) {
    if (log.deletedAt !== "" || log.count <= 0) continue;
    if (log.date < from || log.date > to) continue;
    counts.set(log.date, (counts.get(log.date) ?? 0) + 1);
  }
  return counts;
}

function habitSummary(habits: Habit[]): { rate: number; streak: number } {
  if (habits.length === 0) return { rate: 0, streak: 0 };
  let sum = 0;
  let maxStreak = 0;
  for (const habit of habits) {
    if (habit.archived) continue;
    sum += habit.completionRate || 0;
    if ((habit.streak || 0) > maxStreak) maxStreak = habit.streak;
  }
  return { rate: sum / habits.length, streak: maxStreak };
}

/** 统计概览。 */
export function computeOverview(
  tasks: Task[],
  habits: Habit[],
  logs: HabitLog[],
  sessions: FocusSession[],
  today = todayString(),
): StatsOverview {
  const data: StatsOverview = {
    completedToday: 0,
    completedThisWeek: 0,
    completedThisMonth: 0,
    createdToday: 0,
    overdue: 0,
    active: 0,
    completionRate: 0,
    focusMinutesToday: 0,
    focusMinutesWeek: 0,
    habitRate: 0,
    streakDays: 0,
  };
  const weekStart = weekStartOf(today, 1);
  const monthStart = `${today.slice(0, 8)}01`;
  const done = completedByDate(tasks, addDays(today, -400));
  for (const [date, count] of done) {
    if (date === today) data.completedToday = count;
    if (date >= weekStart) data.completedThisWeek += count;
    if (date >= monthStart) data.completedThisMonth += count;
  }
  const createdBoundary = localStartIso(today);
  for (const task of tasks) {
    if (task.deletedAt !== "") continue;
    if (task.status === "todo" && task.createdAt >= createdBoundary) data.createdToday += 1;
    if (task.parentId !== "") continue;
    if (task.status !== "todo") continue;
    data.active += 1;
    if (task.dueDate !== "" && task.dueDate < today) data.overdue += 1;
  }
  const total = data.active + data.completedThisMonth;
  if (total > 0) data.completionRate = (data.completedThisMonth / total) * 100;
  const focus = focusByDate(sessions, addDays(today, -400));
  data.focusMinutesToday = focus.get(today) ?? 0;
  for (const [date, minutes] of focus) {
    if (date >= weekStart) data.focusMinutesWeek += minutes;
  }
  const summary = habitSummary(habits);
  data.habitRate = summary.rate;
  data.streakDays = summary.streak;
  void logs;
  return data;
}

/** 最近 days 天的完成 / 专注 / 习惯趋势。 */
export function computeTrend(
  tasks: Task[],
  habits: Habit[],
  logs: HabitLog[],
  sessions: FocusSession[],
  days: number,
  today = todayString(),
): TrendPoint[] {
  void habits;
  const window = days <= 0 || days > 366 ? 30 : days;
  const start = addDays(today, -(window - 1));
  const done = completedByDate(tasks, start);
  const focus = focusByDate(sessions, start);
  const habitCounts = habitsByDate(logs, start, today);
  const points: TrendPoint[] = [];
  for (let date = start; date <= today; date = addDays(date, 1)) {
    points.push({
      date,
      done: done.get(date) ?? 0,
      focus: focus.get(date) ?? 0,
      habits: habitCounts.get(date) ?? 0,
    });
  }
  return points;
}

export function createStatsMethods(): PlatformAdapter["stats"] {
  async function load(today: string) {
    const [tasks, habits, logs, sessions] = await Promise.all([
      readTasks(),
      readHabits(),
      readHabitLogs(),
      readFocusSessions(),
    ]);
    const enriched = habits
      .filter((habit) => habit.deletedAt === "")
      .map((habit) => enrichHabit(habit, logs, today));
    return { tasks, habits: enriched, logs, sessions };
  }

  return {
    overview: async () => {
      const today = todayString();
      const data = await load(today);
      return computeOverview(data.tasks, data.habits, data.logs, data.sessions, today);
    },
    trend: async (days: number) => {
      const today = todayString();
      const data = await load(today);
      return computeTrend(data.tasks, data.habits, data.logs, data.sessions, days, today);
    },
  };
}

export { DATE_PATTERN };