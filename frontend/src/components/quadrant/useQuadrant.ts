// 四象限数据：加载未完成任务，按 Go 端 Quadrant() 规则或自定义覆盖分组。
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { platform } from "../../platform";
import { useTasksStore } from "../../stores/tasks";
import { useUiStore } from "../../stores/ui";
import type { Task } from "../../types";
import { todayString } from "../../utils/date";
import { taskQuery } from "../../utils/inputs";

export type QuadrantMode = "auto" | "custom";
export type QuadrantKey = 1 | 2 | 3 | 4;

const MODE_KEY = "tf.quadrantMode";

/** 与 app/store/tasks_core.go 的 Quadrant() 保持一致：优先级 >= 3 为重要，今天及以前到期为紧急。 */
export function ruleQuadrant(task: Task): QuadrantKey {
  const urgent = task.dueDate !== "" && task.dueDate <= todayString();
  const important = task.priority >= 3;
  if (important && urgent) return 1;
  if (important) return 2;
  if (urgent) return 3;
  return 4;
}

/** 自定义模式下优先使用 1-4 的显式覆盖值，否则回退到规则。 */
export function quadrantOf(task: Task, mode: QuadrantMode): QuadrantKey {
  const override = Number(task.quadrantOverride ?? 0);
  if (mode === "custom" && override >= 1 && override <= 4) {
    return override as QuadrantKey;
  }
  return ruleQuadrant(task);
}

function compareTasks(a: Task, b: Task): number {
  if (a.pinned !== b.pinned) return a.pinned ? -1 : 1;
  if (a.dueDate !== b.dueDate) {
    if (!a.dueDate) return 1;
    if (!b.dueDate) return -1;
    return a.dueDate.localeCompare(b.dueDate);
  }
  if (a.priority !== b.priority) return b.priority - a.priority;
  return a.sortOrder - b.sortOrder;
}

function initialMode(): QuadrantMode {
  return localStorage.getItem(MODE_KEY) === "auto" ? "auto" : "custom";
}

function errText(err: unknown): string {
  if (typeof err === "string") return err;
  if (err && typeof err === "object" && "message" in err) {
    return String((err as { message: unknown }).message);
  }
  return String(err ?? "");
}

export function useQuadrant() {
  const { t } = useI18n();
  const tasksStore = useTasksStore();
  const ui = useUiStore();

  const mode = ref<QuadrantMode>(initialMode());
  const tasks = ref<Task[]>([]);
  const loading = ref(false);
  const error = ref("");
  let requestSeq = 0;

  const groups = computed<Record<QuadrantKey, Task[]>>(() => {
    const result: Record<QuadrantKey, Task[]> = { 1: [], 2: [], 3: [], 4: [] };
    for (const task of tasks.value) {
      result[quadrantOf(task, mode.value)].push(task);
    }
    for (const key of [1, 2, 3, 4] as const) result[key].sort(compareTasks);
    return result;
  });

  const counts = computed<Record<QuadrantKey, number>>(() => ({
    1: groups.value[1].length,
    2: groups.value[2].length,
    3: groups.value[3].length,
    4: groups.value[4].length,
  }));

  const total = computed(() => tasks.value.length);

  async function load(): Promise<void> {
    const seq = ++requestSeq;
    loading.value = true;
    try {
      const result = await platform.tasks.list(
        taskQuery({ view: "all", includeCompleted: false, limit: 1000 }),
      );
      if (seq !== requestSeq) return;
      tasks.value = result.filter((task) => task.status !== "done");
      error.value = "";
    } catch (err) {
      if (seq !== requestSeq) return;
      error.value = errText(err);
      tasks.value = [];
      ui.toast(t("quadrant.loadFailed"), "error");
    } finally {
      if (seq === requestSeq) loading.value = false;
    }
  }

  function setMode(next: QuadrantMode) {
    mode.value = next;
    localStorage.setItem(MODE_KEY, next);
  }

  // 详情面板编辑优先级/日期后会刷新任务 store，象限需要同步重新分组。
  watch(
    () => tasksStore.tasks,
    () => void load(),
  );

  async function moveTask(id: string, quadrant: QuadrantKey) {
    if (mode.value !== "custom") return;
    try {
      await tasksStore.moveToQuadrant(id, quadrant);
      await load();
    } catch {
      ui.toast(t("quadrant.moveFailed"), "error");
    }
  }

  async function toggleTask(task: Task) {
    try {
      await tasksStore.toggleDone(task);
      await load();
    } catch {
      ui.toast(t("toast.failed"), "error");
    }
  }

  function openTask(id: string) {
    void tasksStore.select(id);
  }

  return {
    mode,
    tasks,
    loading,
    error,
    groups,
    counts,
    total,
    load,
    setMode,
    moveTask,
    toggleTask,
    openTask,
  };
}