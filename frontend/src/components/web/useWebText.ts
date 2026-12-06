// Web 补充文案读取：主 Agent 合并 additions/web.ts 后走 i18n，合并前回退到文案文件。
import { useI18n } from "vue-i18n";
import messages from "../../locales/additions/web";

type MessageTable = Record<string, string | undefined>;

const table = (messages as { web?: MessageTable }).web ?? {};

function interpolate(text: string, params?: Record<string, unknown>): string {
  if (!params) return text;
  return text.replace(/\{(\w+)\}/g, (match, name: string) =>
    params[name] === undefined ? match : String(params[name]),
  );
}

export function useWebText() {
  const { t, te } = useI18n();
  return (key: string, params?: Record<string, unknown>): string => {
    const full = `web.${key}`;
    if (te(full)) return t(full, params ?? {});
    const fallback = table[key];
    if (typeof fallback === "string") return interpolate(fallback, params);
    return full;
  };
}