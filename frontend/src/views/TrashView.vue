<script setup lang="ts">
import { onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../stores/tasks";
import { useUiStore } from "../stores/ui";
import { formatDate } from "../utils/date";
import { useSettingsStore } from "../stores/settings";
import type { Task } from "../types";
import EmptyState from "../components/common/EmptyState.vue";
import AppIcon from "../components/common/AppIcon.vue";

const tasks = useTasksStore();
const ui = useUiStore();
const settings = useSettingsStore();
const { t } = useI18n();

onMounted(async () => {
  await tasks.loadTrash();
});

async function restore(task: Task) {
  await tasks.restore(task.id);
  ui.toast(t("toast.taskRestored"), "success");
  await tasks.loadTrash();
}

async function purge(task: Task) {
  const ok = await ui.askConfirm({ title: t("common.delete"), message: task.title, danger: true });
  if (!ok) return;
  await tasks.purge(task.id);
  ui.toast(t("toast.taskDeleted"), "success");
  await tasks.loadTrash();
}

async function empty() {
  const ok = await ui.askConfirm({ title: t("nav.emptyTrash"), message: t("task.emptyTrashConfirm"), danger: true });
  if (!ok) return;
  const n = await tasks.emptyTrash();
  ui.toast(t("toast.tasksDeleted", { n }), "success");
  await tasks.loadTrash();
}
</script>

<template>
  <div class="trash">
    <header class="head">
      <h2>{{ t("nav.trash") }}</h2>
      <span class="count">{{ tasks.tasks.length }}</span>
      <div class="spacer" />
      <button type="button" class="btn-danger" :disabled="tasks.tasks.length === 0" @click="empty">
        {{ t("nav.emptyTrash") }}
      </button>
    </header>
    <div class="body scroll">
      <div v-for="task in tasks.tasks" :key="task.id" class="row">
        <AppIcon name="trash" :size="14" />
        <span class="title text-truncate">{{ task.title }}</span>
        <span v-if="task.dueDate" class="date">{{ formatDate(task.dueDate, settings.values["datetime.dateFormat"] || "YYYY-MM-DD") }}</span>
        <button type="button" class="restore" @click="restore(task)">{{ t("common.undo") }}</button>
        <button type="button" class="danger" @click="purge(task)">{{ t("common.delete") }}</button>
      </div>
      <EmptyState v-if="tasks.tasks.length === 0" icon="trash" :title="t('common.empty')" />
    </div>
  </div>
</template>

<style scoped>
.trash {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}
.head h2 {
  font-size: calc(16px * var(--fs-scale, 1));
}
.count {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}
.row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: calc(13px * var(--fs-scale, 1));
}
.title {
  flex: 1;
  color: var(--text);
}
.date {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.restore,
.danger {
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 3px 8px;
  border: 1px solid var(--border);
}
.danger {
  color: var(--danger);
}
</style>