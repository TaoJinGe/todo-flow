// 设置中心的分类元信息与 schema 辅助函数（纯函数，便于各分类视图复用）。
export const SECTION_ORDER = [
  "general",
  "launch",
  "window",
  "shortcuts",
  "appearance",
  "tasks",
  "datetime",
  "notifications",
  "focus",
  "sync",
  "data",
  "update",
  "about",
] as const;

export type SectionKey = (typeof SECTION_ORDER)[number];

/** schema 项（键、类型、默认值、作用域、分类、是否需要重启）。 */
export interface SettingMeta {
  key: string;
  type: string;
  default: string;
  scope: string;
  category: string;
  restart: boolean;
}

/** 下拉选项。 */
export interface SelectOption {
  value: string;
  label: string;
}

/** 多选项。 */
export interface MultiOption {
  value: string;
  label: string;
}

/** 只读信息行。 */
export interface InfoItem {
  label: string;
  value: string;
  mono?: boolean;
  hint?: string;
}

/** 同步账号表单提交内容。 */
export interface AccountPayload {
  mode: "login" | "register";
  serverUrl: string;
  email: string;
  password: string;
  deviceName: string;
}

/** 更新下载进度。 */
export interface UpdateProgress {
  percent: number;
  downloaded: number;
  total: number;
}

export const SECTION_ICONS: Record<SectionKey, string> = {
  general: "settings",
  launch: "play",
  window: "monitor",
  shortcuts: "focus",
  appearance: "sun",
  tasks: "check",
  datetime: "clock",
  notifications: "bell",
  focus: "coffee",
  sync: "refresh",
  data: "folder",
  update: "download",
  about: "info",
};

export function isSection(value: string): value is SectionKey {
  return (SECTION_ORDER as readonly string[]).includes(value);
}

/** 由设置键推导所属分类（键前缀与分类名一致）。 */
export function sectionForKey(key: string): SectionKey | "" {
  const dot = key.indexOf(".");
  const prefix = dot > 0 ? key.slice(0, dot) : key;
  return isSection(prefix) ? prefix : "";
}

/** 把 store 中的 schema 安全地收敛为本模块使用的结构。 */
export function schemaItems(schema: unknown): SettingMeta[] {
  if (!Array.isArray(schema)) return [];
  return schema as SettingMeta[];
}

export function keysForSection(schema: unknown, section: string): string[] {
  return schemaItems(schema)
    .filter((item) => item && item.category === section && item.key)
    .map((item) => item.key);
}

export function restartForKey(schema: unknown, key: string): boolean {
  return schemaItems(schema).some((item) => item && item.key === key && item.restart === true);
}