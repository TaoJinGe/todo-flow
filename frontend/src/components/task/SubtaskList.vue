<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { taskInput } from "../../utils/inputs";
import TaskCheckbox from "./TaskCheckbox.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ parent: Task; subtasks: Task[] }>();
const tasks = useTasksStore();
const { t } = useI18n();

const draft = ref("");
const adding = ref(false);
const inputRef = ref<HTMLInputElement | null>(null);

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
</script>

<template>
  <section class="subtasks">
    <header class="head">
      <span class="label">{{ t("task.subtasks") }}</span>
      <span v-if="subtasks.length" class="progress">{{ done }}/{{ subtasks.length }}</span>
      <button type="button" class="add" @click="beginAdd">
        <AppIcon name="plus" :size="14" /> {{ t("task.addSubtask") }}
      </button>
    </header>
    <div v-for="subtask in subtasks" :key="subtask.id" class="item">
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
  gap: 4px;
  border-top: 1px solid var(--border);
  padding-top: 10px;
}
.head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 2px;
}
.label {
  font-size: 12px;
  color: var(--text-secondary);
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
  padding: 3px 0;
}
.title {
  flex: 1;
  text-align: left;
  font-size: 13px;
  color: var(--text);
  padding: 2px 0;
}
.title:hover {
  background: transparent;
  color: var(--accent);
}
.remove {
  color: var(--text-muted);
  padding: 2px;
  opacity: 0;
}
.item:hover .remove {
  opacity: 1;
}
.dot-placeholder {
  width: 18px;
  flex: none;
}
</style>