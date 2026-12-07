// 任务读取：列表、分组、详情、计数、搜索与回收站。
import type { List, Reminder, Tag, Task, TaskDetail, TaskGroup, TaskQuery } from "../../types";
import { LocalizedError } from "../../utils/errors";
import { listSections } from "./sections";
import {
  readLists,
  readReminders,
  readTags,
  readTasks,
} from "./repo";
import {
  buildTaskDetail,
  decorateTasks,
  findTask,
} from "./task_common";
import {
  computeCounts,
  createQueryContext,
  filterTasks,
  groupTasks,
  searchTasks,
} from "./query";

export interface Snapshot {
  tasks: Task[];
  lists: List[];
  tags: Tag[];
  reminders: Reminder[];
}

export async function snapshot(): Promise<Snapshot> {
  const [tasks, lists, tags, reminders] = await Promise.all([
    readTasks(),
    readLists(),
    readTags(),
    readReminders(),
  ]);
  return { tasks, lists, tags, reminders };
}

function contextOf(data: Snapshot) {
  return createQueryContext(data.lists, data.tags);
}

export async function listTasks(query: TaskQuery): Promise<Task[]> {
  const data = await snapshot();
  const rows = filterTasks(data.tasks, query, contextOf(data));
  return decorateTasks(rows, data.tasks, data.tags);
}

export async function groupTaskViews(query: TaskQuery): Promise<TaskGroup[]> {
  const data = await snapshot();
  const context = contextOf(data);
  const effective: TaskQuery = { ...query, limit: 5000 };
  const rows = filterTasks(data.tasks, effective, context);
  const groups = effective.groupBy === "section"
    ? groupTasks(rows, "section", context, await listSections(effective.listId || "inbox"))
    : groupTasks(rows, effective.groupBy, context);
  return groups.map((group) => ({
    ...group,
    tasks: decorateTasks(group.tasks ?? [], data.tasks, data.tags),
    count: group.tasks?.length ?? 0,
  }));
}

export async function getTaskDetail(id: string): Promise<TaskDetail> {
  const data = await snapshot();
  const task = findTask(data.tasks, id);
  if (!task) throw new LocalizedError("notFound");
  return buildTaskDetail(task, data.tasks, data.tags, data.reminders);
}

export async function taskCounts(): Promise<Record<string, number>> {
  const data = await snapshot();
  return computeCounts(data.tasks, contextOf(data));
}

export async function searchTaskKeyword(keyword: string): Promise<Task[]> {
  const data = await snapshot();
  return decorateTasks(searchTasks(data.tasks, keyword, contextOf(data)), data.tasks, data.tags);
}

export async function trashTasks(): Promise<Task[]> {
  const data = await snapshot();
  const query: TaskQuery = {
    view: "",
    listId: "",
    keyword: "",
    tagIds: null,
    priorities: null,
    dateFrom: "",
    dateTo: "",
    includeCompleted: true,
    completedOnly: false,
    trash: true,
    sortBy: "manual",
    sortDesc: false,
    groupBy: "none",
    limit: 1000,
    offset: 0,
    includeSubtasks: false,
  };
  return decorateTasks(filterTasks(data.tasks, query, contextOf(data)), data.tasks, data.tags);
}