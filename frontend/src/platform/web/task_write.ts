// 任务写入：创建、更新、状态、删除/恢复、清空回收站与批量更新。
import type { Reminder, Task, TaskInput } from "../../types";
import { LocalizedError } from "../../utils/errors";
import { nextOccurrence } from "./repeat";
import {
  hardDeleteTasks,
  newId,
  nextTimestamp,
  nowIso,
  readLists,
  readReminders,
  readStoredSettings,
  readTags,
  readTasks,
  writeReminders,
  writeTasks,
} from "./repo";
import {
  applyTaskInput,
  blankTask,
  decorateOne,
  descendantsOf,
  ensureListId,
  filterTagIds,
  findTask,
  nextSortOrder,
  remindAtFrom,
  touch,
  validateTask,
} from "./task_common";

export async function createTask(input: TaskInput): Promise<Task> {
  const [tasks, lists, tags, stored] = await Promise.all([
    readTasks(),
    readLists(),
    readTags(),
    readStoredSettings(),
  ]);
  const task = blankTask();
  task.id = input.id || newId();
  applyTaskInput(task, input);
  task.title = task.title.trim();
  task.listId = ensureListId(task.listId, lists);
  if (input.sortOrder === null) {
    task.sortOrder = nextSortOrder(
      tasks,
      task.listId,
      task.parentId,
      stored["tasks.insertAtTop"] !== "false",
    );
  }
  if (input.tagIds !== null) task.tagIds = filterTagIds(input.tagIds, tags);
  const now = nowIso();
  task.createdAt = now;
  task.updatedAt = now;
  task.version = 1;
  if (task.status === "done") task.completedAt = now;
  validateTask(task);
  await writeTasks([task]);
  const merged = [...tasks, task];
  return decorateOne(task, merged, tags);
}

/** 生成重复任务的下一次实例（完成主任务时调用）。 */
function nextOccurrenceTasks(tasks: Task[], source: Task, reminders: Reminder[]): {
  task: Task;
  reminders: Reminder[];
} | null {
  const next = nextOccurrence(source.repeatRule, source.dueDate);
  if (!next) return null;
  const exists = tasks.some(
    (task) =>
      task.parentId === "" && task.title === source.title && task.dueDate === next && task.deletedAt === "",
  );
  if (exists) return null;
  const now = nowIso();
  const clone: Task = {
    ...source,
    id: newId(),
    status: "todo",
    completedAt: "",
    dueDate: next,
    createdAt: now,
    updatedAt: now,
    version: 1,
    tags: [],
    tagIds: [...(source.tagIds ?? [])],
    subtaskTotal: 0,
    subtaskDone: 0,
  };
  const copies: Reminder[] = reminders
    .filter((reminder) => reminder.taskId === source.id && reminder.deletedAt === "" && reminder.offsetMinutes >= 0)
    .map((reminder) => {
      const remindAt = remindAtFrom(clone.dueDate, clone.dueTime, reminder.offsetMinutes);
      return {
        ...reminder,
        id: newId(),
        taskId: clone.id,
        remindAt,
        sent: false,
        createdAt: now,
        updatedAt: now,
        version: 1,
      };
    })
    .filter((reminder) => Boolean(reminder.remindAt));
  return { task: clone, reminders: copies };
}

async function updateWithData(
  tasks: Task[],
  lists: Awaited<ReturnType<typeof readLists>>,
  tags: Awaited<ReturnType<typeof readTags>>,
  reminders: Reminder[],
  input: TaskInput,
): Promise<Task> {
  if (!input.id.trim()) throw new LocalizedError("invalidInput");
  const task = findTask(tasks, input.id);
  if (!task) throw new LocalizedError("notFound");
  const previousStatus = task.status;
  const previousDueDate = task.dueDate;
  const previousDueTime = task.dueTime;
  applyTaskInput(task, input);
  task.title = task.title.trim();
  if (task.status === "done" && previousStatus !== "done") task.completedAt = nowIso();
  if (task.status === "todo") task.completedAt = "";
  if (input.listId !== null) task.listId = ensureListId(task.listId, lists);
  if (input.tagIds !== null) task.tagIds = filterTagIds(input.tagIds, tags);
  validateTask(task);
  touch(task, task.updatedAt);
  const changedDue = task.dueDate !== previousDueDate || task.dueTime !== previousDueTime;
  let updatedReminders: Reminder[] = [];
  if (changedDue || task.status !== previousStatus) {
    updatedReminders = reminders
      .filter((reminder) => reminder.taskId === task.id && reminder.deletedAt === "" && reminder.offsetMinutes >= 0)
      .map((reminder) => {
        const remindAt = remindAtFrom(task.dueDate, task.dueTime, reminder.offsetMinutes);
        if (!remindAt || remindAt === reminder.remindAt) return null;
        return { ...reminder, remindAt, sent: false, updatedAt: nextTimestamp(reminder.updatedAt), version: reminder.version + 1 };
      })
      .filter((reminder): reminder is Reminder => reminder !== null);
  }
  const generated: Task[] = [];
  if (task.status === "done" && previousStatus !== "done" && task.parentId === "") {
    const occurrence = nextOccurrenceTasks(tasks, task, reminders);
    if (occurrence) {
      generated.push(occurrence.task);
      updatedReminders.push(...occurrence.reminders);
    }
  }
  await writeTasks([task, ...generated]);
  if (updatedReminders.length > 0) await writeReminders(updatedReminders);
  return decorateOne(task, tasks, tags);
}

export async function updateTask(input: TaskInput): Promise<Task> {
  const [tasks, lists, tags, reminders] = await Promise.all([
    readTasks(),
    readLists(),
    readTags(),
    readReminders(),
  ]);
  return updateWithData(tasks, lists, tags, reminders, input);
}

export async function setTaskStatus(id: string, done: boolean): Promise<Task> {
  return updateTask({
    id,
    listId: null,
    sectionId: null,
    parentId: null,
    title: null,
    notes: null,
    status: done ? "done" : "todo",
    priority: null,
    dueDate: null,
    dueTime: null,
    allDay: null,
    startDate: null,
    startTime: null,
    repeatRule: null,
    repeatUntil: null,
    sortOrder: null,
    pinned: null,
    tagIds: null,
    quadrantOverride: null,
  });
}

async function setDeleted(ids: string[], deleted: boolean): Promise<void> {
  const tasks = await readTasks();
  const all = new Set(ids);
  for (const id of ids) for (const child of descendantsOf(tasks, id)) all.add(child.id);
  if (all.size === 0) return;
  const affected = tasks.filter((task) => all.has(task.id));
  const now = nowIso();
  const changed = affected.map((task) => {
    const updated = { ...task, deletedAt: deleted ? now : "" };
    touch(updated, task.updatedAt);
    return updated;
  });
  await writeTasks(changed);
}

export async function removeTask(id: string): Promise<void> {
  await setDeleted([id], true);
}

export async function removeTasks(ids: string[]): Promise<void> {
  await setDeleted(ids, true);
}

export async function restoreTasks(ids: string[]): Promise<void> {
  await setDeleted(ids, false);
}

export async function restoreTask(id: string): Promise<void> {
  await setDeleted([id], false);
}

export async function emptyTrash(): Promise<number> {
  const tasks = await readTasks();
  const trashed = tasks.filter((task) => task.deletedAt !== "");
  if (trashed.length === 0) return 0;
  await hardDeleteTasks(trashed);
  return trashed.length;
}

export async function purgeTask(id: string): Promise<void> {
  const tasks = await readTasks();
  const task = findTask(tasks, id);
  if (!task) throw new LocalizedError("notFound");
  await hardDeleteTasks([task]);
}

export async function bulkTasks(ids: string[], input: TaskInput): Promise<number> {
  if (ids.length === 0) throw new LocalizedError("noTasksSelected");
  let updated = 0;
  for (const id of ids) {
    try {
      await updateTask({ ...input, id });
      updated += 1;
    } catch (err) {
      if (err instanceof Error && err.message === "任务不存在") continue;
      throw err;
    }
  }
  return updated;
}