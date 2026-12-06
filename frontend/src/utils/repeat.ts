// 重复规则序列化，与 Go 端 repeat.Rule JSON 保持一致。
export interface RepeatRule {
  freq: "daily" | "weekday" | "weekly" | "monthly" | "yearly";
  interval: number;
  byWeekday: number[];
  until: string;
}

export function parseRepeat(raw: string): RepeatRule | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw) as Partial<RepeatRule>;
    if (!parsed.freq) return null;
    return {
      freq: parsed.freq,
      interval: parsed.interval && parsed.interval > 0 ? parsed.interval : 1,
      byWeekday: Array.isArray(parsed.byWeekday) ? parsed.byWeekday : [],
      until: parsed.until ?? "",
    };
  } catch {
    return null;
  }
}

export function serializeRepeat(rule: RepeatRule | null): string {
  if (!rule) return "";
  return JSON.stringify({
    freq: rule.freq,
    interval: rule.interval > 0 ? rule.interval : 1,
    byWeekday: rule.byWeekday,
    until: rule.until,
  });
}

export const WEEKDAY_VALUES = [1, 2, 3, 4, 5, 6, 7];