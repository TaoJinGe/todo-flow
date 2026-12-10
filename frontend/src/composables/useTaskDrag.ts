import { ref } from "vue";

export interface DragState {
  id: string;
  /** 拖动项当前所属父任务；为空表示它本来就是顶层任务 */
  parentId: string;
  title: string;
}

// 全局单例：任务卡片与子任务行的拖拽共用同一份状态，
// 这样「拖到别的任务下面」和「从子任务拖出来」两个方向都由落点自己判断。
const dragging = ref<DragState | null>(null);

export function useTaskDrag() {
  function start(state: DragState) {
    dragging.value = state;
  }

  function end() {
    dragging.value = null;
  }

  return { dragging, start, end };
}
