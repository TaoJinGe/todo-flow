// 任务视图的纯查询逻辑：过滤、排序、分组、计数与搜索。
// 语义对齐 app/store/tasks_query.go、tasks_read.go，可在 Node 中单测。
import type { List, Tag, Task, TaskGroup, TaskQuery } from "../../types";
import { addDays, todayString } from "../../utils/date";

export interface QueryContext {
  today: string;
  tomorrow: string;
  lists: List[];
  tags: Tag[];
}

export function createQueryContext(
  lists: List[] = [],
  tags: Tag[] = [],
  today = todayString(),
): QueryContext {
  return { today, tomorrow: addDays(today, 1), lists, tags };
}

function activeTags(tagIds: string[] | null | undefined): Set<string> {
  return new Set(tagIds ?? []);
}

function matchesKeyword(task: Task, keyword: string): boolean {
  const needle = keyword.toLowerCase();
  return task.title.toLowerCase().includes(needle) || task.notes.toLowerCase().includes(needle);
}

function passesView(task: Task, query: TaskQuery, ctx: QueryContext): boolean {
  const view = query.view;
  const done = task.status === "done";
  switch (view) {
    case "completed":
      return done;
    case "all":
      return query.includeCompleted || !done;
    case "inbox":
      return task.listId === "inbox" && !done;
    case "today":
      return task.dueDate !== "" && task.dueDate <= ctx.today && !done;
    case "tomorrow":
      return task.dueDate === ctx.tomorrow && !done;
    case "next7": {
      const weekEnd = addDays(ctx.today, 6);
      return task.dueDate !== "" && task.dueDate >= ctx.today && task.dueDate <= weekEnd && !done;
    }
    case "list":
      return task.listId === query.listId && (query.includeCompleted || !done);
    default:
      if (query.completedOnly) return done;
      if (!query.includeCompleted && !query.trash) return !done;
      return true;
  }
}

function passFilters(task: Task, query: TaskQuery, ctx: QueryContext): boolean {
  if (query.listId && query.view !== "list" && query.view !== "inbox" && task.listId !== query.listId) {
    return false;
  }
  if (query.keyword && !matchesKeyword(task, query.keyword)) return false;
  if (query.tagIds && query.tagIds.length > 0) {
    const tags = activeTags(task.tagIds);
    if (!query.tagIds.some((id) => tags.has(id))) return false;
  }
  if (query.priorities && query.priorities.length > 0 && !query.priorities.includes(task.priority)) {
    return false;
  }
  if (query.dateFrom && task.dueDate < query.dateFrom) return false;
  if (query.dateTo && task.dueDate > query.dateTo) return false;
  return true;
}

function dirValue(a: string, b: string, desc: boolean): number {
  const result = a < b ? -1 : a > b ? 1 : 0;
  return desc ? -result : result;
}

function pinnedCompare(a: Task, b: Task): number {
  return Number(b.pinned) - Number(a.pinned);
}

function compareTasks(a: Task, b: Task, query: TaskQuery): number {
  const desc = Boolean(query.sortDesc);
  const pinned = pinnedCompare(a, b);
  if (pinned !== 0) return pinned;
  switch (query.sortBy) {
    case "due": {
      const aEmpty = a.dueDate === "" ? 1 : 0;
      const bEmpty = b.dueDate === "" ? 1 : 0;
      if (aEmpty !== bEmpty) return aEmpty - bEmpty;
      const due = dirValue(a.dueDate, b.dueDate, desc);
      if (due !== 0) return due;
      const time = a.dueTime < b.dueTime ? -1 : a.dueTime > b.dueTime ? 1 : 0;
      if (time !== 0) return time;
      return a.sortOrder - b.sortOrder;
    }
    case "priority": {
      if (a.priority !== b.priority) return desc ? b.priority - a.priority : a.priority - b.priority;
      const aEmpty = a.dueDate === "" ? 1 : 0;
      const bEmpty = b.dueDate === "" ? 1 : 0;
      if (aEmpty !== bEmpty) return aEmpty - bEmpty;
      return dirValue(a.dueDate, b.dueDate, false);
    }
    case "created":
      return dirValue(a.createdAt, b.createdAt, desc);
    case "title":
      return dirValue(a.title.toLowerCase(), b.title.toLowerCase(), desc);
    case "completed":
      return dirValue(a.completedAt, b.completedAt, desc);
    default: {
      if (a.sortOrder !== b.sortOrder) return desc ? b.sortOrder - a.sortOrder : a.sortOrder - b.sortOrder;
      return dirValue(a.createdAt, b.createdAt, false);
    }
  }
}

/** 按视图、筛选、排序与分页返回任务。 */
export function filterTasks(tasks: Task[], query: TaskQuery, ctx: QueryContext): Task[] {
  const result = tasks.filter((task) => {
    const trashed = task.deletedAt !== "";
    if (query.trash !== trashed) return false;
    if (!query.includeSubtasks && task.parentId !== "") return false;
    return passesView(task, query, ctx) && passFilters(task, query, ctx);
  });
  result.sort((a, b) => compareTasks(a, b, query));
  const offset = Math.max(0, query.offset || 0);
  const limit = !query.limit || query.limit <= 0 || query.limit > 5000 ? 5000 : query.limit;
  return result.slice(offset, offset + limit);
}

function nameCompare(a: string, b: string): number {
  const left = a.toLowerCase();
  const right = b.toLowerCase();
  return left < right ? -1 : left > right ? 1 : 0;
}

function priorityGroupKey(priority: number): string {
  return priority === 5 || priority === 3 || priority === 1 ? String(priority) : "0";
}

/** 按 list / priority / due / tag 分组；none 返回单组 all。 */
export function groupTasks(tasks: Task[], groupBy: string, ctx: QueryContext, sections: import("../../../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js").TaskSection[] = []): TaskGroup[] {
  switch (groupBy) {
    case "list":
      return groupByList(tasks, ctx);
    case "priority": {
      const groups: TaskGroup[] = ["5", "3", "1", "0"].map((key) => ({ key, label: key, tasks: [], count: 0 }));
      const index = new Map(groups.map((group, position) => [group.key, position]));
      for (const task of tasks) groups[index.get(priorityGroupKey(task.priority)) ?? 3].tasks!.push(task);
      return finishGroups(groups);
    }
    case "due": {
      const keys = ["overdue", "today", "tomorrow", "next7", "later", "none"];
      const groups: TaskGroup[] = keys.map((key) => ({ key, label: key, tasks: [], count: 0 }));
      const weekEnd = addDays(ctx.today, 6);
      for (const task of tasks) {
        let position = 5;
        if (task.dueDate === "") position = 5;
        else if (task.dueDate < ctx.today) position = 0;
        else if (task.dueDate === ctx.today) position = 1;
        else if (task.dueDate === ctx.tomorrow) position = 2;
        else if (task.dueDate <= weekEnd) position = 3;
        else position = 4;
        groups[position].tasks!.push(task);
      }
      return finishGroups(groups);
    }
    case "tag":
      return groupByTag(tasks, ctx);
    case "section":
      return groupBySection(tasks, sections);
    default:
      return [{ key: "all", label: "all", tasks, count: tasks.length }];
  }
}

function groupByList(tasks: Task[], ctx: QueryContext): TaskGroup[] {
  const order = ctx.lists
    .filter((list) => list.kind === "list" && !list.archived && list.deletedAt === "")
    .sort((a, b) => a.sortOrder - b.sortOrder || nameCompare(a.name, b.name));
  const groups: TaskGroup[] = order.map((list) => ({ key: list.id, label: list.name, tasks: [], count: 0 }));
  const index = new Map(groups.map((group, position) => [group.key, position]));
  for (const task of tasks) {
    let position = index.get(task.listId);
    if (position === undefined) {
      position = groups.length;
      index.set(task.listId, position);
      groups.push({ key: task.listId, label: task.listId, tasks: [], count: 0 });
    }
    groups[position].tasks!.push(task);
  }
  return finishGroups(groups);
}

function groupByTag(tasks: Task[], ctx: QueryContext): TaskGroup[] {
  const tags = ctx.tags
    .filter((tag) => tag.deletedAt === "")
    .slice()
    .sort((a, b) => nameCompare(a.name, b.name));
  const groups: TaskGroup[] = tags.map((tag) => ({ key: tag.id, label: tag.name, tasks: [], count: 0 }));
  const noneIndex = groups.length;
  groups.push({ key: "none", label: "none", tasks: [], count: 0 });
  const index = new Map(tags.map((tag, position) => [tag.id, position]));
  for (const task of tasks) {
    let matched = false;
    const seen = new Set<string>();
    for (const tagId of task.tagIds ?? []) {
      if (seen.has(tagId)) continue;
      seen.add(tagId);
      const position = index.get(tagId);
      if (position !== undefined) {
        groups[position].tasks!.push(task);
        matched = true;
      }
    }
    if (!matched) groups[noneIndex].tasks!.push(task);
  }
  return finishGroups(groups);
}

function finishGroups(groups: TaskGroup[]): TaskGroup[] {
  for (const group of groups) group.count = group.tasks?.length ?? 0;
  return groups;
}

/** 侧栏计数，语义同 Go 端 Counts（只看顶层任务）。 */
export function computeCounts(tasks: Task[], ctx: QueryContext): Record<string, number> {
  const counts: Record<string, number> = {
    inbox: 0,
    today: 0,
    tomorrow: 0,
    next7: 0,
    all: 0,
    completed: 0,
    trash: 0,
  };
  const weekEnd = addDays(ctx.today, 6);
  for (const task of tasks) {
    if (task.parentId !== "") continue;
    if (task.deletedAt !== "") {
      counts.trash += 1;
      continue;
    }
    if (task.status === "done") {
      counts.completed += 1;
      continue;
    }
    counts.all += 1;
    if (task.listId === "inbox") counts.inbox += 1;
    if (task.dueDate !== "" && task.dueDate <= ctx.today) counts.today += 1;
    if (task.dueDate === ctx.tomorrow) counts.tomorrow += 1;
    if (task.dueDate !== "" && task.dueDate >= ctx.today && task.dueDate <= weekEnd) counts.next7 += 1;
  }
  return counts;
}

/** 全局搜索：标题与备注包含关键词，含已完成，最多 200 条。 */
export function searchTasks(tasks: Task[], keyword: string, ctx: QueryContext): Task[] {
  const trimmed = keyword.trim();
  if (!trimmed) return [];
  return filterTasks(
    tasks,
    {
      view: "all",
      listId: "",
      keyword: trimmed,
      tagIds: null,
      priorities: null,
      dateFrom: "",
      dateTo: "",
      includeCompleted: true,
      completedOnly: false,
      trash: false,
      sortBy: "manual",
      sortDesc: false,
      groupBy: "none",
      limit: 200,
      offset: 0,
      includeSubtasks: false,
    },
    ctx,
  );
}


function groupBySection(tasks: Task[], sections: import("../../../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js").TaskSection[]): TaskGroup[] {
  const groups: TaskGroup[] = [{ key: "ungrouped", label: "ungrouped", tasks: [], count: 0 }];
  const index = new Map<string, number>([["", 0]]);
  for (const section of sections) {
    index.set(section.id, groups.length);
    groups.push({ key: section.id, label: section.name, tasks: [], count: 0 });
  }
  for (const task of tasks) {
    const position = index.get(task.sectionId) ?? 0;
    groups[position].tasks!.push(task);
  }
  return finishGroups(groups);
}
