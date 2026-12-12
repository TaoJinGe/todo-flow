<script setup lang="ts">
// 极简任务详情：标题 + 日期 + 正文 + 正文里的可勾选待办行。
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { taskInput } from "../../utils/inputs";
import DetailTitle from "./DetailTitle.vue";
import DueDateChip from "./DueDateChip.vue";
import BodyEditor from "./BodyEditor.vue";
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

    <div class="doc">
      <!-- 标题区：随内容长高，长到一定程度才内部滚动，始终给正文留出空间 -->
      <div class="title-area">
        <DetailTitle :task="detail.task" />
      </div>
      <div class="due-row">
        <DueDateChip :task="detail.task" prominent with-icon />
      </div>
      <BodyEditor :task="detail.task" :subtasks="detail.subtasks ?? []" />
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
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 6px 8px;
}
.menu button.danger {
  color: var(--danger);
}
/* 文档区：标题在上、正文紧贴其下；标题过高时自身滚动，正文保底 128px */
.doc {
  flex: 1;
  min-height: 0;
  padding: 2px 18px 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.title-area {
  flex: 0 1 auto;
  min-height: 0;
  overflow-y: auto;
  scrollbar-gutter: stable;
}
.due-row {
  display: flex;
  align-items: center;
}
/* 弹窗里的日期做成明显的胶囊按钮：没有日期时也能一眼看到「设置日期」 */
.due-row :deep(.due) {
  padding: 3px 9px;
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--text-secondary);
  background: var(--bg-elevated);
}
.due-row :deep(.due:hover) {
  border-color: var(--accent);
  color: var(--accent);
}
.placeholder {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--text-muted);
  font-size: calc(12px * var(--fs-scale, 1));
}
</style>
