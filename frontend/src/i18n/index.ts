import { createI18n } from "vue-i18n";
import zhCN from "../locales/zh-CN";
import zhCNSettings from "../locales/zh-CN.settings";
import zhModules from "../locales/zh-CN.modules";
import en from "../locales/en";
import enSettings from "../locales/en.settings";
import enModules from "../locales/en.modules";
import es from "../locales/es";
import esSettings from "../locales/es.settings";
import esModules from "../locales/es.modules";
import zhTW from "../locales/zh-TW";
import zhTWSettings from "../locales/zh-TW.settings";
import zhTWModules from "../locales/zh-TW.modules";
import ja from "../locales/ja";
import jaSettings from "../locales/ja.settings";
import jaModules from "../locales/ja.modules";
import calendarAdditions from "../locales/additions/calendar";
import wellnessAdditions from "../locales/additions/wellness";
import settingsAdditions from "../locales/additions/settings";
import webAdditions from "../locales/additions/web";

export const SUPPORTED_LOCALES = ["zh-CN", "en", "es", "zh-TW", "ja"] as const;
export type AppLocale = (typeof SUPPORTED_LOCALES)[number];

function build(ui: Record<string, any>, settingsLabels: Record<string, any>) {
  return {
    ...ui,
    settings: {
      ...(ui.settings ?? {}),
      ...settingsLabels,
    },
  };
}

/** 深合并补充文案，数组直接覆盖。 */
function deepMerge(base: Record<string, any>, extra: Record<string, any>): Record<string, any> {
  const out: Record<string, any> = { ...base };
  for (const [key, value] of Object.entries(extra)) {
    const current = out[key];
    if (
      value &&
      typeof value === "object" &&
      !Array.isArray(value) &&
      current &&
      typeof current === "object" &&
      !Array.isArray(current)
    ) {
      out[key] = deepMerge(current, value as Record<string, any>);
    } else {
      out[key] = value;
    }
  }
  return out;
}

const zhBase = build(zhCN as Record<string, any>, zhCNSettings as Record<string, any>);
const zhExtra = deepMerge(
  deepMerge(calendarAdditions as Record<string, any>, wellnessAdditions as Record<string, any>),
  deepMerge(settingsAdditions as Record<string, any>, webAdditions as Record<string, any>),
);

const messages = {
  "zh-CN": deepMerge(zhBase, deepMerge(zhModules as Record<string, any>, zhExtra)),
  en: deepMerge(build(en as Record<string, any>, enSettings as Record<string, any>), enModules as Record<string, any>),
  es: deepMerge(build(es as Record<string, any>, esSettings as Record<string, any>), esModules as Record<string, any>),
  "zh-TW": deepMerge(build(zhTW as Record<string, any>, zhTWSettings as Record<string, any>), zhTWModules as Record<string, any>),
  ja: deepMerge(build(ja as Record<string, any>, jaSettings as Record<string, any>), jaModules as Record<string, any>),
};

const saved = localStorage.getItem("tf.locale");
const initial: AppLocale = SUPPORTED_LOCALES.includes(saved as AppLocale)
  ? (saved as AppLocale)
  : "zh-CN";

export const i18n = createI18n({
  legacy: false,
  locale: initial,
  fallbackLocale: "zh-CN",
  messages,
  missingWarn: false,
  fallbackWarn: false,
});

/** 切换界面语言并持久化。 */
export function setLocale(locale: string) {
  const next = (SUPPORTED_LOCALES.includes(locale as AppLocale) ? locale : "zh-CN") as AppLocale;
  i18n.global.locale.value = next;
  localStorage.setItem("tf.locale", next);
  document.documentElement.lang = next;
}

/** 映射到 Intl 使用的语言代码。 */
export function intlLocale(locale: string): string {
  switch (locale) {
    case "zh-CN":
      return "zh-CN";
    case "zh-TW":
      return "zh-TW";
    case "en":
      return "en-US";
    case "es":
      return "es-ES";
    case "ja":
      return "ja-JP";
    default:
      return "zh-CN";
  }
}

export function currentLocale(): string {
  return String(i18n.global.locale.value);
}