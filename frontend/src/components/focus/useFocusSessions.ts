// 专注记录加载与格式化：从 FocusView 中抽出的数据职责。
import { computed, ref, type Ref } from "vue";
import { platform } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import { todayString } from "../../utils/date";
import { toMinutes, toRFC3339 } from "../../utils/format";
import type { FocusSession } from "../../types";
import type { FocusSessionResult } from "./useFocusTimer";

export function useFocusSessions(selectedTaskId: Ref<string>) {
  const settings = useSettingsStore();
  const sessions = ref<FocusSession[]>([]);
  const taskTitles = ref<Record<string, string>>({});
  const loading = ref(false);
  const error = ref("");

  const todayMinutes = computed(() =>
    toMinutes(sessions.value.reduce((sum, session) => sum + session.actualSeconds, 0)),
  );
  const timeFormat = computed<"12" | "24">(() =>
    settings.values["datetime.timeFormat"] === "12" ? "12" : "24",
  );

  async function loadTitles(rows: FocusSession[]) {
    const missing = [...new Set(rows.map((row) => row.taskId).filter(Boolean))].filter(
      (id) => !(id in taskTitles.value),
    );
    if (missing.length === 0) return;
    const entries = await Promise.all(
      missing.map(async (id) => {
        try {
          const detail = await platform.tasks.get(id);
          return [id, detail?.task?.title ?? ""] as const;
        } catch {
          return [id, ""] as const;
        }
      }),
    );
    taskTitles.value = { ...taskTitles.value, ...Object.fromEntries(entries) };
  }

  async function loadSessions() {
    loading.value = true;
    try {
      const today = todayString();
      sessions.value = await platform.focus.list(today, today);
      error.value = "";
      await loadTitles(sessions.value);
    } catch (err) {
      error.value = errorText(err);
    } finally {
      loading.value = false;
    }
  }

  function toSession(result: FocusSessionResult): FocusSession {
    return {
      id: "",
      taskId: selectedTaskId.value,
      mode: result.mode,
      plannedSeconds: result.plannedSeconds,
      actualSeconds: result.actualSeconds,
      startedAt: toRFC3339(result.startedAt),
      endedAt: toRFC3339(result.endedAt),
      completed: result.completed,
      note: "",
      createdAt: "",
      updatedAt: "",
      deletedAt: "",
      version: 0,
    };
  }

  return { sessions, taskTitles, loading, error, todayMinutes, timeFormat, loadSessions, toSession };
}