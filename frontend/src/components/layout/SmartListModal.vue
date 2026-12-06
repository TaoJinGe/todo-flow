<script setup lang="ts">
import { ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useListsStore } from "../../stores/lists";
import { useTagsStore } from "../../stores/tags";
import { useUiStore } from "../../stores/ui";
import type { List } from "../../types";
import { listInput } from "../../utils/inputs";
import { parseSmartRule, serializeSmartRule, type SmartRule } from "../../utils/smartList";
import ModalShell from "../common/ModalShell.vue";

const props = withDefaults(defineProps<{ open: boolean; editing?: List | null }>(), { editing: null });
const emit = defineEmits<{ close: []; saved: [id: string] }>();

const { t } = useI18n();
const lists = useListsStore();
const tags = useTagsStore();
const ui = useUiStore();

const name = ref("");
const color = ref("#8b5cf6");
const rule = ref<SmartRule>(parseSmartRule(""));
const saving = ref(false);
const error = ref("");

const palette = ["#8b5cf6", "#3b82f6", "#22c55e", "#f59e0b", "#ef4444", "#14b8a6"];
const priorityOptions = [
  { value: 5, key: "task.priorityHigh" },
  { value: 3, key: "task.priorityMedium" },
  { value: 1, key: "task.priorityLow" },
  { value: 0, key: "task.priorityNone" },
];

watch(
  () => props.open,
  (open) => {
    if (!open) return;
    const current = props.editing;
    name.value = current?.name ?? "";
    color.value = current?.color || palette[0];
    rule.value = parseSmartRule(current?.ruleJson ?? "");
    error.value = "";
  },
  { immediate: true },
);

function togglePriority(value: number) {
  rule.value.priorities = rule.value.priorities.includes(value)
    ? rule.value.priorities.filter((item) => item !== value)
    : [...rule.value.priorities, value];
}

function toggleTag(id: string) {
  rule.value.tagIds = rule.value.tagIds.includes(id)
    ? rule.value.tagIds.filter((item) => item !== id)
    : [...rule.value.tagIds, id];
}

async function save() {
  if (!name.value.trim()) {
    error.value = t("smart.nameRequired");
    return;
  }
  saving.value = true;
  try {
    const payload = listInput({
      name: name.value.trim(),
      color: color.value,
      kind: "smart",
      ruleJson: serializeSmartRule(rule.value),
      viewMode: "list",
      icon: "filter",
    });
    if (props.editing) {
      await lists.update({ ...payload, id: props.editing.id });
      emit("saved", props.editing.id);
    } else {
      const created = await lists.create(payload);
      emit("saved", created.id);
    }
    emit("close");
  } catch (err) {
    error.value = String(err);
  } finally {
    saving.value = false;
  }
}

async function remove() {
  if (!props.editing) return;
  const ok = await ui.askConfirm({ title: t("common.delete"), message: props.editing.name, danger: true });
  if (!ok) return;
  await lists.remove(props.editing.id);
  emit("close");
}
</script>

<template>
  <ModalShell v-if="open" :title="editing ? t('smart.edit') : t('smart.new')" width="500px" @close="emit('close')">
    <div class="form">
      <div class="field">
        <label>{{ t("smart.name") }}</label>
        <input v-model="name" type="text" :placeholder="t('smart.namePlaceholder')" />
      </div>
      <div class="field">
        <label>{{ t("smart.priority") }}</label>
        <div class="chips">
          <button
            v-for="option in priorityOptions"
            :key="option.value"
            type="button"
            class="chip"
            :class="{ on: rule.priorities.includes(option.value) }"
            @click="togglePriority(option.value)"
          >
            {{ t(option.key) }}
          </button>
        </div>
      </div>
      <div class="field">
        <label>{{ t("smart.tags") }}</label>
        <div class="chips">
          <button
            v-for="tag in tags.tags"
            :key="tag.id"
            type="button"
            class="chip"
            :class="{ on: rule.tagIds.includes(tag.id) }"
            :style="rule.tagIds.includes(tag.id) ? { borderColor: tag.color, color: tag.color } : {}"
            @click="toggleTag(tag.id)"
          >
            {{ tag.name }}
          </button>
          <span v-if="tags.tags.length === 0" class="muted">{{ t("common.none") }}</span>
        </div>
      </div>
      <div class="dates">
        <div class="field">
          <label>{{ t("smart.dateFrom") }}</label>
          <input v-model="rule.dateFrom" type="date" />
        </div>
        <div class="field">
          <label>{{ t("smart.dateTo") }}</label>
          <input v-model="rule.dateTo" type="date" />
        </div>
      </div>
      <div class="field">
        <label>{{ t("smart.keyword") }}</label>
        <input v-model="rule.keyword" type="text" :placeholder="t('search.placeholder')" />
      </div>
      <label class="check">
        <input v-model="rule.includeCompleted" type="checkbox" />
        {{ t("smart.includeCompleted") }}
      </label>
      <div class="colors">
        <button
          v-for="item in palette"
          :key="item"
          type="button"
          class="swatch"
          :class="{ active: color === item }"
          :style="{ background: item }"
          @click="color = item"
        />
      </div>
      <p v-if="error" class="error">{{ error }}</p>
    </div>
    <template #footer>
      <button v-if="editing" type="button" class="btn-danger" @click="remove">{{ t("common.delete") }}</button>
      <span style="flex: 1" />
      <button type="button" @click="emit('close')">{{ t("common.cancel") }}</button>
      <button type="button" class="btn-primary" :disabled="saving" @click="save">{{ t("common.save") }}</button>
    </template>
  </ModalShell>
</template>

<style scoped>
.form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.chips {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}
.chip {
  border: 1px solid var(--border);
  padding: 3px 9px;
  font-size: 12px;
  color: var(--text-secondary);
}
.chip.on {
  border-color: var(--accent);
  background: var(--bg-active);
  color: var(--text);
}
.dates {
  display: flex;
  gap: 10px;
}
.dates .field {
  flex: 1;
}
.check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text-secondary);
}
.colors {
  display: flex;
  gap: 8px;
}
.swatch {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  padding: 0;
  border: 2px solid transparent;
}
.swatch.active {
  border-color: var(--text);
}
.error {
  color: var(--danger);
  font-size: 12px;
  margin: 0;
}
</style>