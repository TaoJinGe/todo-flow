<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { Attachment, Task } from "../../types";
import { useTasksStore } from "../../stores/tasks";
import { useUiStore } from "../../stores/ui";
import { platform, isDesktop } from "../../platform";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task; attachments: Attachment[] }>();
const tasks = useTasksStore();
const ui = useUiStore();
const { t } = useI18n();

async function add() {
  try {
    await platform.desktop.addAttachment(props.task.id);
    await tasks.reloadSelection();
  } catch (err) {
    ui.toast(String(err), "error", 5000);
  }
}

async function open(attachment: Attachment) {
  try {
    await platform.desktop.openAttachment(attachment.id);
  } catch (err) {
    ui.toast(String(err), "error", 5000);
  }
}

async function remove(attachment: Attachment) {
  const ok = await ui.askConfirm({ title: t("common.delete"), message: attachment.name, danger: true });
  if (!ok) return;
  await tasks.deleteAttachment(attachment.id);
}

function size(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}
</script>

<template>
  <section class="attachments">
    <header class="head">
      <span class="label"><AppIcon name="paperclip" :size="14" />{{ t("task.attachments") }}</span>
      <button v-if="isDesktop" type="button" class="add" @click="add">
        <AppIcon name="plus" :size="13" /> {{ t("task.addAttachment") }}
      </button>
    </header>
    <div v-for="attachment in attachments" :key="attachment.id" class="item">
      <AppIcon name="paperclip" :size="13" />
      <button type="button" class="name text-truncate" @click="open(attachment)">{{ attachment.name }}</button>
      <span class="size">{{ size(attachment.size) }}</span>
      <button type="button" class="remove" @click="remove(attachment)"><AppIcon name="x" :size="13" /></button>
    </div>
    <p v-if="attachments.length === 0" class="muted">{{ t("common.none") }}</p>
  </section>
</template>

<style scoped>
.attachments {
  display: flex;
  flex-direction: column;
  gap: 4px;
  border-top: 1px solid var(--border);
  padding-top: 10px;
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
.item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  padding: 2px 0;
  color: var(--text-secondary);
}
.name {
  flex: 1;
  text-align: left;
  padding: 0;
  font-size: 12px;
  color: var(--text);
}
.name:hover {
  background: transparent;
  color: var(--accent);
}
.size {
  font-size: 11px;
  color: var(--text-muted);
}
.remove {
  color: var(--text-muted);
  padding: 1px;
}
</style>