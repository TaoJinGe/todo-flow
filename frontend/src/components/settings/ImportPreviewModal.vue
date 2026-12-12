<script setup lang="ts">
// 导入预览弹层：展示解析统计与错误，确认后才真正写库。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { ImportResult } from "../../types";
import ModalShell from "../common/ModalShell.vue";
import { fileName } from "./settingsFormat";

const props = defineProps<{ path: string; result: ImportResult; busy?: boolean }>();
const emit = defineEmits<{ close: []; apply: [] }>();

const { t, te } = useI18n();

const sourceLabel = computed(() => {
  const key = `data.source.${props.result.source}`;
  return te(key) ? t(key) : props.result.source;
});

const errors = computed(() => (props.result.errors ?? []).filter(Boolean));
</script>

<template>
  <ModalShell :title="t('data.previewTitle')" width="540px" @close="emit('close')">
    <div class="preview">
      <p class="file" :title="path">{{ fileName(path) }}</p>
      <p class="source">{{ t("data.previewSource", { source: sourceLabel }) }}</p>
      <ul class="stats">
        <li>
          <span>{{ t("data.importPreview") }}</span>
          <strong>{{ result.preview }}</strong>
        </li>
        <li>
          <span>{{ t("task.title") }}</span>
          <strong>{{ result.tasks }}</strong>
        </li>
        <li>
          <span>{{ t("nav.lists") }}</span>
          <strong>{{ result.lists }}</strong>
        </li>
        <li>
          <span>{{ t("task.tags") }}</span>
          <strong>{{ result.tags }}</strong>
        </li>
        <li>
          <span>{{ t("habits.title") }}</span>
          <strong>{{ result.habits }}</strong>
        </li>
        <li>
          <span>{{ t("habits.history") }}</span>
          <strong>{{ result.logs }}</strong>
        </li>
      </ul>
      <p class="counts">
        {{
          t("data.previewCounts", {
            tasks: result.tasks,
            lists: result.lists,
            tags: result.tags,
            habits: result.habits,
            logs: result.logs,
          })
        }}
      </p>
      <p v-if="result.skipped > 0" class="skipped">{{ t("data.previewSkipped", { n: result.skipped }) }}</p>
      <div v-if="errors.length" class="errors">
        <p class="errors-title">{{ t("data.previewErrors", { n: errors.length }) }}</p>
        <ul class="error-list scroll">
          <li v-for="(message, index) in errors" :key="index">{{ message }}</li>
        </ul>
      </div>
      <p class="note">{{ t("data.previewNoWrite") }}</p>
    </div>
    <template #footer>
      <button type="button" class="btn-ghost" :disabled="busy" @click="emit('close')">
        {{ t("common.cancel") }}
      </button>
      <button type="button" class="btn-primary" :disabled="busy" @click="emit('apply')">
        {{ busy ? t("common.loading") : t("data.applyImport") }}
      </button>
    </template>
  </ModalShell>
</template>

<style scoped>
.file {
  margin: 0 0 2px;
  font-size: calc(13px * var(--fs-scale, 1));
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  word-break: break-all;
}
.source {
  margin: 0 0 10px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 6px 12px;
  margin: 0 0 10px;
}
.stats li {
  display: flex;
  justify-content: space-between;
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--text-secondary);
}
.stats strong {
  color: var(--text);
  font-weight: 600;
}
.counts,
.skipped,
.note {
  margin: 0 0 6px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.skipped {
  color: var(--warning);
}
.note {
  color: var(--text-muted);
  margin-bottom: 0;
}
.errors-title {
  margin: 10px 0 4px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
.error-list {
  max-height: 120px;
  margin: 0;
  padding-left: 16px;
  list-style: disc;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
  line-height: 1.5;
}
</style>