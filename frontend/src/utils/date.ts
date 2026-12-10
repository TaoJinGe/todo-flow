// 日期与时间工具：全部按本地日历日处理，避免时区偏移。

export const DATE_LEN = 10;

export function pad2(n: number): string {
  return n < 10 ? `0${n}` : String(n);
}

export function toDateString(date: Date): string {
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
}

export function todayString(): string {
  return toDateString(new Date());
}

/** 解析 YYYY-MM-DD 为本地日期。 */
export function parseDate(value: string): Date {
  const [y, m, d] = value.split("-").map(Number);
  return new Date(y || 1970, (m || 1) - 1, d || 1);
}

export function addDays(value: string, days: number): string {
  const date = parseDate(value);
  date.setDate(date.getDate() + days);
  return toDateString(date);
}

export function daysBetween(from: string, to: string): number {
  const a = parseDate(from).getTime();
  const b = parseDate(to).getTime();
  return Math.round((b - a) / 86400000);
}

export function isOverdue(task: { dueDate: string; dueTime: string; status: string }, now = new Date()): boolean {
  if (!task.dueDate || task.status === "done") return false;
  const today = toDateString(now);
  if (task.dueDate < today) return true;
  if (task.dueDate > today) return false;
  if (!task.dueTime) return false;
  const [h, m] = task.dueTime.split(":").map(Number);
  return now.getHours() > h || (now.getHours() === h && now.getMinutes() > m);
}

export function isToday(value: string): boolean {
  return value === todayString();
}

export function isTomorrow(value: string): boolean {
  return value === addDays(todayString(), 1);
}

export interface DateLabelOptions {
  locale: string;
  labels: {
    today: string;
    tomorrow: string;
    yesterday: string;
    overdue: string;
  };
  timeFormat: "12" | "24";
  /**
   * 过去日期直接显示具体日期（如「12月7日」），不再显示「昨天 / 已逾期」。
   * 逾期通过文字变红表达，看板上不需要「已逾期」这种字样。
   */
  dateForPast?: boolean;
}

/** 任务卡片上的日期展示：今天 / 明天 / 过去日期（可选显示具体日期）/ N月N日。 */
export function dateLabel(value: string, options: DateLabelOptions): string {
  if (!value) return "";
  const today = todayString();
  if (value === today) return options.labels.today;
  if (value === addDays(today, 1)) return options.labels.tomorrow;
  if (!options.dateForPast) {
    if (value === addDays(today, -1)) return options.labels.yesterday;
    if (value < today) return options.labels.overdue;
  }
  const date = parseDate(value);
  const sameYear = date.getFullYear() === new Date().getFullYear();
  try {
    return new Intl.DateTimeFormat(options.locale, {
      month: "short",
      day: "numeric",
      year: sameYear ? undefined : "numeric",
    }).format(date);
  } catch {
    return `${date.getMonth() + 1}月${date.getDate()}日`;
  }
}

/** 按设置格式化日期。 */
export function formatDate(value: string, pattern: string): string {
  if (!value) return "";
  const date = parseDate(value);
  const y = date.getFullYear();
  const m = pad2(date.getMonth() + 1);
  const d = pad2(date.getDate());
  switch (pattern) {
    case "DD/MM/YYYY":
      return `${d}/${m}/${y}`;
    case "MM/DD/YYYY":
      return `${m}/${d}/${y}`;
    case "YYYY年M月D日":
      return `${y}年${date.getMonth() + 1}月${date.getDate()}日`;
    default:
      return `${y}-${m}-${d}`;
  }
}

export function formatTime(value: string, timeFormat: "12" | "24"): string {
  if (!value) return "";
  const [h, m] = value.split(":").map(Number);
  if (timeFormat === "24") return `${pad2(h)}:${pad2(m)}`;
  const suffix = h >= 12 ? "PM" : "AM";
  const hour = h % 12 === 0 ? 12 : h % 12;
  return `${hour}:${pad2(m)} ${suffix}`;
}

export function nowTimeString(): string {
  const now = new Date();
  return `${pad2(now.getHours())}:${pad2(now.getMinutes())}`;
}

export interface CalendarCell {
  date: string;
  inMonth: boolean;
}

/** 生成月视图 6x7 网格。 */
export function monthGrid(year: number, month: number, weekStart: number): CalendarCell[] {
  const first = new Date(year, month, 1);
  const weekday = first.getDay() === 0 ? 7 : first.getDay();
  const offset = (weekday - weekStart + 7) % 7;
  const start = new Date(year, month, 1 - offset);
  const cells: CalendarCell[] = [];
  for (let i = 0; i < 42; i++) {
    const date = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i);
    cells.push({ date: toDateString(date), inMonth: date.getMonth() === month });
  }
  return cells;
}

/** 一周的日期数组。 */
export function weekDates(anchor: string, weekStart: number): string[] {
  const date = parseDate(anchor);
  const weekday = date.getDay() === 0 ? 7 : date.getDay();
  const offset = (weekday - weekStart + 7) % 7;
  const start = addDays(anchor, -offset);
  return Array.from({ length: 7 }, (_, i) => addDays(start, i));
}

/** 星期名称（用于日历表头）。 */
export function weekdayNames(locale: string, weekStart: number): string[] {
  const base = new Date(2024, 0, 1); // 2024-01-01 是周一
  const names: string[] = [];
  for (let i = 0; i < 7; i++) {
    const index = (weekStart - 1 + i) % 7;
    const date = new Date(base.getFullYear(), base.getMonth(), base.getDate() + index);
    try {
      names.push(new Intl.DateTimeFormat(locale, { weekday: "short" }).format(date));
    } catch {
      names.push(String(index + 1));
    }
  }
  return names;
}

/** 月/年标签。 */
export function monthLabel(year: number, month: number, locale: string): string {
  try {
    return new Intl.DateTimeFormat(locale, { year: "numeric", month: "long" }).format(
      new Date(year, month, 1),
    );
  } catch {
    return `${year}-${pad2(month + 1)}`;
  }
}