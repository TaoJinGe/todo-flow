// Web 桌面能力：仅开放浏览器可实现的打开链接与系统通知，其余明确报不支持。
import type { PlatformAdapter } from "../types";
import { LocalizedError } from "../../utils/errors";

export const WEB_UNSUPPORTED = "Web 端不支持，请使用桌面客户端";

function unsupported<T>(): Promise<T> {
  return Promise.reject(new LocalizedError("webUnsupported"));
}

async function notificationsAvailable(): Promise<typeof Notification> {
  if (typeof Notification === "undefined") {
    throw new LocalizedError("notificationsUnsupported");
  }
  if (Notification.permission === "denied") {
    throw new LocalizedError("notificationsDenied");
  }
  if (Notification.permission === "default") {
    const permission = await Notification.requestPermission();
    if (permission !== "granted") throw new LocalizedError("notificationsNotGranted");
  }
  return Notification;
}

async function showNotification(title: string, body: string): Promise<void> {
  const api = await notificationsAvailable();
  new api(title, { body });
}

export function createWebDesktop(): PlatformAdapter["desktop"] {
  const methods = {
    info: () => unsupported(),
    showWindow: () => unsupported(),
    hideWindow: () => unsupported(),
    quit: () => unsupported(),
    closeWindow: () => unsupported(),
    minimise: () => unsupported(),
    toggleMaximise: () => unsupported(),
    toggleFullscreen: () => unsupported(),
    openDataDir: () => unsupported(),
    openPath: () => unsupported(),
    openUrl: async (url: string) => {
      window.open(url, "_blank", "noopener");
    },
    testNotification: async () => {
      await showNotification("Todo Flow", "通知已成功发送");
    },
    notify: () => unsupported(),
    openFocusFloating: () => unsupported(),
    closeFocusFloating: () => unsupported(),
    validateShortcut: () => unsupported(),
    registeredShortcuts: () => unsupported(),
    addAttachment: () => unsupported(),
    openAttachment: () => unsupported(),
    deleteAttachment: () => unsupported(),
    pickFolder: () => unsupported(),
    pickSaveFile: () => unsupported(),
    pickImportFile: () => unsupported(),
  };
  return methods as unknown as PlatformAdapter["desktop"];
}