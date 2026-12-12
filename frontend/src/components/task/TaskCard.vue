<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useSettingsStore } from "../../stores/settings";
import { isOverdue } from "../../utils/date";
import TaskCheckbox from "./TaskCheckbox.vue";
import DueDateChip from "./DueDateChip.vue";
import AppIcon from "../common/AppIcon.vue";
import { useTaskMenu } from "../../composables/useTaskMenu";

const props = withDefaults(defineProps<{ task: Task; selected?: boolean; preview?: Task[] }>(), { preview: () => [] });
const emit = defineEmits<{ toggle: []; select: []; dropOn: [] }>();

const { t } = useI18n();
const settings = useSettingsStore();
const menu = useTaskMenu();
const dropHover = ref(false);

// 把别的任务拖到这张卡片上 = 变成它的子任务
function onDropOnCard() {
  dropHover.value = false;
  emit("dropOn");
}

const done = computed(() => props.task.status === "done");
const overdue = computed(() => isOverdue(props.task));
const fields = computed(() => settings.cardFields);

const parts = computed(() => props.task.title.split(/(https?:\/\/[^\s]+)/g).filter(Boolean));
const hasLink = computed(() => parts.value.some((part) => /^https?:\/\//.test(part)));
</script>

<template>
  <article
    class="card"
    :class="{ done, selected, overdue, 'drop-hover': dropHover }"
    :data-task-id="task.id"
    tabindex="0"
    role="button"
    :aria-label="task.title"
    @click="emit('select')"
    @contextmenu.prevent="menu.open(task, $event)"
    @dragover.prevent.stop="dropHover = true"
    @dragleave="dropHover = false"
    @drop.stop.prevent="onDropOnCard"
    @keydown.enter.prevent="emit('select')"
    @keydown.space.prevent="emit('select')"
  >
    <div class="head">
      <TaskCheckbox :done="done" :title="t('task.complete')" @toggle="emit('toggle')" />
      <p class="title">
        <template v-for="(part, index) in parts" :key="index">
          <a
            v-if="hasLink && /^https?:\/\//.test(part)"
            :href="part"
            target="_blank"
            rel="noopener noreferrer"
            @click.stop
            >{{ part }}</a
          >
          <template v-else>{{ part }}</template>
        </template>
      </p>
    </div>
    <ul v-if="props.preview.length" class="preview">
      <li v-for="child in props.preview" :key="child.id">
        <span class="box" />
        <span class="preview-title">{{ child.title }}</span>
      </li>
    </ul>
    <footer class="meta">
      <DueDateChip v-if="fields.includes('date')" :task="task" with-icon />
      <span v-if="fields.includes('priority') && task.priority > 0" class="meta-item" :class="`p${task.priority}`">
        <AppIcon name="flag" :size="12" />
        {{ task.priority === 5 ? t("task.priorityHigh") : task.priority === 3 ? t("task.priorityMedium") : t("task.priorityLow") }}
      </span>
      <span v-if="fields.includes('subtasks') && task.subtaskTotal > 0" class="meta-item">
        <AppIcon name="check" :size="12" />
        {{ task.subtaskDone }}/{{ task.subtaskTotal }}
      </span>
      <span
        v-for="tag in fields.includes('tags') ? (task.tags ?? []).slice(0, 2) : []"
        :key="tag.id"
        class="tag"
        :style="{ color: tag.color, borderColor: tag.color }"
        >{{ tag.name }}</span
      >
      <span v-if="task.repeatRule" class="meta-item"><AppIcon name="repeat" :size="12" /></span>
      <span v-if="task.pinned" class="meta-item"><AppIcon name="pin" :size="12" /></span>
    </footer>
  </article>
</template>

<style scoped>
.card {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-height: 50px;
  cursor: pointer;
  box-shadow: var(--shadow-sm);
  transition: border-color var(--motion, 0.12s) ease, background var(--motion, 0.12s) ease;
}
/* 纯展示的未完成子任务：浅灰、缩进、不可勾选，点卡片进详情后才能操作 */
.preview {
  list-style: none;
  margin: 4px 0 0;
  padding: 0 0 0 22px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.preview li {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
  line-height: 1.5;
  min-width: 0;
}
.preview .box {
  width: 11px;
  height: 11px;
  flex: none;
  border: 1px solid currentColor;
  border-radius: 3px;
  opacity: 0.55;
}
.preview-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card:hover {
  border-color: var(--border-strong);
  /* 参考滴答清单：悬停改变的是单张卡片本身，整列背景不参与 */
  background: var(--bg-subtle);
}
.card.selected {
  border-color: var(--accent);
}
.card.done .title {
  text-decoration: line-through;
  color: var(--text-muted);
}
/* 逾期只用日期文字变红表示，不再给卡片加左侧红条 */
.head {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.title {
  margin: 0;
  font-size: calc(14px * var(--fs-scale, 1));
  line-height: 1.35;
  word-break: break-word;
  white-space: pre-wrap;
}
.meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding-left: 26px;
}
.meta-item {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.meta-item.date.late {
  color: var(--danger);
}
.meta-item.p5 {
  color: var(--priority-high);
}
.meta-item.p3 {
  color: var(--priority-medium);
}
.meta-item.p1 {
  color: var(--priority-low);
}
.tag {
  font-size: calc(10px * var(--fs-scale, 1));
  border: 1px solid;
  border-radius: 4px;
  padding: 0 4px;
  line-height: 15px;
  opacity: 0.9;
}
</style>
<style scoped>
.card.drop-hover {
  border-color: var(--accent);
  background: var(--bg-active);
}
.card:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}
</style>
