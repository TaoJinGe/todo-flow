// 任务公共逻辑：输入合并、校验、排序值、标签与子任务装饰。
import type { List, Reminder, Tag, Task, TaskDetail, TaskInput } from "../../types";
import { nextTimestamp, newId, nowIso } from "./repo";
import { LocalizedError } from "../../utils/errors";

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;
const TIME_PATTERN = /^\d{2}:\d{2}$/;

export function findTask(tasks: Task[], id: string): Task | undefined {
  return tasks.find((task) => task.id === id);
}

/** 收集任务的全部子孙（含多级），用于删除、恢复与移动。 */
export function descendantsOf(tasks: Task[], id: string): Task[] {
  const result: Task[] = [];
  const queue = [id];
  while (queue.length > 0) {
    const current = queue.shift() as string;
    for (const task of tasks) {
      if (task.parentId === current && !result.some((item) => item.id === task.id)) {
        result.push(task);
        queue.push(task.id);
      }
    }
  }
  return result;
}

/** 由到期日期、时间与提前分钟数计算提醒绝对时间（UTC RFC3339）。 */
export function remindAtFrom(dueDate: string, dueTime: string, offsetMinutes: number): string {
  if (!dueDate) return "";
  const clock = TIME_PATTERN.test(dueTime) ? dueTime : "09:00";
  const [year, month, day] = dueDate.split("-").map(Number);
  const [hour, minute] = clock.split(":").map(Number);
  const base = new Date(year, (month || 1) - 1, day || 1, hour || 0, minute || 0);
  if (Number.isNaN(base.getTime())) return "";
  if (offsetMinutes > 0) base.setMinutes(base.getMinutes() - offsetMinutes);
  return base.toISOString().replace(/\.\d{3}Z$/, "Z");
}

/** 新建任务对象（未校验）。 */
export function blankTask(): Task {
  const now = nowIso();
  return {
    id: "",
    listId: "inbox",
    sectionId: "",
    parentId: "",
    title: "",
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
    sortOrder: 0,
    pinned: false,
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
    tagIds: [],
    tags: [],
    subtaskTotal: 0,
    subtaskDone: 0,
    quadrantOverride: 0,
  };
}

/** 与 Go 端 applyInput 相同：null 表示不修改。 */
export function applyTaskInput(task: Task, input: TaskInput): void {
  if (input.id) task.id = input.id;
  if (input.listId !== null) task.listId = input.listId;
  if (input.sectionId !== null) task.sectionId = input.sectionId;
  if (input.parentId !== null) task.parentId = input.parentId;
  if (input.title !== null) task.title = input.title;
  if (input.notes !== null) task.notes = input.notes;
  if (input.status !== null) task.status = input.status;
  if (input.priority !== null) task.priority = input.priority;
  if (input.dueDate !== null) task.dueDate = input.dueDate;
  if (input.dueTime !== null) task.dueTime = input.dueTime;
  if (input.allDay !== null) task.allDay = input.allDay;
  if (input.startDate !== null) task.startDate = input.startDate;
  if (input.startTime !== null) task.startTime = input.startTime;
  if (input.repeatRule !== null) task.repeatRule = input.repeatRule;
  if (input.repeatUntil !== null) task.repeatUntil = input.repeatUntil;
  if (input.sortOrder !== null) task.sortOrder = input.sortOrder;
  if (input.pinned !== null) task.pinned = input.pinned;
  if (input.quadrantOverride !== null) task.quadrantOverride = input.quadrantOverride;
  if (input.tagIds !== null) task.tagIds = [...input.tagIds];
}

/** 校验任务字段，错误文案与 Go 端保持一致。 */
export function validateTask(task: Task): void {
  if (!task.title.trim()) throw new LocalizedError("titleRequired");
  if (task.status !== "todo" && task.status !== "done") throw new Error(`任务状态无效: ${task.status}`);
  if (![0, 1, 3, 5].includes(task.priority)) throw new Error(`优先级无效: ${task.priority}`);
  if (task.dueDate && !DATE_PATTERN.test(task.dueDate)) throw new LocalizedError("dateInvalid");
  if (task.startDate && !DATE_PATTERN.test(task.startDate)) throw new LocalizedError("dateInvalid");
  if (task.dueTime && !TIME_PATTERN.test(task.dueTime)) throw new LocalizedError("timeInvalid");
  if (task.startTime && !TIME_PATTERN.test(task.startTime)) throw new LocalizedError("timeInvalid");
  if (task.repeatRule) {
    try {
      const parsed = JSON.parse(task.repeatRule) as { freq?: string };
      if (!parsed || typeof parsed !== "object") throw new Error("invalid");
    } catch {
      throw new LocalizedError("repeatInvalid");
    }
  }
  if (task.quadrantOverride < 0 || task.quadrantOverride > 4) throw new LocalizedError("quadrantInvalid");
}

/** 清单不存在时回退收集箱，语义同 Go ensureList。 */
export function ensureListId(listId: string, lists: List[]): string {
  if (!listId) return "inbox";
  const exists = lists.some((list) => list.id === listId && list.kind === "list" && list.deletedAt === "");
  return exists ? listId : "inbox";
}

/** 计算新任务排序值：顶部 -1000，底部 +1000。 */
export function nextSortOrder(
  tasks: Task[],
  listId: string,
  parentId: string,
  insertAtTop: boolean,
): number {
  const siblings = tasks.filter(
    (task) => task.listId === listId && task.parentId === parentId && task.deletedAt === "",
  );
  if (siblings.length === 0) return 1000;
  const values = siblings.map((task) => task.sortOrder);
  return insertAtTop ? Math.min(...values) - 1000 : Math.max(...values) + 1000;
}

/** 只保留仍然存在且未删除的标签 ID。 */
export function filterTagIds(tagIds: string[] | null | undefined, tags: Tag[]): string[] {
  if (!tagIds) return [];
  const valid = new Set(tags.filter((tag) => tag.deletedAt === "").map((tag) => tag.id));
  return [...new Set(tagIds.filter((id) => valid.has(id)))];
}

/** 标记记录已更新：时间严格递增并自增版本。 */
export function touch<T extends { updatedAt: string; version: number }>(record: T, timestamp: string): T {
  record.updatedAt = nextTimestamp(timestamp || record.updatedAt);
  record.version += 1;
  return record;
}

/** 为任务填充标签与子任务计数（对应 Go decorate）。 */
export function decorateTasks(tasks: Task[], allTasks: Task[], tags: Tag[]): Task[] {
  const tagMap = new Map(tags.filter((tag) => tag.deletedAt === "").map((tag) => [tag.id, tag]));
  return tasks.map((task) => {
    const attached = (task.tagIds ?? []).map((id) => tagMap.get(id)).filter(Boolean) as Tag[];
    const children = allTasks.filter((child) => child.parentId === task.id && child.deletedAt === "");
    return {
      ...task,
      tags: attached,
      tagIds: attached.map((tag) => tag.id),
      subtaskTotal: children.length,
      subtaskDone: children.filter((child) => child.status === "done").length,
    };
  });
}

/** 为单个任务填充标签与子任务计数。 */
export function decorateOne(task: Task, allTasks: Task[], tags: Tag[]): Task {
  return decorateTasks([task], allTasks, tags)[0];
}

/** 组装任务详情（子任务、提醒、附件）。 */
export function buildTaskDetail(task: Task, allTasks: Task[], tags: Tag[], reminders: Reminder[]): TaskDetail {
  const [decorated] = decorateTasks([task], allTasks, tags);
  const subtasks = decorateTasks(
    allTasks
      .filter((child) => child.parentId === task.id && child.deletedAt === "")
      .sort((a, b) => a.sortOrder - b.sortOrder || a.createdAt.localeCompare(b.createdAt)),
    allTasks,
    tags,
  );
  return {
    task: decorated,
    subtasks,
    reminders: reminders
      .filter((reminder) => reminder.taskId === task.id && reminder.deletedAt === "")
      .sort((a, b) => a.remindAt.localeCompare(b.remindAt)),
    attachments: [],
  };
}

export { newId };
export type { TaskInput };