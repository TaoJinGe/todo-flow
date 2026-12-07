<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ startTime: string; dueTime: string; allDay: boolean }>();
const emit = defineEmits<{
  save: [value: { startTime: string; dueTime: string; allDay: boolean }];
  clear: [];
}>();
const { t } = useI18n();

const start = ref(props.startTime || props.dueTime || "09:00");
const end = ref(props.dueTime || "10:00");
const allDay = ref(props.allDay || !props.dueTime);

const presets = [
  { start: "09:00", end: "10:00" },
  { start: "14:00", end: "15:00" },
  { start: "18:00", end: "19:00" },
  { start: "20:00", end: "21:00" },
];

function applyPreset(value: { start: string; end: string }) {
  start.value = value.start;
  end.value = value.end;
  allDay.value = false;
}

function save() {
  emit("save", {
    startTime: allDay.value ? "" : start.value,
    dueTime: allDay.value ? "" : end.value,
    allDay: allDay.value,
  });
}
</script>

<template>
  <div class="time-popover" @click.stop>
    <header>
      <strong>{{ t("task.timeRange") }}</strong>
      <label class="all-day">
        <input v-model="allDay" type="checkbox" />
        {{ t("task.allDay") }}
      </label>
    </header>
    <div class="fields" :class="{ disabled: allDay }">
      <label>
        <span>{{ t("task.startTime") }}</span>
        <input v-model="start" type="time" :disabled="allDay" />
      </label>
      <span class="dash">–</span>
      <label>
        <span>{{ t("task.dueTime") }}</span>
        <input v-model="end" type="time" :disabled="allDay" />
      </label>
    </div>
    <div class="presets">
      <button v-for="item in presets" :key="item.start" type="button" @click="applyPreset(item)">
        {{ item.start }}–{{ item.end }}
      </button>
    </div>
    <footer>
      <button type="button" class="clear" @click="emit('clear')">{{ t("task.clearTime") }}</button>
      <button type="button" class="save" @click="save">
        <AppIcon name="check" :size="13" /> {{ t("common.confirm") }}
      </button>
    </footer>
  </div>
</template>

<style scoped>
.time-popover {
  position: absolute;
  z-index: 120;
  top: 30px;
  left: 0;
  width: 258px;
  padding: 10px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 9px;
  box-shadow: var(--shadow-md);
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 8px;
}
.all-day {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  color: var(--text-secondary);
}
.fields {
  display: flex;
  align-items: flex-end;
  gap: 8px;
}
.fields.disabled {
  opacity: 0.5;
}
.fields label {
  display: flex;
  flex-direction: column;
  gap: 3px;
  font-size: 11px;
  color: var(--text-muted);
}
.fields input {
  width: 100px;
  height: 30px;
  font-size: 12px;
}
.dash {
  padding-bottom: 7px;
  color: var(--text-muted);
}
.presets {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin: 9px 0;
}
.presets button {
  font-size: 10px;
  padding: 3px 7px;
  border: 1px solid var(--border);
  border-radius: 10px;
  color: var(--text-secondary);
}
footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid var(--border);
  padding-top: 8px;
}
.clear {
  color: var(--danger);
  font-size: 11px;
}
.save {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: #fff;
  background: var(--accent);
  border-radius: 6px;
  padding: 4px 10px;
}
</style>