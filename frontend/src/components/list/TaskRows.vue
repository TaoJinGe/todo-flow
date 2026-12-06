<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { Task, TaskGroup } from "../../types";
import TaskRow from "../task/TaskRow.vue";
import EmptyState from "../common/EmptyState.vue";

defineProps<{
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
}>();

const { t } = useI18n();
</script>

<template>
  <div class="rows scroll">
    <template v-if="!grouped">
      <div
        v-for="task in rows"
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
      <EmptyState v-if="rows.length === 0" :title="t('task.noTasks')" :hint="t('task.noTasksHint')" />
    </template>
    <template v-else>
      <section v-for="group in groups" :key="group.key" class="group">
        <header class="group-head">
          <span>{{ group.label || group.key }}</span>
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
  font-size: 12px;
  color: var(--text-secondary);
  background: var(--bg-sidebar);
  position: sticky;
  top: 0;
  z-index: 2;
}
.count {
  font-size: 11px;
  color: var(--text-muted);
}
</style>