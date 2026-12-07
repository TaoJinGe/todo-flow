<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { taskInput } from "../../utils/inputs";
import DetailTitle from "./DetailTitle.vue";
import DetailSchedule from "./DetailSchedule.vue";
import SubtaskList from "./SubtaskList.vue";
import NotesEditor from "./NotesEditor.vue";
import ReminderList from "./ReminderList.vue";
import AttachmentList from "./AttachmentList.vue";
import AppIcon from "../common/AppIcon.vue";

const tasks = useTasksStore();
const settings = useSettingsStore();
const ui = useUiStore();
const { t } = useI18n();

const menuOpen = ref(false);
const detail = computed(() => tasks.detail);

async function remove() {
  const task = detail.value?.task;
  if (!task) return;
  if (settings.confirmDelete) {
    const ok = await ui.askConfirm({
      title: t("task.delete"),
      message: t("task.deleteConfirm", { title: task.title }),
      danger: true,
    });
    if (!ok) return;
  }
  await tasks.remove(task.id);
  ui.toast(t("toast.taskDeleted"), "success");
  menuOpen.value = false;
}

async function duplicate() {
  const task = detail.value?.task;
  if (!task) return;
  await tasks.duplicate(task.id);
  ui.toast(t("toast.taskCreated"), "success");
  menuOpen.value = false;
}

async function togglePin() {
  const task = detail.value?.task;
  if (!task) return;
  await tasks.update(taskInput({ id: task.id, pinned: !task.pinned }));
  menuOpen.value = false;
}

function formatStamp(value: string): string {
  if (!value) return "";
  try {
    return new Date(value).toLocaleString();
  } catch {
    return value;
  }
}
</script>

<template>
  <div v-if="detail" class="detail">
    <div class="toolbar">
      <span class="id muted">#{{ detail.task.id.slice(0, 6) }}</span>
      <button
        type="button"
        class="icon"
        :title="detail.task.pinned ? t('task.unpin') : t('task.pin')"
        :class="{ pinned: detail.task.pinned }"
        @click="togglePin"
      >
        <AppIcon name="pin" :size="15" />
      </button>
      <div class="more-wrap">
        <button type="button" class="icon" @click="menuOpen = !menuOpen"><AppIcon name="more" :size="15" /></button>
        <div v-if="menuOpen" class="menu">
          <button type="button" @click="duplicate">{{ t("task.duplicate") }}</button>
          <button type="button" class="danger" @click="remove">{{ t("task.delete") }}</button>
        </div>
      </div>
      <button type="button" class="icon" :title="t('common.close')" @click="tasks.clearSelection()">
        <AppIcon name="x" :size="15" />
      </button>
    </div>

    <div class="body scroll">
      <DetailTitle :task="detail.task" />
      <div class="stamps">
        <span v-if="detail.task.completedAt">
          {{ t("task.completedAt") }} {{ formatStamp(detail.task.completedAt) }}
        </span>
        <span>{{ t("task.createdAt") }} {{ formatStamp(detail.task.createdAt) }}</span>
      </div>
      <DetailSchedule :task="detail.task" />
      <SubtaskList :parent="detail.task" :subtasks="detail.subtasks ?? []" />
      <NotesEditor :task="detail.task" />
      <ReminderList :task="detail.task" :reminders="detail.reminders ?? []" />
      <AttachmentList :task="detail.task" :attachments="detail.attachments ?? []" />
    </div>
  </div>
  <div v-else class="placeholder">
    <AppIcon name="list" :size="28" />
    <p>{{ t("task.selectTask") }}</p>
  </div>
</template>

<style scoped>
.detail {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
}
.id {
  flex: 1;
  font-size: 11px;
}
.icon {
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.icon.pinned {
  color: var(--accent);
}
.more-wrap {
  position: relative;
}
.menu {
  position: absolute;
  right: 0;
  top: 28px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 7px;
  box-shadow: var(--shadow-md);
  padding: 4px;
  min-width: 140px;
  z-index: 30;
}
.menu button {
  display: block;
  width: 100%;
  text-align: left;
  font-size: 12px;
  padding: 6px 8px;
}
.menu button.danger {
  color: var(--danger);
}
.body {
  flex: 1;
  min-height: 0;
  padding: 14px 16px 24px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  overflow-y: auto;
}
.stamps {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 11px;
  color: var(--text-muted);
  margin-top: -6px;
}
.placeholder {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--text-muted);
  font-size: 12px;
}
</style>