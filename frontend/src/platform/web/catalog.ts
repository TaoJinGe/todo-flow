// 清单 / 文件夹与标签适配逻辑。
import type { List, ListInput, Tag, TagInput, Task } from "../../types";
import type { PlatformAdapter } from "../types";
import {
  newId,
  nextTimestamp,
  nowIso,
  readLists,
  readTags,
  readTasks,
  writeLists,
  writeTags,
  writeTasks,
} from "./repo";
import { touch } from "./task_common";
import { LocalizedError } from "../../utils/errors";

function applyListInput(list: List, input: ListInput): void {
  if (input.name !== null) list.name = input.name;
  if (input.color !== null) list.color = input.color;
  if (input.icon !== null) list.icon = input.icon;
  if (input.kind !== null) list.kind = input.kind;
  if (input.folderId !== null) list.folderId = input.folderId;
  if (input.sortOrder !== null) list.sortOrder = input.sortOrder;
  if (input.viewMode !== null) list.viewMode = input.viewMode;
  if (input.sortBy !== null) list.sortBy = input.sortBy;
  if (input.groupBy !== null) list.groupBy = input.groupBy;
  if (input.archived !== null) list.archived = input.archived;
  if (input.ruleJson !== null) list.ruleJson = input.ruleJson;
}

function validateList(list: List): void {
  if (!list.name.trim()) throw new LocalizedError("nameRequired");
  if (list.kind !== "list" && list.kind !== "folder" && list.kind !== "smart") {
    throw new LocalizedError("listKindInvalid");
  }
}

function taskCountFor(tasks: Task[], listId: string): number {
  return tasks.filter(
    (task) => task.listId === listId && task.parentId === "" && task.status === "todo" && task.deletedAt === "",
  ).length;
}

export async function allLists(includeArchived: boolean): Promise<List[]> {
  const [lists, tasks] = await Promise.all([readLists(), readTasks()]);
  return lists
    .filter((list) => list.deletedAt === "" && (includeArchived || !list.archived))
    .sort((a, b) => a.sortOrder - b.sortOrder || a.name.localeCompare(b.name))
    .map((list) => ({ ...list, count: taskCountFor(tasks, list.id) }));
}

export async function createList(input: ListInput): Promise<List> {
  const lists = await readLists();
  const now = nowIso();
  const list: List = {
    id: input.id || newId(),
    name: "未命名清单",
    color: "#3b82f6",
    icon: "list",
    kind: "list",
    folderId: "",
    sortOrder: 0,
    viewMode: "board",
    sortBy: "manual",
    groupBy: "none",
    archived: false,
    ruleJson: "",
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
    count: 0,
  };
  applyListInput(list, input);
  if (list.kind === "folder") list.folderId = "";
  if (input.sortOrder === null) {
    const siblings = lists.filter((item) => item.kind === list.kind && item.deletedAt === "");
    list.sortOrder = siblings.length > 0 ? Math.max(...siblings.map((item) => item.sortOrder)) + 1000 : 1000;
  }
  validateList(list);
  await writeLists([list]);
  return { ...list, count: 0 };
}

export async function updateList(input: ListInput): Promise<List> {
  const lists = await readLists();
  if (!input.id) throw new Error("缺少清单 ID");
  const list = lists.find((item) => item.id === input.id && item.deletedAt === "");
  if (!list) throw new LocalizedError("notFound");
  applyListInput(list, input);
  if (list.kind === "folder") list.folderId = "";
  validateList(list);
  touch(list, list.updatedAt);
  await writeLists([list]);
  const tasks = await readTasks();
  return { ...list, count: taskCountFor(tasks, list.id) };
}

// 演示用的 Web 平台：统计清单内任务后移除清单，返回删除条数
export async function removeListWithTasks(id: string): Promise<number> {
  const tasks = await readTasks();
  const count = tasks.filter((task) => task.listId === id && task.deletedAt === "").length;
  await removeList(id);
  return count;
}

// 演示用：清空清单内任务并返回条数
export async function clearListTasks(id: string): Promise<number> {
  const tasks = await readTasks();
  const count = tasks.filter((task) => task.listId === id && task.deletedAt === "").length;
  return count;
}

export async function removeList(id: string): Promise<void> {
  if (id === "inbox") throw new LocalizedError("inboxNotDeletable");
  const [lists, tasks] = await Promise.all([readLists(), readTasks()]);
  const list = lists.find((item) => item.id === id);
  if (!list) throw new LocalizedError("notFound");
  const now = nowIso();
  const movedTasks: Task[] = [];
  const movedLists: List[] = [];
  if (list.kind !== "folder") {
    for (const task of tasks) {
      if (task.listId !== id || task.deletedAt !== "") continue;
      const updated = { ...task, listId: "inbox" };
      touch(updated, task.updatedAt);
      movedTasks.push(updated);
    }
  } else {
    for (const child of lists) {
      if (child.folderId !== id || child.deletedAt !== "") continue;
      const updated = { ...child, folderId: "" };
      touch(updated, child.updatedAt);
      movedLists.push(updated);
    }
  }
  list.deletedAt = now;
  touch(list, list.updatedAt);
  await writeLists([list]);
  if (movedTasks.length > 0) await writeTasks(movedTasks);
  if (movedLists.length > 0) await writeLists(movedLists);
}

export async function reorderLists(ids: string[]): Promise<void> {
  if (ids.length === 0) return;
  const lists = await readLists();
  const changed: List[] = [];
  ids.forEach((id, index) => {
    const list = lists.find((item) => item.id === id);
    if (!list) return;
    const updated = { ...list, sortOrder: (index + 1) * 1000 };
    touch(updated, list.updatedAt);
    changed.push(updated);
  });
  await writeLists(changed);
}

function applyTagInput(tag: Tag, input: TagInput): void {
  if (input.name !== null) tag.name = input.name;
  if (input.color !== null) tag.color = input.color;
}

export async function allTags(): Promise<Tag[]> {
  const [tags, tasks] = await Promise.all([readTags(), readTasks()]);
  return tags
    .filter((tag) => tag.deletedAt === "")
    .sort((a, b) => a.name.localeCompare(b.name))
    .map((tag) => ({
      ...tag,
      count: tasks.filter(
        (task) =>
          task.deletedAt === "" && task.status === "todo" && (task.tagIds ?? []).includes(tag.id),
      ).length,
    }));
}

export async function createTag(input: TagInput): Promise<Tag> {
  const now = nowIso();
  const tag: Tag = {
    id: input.id || newId(),
    name: "",
    color: "#64748b",
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
    count: 0,
  };
  applyTagInput(tag, input);
  tag.name = tag.name.trim();
  if (!tag.name) throw new LocalizedError("nameRequired");
  await writeTags([tag]);
  return tag;
}

export async function updateTag(input: TagInput): Promise<Tag> {
  if (!input.id) throw new Error("缺少标签 ID");
  const tags = await readTags();
  const tag = tags.find((item) => item.id === input.id && item.deletedAt === "");
  if (!tag) throw new LocalizedError("notFound");
  applyTagInput(tag, input);
  tag.name = tag.name.trim();
  if (!tag.name) throw new LocalizedError("nameRequired");
  touch(tag, tag.updatedAt);
  await writeTags([tag]);
  return tag;
}

export async function removeTag(id: string): Promise<void> {
  const tags = await readTags();
  const tag = tags.find((item) => item.id === id);
  if (!tag) throw new LocalizedError("notFound");
  const updated: Tag = {
    ...tag,
    deletedAt: nowIso(),
    updatedAt: nextTimestamp(tag.updatedAt),
    version: tag.version + 1,
  };
  await writeTags([updated]);
}

export function createCatalogMethods(): Pick<PlatformAdapter, "lists" | "tags"> {
  return {
    lists: {
      all: (includeArchived) => allLists(includeArchived),
      create: (input) => createList(input),
      update: (input) => updateList(input),
      remove: (id) => removeList(id),
      removeWithTasks: (id) => removeListWithTasks(id),
      clearTasks: (id) => clearListTasks(id),
      reorder: (ids) => reorderLists(ids),
    },
    tags: {
      all: () => allTags(),
      create: (input) => createTag(input),
      update: (input) => updateTag(input),
      remove: (id) => removeTag(id),
    },
  };
}