// WebSyncEngine：token、游标、outbox、push/pull、冲突采纳与自动同步。
import type { Device, SyncStatus } from "../../types";
import { LocalizedError } from "../../utils/errors";
import {
  createSyncApi,
  errorMessage,
  testServerConnection,
  type AuthResponse,
} from "./api";
import type { EventBus } from "./events";
import {
  metaGet,
  metaSet,
  nowIso,
  outboxCount,
} from "./repo";
import {
  listDevices,
  pullAll,
  pushAll,
  revokeDevice as revokeDeviceRequest,
  type TransferDeps,
} from "./sync_transfer";
import {
  clearSession,
  defaultDeviceName,
  loadSession,
  refreshSession,
  saveSession,
  sessionFromAuth,
  type WebSession,
} from "./session";
const AUTO_SYNC_MS = 60_000;
const WRITE_DEBOUNCE_MS = 2_000;
const MIN_BACKOFF_MS = 10_000;
const MAX_BACKOFF_MS = 300_000;
export class WebSyncEngine {
  private session: WebSession | null = null;
  private cursor = 0;
  private lastSyncAt = "";
  private autoEnabled = true;
  private intervalMs = AUTO_SYNC_MS;
  private state = "disabled";
  private lastError = "";
  private running = false;
  private booted: Promise<void> | null = null;
  private timer: number | null = null;
  private debounceTimer: number | null = null;
  private failures = 0;
  private networkBound = false;
  constructor(private readonly bus: EventBus) {}
  private async boot(): Promise<void> {
    this.attachNetwork();
    try {
      this.session = await loadSession();
      this.cursor = await metaGet("web.cursor", 0);
      this.lastSyncAt = await metaGet("web.lastSyncAt", "");
      this.autoEnabled = await metaGet("web.autoSync", true);
      this.intervalMs = await metaGet("web.intervalMs", AUTO_SYNC_MS);
    } catch (err) {
      this.lastError = errorMessage(err);
      return;
    }
    if (this.session) {
      this.state = this.offline ? "offline" : "idle";
      this.scheduleAuto(1000);
    }
  }
  private ensureBooted(): Promise<void> {
    if (!this.booted) this.booted = this.boot();
    return this.booted;
  }
  private get offline(): boolean {
    return typeof navigator !== "undefined" && navigator.onLine === false;
  }
  private attachNetwork(): void {
    if (this.networkBound || typeof window === "undefined") return;
    this.networkBound = true;
    window.addEventListener("online", () => {
      if (!this.session) return;
      this.failures = 0;
      if (this.state === "offline") this.state = "idle";
      void this.emitStatus();
      void this.syncNow().catch(() => undefined);
    });
    window.addEventListener("offline", () => {
      this.state = "offline";
      void this.emitStatus();
    });
  }
  async status(): Promise<SyncStatus> {
    await this.ensureBooted();
    let pending = 0;
    try {
      pending = await outboxCount();
    } catch {
      pending = 0;
    }
    const state = !this.session ? "disabled" : this.offline && this.state !== "syncing" ? "offline" : this.state;
    return {
      enabled: Boolean(this.session),
      loggedIn: Boolean(this.session),
      serverUrl: this.session?.serverUrl ?? "",
      account: this.session?.email ?? "",
      deviceName: this.session?.deviceName ?? "",
      lastSyncAt: this.lastSyncAt,
      pendingChanges: pending,
      state,
      lastError: this.lastError,
    };
  }
  private async emitStatus(): Promise<void> {
    const status = await this.status();
    await this.bus.emit("sync:status", status);
  }
  async testConnection(serverUrl: string): Promise<void> {
    await testServerConnection(serverUrl);
  }
  async login(serverUrl: string, email: string, password: string, deviceName: string): Promise<void> {
    await this.ensureBooted();
    if (!email.trim() || !password) throw new LocalizedError("invalidCredentials");
    const api = createSyncApi(serverUrl);
    const health = await api.health();
    if (health.status !== "ok") throw new LocalizedError("server");
    const auth = await api.login(email.trim(), password, deviceName.trim() || defaultDeviceName());
    await this.persist(serverUrl, email, deviceName, auth);
  }
  async register(serverUrl: string, email: string, password: string, deviceName: string): Promise<void> {
    await this.ensureBooted();
    if (!email.trim() || !password) throw new LocalizedError("invalidCredentials");
    if (password.length < 8) throw new LocalizedError("passwordTooShort");
    const api = createSyncApi(serverUrl);
    const health = await api.health();
    if (health.status !== "ok") throw new LocalizedError("server");
    const auth = await api.register(email.trim(), password, deviceName.trim() || defaultDeviceName());
    await this.persist(serverUrl, email, deviceName, auth);
  }
  private async persist(
    serverUrl: string,
    email: string,
    deviceName: string,
    auth: AuthResponse,
  ): Promise<void> {
    const next = sessionFromAuth(serverUrl, email, deviceName, auth);
    const sameAccount =
      this.session !== null &&
      this.session.serverUrl === next.serverUrl &&
      this.session.userId === next.userId;
    if (!sameAccount) {
      this.cursor = 0;
      this.lastSyncAt = "";
      await metaSet("web.cursor", 0);
      await metaSet("web.lastSyncAt", "");
    }
    this.session = next;
    await saveSession(next);
    this.state = this.offline ? "offline" : "idle";
    this.lastError = "";
    this.failures = 0;
    this.startAuto();
    await this.emitStatus();
    // 登录成功后立即 push 再 pull；失败交给自动同步重试。
    void this.syncNow().catch(() => undefined);
  }
  async logout(): Promise<void> {
    await this.ensureBooted();
    const current = this.session;
    if (current) {
      try {
        await createSyncApi(current.serverUrl).logout(current.accessToken);
      } catch {
        // 服务端不可达时仍清除本地登录态。
      }
    }
    this.session = null;
    await clearSession();
    this.stopAuto();
    this.state = "disabled";
    this.lastError = "";
    await this.emitStatus();
  }
  async devices(): Promise<Device[]> {
    await this.ensureBooted();
    return listDevices(this.transferDeps());
  }
  async revokeDevice(id: string): Promise<void> {
    await this.ensureBooted();
    await revokeDeviceRequest(this.transferDeps(), id);
  }
  private transferDeps(): TransferDeps {
    return {
      session: () => this.session,
      setSession: (session) => {
        this.session = session;
      },
      refresh: (session) => refreshSession(session),
      cursor: () => this.cursor,
      setCursor: async (cursor) => {
        this.cursor = cursor;
        await metaSet("web.cursor", cursor);
      },
      bus: this.bus,
    };
  }
  async setAutoSync(enabled: boolean, intervalSeconds: number): Promise<void> {
    await this.ensureBooted();
    this.autoEnabled = enabled;
    this.intervalMs = Math.max(30, intervalSeconds || AUTO_SYNC_MS / 1000) * 1000;
    await metaSet("web.autoSync", enabled);
    await metaSet("web.intervalMs", this.intervalMs);
    if (enabled) this.startAuto();
    else this.stopAuto();
    await this.emitStatus();
  }
  /** 本地写操作后 2 秒防抖同步。 */
  notifyWrite(): void {
    if (!this.session || !this.autoEnabled || typeof window === "undefined") return;
    if (this.debounceTimer !== null) window.clearTimeout(this.debounceTimer);
    this.debounceTimer = window.setTimeout(() => {
      this.debounceTimer = null;
      void this.syncNow().catch(() => undefined);
    }, WRITE_DEBOUNCE_MS);
  }
  private startAuto(): void {
    this.scheduleAuto(this.intervalMs);
  }
  private stopAuto(): void {
    if (this.timer !== null && typeof window !== "undefined") window.clearTimeout(this.timer);
    this.timer = null;
    if (this.debounceTimer !== null && typeof window !== "undefined") window.clearTimeout(this.debounceTimer);
    this.debounceTimer = null;
  }
  private scheduleAuto(delayMs: number): void {
    if (typeof window === "undefined") return;
    if (this.timer !== null) window.clearTimeout(this.timer);
    this.timer = null;
    if (!this.session || !this.autoEnabled) return;
    this.timer = window.setTimeout(() => {
      this.timer = null;
      void this.syncNow().catch(() => undefined);
    }, Math.max(1000, delayMs));
  }
  async syncNow(): Promise<number> {
    await this.ensureBooted();
    if (!this.session) throw new LocalizedError("notLoggedIn");
    if (this.running) return 0;
    if (this.offline) {
      this.state = "offline";
      await this.emitStatus();
      throw new LocalizedError("offline");
    }
    this.running = true;
    this.state = "syncing";
    this.lastError = "";
    await this.emitStatus();
    try {
      const pushed = await pushAll(this.transferDeps());
      const pulled = await pullAll(this.transferDeps());
      this.lastSyncAt = nowIso();
      await metaSet("web.lastSyncAt", this.lastSyncAt);
      this.failures = 0;
      this.state = "idle";
      await this.emitStatus();
      this.scheduleAuto(this.intervalMs);
      return pushed + pulled;
    } catch (err) {
      this.failures += 1;
      this.lastError = errorMessage(err);
      this.state = this.offline ? "offline" : "error";
      await this.emitStatus();
      const backoff = Math.min(MAX_BACKOFF_MS, MIN_BACKOFF_MS * 2 ** Math.min(this.failures - 1, 5));
      this.scheduleAuto(backoff);
      throw err;
    } finally {
      this.running = false;
    }
  }
}
export { AUTO_SYNC_MS };