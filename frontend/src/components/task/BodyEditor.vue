<script setup lang="ts">
// 正文混排编辑区：文字块与子任务行按 notes 中的顺序交错显示。
// 每行左侧一个「+」用于在该行之后插入一条子任务，行内其余区域进入文字编辑。
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { taskInput } from "../../utils/inputs";
import { useTasksStore } from "../../stores/tasks";
import { nextBlockId, parseBody, serializeBody, type BodyBlock } from "../../utils/bodyDoc";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task; subtasks: Task[] }>();
const tasks = useTasksStore();
const { t } = useI18n();

const blocks = ref<BodyBlock[]>(parseBody(props.task.notes));
const subtaskMap = computed(() => new Map(props.subtasks.map((item) => [item.id, item])));
const textRefs = ref<Record<string, HTMLTextAreaElement | null>>({});
const titleRefs = ref<Record<string, HTMLInputElement | null>>({});
const focusTaskId = ref("");

let saveTimer: ReturnType<typeof setTimeout> | null = null;

// 外部更新（同步/切换任务）时重置块；正在输入时不打断
watch(
  () => [props.task.id, props.task.notes, props.task.updatedAt],
  () => {
    const editing = Object.values(textRefs.value).some((el) => el === document.activeElement);
    if (editing) return;
    blocks.value = parseBody(props.task.notes);
    void nextTick(autosizeAll);
  },
  { immediate: true },
);

watch(
  () => props.subtasks,
  () => {
    // 子任务增减后同步标记：没有标记的补齐，标记失效的移除
    const known = subtaskMap.value;
    const has = (id: string) => known.has(id);
    let changed = false;
    const next: BodyBlock[] = [];
    for (const block of blocks.value) {
      if (block.kind === "task" && !has(block.id)) {
        changed = true;
        continue;
      }
      next.push(block);
    }
    for (const item of props.subtasks) {
      if (!next.some((block) => block.kind === "task" && block.id === item.id)) {
        next.push({ kind: "task", id: item.id });
        changed = true;
      }
    }
    if (changed) {
      blocks.value = next;
      saveNotes();
    }
  },
);

function saveNotes() {
  if (saveTimer) clearTimeout(saveTimer);
  saveTimer = setTimeout(() => {
    void tasks.patch(props.task.id, { notes: serializeBody(blocks.value) });
  }, 400);
}

onBeforeUnmount(() => {
  if (saveTimer) {
    clearTimeout(saveTimer);
    void tasks.patch(props.task.id, { notes: serializeBody(blocks.value) });
  }
});

function autosize(el: HTMLTextAreaElement | null) {
  if (!el) return;
  el.style.height = "auto";
  el.style.height = `${el.scrollHeight}px`;
}

function autosizeAll() {
  for (const el of Object.values(textRefs.value)) autosize(el);
}

/** 点击行首「+」：在该行之后插入一条子任务 */
async function insertAfter(index: number) {
  // 后端不允许空标题：先用占位标题建出来，再聚焦并全选，用户直接输入就会覆盖
  let created: Task | null = null;
  try {
    created = await tasks.create(
      taskInput({ title: t("task.addSubtask"), parentId: props.task.id, listId: props.task.listId }),
    );
  } catch {
    return;
  }
  if (!created) return;
  const next = blocks.value.slice();
  next.splice(index + 1, 0, { kind: "task", id: created.id });
  blocks.value = next;
  await tasks.patch(props.task.id, { notes: serializeBody(next) });
  await tasks.reloadSelection();
  focusTaskId.value = created.id;
  await nextTick();
  titleRefs.value[created.id]?.focus();
  titleRefs.value[created.id]?.select();
}

/** 点「+」旁边的空白：把光标放进该行文字，没有文字块就新建一个 */
async function focusTextAfter(index: number) {
  const block = blocks.value[index];
  if (block && block.kind === "text") {
    textRefs.value[block.id]?.focus();
    return;
  }
  const next = blocks.value.slice();
  next.splice(index + 1, 0, { kind: "text", id: `t${Date.now()}`, text: "" });
  blocks.value = next;
  saveNotes();
  await nextTick();
  const id = next[index + 1]?.id ?? "";
  textRefs.value[id]?.focus();
}

/** 回车：在当前行之后新建一行纯文字，并把光标移过去（自动换行不算新行） */
async function newLineAfter(index: number) {
  const next = blocks.value.slice();
  next.splice(index + 1, 0, { kind: "text", id: nextBlockId(), text: "" });
  blocks.value = next;
  saveNotes();
  await nextTick();
  const created = next[index + 1];
  if (created?.kind === "text") textRefs.value[created.id]?.focus();
}

/** 空行退格：删掉这一行，焦点回到上一行末尾 */
async function removeLineAt(index: number) {
  if (blocks.value.length <= 1) return;
  const next = blocks.value.slice();
  next.splice(index, 1);
  blocks.value = next;
  saveNotes();
  await nextTick();
  const prev = next[Math.max(index - 1, 0)];
  if (prev?.kind === "text") {
    const el = textRefs.value[prev.id];
    el?.focus();
    el?.setSelectionRange(el.value.length, el.value.length);
  }
}
function onTextInput(block: Extract<BodyBlock, { kind: "text" }>, event: Event) {
  block.text = (event.target as HTMLTextAreaElement).value;
  autosize(event.target as HTMLTextAreaElement);
  saveNotes();
}

async function renameSubtask(subtask: Task, event: Event) {
  const title = (event.target as HTMLInputElement).value.trim();
  if (!title || title === subtask.title) return;
  await tasks.patch(subtask.id, { title });
  await tasks.reloadSelection();
}

async function toggleSubtask(subtask: Task) {
  await tasks.toggleDone(subtask);
  await tasks.reloadSelection();
}

async function removeSubtask(subtask: Task) {
  await tasks.remove(subtask.id);
  await tasks.reloadSelection();
}
</script>

<template>
  <div class="doc-body scroll">
    <div v-for="(block, index) in blocks" :key="block.id" class="doc-row">
      <button type="button" class="plus" :title="t('board.addTask')" @click.stop="insertAfter(index)">
        <AppIcon name="plus" :size="13" />
      </button>

      <template v-if="block.kind === 'task'">
        <div class="task-row">
          <input
            class="box"
            type="checkbox"
            :checked="subtaskMap.get(block.id)?.status === 'done'"
            @change="toggleSubtask(subtaskMap.get(block.id)!)"
          />
          <input
            :ref="(el) => (titleRefs[block.id] = el as HTMLInputElement | null)"
            class="task-title"
            type="text"
            :value="subtaskMap.get(block.id)?.title ?? ''"
            :class="{ done: subtaskMap.get(block.id)?.status === 'done' }"
            :placeholder="t('task.subtaskPlaceholder')"
            @blur="renameSubtask(subtaskMap.get(block.id)!, $event)"
            @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
          />
          <button type="button" class="remove" :title="t('common.delete')" @click.stop="removeSubtask(subtaskMap.get(block.id)!)">
            <AppIcon name="x" :size="12" />
          </button>
        </div>
      </template>

      <template v-else>
        <div class="text-row" @click="focusTextAfter(index)">
          <textarea
            :ref="(el) => (textRefs[block.id] = el as HTMLTextAreaElement | null)"
            class="notes-input"
            rows="1"
            :value="block.text"
            :placeholder="index === 0 ? t('task.notesPlaceholder') : ''"
            @input="onTextInput(block, $event)"
            @focus="autosize($event.target as HTMLTextAreaElement)"
            @keydown.enter.exact.prevent="newLineAfter(index)"
            @keydown.backspace="block.text || removeLineAt(index)"
          />
        </div>
      </template>
    </div>

    <!-- 末尾常驻的插入条：没有块时也能开始写正文 / 加子任务 -->
    <div class="doc-row tail">
      <button type="button" class="plus" :title="t('board.addTask')" @click.stop="insertAfter(blocks.length - 1)">
        <AppIcon name="plus" :size="13" />
      </button>
      <button type="button" class="tail-text" @click="focusTextAfter(blocks.length - 1)">
        {{ blocks.length ? "" : t("task.notesPlaceholder") }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.doc-body {
  flex: 1 1 auto;
  /* 保底给正文留出约 5 行，标题再长也不会把正文挤没 */
  min-height: 128px;
  overflow-y: auto;
  padding: 2px 0 10px;
  scrollbar-gutter: stable;
}
.doc-row {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  border-radius: 6px;
}
.doc-row:hover .plus {
  opacity: 1;
}
.plus {
  flex: none;
  width: 16px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-top: 1px;
  color: var(--text-muted);
  /* 常驻一点可见度，避免用户完全发现不了；整行悬停时变实 */
  opacity: 0.3;
  transition: opacity 0.12s ease;
}
.plus:hover {
  color: var(--accent);
}
.text-row {
  flex: 1;
  min-width: 0;
  cursor: text;
}
.notes-input {
  display: block;
  width: 100%;
  /* 纯打字区：不要边框、背景和聚焦光圈 */
  border: none;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  font-size: calc(13px * var(--fs-scale, 1));
  line-height: 1.65;
  color: var(--text);
  padding: 0;
  margin: 0;
  resize: none;
  overflow: hidden;
  word-break: break-word;
}
.notes-input:focus {
  border: none;
  outline: none;
  box-shadow: none;
  background: transparent;
}
.task-row {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 1px 0;
}
.box {
  flex: none;
  width: 14px;
  height: 14px;
  accent-color: var(--accent);
}
.task-title {
  flex: 1;
  min-width: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  font-size: calc(13px * var(--fs-scale, 1));
  line-height: 1.65;
  color: var(--text);
  padding: 0;
  margin: 0;
}
.task-title:focus {
  border: none;
  outline: none;
  box-shadow: none;
  background: transparent;
}
.task-title.done {
  color: var(--text-muted);
  text-decoration: line-through;
}
.remove {
  flex: none;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  opacity: 0;
}
.task-row:hover .remove {
  opacity: 1;
}
.tail {
  min-height: 22px;
}
.tail-text {
  flex: 1;
  text-align: left;
  color: var(--text-muted);
  font-size: calc(13px * var(--fs-scale, 1));
  line-height: 1.65;
  padding: 0;
}
</style>
