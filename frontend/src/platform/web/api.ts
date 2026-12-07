// Web 端同步服务 HTTP 封装：只依赖 fetch，不引入第三方库。
// 对应服务端 server/internal/httpapi 的认证、同步与设备接口。
import { LocalizedError } from "../../utils/errors";

export interface AuthUser {
  id: string;
  email: string;
}

export interface AuthResponse {
  accessToken: string;
  refreshToken?: string;
  user: AuthUser;
  deviceId: string;
}

export interface HealthResponse {
  status: string;
  version: string;
}

export type SyncEntity =
  | "task"
  | "list"
  | "tag"
  | "reminder"
  | "habit"
  | "habit_log"
  | "focus_session"
  | "setting"
  | "task_section";

export interface MutationPayload {
  mutationId: string;
  entity: SyncEntity;
  entityId: string;
  op: "upsert" | "delete";
  payload: Record<string, unknown>;
  updatedAt: string;
}

export interface PushResult {
  mutationId: string;
  status: "applied" | "conflict" | "duplicate" | "ignored";
  seq?: number;
  serverPayload?: Record<string, unknown>;
}

export interface PushResponse {
  results: PushResult[];
  cursor: number;
}

export interface RemoteChange {
  seq: number;
  entity: SyncEntity;
  entityId: string;
  op: string;
  payload: Record<string, unknown>;
}

export interface PullResponse {
  changes: RemoteChange[];
  cursor: number;
  hasMore: boolean;
}

export interface DeviceInfo {
  id: string;
  name: string;
  platform: string;
  createdAt: string;
  lastSeenAt: string;
  revoked: boolean;
  current?: boolean;
}

/** 服务端返回的结构化错误。 */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

/** 去掉末尾斜杠并校验协议；空地址给出明确提示。 */
export function normalizeBaseUrl(raw: string): string {
  const trimmed = String(raw ?? "").trim().replace(/\/+$/, "");
  if (!trimmed) throw new LocalizedError("invalidServer");
  if (!/^https?:\/\//i.test(trimmed) || !/^https?:\/\/[^/\s]+/i.test(trimmed)) {
    throw new LocalizedError("invalidServer");
  }
  return trimmed;
}

async function readError(response: Response): Promise<Error> {
  if (response.status === 401) return new LocalizedError("unauthorized");
  if (response.status === 429) return new LocalizedError("rateLimited");
  if (response.status >= 500) return new LocalizedError("server");
  let code = `http_${response.status}`;
  let message = `同步服务返回错误（HTTP ${response.status}）`;
  try {
    const body = (await response.json()) as { error?: { code?: string; message?: string } };
    if (body?.error) {
      code = body.error.code || code;
      message = body.error.message || message;
    }
  } catch {
    // 非 JSON 错误体沿用状态码提示。
  }
  return new ApiError(response.status, code, message);
}

async function request<T>(base: string, path: string, init: RequestInit = {}, token = ""): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body !== undefined) headers.set("Content-Type", "application/json");
  headers.set("Accept", "application/json");
  if (token) headers.set("Authorization", `Bearer ${token}`);
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 20000);
  let response: Response;
  try {
    response = await fetch(`${base}${path}`, { ...init, headers, signal: controller.signal });
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") {
      throw new LocalizedError("timeout");
    }
    throw new LocalizedError("network");
  } finally {
    clearTimeout(timer);
  }
  if (!response.ok) throw await readError(response);
  if (response.status === 204) return undefined as T;
  const text = await response.text();
  if (!text) return undefined as T;
  return JSON.parse(text) as T;
}

/** 把任意异常转为可展示文本。 */
export function errorMessage(err: unknown): string {
  if (typeof err === "string") return err;
  if (err && typeof err === "object" && "message" in err) {
    return String((err as { message: unknown }).message);
  }
  return String(err ?? "未知错误");
}

export interface SyncApi {
  health(): Promise<HealthResponse>;
  login(email: string, password: string, deviceName: string): Promise<AuthResponse>;
  register(email: string, password: string, deviceName: string): Promise<AuthResponse>;
  logout(token: string): Promise<void>;
  refresh(refreshToken: string): Promise<{ accessToken: string; refreshToken: string }>;
  push(
    token: string,
    deviceId: string,
    mutations: MutationPayload[],
  ): Promise<PushResponse>;
  pull(token: string, since: number, limit: number): Promise<PullResponse>;
  devices(token: string): Promise<DeviceInfo[]>;
  revokeDevice(token: string, id: string): Promise<void>;
}

/** 创建绑定到固定服务器地址的 API 客户端。 */
export function createSyncApi(serverUrl: string): SyncApi {
  const base = normalizeBaseUrl(serverUrl);
  return {
    health: () => request<HealthResponse>(base, "/api/health"),
    login: (email, password, deviceName) =>
      request<AuthResponse>(base, "/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password, deviceName, platform: "web" }),
      }),
    register: (email, password, deviceName) =>
      request<AuthResponse>(base, "/api/auth/register", {
        method: "POST",
        body: JSON.stringify({ email, password, deviceName, platform: "web" }),
      }),
    logout: (token) => request<void>(base, "/api/auth/logout", { method: "POST" }, token),
    refresh: (refreshToken) =>
      request<{ accessToken: string; refreshToken: string }>(base, "/api/auth/refresh", {
        method: "POST",
        body: JSON.stringify({ refreshToken }),
      }),
    push: (token, deviceId, mutations) =>
      request<PushResponse>(
        base,
        "/api/sync/push",
        { method: "POST", body: JSON.stringify({ deviceId, mutations }) },
        token,
      ),
    pull: (token, since, limit) =>
      request<PullResponse>(base, `/api/sync/pull?since=${since}&limit=${limit}`, {}, token),
    devices: async (token) => {
      const body = await request<{ devices?: DeviceInfo[] }>(base, "/api/devices", {}, token);
      return body?.devices ?? [];
    },
    revokeDevice: (token, id) =>
      request<void>(base, `/api/devices/${encodeURIComponent(id)}`, { method: "DELETE" }, token),
  };
}

/** 检查服务器地址是否可用（GET /api/health）。 */
export async function testServerConnection(raw: string): Promise<HealthResponse> {
  const api = createSyncApi(raw);
  const health = await api.health();
  if (health?.status !== "ok") throw new LocalizedError("server");
  return health;
}