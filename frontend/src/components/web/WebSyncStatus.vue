<script setup lang="ts">
// Web 同步状态条：离线、同步中、失败与待同步变更提示，可手动触发同步。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import { useWebText } from "../web/useWebText";
import { useSyncStore } from "../../stores/sync";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const w = useWebText();
const sync = useSyncStore();
const ui = useUiStore();

const visible = computed(
  () =>
    sync.status.loggedIn &&
    (sync.status.state !== "idle" || sync.status.pendingChanges > 0 || Boolean(sync.status.lastError)),
);

const label = computed(() => {
  const status = sync.status;
  if (status.state === "syncing") return w("syncing");
  if (status.state === "offline") return w("offline");
  if (status.state === "error" || status.lastError) return w("syncFailed");
  if (status.pendingChanges > 0) return w("pending", { count: status.pendingChanges });
  return w("syncNow");
});

async function syncNow() {
  try {
    await sync.syncNow();
    ui.toast(t("toast.syncDone"), "success");
  } catch (err) {
    ui.toast(String(err), "error", 5200);
  }
}
</script>

<template>
  <div v-if="visible" class="sync-status" :class="sync.status.state">
    <span class="dot" />
    <span class="text text-truncate">{{ label }}</span>
    <button type="button" class="act" :disabled="sync.busy" @click="syncNow">
      <AppIcon name="refresh" :size="12" />
    </button>
  </div>
</template>

<style scoped>
.sync-status {
  position: fixed;
  right: 12px;
  bottom: 12px;
  z-index: 60;
  display: flex;
  align-items: center;
  gap: 7px;
  max-width: min(320px, calc(100vw - 24px));
  padding: 6px 8px 6px 10px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: var(--bg-elevated);
  box-shadow: var(--shadow-md);
  font-size: calc(11.5px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--text-muted);
  flex: none;
}
.sync-status.syncing .dot {
  background: var(--accent);
}
.sync-status.error .dot {
  background: var(--danger);
}
.sync-status.offline .dot {
  background: var(--warning);
}
.text {
  min-width: 0;
  max-width: 220px;
}
.act {
  width: 22px;
  height: 22px;
  padding: 0;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  flex: none;
}
</style>