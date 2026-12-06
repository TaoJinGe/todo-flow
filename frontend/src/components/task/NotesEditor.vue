<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { renderMarkdown } from "../../utils/markdown";

const props = defineProps<{ task: Task }>();
const tasks = useTasksStore();
const { t } = useI18n();

const mode = ref<"edit" | "preview">("edit");
const draft = ref(props.task.notes ?? "");
const preview = computed(() => renderMarkdown(draft.value));
let timer: number | undefined;

watch(
  () => props.task.id,
  () => {
    draft.value = props.task.notes ?? "";
  },
);

function scheduleSave() {
  window.clearTimeout(timer);
  timer = window.setTimeout(() => save(), 500);
}

async function save() {
  if (draft.value === (props.task.notes ?? "")) return;
  await tasks.patch(props.task.id, { notes: draft.value });
}

async function switchTo(target: "edit" | "preview") {
  await save();
  mode.value = target;
}
</script>

<template>
  <section class="notes">
    <header class="head">
      <span class="label">{{ t("task.notes") }}</span>
      <div class="tabs">
        <button type="button" :class="{ active: mode === 'edit' }" @click="switchTo('edit')">
          {{ t("task.editNotes") }}
        </button>
        <button type="button" :class="{ active: mode === 'preview' }" @click="switchTo('preview')">
          {{ t("task.previewNotes") }}
        </button>
      </div>
    </header>
    <textarea
      v-if="mode === 'edit'"
      v-model="draft"
      rows="5"
      :placeholder="t('task.notesPlaceholder')"
      @input="scheduleSave"
      @blur="save"
    />
    <div v-else class="preview markdown" v-html="preview || `<span class='muted'>${t('common.empty')}</span>`" />
  </section>
</template>

<style scoped>
.notes {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.label {
  font-size: 12px;
  color: var(--text-secondary);
}
.tabs {
  display: flex;
  gap: 2px;
  background: var(--bg-hover);
  border-radius: 6px;
  padding: 2px;
}
.tabs button {
  font-size: 11px;
  padding: 2px 8px;
  color: var(--text-muted);
}
.tabs button.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
textarea {
  width: 100%;
  resize: vertical;
  min-height: 90px;
  font-size: 13px;
  line-height: 1.6;
}
.preview {
  min-height: 60px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--text-secondary);
  border: 1px dashed var(--border);
  border-radius: 6px;
  padding: 8px 10px;
}
</style>