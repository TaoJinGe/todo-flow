<script setup lang="ts">
// 已登录设备列表：当前设备标记、活跃时间与吊销操作。
import { useI18n } from "vue-i18n";
import type { Device } from "../../types";
import EmptyState from "../common/EmptyState.vue";
import { formatDateTime } from "./settingsFormat";

const props = defineProps<{ devices: Device[]; busy?: boolean; loading?: boolean }>();
const emit = defineEmits<{ revoke: [id: string] }>();

const { t, locale } = useI18n();
</script>

<template>
  <div class="devices">
    <p v-if="loading" class="muted state">{{ t("common.loading") }}</p>
    <EmptyState v-else-if="props.devices.length === 0" icon="monitor" :title="t('sync.noDevices')" />
    <template v-else>
      <div v-for="device in props.devices" :key="device.id" class="device-row">
        <div class="meta">
          <div class="name-line">
            <span class="name">{{ device.name || t("sync.deviceUnknown") }}</span>
            <span v-if="device.current" class="badge current">{{ t("sync.currentDevice") }}</span>
            <span v-if="device.revoked" class="badge revoked">{{ t("sync.revoked") }}</span>
          </div>
          <span class="sub">
            {{ device.platform || t("common.unknown") }} ·
            {{ t("sync.lastSeen") }} {{ device.lastSeenAt ? formatDateTime(device.lastSeenAt, locale) : "—" }}
          </span>
        </div>
        <button
          v-if="!device.current && !device.revoked"
          type="button"
          class="btn-ghost revoke"
          :disabled="busy"
          @click="emit('revoke', device.id)"
        >
          {{ t("sync.revoke") }}
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.state {
  padding: 10px 0;
  font-size: calc(12px * var(--fs-scale, 1));
}
.device-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 7px 0;
  border-bottom: 1px solid var(--border);
}
.device-row:last-child {
  border-bottom: none;
}
.meta {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.name-line {
  display: flex;
  align-items: center;
  gap: 6px;
}
.name {
  font-size: calc(13px * var(--fs-scale, 1));
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sub {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.badge {
  font-size: calc(10px * var(--fs-scale, 1));
  line-height: 16px;
  padding: 0 6px;
  border-radius: 999px;
  border: 1px solid var(--border);
  color: var(--text-muted);
  flex: none;
}
.badge.current {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 45%, transparent);
  background: color-mix(in srgb, var(--accent) 10%, transparent);
}
.badge.revoked {
  color: var(--danger);
  border-color: color-mix(in srgb, var(--danger) 45%, transparent);
}
.revoke {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
  border: 1px solid color-mix(in srgb, var(--danger) 35%, transparent);
  flex: none;
}
</style>