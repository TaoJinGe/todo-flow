<script setup lang="ts">
// 卡片字段多选：写入 appearance.cardFields（JSON 字符串数组）。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { MultiOption } from "./catalog";
import SettingMulti from "./SettingMulti.vue";

const { t, locale } = useI18n();

const fields = ["date", "priority", "tags", "subtasks"] as const;

const options = computed<MultiOption[]>(() => {
  void locale.value;
  return fields.map((value) => ({ value, label: t(`settings.options.cardField.${value}`) }));
});
</script>

<template>
  <SettingMulti setting-key="appearance.cardFields" :options="options" />
</template>