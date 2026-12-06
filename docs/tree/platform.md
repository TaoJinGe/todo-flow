# TREE_MAP · frontend/src/platform

> 覆盖平台适配层。修改影响前端全部后端调用与事件订阅。

frontend/src/platform/index.ts —— 适配层入口：导出 platform 与 isDesktop（影响全前端调用方式）
frontend/src/platform/desktop.ts —— Wails 绑定适配器，包装 11 个服务并归一化空值（影响全部桌面 API 调用）（关联 FLOW_ID：SYNC_LOGIN_001、SETTINGS_SAVE_001）
frontend/src/platform/types.ts —— PlatformAdapter 方法签名权威契约（影响页面与适配层一致性）
frontend/src/platform/web/ —— Web 平台适配层子目录，详见 platform_web.md（影响浏览器端能力）
