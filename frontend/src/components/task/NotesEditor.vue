<script setup lang="ts">
// 极简正文编辑：没有「编辑/预览」切换，就是一个能和标题连排的纯文本框。
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { platform } from "../../platform";

const props = defineProps<{ task: Task }>();
const tasks = useTasksStore();
const { t } = useI18n();

const draft = ref(props.task.notes ?? "");
const box = ref<HTMLTextAreaElement | null>(null);
let timer: number | undefined;
let currentTask = props.task;

watch(
  () => props.task,
  (task) => {
    currentTask = task;
  },
);

watch(
  () => props.task.id,
  async () => {
    window.clearTimeout(timer);
    await flush();
    currentTask = props.task;
    draft.value = currentTask.notes ?? "";
    autosize();
  },
);

let disposeQuit: (() => void) | null = null;

onMounted(() => {
  window.addEventListener("beforeunload", onBeforeUnload);
  disposeQuit = platform.events.on("app:before-quit", () => {
    window.clearTimeout(timer);
    void flush();
  });
  autosize();
});

onBeforeUnmount(() => {
  window.clearTimeout(timer);
  void flush();
  window.removeEventListener("beforeunload", onBeforeUnload);
  disposeQuit?.();
});

function onBeforeUnload() {
  window.clearTimeout(timer);
  void flush();
}

// 随内容长高，避免固定 5 行造成的空白
function autosize() {
  const el = box.value;
  if (!el) return;
  el.style.height = "auto";
  el.style.height = `${Math.min(el.scrollHeight, 420)}px`;
}

function scheduleSave() {
  autosize();
  window.clearTimeout(timer);
  timer = window.setTimeout(() => {
    void flush();
  }, 500);
}

async function flush() {
  if (draft.value === (currentTask.notes ?? "")) return;
  await tasks.patch(currentTask.id, { notes: draft.value });
  currentTask = { ...currentTask, notes: draft.value };
}

async function save() {
  await flush();
}
</script>

<template>
  <textarea
    ref="box"
    v-model="draft"
    class="notes-input"
    rows="1"
    :placeholder="t('task.notesPlaceholder')"
    @input="scheduleSave"
    @blur="save"
  />
</template>

<style scoped>
.notes-input {
  width: 100%;
  min-height: 56px;
  padding: 0;
  border: none;
  background: transparent;
  font-size: 13px;
  line-height: 1.65;
  color: var(--text);
  resize: none;
  outline: none;
  overflow: hidden;
}
.notes-input::placeholder {
  color: var(--text-muted);
}
.notes-input:focus {
  box-shadow: none;
  border: none;
}
</style>
