// 平台适配层入口：桌面端使用 Wails 绑定；Web 端在同步服务实现后启用 REST 适配器。
import { desktopAdapter, isDesktopRuntime } from "./desktop";
import type { PlatformAdapter } from "./types";

export const isDesktop = isDesktopRuntime();

export const platform: PlatformAdapter = desktopAdapter;

export type { PlatformAdapter };
export * from "./types";