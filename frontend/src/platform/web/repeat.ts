// 重复任务下一次日期计算，规则与 app/repeat/repeat.go 完全一致。
import { addDays, parseDate, toDateString, todayString } from "../../utils/date";
import { parseRepeat, type RepeatRule } from "../../utils/repeat";

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

function maxInt(value: number, fallback: number): number {
  return value > 0 ? value : fallback;
}

function weekdayOf(date: string): number {
  const day = parseDate(date).getDay();
  return day === 0 ? 7 : day;
}

function nextWeekday(base: string): string {
  let next = addDays(base, 1);
  while (weekdayOf(next) === 6 || weekdayOf(next) === 7) next = addDays(next, 1);
  return next;
}

function nextWeekly(base: string, rule: RepeatRule): string {
  if (rule.byWeekday.length === 0) return addDays(base, 7 * maxInt(rule.interval, 1));
  const allowed = new Set(rule.byWeekday.filter((day) => day >= 1 && day <= 7));
  let candidate = addDays(base, 1);
  for (let i = 0; i < 370; i += 1) {
    if (allowed.has(weekdayOf(candidate))) return candidate;
    candidate = addDays(candidate, 1);
  }
  return addDays(base, 7);
}

function addMonthsClamped(base: string, months: number): string {
  const date = parseDate(base);
  const day = date.getDate();
  const target = new Date(date.getFullYear(), date.getMonth() + months, 1);
  const lastDay = new Date(target.getFullYear(), target.getMonth() + 1, 0).getDate();
  return toDateString(new Date(target.getFullYear(), target.getMonth(), Math.min(day, lastDay)));
}

function addYearsClamped(base: string, years: number): string {
  const date = parseDate(base);
  const day = date.getDate();
  const target = new Date(date.getFullYear() + years, date.getMonth(), 1);
  const lastDay = new Date(target.getFullYear(), target.getMonth() + 1, 0).getDate();
  return toDateString(new Date(target.getFullYear(), target.getMonth(), Math.min(day, lastDay)));
}

/**
 * 计算下一次到期日期；返回空字符串表示不再重复。
 * base 缺失时按今天计算，与 Go 端 Next 一致。
 */
export function nextOccurrence(rawRule: string, baseDate: string, today = todayString()): string {
  const rule = parseRepeat(rawRule);
  if (!rule || !rule.freq) return "";
  const base = DATE_PATTERN.test(baseDate) ? baseDate : today;
  let next = "";
  switch (rule.freq) {
    case "daily":
      next = addDays(base, maxInt(rule.interval, 1));
      break;
    case "weekday":
      next = nextWeekday(base);
      break;
    case "weekly":
      next = nextWeekly(base, rule);
      break;
    case "monthly":
      next = addMonthsClamped(base, maxInt(rule.interval, 1));
      break;
    case "yearly":
      next = addYearsClamped(base, maxInt(rule.interval, 1));
      break;
    default:
      return "";
  }
  if (rule.until && next > rule.until) return "";
  return next;
}