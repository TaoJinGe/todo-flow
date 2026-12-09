import { createRouter, createWebHashHistory } from "vue-router";
import ListView from "../views/ListView.vue";
import WebLoginView from "../views/web/WebLoginView.vue";

// 非首屏页面按需加载，降低冷启动体积。
const TrashView = () => import("../views/TrashView.vue");
const SearchView = () => import("../views/SearchView.vue");
const FocusFloating = () => import("../views/FocusFloating.vue");
const SettingsView = () => import("../views/settings/SettingsView.vue");

// 应用只有「待办」一个主页面（看板），其余视图入口已移除；
// 已完成 / 回收站 / 搜索 / 设置 作为独立页面保留。
export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: "/", name: "board", component: ListView, meta: { view: "all", title: "nav.todo" } },
    { path: "/login", name: "login", component: WebLoginView, meta: { title: "sync.login" } },
    { path: "/completed", name: "completed", component: ListView, meta: { view: "completed", title: "nav.completed" } },
    { path: "/trash", name: "trash", component: TrashView, meta: { title: "nav.trash" } },
    { path: "/search", name: "search", component: SearchView, meta: { title: "nav.search" } },
    { path: "/focus-floating", name: "focus-floating", component: FocusFloating, meta: { title: "focus.title" } },
    { path: "/settings/:section?", name: "settings", component: SettingsView, meta: { title: "nav.settings" } },
    // 旧入口一律回到待办页，避免旧链接/托盘跳转 404。
    {
      path: "/:pathMatch(.*)*",
      redirect: "/",
    },
  ],
});
