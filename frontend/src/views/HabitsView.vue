<script setup lang="ts">
// 习惯视图：加载今日习惯与统计，负责增删改、打卡与热力图数据懒加载。
import { onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { platform } from "../platform";
import { errorText } from "../stores/settings";
import { useUiStore } from "../stores/ui";
import { addDays, todayString } from "../utils/date";
import type { Habit, HabitLog } from "../types";
import HabitItem from "../components/habits/HabitItem.vue";
import HabitEditor from "../components/habits/HabitEditor.vue";
import EmptyState from "../components/common/EmptyState.vue";
import AppIcon from "../components/common/AppIcon.vue";

const { t } = useI18n();
const ui = useUiStore();
const todayDate = () => todayString();

const habits = ref<Habit[]>([]);
const loading = ref(true);
const error = ref("");
const editorOpen = ref(false);
const editing = ref<Habit | null>(null);
const saving = ref(false);
const expandedId = ref("");
const loadingLogs = ref(false);
const logsById = ref<Record<string, HabitLog[]>>({});

async function load() {
  loading.value = true;
  try {
    habits.value = await platform.habits.list(todayDate());
    error.value = "";
  } catch (err) {
    error.value = errorText(err);
  } finally {
    loading.value = false;
  }
}

async function loadLogs(habitId: string) {
  loadingLogs.value = true;
  try {
    const rows = await platform.habits.logs(habitId, addDays(todayDate(), -29), todayDate());
    logsById.value = { ...logsById.value, [habitId]: rows };
  } catch (err) {
    ui.toast(t("errors.generic", { message: errorText(err) }), "error");
  } finally {
    loadingLogs.value = false;
  }
}

async function toggle(habit: Habit) {
  try {
    const log = await platform.habits.toggle(habit.id, todayDate());
    if (log.count > 0) ui.toast(t("toast.checkedIn"), "success");
    await load();
    if (expandedId.value === habit.id) await loadLogs(habit.id);
  } catch (err) {
    ui.toast(t("habits.checkInFailed") + "：" + errorText(err), "error");
  }
}

function openCreate() {
  editing.value = null;
  editorOpen.value = true;
}

function openEdit(habit: Habit) {
  editing.value = habit;
  editorOpen.value = true;
}

async function save(payload: Habit) {
  saving.value = true;
  try {
    const created = !payload.id;
    if (payload.id) await platform.habits.update(payload);
    else await platform.habits.create(payload);
    editorOpen.value = false;
    ui.toast(created ? t("toast.habitCreated") : t("toast.habitSaved"), "success");
    await load();
  } catch (err) {
    ui.toast(t("habits.saveFailed") + "：" + errorText(err), "error");
  } finally {
    saving.value = false;
  }
}

async function remove(habit: Habit) {
  const confirmed = await ui.askConfirm({
    title: t("habits.delete"),
    message: t("habits.deleteConfirm", { name: habit.name }),
    confirmText: t("common.delete"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!confirmed) return;
  try {
    await platform.habits.remove(habit.id);
    if (expandedId.value === habit.id) expandedId.value = "";
    ui.toast(t("toast.habitDeleted"), "success");
    await load();
  } catch (err) {
    ui.toast(t("errors.generic", { message: errorText(err) }), "error");
  }
}

async function toggleHistory(habit: Habit) {
  if (expandedId.value === habit.id) {
    expandedId.value = "";
    return;
  }
  expandedId.value = habit.id;
  if (!logsById.value[habit.id]) await loadLogs(habit.id);
}

onMounted(load);
</script>

<template>
  <div class="habits-view scroll">
    <header class="toolbar">
      <span class="muted">{{ t("habits.summary", { n: habits.length }) }}</span>
      <button type="button" class="btn-primary" @click="openCreate">
        <AppIcon name="plus" :size="15" />
        {{ t("habits.new") }}
      </button>
    </header>

    <p v-if="error" class="error">
      {{ t("habits.loadFailed") }}：{{ error }}
      <button type="button" class="linkish" @click="load">{{ t("common.retry") }}</button>
    </p>

    <ul v-if="habits.length" class="list">
      <li v-for="habit in habits" :key="habit.id">
        <HabitItem
          :habit="habit"
          :logs="logsById[habit.id]"
          :expanded="expandedId === habit.id"
          :loading-logs="loadingLogs"
          @toggle="toggle(habit)"
          @edit="openEdit(habit)"
          @remove="remove(habit)"
          @toggle-history="toggleHistory(habit)"
        />
      </li>
    </ul>

    <EmptyState v-else-if="!loading" icon="habit" :title="t('habits.empty')">
      <button type="button" class="btn-primary" @click="openCreate">{{ t("habits.new") }}</button>
    </EmptyState>

    <p v-else class="muted">{{ t("common.loading") }}</p>

    <HabitEditor
      v-if="editorOpen"
      :key="editing?.id ?? 'new'"
      :habit="editing"
      :saving="saving"
      @save="save"
      @close="editorOpen = false"
    />
  </div>
</template>

<style scoped>
.habits-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  min-height: 0;
  padding: 16px;
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: calc(12px * var(--fs-scale, 1));
}
.toolbar button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: calc(12px * var(--fs-scale, 1));
}
.list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 900px;
  width: 100%;
}
.error {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
</style>