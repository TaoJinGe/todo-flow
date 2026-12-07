// 任务操作：移动清单、手动排序、复制任务树。
import type { Reminder, Task } from "../../types";
import { newId, nowIso, readLists, readReminders, readTags, readTasks, writeReminders, writeTasks } from "./repo";
import { decorateOne, descendantsOf, ensureListId, findTask, touch } from "./task_common";
import { LocalizedError } from "../../utils/errors";

export async function moveTask(id: string, listId: string): Promise<void> {
  const [tasks, lists] = await Promise.all([readTasks(), readLists()]);
  const task = findTask(tasks, id);
  if (!task) throw new LocalizedError("notFound");
  const target = ensureListId(listId, lists);
  const affected = [task, ...descendantsOf(tasks, id)];
  const changed = affected.map((item) => {
    const updated = { ...item, listId: target };
    touch(updated, item.updatedAt);
    return updated;
  });
  await writeTasks(changed);
}

export async function reorderTasks(ids: string[]): Promise<void> {
  if (ids.length === 0) return;
  const tasks = await readTasks();
  const changed: Task[] = [];
  ids.forEach((id, index) => {
    const task = findTask(tasks, id);
    if (!task || task.deletedAt !== "") return;
    const updated = { ...task, sortOrder: (index + 1) * 1000 };
    touch(updated, task.updatedAt);
    changed.push(updated);
  });
  await writeTasks(changed);
}

function cloneTaskTree(
  tasks: Task[],
  reminders: Reminder[],
  source: Task,
  parentId: string,
  root: boolean,
): { tasks: Task[]; reminders: Reminder[] } {
  const now = nowIso();
  const clone: Task = {
    ...source,
    id: newId(),
    parentId,
    title: root ? `${source.title} (副本)` : source.title,
    status: "todo",
    completedAt: "",
    createdAt: now,
    updatedAt: now,
    version: 1,
    tags: [],
    tagIds: [...(source.tagIds ?? [])],
    subtaskTotal: 0,
    subtaskDone: 0,
  };
  const ownReminders: Reminder[] = reminders
    .filter((reminder) => reminder.taskId === source.id && reminder.deletedAt === "")
    .map((reminder) => ({
      ...reminder,
      id: newId(),
      taskId: clone.id,
      sent: false,
      createdAt: now,
      updatedAt: now,
      version: 1,
    }));
  const children = tasks
    .filter((child) => child.parentId === source.id && child.deletedAt === "")
    .map((child) => cloneTaskTree(tasks, reminders, child, clone.id, false));
  return {
    tasks: [clone, ...children.flatMap((child) => child.tasks)],
    reminders: [...ownReminders, ...children.flatMap((child) => child.reminders)],
  };
}

export async function duplicateTask(id: string): Promise<Task> {
  const [tasks, tags, reminders] = await Promise.all([readTasks(), readTags(), readReminders()]);
  const source = findTask(tasks, id);
  if (!source) throw new LocalizedError("notFound");
  const clone = cloneTaskTree(tasks, reminders, source, "", true);
  await writeTasks(clone.tasks);
  if (clone.reminders.length > 0) await writeReminders(clone.reminders);
  return decorateOne(clone.tasks[0], [...tasks, ...clone.tasks], tags);
}