// 登录态持久化：token 与账号信息只写入 IndexedDB 的 meta 仓库。
import type { AuthResponse } from "./api";
import { createSyncApi, normalizeBaseUrl } from "./api";
import { metaGet, metaRemove, metaSet } from "./repo";

const SESSION_KEY = "web.session";

export interface WebSession {
  serverUrl: string;
  accessToken: string;
  refreshToken: string;
  deviceId: string;
  userId: string;
  email: string;
  deviceName: string;
}

/** 默认设备名：浏览器 + 平台标识，便于服务端设备列表区分。 */
export function defaultDeviceName(): string {
  const platform = typeof navigator !== "undefined" ? navigator.platform || "Web" : "Web";
  return `Todo Flow Web (${platform})`;
}

export async function loadSession(): Promise<WebSession | null> {
  const saved = await metaGet<WebSession | null>(SESSION_KEY, null);
  if (!saved || !saved.accessToken || !saved.serverUrl) return null;
  return saved;
}

export async function saveSession(session: WebSession): Promise<void> {
  await metaSet(SESSION_KEY, session);
}

export async function clearSession(): Promise<void> {
  await metaRemove(SESSION_KEY);
}

/** 用 refreshToken 换新 token，并写回本地登录态。 */
export async function refreshSession(session: WebSession): Promise<WebSession> {
  if (!session.refreshToken) throw new Error("登录凭据已失效，请重新登录");
  const api = createSyncApi(session.serverUrl);
  const tokens = await api.refresh(session.refreshToken);
  const next: WebSession = {
    ...session,
    accessToken: tokens.accessToken,
    refreshToken: tokens.refreshToken || session.refreshToken,
  };
  await saveSession(next);
  return next;
}

/** 把认证响应与用户输入归一化为本地登录态。 */
export function sessionFromAuth(
  serverUrl: string,
  email: string,
  deviceName: string,
  auth: AuthResponse,
): WebSession {
  return {
    serverUrl: normalizeBaseUrl(serverUrl),
    accessToken: auth.accessToken,
    refreshToken: auth.refreshToken ?? "",
    deviceId: auth.deviceId,
    userId: auth.user?.id ?? "",
    email: (auth.user?.email || email).trim(),
    deviceName: deviceName || defaultDeviceName(),
  };
}