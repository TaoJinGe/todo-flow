// 任务提醒：新增与删除（相对到期时间或绝对时间）。
import type { Reminder } from "../../types";
import { newId, nextTimestamp, nowIso, readReminders, readTasks, writeReminders } from "./repo";
import { findTask, remindAtFrom } from "./task_common";
import { LocalizedError } from "../../utils/errors";

export async function addTaskReminder(
  taskId: string,
  offsetMinutes: number,
  absolute: string,
): Promise<Reminder> {
  const tasks = await readTasks();
  const task = findTask(tasks, taskId);
  if (!task) throw new LocalizedError("notFound");
  const now = nowIso();
  const reminder: Reminder = {
    id: newId(),
    taskId,
    remindAt: "",
    offsetMinutes,
    sent: false,
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
  };
  if (absolute) {
    reminder.offsetMinutes = -1;
    reminder.remindAt = absolute;
  } else if (offsetMinutes >= 0) {
    reminder.remindAt = remindAtFrom(task.dueDate, task.dueTime, offsetMinutes);
    if (!reminder.remindAt) throw new Error("请先设置任务截止时间");
  }
  if (!reminder.remindAt || Number.isNaN(Date.parse(reminder.remindAt))) {
    throw new Error("提醒时间格式无效");
  }
  await writeReminders([reminder]);
  return reminder;
}

export async function deleteTaskReminder(id: string): Promise<void> {
  const reminders = await readReminders();
  const reminder = reminders.find((item) => item.id === id);
  if (!reminder) throw new LocalizedError("notFound");
  const updated: Reminder = {
    ...reminder,
    deletedAt: nowIso(),
    updatedAt: nextTimestamp(reminder.updatedAt),
    version: reminder.version + 1,
  };
  await writeReminders([updated]);
}