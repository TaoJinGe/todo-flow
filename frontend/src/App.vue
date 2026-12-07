<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useUiStore } from "./stores/ui";
import { useTasksStore } from "./stores/tasks";
import { useSettingsStore, errorText } from "./stores/settings";
import { useSyncStore } from "./stores/sync";
import { isWeb } from "./platform";
import { useAppBootstrap } from "./composables/useAppBootstrap";
import AppSidebar from "./components/layout/AppSidebar.vue";
import TopBar from "./components/layout/TopBar.vue";
import TaskDetailPanel from "./components/task/TaskDetailPanel.vue";
import QuickAddModal from "./components/task/QuickAddModal.vue";
import ToastHost from "./components/common/ToastHost.vue";
import ConfirmDialog from "./components/common/ConfirmDialog.vue";
import WebSyncStatus from "./components/web/WebSyncStatus.vue";
import WebLoginView from "./views/web/WebLoginView.vue";

const ui = useUiStore();
const tasks = useTasksStore();
const settings = useSettingsStore();
const sync = useSyncStore();
const route = useRoute();

useAppBootstrap();

const { t } = useI18n();

/** Web 端先读取登录态，避免刷新时登录页闪烁。 */
const ready = ref(!isWeb);
const showLogin = computed(() => isWeb && !sync.status.loggedIn);

onMounted(async () => {
  if (!isWeb) return;
  try {
    await sync.load();
  } finally {
    ready.value = true;
  }
});

function onUnhandledRejection(event: PromiseRejectionEvent) {
  ui.toast(t("errors.generic", { message: errorText(event.reason) }), "error", 6000);
}
onMounted(() => window.addEventListener("unhandledrejection", onUnhandledRejection));
onBeforeUnmount(() => window.removeEventListener("unhandledrejection", onUnhandledRejection));

const showDetail = computed(
  () => settings.values["appearance.detailVisible"] !== "false" && Boolean(tasks.selectedId),
);
const layoutStyle = computed(() => ({
  gridTemplateColumns: `${ui.sidebarVisible ? ui.sidebarWidth : 0}px 1fr ${
    showDetail.value ? ui.detailWidth : 0
  }px`,
}));

function startResize(kind: "sidebar" | "detail", event: PointerEvent) {
  event.preventDefault();
  const startX = event.clientX;
  const startValue = kind === "sidebar" ? ui.sidebarWidth : ui.detailWidth;
  const onMove = (moveEvent: PointerEvent) => {
    const delta = kind === "sidebar" ? moveEvent.clientX - startX : startX - moveEvent.clientX;
    if (kind === "sidebar") ui.setSidebarWidth(startValue + delta);
    else ui.setDetailWidth(startValue + delta);
  };
  const onUp = () => {
    window.removeEventListener("pointermove", onMove);
    window.removeEventListener("pointerup", onUp);
  };
  window.addEventListener("pointermove", onMove);
  window.addEventListener("pointerup", onUp);
}

const pageTitle = computed(() => {
  if (route.name === "list") return t("nav.lists");
  const key = String(route.meta.title ?? "");
  return key ? t(key) : "";
});
</script>

<template>
  <div v-if="!ready" class="boot" />
  <WebLoginView v-else-if="showLogin" />
  <div v-else class="app" :style="layoutStyle">
    <AppSidebar v-show="ui.sidebarVisible" />
    <div
      v-if="ui.sidebarVisible"
      class="mobile-backdrop"
      @click="ui.toggleSidebar()"
    />
    <div v-show="ui.sidebarVisible" class="resizer left" @pointerdown="startResize('sidebar', $event)" />
    <main class="main">
      <TopBar :title="pageTitle" />
      <div class="content">
        <RouterView />
      </div>
    </main>
    <div v-show="showDetail" class="resizer right" @pointerdown="startResize('detail', $event)" />
    <TaskDetailPanel v-show="showDetail" />
    <QuickAddModal />
    <ToastHost />
    <ConfirmDialog />
    <WebSyncStatus v-if="isWeb" />
  </div>
</template>

<style scoped>
.app {
  display: grid;
  height: 100%;
  grid-template-rows: 100%;
  overflow: hidden;
  transition: grid-template-columns var(--motion, 0.15s) ease;
}
.main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--bg);
  grid-column: 2;
  grid-row: 1;
}
.app :deep(.sidebar) {
  grid-column: 1;
  grid-row: 1;
}
.app :deep(.panel) {
  grid-column: 3;
  grid-row: 1;
}
.content {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}
.resizer {
  width: 4px;
  cursor: col-resize;
  background: transparent;
  margin: 0 -2px;
  z-index: 5;
  grid-row: 1;
}
.resizer.left {
  grid-column: 1;
  justify-self: end;
}
.resizer.right {
  grid-column: 3;
  justify-self: start;
}
.resizer:hover {
  background: color-mix(in srgb, var(--accent) 40%, transparent);
}
.boot {
  height: 100%;
  background: var(--bg);
}
.mobile-backdrop {
  display: none;
}

/* 窄屏（浏览器/小窗口）：侧栏变抽屉、详情栏全屏覆盖，看板自身横向滚动。 */
@media (max-width: 900px) {
  .app {
    grid-template-columns: 0 minmax(0, 1fr) 0 !important;
  }
  .resizer {
    display: none;
  }
  .mobile-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 35;
    background: rgba(0, 0, 0, 0.36);
  }
  .app :deep(.sidebar) {
    position: fixed;
    top: 0;
    bottom: 0;
    left: 0;
    width: min(290px, 84vw);
    z-index: 40;
    box-shadow: var(--shadow-md);
  }
  .app :deep(.panel) {
    position: fixed;
    inset: 0;
    width: 100%;
    z-index: 45;
    border-left: none;
  }
}
</style>