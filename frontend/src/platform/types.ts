// 平台适配层类型：所有页面只依赖此接口，不直接调用 Wails 绑定或 fetch。
import type * as model from "../../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js";
import type * as backup from "../../bindings/github.com/TaoJinGe/todo-flow/app/backup/models.js";
import type { Item as SettingItem } from "../../bindings/github.com/TaoJinGe/todo-flow/app/settings/models.js";
import type { AppInfo, BackupInfo } from "../../bindings/github.com/TaoJinGe/todo-flow/app/service/models.js";
import type { ReleaseInfo } from "../../bindings/github.com/TaoJinGe/todo-flow/app/update/models.js";
import type { Device } from "../../bindings/github.com/TaoJinGe/todo-flow/app/sync/models.js";

export type { SettingItem };

export interface PlatformAdapter {
  kind: "desktop" | "web";
  tasks: {
    list(query: model.TaskQuery): Promise<model.Task[]>;
    groups(query: model.TaskQuery): Promise<model.TaskGroup[]>;
    get(id: string): Promise<model.TaskDetail>;
    create(input: model.TaskInput): Promise<model.Task>;
    update(input: model.TaskInput): Promise<model.Task>;
    setStatus(id: string, done: boolean): Promise<model.Task>;
    remove(id: string): Promise<void>;
    bulkDelete(ids: string[]): Promise<void>;
    bulkRestore(ids: string[]): Promise<void>;
    restore(id: string): Promise<void>;
    emptyTrash(): Promise<number>;
    purge(id: string): Promise<void>;
    move(id: string, listId: string): Promise<void>;
    reorder(listId: string, ids: string[]): Promise<void>;
    duplicate(id: string): Promise<model.Task>;
    bulk(ids: string[], input: model.TaskInput): Promise<number>;
    addReminder(taskId: string, offsetMinutes: number, absolute: string): Promise<model.Reminder>;
    deleteReminder(id: string): Promise<void>;
    counts(): Promise<Record<string, number>>;
    search(keyword: string): Promise<model.Task[]>;
    trash(): Promise<model.Task[]>;
  };
  lists: {
    all(includeArchived: boolean): Promise<model.List[]>;
    create(input: model.ListInput): Promise<model.List>;
    update(input: model.ListInput): Promise<model.List>;
    remove(id: string): Promise<void>;
    removeWithTasks(id: string): Promise<number>;
    clearTasks(id: string): Promise<number>;
    reorder(ids: string[]): Promise<void>;
  };
  sections: {
    list(listId: string): Promise<model.TaskSection[]>;
    create(listId: string, name: string): Promise<model.TaskSection>;
    rename(id: string, name: string): Promise<model.TaskSection>;
    remove(id: string): Promise<void>;
    reorder(ids: string[]): Promise<void>;
  };
  tags: {
    all(): Promise<model.Tag[]>;
    create(input: model.TagInput): Promise<model.Tag>;
    update(input: model.TagInput): Promise<model.Tag>;
    remove(id: string): Promise<void>;
  };
  settings: {
    schema(): Promise<SettingItem[]>;
    all(): Promise<Record<string, string>>;
    setMany(values: Record<string, string>): Promise<void>;
    reset(keys: string[]): Promise<void>;
    resetAll(): Promise<void>;
  };
  habits: {
    list(date: string): Promise<model.Habit[]>;
    create(habit: model.Habit): Promise<model.Habit>;
    update(habit: model.Habit): Promise<model.Habit>;
    remove(id: string): Promise<void>;
    toggle(habitId: string, date: string): Promise<model.HabitLog>;
    log(habitId: string, date: string, count: number, note: string): Promise<model.HabitLog>;
    logs(habitId: string, from: string, to: string): Promise<model.HabitLog[]>;
  };
  focus: {
    save(session: model.FocusSession): Promise<model.FocusSession>;
    list(from: string, to: string): Promise<model.FocusSession[]>;
    remove(id: string): Promise<void>;
  };
  stats: {
    overview(): Promise<model.StatsOverview>;
    trend(days: number): Promise<model.TrendPoint[]>;
  };
  sync: {
    status(): Promise<model.SyncStatus>;
    login(serverUrl: string, email: string, password: string, deviceName: string): Promise<void>;
    register(serverUrl: string, email: string, password: string, deviceName: string): Promise<void>;
    logout(): Promise<void>;
    syncNow(): Promise<number>;
    devices(): Promise<Device[]>;
    revokeDevice(id: string): Promise<void>;
    testConnection(serverUrl: string): Promise<void>;
    setAutoSync(enabled: boolean, intervalSeconds: number): Promise<void>;
  };
  backup: {
    info(): Promise<BackupInfo>;
    backupNow(): Promise<string>;
    list(): Promise<backup.BackupFile[]>;
    restore(path: string): Promise<void>;
    verify(path: string): Promise<void>;
    exportTo(kind: string, path: string): Promise<number>;
    importFile(path: string, apply: boolean): Promise<backup.ImportResult>;
    integrity(): Promise<string>;
    diagnostics(): Promise<string>;
    openDir(): Promise<void>;
    clearCache(): Promise<number>;
  };
  update: {
    version(): Promise<string>;
    check(): Promise<ReleaseInfo>;
    download(): Promise<string>;
    install(path: string): Promise<void>;
    releasesPage(): Promise<void>;
    signatureAvailable(): Promise<boolean>;
  };
  desktop: {
    info(): Promise<AppInfo>;
    showWindow(): Promise<void>;
    hideWindow(): Promise<void>;
    quit(): Promise<void>;
    closeWindow(): Promise<void>;
    minimise(): Promise<void>;
    toggleMaximise(): Promise<void>;
    toggleFullscreen(): Promise<void>;
    openDataDir(): Promise<void>;
    openPath(path: string): Promise<void>;
    openUrl(url: string): Promise<void>;
    testNotification(): Promise<void>;
    notify(title: string, body: string): Promise<void>;
    openFocusFloating(): Promise<void>;
    closeFocusFloating(): Promise<void>;
    validateShortcut(accelerator: string): Promise<void>;
    registeredShortcuts(): Promise<Record<string, string>>;
    addAttachment(taskId: string): Promise<model.Attachment>;
    openAttachment(id: string): Promise<void>;
    deleteAttachment(id: string): Promise<void>;
    pickFolder(): Promise<string>;
    pickSaveFile(defaultName: string): Promise<string>;
    pickImportFile(): Promise<string>;
  };
  events: {
    on(name: string, callback: (data: any) => void): () => void;
    emit(name: string, data?: any): Promise<void>;
  };
}
