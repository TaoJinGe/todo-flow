<script setup lang="ts">
// 更新详情卡片：版本说明、下载进度与下载 / 安装按钮。
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import type { ReleaseInfo } from "../../types";
import type { UpdateProgress } from "./catalog";
import { fileName, formatDateTime } from "./settingsFormat";

const props = defineProps<{
  info: ReleaseInfo;
  downloading: boolean;
  progress: UpdateProgress;
  installedPath: string;
}>();

const emit = defineEmits<{ download: []; install: []; openRelease: [] }>();

const { t, locale } = useI18n();
</script>

<template>
  <div class="release">
    <div class="release-head">
      <span class="available">{{ t("update.available", { version: props.info.latestVersion }) }}</span>
      <span class="muted date">{{ t("update.latest") }} · {{ props.info.latestVersion }}</span>
    </div>
    <p v-if="props.info.publishedAt" class="muted date">
      {{ t("update.publishedAt", { date: formatDateTime(props.info.publishedAt, locale) }) }}
    </p>
    <pre class="notes scroll">{{ props.info.notes || t("update.noNotes") }}</pre>
    <div v-if="props.downloading || props.progress.percent > 0" class="progress">
      <div class="bar"><span :style="{ width: `${props.progress.percent}%` }" /></div>
      <span class="percent">{{ t("update.downloadProgress", { percent: props.progress.percent }) }}</span>
    </div>
    <p v-if="props.installedPath" class="ready">
      {{ t("update.ready", { name: fileName(props.installedPath) }) }}
    </p>
    <div class="release-actions">
      <button type="button" class="btn-ghost act" :disabled="props.downloading" @click="emit('download')">
        {{ props.downloading ? t("update.downloading") : t("update.download") }}
      </button>
      <button type="button" class="btn-primary act" :disabled="!props.installedPath" @click="emit('install')">
        {{ t("update.install") }}
      </button>
      <button v-if="props.info.releaseUrl" type="button" class="btn-ghost act" @click="emit('openRelease')">
        <AppIcon name="external" :size="13" />
        {{ t("update.openReleasePage") }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.release {
  margin: 8px 0 4px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg-elevated);
}
.release-head {
  display: flex;
  align-items: baseline;
  gap: 8px;
}
.available {
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--accent);
  font-weight: 600;
}
.date {
  font-size: calc(11.5px * var(--fs-scale, 1));
  margin: 2px 0;
}
.notes {
  margin: 8px 0;
  padding: 8px 10px;
  max-height: 140px;
  font-family: inherit;
  font-size: calc(12px * var(--fs-scale, 1));
  line-height: 1.55;
  color: var(--text-secondary);
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 6px;
  white-space: pre-wrap;
  word-break: break-word;
}
.progress {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 8px 0;
}
.bar {
  flex: 1;
  height: 6px;
  border-radius: 999px;
  background: var(--bg-hover);
  overflow: hidden;
}
.bar span {
  display: block;
  height: 100%;
  background: var(--accent);
  transition: width 0.2s ease;
}
.percent {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  white-space: nowrap;
}
.ready {
  margin: 6px 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--success);
}
.release-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding-top: 4px;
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