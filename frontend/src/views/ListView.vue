<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../stores/tasks";
import { useListsStore } from "../stores/lists";
import { useSettingsStore } from "../stores/settings";
import { useUiStore } from "../stores/ui";
import type { Task, TaskQuery } from "../types";
import { taskQuery } from "../utils/inputs";
import { applySmartRule, parseSmartRule } from "../utils/smartList";
import ListHeader from "../components/list/ListHeader.vue";
import TaskRows from "../components/list/TaskRows.vue";
import BoardView from "../components/board/BoardView.vue";

const route = useRoute();
const router = useRouter();
const tasks = useTasksStore();
const lists = useListsStore();
const settings = useSettingsStore();
const ui = useUiStore();
const { t } = useI18n();

const view = computed(() => String(route.meta.view ?? "all"));
// 唯一主页（/）：看板 + 列 = 清单
const isBoardHome = computed(() => route.name === "board");
const listId = computed(() => (view.value === "list" ? String(route.params.id ?? "") : ""));
const currentList = computed(() => (listId.value ? lists.byId(listId.value) : undefined));
const boardMode = ref(false);
const sortBy = ref("manual");
const groupBy = ref("none");
const showCompleted = ref(false);
const selectionMode = ref(false);
const selected = ref<string[]>([]);
const dragId = ref("");

const title = computed(() => {
  if (isBoardHome.value) return t("nav.todo");
  if (view.value === "list") {
    if (listId.value === "inbox") return t("nav.inbox");
    return currentList.value?.name ?? t("nav.lists");
  }
  const map: Record<string, string> = {
    today: "nav.today",
    inbox: "nav.inbox",
    tomorrow: "nav.tomorrow",
    next7: "nav.next7",
    all: "nav.all",
    completed: "nav.completed",
  };
  return t(map[view.value] ?? "nav.all");
});

const query = computed<TaskQuery>(() => {
  if (currentList.value?.kind === "smart") {
    const base = taskQuery({
      view: "all",
      includeCompleted: boardMode.value ? true : showCompleted.value,
      sortBy: sortBy.value,
      groupBy: groupBy.value,
      limit: 3000,
    });
    return applySmartRule(base, parseSmartRule(currentList.value.ruleJson));
  }
  return taskQuery({
    view: view.value,
    listId: listId.value || (view.value === "inbox" ? "inbox" : ""),
    includeCompleted: boardMode.value ? true : showCompleted.value,
    completedOnly: view.value === "completed",
    sortBy: sortBy.value,
    groupBy: groupBy.value,
    limit: 3000,
  });
});

async function reload() {
  await tasks.load(query.value, groupBy.value === "none" ? "list" : "groups");
}

function applyListPreferences() {
  // 唯一主页：始终以看板展示，列 = 清单（一组一列）。
  if (isBoardHome.value) {
    boardMode.value = true;
    groupBy.value = "list";
    sortBy.value = settings.values["tasks.defaultSort"] || "manual";
    showCompleted.value = true;
    selected.value = [];
    selectionMode.value = false;
    return;
  }
  const list = currentList.value;
  const defaultView = list?.viewMode || settings.defaultView;
  boardMode.value = defaultView === "board";
  sortBy.value = list?.sortBy || settings.values["tasks.defaultSort"] || "manual";
  const storedGroup = list?.groupBy || settings.values["tasks.defaultGroup"] || "";
  groupBy.value = !storedGroup || storedGroup === "none" ? "section" : storedGroup;
  showCompleted.value = settings.bool("appearance.showCompleted") && !settings.bool("tasks.hideCompleted");
  selected.value = [];
  selectionMode.value = false;
}

onMounted(async () => {
  if (!lists.lists.length) await lists.load();
  applyListPreferences();
  await reload();
});

watch(
  () => route.fullPath,
  async () => {
    applyListPreferences();
    await reload();
  },
);

watch(query, reload, { deep: true });

async function setMode(mode: "list" | "board") {
  boardMode.value = mode === "board";
  if (listId.value) await lists.setViewMode(listId.value, mode, sortBy.value, groupBy.value);
}

async function changeSort(value: string) {
  sortBy.value = value;
  if (listId.value) await lists.setViewMode(listId.value, boardMode.value ? "board" : "list", value, groupBy.value);
}

async function changeGroup(value: string) {
  groupBy.value = value;
  if (listId.value) await lists.setViewMode(listId.value, boardMode.value ? "board" : "list", sortBy.value, value);
}

// 行内勾选：批量选择入口已移除，保留该能力供列表行的选择框使用。
function toggleSelect(id: string) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter((item) => item !== id)
    : [...selected.value, id];
}


async function toggle(task: Task) {
  if (settings.bool("tasks.confirmComplete") && task.status !== "done") {
    const ok = await ui.askConfirm({
      title: t("task.complete"),
      message: task.title,
      confirmText: t("common.confirm"),
      cancelText: t("common.cancel"),
    });
    if (!ok) return;
  }
  await tasks.toggleDone(task);
}

function onDragStart(id: string) {
  dragId.value = id;
}

async function onDrop(target: Task) {
  const source = dragId.value;
  dragId.value = "";
  if (!source || source === target.id || sortBy.value !== "manual") return;
  const ids = tasks.tasks.map((task) => task.id).filter((id) => id !== source);
  const index = ids.indexOf(target.id);
  ids.splice(index < 0 ? ids.length : index, 0, source);
  await tasks.reorder(ids);
}


const groups = computed(() => (groupBy.value === "none" ? [] : tasks.groups));

async function addGroup(name: string) {
  const target = listId.value || (view.value === "inbox" ? "inbox" : "");
  if (!target) return;
  await tasks.createSection(target, name);
  await reload();
}

function quickAdd() {
  ui.openQuickAdd(listId.value || (view.value === "inbox" ? "inbox" : ""));
}
</script>

<template>
  <div class="view">
    <ListHeader
      :title="title"
      :board-mode="boardMode"
      :sort-by="sortBy"
      :group-by="groupBy"
      :can-group="Boolean(listId) || view === 'inbox'"
      @mode="setMode"
      @sort="changeSort"
      @group="changeGroup"
      @add-group="addGroup"
    />

    <div class="view-body">
      <BoardView
        v-if="boardMode"
        :view="currentList?.kind === 'smart' ? 'all' : view"
        :list-id="currentList?.kind === 'smart' ? '' : listId"
        :show-completed="showCompleted"
        :group-by="groupBy"
        :sort-by="sortBy"
      />
      <TaskRows
        v-else
        :rows="tasks.tasks"
        :groups="groups"
        :grouped="groupBy !== 'none'"
        :selection-mode="selectionMode"
        :selected="selected"
        :selected-id="tasks.selectedId"
        @add="quickAdd"
        @toggle="toggle"
        @select="tasks.select"
        @pick="toggleSelect"
        @drag-start="onDragStart"
        @drop="onDrop"
      />
    </div>
  </div>
</template>

<style scoped>
.view {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.view-body {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}
</style>
