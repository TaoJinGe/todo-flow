<script setup lang="ts">
// 任务详情的属性区：移动到清单 / 优先级 / 四象限 / 标签。
// 日期、时间与重复规则由顶部的日期选择器统一处理（DueDateChip + DatePickerPopover）。
import { useI18n } from "vue-i18n";
import type { Task, TaskInput } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { useListsStore } from "../../stores/lists";
import TagPicker from "./TagPicker.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task }>();
const tasks = useTasksStore();
const lists = useListsStore();
const { t } = useI18n();

async function patch(partial: Partial<TaskInput>) {
  await tasks.patch(props.task.id, partial);
}

async function setList(event: Event) {
  const listId = (event.target as HTMLSelectElement).value;
  await tasks.move(props.task.id, listId);
}

async function setPriority(value: number) {
  await patch({ priority: props.task.priority === value ? 0 : value });
}

async function setQuadrant(event: Event) {
  await patch({ quadrantOverride: Number((event.target as HTMLSelectElement).value) });
}

async function updateTags(ids: string[]) {
  await patch({ tagIds: ids });
}
</script>

<template>
  <div class="schedule">
    <div class="row">
      <span class="label"><AppIcon name="list" :size="14" />{{ t("task.moveTo") }}</span>
      <select :value="task.listId" @change="setList">
        <option v-for="list in lists.taskLists" :key="list.id" :value="list.id">
          {{ list.id === "inbox" ? t("nav.inbox") : list.name }}
        </option>
      </select>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="flag" :size="14" />{{ t("task.priority") }}</span>
      <div class="segments">
        <button type="button" :class="{ active: task.priority === 5 }" @click="setPriority(5)">
          {{ t("task.priorityHigh") }}
        </button>
        <button type="button" :class="{ active: task.priority === 3 }" @click="setPriority(3)">
          {{ t("task.priorityMedium") }}
        </button>
        <button type="button" :class="{ active: task.priority === 1 }" @click="setPriority(1)">
          {{ t("task.priorityLow") }}
        </button>
        <button type="button" :class="{ active: task.priority === 0 }" @click="setPriority(0)">
          {{ t("task.priorityNone") }}
        </button>
      </div>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="grid" :size="14" />{{ t("task.quadrant") }}</span>
      <select :value="task.quadrantOverride" @change="setQuadrant">
        <option :value="0">{{ t("task.quadrantAuto") }}</option>
        <option :value="1">{{ t("quadrant.q1") }}</option>
        <option :value="2">{{ t("quadrant.q2") }}</option>
        <option :value="3">{{ t("quadrant.q3") }}</option>
        <option :value="4">{{ t("quadrant.q4") }}</option>
      </select>
    </div>

    <div class="row">
      <span class="label"><AppIcon name="tag" :size="14" />{{ t("task.tags") }}</span>
      <TagPicker :selected="task.tagIds ?? []" @change="updateTags" />
    </div>
  </div>
</template>

<style scoped>
.schedule {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 12px;
}
.label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--text-secondary);
  width: 78px;
  flex: none;
  padding-top: 3px;
}
.segments {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}
.segments button {
  border: 1px solid var(--border);
  font-size: 12px;
  padding: 3px 8px;
  color: var(--text-secondary);
}
.segments button.active {
  border-color: var(--accent);
  background: var(--bg-active);
  color: var(--text);
}
select {
  font-size: 12px;
}
</style>
