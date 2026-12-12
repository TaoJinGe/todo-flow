<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useListsStore } from "../../stores/lists";
import { useTagsStore } from "../../stores/tags";
import { useSettingsStore, errorText } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { platform } from "../../platform";
import { parseNatural } from "../../utils/nl";
import { taskInput } from "../../utils/inputs";
import { addDays, todayString } from "../../utils/date";
import ModalShell from "../common/ModalShell.vue";
import AppIcon from "../common/AppIcon.vue";

const { t } = useI18n();
const tasks = useTasksStore();
const lists = useListsStore();
const tags = useTagsStore();
const settings = useSettingsStore();
const ui = useUiStore();

const title = ref("");
const dueDate = ref("");
const dueTime = ref("");
const priority = ref(0);
const listId = ref("");
const busy = ref(false);
const error = ref("");
const inputRef = ref<HTMLInputElement | null>(null);

const parsed = computed(() => (settings.naturalLanguage ? parseNatural(title.value) : null));

watch(
  () => ui.quickAddOpen,
  async (open) => {
    if (!open) return;
    reset();
    await nextTick();
    inputRef.value?.focus();
  },
);

watch(parsed, (value) => {
  if (!value || !settings.naturalLanguage) return;
  if (value.dueDate) dueDate.value = value.dueDate;
  if (value.dueTime) dueTime.value = value.dueTime;
  if (value.priority) priority.value = value.priority;
});

function reset() {
  title.value = "";
  priority.value = settings.num("tasks.defaultPriority");
  const defaultDue = settings.values["tasks.defaultDue"] || "none";
  dueDate.value =
    defaultDue === "today" ? todayString() : defaultDue === "tomorrow" ? addDays(todayString(), 1) : "";
  dueTime.value = "";
  listId.value = ui.quickAddPresetListId || settings.values["tasks.defaultListId"] || "inbox";
  if (ui.quickAddPresetDate) dueDate.value = ui.quickAddPresetDate;
  error.value = "";
  busy.value = false;
}

function chooseQuickDate(offset: number) {
  dueDate.value = addDays(todayString(), offset);
}

async function submit(keepOpen = false) {
  if (busy.value) return;
  const value = title.value.trim();
  if (!value) {
    error.value = t("errors.titleRequired");
    return;
  }
  busy.value = true;
  try {
    const finalTitle = settings.naturalLanguage && parsed.value ? parsed.value.title : value;
    const input = taskInput({
      title: finalTitle || value,
      listId: listId.value || "inbox",
      priority: priority.value,
      dueDate: dueDate.value,
      dueTime: dueTime.value,
      allDay: Boolean(dueDate.value) && !dueTime.value,
      tagIds: parsed.value && settings.naturalLanguage ? [] : null,
    });
    const created = await tasks.create(input);
    const lead = settings.num("notifications.defaultLeadMinutes") || settings.num("tasks.defaultReminderMinutes");
    if (dueDate.value && lead > 0) {
      await tasks.addReminder(created.id, lead, "");
    }
    if (settings.naturalLanguage && parsed.value) {
      const extraTagIds: string[] = [];
      for (const name of parsed.value.tags) {
        const existing = tags.tags.find((tag) => tag.name === name);
        if (existing) extraTagIds.push(existing.id);
      }
      if (extraTagIds.length > 0) {
        await tasks.update(taskInput({ id: created.id, tagIds: [...(created.tagIds ?? []), ...extraTagIds] }));
      }
    }
    ui.toast(t("toast.taskCreated"), "success");
    if (keepOpen) {
      const keepList = listId.value;
      reset();
      listId.value = keepList;
      await nextTick();
      inputRef.value?.focus();
    } else {
      ui.closeQuickAdd();
    }
  } catch (err) {
    error.value = t("errors.generic", { message: errorText(err) });
  } finally {
    busy.value = false;
  }
}

// 标签查找使用已加载的 tags store，避免额外请求。
function togglePriority(value: number) {
  priority.value = priority.value === value ? 0 : value;
}
</script>

<template>
  <ModalShell v-if="ui.quickAddOpen" :title="t('task.new')" width="600px" @close="ui.closeQuickAdd()">
    <div class="quick">
      <div class="input-row">
        <AppIcon name="plus" :size="18" />
        <input
          ref="inputRef"
          v-model="title"
          type="text"
          :placeholder="t('task.titlePlaceholder')"
          @keydown.enter.exact.prevent="submit(false)"
          @keydown.enter.ctrl.prevent="submit(true)"
          @keydown.enter.meta.prevent="submit(true)"
        />
      </div>
      <div v-if="settings.naturalLanguage && parsed && (parsed.dueDate || parsed.dueTime)" class="parsed">
        <AppIcon name="calendar" :size="13" />
        <span>{{ parsed.dueDate }} {{ parsed.dueTime }}</span>
        <span v-if="parsed.priority" class="p">{{ t("task.priority") }}</span>
        <span v-for="tag in parsed.tags" :key="tag" class="tag">#{{ tag }}</span>
      </div>
      <div class="controls">
        <div class="date-group">
          <button type="button" :class="{ active: dueDate === todayString() }" @click="chooseQuickDate(0)">
            {{ t("common.today") }}
          </button>
          <button type="button" :class="{ active: dueDate === addDays(todayString(), 1) }" @click="chooseQuickDate(1)">
            {{ t("common.tomorrow") }}
          </button>
          <input v-model="dueDate" type="date" />
          <input v-model="dueTime" type="time" :disabled="!dueDate" />
        </div>
        <div class="priority-group">
          <button type="button" class="prio" :class="{ active: priority === 5 }" @click="togglePriority(5)">
            {{ t("task.priorityHigh") }}
          </button>
          <button type="button" class="prio" :class="{ active: priority === 3 }" @click="togglePriority(3)">
            {{ t("task.priorityMedium") }}
          </button>
          <button type="button" class="prio" :class="{ active: priority === 1 }" @click="togglePriority(1)">
            {{ t("task.priorityLow") }}
          </button>
        </div>
      </div>
      <div class="controls">
        <select v-model="listId">
          <option v-for="list in lists.taskLists" :key="list.id" :value="list.id">
            {{ list.id === "inbox" ? t("nav.inbox") : list.name }}
          </option>
        </select>
        <span class="hint">{{ t("task.naturalLanguageHint") }}</span>
      </div>
      <p v-if="error" class="error">{{ error }}</p>
    </div>
    <template #footer>
      <button type="button" @click="ui.closeQuickAdd()">{{ t("common.cancel") }}</button>
      <button type="button" class="btn-primary" :disabled="busy" @click="submit(false)">
        {{ t("common.add") }}
      </button>
    </template>
  </ModalShell>
</template>

<style scoped>
.quick {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.input-row {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 10px;
  color: var(--text-muted);
}
.input-row input {
  flex: 1;
  border: none;
  background: transparent;
  font-size: calc(15px * var(--fs-scale, 1));
  padding: 2px 0;
  box-shadow: none;
}
.parsed {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--accent);
  background: var(--bg-active);
  border-radius: 6px;
  padding: 6px 8px;
}
.parsed .p {
  color: var(--priority-high);
}
.parsed .tag {
  color: var(--text-secondary);
}
.controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.date-group,
.priority-group {
  display: flex;
  align-items: center;
  gap: 4px;
}
.date-group button,
.prio {
  border: 1px solid var(--border);
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 4px 8px;
  color: var(--text-secondary);
}
.date-group button.active,
.prio.active {
  background: var(--bg-active);
  border-color: var(--accent);
  color: var(--text);
}
.prio.active {
  color: var(--priority-high);
}
.hint {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.error {
  color: var(--danger);
  font-size: calc(12px * var(--fs-scale, 1));
  margin: 0;
}
</style>