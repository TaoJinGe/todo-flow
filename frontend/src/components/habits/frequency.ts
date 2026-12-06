// 习惯频率序列化：与 Go 端 store.Frequency 的 JSON 结构保持一致。
// daily: {"type":"daily"}
// weekly: {"type":"weekly","days":[1,3,5]}（1=周一 … 7=周日）
// interval: {"type":"interval","interval":2}
export type FrequencyType = "daily" | "weekly" | "interval";

export interface HabitFrequency {
  type: FrequencyType;
  days: number[];
  interval: number;
}

export function parseFrequency(raw: string): HabitFrequency {
  const fallback: HabitFrequency = { type: "daily", days: [], interval: 1 };
  if (!raw) return fallback;
  try {
    const data = JSON.parse(raw) as Partial<HabitFrequency>;
    const type: FrequencyType =
      data.type === "weekly" || data.type === "interval" ? data.type : "daily";
    const days = Array.isArray(data.days)
      ? data.days
          .map((day) => Number(day))
          .filter((day) => Number.isInteger(day) && day >= 1 && day <= 7)
      : [];
    const parsed = Number(data.interval);
    const interval = Number.isFinite(parsed) && parsed >= 1 ? Math.round(parsed) : 1;
    return { type, days, interval };
  } catch {
    return fallback;
  }
}

export function serializeFrequency(frequency: HabitFrequency): string {
  if (frequency.type === "weekly") {
    const days = [...new Set(frequency.days)].sort((a, b) => a - b);
    return JSON.stringify({ type: "weekly", days });
  }
  if (frequency.type === "interval") {
    return JSON.stringify({ type: "interval", interval: Math.max(1, Math.round(frequency.interval)) });
  }
  return JSON.stringify({ type: "daily" });
}