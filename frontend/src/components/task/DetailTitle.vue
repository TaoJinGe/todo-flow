<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { taskInput } from "../../utils/inputs";
import { useTasksStore } from "../../stores/tasks";
import TaskCheckbox from "./TaskCheckbox.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task }>();
const tasks = useTasksStore();
const { t } = useI18n();

const draft = ref(props.task.title);
const saving = ref(false);

watch(
  () => props.task.id,
  () => {
    draft.value = props.task.title;
  },
);

const done = computed(() => props.task.status === "done");

async function saveTitle() {
  const value = draft.value.trim();
  if (!value || value === props.task.title) {
    draft.value = props.task.title;
    return;
  }
  saving.value = true;
  try {
    await tasks.update(taskInput({ id: props.task.id, title: value }));
  } finally {
    saving.value = false;
  }
}

async function toggle() {
  await tasks.toggleDone(props.task);
}
</script>

<template>
  <div class="title-block">
    <TaskCheckbox :done="done" :title="t('task.complete')" @toggle="toggle" />
    <textarea
      v-model="draft"
      class="title-input"
      rows="1"
      :class="{ done }"
      @blur="saveTitle"
      @keydown.enter.exact.prevent="saveTitle"
    />
    <span v-if="saving" class="saving"><AppIcon name="refresh" :size="14" /></span>
  </div>
</template>

<style scoped>
.title-block {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 4px 0;
}
.title-input {
  flex: 1;
  border: none;
  background: transparent;
  font-size: 17px;
  font-weight: 600;
  line-height: 1.4;
  resize: none;
  padding: 0;
  box-shadow: none;
  min-height: 26px;
}
.title-input:focus {
  box-shadow: none;
}
.title-input.done {
  text-decoration: line-through;
  color: var(--text-muted);
}
.saving {
  color: var(--text-muted);
  padding-top: 4px;
}
</style>