// 桌面端适配器：包装 Wails 生成的绑定，页面不直接接触绑定细节。
import { Events } from "@wailsio/runtime";
import type * as model from "../../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js";
import {
  BackupService,
  DesktopService,
  FocusService,
  HabitService,
  ListService,
  SettingsService,
  StatsService,
  SyncService,
  TagService,
  TaskService,
  UpdateService,
} from "../../bindings/github.com/TaoJinGe/todo-flow/app/service/index.js";
import type { PlatformAdapter, SettingItem } from "./types";

export function isDesktopRuntime(): boolean {
  if (typeof window === "undefined") return false;
  // Wails 宿主在页面脚本执行后会异步注入 _wails.environment，不能在模块初始化时只读它。
  // 同步判据：WebView2 暴露 window.chrome.webview；macOS/Linux WebKit 暴露 messageHandlers。
  const host = window as unknown as {
    chrome?: { webview?: unknown };
    webkit?: { messageHandlers?: unknown };
    _wails?: { environment?: { OS?: string; Arch?: string } };
  };
  if (host.chrome?.webview) return true;
  if (host.webkit?.messageHandlers) return true;
  if (window.location.hostname === "wails.localhost") return true;
  const environment = host._wails?.environment;
  return Boolean(environment && (environment.OS || environment.Arch));
}

/** 绑定层对切片返回值可能给出 null，统一归一化为空数组。 */
async function listOf<T>(promise: Promise<T[] | null>): Promise<T[]> {
  return (await promise) ?? [];
}

/** 绑定层对 map 返回值可能给出 null 与 undefined，统一归一化。 */
async function stringMap(promise: Promise<{ [key: string]: string | undefined } | null>): Promise<Record<string, string>> {
  const value = (await promise) ?? {};
  const out: Record<string, string> = {};
  for (const [key, item] of Object.entries(value)) {
    if (item !== undefined) out[key] = item;
  }
  return out;
}

export const desktopAdapter: PlatformAdapter = {
  kind: "desktop",
  tasks: {
    list: (q: model.TaskQuery) => listOf(TaskService.List(q)),
    groups: (q: model.TaskQuery) => listOf(TaskService.Groups(q)),
    get: async (id: string) => {
      const detail = await TaskService.Get(id);
      if (!detail) throw new Error("任务不存在");
      return detail;
    },
    create: (input: model.TaskInput) => TaskService.Create(input),
    update: (input: model.TaskInput) => TaskService.Update(input),
    setStatus: (id: string, done: boolean) => TaskService.SetStatus(id, done),
    remove: (id: string) => TaskService.Delete(id),
    bulkDelete: (ids: string[]) => TaskService.BulkDelete(ids),
    bulkRestore: (ids: string[]) => TaskService.BulkRestore(ids),
    restore: (id: string) => TaskService.Restore(id),
    emptyTrash: () => TaskService.EmptyTrash(),
    purge: (id: string) => TaskService.Purge(id),
    move: (id: string, listId: string) => TaskService.Move(id, listId),
    reorder: (listId: string, ids: string[]) => TaskService.Reorder(listId, ids),
    duplicate: (id: string) => TaskService.Duplicate(id),
    bulk: (ids: string[], input: model.TaskInput) => TaskService.Bulk(ids, input),
    addReminder: (taskId: string, offsetMinutes: number, absolute: string) =>
      TaskService.AddReminder(taskId, offsetMinutes, absolute),
    deleteReminder: (id: string) => TaskService.DeleteReminder(id),
    counts: async () => {
      const value = (await TaskService.Counts()) ?? {};
      const out: Record<string, number> = {};
      for (const [key, item] of Object.entries(value)) out[key] = Number(item ?? 0);
      return out;
    },
    search: (keyword: string) => listOf(TaskService.Search(keyword)),
    trash: () => listOf(TaskService.Trash()),
  },
  lists: {
    all: (includeArchived: boolean) => listOf(ListService.All(includeArchived)),
    create: (input: model.ListInput) => ListService.Create(input),
    update: (input: model.ListInput) => ListService.Update(input),
    remove: (id: string) => ListService.Delete(id),
    removeWithTasks: (id: string) => ListService.DeleteWithTasks(id),
    clearTasks: (id: string) => ListService.ClearTasks(id),
    reorder: (ids: string[]) => ListService.Reorder(ids),
  },
  sections: {
    list: (listId: string) => listOf(TaskService.Sections(listId)),
    create: (listId: string, name: string) => TaskService.CreateSection(listId, name),
    rename: (id: string, name: string) => TaskService.RenameSection(id, name),
    remove: (id: string) => TaskService.DeleteSection(id),
    reorder: (ids: string[]) => TaskService.ReorderSections(ids),
  },
  tags: {
    all: () => listOf(TagService.All()),
    create: (input: model.TagInput) => TagService.Create(input),
    update: (input: model.TagInput) => TagService.Update(input),
    remove: (id: string) => TagService.Delete(id),
  },
  settings: {
    schema: async () => ((await SettingsService.Schema()) ?? []) as SettingItem[],
    all: () => stringMap(SettingsService.All()),
    setMany: (values: Record<string, string>) => SettingsService.SetMany(values),
    reset: (keys: string[]) => SettingsService.Reset(keys),
    resetAll: () => SettingsService.ResetAll(),
  },
  habits: {
    list: (date: string) => listOf(HabitService.List(date)),
    create: (habit: model.Habit) => HabitService.Create(habit),
    update: (habit: model.Habit) => HabitService.Update(habit),
    remove: (id: string) => HabitService.Delete(id),
    toggle: (habitId: string, date: string) => HabitService.Toggle(habitId, date),
    log: (habitId: string, date: string, count: number, note: string) =>
      HabitService.Log(habitId, date, count, note),
    logs: (habitId: string, from: string, to: string) => listOf(HabitService.Logs(habitId, from, to)),
  },
  focus: {
    save: (session: model.FocusSession) => FocusService.Save(session),
    list: (from: string, to: string) => listOf(FocusService.List(from, to)),
    remove: (id: string) => FocusService.Delete(id),
  },
  stats: {
    overview: () => StatsService.Overview(),
    trend: (days: number) => listOf(StatsService.Trend(days)),
  },
  sync: {
    status: () => SyncService.Status(),
    login: (serverUrl, email, password, deviceName) =>
      SyncService.Login(serverUrl, email, password, deviceName),
    register: (serverUrl, email, password, deviceName) =>
      SyncService.Register(serverUrl, email, password, deviceName),
    logout: () => SyncService.Logout(),
    syncNow: () => SyncService.SyncNow(),
    devices: () => listOf(SyncService.Devices()),
    revokeDevice: (id: string) => SyncService.RevokeDevice(id),
    testConnection: (serverUrl: string) => SyncService.TestConnection(serverUrl),
    setAutoSync: (enabled: boolean, intervalSeconds: number) =>
      SyncService.SetAutoSync(enabled, intervalSeconds),
  },
  backup: {
    info: () => BackupService.Info(),
    backupNow: () => BackupService.BackupNow(),
    list: () => listOf(BackupService.ListBackups()),
    restore: (path: string) => BackupService.RestoreBackup(path),
    verify: (path: string) => BackupService.VerifyBackup(path),
    exportTo: (kind: string, path: string) => BackupService.ExportTo(kind, path),
    importFile: (path: string, apply: boolean) => BackupService.ImportFile(path, apply),
    integrity: () => BackupService.IntegrityCheck(),
    diagnostics: () => BackupService.Diagnostics(),
    openDir: () => BackupService.OpenBackupDir(),
    clearCache: () => BackupService.ClearCache(),
  },
  update: {
    version: () => UpdateService.Version(),
    check: () => UpdateService.Check(),
    download: () => UpdateService.DownloadLatest(),
    install: (path: string) => UpdateService.Install(path),
    releasesPage: () => UpdateService.OpenReleasesPage(),
    signatureAvailable: async () => UpdateService.SignatureAvailable(),
  },
  desktop: {
    info: () => DesktopService.Info(),
    showWindow: () => DesktopService.ShowWindow(),
    hideWindow: () => DesktopService.HideWindow(),
    quit: () => DesktopService.Quit(),
    closeWindow: () => DesktopService.CloseWindow(),
    minimise: () => DesktopService.Minimise(),
    toggleMaximise: () => DesktopService.ToggleMaximise(),
    toggleFullscreen: () => DesktopService.ToggleFullscreen(),
    openDataDir: () => DesktopService.OpenDataDir(),
    openPath: (path: string) => DesktopService.OpenPath(path),
    openUrl: (url: string) => DesktopService.OpenURL(url),
    testNotification: () => DesktopService.TestNotification(),
    notify: async (title: string, body: string) => DesktopService.Notify(title, body),
    openFocusFloating: async () => DesktopService.OpenFocusFloating(),
    closeFocusFloating: async () => DesktopService.CloseFocusFloating(),
    validateShortcut: (accelerator: string) => DesktopService.ValidateShortcut(accelerator),
    registeredShortcuts: () => stringMap(DesktopService.RegisteredShortcuts()),
    addAttachment: (taskId: string) => DesktopService.AddAttachment(taskId),
    openAttachment: (id: string) => DesktopService.OpenAttachment(id),
    deleteAttachment: (id: string) => DesktopService.DeleteAttachment(id),
    pickFolder: () => DesktopService.PickFolder(),
    pickSaveFile: (defaultName: string) => DesktopService.PickSaveFile(defaultName),
    pickImportFile: () => DesktopService.PickImportFile(),
  },
  events: {
    // Wails v3 的回调参数是 WailsEvent（{name,data}），这里统一解包为 data，
    // 使桌面与 Web 适配器对上层保持同一签名。
    on: (name: string, callback: (data: any) => void) =>
      Events.On(name, (event: { data?: unknown }) => callback(event?.data)),
    emit: async (name: string, data?: any) => {
      await Events.Emit(name, data);
    },
  },
};

export type { SettingItem };