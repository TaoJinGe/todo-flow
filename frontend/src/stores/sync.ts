import { defineStore } from "pinia";
import { platform } from "../platform";
import type { Device, SyncStatus } from "../types";

/** 同步状态与账号操作。 */
export const useSyncStore = defineStore("sync", {
  state: () => ({
    status: {
      enabled: false,
      loggedIn: false,
      serverUrl: "",
      account: "",
      deviceName: "",
      lastSyncAt: "",
      pendingChanges: 0,
      state: "disabled",
      lastError: "",
    } as SyncStatus,
    devices: [] as Device[],
    busy: false,
  }),
  getters: {
    isLoggedIn(state): boolean {
      return state.status.loggedIn;
    },
    stateLabel(state): string {
      const map: Record<string, string> = {
        disabled: "sync.state.disabled",
        idle: "sync.state.idle",
        syncing: "sync.state.syncing",
        error: "sync.state.error",
      };
      return map[state.status.state] ?? "sync.state.idle";
    },
  },
  actions: {
    async load() {
      try {
        this.status = await platform.sync.status();
      } catch (err) {
        this.status.lastError = String(err);
      }
    },
    async syncNow() {
      if (this.busy) return;
      this.busy = true;
      try {
        await platform.sync.syncNow();
        await this.load();
      } finally {
        this.busy = false;
      }
    },
    async login(serverUrl: string, email: string, password: string, deviceName: string) {
      await platform.sync.login(serverUrl, email, password, deviceName);
      await this.load();
    },
    async register(serverUrl: string, email: string, password: string, deviceName: string) {
      await platform.sync.register(serverUrl, email, password, deviceName);
      await this.load();
    },
    async logout() {
      await platform.sync.logout();
      this.devices = [];
      await this.load();
    },
    async loadDevices() {
      if (!this.status.loggedIn) {
        this.devices = [];
        return;
      }
      this.devices = await platform.sync.devices();
    },
    async revokeDevice(id: string) {
      await platform.sync.revokeDevice(id);
      await this.loadDevices();
    },
    async testConnection(serverUrl: string) {
      await platform.sync.testConnection(serverUrl);
    },
    async setAutoSync(enabled: boolean, intervalSeconds: number) {
      await platform.sync.setAutoSync(enabled, intervalSeconds);
      await this.load();
    },
  },
});