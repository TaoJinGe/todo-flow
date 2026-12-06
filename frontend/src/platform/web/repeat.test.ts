import { describe, expect, it } from "vitest";
import { nextOccurrence } from "./repeat";
import { serializeRepeat } from "../../utils/repeat";

function rule(freq: string, extra: Record<string, unknown> = {}): string {
  return serializeRepeat({
    freq: freq as never,
    interval: 1,
    byWeekday: [],
    until: "",
    ...extra,
  });
}

describe("重复任务下一次日期", () => {
  it("每天按间隔累加", () => {
    expect(nextOccurrence(rule("daily"), "2026-12-06")).toBe("2026-12-07");
    expect(nextOccurrence(rule("daily", { interval: 3 }), "2026-12-06")).toBe("2026-12-09");
  });

  it("工作日跳过周六周日", () => {
    expect(nextOccurrence(rule("weekday"), "2026-12-04")).toBe("2026-12-07");
    expect(nextOccurrence(rule("weekday"), "2026-12-07")).toBe("2026-12-08");
  });

  it("每周无指定星期时按 7 天间隔", () => {
    expect(nextOccurrence(rule("weekly"), "2026-12-06")).toBe("2026-12-13");
    expect(nextOccurrence(rule("weekly", { interval: 2 }), "2026-12-06")).toBe("2026-12-20");
  });

  it("每周指定星期时找到下一个匹配日", () => {
    expect(nextOccurrence(rule("weekly", { byWeekday: [1] }), "2026-12-09")).toBe("2026-12-14");
    expect(nextOccurrence(rule("weekly", { byWeekday: [3, 5] }), "2026-12-09")).toBe("2026-12-11");
  });

  it("每月按日历日推进并夹紧短月", () => {
    expect(nextOccurrence(rule("monthly"), "2026-01-31")).toBe("2026-02-28");
    expect(nextOccurrence(rule("monthly"), "2026-12-15")).toBe("2027-01-15");
    expect(nextOccurrence(rule("monthly", { interval: 2 }), "2026-11-30")).toBe("2027-01-30");
  });

  it("每年处理闰日", () => {
    expect(nextOccurrence(rule("yearly"), "2024-02-29")).toBe("2025-02-28");
    expect(nextOccurrence(rule("yearly"), "2026-12-31")).toBe("2027-12-31");
  });

  it("until 之后不再生成", () => {
    expect(nextOccurrence(rule("daily", { until: "2026-12-06" }), "2026-12-06")).toBe("");
    expect(nextOccurrence(rule("daily", { until: "2026-12-10" }), "2026-12-06")).toBe("2026-12-07");
  });

  it("空规则或非法日期回退到今天", () => {
    expect(nextOccurrence("", "2026-12-06")).toBe("");
    expect(nextOccurrence(rule("none"), "2026-12-06")).toBe("");
    expect(nextOccurrence(rule("daily"), "bad-date", "2026-12-06")).toBe("2026-12-07");
  });
});