<script setup lang="ts">
// 习惯编辑器：名称、图标、颜色、频率（daily/weekly/interval）、目标次数与提醒时间。
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Habit } from "../../types";
import { parseFrequency, serializeFrequency, type FrequencyType } from "./frequency";
import ModalShell from "../common/ModalShell.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ habit: Habit | null; saving?: boolean }>();
const emit = defineEmits<{ save: [habit: Habit]; close: [] }>();

const { t } = useI18n();

const ICONS = ["check", "sun", "habit", "coffee", "star", "focus", "clock", "light", "bell", "chart"];
const COLORS = ["#22c55e", "#3b82f6", "#f59e0b", "#ef4444", "#8b5cf6", "#ec4899", "#14b8a6", "#64748b"];
const DAY_KEYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"] as const;
const FREQ_TYPES: Array<{ value: FrequencyType; label: string }> = [
  { value: "daily", label: "habits.daily" },
  { value: "weekly", label: "habits.weekly" },
  { value: "interval", label: "habits.interval" },
];

const existing = props.habit
  ? parseFrequency(props.habit.frequency)
  : { type: "daily" as FrequencyType, days: [] as number[], interval: 1 };

const name = ref(props.habit?.name ?? "");
const icon = ref(props.habit?.icon || "check");
const color = ref(props.habit?.color || COLORS[0]);
const type = ref<FrequencyType>(existing.type);
const days = ref<number[]>([...existing.days]);
const interval = ref(Math.max(1, existing.interval));
const goal = ref(Math.max(1, props.habit?.goal ?? 1));
const reminderTime = ref(props.habit?.reminderTime ?? "");
const error = ref("");

function toggleDay(day: number) {
  days.value = days.value.includes(day)
    ? days.value.filter((item) => item !== day)
    : [...days.value, day].sort((a, b) => a - b);
}

function submit() {
  const trimmed = name.value.trim();
  if (!trimmed) {
    error.value = t("habits.nameRequired");
    return;
  }
  if (type.value === "weekly" && days.value.length === 0) {
    error.value = t("habits.daysRequired");
    return;
  }
  error.value = "";
  const base = props.habit;
  emit("save", {
    id: base?.id ?? "",
    name: trimmed,
    icon: icon.value,
    color: color.value,
    frequency: serializeFrequency({
      type: type.value,
      days: days.value,
      interval: interval.value,
    }),
    goal: Math.max(1, Math.round(goal.value || 1)),
    reminderTime: reminderTime.value,
    archived: base?.archived ?? false,
    sortOrder: base?.sortOrder ?? 0,
    createdAt: base?.createdAt ?? "",
    updatedAt: base?.updatedAt ?? "",
    deletedAt: "",
    version: base?.version ?? 0,
    todayCount: base?.todayCount ?? 0,
    streak: base?.streak ?? 0,
    totalDone: base?.totalDone ?? 0,
    completionRate: base?.completionRate ?? 0,
  });
}
</script>

<template>
  <ModalShell
    :title="habit ? t('habits.edit') : t('habits.new')"
    width="480px"
    @close="emit('close')"
  >
    <div class="form">
      <div class="field">
        <label>{{ t("habits.name") }}</label>
        <input
          v-model="name"
          type="text"
          maxlength="60"
          :placeholder="t('habits.name')"
          @keydown.enter="submit"
        />
      </div>

      <div class="field">
        <label>{{ t("habits.icon") }}</label>
        <div class="swatches">
          <button
            v-for="item in ICONS"
            :key="item"
            type="button"
            class="icon-btn"
            :class="{ active: icon === item }"
            @click="icon = item"
          >
            <AppIcon :name="item" :size="16" />
          </button>
        </div>
      </div>

      <div class="field">
        <label>{{ t("habits.color") }}</label>
        <div class="swatches">
          <button
            v-for="item in COLORS"
            :key="item"
            type="button"
            class="swatch"
            :class="{ active: color === item }"
            :style="{ background: item }"
            @click="color = item"
          >
            <AppIcon v-if="color === item" name="check" :size="12" />
          </button>
        </div>
      </div>

      <div class="field">
        <label>{{ t("habits.frequency") }}</label>
        <div class="segmented">
          <button
            v-for="option in FREQ_TYPES"
            :key="option.value"
            type="button"
            :class="{ active: type === option.value }"
            @click="type = option.value"
          >
            {{ t(option.label) }}
          </button>
        </div>
      </div>

      <div v-if="type === 'weekly'" class="field">
        <label>{{ t("habits.weeklyDays") }}</label>
        <div class="days">
          <button
            v-for="day in 7"
            :key="day"
            type="button"
            class="day"
            :class="{ active: days.includes(day) }"
            @click="toggleDay(day)"
          >
            {{ t(`common.weekdays.${DAY_KEYS[day - 1]}`) }}
          </button>
        </div>
      </div>

      <div v-if="type === 'interval'" class="field">
        <label>{{ t("habits.intervalDays") }}</label>
        <input v-model.number="interval" type="number" min="1" max="365" />
      </div>

      <div class="row">
        <div class="field">
          <label>{{ t("habits.goal") }}</label>
          <input v-model.number="goal" type="number" min="1" max="99" />
        </div>
        <div class="field">
          <label>{{ t("habits.reminder") }}</label>
          <input v-model="reminderTime" type="time" />
        </div>
      </div>

      <p v-if="error" class="error">{{ error }}</p>
    </div>

    <template #footer>
      <button type="button" @click="emit('close')">{{ t("common.cancel") }}</button>
      <button type="button" class="btn-primary" :disabled="saving" @click="submit">
        {{ saving ? t("common.loading") : t("common.save") }}
      </button>
    </template>
  </ModalShell>
</template>

<style scoped>
.form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.swatches {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.icon-btn {
  width: 30px;
  height: 30px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
.icon-btn.active {
  background: var(--bg-active);
  border-color: var(--accent);
  color: var(--accent);
}
.swatch {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  border: 2px solid transparent;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--accent-contrast);
  padding: 0;
}
.swatch.active {
  border-color: var(--text);
}
.segmented {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  background: var(--bg-hover);
  border-radius: 7px;
  align-self: flex-start;
}
.segmented button {
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 4px 12px;
  color: var(--text-secondary);
}
.segmented button.active {
  background: var(--bg-elevated);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.days {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.day {
  min-width: 40px;
  padding: 4px 6px;
  font-size: calc(11px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
.day.active {
  border-color: var(--accent);
  background: var(--bg-active);
  color: var(--accent);
}
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}
.error {
  margin: 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
</style>