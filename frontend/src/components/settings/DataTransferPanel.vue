<script setup lang="ts">
// 数据导入导出：导出先选保存路径，导入通过完整路径预览后确认。
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { isDesktop, platform } from "../../platform";
import { errorText } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import type { ImportResult } from "../../types";
import GroupHead from "./GroupHead.vue";
import ImportPreviewModal from "./ImportPreviewModal.vue";
import SettingRow from "./SettingRow.vue";
import { exportName } from "./settingsFormat";
import { isCancelError } from "./useSettingControls";

const emit = defineEmits<{ changed: [] }>();

const { t } = useI18n();
const ui = useUiStore();

const busy = ref("");
const preview = ref<ImportResult | null>(null);
const previewPath = ref("");
const applying = ref(false);

async function exportAs(kind: "json" | "csv" | "ics") {
  if (busy.value) return;
  busy.value = kind;
  try {
    const path = await platform.desktop.pickSaveFile(exportName(kind));
    if (!path) return;
    const count = await platform.backup.exportTo(kind, path);
    ui.toast(t("data.exportDone", { n: count }), "success");
  } catch (err) {
    if (isCancelError(err)) return;
    ui.toast(t("data.exportFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}

async function previewImport() {
  if (!isDesktop) {
    ui.toast(t("settings.desktopOnly"), "error");
    return;
  }
  const input = window.prompt(t("data.importPathPrompt"), "");
  if (input === null) return;
  const path = input.trim();
  if (!path) {
    ui.toast(t("data.importPathRequired"), "error");
    return;
  }
  busy.value = "preview";
  try {
    const result = await platform.backup.importFile(path, false);
    previewPath.value = path;
    preview.value = result;
  } catch (err) {
    ui.toast(t("data.importFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    busy.value = "";
  }
}

async function applyImport() {
  if (!previewPath.value || applying.value) return;
  applying.value = true;
  try {
    const result = await platform.backup.importFile(previewPath.value, true);
    ui.toast(t("data.importDone", { tasks: result.tasks, lists: result.lists }), "success", 5000);
    preview.value = null;
    previewPath.value = "";
    emit("changed");
  } catch (err) {
    ui.toast(t("data.importFailed", { message: errorText(err) }), "error", 5200);
  } finally {
    applying.value = false;
  }
}
</script>

<template>
  <div>
    <GroupHead :title="t('settings.groups.transfer')" />
    <SettingRow :label="t('data.exportTitle')" :description="t('data.exportHint')">
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="exportAs('json')">
        JSON
      </button>
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="exportAs('csv')">
        CSV
      </button>
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="exportAs('ics')">
        ICS
      </button>
    </SettingRow>
    <SettingRow :label="t('data.importTitle')" :description="t('data.importHint')">
      <button type="button" class="btn-ghost action" :disabled="Boolean(busy)" @click="previewImport">
        {{ busy === "preview" ? t("common.loading") : t("settings.actions.chooseFile") }}
      </button>
    </SettingRow>
    <ImportPreviewModal
      v-if="preview"
      :path="previewPath"
      :result="preview"
      :busy="applying"
      @close="preview = null"
      @apply="applyImport"
    />
  </div>
</template>

<style scoped>
.action {
  border: 1px solid var(--border);
  font-size: 12px;
  padding: 4px 12px;
  height: 28px;
}
</style>