<script setup lang="ts">
// 关联任务选择：默认使用任务 Store 的当前视图，并提供后端关键词搜索补充候选。
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { platform } from "../../platform";
import { useTasksStore } from "../../stores/tasks";
import { taskQuery } from "../../utils/inputs";
import type { Task } from "../../types";
import AppIcon from "../common/AppIcon.vue";

defineProps<{ modelValue: string }>();
const emit = defineEmits<{ "update:modelValue": [value: string] }>();

const { t } = useI18n();
const tasks = useTasksStore();

const keyword = ref("");
const remote = ref<Task[]>([]);
const fallback = ref<Task[]>([]);
const loading = ref(false);
let searchTimer: number | undefined;

const options = computed<Task[]>(() => {
  const seen = new Set<string>();
  const result: Task[] = [];
  for (const task of [...tasks.visibleTasks, ...fallback.value, ...remote.value]) {
    if (!task || seen.has(task.id)) continue;
    seen.add(task.id);
    result.push(task);
  }
  return result;
});

function onChange(event: Event) {
  emit("update:modelValue", (event.target as HTMLSelectElement).value);
}

async function loadFallback() {
  if (tasks.visibleTasks.length > 0) return;
  try {
    fallback.value = await platform.tasks.list(
      taskQuery({ view: "all", includeCompleted: false, limit: 200 }),
    );
  } catch {
    fallback.value = [];
  }
}

function onSearch() {
  const text = keyword.value.trim();
  window.clearTimeout(searchTimer);
  if (!text) {
    remote.value = [];
    return;
  }
  searchTimer = window.setTimeout(async () => {
    loading.value = true;
    try {
      remote.value = await platform.tasks.search(text);
    } catch {
      remote.value = [];
    } finally {
      loading.value = false;
    }
  }, 250);
}

onMounted(loadFallback);
onBeforeUnmount(() => window.clearTimeout(searchTimer));
</script>

<template>
  <div class="picker">
    <span class="label"><AppIcon name="link" :size="14" />{{ t("focus.associateTask") }}</span>
    <div class="search">
      <AppIcon name="search" :size="14" />
      <input
        v-model="keyword"
        type="search"
        :placeholder="t('focus.pickTaskPlaceholder')"
        @input="onSearch"
      />
      <span v-if="loading" class="muted">{{ t("common.loading") }}</span>
    </div>
    <select :value="modelValue" @change="onChange">
      <option value="">{{ t("focus.noTask") }}</option>
      <option v-for="task in options" :key="task.id" :value="task.id">{{ task.title }}</option>
    </select>
  </div>
</template>

<style scoped>
.picker {
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: 100%;
  max-width: 520px;
}
.label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.search {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-input);
  color: var(--text-muted);
  font-size: calc(12px * var(--fs-scale, 1));
}
.search:focus-within {
  border-color: var(--accent);
}
.search input {
  flex: 1;
  border: 0;
  background: transparent;
  padding: 6px 0;
  font-size: calc(12px * var(--fs-scale, 1));
  box-shadow: none;
}
.search input:focus {
  box-shadow: none;
}
select {
  width: 100%;
  font-size: calc(12px * var(--fs-scale, 1));
}
</style>