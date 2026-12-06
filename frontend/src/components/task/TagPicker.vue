<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useTagsStore } from "../../stores/tags";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ selected: string[] }>();
const emit = defineEmits<{ change: [ids: string[]] }>();

const { t } = useI18n();
const tags = useTagsStore();
const open = ref(false);
const newName = ref("");

const chosen = computed(() => tags.tags.filter((tag) => props.selected.includes(tag.id)));

function toggle(id: string) {
  const next = props.selected.includes(id)
    ? props.selected.filter((item) => item !== id)
    : [...props.selected, id];
  emit("change", next);
}

async function createTag() {
  const name = newName.value.trim();
  if (!name) return;
  const created = await tags.create({ id: "", name, color: "#64748b" });
  newName.value = "";
  emit("change", [...props.selected, created.id]);
}
</script>

<template>
  <div class="tag-picker">
    <div class="chips">
      <button
        v-for="tag in chosen"
        :key="tag.id"
        type="button"
        class="chip"
        :style="{ color: tag.color, borderColor: tag.color }"
        @click="toggle(tag.id)"
      >
        {{ tag.name }} <span class="x">×</span>
      </button>
      <button type="button" class="add-chip" :title="t('task.addTag')" @click="open = !open">
        <AppIcon name="tag" :size="13" />
      </button>
    </div>
    <div v-if="open" class="popover">
      <div class="list">
        <label v-for="tag in tags.tags" :key="tag.id" class="option">
          <input type="checkbox" :checked="selected.includes(tag.id)" @change="toggle(tag.id)" />
          <span class="dot" :style="{ background: tag.color }" />
          {{ tag.name }}
        </label>
        <p v-if="tags.tags.length === 0" class="muted">{{ t("common.empty") }}</p>
      </div>
      <div class="create">
        <input v-model="newName" type="text" :placeholder="t('task.addTag')" @keydown.enter.prevent="createTag" />
        <button type="button" class="btn-primary" @click="createTag">{{ t("common.add") }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tag-picker {
  position: relative;
}
.chips {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
  align-items: center;
}
.chip {
  font-size: 11px;
  border: 1px solid;
  border-radius: 5px;
  padding: 2px 6px;
  background: transparent;
}
.chip .x {
  opacity: 0.6;
  margin-left: 2px;
}
.add-chip {
  color: var(--text-muted);
  border: 1px dashed var(--border-strong);
  border-radius: 5px;
  padding: 2px 5px;
}
.popover {
  position: absolute;
  right: 0;
  top: 28px;
  width: 220px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: var(--shadow-md);
  padding: 8px;
  z-index: 30;
}
.list {
  max-height: 180px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.option {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px;
  border-radius: 5px;
  font-size: 12px;
  cursor: pointer;
}
.option:hover {
  background: var(--bg-hover);
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.create {
  display: flex;
  gap: 4px;
  margin-top: 6px;
  border-top: 1px solid var(--border);
  padding-top: 6px;
}
.create input {
  flex: 1;
  font-size: 12px;
  padding: 4px 6px;
}
.create button {
  font-size: 12px;
  padding: 3px 8px;
}
</style>