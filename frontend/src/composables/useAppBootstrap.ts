import { onBeforeUnmount, onMounted, watch } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { platform, isWeb } from "../platform";
import { setLocale } from "../i18n";
import { useSettingsStore } from "../stores/settings";
import { useListsStore } from "../stores/lists";
import { useTagsStore } from "../stores/tags";
import { useTasksStore } from "../stores/tasks";
import { useUiStore } from "../stores/ui";
import { useSyncStore } from "../stores/sync";
import type { SyncStatus } from "../types";

/** 应用启动、主题语言、跨进程事件与内部快捷键。 */
export function useAppBootstrap() {
  const settings = useSettingsStore();
  const lists = useListsStore();
  const tags = useTagsStore();
  const tasks = useTasksStore();
  const ui = useUiStore();
  const sync = useSyncStore();
  const router = useRouter();
  const route = useRoute();
  const { t } = useI18n();

  const media = window.matchMedia("(prefers-color-scheme: dark)");
  const disposers: Array<() => void> = [];
  let refreshTimer: number | undefined;

  function applyTheme() {
    const mode = settings.themeMode;
    const dark = mode === "dark" || (mode === "system" && media.matches);
    document.documentElement.dataset.theme = dark ? "dark" : "light";
  }

  function applyLanguage() {
    setLocale(settings.language);
  }

  function scheduleTaskRefresh() {
    window.clearTimeout(refreshTimer);
    refreshTimer = window.setTimeout(async () => {
      if (tasks.lastQuery.view) await tasks.refresh();
      await tasks.loadCounts();
      await lists.load();
      // 同步/冲突可能更新当前任务，刷新详情避免输入框与列表不一致。
      if (tasks.selectedId) await tasks.reloadSelection();
    }, 120);
  }

  async function webStartup() {
    await Promise.all([lists.load(), tags.load(), tasks.loadCounts()]);
    restoreRoute();
  }

  async function bootstrap() {
    await settings.load();
    applyTheme();
    applyLanguage();
    settings.applyPlatformEffects();
    await sync.load();
    subscribeEvents();
    registerHotkeys();
    if (isWeb) {
      if (window.innerWidth <= 900) ui.sidebarVisible = false;
      if (!sync.status.loggedIn) return;
      await webStartup();
      return;
    }
    await Promise.all([lists.load(), tags.load(), tasks.loadCounts()]);
    restoreRoute();
  }

  function restoreRoute() {
    // 今日与收集箱页面已移除：旧记录落到这两个页面时一律回到待办看板。
    const retired = (path: string) => path === "/today" || path === "/inbox";
    const last = localStorage.getItem("tf.lastRoute");
    if (settings.bool("general.restoreLastLocation") && last && last !== "/" && !retired(last)) {
      if (route.path === "/") router.replace(last);
      return;
    }
    const page = settings.values["general.defaultPage"] || "board";
    const defaultList = settings.values["general.defaultListId"] || "";
    const defaultView = settings.values["general.defaultView"] || "board";
    const target: Record<string, string> = {
      all: "/all",
      board: "/",
      calendar: "/calendar",
      focus: "/focus",
      last: last && !retired(last) ? last : "/",
    };
    if (page === "board" && settings.bool("general.restoreLastList") && defaultList && defaultList !== "inbox") {
      target.board = `/list/${defaultList}`;
    } else if (page === "board" && defaultView === "calendar") {
      target.board = "/calendar";
    } else if (page === "board" && defaultView === "quadrant") {
      target.board = "/quadrant";
    }
    if (route.path === "/") router.replace(target[page] ?? "/");
  }

  function subscribeEvents() {
    const events = platform.events;
    disposers.push(
      events.on("tasks:changed", scheduleTaskRefresh),
      events.on("lists:changed", () => lists.load()),
      events.on("tags:changed", () => tags.load()),
      events.on("settings:changed", async () => {
        await settings.load();
        applyTheme();
        applyLanguage();
        settings.applyPlatformEffects();
      }),
      events.on("app:navigate", (target: string) => {
        if (typeof target === "string" && target && target !== route.path) router.push(target);
      }),
      events.on("app:quick-add", () => ui.openQuickAdd()),
      events.on("sync:status", (status: SyncStatus) => {
        if (status) sync.status = status;
      }),
      events.on("app:notify", (message: unknown) => {
        if (message && typeof message === "object" && "code" in message) {
          const payload = message as { code: string; count?: number };
          ui.toast(t(`web.${payload.code}`, { count: payload.count ?? 0 }), "info", 6000);
          return;
        }
        ui.toast(String(message));
      }),
      events.on("reminder:fired", (data: { taskId?: string; title?: string }) => {
        if (!data?.taskId) return;
        const minutes = settings.num("notifications.snoozeMinutes") || 10;
        ui.toast(
          `${t("task.reminders")} · ${data.title ?? ""}`,
          "info",
          12000,
          {
            label: t("task.snooze"),
            run: async () => {
              const at = new Date(Date.now() + minutes * 60000).toISOString();
              await platform.tasks.addReminder(data.taskId as string, -1, at);
              await tasks.reloadSelection();
              ui.toast(t("toast.saved"), "success");
            },
          },
        );
      }),
      events.on("app:visibility", (visible: boolean) => {
        ui.windowHidden = !visible;
      }),
      events.on("app:close-request", async () => {
        const quit = await ui.askConfirm({
          title: t("app.name"),
          message: t("settings.labels.window.closeAction"),
          confirmText: t("common.confirm"),
          cancelText: t("common.cancel"),
        });
        if (quit) await platform.desktop.quit();
        else await platform.desktop.hideWindow();
      }),
      events.on("shortcut:failed", (message: string) => ui.toast(String(message), "error", 6000)),
      events.on("update:progress", (data: { percent?: number }) => {
        if (data && typeof data.percent === "number" && data.percent % 25 === 0) {
          ui.toast(t("update.downloadProgress", { percent: data.percent }));
        }
      }),
    );
  }

  function registerHotkeys() {
    const handler = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      const typing =
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable);
      const key = event.key.toLowerCase();
      if (event.key === "Escape") {
        // 弹层自己处理 Esc；输入中也不关闭详情，避免误丢草稿。
        if (typing || document.querySelector(".modal")) return;
        if (tasks.selectedId) tasks.clearSelection();
        return;
      }
      if (typing) return;
      if ((event.ctrlKey || event.metaKey) && key === "n") {
        event.preventDefault();
        ui.openQuickAdd();
        return;
      }
      if ((event.ctrlKey || event.metaKey) && (key === "k" || key === "f")) {
        event.preventDefault();
        router.push("/search");
        return;
      }
      if ((event.ctrlKey || event.metaKey) && event.shiftKey && key === "l") {
        event.preventDefault();
        ui.toggleSidebar();
        return;
      }
      if (key === "n") {
        event.preventDefault();
        ui.openQuickAdd();
      }
    };
    window.addEventListener("keydown", handler);
    disposers.push(() => window.removeEventListener("keydown", handler));
  }

  watch(
    () => sync.status.loggedIn,
    async (loggedIn) => {
      if (!isWeb || !loggedIn) return;
      await webStartup();
    },
  );
  watch(
    () => settings.values["appearance.theme"],
    () => applyTheme(),
  );
  watch(
    () => settings.values["general.language"],
    () => applyLanguage(),
  );
  watch(
    () => settings.values["appearance.sidebarVisible"],
    (value) => {
      if (value === "true") ui.sidebarVisible = true;
      if (value === "false") ui.sidebarVisible = false;
    },
  );
  watch(
    () => route.fullPath,
    (path) => {
      if (path.startsWith("/")) localStorage.setItem("tf.lastRoute", path);
    },
  );
  const mediaHandler = () => applyTheme();
  media.addEventListener("change", mediaHandler);
  onMounted(bootstrap);
  onBeforeUnmount(() => {
    disposers.forEach((dispose) => dispose());
    media.removeEventListener("change", mediaHandler);
    window.clearTimeout(refreshTimer);
  });
}