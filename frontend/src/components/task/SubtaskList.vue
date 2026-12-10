<script setup lang="ts">
// 子任务列表：拖拽既可以把外部任务拖进来变成子任务，也可以把子任务拖出去变成独立任务。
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

// 从别处拖到「子任务」区域：挂到当前任务下面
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
  <section class="subtasks" :class="{ 'drop-active': dropActive }" @dragover.prevent="dropActive = true" @dragleave="dropActive = false" @drop.prevent="onDrop">
    <header class="head">
      <span class="label">{{ t("task.subtasks") }}</span>
      <span v-if="subtasks.length" class="progress">{{ done }}/{{ subtasks.length }}</span>
      <button type="button" class="add" @click="beginAdd">
        <AppIcon name="plus" :size="14" /> {{ t("task.addSubtask") }}
      </button>
    </header>
    <div
      v-for="subtask in subtasks"
      :key="subtask.id"
      class="item"
      draggable="true"
      @dragstart="onDragStart(subtask, $event)"
      @dragend="drag.end()"
    >
      <TaskCheckbox :done="subtask.status === 'done'" @toggle="toggle(subtask)" />
      <button type="button" class="title" @click="tasks.select(subtask.id)">
        {{ subtask.title }}
      </button>
      <button type="button" class="remove" :title="t('common.delete')" @click="remove(subtask)">
        <AppIcon name="x" :size="13" />
      </button>
    </div>
    <div v-if="adding" class="item">
      <span class="dot-placeholder" />
      <input
        ref="inputRef"
        v-model="draft"
        type="text"
        :placeholder="t('task.subtaskPlaceholder')"
        @keydown.enter.prevent="add"
        @keydown.esc="adding = false"
        @blur="add"
      />
    </div>
  </section>
</template>

<style scoped>
.subtasks {
  display: flex;
  flex-direction: column;
  gap: 2px;
  border-radius: 8px;
  transition: background-color 0.12s ease;
}
.subtasks.drop-active {
  background: var(--bg-active);
  outline: 1px dashed var(--accent);
  outline-offset: 3px;
}
.head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 2px;
}
.label {
  font-size: 12px;
  color: var(--text-muted);
}
.progress {
  font-size: 11px;
  color: var(--text-muted);
}
.add {
  margin-left: auto;
  font-size: 11px;
  color: var(--text-muted);
  display: inline-flex;
  align-items: center;
  gap: 3px;
}
.item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 3px 2px;
  border-radius: 6px;
  cursor: grab;
}
.item:hover {
  background: var(--bg-hover);
}
.title {
  flex: 1;
  text-align: left;
  font-size: 13px;
  color: var(--text);
  padding: 2px 0;
}
.remove {
  color: var(--text-muted);
  padding: 2px;
  opacity: 0;
  cursor: pointer;
}
.item:hover .remove {
  opacity: 1;
}
.dot-placeholder {
  width: 18px;
  flex: none;
}
</style>
