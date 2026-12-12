<script setup lang="ts">
// 备份文件列表：展示名称、大小与时间，并提供恢复 / 校验操作。
import { useI18n } from "vue-i18n";
import type { BackupFile } from "../../types";
import AppIcon from "../common/AppIcon.vue";
import EmptyState from "../common/EmptyState.vue";
import { fileName, formatBytes, formatDateTime } from "./settingsFormat";

const props = defineProps<{ backups: BackupFile[]; busy?: boolean; loading?: boolean }>();
const emit = defineEmits<{ restore: [path: string]; verify: [path: string] }>();

const { t, locale } = useI18n();
</script>

<template>
  <div class="backups">
    <p v-if="loading" class="muted state">{{ t("common.loading") }}</p>
    <EmptyState v-else-if="props.backups.length === 0" icon="folder" :title="t('data.noBackups')" />
    <template v-else>
      <div v-for="item in props.backups" :key="item.path" class="backup-row">
        <div class="meta">
          <span class="name" :title="item.path">{{ item.name || fileName(item.path) }}</span>
          <span class="sub">
            {{ formatBytes(item.size) }} · {{ formatDateTime(item.createdAt, locale) }}
          </span>
        </div>
        <div class="actions">
          <button type="button" class="btn-ghost" :disabled="busy" @click="emit('verify', item.path)">
            {{ t("data.verify") }}
          </button>
          <button type="button" class="btn-ghost restore" :disabled="busy" @click="emit('restore', item.path)">
            <AppIcon name="reset" :size="13" />
            {{ t("data.restore") }}
          </button>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.state {
  padding: 12px 0;
  font-size: calc(12px * var(--fs-scale, 1));
}
.backup-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 7px 0;
  border-bottom: 1px solid var(--border);
}
.backup-row:last-child {
  border-bottom: none;
}
.meta {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.name {
  font-size: calc(12.5px * var(--fs-scale, 1));
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sub {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.actions {
  display: flex;
  gap: 4px;
  flex: none;
}
.actions button {
  font-size: calc(12px * var(--fs-scale, 1));
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 1px solid var(--border);
}
.actions button.restore {
  color: var(--accent);
}
</style>