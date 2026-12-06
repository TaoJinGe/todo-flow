// Web 端设置 schema：由 tools/gen-web-schema 从 app/settings/schema.go 生成的只读 JSON 镜像。
import raw from "./settings-schema.json";
import type { SettingItem } from "../types";

/** 桌面专属分类，Web 端不展示、不加载对应入口。 */
export const WEB_HIDDEN_CATEGORIES = ["launch", "window", "shortcuts", "data", "update"] as const;

export type HiddenCategory = (typeof WEB_HIDDEN_CATEGORIES)[number];

const items = raw as unknown as SettingItem[];

/** Web 可用的设置项（过滤掉桌面专属分类）。 */
export function webSettingsSchema(): SettingItem[] {
  const hidden = new Set<string>(WEB_HIDDEN_CATEGORIES);
  return items.filter((item) => !hidden.has(item.category));
}

/** 键 → 默认值。 */
export function settingDefaults(): Record<string, string> {
  const defaults: Record<string, string> = {};
  for (const item of items) defaults[item.key] = item.default;
  return defaults;
}

/** 键 → 作用域（local / synced）。 */
export function settingScopes(): Record<string, string> {
  const scopes: Record<string, string> = {};
  for (const item of items) scopes[item.key] = item.scope;
  return scopes;
}

export function isKnownSetting(key: string): boolean {
  return items.some((item) => item.key === key);
}

export function isSyncedSetting(key: string): boolean {
  return items.some((item) => item.key === key && item.scope === "synced");
}