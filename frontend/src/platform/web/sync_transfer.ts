// 同步传输：认证刷新、outbox 分批推送、游标增量拉取与冲突采纳。
import type { Device } from "../../types";
import { ApiError, createSyncApi, type MutationPayload } from "./api";
import { applyRemoteChanges } from "./apply";
import type { EventBus } from "./events";
import { applyRemoteChange, readOutbox, removeOutbox } from "./repo";
import type { WebSession } from "./session";

const PUSH_BATCH = 100;
const PULL_LIMIT = 500;

export interface TransferDeps {
  session(): WebSession | null;
  setSession(session: WebSession): void;
  refresh(session: WebSession): Promise<WebSession>;
  cursor(): number;
  setCursor(cursor: number): Promise<void>;
  bus: EventBus;
}

async function withAuth<T>(
  deps: TransferDeps,
  run: (token: string) => Promise<T>,
): Promise<T> {
  const session = deps.session();
  if (!session) throw new Error("尚未登录同步账号");
  try {
    return await run(session.accessToken);
  } catch (err) {
    if (!(err instanceof ApiError) || err.status !== 401) throw err;
    const next = await deps.refresh(session);
    deps.setSession(next);
    return run(next.accessToken);
  }
}

/** 分批推送 outbox；冲突采纳服务端 payload 并移除本地变更。 */
export async function pushAll(deps: TransferDeps): Promise<number> {
  const session = deps.session();
  if (!session) throw new Error("尚未登录同步账号");
  const api = createSyncApi(session.serverUrl);
  let total = 0;
  for (let round = 0; round < 100; round += 1) {
    const batch = await readOutbox(PUSH_BATCH);
    if (batch.length === 0) break;
    const mutations: MutationPayload[] = batch.map((item) => ({
      mutationId: item.mutationId,
      entity: item.entity,
      entityId: item.entityId,
      op: item.op,
      payload: item.payload,
      updatedAt: item.updatedAt,
    }));
    const response = await withAuth(deps, (token) => api.push(token, session.deviceId, mutations));
    const processed = new Set<string>();
    let conflicts = 0;
    for (const result of response.results ?? []) {
      const mutation = batch.find((item) => item.mutationId === result.mutationId);
      if (!mutation) continue;
      if (result.status === "conflict") {
        conflicts += 1;
        if (result.serverPayload) {
          await applyRemoteChange(mutation.entity, mutation.entityId, result.serverPayload);
        }
      }
      processed.add(result.mutationId);
    }
    await removeOutbox([...processed]);
    total += processed.size;
    if (conflicts > 0) {
      await deps.bus.emit("app:notify", { code: "syncConflict", count: conflicts });
      // 冲突采纳的远端版本已写入 IndexedDB，通知界面刷新，避免详情停留在本地旧值。
      void deps.bus.emit("tasks:changed");
      void deps.bus.emit("lists:changed");
      void deps.bus.emit("tags:changed");
    }
    if (processed.size === 0 || batch.length < PUSH_BATCH) break;
  }
  return total;
}

/** 按游标循环拉取并应用远端变更，保存最新游标。 */
export async function pullAll(deps: TransferDeps): Promise<number> {
  const session = deps.session();
  if (!session) throw new Error("尚未登录同步账号");
  const api = createSyncApi(session.serverUrl);
  let applied = 0;
  for (let round = 0; round < 200; round += 1) {
    const cursor = deps.cursor();
    const response = await withAuth(deps, (token) => api.pull(token, cursor, PULL_LIMIT));
    const changes = response.changes ?? [];
    if (changes.length > 0) {
      const result = await applyRemoteChanges(changes);
      applied += result.applied;
      const lastSeq = Number(changes[changes.length - 1].seq);
      if (Number.isFinite(lastSeq) && lastSeq > cursor) await deps.setCursor(lastSeq);
    }
    const nextCursor = Number(response.cursor);
    if (Number.isFinite(nextCursor) && nextCursor > deps.cursor()) await deps.setCursor(nextCursor);
    if (applied > 0) {
      await Promise.all([
        deps.bus.emit("tasks:changed"),
        deps.bus.emit("lists:changed"),
        deps.bus.emit("tags:changed"),
        deps.bus.emit("settings:changed"),
      ]);
    }
    if (!response.hasMore || changes.length === 0) break;
  }
  return applied;
}

export async function listDevices(deps: TransferDeps): Promise<Device[]> {
  const session = deps.session();
  if (!session) throw new Error("尚未登录同步账号");
  const rows = await withAuth(deps, (token) => createSyncApi(session.serverUrl).devices(token));
  return rows.map((row) => ({
    id: row.id,
    name: row.name,
    platform: row.platform,
    createdAt: row.createdAt,
    lastSeenAt: row.lastSeenAt,
    revoked: row.revoked,
    current: row.id === session.deviceId,
  }));
}

export async function revokeDevice(deps: TransferDeps, id: string): Promise<void> {
  const session = deps.session();
  if (!session) throw new Error("尚未登录同步账号");
  await withAuth(deps, (token) => createSyncApi(session.serverUrl).revokeDevice(token, id));
}