<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";

defineProps<{
  title: string;
  count: number;
  boardMode: boolean;
  sortBy: string;
  groupBy: string;
  showCompleted: boolean;
  selectionMode: boolean;
  selectedCount: number;
  canEdit: boolean;
  canGroup: boolean;
}>();

const emit = defineEmits<{
  mode: [mode: "list" | "board"];
  calendar: [];
  quadrant: [];
  sort: [value: string];
  group: [value: string];
  toggleCompleted: [];
  toggleSelection: [];
  edit: [];
  add: [];
  bulkComplete: [];
  bulkDelete: [];
  clearSelection: [];
  addGroup: [name: string];
}>();

const { t } = useI18n();
const groupAdding = ref(false);
const groupDraft = ref("");

function submitGroup() {
  const name = groupDraft.value.trim();
  groupAdding.value = false;
  groupDraft.value = "";
  if (name) emit("addGroup", name);
}
</script>

<template>
  <header class="view-head">
    <div class="title-row">
      <h2>{{ title }}</h2>
      <template v-if="groupBy === 'section' && canGroup">
        <input
          v-if="groupAdding"
          v-model="groupDraft"
          class="group-input"
          :placeholder="t('view.groupSection')"
          @keydown.enter.prevent="submitGroup"
          @keydown.esc="groupAdding = false"
          @blur="submitGroup"
        />
        <button v-else type="button" class="add-group" @click="groupAdding = true">
          + {{ t("view.groupSection") }}
        </button>
      </template>
      <div class="spacer" />
      <div class="switcher">
        <button type="button" :class="{ active: !boardMode }" :title="t('view.list')" @click="emit('mode', 'list')">
          <AppIcon name="list" :size="15" />
        </button>
        <button type="button" :class="{ active: boardMode }" :title="t('view.board')" @click="emit('mode', 'board')">
          <AppIcon name="board" :size="15" />
        </button>
        <button type="button" :title="t('view.calendar')" @click="emit('calendar')">
          <AppIcon name="calendar" :size="15" />
        </button>
        <button type="button" :title="t('view.quadrant')" @click="emit('quadrant')">
          <AppIcon name="grid" :size="15" />
        </button>
      </div>
      <select v-if="!boardMode" class="mini" :value="sortBy" :title="t('view.sort')" @change="emit('sort', ($event.target as HTMLSelectElement).value)">
        <option value="manual">{{ t("view.sortManual") }}</option>
        <option value="due">{{ t("view.sortDue") }}</option>
        <option value="priority">{{ t("view.sortPriority") }}</option>
        <option value="created">{{ t("view.sortCreated") }}</option>
        <option value="title">{{ t("view.sortTitle") }}</option>
      </select>
      <select class="mini" :value="groupBy" :title="t('view.group')" @change="emit('group', ($event.target as HTMLSelectElement).value)">
        <option value="section">{{ t("view.groupSection") }}</option>
        <option value="none">{{ t("view.groupNone") }}</option>
        <option value="list">{{ t("view.groupList") }}</option>
        <option value="priority">{{ t("view.groupPriority") }}</option>
        <option value="due">{{ t("view.groupDue") }}</option>
        <option value="tag">{{ t("view.groupTag") }}</option>
      </select>
      <button
        type="button"
        class="icon"
        :class="{ active: showCompleted }"
        :title="t('task.showCompleted')"
        @click="emit('toggleCompleted')"
      >
        <AppIcon name="check" :size="15" />
      </button>
      <button
        type="button"
        class="icon"
        :class="{ active: selectionMode }"
        :title="t('task.bulkSelected', { n: selectedCount })"
        @click="emit('toggleSelection')"
      >
        <AppIcon name="grid" :size="15" />
      </button>
      <button v-if="canEdit" type="button" class="icon" :title="t('common.edit')" @click="emit('edit')">
        <AppIcon name="more" :size="15" />
      </button>
      <button type="button" class="add-btn" :title="t('task.new')" @click="emit('add')">
        <AppIcon name="plus" :size="15" />
      </button>
    </div>
    <div v-if="selectionMode && selectedCount" class="bulk">
      <span>{{ t("task.bulkSelected", { n: selectedCount }) }}</span>
      <button type="button" @click="emit('bulkComplete')">{{ t("task.completeSelected") }}</button>
      <button type="button" class="danger" @click="emit('bulkDelete')">{{ t("task.deleteSelected") }}</button>
      <button type="button" @click="emit('clearSelection')">{{ t("task.clearSelection") }}</button>
    </div>
  </header>
</template>

<style scoped>
.view-head {
  background: var(--bg-elevated);
}
.title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  flex-wrap: wrap;
}
.title-row h2 {
  font-size: 20px;
  font-weight: 600;
}

.switcher {
  display: flex;
  gap: 2px;
  background: var(--bg-hover);
  border-radius: 6px;
  padding: 2px;
}
.switcher button {
  width: 28px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.switcher button.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.mini {
  font-size: 11px;
  padding: 2px 5px;
  max-width: 118px;
  border-color: transparent;
  background: transparent;
  color: var(--text-muted);
}
.add-btn {
  width: 30px;
  height: 30px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}
.icon {
  width: 28px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.icon.active {
  color: var(--accent);
  background: var(--bg-active);
}
.small {
  font-size: 12px;
  padding: 5px 10px;
}
.bulk {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 14px;
  border-top: 1px solid var(--border);
  background: var(--bg-active);
  font-size: 12px;
}
.bulk button {
  font-size: 12px;
  padding: 3px 8px;
  border: 1px solid var(--border);
}
.bulk button.danger {
  color: var(--danger);
}
@media (max-width: 900px) {
  .title-row {
    gap: 6px;
  }
  .title-row .mini {
    display: none;
  }
}
</style>
<style scoped>
.add-group {
  font-size: 12px;
  color: var(--text-secondary);
  padding: 4px 8px;
}
.group-input {
  width: 150px;
  height: 28px;
  font-size: 12px;
}
</style>
