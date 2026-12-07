// 任务适配器：把 PlatformAdapter.tasks 的每个方法映射到本地仓储逻辑。
import type { PlatformAdapter } from "../types";
import {
  getTaskDetail,
  groupTaskViews,
  listTasks,
  searchTaskKeyword,
  taskCounts,
  trashTasks,
} from "./task_read";
import {
  bulkTasks,
  createTask,
  emptyTrash,
  purgeTask,
  removeTask,
  removeTasks,
  restoreTask,
  restoreTasks,
  setTaskStatus,
  updateTask,
} from "./task_write";
import { duplicateTask, moveTask, reorderTasks } from "./task_ops";
import { addTaskReminder, deleteTaskReminder } from "./task_reminder";

export function createTaskMethods(): PlatformAdapter["tasks"] {
  return {
    list: (query) => listTasks(query),
    groups: (query) => groupTaskViews(query),
    get: (id) => getTaskDetail(id),
    create: (input) => createTask(input),
    update: (input) => updateTask(input),
    setStatus: (id, done) => setTaskStatus(id, done),
    remove: (id) => removeTask(id),
    bulkDelete: (ids) => removeTasks(ids),
    bulkRestore: (ids) => restoreTasks(ids),
    restore: (id) => restoreTask(id),
    emptyTrash: () => emptyTrash(),
    purge: (id) => purgeTask(id),
    move: (id, listId) => moveTask(id, listId),
    reorder: (_listId, ids) => reorderTasks(ids),
    duplicate: (id) => duplicateTask(id),
    bulk: (ids, input) => bulkTasks(ids, input),
    addReminder: (taskId, offsetMinutes, absolute) => addTaskReminder(taskId, offsetMinutes, absolute),
    deleteReminder: (id) => deleteTaskReminder(id),
    counts: () => taskCounts(),
    search: (keyword) => searchTaskKeyword(keyword),
    trash: () => trashTasks(),
  };
}