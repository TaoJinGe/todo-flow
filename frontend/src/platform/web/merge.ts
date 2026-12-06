// 远端变更合并决策（纯函数）：与 docs/sync-protocol.md 及 Go 端 apply 规则一致。

export interface LocalEntityState {
  updatedAt?: string;
  deletedAt?: string;
}

export interface RemoteEntityState {
  updatedAt?: string;
  deletedAt?: string;
  hard?: boolean;
}

export type MergeDecision = "apply-remote" | "keep-local";

/** 远端载荷是否墓碑。 */
export function isTombstone(state: RemoteEntityState | undefined): boolean {
  return Boolean(state && ((state.deletedAt ?? "") !== "" || state.hard === true));
}

/**
 * 合并规则：
 * 1. 本地没有记录 → 应用远端；
 * 2. 本地存在未推送变更 → 保留本地（避免覆盖用户刚做的修改）；
 * 3. 远端是硬删除墓碑 → 应用远端；
 * 4. 远端 updatedAt 更新 → 应用远端；
 * 5. 时间相同且远端是墓碑、本地不是 → 墓碑优先；
 * 6. 其余保留本地。
 */
export function decideMerge(
  local: LocalEntityState | undefined,
  remote: RemoteEntityState,
  hasPendingLocal: boolean,
): MergeDecision {
  if (!local) return "apply-remote";
  if (hasPendingLocal) return "keep-local";
  if (remote.hard === true) return "apply-remote";
  const localTime = local.updatedAt ?? "";
  const remoteTime = remote.updatedAt ?? "";
  if (remoteTime > localTime) return "apply-remote";
  if (remoteTime === localTime && isTombstone(remote) && (local.deletedAt ?? "") === "") {
    return "apply-remote";
  }
  return "keep-local";
}

/** 设置没有墓碑与版本时间，本地有未推送写入时保留本地。 */
export function decideSettingMerge(hasPendingLocal: boolean): MergeDecision {
  return hasPendingLocal ? "keep-local" : "apply-remote";
}