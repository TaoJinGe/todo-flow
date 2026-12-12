<script setup lang="ts">
// 分类页面外壳：标题、内容插槽与底部恢复默认操作。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettingsStore, errorText } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { keysForSection } from "./catalog";

const props = withDefaults(
  defineProps<{
    section: string;
    showSectionReset?: boolean;
  }>(),
  { showSectionReset: true },
);

const settings = useSettingsStore();
const ui = useUiStore();
const { t } = useI18n();

const keys = computed(() => keysForSection(settings.schema, props.section));
const title = computed(() => t(`settings.sections.${props.section}.title`));
const desc = computed(() => t(`settings.sections.${props.section}.desc`));
const canReset = computed(() => settings.loaded && keys.value.length > 0);

async function resetSection() {
  if (!canReset.value) return;
  const ok = await ui.askConfirm({
    title: t("settings.resetSection"),
    message: t("settings.resetSectionConfirm", { section: title.value }),
    confirmText: t("common.confirm"),
    cancelText: t("common.cancel"),
  });
  if (!ok) return;
  try {
    await settings.reset(keys.value);
    ui.toast(t("settings.resetDone"), "success");
  } catch (err) {
    ui.toast(t("settings.saveFailed", { message: errorText(err) }), "error", 5200);
  }
}

async function resetAll() {
  const ok = await ui.askConfirm({
    title: t("settings.resetAll"),
    message: t("settings.resetAllConfirm"),
    confirmText: t("common.confirm"),
    cancelText: t("common.cancel"),
    danger: true,
  });
  if (!ok) return;
  try {
    await settings.resetAll();
    ui.toast(t("settings.resetDone"), "success");
  } catch (err) {
    ui.toast(t("settings.saveFailed", { message: errorText(err) }), "error", 5200);
  }
}
</script>

<template>
  <section class="section">
    <header class="head">
      <h2>{{ title }}</h2>
      <p>{{ desc }}</p>
    </header>
    <div class="rows">
      <slot />
    </div>
    <footer class="foot">
      <p v-if="!settings.loaded" class="muted foot-note">{{ t("settings.loadFailed") }}</p>
      <button v-if="showSectionReset" class="btn-ghost" type="button" :disabled="!canReset" @click="resetSection">
        {{ t("settings.resetSection") }}
      </button>
      <button class="btn-ghost" type="button" @click="resetAll">{{ t("settings.resetAll") }}</button>
    </footer>
  </section>
</template>

<style scoped>
.section {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  padding: 18px 22px 12px;
  max-width: 820px;
}
.head {
  padding-bottom: 10px;
}
.head h2 {
  font-size: calc(16px * var(--fs-scale, 1));
}
.head p {
  margin: 3px 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.rows {
  flex: 1;
}
.foot {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 14px 0 4px;
  border-top: 1px solid var(--border);
  margin-top: 16px;
}
.foot-note {
  margin: 0 auto 0 0;
  font-size: calc(12px * var(--fs-scale, 1));
}
.foot button {
  font-size: calc(12px * var(--fs-scale, 1));
  border: 1px solid var(--border);
}
</style>