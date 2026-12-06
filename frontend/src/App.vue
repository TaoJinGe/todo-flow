<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useUiStore } from "./stores/ui";
import { useTasksStore } from "./stores/tasks";
import { useSettingsStore } from "./stores/settings";
import { useAppBootstrap } from "./composables/useAppBootstrap";
import AppSidebar from "./components/layout/AppSidebar.vue";
import TopBar from "./components/layout/TopBar.vue";
import TaskDetailPanel from "./components/task/TaskDetailPanel.vue";
import QuickAddModal from "./components/task/QuickAddModal.vue";
import ToastHost from "./components/common/ToastHost.vue";
import ConfirmDialog from "./components/common/ConfirmDialog.vue";

const ui = useUiStore();
const tasks = useTasksStore();
const settings = useSettingsStore();
const route = useRoute();

useAppBootstrap();

const { t } = useI18n();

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
  <div class="app" :style="layoutStyle">
    <AppSidebar v-show="ui.sidebarVisible" />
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
}
.resizer:hover {
  background: color-mix(in srgb, var(--accent) 40%, transparent);
}
</style>