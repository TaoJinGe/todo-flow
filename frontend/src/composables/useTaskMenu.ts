import { ref } from "vue";
import type { Task } from "../types";

export interface TaskMenuState {
  task: Task;
  x: number;
  y: number;
}

// 全局单例：任意任务卡片/列表行右键都写到同一份状态，由 App.vue 里的
// TaskContextMenu 统一渲染，避免把菜单状态一层层往下传。
const state = ref<TaskMenuState | null>(null);

export function useTaskMenu() {
  function open(task: Task, event: MouseEvent) {
    state.value = { task, x: event.clientX, y: event.clientY };
  }

  function close() {
    state.value = null;
  }

  return { state, open, close };
}
