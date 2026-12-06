// 平台适配层入口：桌面端使用 Wails 绑定；浏览器端使用 IndexedDB 本地优先适配器。
import { desktopAdapter, isDesktopRuntime } from "./desktop";
import { createWebAdapter } from "./web";
import type { PlatformAdapter } from "./types";

export const isDesktop = isDesktopRuntime();

export const isWeb = !isDesktop;

export const platform: PlatformAdapter = isDesktop ? desktopAdapter : createWebAdapter();

export type { PlatformAdapter };
export * from "./types";