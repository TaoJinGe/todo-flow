<script setup lang="ts">
// 数据维护：完整性检查、诊断日志导出与缓存清理。
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { platform } from "../../platform";
import { errorText } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import GroupHead from "./GroupHead.vue";
import SettingRow from "./SettingRow.vue";
import { formatBytes } from "./settingsFormat";

const { t } = useI18n();
const ui = useUiStore();

const busy = ref("");
const integrityText = ref("");

async function checkIntegrity() {
  if (busy.value) return;
  busy.value = "integrity";
  integrityText.value = "";
  try {
    const result = await platform.backup.integrity();
    integrityText.value = result;
    if (result.toLowerCase().startsWith("ok")) {
      ui.toast(t("data.integrityOk"), "success");
    } else {
      ui.toast(t("data.integrityFailed", { message: result }), "error", 6000);
    }
  } catch (err) {
    ui.toast(t("data.integrityFailed", { message: errorText(err) }), "error", 6000);
  } finally {
    busy.value = "";
  }
}

async function exportDiagnostics() {
  if (busy.value) return;
  busy.value = "diagnostics";
  try {
    const path = await platform.backup.diagnostics();
    ui.toast(t("data.diagnosticsPath", { path }), "success", 6000);
    await platform.desktop.openPath(path);
  } catch (err) {
    ui.toast(t("data.diagnosticsFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}

async function clearCache() {
  if (busy.value) return;
  busy.value = "cache";
  try {
    const freed = await platform.backup.clearCache();
    ui.toast(t("data.clearCacheDone", { size: formatBytes(freed) }), "success");
  } catch (err) {
    ui.toast(t("data.cacheFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}
</script>

<template>
  <div>
    <GroupHead :title="t('settings.groups.maintenance')" />
    <SettingRow :label="t('data.integrity')" :description="t('data.integrityHint')">
      <span v-if="integrityText" class="result" :title="integrityText">{{ integrityText }}</span>
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="checkIntegrity">
        {{ busy === "integrity" ? t("common.loading") : t("common.preview") }}
      </button>
    </SettingRow>
    <SettingRow :label="t('data.diagnostics')" :description="t('data.diagnosticsHint')">
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="exportDiagnostics">
        {{ busy === "diagnostics" ? t("common.loading") : t("data.diagnostics") }}
      </button>
    </SettingRow>
    <SettingRow :label="t('data.clearCache')" :description="t('data.cacheHint')">
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="clearCache">
        {{ busy === "cache" ? t("common.loading") : t("data.clearCache") }}
      </button>
    </SettingRow>
  </div>
</template>

<style scoped>
.action {
  border: 1px solid var(--border);
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 4px 12px;
  height: 28px;
}
.result {
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
</style>