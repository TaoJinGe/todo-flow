<script setup lang="ts">
// 账号与同步：本地模式说明、登录注册、同步状态、设备管理与自动同步。
import { onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import type { AccountPayload } from "../../components/settings/catalog";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingNumber from "../../components/settings/SettingNumber.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import SyncAccountForm from "../../components/settings/SyncAccountForm.vue";
import SyncDeviceList from "../../components/settings/SyncDeviceList.vue";
import SyncStatusPanel from "../../components/settings/SyncStatusPanel.vue";
import { useWebText } from "../../components/web/useWebText";
import { isWeb } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import { useSyncStore } from "../../stores/sync";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const w = useWebText();
const settings = useSettingsStore();
const sync = useSyncStore();
const ui = useUiStore();

const busy = ref(false);
const devicesLoading = ref(false);
const error = ref("");
const resetToken = ref(0);

async function loadDevices() {
  if (!sync.isLoggedIn) return;
  devicesLoading.value = true;
  try {
    await sync.loadDevices();
  } catch (err) {
    ui.toast(t("sync.devicesLoadFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    devicesLoading.value = false;
  }
}

onMounted(async () => {
  await sync.load();
  await loadDevices();
});

watch(
  () => [settings.values["sync.enabled"], settings.values["sync.serverURL"], settings.values["sync.email"]],
  () => {
    void sync.load();
  },
);

async function onSubmit(payload: AccountPayload) {
  if (!payload.serverUrl) {
    error.value = t("sync.needServerUrl");
    return;
  }
  if (!payload.email || !payload.password) {
    error.value = t("sync.needCredentials");
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    if (payload.mode === "login") {
      await sync.login(payload.serverUrl, payload.email, payload.password, payload.deviceName);
    } else {
      await sync.register(payload.serverUrl, payload.email, payload.password, payload.deviceName);
    }
    await settings.load();
    await loadDevices();
    resetToken.value += 1;
    ui.toast(t(payload.mode === "login" ? "sync.loginSuccess" : "sync.registerSuccess"), "success");
  } catch (err) {
    error.value = t(payload.mode === "login" ? "sync.loginFailed" : "sync.registerFailed", {
      message: errorText(err),
    });
  } finally {
    busy.value = false;
  }
}

async function onTest(serverUrl: string) {
  if (!serverUrl) {
    error.value = t("sync.needServerUrl");
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    await sync.testConnection(serverUrl);
    ui.toast(t("sync.connectionOk"), "success");
  } catch (err) {
    error.value = t("sync.connectionFailed", { message: errorText(err) });
  } finally {
    busy.value = false;
  }
}

async function syncNow() {
  try {
    await sync.syncNow();
    ui.toast(t("toast.syncDone"), "success");
    await loadDevices();
  } catch (err) {
    ui.toast(t("sync.syncFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function logout() {
  const ok = await ui.askConfirm({
    title: t("sync.logout"),
    message: t("sync.logoutConfirm"),
    confirmText: t("common.confirm"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!ok) return;
  try {
    await sync.logout();
    await settings.load();
    error.value = "";
    ui.toast(t("sync.logoutSuccess"), "success");
  } catch (err) {
    ui.toast(t("sync.logoutFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function revoke(id: string) {
  const ok = await ui.askConfirm({
    title: t("sync.revoke"),
    message: t("sync.revokeConfirm"),
    confirmText: t("common.confirm"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!ok) return;
  try {
    await sync.revokeDevice(id);
    ui.toast(t("sync.revokedOk"), "success");
  } catch (err) {
    ui.toast(t("sync.revokeFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function refreshStatus() {
  await sync.load();
  await loadDevices();
}
</script>

<template>
  <SectionShell section="sync">
    <div class="local-card">
      <strong>{{ isWeb ? w("localMode") : t("sync.localMode") }}</strong>
      <p>{{ isWeb ? w("localHint") : t("sync.localHint") }}</p>
    </div>

    <template v-if="!sync.isLoggedIn">
      <GroupHead :title="t('settings.groups.account')" :hint="t('sync.modeSwitchHint')" />
      <SyncAccountForm
        :server-url="settings.values['sync.serverURL'] || ''"
        :email="settings.values['sync.email'] || ''"
        :device-name="settings.values['sync.deviceName'] || ''"
        :busy="busy"
        :error="error"
        :reset-token="resetToken"
        @submit="onSubmit"
        @test="onTest"
      />
    </template>

    <template v-else>
      <GroupHead :title="t('settings.groups.syncStatus')" :hint="t('sync.modeSwitchHint')" />
      <div class="status-toolbar">
        <button type="button" class="btn-ghost act" @click="refreshStatus">
          <AppIcon name="refresh" :size="13" />
          {{ t("sync.refresh") }}
        </button>
      </div>
      <SyncStatusPanel :status="sync.status" />
      <div class="status-actions">
        <button type="button" class="btn-primary act" :disabled="sync.busy" @click="syncNow">
          {{ sync.busy ? t("common.loading") : t("sync.syncNow") }}
        </button>
        <button type="button" class="btn-ghost act danger" @click="logout">{{ t("sync.logout") }}</button>
      </div>

      <SettingRow v-if="!isWeb" setting-key="sync.enabled">
        <SettingToggle setting-key="sync.enabled" />
      </SettingRow>
      <SettingRow setting-key="sync.autoSync">
        <SettingToggle setting-key="sync.autoSync" />
      </SettingRow>
      <SettingRow v-if="!isWeb" setting-key="sync.intervalSeconds" :description="t('sync.intervalHint')">
        <SettingNumber
          setting-key="sync.intervalSeconds"
          :min="30"
          :max="3600"
          :step="30"
          unit-key="settings.units.seconds"
        />
      </SettingRow>
      <p v-else class="web-hint">{{ w("fixedInterval") }}</p>

      <GroupHead :title="t('settings.groups.devices')" />
      <SyncDeviceList
        :devices="sync.devices"
        :busy="devicesLoading"
        :loading="devicesLoading"
        @revoke="revoke"
      />
    </template>
  </SectionShell>
</template>

<style scoped>
.local-card {
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg-elevated);
}
.local-card strong {
  font-size: calc(13px * var(--fs-scale, 1));
}
.local-card p {
  margin: 3px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
  line-height: 1.5;
}
.status-toolbar {
  display: flex;
  justify-content: flex-end;
  padding: 2px 0 6px;
}
.web-hint {
  margin: 2px 0 8px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.status-actions {
  display: flex;
  gap: 8px;
  padding: 10px 0 4px;
}
.act {
  height: 30px;
  padding: 0 14px;
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.act.btn-primary {
  border-color: var(--accent);
}
.act.danger {
  color: var(--danger);
  border-color: color-mix(in srgb, var(--danger) 35%, transparent);
}
</style>