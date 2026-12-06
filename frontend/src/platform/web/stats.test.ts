import { describe, expect, it } from "vitest";
import type { Habit } from "../../types";
import { habitCompletionRate, habitStreak, parseFrequency } from "./habits";
import { localDateOf, weekStartOf } from "./stats";

function habit(partial: Partial<Habit>): Habit {
  return {
    id: "h1",
    name: "阅读",
    icon: "check",
    color: "#22c55e",
    frequency: '{"type":"daily"}',
    goal: 1,
    reminderTime: "",
    archived: false,
    sortOrder: 1000,
    createdAt: "2026-11-01T00:00:00Z",
    updatedAt: "2026-11-01T00:00:00Z",
    deletedAt: "",
    version: 1,
    todayCount: 0,
    streak: 0,
    totalDone: 0,
    completionRate: 0,
    ...partial,
  };
}

describe("习惯与统计辅助函数", () => {
  it("周起始日按周一计算", () => {
    expect(weekStartOf("2026-12-06", 1)).toBe("2026-11-30");
    expect(weekStartOf("2026-12-07", 1)).toBe("2026-12-07");
  });

  it("UTC 时间戳转换为本地日历日", () => {
    const localNoon = new Date(2026, 11, 6, 12, 0, 0);
    expect(localDateOf(localNoon.toISOString())).toBe("2026-12-06");
    expect(localDateOf("not-a-date")).toBe("");
  });

  it("连续天数从今天或昨天开始计算", () => {
    const counts = new Map([
      ["2026-12-06", 1],
      ["2026-12-05", 1],
      ["2026-12-04", 1],
      ["2026-12-02", 1],
    ]);
    expect(habitStreak(counts, "2026-12-06")).toBe(3);
    const withoutToday = new Map([
      ["2026-12-05", 2],
      ["2026-12-04", 1],
    ]);
    expect(habitStreak(withoutToday, "2026-12-06")).toBe(2);
  });

  it("完成率按近 30 天应打卡天数计算", () => {
    const counts = new Map([
      ["2026-12-06", 1],
      ["2026-12-05", 1],
    ]);
    const rate = habitCompletionRate(habit({}), counts, "2026-12-06");
    expect(rate).toBeCloseTo((2 / 30) * 100, 5);
  });

  it("周期配置解析含非法值回退", () => {
    expect(parseFrequency('{"type":"weekly","days":[1,3]}')).toEqual({
      type: "weekly",
      days: [1, 3],
      interval: 1,
    });
    expect(parseFrequency("broken")).toEqual({ type: "daily", days: [], interval: 1 });
  });
});