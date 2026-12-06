// Web 端轻量事件总线：只在本页面内广播，不伪装 Wails 事件。
export type EventCallback = (data: unknown) => void;

export interface EventBus {
  on(name: string, callback: EventCallback): () => void;
  emit(name: string, data?: unknown): Promise<void>;
}

export function createEventBus(): EventBus {
  const listeners = new Map<string, Set<EventCallback>>();
  return {
    on(name, callback) {
      const set = listeners.get(name) ?? new Set<EventCallback>();
      set.add(callback);
      listeners.set(name, set);
      return () => {
        set.delete(callback);
        if (set.size === 0) listeners.delete(name);
      };
    },
    async emit(name, data) {
      const set = listeners.get(name);
      if (!set) return;
      for (const callback of Array.from(set)) {
        try {
          callback(data);
        } catch (err) {
          console.error(`事件 ${name} 处理失败`, err);
        }
      }
    },
  };
}