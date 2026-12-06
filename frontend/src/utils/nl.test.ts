import { describe, expect, it } from "vitest";
import { parseNatural } from "./nl";

const base = new Date(2026, 0, 5, 10, 0, 0); // 2026-01-05 周一

describe("parseNatural", () => {
  it("解析明天下午三点提醒我开会", () => {
    const result = parseNatural("明天下午三点提醒我开会", base);
    expect(result.dueDate).toBe("2026-01-06");
    expect(result.dueTime).toBe("15:00");
    expect(result.title).toBe("开会");
    expect(result.allDay).toBe(false);
  });

  it("解析今天和全天任务", () => {
    const result = parseNatural("今天写周报", base);
    expect(result.dueDate).toBe("2026-01-05");
    expect(result.dueTime).toBe("");
    expect(result.allDay).toBe(true);
  });

  it("解析下周一", () => {
    const result = parseNatural("下周一交方案", base);
    expect(result.dueDate).toBe("2026-01-12");
    expect(result.title).toBe("交方案");
  });

  it("解析 N 天后与优先级", () => {
    const result = parseNatural("3天后高优先级提交报告", base);
    expect(result.dueDate).toBe("2026-01-08");
    expect(result.priority).toBe(5);
  });

  it("解析标签与月底", () => {
    const result = parseNatural("月底整理资料 #工作 #归档", base);
    expect(result.dueDate).toBe("2026-01-31");
    expect(result.tags).toEqual(["工作", "归档"]);
  });

  it("解析 12 小时制与 HH:mm", () => {
    expect(parseNatural("明天 14:30 开会", base).dueTime).toBe("14:30");
    expect(parseNatural("明天晚上8点跑步", base).dueTime).toBe("20:00");
  });

  it("解析月日跨年", () => {
    const result = parseNatural("2月3日体检", base);
    expect(result.dueDate).toBe("2026-02-03");
  });

  it("无日期时保持标题", () => {
    const result = parseNatural("买牛奶", base);
    expect(result.dueDate).toBe("");
    expect(result.title).toBe("买牛奶");
  });
});