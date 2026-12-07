import { describe, expect, it } from "vitest";
import type { List, Tag, Task, TaskQuery } from "../../types";
import {
  computeCounts,
  createQueryContext,
  filterTasks,
  groupTasks,
  searchTasks,
} from "./query";

const TODAY = "2026-12-06";
const TOMORROW = "2026-12-07";

function task(partial: Partial<Task> & Pick<Task, "id" | "title">): Task {
  const base: Task = {
    id: partial.id,
    listId: "inbox",
      sectionId: "",
    parentId: "",
    title: partial.title,
    notes: "",
    status: "todo",
    priority: 0,
    dueDate: "",
    dueTime: "",
    allDay: false,
    startDate: "",
    startTime: "",
    repeatRule: "",
    repeatUntil: "",
    completedAt: "",
    sortOrder: 1000,
    pinned: false,
    createdAt: "2026-12-01T00:00:00Z",
    updatedAt: "2026-12-01T00:00:00Z",
    deletedAt: "",
    version: 1,
    tagIds: [],
    tags: [],
    subtaskTotal: 0,
    subtaskDone: 0,
    quadrantOverride: 0,
  };
  return Object.assign(base, partial);
}

function query(partial: Partial<TaskQuery> = {}): TaskQuery {
  return {
    view: "all",
    listId: "",
    keyword: "",
    tagIds: null,
    priorities: null,
    dateFrom: "",
    dateTo: "",
    includeCompleted: false,
    completedOnly: false,
    trash: false,
    sortBy: "manual",
    sortDesc: false,
    groupBy: "none",
    limit: 0,
    offset: 0,
    includeSubtasks: false,
    ...partial,
  };
}

const lists: List[] = [
  {
    id: "inbox",
    name: "收集箱",
    color: "#3b82f6",
    icon: "inbox",
    kind: "list",
    folderId: "",
    sortOrder: 0,
    viewMode: "board",
    sortBy: "manual",
    groupBy: "none",
    archived: false,
    ruleJson: "",
    createdAt: "",
    updatedAt: "",
    deletedAt: "",
    version: 1,
    count: 0,
  },
  {
    id: "work",
    name: "工作",
    color: "#f97316",
    icon: "list",
    kind: "list",
    folderId: "",
    sortOrder: 1000,
    viewMode: "board",
    sortBy: "manual",
    groupBy: "none",
    archived: false,
    ruleJson: "",
    createdAt: "",
    updatedAt: "",
    deletedAt: "",
    version: 1,
    count: 0,
  },
];

const tags: Tag[] = [
  { id: "a", name: "重要", color: "#ef4444", createdAt: "", updatedAt: "", deletedAt: "", version: 1, count: 0 },
  { id: "b", name: "工作", color: "#22c55e", createdAt: "", updatedAt: "", deletedAt: "", version: 1, count: 0 },
];

const ctx = createQueryContext(lists, tags, TODAY);

const tasks: Task[] = [
  task({ id: "t1", title: "写周报", notes: "report draft", dueDate: TODAY, priority: 3, tagIds: ["a"], sortOrder: 1000 }),
  task({ id: "t2", title: "开会", listId: "work", dueDate: TOMORROW, priority: 5, tagIds: ["b"], sortOrder: 1000 }),
  task({ id: "t3", title: "已完成", status: "done", completedAt: "2026-12-06T02:00:00Z", sortOrder: 2000 }),
  task({ id: "t4", title: "逾期任务", listId: "work", dueDate: "2026-12-05", priority: 1, sortOrder: 500 }),
  task({ id: "t5", title: "回收站任务", deletedAt: "2026-12-05T00:00:00Z" }),
  task({ id: "t6", title: "子任务", parentId: "t1", dueDate: TODAY }),
  task({ id: "t7", title: "下周任务", dueDate: "2026-12-11", sortOrder: 300 }),
];

describe("任务视图过滤", () => {
  it("inbox 只返回收集箱内未完成顶层任务", () => {
    const rows = filterTasks(tasks, query({ view: "inbox" }), ctx);
    expect(rows.map((row) => row.id)).toEqual(["t7", "t1"]);
  });

  it("today 包含逾期任务且排除子任务", () => {
    const rows = filterTasks(tasks, query({ view: "today" }), ctx);
    expect(rows.map((row) => row.id)).toEqual(["t4", "t1"]);
  });

  it("tomorrow 与 next7 边界正确", () => {
    expect(filterTasks(tasks, query({ view: "tomorrow" }), ctx).map((row) => row.id)).toEqual(["t2"]);
    expect(filterTasks(tasks, query({ view: "next7" }), ctx).map((row) => row.id)).toEqual(["t7", "t1", "t2"]);
  });

  it("all / completed / includeCompleted 语义与 Go 一致", () => {
    expect(filterTasks(tasks, query({ view: "all" }), ctx).map((row) => row.id)).toEqual(["t7", "t4", "t1", "t2"]);
    expect(filterTasks(tasks, query({ view: "completed" }), ctx).map((row) => row.id)).toEqual(["t3"]);
    expect(
      filterTasks(tasks, query({ view: "all", includeCompleted: true }), ctx).map((row) => row.id),
    ).toEqual(["t7", "t4", "t1", "t2", "t3"]);
  });

  it("回收站视图只返回墓碑任务", () => {
    const rows = filterTasks(tasks, query({ view: "all", trash: true, includeCompleted: true }), ctx);
    expect(rows.map((row) => row.id)).toEqual(["t5"]);
  });

  it("关键词、标签、优先级与日期范围筛选组合生效", () => {
    expect(filterTasks(tasks, query({ keyword: "report" }), ctx).map((row) => row.id)).toEqual(["t1"]);
    expect(filterTasks(tasks, query({ tagIds: ["b"] }), ctx).map((row) => row.id)).toEqual(["t2"]);
    expect(filterTasks(tasks, query({ priorities: [5] }), ctx).map((row) => row.id)).toEqual(["t2"]);
    expect(
      filterTasks(tasks, query({ dateFrom: "2026-12-06", dateTo: "2026-12-07" }), ctx).map((row) => row.id),
    ).toEqual(["t1", "t2"]);
  });

  it("includeSubtasks 打开后子任务参与查询", () => {
    const rows = filterTasks(tasks, query({ view: "today", includeSubtasks: true }), ctx);
    expect(rows.map((row) => row.id)).toContain("t6");
  });
});

describe("任务排序、分组与计数", () => {
  it("due 排序：置顶优先、无日期最后、日期升序", () => {
    const rows = [
      task({ id: "none", title: "无日期", sortOrder: 1 }),
      task({ id: "later", title: "较晚", dueDate: "2026-12-10" }),
      task({ id: "pinned", title: "置顶", dueDate: "2026-12-09", pinned: true }),
      task({ id: "early", title: "较早", dueDate: "2026-12-06" }),
    ];
    const sorted = filterTasks(rows, query({ sortBy: "due" }), ctx);
    expect(sorted.map((row) => row.id)).toEqual(["pinned", "early", "later", "none"]);
  });

  it("priority 排序支持降序", () => {
    const rows = [
      task({ id: "low", title: "低", priority: 1 }),
      task({ id: "high", title: "高", priority: 5 }),
      task({ id: "none", title: "无", priority: 0 }),
    ];
    const sorted = filterTasks(rows, query({ sortBy: "priority", sortDesc: true }), ctx);
    expect(sorted.map((row) => row.id)).toEqual(["high", "low", "none"]);
  });

  it("priority 分组固定 5/3/1/0 顺序", () => {
    const groups = groupTasks(tasks.filter((row) => row.deletedAt === ""), "priority", ctx);
    expect(groups.map((group) => group.key)).toEqual(["5", "3", "1", "0"]);
    expect(groups.map((group) => group.count)).toEqual([1, 1, 1, 3]);
  });

  it("due 分组按逾期/今天/明天/本周/以后/无日期归档", () => {
    const groups = groupTasks(tasks.filter((row) => row.deletedAt === ""), "due", ctx);
    const byKey = Object.fromEntries(groups.map((group) => [group.key, (group.tasks ?? []).map((row) => row.id)]));
    expect(byKey.overdue).toEqual(["t4"]);
    expect(byKey.today).toEqual(["t1", "t6"]);
    expect(byKey.tomorrow).toEqual(["t2"]);
    expect(byKey.next7).toEqual(["t7"]);
  });

  it("list 分组按清单顺序并回填统计", () => {
    const groups = groupTasks(tasks.filter((row) => row.deletedAt === ""), "list", ctx);
    expect(groups.map((group) => group.key)).toEqual(["inbox", "work"]);
    expect(groups[0].label).toBe("收集箱");
    expect(groups[0].count).toBe(4);
  });

  it("tag 分组包含 none 组", () => {
    const groups = groupTasks(tasks.filter((row) => row.deletedAt === ""), "tag", ctx);
    expect(groups.map((group) => group.key)).toEqual(["b", "a", "none"]);
  });

  it("侧栏计数只看顶层任务", () => {
    const counts = computeCounts(tasks, ctx);
    expect(counts).toMatchObject({ inbox: 2, today: 2, tomorrow: 1, all: 4, completed: 1, trash: 1 });
  });

  it("搜索只返回标题或备注命中的任务", () => {
    const rows = searchTasks(tasks, "周报", ctx);
    expect(rows.map((row) => row.id)).toEqual(["t1"]);
    expect(searchTasks(tasks, "  ", ctx)).toEqual([]);
  });
});