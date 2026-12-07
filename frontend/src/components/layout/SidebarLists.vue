<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useListsStore } from "../../stores/lists";
import { useTasksStore } from "../../stores/tasks";
import { useUiStore } from "../../stores/ui";
import type { List } from "../../types";
import AppIcon from "../common/AppIcon.vue";
import ListEditorModal from "./ListEditorModal.vue";
import SmartListModal from "./SmartListModal.vue";

const { t } = useI18n();
const lists = useListsStore();
const tasks = useTasksStore();
const ui = useUiStore();
const route = useRoute();
const router = useRouter();

const editorOpen = ref(false);
const editorEditing = ref<List | null>(null);
const editorKind = ref<"list" | "folder">("list");
const smartOpen = ref(false);
const smartEditing = ref<List | null>(null);
const addMenuOpen = ref(false);
const collapsed = ref<Record<string, boolean>>({});
const dragId = ref("");

const activeListId = computed(() => (route.name === "list" ? String(route.params.id ?? "") : ""));

function toggleFolder(id: string) {
  collapsed.value = { ...collapsed.value, [id]: !collapsed.value[id] };
}

function openCreate(kind: "list" | "folder") {
  editorEditing.value = null;
  editorKind.value = kind;
  editorOpen.value = true;
  addMenuOpen.value = false;
}

function openEdit(list: List) {
  editorEditing.value = list;
  editorKind.value = list.kind === "folder" ? "folder" : "list";
  editorOpen.value = true;
}

function openSmart(list: List | null = null) {
  smartEditing.value = list;
  smartOpen.value = true;
  addMenuOpen.value = false;
}

function goList(id: string) {
  if (id === "inbox") router.push("/inbox");
  else router.push(`/list/${id}`);
}

function handleDeleted(id: string) {
  if (route.path === `/list/${id}`) {
    tasks.clearSelection();
    router.push("/today");
  }
}

function flatten(): string[] {
  const ids: string[] = [];
  for (const group of lists.tree) {
    if (group.folder) ids.push(group.folder.id);
    for (const list of group.lists) ids.push(list.id);
  }
  return ids;
}

function onDragStart(id: string) {
  dragId.value = id;
}

function onDrop(target: List) {
  const source = dragId.value;
  dragId.value = "";
  if (!source || source === target.id) return;
  const order = flatten().filter((id) => id !== source);
  const index = order.indexOf(target.id);
  order.splice(index < 0 ? order.length : index, 0, source);
  lists.reorder(order);
}

async function createTaskFor(list: List) {
  ui.openQuickAdd(list.id);
  goList(list.id);
}
</script>

<template>
  <div class="lists">
    <div class="head">
      <span>{{ t("nav.lists") }}</span>
      <div class="add-wrap">
        <button type="button" class="add-btn" :title="t('nav.newList')" @click="addMenuOpen = !addMenuOpen">
          <AppIcon name="plus" :size="15" />
        </button>
        <div v-if="addMenuOpen" class="add-menu">
          <button type="button" @click="openCreate('list')">{{ t("nav.newList") }}</button>
          <button type="button" @click="openCreate('folder')">{{ t("nav.newFolder") }}</button>
          <button type="button" @click="openSmart(null)">{{ t("smart.new") }}</button>
        </div>
      </div>
    </div>

    <div v-for="group in lists.tree" :key="group.folder?.id ?? 'root'" class="group">
      <div v-if="group.folder" class="folder-row" draggable="true" @dragstart="onDragStart(group.folder.id)" @dragover.prevent @drop="onDrop(group.folder)">
        <button type="button" class="collapse" @click="toggleFolder(group.folder.id)">
          <AppIcon :name="collapsed[group.folder.id] ? 'chevronRight' : 'chevronDown'" :size="14" />
        </button>
        <AppIcon name="folder" :size="15" />
        <span class="folder-name text-truncate">{{ group.folder.name }}</span>
        <button type="button" class="row-action" @click.stop="openEdit(group.folder)">
          <AppIcon name="more" :size="15" />
        </button>
      </div>
      <template v-if="!group.folder || !collapsed[group.folder.id]">
        <div
          v-for="list in group.lists"
          :key="list.id"
          class="list-row"
          :class="{ active: activeListId === list.id }"
          draggable="true"
          @dragstart="onDragStart(list.id)"
          @dragover.prevent
          @drop="onDrop(list)"
          @dblclick="openEdit(list)"
        >
          <span class="dot" :style="{ background: list.color }" />
          <button type="button" class="list-name text-truncate" @click="goList(list.id)">
            {{ list.id === "inbox" ? t("nav.inbox") : list.name }}
          </button>
          <span v-if="(list.count ?? 0) > 0" class="count">{{ list.count }}</span>
          <button type="button" class="row-action" :title="t('task.new')" @click.stop="createTaskFor(list)">
            <AppIcon name="plus" :size="14" />
          </button>
          <button type="button" class="row-action" @click.stop="openEdit(list)">
            <AppIcon name="more" :size="15" />
          </button>
        </div>
      </template>
    </div>

    <p v-if="lists.lists.length === 0" class="empty">{{ t("common.loading") }}</p>

    <div v-if="lists.smartLists.length > 0" class="smart-section">
      <div class="head">
        <span>{{ t("smart.section") }}</span>
      </div>
      <div
        v-for="list in lists.smartLists"
        :key="list.id"
        class="list-row"
        :class="{ active: activeListId === list.id }"
        @dblclick="openSmart(list)"
      >
        <AppIcon name="filter" :size="14" />
        <button type="button" class="list-name text-truncate" @click="goList(list.id)">
          {{ list.name }}
        </button>
        <button type="button" class="row-action" @click.stop="openSmart(list)">
          <AppIcon name="more" :size="15" />
        </button>
      </div>
    </div>

    <ListEditorModal
      :open="editorOpen"
      :editing="editorEditing"
      :kind="editorKind"
      @close="editorOpen = false"
      @saved="(id) => goList(id)"
      @deleted="handleDeleted"
    />
    <SmartListModal
      :open="smartOpen"
      :editing="smartEditing"
      @close="smartOpen = false"
      @saved="(id) => goList(id)"
    />
  </div>
</template>

<style scoped>
.lists {
  padding: 0 8px 10px;
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 10px 4px;
  font-size: 11px;
  color: var(--text-muted);
  letter-spacing: 0.04em;
}
.add-wrap {
  position: relative;
}
.add-btn {
  width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.add-menu {
  position: absolute;
  right: 0;
  top: 24px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: var(--shadow-md);
  z-index: 20;
  min-width: 140px;
  padding: 4px;
}
.add-menu button {
  display: block;
  width: 100%;
  text-align: left;
  padding: 7px 10px;
}
.group {
  margin-top: 2px;
}
.folder-row,
.list-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-radius: 6px;
  color: var(--text-secondary);
  cursor: default;
}
.folder-row:hover,
.list-row:hover {
  background: var(--bg-hover);
}
.list-row.active {
  background: var(--bg-active);
  color: var(--text);
}
.collapse {
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  color: var(--text-muted);
}
.folder-name {
  flex: 1;
  font-size: 13px;
  font-weight: 500;
}
.list-name {
  flex: 1;
  text-align: left;
  color: inherit;
  padding: 0;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.list-name:hover {
  background: transparent;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  flex: none;
}
.count {
  font-size: 11px;
  color: var(--text-muted);
}
.row-action {
  width: 20px;
  height: 20px;
  display: none;
  align-items: center;
  justify-content: center;
  padding: 0;
  color: var(--text-muted);
}
.list-row:hover .row-action,
.folder-row:hover .row-action {
  display: inline-flex;
}
.empty {
  padding: 8px 10px;
  color: var(--text-muted);
  font-size: 12px;
}
.smart-section { margin-top: 6px; border-top: 1px solid var(--border); padding-top: 4px; }
</style>