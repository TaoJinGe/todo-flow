<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";

defineProps<{
  boardMode: boolean;
  sortBy: string;
  groupBy: string;
  canGroup: boolean;
}>();

const emit = defineEmits<{
  mode: [mode: "list" | "board"];
  sort: [value: string];
  group: [value: string];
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
    </div>
  </header>
</template>

<style scoped>
.view-head {
  background: transparent;
}
.title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  flex-wrap: wrap;
}
.title-row h2 {
  font-size: calc(20px * var(--fs-scale, 1));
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
  font-size: calc(11px * var(--fs-scale, 1));
  padding: 2px 5px;
  max-width: 118px;
  border-color: transparent;
  background: transparent;
  color: var(--text-muted);
}
.add-group {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  padding: 4px 8px;
}
.group-input {
  width: 150px;
  height: 28px;
  font-size: calc(12px * var(--fs-scale, 1));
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
