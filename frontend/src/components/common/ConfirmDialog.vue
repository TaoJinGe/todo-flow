<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { useUiStore } from "../../stores/ui";
import ModalShell from "./ModalShell.vue";

const ui = useUiStore();
const { t } = useI18n();
</script>

<template>
  <ModalShell
    v-if="ui.confirm"
    :title="ui.confirm.title"
    width="420px"
    :close-on-overlay="false"
    @close="ui.resolveConfirm(false)"
  >
    <p class="message">{{ ui.confirm.message }}</p>
    <template #footer>
      <button type="button" @click="ui.resolveConfirm(false)">
        {{ ui.confirm.cancelText || t("common.cancel") }}
      </button>
      <button
        type="button"
        :class="ui.confirm.danger ? 'btn-danger' : 'btn-primary'"
        @click="ui.resolveConfirm(true)"
      >
        {{ ui.confirm.confirmText || t("common.confirm") }}
      </button>
    </template>
  </ModalShell>
</template>

<style scoped>
.message {
  margin: 0;
  color: var(--text-secondary);
  line-height: 1.6;
  white-space: pre-wrap;
}
</style>