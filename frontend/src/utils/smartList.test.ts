import { describe, expect, it } from "vitest";
import { applySmartRule, parseSmartRule, serializeSmartRule } from "./smartList";
import { taskQuery } from "./inputs";

describe("smartList", () => {
  it("空规则得到默认结构", () => {
    const rule = parseSmartRule("");
    expect(rule.priorities).toEqual([]);
    expect(rule.includeCompleted).toBe(false);
  });

  it("解析并序列化往返", () => {
    const raw = JSON.stringify({
      priorities: [5, 3],
      tagIds: ["t1"],
      dateFrom: "2026-01-01",
      dateTo: "2026-01-31",
      keyword: "报告",
      includeCompleted: true,
    });
    const rule = parseSmartRule(raw);
    expect(rule.priorities).toEqual([5, 3]);
    expect(rule.keyword).toBe("报告");
    expect(parseSmartRule(serializeSmartRule(rule))).toEqual(rule);
  });

  it("非法 JSON 回退空规则", () => {
    expect(parseSmartRule("{bad json").priorities).toEqual([]);
  });

  it("规则合并进查询条件", () => {
    const base = taskQuery({ view: "all", includeCompleted: false });
    const query = applySmartRule(base, {
      priorities: [5],
      tagIds: ["tag-1"],
      dateFrom: "2026-02-01",
      dateTo: "2026-02-28",
      keyword: "周报",
      includeCompleted: true,
    });
    expect(query.priorities).toEqual([5]);
    expect(query.tagIds).toEqual(["tag-1"]);
    expect(query.dateFrom).toBe("2026-02-01");
    expect(query.dateTo).toBe("2026-02-28");
    expect(query.keyword).toBe("周报");
    expect(query.includeCompleted).toBe(true);
  });

  it("空规则不覆盖基础排序与视图", () => {
    const base = taskQuery({ view: "all", sortBy: "due" });
    const query = applySmartRule(base, parseSmartRule(""));
    expect(query.sortBy).toBe("due");
    expect(query.priorities).toBeNull();
    expect(query.tagIds).toBeNull();
  });
});