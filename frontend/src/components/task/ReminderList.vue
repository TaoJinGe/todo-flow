<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Reminder, Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { useUiStore } from "../../stores/ui";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task; reminders: Reminder[] }>();
const tasks = useTasksStore();
const ui = useUiStore();
const { t } = useI18n();

const menuOpen = ref(false);
const custom = ref("");

const presets = [
  { minutes: 0, label: "task.reminderAtDue" },
  { minutes: 5, label: "task.reminderBefore" },
  { minutes: 10, label: "task.reminderBefore" },
  { minutes: 30, label: "task.reminderBefore" },
  { minutes: 60, label: "task.reminderBefore" },
  { minutes: 1440, label: "task.reminderBefore" },
];

async function addPreset(minutes: number) {
  menuOpen.value = false;
  try {
    await tasks.addReminder(props.task.id, minutes, "");
    await tasks.reloadSelection();
    ui.toast(t("common.saved"), "success");
  } catch (err) {
    ui.toast(String(err), "error", 5000);
  }
}

async function addCustom() {
  if (!custom.value) return;
  menuOpen.value = false;
  const iso = new Date(custom.value).toISOString();
  try {
    await tasks.addReminder(props.task.id, -1, iso);
    custom.value = "";
    await tasks.reloadSelection();
    ui.toast(t("common.saved"), "success");
  } catch (err) {
    ui.toast(String(err), "error", 5000);
  }
}

async function remove(reminder: Reminder) {
  await tasks.deleteReminder(reminder.id);
  await tasks.reloadSelection();
}

function display(value: string): string {
  if (!value) return "";
  try {
    return new Date(value).toLocaleString();
  } catch {
    return value;
  }
}
</script>

<template>
  <section class="reminders">
    <header class="head">
      <span class="label"><AppIcon name="bell" :size="14" />{{ t("task.reminders") }}</span>
      <button type="button" class="add" @click="menuOpen = !menuOpen">
        <AppIcon name="plus" :size="13" /> {{ t("task.addReminder") }}
      </button>
    </header>
    <div class="chips">
      <span v-for="reminder in reminders" :key="reminder.id" class="chip">
        {{ display(reminder.remindAt) }}
        <button type="button" @click="remove(reminder)">×</button>
      </span>
      <span v-if="reminders.length === 0" class="muted">—</span>
    </div>
    <div v-if="menuOpen" class="menu">
      <button
        v-for="preset in presets"
        :key="preset.minutes"
        type="button"
        @click="addPreset(preset.minutes)"
      >
        {{
          preset.minutes === 0
            ? t("task.reminderAtDue")
            : t("task.reminderBefore", { minutes: preset.minutes })
        }}
      </button>
      <div class="custom">
        <input v-model="custom" type="datetime-local" />
        <button type="button" class="btn-primary" @click="addCustom">{{ t("common.add") }}</button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.reminders {
  display: flex;
  flex-direction: column;
  gap: 5px;
  position: relative;
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--text-secondary);
}
.add {
  font-size: 11px;
  color: var(--text-muted);
  display: inline-flex;
  align-items: center;
  gap: 3px;
}
.chips {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  background: var(--bg-hover);
  border-radius: 5px;
  padding: 2px 6px;
  color: var(--text-secondary);
}
.chip button {
  padding: 0;
  font-size: 12px;
  color: var(--text-muted);
}
.menu {
  position: absolute;
  top: 24px;
  left: 0;
  z-index: 20;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: var(--shadow-md);
  padding: 4px;
  min-width: 200px;
}
.menu > button {
  display: block;
  width: 100%;
  text-align: left;
  font-size: 12px;
  padding: 6px 8px;
}
.custom {
  display: flex;
  gap: 4px;
  padding: 6px 4px 2px;
  border-top: 1px solid var(--border);
  margin-top: 4px;
}
.custom input {
  flex: 1;
  font-size: 11px;
  padding: 3px 5px;
}
</style>