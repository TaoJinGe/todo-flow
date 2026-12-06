import { defineStore } from "pinia";
import { platform } from "../platform";
import type { SettingItem } from "../platform/types";

/** 设置中心唯一数据源：schema 来自 Go 端，值来自数据库。 */
export const useSettingsStore = defineStore("settings", {
  state: () => ({
    schema: [] as SettingItem[],
    values: {} as Record<string, string>,
    loaded: false,
    error: "",
  }),
  getters: {
    language(state): string {
      return state.values["general.language"] || "zh-CN";
    },
    themeMode(state): string {
      return state.values["appearance.theme"] || "system";
    },
    accent(state): string {
      return state.values["appearance.accent"] || "#3b82f6";
    },
    fontSize(state): number {
      return Number(state.values["appearance.fontSize"] || "14") || 14;
    },
    zoom(state): number {
      return Number(state.values["appearance.zoom"] || "1") || 1;
    },
    density(state): string {
      return state.values["appearance.density"] || "normal";
    },
    boardColumnWidth(state): number {
      return Number(state.values["appearance.boardColumnWidth"] || "300") || 300;
    },
    cardFields(state): string[] {
      try {
        const parsed = JSON.parse(state.values["appearance.cardFields"] || "[]");
        return Array.isArray(parsed) ? parsed.map(String) : [];
      } catch {
        return [];
      }
    },
    showTaskCounts(state): boolean {
      return state.values["appearance.showTaskCounts"] !== "false";
    },
    showCompleted(state): boolean {
      return state.values["appearance.showCompleted"] !== "false";
    },
    animations(state): boolean {
      return state.values["appearance.animations"] !== "false";
    },
    naturalLanguage(state): boolean {
      return state.values["tasks.naturalLanguage"] !== "false";
    },
    confirmDelete(state): boolean {
      return state.values["tasks.confirmDelete"] !== "false";
    },
    defaultView(state): string {
      return state.values["general.defaultView"] || "board";
    },
  },
  actions: {
    async load() {
      try {
        const [schema, values] = await Promise.all([platform.settings.schema(), platform.settings.all()]);
        this.schema = schema;
        this.values = values;
        this.loaded = true;
        this.error = "";
      } catch (err) {
        this.error = errorText(err);
      }
    },
    bool(key: string): boolean {
      return this.values[key] === "true";
    },
    num(key: string): number {
      const n = Number(this.values[key]);
      return Number.isFinite(n) ? n : 0;
    },
    json<T>(key: string, fallback: T): T {
      try {
        return JSON.parse(this.values[key] ?? "") as T;
      } catch {
        return fallback;
      }
    },
    defaultValue(key: string): string {
      return this.schema.find((item) => item.key === key)?.default ?? "";
    },
    async set(key: string, value: string) {
      await this.setMany({ [key]: value });
    },
    async setMany(values: Record<string, string>) {
      await platform.settings.setMany(values);
      this.values = { ...this.values, ...values };
    },
    async reset(keys: string[]) {
      await platform.settings.reset(keys);
      await this.load();
    },
    async resetAll() {
      await platform.settings.resetAll();
      await this.load();
    },
    applyPlatformEffects() {
      const root = document.documentElement;
      root.style.setProperty("--accent", this.accent);
      root.style.setProperty("--font-size-base", `${this.fontSize}px`);
      root.dataset.density = this.density;
      root.dataset.animations = this.animations ? "on" : "off";
      document.documentElement.style.zoom = String(this.zoom);
    },
  },
});

/** 把未知异常转换为可展示文本。 */
export function errorText(err: unknown): string {
  if (typeof err === "string") return err;
  if (err && typeof err === "object" && "message" in err) {
    return String((err as { message: unknown }).message);
  }
  return String(err ?? "未知错误");
}