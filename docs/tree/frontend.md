# TREE_MAP · frontend（根配置）

> 覆盖 `frontend/` 根目录配置文件。构建产物 `dist/` 与自动生成的 `bindings/` 忽略。

frontend/index.html —— Vite 页面入口与挂载点 #app（影响应用启动）
frontend/package.json —— 前端依赖、脚本与 vitest 配置入口（影响构建与测试）
frontend/package-lock.json —— npm 依赖锁文件（影响依赖版本可复现）
frontend/tsconfig.json —— TypeScript 编译与路径配置（影响 typecheck/vue-tsc）
frontend/vite.config.ts —— Vite 插件、开发端口 9245 与 Wails 绑定插件（影响开发与构建）
frontend/public/logo.svg —— 浏览器 favicon 与静态引用的品牌标志副本（与 src/assets/logo.svg 同源）
frontend/src/assets/logo.svg —— 品牌标志唯一源文件：蓝色圆角方块 + 白色对勾 + flow 弧线（托盘/任务栏/界面同源）
