<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useUiStore } from "./stores/ui";
import SettingsOverlay from "./components/settings/SettingsOverlay.vue";
import { useTasksStore } from "./stores/tasks";
import { useSettingsStore, errorText } from "./stores/settings";
import { useSyncStore } from "./stores/sync";
import { isWeb } from "./platform";
import { useAppBootstrap } from "./composables/useAppBootstrap";
import SidebarRail from "./components/layout/SidebarRail.vue";
import TopBar from "./components/layout/TopBar.vue";
import TaskDetailPanel from "./components/task/TaskDetailPanel.vue";
import QuickAddModal from "./components/task/QuickAddModal.vue";
import ToastHost from "./components/common/ToastHost.vue";
import ConfirmDialog from "./components/common/ConfirmDialog.vue";
import TaskContextMenu from "./components/task/TaskContextMenu.vue";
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
  gridTemplateColumns: `50px 1fr`,
}));

const pageTitle = computed(() => {
  const key = String(route.meta.title ?? "");
  return key ? t(key) : "";
});
</script>

<template>
  <div v-if="!ready" class="boot" />
  <WebLoginView v-else-if="showLogin" />
  <div v-else class="app" :style="layoutStyle">
    <SidebarRail />
    <main class="main">
      <TopBar :title="pageTitle" />
      <div class="content">
        <RouterView />
      </div>
    </main>
    <TaskDetailPanel v-show="showDetail" />
    <QuickAddModal />
    <ToastHost />
    <ConfirmDialog />
    <TaskContextMenu />
    <WebSyncStatus v-if="isWeb" />
    <!-- 设置悬浮窗：盖在当前页面上方，背后的页面可见但不可点 -->
    <SettingsOverlay v-if="ui.settingsOpen" />
  </div>
</template>

<style scoped>
.app {
  display: grid;
  height: 100%;
  grid-template-columns: 50px 1fr;
  grid-template-rows: 100%;
  overflow: hidden;
}
.main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--bg);
  grid-column: 2;
  grid-row: 1;
  overflow: hidden;
}
/* 内容区必须是有限高度：否则内部看板/列表会随内容无限长高，列内滚轮失效 */
.content {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
</style>
