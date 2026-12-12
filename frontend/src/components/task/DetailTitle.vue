<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { taskInput } from "../../utils/inputs";
import { useTasksStore } from "../../stores/tasks";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task }>();
const tasks = useTasksStore();
const { t } = useI18n();

const draft = ref(props.task.title);
const saving = ref(false);
const input = ref<HTMLTextAreaElement | null>(null);

// 同步或冲突可能替换任务标题：输入框未聚焦时跟随远端，聚焦时不打断用户输入。
watch(
  () => [props.task.id, props.task.title, props.task.updatedAt],
  () => {
    if (document.activeElement === input.value) return;
    draft.value = props.task.title;
  },
);

// 标题随手打随手长：不限行数，超过弹窗高度时由外层 .title-area 滚动
function autosize() {
  const el = input.value;
  if (!el) return;
  el.style.height = "auto";
  el.style.height = `${el.scrollHeight}px`;
}

watch(
  () => [props.task.id, props.task.title],
  async () => {
    await nextTick();
    autosize();
  },
  { immediate: true },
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
    <textarea
      ref="input"
      v-model="draft"
      class="title-input"
      rows="1"
      :class="{ done }"
      @input="autosize"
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
  font-size: calc(17px * var(--fs-scale, 1));
  font-weight: 600;
  line-height: 1.4;
  resize: none;
  padding: 0;
  box-shadow: none;
  min-height: 26px;
  /* 不限行数：高度由内容决定，外层负责在过长时滚动 */
  overflow: hidden;
  white-space: pre-wrap;
  word-break: break-word;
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
