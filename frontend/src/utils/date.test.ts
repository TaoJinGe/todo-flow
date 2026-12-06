import { describe, expect, it } from "vitest";
import {
  addDays,
  daysBetween,
  formatDate,
  formatTime,
  monthGrid,
  parseDate,
  toDateString,
  weekDates,
  weekdayNames,
} from "./date";

describe("date utils", () => {
  it("解析与格式化日期", () => {
    const date = parseDate("2026-02-28");
    expect(toDateString(date)).toBe("2026-02-28");
    expect(formatDate("2026-02-28", "YYYY-MM-DD")).toBe("2026-02-28");
    expect(formatDate("2026-02-28", "DD/MM/YYYY")).toBe("28/02/2026");
    expect(formatDate("2026-02-28", "YYYY年M月D日")).toBe("2026年2月28日");
  });

  it("跨月加减天数", () => {
    expect(addDays("2026-01-31", 1)).toBe("2026-02-01");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
    expect(daysBetween("2026-01-01", "2026-01-10")).toBe(9);
  });

  it("24 小时与 12 小时制", () => {
    expect(formatTime("09:05", "24")).toBe("09:05");
    expect(formatTime("15:30", "12")).toBe("3:30 PM");
    expect(formatTime("00:15", "12")).toBe("12:15 AM");
  });

  it("月网格为 6x7 且包含当月首日", () => {
    const grid = monthGrid(2026, 1, 1);
    expect(grid).toHaveLength(42);
    expect(grid.some((cell) => cell.date === "2026-02-01" && cell.inMonth)).toBe(true);
  });

  it("周视图从周一开始", () => {
    const week = weekDates("2026-01-07", 1);
    expect(week[0]).toBe("2026-01-05");
    expect(week[6]).toBe("2026-01-11");
  });

  it("星期表头本地化长度固定", () => {
    expect(weekdayNames("zh-CN", 1)).toHaveLength(7);
  });
});