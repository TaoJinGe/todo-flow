// 智能清单规则：持久化为 JSON，选中后转换为任务查询条件。
import type { TaskQuery } from "../types";

export interface SmartRule {
  priorities: number[];
  tagIds: string[];
  dateFrom: string;
  dateTo: string;
  keyword: string;
  includeCompleted: boolean;
}

export const EMPTY_SMART_RULE: SmartRule = {
  priorities: [],
  tagIds: [],
  dateFrom: "",
  dateTo: "",
  keyword: "",
  includeCompleted: false,
};

export function parseSmartRule(raw: string): SmartRule {
  if (!raw) return { ...EMPTY_SMART_RULE };
  try {
    const parsed = JSON.parse(raw) as Partial<SmartRule>;
    return {
      priorities: Array.isArray(parsed.priorities) ? parsed.priorities.map(Number).filter((n) => !Number.isNaN(n)) : [],
      tagIds: Array.isArray(parsed.tagIds) ? parsed.tagIds.map(String) : [],
      dateFrom: typeof parsed.dateFrom === "string" ? parsed.dateFrom : "",
      dateTo: typeof parsed.dateTo === "string" ? parsed.dateTo : "",
      keyword: typeof parsed.keyword === "string" ? parsed.keyword : "",
      includeCompleted: Boolean(parsed.includeCompleted),
    };
  } catch {
    return { ...EMPTY_SMART_RULE };
  }
}

export function serializeSmartRule(rule: SmartRule): string {
  return JSON.stringify(rule);
}

/** 把智能清单规则合并进任务查询。 */
export function applySmartRule(base: TaskQuery, rule: SmartRule): TaskQuery {
  return {
    ...base,
    priorities: rule.priorities.length > 0 ? rule.priorities : null,
    tagIds: rule.tagIds.length > 0 ? rule.tagIds : null,
    keyword: rule.keyword,
    dateFrom: rule.dateFrom,
    dateTo: rule.dateTo,
    includeCompleted: base.includeCompleted || rule.includeCompleted,
  };
}