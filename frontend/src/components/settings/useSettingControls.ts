// 设置页共用的读写与文案辅助：控件只需关心键与值。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { errorText, useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";

/** 统一的设置写入：成功 toast，失败提示错误并返回 false。 */
export function useSaver() {
  const settings = useSettingsStore();
  const ui = useUiStore();
  const { t } = useI18n();

  async function save(key: string, value: string): Promise<boolean> {
    try {
      await settings.set(key, value);
      ui.toast(t("toast.settingsSaved"), "success");
      return true;
    } catch (err) {
      ui.toast(t("settings.saveFailed", { message: errorText(err) }), "error", 5200);
      return false;
    }
  }

  return { save };
}

/** 读取 settings.labels / settings.descriptions，并随语言切换刷新。 */
export function useSettingText() {
  const { tm, locale } = useI18n();
  const labels = computed(() => {
    void locale.value;
    return (tm("settings.labels") ?? {}) as unknown as Record<string, string>;
  });
  const descriptions = computed(() => {
    void locale.value;
    return (tm("settings.descriptions") ?? {}) as unknown as Record<string, string>;
  });
  return { labels, descriptions };
}

/** 把 json 类型设置值解析为字符串数组。 */
export function parseArray(raw: string): string[] {
  try {
    const parsed = JSON.parse(raw || "[]");
    return Array.isArray(parsed) ? parsed.map(String) : [];
  } catch {
    return [];
  }
}

/** 判断错误是否来自用户取消文件选择对话框。 */
export function isCancelError(err: unknown): boolean {
  const text = errorText(err).toLowerCase();
  return text.includes("cancel") || text.includes("取消") || text.includes("abort");
}