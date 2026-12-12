<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { Task, TaskGroup } from "../../types";
import TaskRow from "../task/TaskRow.vue";
import AppIcon from "../common/AppIcon.vue";
import EmptyState from "../common/EmptyState.vue";

const props = defineProps<{
  rows: Task[];
  groups: TaskGroup[];
  grouped: boolean;
  selectionMode: boolean;
  selected: string[];
  selectedId: string;
}>();

const emit = defineEmits<{
  toggle: [task: Task];
  select: [id: string];
  pick: [id: string];
  dragStart: [id: string];
  drop: [task: Task];
  add: [];
}>();

const { t } = useI18n();
const PAGE_SIZE = 200;
const limit = ref(PAGE_SIZE);
const visibleRows = computed(() => props.rows.slice(0, limit.value));
const hasMore = computed(() => !props.grouped && visibleRows.value.length < props.rows.length);
watch(
  () => props.rows,
  () => {
    limit.value = PAGE_SIZE;
  },
);
</script>

<template>
  <div class="rows scroll">
    <button type="button" class="inline-add" @click="emit('add')">
      <AppIcon name="plus" :size="14" /> {{ t("board.addTask") }}
    </button>
    <template v-if="!grouped">
      <div v-if="rows.length" class="section-head">
        <span>{{ t("board.ungrouped") }}</span>
        <span class="section-count">{{ rows.length }}</span>
      </div>
      <div
        v-for="task in visibleRows"
        :key="task.id"
        class="row-wrap"
        draggable="true"
        @dragstart="emit('dragStart', task.id)"
        @dragover.prevent
        @drop="emit('drop', task)"
      >
        <label v-if="selectionMode" class="pick" @click.stop>
          <input type="checkbox" :checked="selected.includes(task.id)" @change="emit('pick', task.id)" />
        </label>
        <TaskRow
          :task="task"
          :selected="selectedId === task.id"
          @toggle="emit('toggle', task)"
          @select="selectionMode ? emit('pick', task.id) : emit('select', task.id)"
        />
      </div>
      <button v-if="hasMore" type="button" class="load-more" @click="limit += PAGE_SIZE">
        {{ t("common.more") }}
      </button>
      <EmptyState v-if="rows.length === 0" :title="t('task.noTasks')" :hint="t('task.noTasksHint')" />
    </template>
    <template v-else>
      <section v-for="group in groups" :key="group.key" class="group">
        <header class="group-head">
          <span>{{ group.label === "ungrouped" ? t("board.ungrouped") : group.label || group.key }}</span>
          <span class="count">{{ (group.tasks ?? []).length }}</span>
        </header>
        <div
          v-for="task in group.tasks ?? []"
          :key="task.id"
          class="row-wrap"
          draggable="true"
          @dragstart="emit('dragStart', task.id)"
          @dragover.prevent
          @drop="emit('drop', task)"
        >
          <label v-if="selectionMode" class="pick" @click.stop>
            <input type="checkbox" :checked="selected.includes(task.id)" @change="emit('pick', task.id)" />
          </label>
          <TaskRow
            :task="task"
            :selected="selectedId === task.id"
            @toggle="emit('toggle', task)"
            @select="selectionMode ? emit('pick', task.id) : emit('select', task.id)"
          />
        </div>
      </section>
      <EmptyState v-if="groups.length === 0" :title="t('task.noTasks')" :hint="t('task.noTasksHint')" />
    </template>
  </div>
</template>

<style scoped>
.rows {
  height: 100%;
  max-width: 900px;
  overflow-y: auto;
}
.row-wrap {
  display: flex;
  align-items: center;
}
.row-wrap > :deep(.row) {
  flex: 1;
}
.pick {
  padding: 0 4px 0 10px;
  display: flex;
  align-items: center;
}
.group {
  border-bottom: 1px solid var(--border);
}
.group-head {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 6px 14px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  background: var(--bg-sidebar);
  position: sticky;
  top: 0;
  z-index: 2;
}
.count {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
</style>
<style scoped>
.load-more {
  margin: 10px auto;
  padding: 6px 16px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  border: 1px solid var(--border);
  background: var(--bg-elevated);
}
</style>

<style scoped>
.row-wrap {
  content-visibility: auto;
  contain-intrinsic-size: auto 46px;
}
</style>

<style scoped>
.section-head {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 30px;
  padding: 0 16px 0 36px;
  color: var(--text);
  font-size: calc(14px * var(--fs-scale, 1));
  font-weight: 600;
}
.section-count {
  font-size: calc(12px * var(--fs-scale, 1));
  font-weight: 400;
  color: var(--text-muted);
}
</style>

<style scoped>
.inline-add {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 30px;
  padding: 0 16px 0 36px;
  color: var(--text-muted);
  font-size: calc(13px * var(--fs-scale, 1));
  text-align: left;
  border-radius: 0;
}
.inline-add:hover {
  color: var(--accent);
  background: var(--bg-hover);
}
</style>
