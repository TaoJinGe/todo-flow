// Web 平台适配器：组合各业务模块，实现 PlatformAdapter 契约。
import type { PlatformAdapter, SettingItem } from "../types";
import { allLists, allTags, createCatalogMethods } from "./catalog";
import { createWebDesktop, WEB_UNSUPPORTED } from "./desktop";
import { LocalizedError } from "../../utils/errors";
import { createEventBus } from "./events";
import { createFocusMethods } from "./focus";
import { createHabitMethods } from "./habits";
import { onLocalWrite, readStoredSettings, deleteSettings, writeSettings } from "./repo";
import {
  isKnownSetting,
  isSyncedSetting,
  settingDefaults,
  webSettingsSchema,
} from "./schema";
import { createStatsMethods } from "./stats";
import { WebSyncEngine } from "./sync";
import { createTaskMethods } from "./tasks";
import { createSection, listSections, removeSection, renameSection, reorderSections } from "./sections";

function unsupported<T>(): Promise<T> {
  return Promise.reject(new LocalizedError("webUnsupported"));
}

function validateSettingValue(type: string, value: string): void {
  if (type === "boolean" && value !== "true" && value !== "false") {
    throw new Error("需要 true 或 false");
  }
  if (type === "number" && (value.trim() === "" || !Number.isFinite(Number(value)))) {
    throw new Error("需要数字");
  }
  if (type === "json") {
    try {
      JSON.parse(value);
    } catch {
      throw new Error("需要合法 JSON");
    }
  }
}

function createSettingsMethods(engine: WebSyncEngine): PlatformAdapter["settings"] {
  return {
    schema: async () => webSettingsSchema() as SettingItem[],
    all: async () => {
      const defaults = settingDefaults();
      const stored = await readStoredSettings();
      const out: Record<string, string> = {};
      for (const key of Object.keys(defaults)) {
        out[key] = isKnownSetting(key) && stored[key] !== undefined ? stored[key] : defaults[key];
      }
      return out;
    },
    setMany: async (values: Record<string, string>) => {
      const schema = webSettingsSchema();
      const known = new Map(schema.map((item) => [item.key, item]));
      for (const [key, value] of Object.entries(values)) {
        const item = known.get(key);
        if (!item) throw new Error(`未知设置项: ${key}`);
        validateSettingValue(item.type, value);
      }
      await writeSettings(values, isSyncedSetting);
      if (values["sync.autoSync"] !== undefined || values["sync.intervalSeconds"] !== undefined) {
        const current = await readStoredSettings();
        const defaults = settingDefaults();
        const enabled = (current["sync.autoSync"] ?? defaults["sync.autoSync"] ?? "true") !== "false";
        // 浏览器端固定 60 秒自动同步，忽略桌面端的可配置间隔。
        await engine.setAutoSync(enabled, 60);
      }
    },
    reset: async (keys: string[]) => {
      const known = keys.filter(isKnownSetting);
      if (known.length === 0) return;
      await deleteSettings(known);
      const defaults = settingDefaults();
      const values: Record<string, string> = {};
      for (const key of known) values[key] = defaults[key] ?? "";
      await writeSettings(values, isSyncedSetting);
    },
    resetAll: async () => {
      const defaults = settingDefaults();
      const keys = Object.keys(defaults);
      await deleteSettings(keys);
      await writeSettings(defaults, isSyncedSetting);
    },
  };
}

function createBackupMethods(): PlatformAdapter["backup"] {
  const methods = {
    info: () => unsupported(),
    backupNow: () => unsupported(),
    list: () => unsupported(),
    restore: () => unsupported(),
    verify: () => unsupported(),
    exportTo: () => unsupported(),
    importFile: () => unsupported(),
    integrity: () => unsupported(),
    diagnostics: () => unsupported(),
    openDir: () => unsupported(),
    clearCache: () => unsupported(),
  };
  return methods as unknown as PlatformAdapter["backup"];
}

function createUpdateMethods(): PlatformAdapter["update"] {
  const methods = {
    version: () => unsupported(),
    check: () => unsupported(),
    download: () => unsupported(),
    install: () => unsupported(),
    releasesPage: () => unsupported(),
    signatureAvailable: () => unsupported(),
  };
  return methods as unknown as PlatformAdapter["update"];
}

/** 创建 Web 平台适配器（浏览器内本地优先客户端）。 */
export function createWebAdapter(): PlatformAdapter {
  const bus = createEventBus();
  const engine = new WebSyncEngine(bus);
  onLocalWrite(() => engine.notifyWrite());
  const catalog = createCatalogMethods();
  return {
    kind: "web",
    tasks: createTaskMethods(),
    lists: {
      all: (includeArchived) => allLists(includeArchived),
      create: catalog.lists.create,
      update: catalog.lists.update,
      remove: catalog.lists.remove,
      removeWithTasks: catalog.lists.removeWithTasks,
      clearTasks: catalog.lists.clearTasks,
      reorder: catalog.lists.reorder,
    },
    sections: {
      list: (listId) => listSections(listId),
      create: (listId, name) => createSection(listId, name),
      rename: (id, name) => renameSection(id, name),
      remove: (id) => removeSection(id),
      reorder: (ids) => reorderSections(ids),
    },
    tags: {
      all: () => allTags(),
      create: catalog.tags.create,
      update: catalog.tags.update,
      remove: catalog.tags.remove,
    },
    settings: createSettingsMethods(engine),
    habits: createHabitMethods(),
    focus: createFocusMethods(),
    stats: createStatsMethods(),
    sync: {
      status: () => engine.status(),
      login: (serverUrl, email, password, deviceName) => engine.login(serverUrl, email, password, deviceName),
      register: (serverUrl, email, password, deviceName) =>
        engine.register(serverUrl, email, password, deviceName),
      logout: () => engine.logout(),
      syncNow: () => engine.syncNow(),
      devices: () => engine.devices(),
      revokeDevice: (id) => engine.revokeDevice(id),
      testConnection: (serverUrl) => engine.testConnection(serverUrl),
      setAutoSync: (enabled, intervalSeconds) => engine.setAutoSync(enabled, intervalSeconds),
    },
    backup: createBackupMethods(),
    update: createUpdateMethods(),
    desktop: createWebDesktop(),
    events: bus,
  };
}