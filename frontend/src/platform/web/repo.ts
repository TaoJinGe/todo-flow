// 本地实体仓储：所有 IndexedDB 读写与 outbox 追加都集中在这里。
import type {
  FocusSession,
  Habit,
  HabitLog,
  List,
  Reminder,
  Tag,
  Task,
  TaskSection,
} from "../../../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js";
import type { SyncEntity } from "./api";
import {
  getAll,
  getRecord,
  putRecord,
  deleteRecord,
  runWrite,
  type StoreName,
} from "./idb";
import { nowIso } from "./ids";
import { mutationOf, type OutboxMutation } from "./outbox";

export { newId, nextTimestamp, nowIso } from "./ids";
export type { OutboxMutation } from "./outbox";
export { enqueue, outboxCount, pendingEntityKeys, readOutbox, removeOutbox } from "./outbox";

interface StoredSetting {
  key: string;
  value: string;
}

interface MetaEntry<T> {
  key: string;
  value: T;
}

/** 同步实体到 IndexedDB 对象仓库的映射。 */
export const ENTITY_STORE: Record<SyncEntity, StoreName> = {
  task: "tasks",
  list: "lists",
  tag: "tags",
  reminder: "reminders",
  habit: "habits",
  habit_log: "habitLogs",
  focus_session: "focusSessions",
  setting: "settings",
  task_section: "sections",
};

let localWriteListener: (() => void) | null = null;

/** 同步引擎注册本地写入监听（用于写操作后 2 秒防抖同步）。 */
export function onLocalWrite(listener: (() => void) | null): void {
  localWriteListener = listener;
}

function notifyLocalWrite(): void {
  if (localWriteListener) localWriteListener();
}

function cloneRecord<T>(value: T): Record<string, unknown> {
  return JSON.parse(JSON.stringify(value)) as Record<string, unknown>;
}

function taskPayload(task: Task): Record<string, unknown> {
  return {
    ...cloneRecord(task),
    tagIds: task.tagIds ?? [],
    tags: task.tags ?? [],
    deletedAt: task.deletedAt ?? "",
  };
}

async function writeEntity(
  entity: SyncEntity,
  storeName: StoreName,
  records: Array<Record<string, unknown>>,
  buildMutation: (record: Record<string, unknown>) => OutboxMutation,
): Promise<void> {
  if (records.length === 0) return;
  await runWrite([storeName, "outbox"], (tx) => {
    const entityStore = tx.objectStore(storeName);
    const outbox = tx.objectStore("outbox");
    for (const record of records) {
      entityStore.put(record);
      outbox.put(buildMutation(record));
    }
  });
  notifyLocalWrite();
}

export async function writeTasks(tasks: Task[]): Promise<void> {
  await writeEntity("task", "tasks", tasks as unknown as Array<Record<string, unknown>>, (record) => {
    const task = record as unknown as Task;
    return mutationOf("task", task.id, "upsert", taskPayload(task), task.updatedAt);
  });
}

/** 硬删除任务：先写入 hard 墓碑，再移除本地记录与提醒。 */
export async function hardDeleteTasks(tasks: Task[]): Promise<void> {
  if (tasks.length === 0) return;
  const removedAt = nowIso();
  const mutations = tasks.map((task) =>
    mutationOf("task", task.id, "delete", { ...taskPayload(task), deletedAt: removedAt, hard: true }, removedAt),
  );
  await runWrite(["tasks", "reminders", "outbox"], (tx) => {
    const taskStore = tx.objectStore("tasks");
    const reminderStore = tx.objectStore("reminders");
    const outbox = tx.objectStore("outbox");
    for (const task of tasks) taskStore.delete(task.id);
    for (const mutation of mutations) outbox.put(mutation);
    void reminderStore;
  });
  await deleteRemindersOf(tasks.map((task) => task.id));
  notifyLocalWrite();
}

async function deleteRemindersOf(taskIds: string[]): Promise<void> {
  const wanted = new Set(taskIds);
  const rows = await getAll<Reminder>("reminders");
  const hits = rows.filter((reminder) => wanted.has(reminder.taskId));
  if (hits.length === 0) return;
  await runWrite(["reminders"], (tx) => {
    const store = tx.objectStore("reminders");
    for (const reminder of hits) store.delete(reminder.id);
  });
}

export async function writeLists(lists: List[]): Promise<void> {
  await writeEntity("list", "lists", lists as unknown as Array<Record<string, unknown>>, (record) => {
    const list = record as unknown as List;
    return mutationOf("list", list.id, "upsert", cloneRecord(list), list.updatedAt);
  });
}

export async function writeTags(tags: Tag[]): Promise<void> {
  await writeEntity("tag", "tags", tags as unknown as Array<Record<string, unknown>>, (record) => {
    const tag = record as unknown as Tag;
    return mutationOf("tag", tag.id, "upsert", cloneRecord(tag), tag.updatedAt);
  });
}

export async function writeReminders(reminders: Reminder[]): Promise<void> {
  await writeEntity("reminder", "reminders", reminders as unknown as Array<Record<string, unknown>>, (record) => {
    const reminder = record as unknown as Reminder;
    return mutationOf("reminder", reminder.id, "upsert", cloneRecord(reminder), reminder.updatedAt);
  });
}

export async function writeHabits(habits: Habit[]): Promise<void> {
  await writeEntity("habit", "habits", habits as unknown as Array<Record<string, unknown>>, (record) => {
    const habit = record as unknown as Habit;
    return mutationOf("habit", habit.id, "upsert", cloneRecord(habit), habit.updatedAt);
  });
}

export async function writeHabitLogs(logs: HabitLog[]): Promise<void> {
  await writeEntity("habit_log", "habitLogs", logs as unknown as Array<Record<string, unknown>>, (record) => {
    const log = record as unknown as HabitLog;
    return mutationOf("habit_log", log.id, "upsert", cloneRecord(log), log.updatedAt);
  });
}

export async function writeFocusSessions(sessions: FocusSession[]): Promise<void> {
  await writeEntity(
    "focus_session",
    "focusSessions",
    sessions as unknown as Array<Record<string, unknown>>,
    (record) => {
      const session = record as unknown as FocusSession;
      return mutationOf("focus_session", session.id, "upsert", cloneRecord(session), session.updatedAt);
    },
  );
}

export async function writeSettings(values: Record<string, string>, synced: (key: string) => boolean): Promise<void> {
  const entries = Object.entries(values);
  if (entries.length === 0) return;
  const updatedAt = nowIso();
  const records: StoredSetting[] = entries.map(([key, value]) => ({ key, value }));
  const mutations = entries
    .filter(([key]) => synced(key))
    .map(([key, value]) => mutationOf("setting", key, "upsert", { key, value }, updatedAt));
  await runWrite(["settings", "outbox"], (tx) => {
    const store = tx.objectStore("settings");
    for (const record of records) store.put(record);
    const outbox = tx.objectStore("outbox");
    for (const mutation of mutations) outbox.put(mutation);
  });
  notifyLocalWrite();
}

/** 删除本地设置记录（不写 outbox）。 */
export async function deleteSettings(keys: string[]): Promise<void> {
  if (keys.length === 0) return;
  await runWrite(["settings"], (tx) => {
    const store = tx.objectStore("settings");
    for (const key of keys) store.delete(key);
  });
}

export async function readTasks(): Promise<Task[]> {
  return getAll<Task>("tasks");
}

export async function readLists(): Promise<List[]> {
  return getAll<List>("lists");
}

export async function readTags(): Promise<Tag[]> {
  return getAll<Tag>("tags");
}

export async function readReminders(): Promise<Reminder[]> {
  return getAll<Reminder>("reminders");
}

export async function readHabits(): Promise<Habit[]> {
  return getAll<Habit>("habits");
}

export async function readHabitLogs(): Promise<HabitLog[]> {
  return getAll<HabitLog>("habitLogs");
}

export async function readFocusSessions(): Promise<FocusSession[]> {
  return getAll<FocusSession>("focusSessions");
}

/** 读取设置时叠加已存储值，未存储的键由调用方补默认值。 */
export async function readStoredSettings(): Promise<Record<string, string>> {
  const rows = await getAll<StoredSetting>("settings");
  const out: Record<string, string> = {};
  for (const row of rows) out[row.key] = row.value;
  return out;
}

export async function metaGet<T>(key: string, fallback: T): Promise<T> {
  const row = await getRecord<MetaEntry<T>>("meta", key);
  return row ? row.value : fallback;
}

export async function metaSet<T>(key: string, value: T): Promise<void> {
  await putRecord<MetaEntry<T>>("meta", { key, value });
}

export async function metaRemove(key: string): Promise<void> {
  await deleteRecord("meta", key);
}

/** 应用远端变更：不写 outbox，hard 墓碑直接硬删除。 */
export async function applyRemoteChange(
  entity: SyncEntity,
  entityId: string,
  payload: Record<string, unknown>,
): Promise<void> {
  const storeName = ENTITY_STORE[entity];
  if (!storeName) return;
  if (payload?.hard === true) {
    await deleteRecord(storeName, (payload.id as string) || entityId);
    return;
  }
  if (entity === "setting") {
    const key = String(payload.key ?? entityId);
    if (!key) return;
    await putRecord<StoredSetting>("settings", { key, value: String(payload.value ?? "") });
    return;
  }
  const record = { ...payload, id: (payload.id as string) || entityId } as Record<string, unknown>;
  if (entity === "task") {
    record.tagIds = Array.isArray(payload.tagIds) ? payload.tagIds : [];
    record.tags = Array.isArray(payload.tags) ? payload.tags : [];
  }
  await putRecord(storeName, record);
}

/** 本地读取单条实体（供同步合并判断）。 */
export async function getLocalEntity(
  entity: SyncEntity,
  entityId: string,
): Promise<Record<string, unknown> | undefined> {
  const storeName = ENTITY_STORE[entity];
  if (!storeName) return undefined;
  if (entity === "setting") {
    const row = await getRecord<StoredSetting>("settings", entityId);
    return row ? { key: row.key, value: row.value, updatedAt: "" } : undefined;
  }
  return getRecord<Record<string, unknown>>(storeName, entityId);
}