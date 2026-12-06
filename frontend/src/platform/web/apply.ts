// 拉取变更的本地应用：按合并规则写入 IndexedDB，且不回写 outbox。
import type { RemoteChange, SyncEntity } from "./api";
import { decideMerge, decideSettingMerge } from "./merge";
import { applyRemoteChange, getLocalEntity, pendingEntityKeys } from "./repo";

export interface ApplyResult {
  applied: number;
  touched: Set<SyncEntity>;
}

interface EntitySnapshot {
  updatedAt?: unknown;
  deletedAt?: unknown;
  hard?: unknown;
  key?: unknown;
}

function snapshotOf(payload: Record<string, unknown>): EntitySnapshot {
  return payload as EntitySnapshot;
}

function text(value: unknown): string {
  return typeof value === "string" ? value : "";
}

/** 依次应用远端变更，返回应用条数与涉及实体类型。 */
export async function applyRemoteChanges(changes: RemoteChange[]): Promise<ApplyResult> {
  const touched = new Set<SyncEntity>();
  if (changes.length === 0) return { applied: 0, touched };
  const pending = await pendingEntityKeys();
  let applied = 0;
  for (const change of changes) {
    const entity = change.entity;
    const entityId = change.entityId;
    const payload = change.payload ?? {};
    const key = `${entity}:${entityId}`;
    if (entity === "setting") {
      if (decideSettingMerge(pending.has(key)) === "keep-local") continue;
      await applyRemoteChange(entity, entityId, payload);
      touched.add(entity);
      applied += 1;
      continue;
    }
    const local = await getLocalEntity(entity, entityId);
    const remote = snapshotOf(payload);
    const decision = decideMerge(
      local
        ? {
            updatedAt: text(local.updatedAt),
            deletedAt: text(local.deletedAt),
          }
        : undefined,
      {
        updatedAt: text(remote.updatedAt),
        deletedAt: text(remote.deletedAt),
        hard: remote.hard === true,
      },
      pending.has(key),
    );
    if (decision === "keep-local") continue;
    await applyRemoteChange(entity, entityId, payload);
    touched.add(entity);
    applied += 1;
  }
  return { applied, touched };
}