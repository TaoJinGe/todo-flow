<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useListsStore } from "../../stores/lists";
import { useUiStore } from "../../stores/ui";
import type { List } from "../../types";
import { listInput } from "../../utils/inputs";
import ModalShell from "../common/ModalShell.vue";
import AppIcon from "../common/AppIcon.vue";

const props = withDefaults(
  defineProps<{ open: boolean; editing?: List | null; kind?: "list" | "folder" }>(),
  { editing: null, kind: "list" },
);
const emit = defineEmits<{ close: []; saved: [id: string]; deleted: [id: string] }>();

const { t } = useI18n();
const lists = useListsStore();
const ui = useUiStore();

const name = ref("");
const color = ref("#3b82f6");
const icon = ref("list");
const folderId = ref("");
const archived = ref(false);
const saving = ref(false);
const error = ref("");

const palette = ["#3b82f6", "#22c55e", "#f59e0b", "#ef4444", "#8b5cf6", "#14b8a6", "#ec4899", "#64748b"];
const icons = ["list", "folder", "inbox", "star", "calendar", "focus", "habit", "chart"];
const isFolder = computed(() => (props.editing?.kind ?? props.kind) === "folder");

watch(
  () => props.open,
  (open) => {
    if (!open) return;
    const current = props.editing;
    name.value = current?.name ?? "";
    color.value = current?.color || palette[0];
    icon.value = current?.icon || (props.kind === "folder" ? "folder" : "list");
    folderId.value = current?.folderId ?? "";
    archived.value = Boolean(current?.archived);
    error.value = "";
  },
  { immediate: true },
);

async function save() {
  if (!name.value.trim()) {
    error.value = t("common.empty");
    return;
  }
  saving.value = true;
  try {
    if (props.editing) {
      await lists.update(
        listInput({
          id: props.editing.id,
          name: name.value.trim(),
          color: color.value,
          icon: icon.value,
          folderId: isFolder.value ? "" : folderId.value,
          archived: archived.value,
        }),
      );
      emit("saved", props.editing.id);
    } else {
      const created = await lists.create(
        listInput({
          name: name.value.trim(),
          color: color.value,
          icon: icon.value,
          kind: isFolder.value ? "folder" : "list",
          folderId: isFolder.value ? "" : folderId.value,
        }),
      );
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
  const ok = await ui.askConfirm({
    title: t("common.delete"),
    message: t("common.delete") + " " + props.editing.name + "?",
    danger: true,
  });
  if (!ok) return;
  try {
    await lists.remove(props.editing.id);
    emit("deleted", props.editing.id);
    emit("close");
  } catch (err) {
    error.value = String(err);
  }
}
</script>

<template>
  <ModalShell v-if="open" :title="editing ? t('common.edit') : t('nav.newList')" width="440px" @close="emit('close')">
    <div class="form">
      <div class="field">
        <label>{{ t("common.edit") }}</label>
        <input v-model="name" type="text" :placeholder="t('nav.lists')" @keydown.enter="save" />
      </div>
      <div class="field">
        <label>{{ t('common.more') }}</label>
        <div class="swatches">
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
      </div>
      <div class="field">
        <label>{{ t('settings.sections.appearance.title') }}</label>
        <div class="icons">
          <button
            v-for="item in icons"
            :key="item"
            type="button"
            class="icon-choice"
            :class="{ active: icon === item }"
            @click="icon = item"
          >
            <AppIcon :name="item" :size="16" />
          </button>
        </div>
      </div>
      <div v-if="!isFolder" class="field">
        <label>{{ t("nav.folders") }}</label>
        <select v-model="folderId">
          <option value="">{{ t("common.none") }}</option>
          <option v-for="folder in lists.folders" :key="folder.id" :value="folder.id">{{ folder.name }}</option>
        </select>
      </div>
      <label v-if="editing" class="archive">
        <input v-model="archived" type="checkbox" />
        {{ t("nav.archive") }}
      </label>
      <p v-if="error" class="error">{{ error }}</p>
    </div>
    <template #footer>
      <button v-if="editing" type="button" class="btn-danger" :disabled="saving" @click="remove">
        {{ t("common.delete") }}
      </button>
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
  gap: 14px;
}
.swatches {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.swatch {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  padding: 0;
  border: 2px solid transparent;
}
.swatch.active {
  border-color: var(--text);
}
.icons {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.icon-choice {
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
.icon-choice.active {
  background: var(--bg-active);
  border-color: var(--accent);
  color: var(--text);
}
.archive {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-secondary);
  font-size: 13px;
}
.error {
  color: var(--danger);
  margin: 0;
  font-size: 12px;
}
</style>