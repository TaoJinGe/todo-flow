import { createRouter, createWebHashHistory } from "vue-router";
import ListView from "../views/ListView.vue";
import WebLoginView from "../views/web/WebLoginView.vue";

// 非首屏页面按需加载，降低冷启动体积。
const TrashView = () => import("../views/TrashView.vue");
const SearchView = () => import("../views/SearchView.vue");
const CalendarView = () => import("../views/CalendarView.vue");
const QuadrantView = () => import("../views/QuadrantView.vue");
const FocusView = () => import("../views/FocusView.vue");
const FocusFloating = () => import("../views/FocusFloating.vue");
const HabitsView = () => import("../views/HabitsView.vue");
const StatsView = () => import("../views/StatsView.vue");
const SettingsView = () => import("../views/settings/SettingsView.vue");

// 首页为「待办」看板（列 = 清单）；其余视图由最左侧图标栏进入。
export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: "/", name: "board", component: ListView, meta: { view: "all", title: "nav.todo" } },
    { path: "/login", name: "login", component: WebLoginView, meta: { title: "sync.login" } },
    { path: "/today", name: "today", component: ListView, meta: { view: "today", title: "nav.today" } },
    { path: "/inbox", name: "inbox", component: ListView, meta: { view: "inbox", title: "nav.inbox" } },
    { path: "/tomorrow", name: "tomorrow", component: ListView, meta: { view: "tomorrow", title: "nav.tomorrow" } },
    { path: "/next7", name: "next7", component: ListView, meta: { view: "next7", title: "nav.next7" } },
    { path: "/all", name: "all", component: ListView, meta: { view: "all", title: "nav.all" } },
    { path: "/completed", name: "completed", component: ListView, meta: { view: "completed", title: "nav.completed" } },
    { path: "/list/:id", name: "list", component: ListView, meta: { view: "list", title: "nav.lists" } },
    { path: "/trash", name: "trash", component: TrashView, meta: { title: "nav.trash" } },
    { path: "/search", name: "search", component: SearchView, meta: { title: "nav.search" } },
    { path: "/calendar", name: "calendar", component: CalendarView, meta: { title: "nav.calendar" } },
    { path: "/quadrant", name: "quadrant", component: QuadrantView, meta: { title: "nav.quadrant" } },
    { path: "/focus", name: "focus", component: FocusView, meta: { title: "nav.focus" } },
    { path: "/focus-floating", name: "focus-floating", component: FocusFloating, meta: { title: "focus.title" } },
    { path: "/habits", name: "habits", component: HabitsView, meta: { title: "nav.habits" } },
    { path: "/stats", name: "stats", component: StatsView, meta: { title: "nav.stats" } },
    { path: "/settings/:section?", name: "settings", component: SettingsView, meta: { title: "nav.settings" } },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});
