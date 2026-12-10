<script setup lang="ts">
// 极简任务详情：标题 + 日期 + 正文 + 子任务；提醒/附件/清单等收进「更多选项」。
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { taskInput } from "../../utils/inputs";
import DetailTitle from "./DetailTitle.vue";
import DetailSchedule from "./DetailSchedule.vue";
import DueDateChip from "./DueDateChip.vue";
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
const moreOpen = ref(false);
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
</script>

<template>
  <div v-if="detail" class="detail">
    <div class="toolbar">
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
      <div class="due-row">
        <DueDateChip :task="detail.task" prominent with-icon />
      </div>
      <NotesEditor :task="detail.task" />
      <SubtaskList :parent="detail.task" :subtasks="detail.subtasks ?? []" />

      <button type="button" class="more-toggle" @click="moreOpen = !moreOpen">
        <AppIcon :name="moreOpen ? 'chevronDown' : 'chevronRight'" :size="12" />
        <span>{{ t("common.more") }}</span>
      </button>
      <div v-if="moreOpen" class="more-body">
        <ReminderList :task="detail.task" :reminders="detail.reminders ?? []" />
        <AttachmentList :task="detail.task" :attachments="detail.attachments ?? []" />
        <DetailSchedule :task="detail.task" />
      </div>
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
  left: 0;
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
  padding: 2px 18px 28px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow-y: auto;
}
.due-row {
  display: flex;
  align-items: center;
}
.more-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  align-self: flex-start;
  font-size: 12px;
  color: var(--text-muted);
  padding: 4px 0;
  margin-top: 6px;
}
.more-toggle:hover {
  color: var(--text-secondary);
}
.more-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-top: 4px;
  border-top: 1px solid var(--border);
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
