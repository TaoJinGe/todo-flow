// 习惯与打卡：IndexedDB 存储、今日统计、连续天数与完成率。
import type { Habit, HabitLog } from "../../types";
import type { PlatformAdapter } from "../types";
import {
  newId,
  nextTimestamp,
  nowIso,
  readHabitLogs,
  readHabits,
  writeHabitLogs,
  writeHabits,
} from "./repo";
import { addDays, daysBetween, todayString } from "../../utils/date";
import { LocalizedError } from "../../utils/errors";

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

export interface HabitFrequency {
  type: "daily" | "weekly" | "interval";
  days: number[];
  interval: number;
}

export function parseFrequency(raw: string): HabitFrequency {
  if (!raw) return { type: "daily", days: [], interval: 1 };
  try {
    const parsed = JSON.parse(raw) as Partial<HabitFrequency>;
    return {
      type: parsed.type === "weekly" || parsed.type === "interval" ? parsed.type : "daily",
      days: Array.isArray(parsed.days) ? parsed.days.map(Number) : [],
      interval: parsed.interval && parsed.interval > 0 ? parsed.interval : 1,
    };
  } catch {
    return { type: "daily", days: [], interval: 1 };
  }
}

function weekdayOf(date: string): number {
  const [year, month, day] = date.split("-").map(Number);
  const value = new Date(year, (month || 1) - 1, day || 1).getDay();
  return value === 0 ? 7 : value;
}

function dueOn(frequency: HabitFrequency, date: string, created: string): boolean {
  if (frequency.type === "weekly") {
    if (frequency.days.length === 0) return true;
    return frequency.days.includes(weekdayOf(date));
  }
  if (frequency.type === "interval") {
    const diff = daysBetween(created, date);
    if (diff < 0) return false;
    return diff % Math.max(1, frequency.interval) === 0;
  }
  return true;
}

export function habitStreak(counts: Map<string, number>, today: string): number {
  let day = today;
  if ((counts.get(day) ?? 0) <= 0) day = addDays(today, -1);
  let streak = 0;
  while ((counts.get(day) ?? 0) > 0) {
    streak += 1;
    day = addDays(day, -1);
  }
  return streak;
}

export function habitCompletionRate(habit: Habit, counts: Map<string, number>, today: string): number {
  const frequency = parseFrequency(habit.frequency);
  const start = addDays(today, -29);
  const created = habit.createdAt.length >= 10 ? habit.createdAt.slice(0, 10) : today;
  let dueDays = 0;
  let done = 0;
  for (let day = start; day <= today; day = addDays(day, 1)) {
    if (day < created) continue;
    if (!dueOn(frequency, day, created)) continue;
    dueDays += 1;
    if ((counts.get(day) ?? 0) > 0) done += 1;
  }
  return dueDays === 0 ? 0 : (done / dueDays) * 100;
}

function countsFor(logs: HabitLog[], habitId: string): Map<string, number> {
  const counts = new Map<string, number>();
  for (const log of logs) {
    if (log.habitId !== habitId || log.deletedAt !== "") continue;
    counts.set(log.date, log.count);
  }
  return counts;
}

/** 为习惯填充今日次数、累计天数、连续与完成率。 */
export function enrichHabit(habit: Habit, logs: HabitLog[], today: string): Habit {
  const counts = countsFor(logs, habit.id);
  const totalDone = [...counts.values()].filter((count) => count > 0).length;
  return {
    ...habit,
    todayCount: counts.get(today) ?? 0,
    totalDone,
    streak: habitStreak(counts, today),
    completionRate: habitCompletionRate(habit, counts, today),
  };
}

export async function listHabits(date: string): Promise<Habit[]> {
  const today = DATE_PATTERN.test(date) ? date : todayString();
  const [habits, logs] = await Promise.all([readHabits(), readHabitLogs()]);
  return habits
    .filter((habit) => habit.deletedAt === "")
    .sort((a, b) => Number(a.archived) - Number(b.archived) || a.sortOrder - b.sortOrder || a.name.localeCompare(b.name))
    .map((habit) => enrichHabit(habit, logs, today));
}

export async function createHabit(input: Habit): Promise<Habit> {
  const habits = await readHabits();
  const now = nowIso();
  const habit: Habit = {
    id: newId(),
    name: String(input.name ?? "").trim(),
    icon: input.icon || "check",
    color: input.color || "#22c55e",
    frequency: input.frequency || '{"type":"daily"}',
    goal: input.goal && input.goal > 0 ? input.goal : 1,
    reminderTime: input.reminderTime || "",
    archived: Boolean(input.archived),
    sortOrder:
      input.sortOrder && input.sortOrder !== 0
        ? input.sortOrder
        : Math.max(0, ...habits.filter((item) => item.deletedAt === "").map((item) => item.sortOrder)) + 1000,
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
    todayCount: 0,
    streak: 0,
    totalDone: 0,
    completionRate: 0,
  };
  if (!habit.name) throw new LocalizedError("nameRequired");
  await writeHabits([habit]);
  return enrichHabit(habit, [], todayString());
}

export async function updateHabit(input: Habit): Promise<Habit> {
  if (!input.id) throw new LocalizedError("invalidInput");
  const habits = await readHabits();
  const current = habits.find((habit) => habit.id === input.id && habit.deletedAt === "");
  if (!current) throw new LocalizedError("notFound");
  const habit: Habit = {
    ...current,
    ...input,
    updatedAt: nextTimestamp(current.updatedAt),
    version: current.version + 1,
    deletedAt: "",
  };
  if (!String(habit.name).trim()) throw new LocalizedError("nameRequired");
  await writeHabits([habit]);
  return enrichHabit(habit, await readHabitLogs(), todayString());
}

export async function removeHabit(id: string): Promise<void> {
  const [habits, logs] = await Promise.all([readHabits(), readHabitLogs()]);
  const habit = habits.find((item) => item.id === id && item.deletedAt === "");
  if (!habit) throw new LocalizedError("notFound");
  const now = nowIso();
  const deleted = { ...habit, deletedAt: now, updatedAt: nextTimestamp(habit.updatedAt), version: habit.version + 1 };
  const affected = logs
    .filter((log) => log.habitId === id && log.deletedAt === "")
    .map((log) => ({ ...log, deletedAt: now, updatedAt: nextTimestamp(log.updatedAt), version: log.version + 1 }));
  await writeHabits([deleted]);
  if (affected.length > 0) await writeHabitLogs(affected);
}

export async function logHabit(habitId: string, date: string, count: number, note = ""): Promise<HabitLog> {
  if (!DATE_PATTERN.test(date)) throw new LocalizedError("dateInvalid");
  const logs = await readHabitLogs();
  const existing = logs.find((log) => log.habitId === habitId && log.date === date);
  const now = nowIso();
  if (count <= 0) {
    if (!existing) {
      return {
        id: "",
        habitId,
        date,
        count: 0,
        note,
        createdAt: now,
        updatedAt: now,
        deletedAt: "",
        version: 0,
      };
    }
    const deleted = {
      ...existing,
      count: 0,
      note,
      deletedAt: now,
      updatedAt: nextTimestamp(existing.updatedAt),
      version: existing.version + 1,
    };
    await writeHabitLogs([deleted]);
    return deleted;
  }
  const next: HabitLog = existing
    ? {
        ...existing,
        count,
        note,
        deletedAt: "",
        updatedAt: nextTimestamp(existing.updatedAt),
        version: existing.version + 1,
      }
    : {
        id: newId(),
        habitId,
        date,
        count,
        note,
        createdAt: now,
        updatedAt: now,
        deletedAt: "",
        version: 1,
      };
  await writeHabitLogs([next]);
  return next;
}

export async function toggleHabit(habitId: string, date: string): Promise<HabitLog> {
  const day = DATE_PATTERN.test(date) ? date : todayString();
  const logs = await readHabitLogs();
  const existing = logs.find(
    (log) => log.habitId === habitId && log.date === day && log.deletedAt === "",
  );
  const active = existing && existing.count > 0;
  return logHabit(habitId, day, active ? 0 : 1, existing?.note ?? "");
}

export async function habitLogs(habitId: string, from: string, to: string): Promise<HabitLog[]> {
  const logs = await readHabitLogs();
  return logs
    .filter(
      (log) =>
        log.habitId === habitId &&
        log.deletedAt === "" &&
        (!from || log.date >= from) &&
        (!to || log.date <= to),
    )
    .sort((a, b) => a.date.localeCompare(b.date));
}

export function createHabitMethods(): PlatformAdapter["habits"] {
  return {
    list: (date) => listHabits(date),
    create: (habit) => createHabit(habit),
    update: (habit) => updateHabit(habit),
    remove: (id) => removeHabit(id),
    toggle: (habitId, date) => toggleHabit(habitId, date),
    log: (habitId, date, count, note) => logHabit(habitId, date, count, note),
    logs: (habitId, from, to) => habitLogs(habitId, from, to),
  };
}