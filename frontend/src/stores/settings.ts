import { defineStore } from "pinia";
import { platform } from "../platform";
import type { SettingItem } from "../platform/types";
import { i18n } from "../i18n";
import { isLocalizedError } from "../utils/errors";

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
      return Number(state.values["appearance.boardColumnWidth"] || "320") || 320;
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
      // 立即套用字号/主题等视觉设置，不等后端广播事件回来
      this.applyPlatformEffects();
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
      // 全局字号缩放：以 14px 为基准，所有写死 px 的字号都按这个比例放大/缩小
      root.style.setProperty("--fs-scale", String(this.fontSize / 14));
      root.dataset.density = this.density;
      root.dataset.animations = this.animations ? "on" : "off";
      document.documentElement.style.zoom = String(this.zoom);
    },
  },
});

/** 把未知异常转换为可展示文本。 */
export function errorText(err: unknown): string {
  const globalI18n = i18n.global as unknown as {
    t: (key: string, params?: Record<string, unknown>) => string;
    te: (key: string) => boolean;
  };
  if (isLocalizedError(err)) {
    const webKey = `web.${err.code}`;
    const errorKey = `errors.${err.code}`;
    if (globalI18n.te(errorKey)) return globalI18n.t(errorKey, err.params);
    if (globalI18n.te(webKey)) return globalI18n.t(webKey, err.params);
    return err.code;
  }
  if (err && typeof err === "object" && "status" in err) {
    const status = Number((err as { status: unknown }).status);
    if (status === 401) return globalI18n.t("errors.unauthorized");
    if (status === 429) return globalI18n.t("errors.rateLimited");
    if (status >= 500) return globalI18n.t("errors.server");
  }
  if (err instanceof TypeError && /fetch|network|load failed/i.test(err.message)) {
    return globalI18n.t("errors.network");
  }
  if (err instanceof Error && err.name === "AbortError") return globalI18n.t("errors.timeout");
  if (typeof err === "string") return err;
  if (err && typeof err === "object" && "message" in err) {
    return String((err as { message: unknown }).message);
  }
  return String(err ?? globalI18n.t("errors.generic", { message: "" }));
}
