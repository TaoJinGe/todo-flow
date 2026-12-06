// ID 与时间戳原语：本地记录统一使用 UTC RFC3339（秒精度）。

/** 生成 UUID；不支持 randomUUID 的环境回退到时间戳 + 随机数。 */
export function newId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  const random = Math.random().toString(16).slice(2, 10);
  return `${Date.now().toString(16)}-${random}-${Math.random().toString(16).slice(2, 10)}`;
}

/** 统一使用 UTC RFC3339（秒精度），与服务端和桌面端保持一致。 */
export function nowIso(): string {
  return new Date().toISOString().replace(/\.\d{3}Z$/, "Z");
}

/** 保证本地更新时间严格递增，避免同秒写入导致合并歧义。 */
export function nextTimestamp(previous: string): string {
  const now = nowIso();
  if (!previous) return now;
  if (now > previous) return now;
  const parsed = Date.parse(previous);
  const next = Number.isFinite(parsed) ? new Date(parsed + 1000) : new Date();
  return next.toISOString().replace(/\.\d{3}Z$/, "Z");
}