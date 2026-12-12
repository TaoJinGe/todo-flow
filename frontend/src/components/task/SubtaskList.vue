<script setup lang="ts">
// 正文里的待办行：缩进显示、可勾选、可拖拽；末尾一行「添加待办」直接输入，回车即可新增。
import { computed, nextTick, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { useTaskDrag } from "../../composables/useTaskDrag";
import { taskInput } from "../../utils/inputs";
import TaskCheckbox from "./TaskCheckbox.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ parent: Task; subtasks: Task[] }>();
const tasks = useTasksStore();
const drag = useTaskDrag();
const { t } = useI18n();

const draft = ref("");
const adding = ref(false);
const inputRef = ref<HTMLInputElement | null>(null);
const dropActive = ref(false);

const done = computed(() => props.subtasks.filter((item) => item.status === "done").length);

async function beginAdd() {
  adding.value = true;
  await nextTick();
  inputRef.value?.focus();
}

async function add() {
  const title = draft.value.trim();
  if (!title) {
    adding.value = false;
    return;
  }
  await tasks.create(taskInput({ title, parentId: props.parent.id, listId: props.parent.listId }));
  draft.value = "";
  await tasks.reloadSelection();
  await nextTick();
  inputRef.value?.focus();
}

async function toggle(subtask: Task) {
  await tasks.toggleDone(subtask);
  await tasks.reloadSelection();
}

async function remove(subtask: Task) {
  await tasks.remove(subtask.id);
  await tasks.reloadSelection();
}

function onDragStart(subtask: Task, event: DragEvent) {
  event.dataTransfer?.setData("text/plain", subtask.id);
  if (event.dataTransfer) event.dataTransfer.effectAllowed = "move";
  drag.start({ id: subtask.id, parentId: props.parent.id, title: subtask.title });
}

async function onDrop() {
  dropActive.value = false;
  const item = drag.dragging.value;
  drag.end();
  if (!item || item.parentId === props.parent.id || item.id === props.parent.id) return;
  await tasks.patch(item.id, { parentId: props.parent.id, listId: props.parent.listId });
  await tasks.reloadSelection();
}
</script>

<template>
  <div
    class="checklist"
    :class="{ 'drop-active': dropActive }"
    @dragover.prevent="dropActive = true"
    @dragleave="dropActive = false"
    @drop.prevent="onDrop"
  >
    <!-- 添加条放在待办行上面 -->
    <div v-if="adding" class="line">
      <span class="box-placeholder" />
      <input
        ref="inputRef"
        v-model="draft"
        type="text"
        class="line-input"
        :placeholder="t('task.subtaskPlaceholder')"
        @keydown.enter.prevent="add"
        @keydown.esc="adding = false"
        @blur="add"
      />
    </div>
    <button v-else type="button" class="add-line" @click="beginAdd">
      <AppIcon name="plus" :size="14" />
      <span>{{ t("board.addTask") }}</span>
      <span v-if="subtasks.length" class="progress">{{ done }}/{{ subtasks.length }}</span>
    </button>

    <div
      v-for="subtask in subtasks"
      :key="subtask.id"
      class="line"
      draggable="true"
      @dragstart="onDragStart(subtask, $event)"
      @dragend="drag.end()"
    >
      <TaskCheckbox :done="subtask.status === 'done'" @toggle="toggle(subtask)" />
      <button type="button" class="text" @click="tasks.select(subtask.id)">{{ subtask.title }}</button>
      <button type="button" class="remove" :title="t('common.delete')" @click="remove(subtask)">
        <AppIcon name="x" :size="13" />
      </button>
    </div>
  </div>
</template>

<style scoped>
/* 缩进对齐正文，视觉上就是正文里的一串待办行 */
.checklist {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding-left: 2px;
  border-radius: 8px;
}
.checklist.drop-active {
  background: var(--bg-active);
  outline: 1px dashed var(--accent);
  outline-offset: 3px;
}
.line {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 3px 4px;
  border-radius: 6px;
  cursor: grab;
}
.line:hover {
  background: var(--bg-hover);
}
.text {
  flex: 1;
  text-align: left;
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text);
  padding: 2px 0;
}
.remove {
  color: var(--text-muted);
  padding: 2px;
  opacity: 0;
  cursor: pointer;
}
.line:hover .remove {
  opacity: 1;
}
.box-placeholder {
  width: 18px;
  flex: none;
}
.line-input {
  flex: 1;
  height: 24px;
  padding: 0 6px;
  border-radius: 6px;
  font-size: calc(13px * var(--fs-scale, 1));
}
/* 与看板上的「添加任务」整条同款：浅灰底、圆角、点开变输入框 */
.add-line {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 7px 9px;
  border-radius: 8px;
  /* 与正文拉开一点距离，别占正文的视觉空间 */
  margin: 12px 0 4px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  background: var(--bg-sidebar);
  text-align: left;
}
.add-line:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.progress {
  margin-left: auto;
  font-size: calc(11px * var(--fs-scale, 1));
}
</style>
