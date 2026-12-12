<script setup lang="ts">
// 软件更新：版本、检查更新、下载与安装、更新策略与签名提示。
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../../components/common/AppIcon.vue";
import type { UpdateProgress } from "../../components/settings/catalog";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import UpdateReleasePanel from "../../components/settings/UpdateReleasePanel.vue";
import { isDesktop, platform } from "../../platform";
import { errorText } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import type { ReleaseInfo } from "../../types";

const { t } = useI18n();
const ui = useUiStore();

const version = ref("");
const info = ref<ReleaseInfo | null>(null);
const checking = ref(false);
const downloading = ref(false);
const installedPath = ref("");
const error = ref("");
const progress = ref<UpdateProgress>({ percent: 0, downloaded: 0, total: 0 });
const signature = ref<boolean | null>(null);

let dispose: (() => void) | null = null;

onMounted(async () => {
  if (!isDesktop) return;
  try {
    version.value = await platform.update.version();
    signature.value = await platform.update.signatureAvailable();
    dispose = platform.events.on("update:progress", (data: unknown) => {
      const payload = (data ?? {}) as Partial<UpdateProgress>;
      progress.value = {
        percent: Number(payload.percent ?? 0),
        downloaded: Number(payload.downloaded ?? 0),
        total: Number(payload.total ?? 0),
      };
    });
  } catch (err) {
    error.value = t("update.checkFailed", { message: errorText(err) });
  }
});

onBeforeUnmount(() => {
  dispose?.();
});

const hasUpdate = computed(() => Boolean(info.value?.hasUpdate));

async function check() {
  if (checking.value || !isDesktop) return;
  checking.value = true;
  error.value = "";
  try {
    info.value = await platform.update.check();
  } catch (err) {
    info.value = null;
    error.value = t("update.checkFailed", { message: errorText(err) });
  } finally {
    checking.value = false;
  }
}

async function download() {
  if (downloading.value || !isDesktop) return;
  downloading.value = true;
  error.value = "";
  progress.value = { percent: 0, downloaded: 0, total: 0 };
  try {
    installedPath.value = await platform.update.download();
    progress.value = { ...progress.value, percent: 100 };
    ui.toast(t("update.downloaded"), "success");
  } catch (err) {
    error.value = t("update.downloadFailed", { message: errorText(err) });
  } finally {
    downloading.value = false;
  }
}

async function install() {
  if (!installedPath.value) return;
  const ok = await ui.askConfirm({
    title: t("update.install"),
    message: t("update.installConfirm"),
    confirmText: t("common.confirm"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!ok) return;
  try {
    await platform.update.install(installedPath.value);
    ui.toast(t("update.installStarted"), "success");
  } catch (err) {
    ui.toast(t("update.installFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function openReleases() {
  try {
    await platform.update.releasesPage();
  } catch (err) {
    ui.toast(t("errors.generic", { message: errorText(err) }), "error", 5200);
  }
}

async function openReleasePage() {
  const url = info.value?.releaseUrl;
  if (!url) return;
  try {
    if (isDesktop) await platform.desktop.openUrl(url);
    else window.open(url, "_blank", "noopener");
  } catch (err) {
    ui.toast(t("errors.generic", { message: errorText(err) }), "error", 5200);
  }
}
</script>

<template>
  <SectionShell section="update">
    <SettingRow :label="t('update.currentVersion')">
      <span class="version">v{{ version || "—" }}</span>
      <button type="button" class="btn-ghost act" :disabled="checking" @click="check">
        <AppIcon name="refresh" :size="13" />
        {{ checking ? t("update.checking") : t("update.check") }}
      </button>
    </SettingRow>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-else-if="!info" class="muted note">{{ t("update.notChecked") }}</p>
    <p v-else-if="!hasUpdate" class="ok note">
      <AppIcon name="check" :size="14" />
      {{ t("update.upToDate") }}
    </p>

    <UpdateReleasePanel
      v-if="info && hasUpdate"
      :info="info"
      :downloading="downloading"
      :progress="progress"
      :installed-path="installedPath"
      @download="download"
      @install="install"
      @open-release="openReleasePage"
    />

    <GroupHead :title="t('settings.groups.updatePolicy')" />
    <SettingRow setting-key="update.autoCheck" :description="t('update.autoCheckHint')">
      <SettingToggle setting-key="update.autoCheck" />
    </SettingRow>
    <SettingRow setting-key="update.autoDownload" :description="t('update.autoDownloadHint')">
      <SettingToggle setting-key="update.autoDownload" />
    </SettingRow>
    <SettingRow :label="t('update.signatureHint')">
      <span class="signature" :class="{ ok: signature }">
        {{ signature ? t("update.signatureAvailable") : t("update.signatureUnavailable") }}
      </span>
    </SettingRow>
    <div class="links">
      <button type="button" class="btn-ghost act" @click="openReleases">
        <AppIcon name="external" :size="13" />
        {{ t("update.openReleases") }}
      </button>
      <span class="muted hint">{{ t("update.availableHint") }}</span>
    </div>
  </SectionShell>
</template>

<style scoped>
.version {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: calc(12.5px * var(--fs-scale, 1));
  color: var(--text-secondary);
  margin-right: 6px;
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
.error {
  margin: 8px 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--danger);
}
.note {
  margin: 10px 0;
  font-size: calc(12px * var(--fs-scale, 1));
}
.ok {
  display: flex;
  align-items: center;
  gap: 5px;
  color: var(--success);
}
.signature {
  font-size: calc(11.5px * var(--fs-scale, 1));
  color: var(--warning);
}
.signature.ok {
  color: var(--success);
}
.links {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-top: 12px;
}
.hint {
  font-size: calc(11.5px * var(--fs-scale, 1));
}
</style>