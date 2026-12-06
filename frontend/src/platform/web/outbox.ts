// outbox：本地变更队列，负责写入、按时间读取、删除与待推送实体索引。
import { getAll, runWrite } from "./idb";
import { newId, nowIso } from "./ids";
import type { SyncEntity } from "./api";

export interface OutboxMutation {
  mutationId: string;
  entity: SyncEntity;
  entityId: string;
  op: "upsert" | "delete";
  payload: Record<string, unknown>;
  updatedAt: string;
  createdAt: string;
}

/** 构造一条 outbox 变更。 */
export function mutationOf(
  entity: SyncEntity,
  entityId: string,
  op: "upsert" | "delete",
  payload: Record<string, unknown>,
  updatedAt: string,
): OutboxMutation {
  return {
    mutationId: newId(),
    entity,
    entityId,
    op,
    payload,
    updatedAt,
    createdAt: nowIso(),
  };
}

/** 追加 outbox 变更（不写实体）。 */
export async function enqueue(mutations: OutboxMutation[]): Promise<void> {
  if (mutations.length === 0) return;
  await runWrite(["outbox"], (tx) => {
    const store = tx.objectStore("outbox");
    for (const mutation of mutations) store.put(mutation);
  });
}

/** 读取待推送变更，按创建时间升序。 */
export async function readOutbox(limit = 100): Promise<OutboxMutation[]> {
  const rows = await getAll<OutboxMutation>("outbox");
  rows.sort((a, b) =>
    a.createdAt === b.createdAt
      ? a.mutationId.localeCompare(b.mutationId)
      : a.createdAt.localeCompare(b.createdAt),
  );
  return rows.slice(0, Math.max(1, limit));
}

export async function removeOutbox(ids: string[]): Promise<void> {
  if (ids.length === 0) return;
  await runWrite(["outbox"], (tx) => {
    const store = tx.objectStore("outbox");
    for (const id of ids) store.delete(id);
  });
}

export async function outboxCount(): Promise<number> {
  return (await getAll<OutboxMutation>("outbox")).length;
}

/** 返回所有存在未推送变更的实体键（`entity:id`）。 */
export async function pendingEntityKeys(): Promise<Set<string>> {
  const rows = await getAll<OutboxMutation>("outbox");
  return new Set(rows.map((row) => `${row.entity}:${row.entityId}`));
}