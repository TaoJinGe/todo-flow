import { defineStore } from "pinia";

export interface ToastAction {
  label: string;
  run: () => void | Promise<void>;
}

export interface Toast {
  id: number;
  message: string;
  type: "info" | "success" | "error";
  action?: ToastAction;
}

export interface ConfirmOptions {
  title: string;
  message?: string;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
}

interface PendingConfirm {
  options: ConfirmOptions;
  resolve: (value: boolean) => void;
}

let pendingConfirm: PendingConfirm | null = null;
let toastSeq = 0;

function savedNumber(key: string, fallback: number): number {
  const raw = localStorage.getItem(key);
  const n = raw === null ? NaN : Number(raw);
  return Number.isFinite(n) ? n : fallback;
}

/** 界面状态：布局、弹层、提示与确认对话框。 */
export const useUiStore = defineStore("ui", {
  state: () => ({
    sidebarVisible: localStorage.getItem("tf.sidebar") !== "false",
    sidebarWidth: savedNumber("tf.sidebarWidth", 256),
    detailVisible: localStorage.getItem("tf.detail") !== "false",
    detailWidth: savedNumber("tf.detailWidth", 380),
    quickAddOpen: false,
    settingsOpen: false,
    settingsSection: "general",
    quickAddPresetListId: "",
    quickAddPresetDate: "",
    toasts: [] as Toast[],
    confirm: null as ConfirmOptions | null,
    searchQuery: "",
    pageTitle: "",
    windowHidden: false,
  }),
  actions: {
    // 设置改成可移动的悬浮窗：任意位置都能打开，不需要路由
    openSettings(section = "general") {
      this.settingsSection = section;
      this.settingsOpen = true;
    },
    closeSettings() {
      this.settingsOpen = false;
    },
    toggleSidebar() {
      this.sidebarVisible = !this.sidebarVisible;
      localStorage.setItem("tf.sidebar", String(this.sidebarVisible));
    },
    setSidebarWidth(width: number) {
      this.sidebarWidth = Math.min(420, Math.max(200, Math.round(width)));
      localStorage.setItem("tf.sidebarWidth", String(this.sidebarWidth));
    },
    toggleDetail() {
      this.detailVisible = !this.detailVisible;
      localStorage.setItem("tf.detail", String(this.detailVisible));
    },
    setDetailWidth(width: number) {
      this.detailWidth = Math.min(620, Math.max(300, Math.round(width)));
      localStorage.setItem("tf.detailWidth", String(this.detailWidth));
    },
    openQuickAdd(listId = "", dueDate = "") {
      this.quickAddPresetListId = listId;
      this.quickAddPresetDate = dueDate;
      this.quickAddOpen = true;
    },
    closeQuickAdd() {
      this.quickAddOpen = false;
    },
    toast(message: string, type: Toast["type"] = "info", duration = 3200, action?: ToastAction) {
      const id = ++toastSeq;
      this.toasts.push({ id, message, type, action });
      window.setTimeout(() => this.dismissToast(id), duration);
    },
    dismissToast(id: number) {
      this.toasts = this.toasts.filter((t) => t.id !== id);
    },
    askConfirm(options: ConfirmOptions): Promise<boolean> {
      if (pendingConfirm) pendingConfirm.resolve(false);
      return new Promise<boolean>((resolve) => {
        pendingConfirm = { options, resolve };
        this.confirm = options;
      });
    },
    resolveConfirm(value: boolean) {
      const current = pendingConfirm;
      pendingConfirm = null;
      this.confirm = null;
      current?.resolve(value);
    },
  },
});