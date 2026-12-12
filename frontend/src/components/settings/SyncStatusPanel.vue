<script setup lang="ts">
// 同步状态展示：状态、账号、最后同步、待同步数量与错误详情。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { InfoItem } from "./catalog";
import type { SyncStatus } from "../../types";
import InfoGrid from "./InfoGrid.vue";
import { formatDateTime } from "./settingsFormat";

const props = defineProps<{ status: SyncStatus }>();
const { t, te, locale } = useI18n();

const stateLabel = computed(() => {
  const key = `sync.state.${props.status.state}`;
  return te(key) ? t(key) : t("sync.state.idle");
});

const items = computed<InfoItem[]>(() => [
  { label: t("sync.serverUrl"), value: props.status.serverUrl, mono: true },
  { label: t("sync.deviceName"), value: props.status.deviceName },
  { label: t("sync.lastSync"), value: props.status.lastSyncAt ? formatDateTime(props.status.lastSyncAt, locale.value) : t("sync.neverSynced") },
  { label: t("sync.pending"), value: `${props.status.pendingChanges} ${t("sync.pendingUnit")}` },
]);
</script>

<template>
  <div class="panel">
    <div class="state-line">
      <span class="dot" :class="status.state" />
      <strong>{{ stateLabel }}</strong>
      <span class="account">{{ status.account || t("sync.localMode") }}</span>
    </div>
    <InfoGrid :items="items" />
    <div v-if="status.lastError" class="error">
      <span class="error-title">{{ t("sync.errorDetail") }}</span>
      <p>{{ status.lastError }}</p>
    </div>
  </div>
</template>

<style scoped>
.panel {
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg-elevated);
}
.state-line {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-bottom: 6px;
  font-size: calc(13px * var(--fs-scale, 1));
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--text-muted);
  flex: none;
}
.dot.idle {
  background: var(--success);
}
.dot.syncing {
  background: var(--accent);
}
.dot.error {
  background: var(--danger);
}
.dot.offline {
  background: var(--warning);
}
.account {
  margin-left: auto;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.error {
  padding-top: 8px;
  border-top: 1px solid var(--border);
  margin-top: 6px;
}
.error-title {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
.error p {
  margin: 2px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  word-break: break-word;
}
</style>