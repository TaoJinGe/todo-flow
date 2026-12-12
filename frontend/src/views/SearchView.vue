<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../stores/tasks";
import type { Task } from "../types";
import { taskQuery } from "../utils/inputs";
import TaskRow from "../components/task/TaskRow.vue";
import EmptyState from "../components/common/EmptyState.vue";
import AppIcon from "../components/common/AppIcon.vue";

const route = useRoute();
const router = useRouter();
const tasks = useTasksStore();
const { t } = useI18n();

const keyword = ref(String(route.query.q ?? ""));
const filter = ref<"all" | "open" | "done">("all");

async function search() {
  const q = keyword.value.trim();
  if (q) router.replace({ path: "/search", query: { q } });
  await tasks.load(
    taskQuery({
      view: "all",
      keyword: q,
      includeCompleted: filter.value !== "open",
      completedOnly: filter.value === "done",
      limit: 300,
    }),
  );
}

onMounted(search);
watch(() => route.query.q, (value) => {
  keyword.value = String(value ?? "");
  search();
});
watch(filter, search);

async function toggle(task: Task) {
  await tasks.toggleDone(task);
}

function setFilter(value: "all" | "open" | "done") {
  filter.value = value;
}
</script>

<template>
  <div class="search-view">
    <header class="head">
      <div class="box">
        <AppIcon name="search" :size="16" />
        <input
          v-model="keyword"
          type="search"
          autofocus
          :placeholder="t('search.placeholder')"
          @keydown.enter.prevent="search"
        />
        <button type="button" class="btn-primary" @click="search">{{ t("common.search") }}</button>
      </div>
      <div class="filters">
        <button type="button" :class="{ active: filter === 'all' }" @click="setFilter('all')">{{ t("search.filterAll") }}</button>
        <button type="button" :class="{ active: filter === 'open' }" @click="setFilter('open')">{{ t("search.filterIncomplete") }}</button>
        <button type="button" :class="{ active: filter === 'done' }" @click="setFilter('done')">{{ t("search.filterCompleted") }}</button>
        <span class="result-count">{{ t("search.results", { n: tasks.tasks.length }) }}</span>
      </div>
    </header>
    <div class="body scroll">
      <TaskRow
        v-for="task in tasks.tasks"
        :key="task.id"
        :task="task"
        :selected="tasks.selectedId === task.id"
        @toggle="toggle(task)"
        @select="tasks.select(task.id)"
      />
      <EmptyState
        v-if="tasks.tasks.length === 0"
        icon="search"
        :title="keyword ? t('search.empty') : t('search.hint')"
      />
    </div>
  </div>
</template>

<style scoped>
.search-view {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.head {
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
  padding: 12px 14px 8px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.box {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 4px 6px 4px 10px;
  color: var(--text-muted);
}
.box input {
  flex: 1;
  border: none;
  background: transparent;
  box-shadow: none;
}
.box button {
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 5px 10px;
}
.filters {
  display: flex;
  gap: 6px;
  align-items: center;
}
.filters button {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  padding: 3px 8px;
}
.filters button.active {
  background: var(--bg-active);
  color: var(--text);
}
.result-count {
  margin-left: auto;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}
</style>