// Web 平台适配器入口：浏览器内使用，数据保存在 IndexedDB。
export { createWebAdapter } from "./adapter";
export { isWebRuntime } from "./runtime";
export { WEB_UNSUPPORTED } from "./desktop";
export { DB_NAME } from "./idb";