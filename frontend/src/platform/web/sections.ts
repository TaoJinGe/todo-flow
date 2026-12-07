import type { Task, TaskSection } from "../../../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js";
import { getAll, putRecord, runWrite } from "./idb";
import { newId, nextTimestamp, nowIso, readTasks, writeTasks } from "./repo";
import { enqueue, mutationOf } from "./outbox";
import { LocalizedError } from "../../utils/errors";

async function allSections(): Promise<TaskSection[]> {
  return getAll<TaskSection>("sections");
}

async function enqueueSection(section: TaskSection): Promise<void> {
  await enqueue([
    mutationOf("task_section", section.id, "upsert", section as unknown as Record<string, unknown>, section.updatedAt),
  ]);
}

export async function listSections(listId: string): Promise<TaskSection[]> {
  const sections = await allSections();
  return sections
    .filter((item) => item.listId === listId && item.deletedAt === "")
    .sort((a, b) => a.sortOrder - b.sortOrder || a.createdAt.localeCompare(b.createdAt));
}

export async function createSection(listId: string, name: string): Promise<TaskSection> {
  const trimmed = name.trim();
  if (!trimmed) throw new LocalizedError("nameRequired");
  const sections = await listSections(listId);
  const now = nowIso();
  const section: TaskSection = {
    id: newId(),
    listId: listId || "inbox",
    name: trimmed,
    sortOrder: (sections[sections.length - 1]?.sortOrder ?? 0) + 1,
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
  };
  await runWrite(["sections"], (tx) => {
    tx.objectStore("sections").put(section);
  });
  await enqueueSection(section);
  return section;
}

export async function renameSection(id: string, name: string): Promise<TaskSection> {
  const trimmed = name.trim();
  if (!trimmed) throw new LocalizedError("nameRequired");
  const section = (await allSections()).find((item) => item.id === id && item.deletedAt === "");
  if (!section) throw new LocalizedError("notFound");
  const updated: TaskSection = {
    ...section,
    name: trimmed,
    updatedAt: nextTimestamp(section.updatedAt),
    version: section.version + 1,
  };
  await putRecord("sections", updated);
  await enqueueSection(updated);
  return updated;
}

export async function removeSection(id: string): Promise<void> {
  const section = (await allSections()).find((item) => item.id === id && item.deletedAt === "");
  if (!section) throw new LocalizedError("notFound");
  const tasks = await readTasks();
  const changed: Task[] = tasks
    .filter((task) => task.sectionId === id)
    .map((task) => ({
      ...task,
      sectionId: "",
      updatedAt: nextTimestamp(task.updatedAt),
      version: task.version + 1,
    }));
  if (changed.length > 0) await writeTasks(changed);
  const now = nowIso();
  const removed: TaskSection = {
    ...section,
    deletedAt: now,
    updatedAt: now,
    version: section.version + 1,
  };
  await putRecord("sections", removed);
  await enqueueSection(removed);
}

export async function reorderSections(ids: string[]): Promise<void> {
  const sections = await allSections();
  const changed: TaskSection[] = [];
  ids.forEach((id, index) => {
    const section = sections.find((item) => item.id === id && item.deletedAt === "");
    if (!section) return;
    changed.push({
      ...section,
      sortOrder: index + 1,
      updatedAt: nextTimestamp(section.updatedAt),
      version: section.version + 1,
    });
  });
  for (const section of changed) await putRecord("sections", section);
  await enqueue(changed.map((section) =>
    mutationOf("task_section", section.id, "upsert", section as unknown as Record<string, unknown>, section.updatedAt),
  ));
}