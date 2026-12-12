<script setup lang="ts">
// 数据管理：存储信息、备份设置与备份列表、导入导出与维护操作。
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import BackupList from "../../components/settings/BackupList.vue";
import type { InfoItem } from "../../components/settings/catalog";
import DataMaintenance from "../../components/settings/DataMaintenance.vue";
import DataTransferPanel from "../../components/settings/DataTransferPanel.vue";
import GroupHead from "../../components/settings/GroupHead.vue";
import InfoGrid from "../../components/settings/InfoGrid.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingNumber from "../../components/settings/SettingNumber.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import { fileName, formatBytes, formatDateTime } from "../../components/settings/settingsFormat";
import { isCancelError, useSaver } from "../../components/settings/useSettingControls";
import { isDesktop, platform } from "../../platform";
import { errorText, useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import type { BackupFile, BackupInfo } from "../../types";

const { t, locale } = useI18n();
const ui = useUiStore();
const settings = useSettingsStore();
const { save } = useSaver();

const info = ref<BackupInfo | null>(null);
const backups = ref<BackupFile[]>([]);
const loading = ref(false);
const loadError = ref("");
const busy = ref("");

const infoItems = computed<InfoItem[]>(() => {
  const data = info.value;
  if (!data) return [];
  return [
    { label: t("data.location"), value: data.dataDir, mono: true },
    { label: t("data.databasePath"), value: data.databasePath, mono: true },
    { label: t("data.databaseSize"), value: formatBytes(data.databaseSize) },
    { label: t("data.backupDir"), value: data.backupDir, mono: true },
    {
      label: t("data.lastBackup"),
      value: data.lastBackupAt ? formatDateTime(data.lastBackupAt, locale.value) : t("data.neverBackedUp"),
    },
  ];
});

async function load() {
  loading.value = true;
  loadError.value = "";
  try {
    const [nextInfo, nextBackups] = await Promise.all([platform.backup.info(), platform.backup.list()]);
    info.value = nextInfo;
    backups.value = nextBackups ?? [];
  } catch (err) {
    loadError.value = t("data.loadFailed", { message: errorText(err) });
  } finally {
    loading.value = false;
  }
}

onMounted(load);

watch(
  () => settings.values["data.backupDir"],
  () => {
    void load();
  },
);

async function backupNow() {
  if (busy.value) return;
  busy.value = "backup";
  try {
    const path = await platform.backup.backupNow();
    ui.toast(t("data.backupDone", { name: fileName(path) }), "success", 4200);
    await load();
  } catch (err) {
    ui.toast(t("data.backupFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}

async function restore(path: string) {
  const ok = await ui.askConfirm({
    title: t("data.restore"),
    message: t("data.restoreConfirm"),
    confirmText: t("common.confirm"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!ok) return;
  busy.value = "restore";
  try {
    await platform.backup.restore(path);
    ui.toast(t("data.restored"), "success");
    await load();
  } catch (err) {
    ui.toast(t("data.restoreFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}

async function verify(path: string) {
  busy.value = "verify";
  try {
    await platform.backup.verify(path);
    ui.toast(t("data.verifyOk"), "success");
  } catch (err) {
    ui.toast(t("data.verifyFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}

async function openDataDir() {
  try {
    await platform.desktop.openDataDir();
  } catch (err) {
    ui.toast(t("data.loadFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function openBackupDir() {
  try {
    await platform.backup.openDir();
  } catch (err) {
    ui.toast(t("data.loadFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function changeBackupDir() {
  if (!isDesktop) {
    ui.toast(t("settings.desktopOnly"), "error");
    return;
  }
  try {
    const dir = await platform.desktop.pickFolder();
    if (!dir) return;
    if (await save("data.backupDir", dir)) await load();
  } catch (err) {
    if (isCancelError(err)) return;
    ui.toast(t("settings.saveFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function resetBackupDir() {
  if (await save("data.backupDir", "")) await load();
}
</script>

<template>
  <SectionShell section="data">
    <GroupHead :title="t('settings.groups.storage')" />
    <p v-if="loadError" class="error">{{ loadError }}</p>
    <p v-else-if="loading && !info" class="muted loading">{{ t("common.loading") }}</p>
    <InfoGrid v-else-if="info" :items="infoItems" />
    <div class="row-actions">
      <button type="button" class="btn-ghost act" @click="openDataDir">
        <AppIcon name="folder" :size="13" />
        {{ t("settings.actions.openDataDir") }}
      </button>
      <button type="button" class="btn-ghost act" @click="openBackupDir">
        <AppIcon name="folder" :size="13" />
        {{ t("data.openDir") }}
      </button>
      <button type="button" class="btn-ghost act" @click="load">
        <AppIcon name="refresh" :size="13" />
        {{ t("settings.actions.refresh") }}
      </button>
    </div>

    <GroupHead :title="t('settings.groups.backup')" />
    <SettingRow :label="t('data.backupNow')" :description="t('data.manualBackupHint')">
      <button type="button" class="btn-ghost act" :disabled="busy === 'backup'" @click="backupNow">
        <AppIcon name="download" :size="13" />
        {{ t("data.backupNow") }}
      </button>
    </SettingRow>
    <SettingRow setting-key="data.autoBackup">
      <SettingToggle setting-key="data.autoBackup" />
    </SettingRow>
    <SettingRow setting-key="data.backupIntervalHours">
      <SettingNumber
        setting-key="data.backupIntervalHours"
        :min="1"
        :max="720"
        :step="1"
        unit-key="settings.units.hours"
      />
    </SettingRow>
    <SettingRow setting-key="data.backupKeep">
      <SettingNumber setting-key="data.backupKeep" :min="1" :max="100" :step="1" unit-key="settings.units.count" />
    </SettingRow>
    <SettingRow :label="t('data.backupDir')" :description="t('data.backupDirHint')">
      <button type="button" class="btn-ghost act" @click="changeBackupDir">
        {{ t("data.changeBackupDir") }}
      </button>
      <button type="button" class="btn-ghost act" @click="resetBackupDir">
        {{ t("data.backupDirDefault") }}
      </button>
    </SettingRow>
    <p class="list-title">{{ t("data.backups") }}</p>
    <BackupList
      :backups="backups"
      :loading="loading"
      :busy="busy === 'restore' || busy === 'verify'"
      @restore="restore"
      @verify="verify"
    />

    <DataTransferPanel @changed="load" />
    <DataMaintenance />
  </SectionShell>
</template>

<style scoped>
.error {
  margin: 6px 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
.loading {
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 8px 0;
}
.row-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 10px 0 4px;
}
.list-title {
  margin: 14px 0 2px;
  font-size: calc(12px * var(--fs-scale, 1));
  font-weight: 600;
  color: var(--text-secondary);
}
.act {
  height: 28px;
  padding: 0 10px;
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
</style>