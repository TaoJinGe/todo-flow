<script setup lang="ts">
// 工作日多选：写入 datetime.workdays（JSON 数字数组，1=周一 … 7=周日）。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { MultiOption } from "./catalog";
import SettingMulti from "./SettingMulti.vue";

const { t, locale } = useI18n();

const days = [
  { value: "1", key: "mon" },
  { value: "2", key: "tue" },
  { value: "3", key: "wed" },
  { value: "4", key: "thu" },
  { value: "5", key: "fri" },
  { value: "6", key: "sat" },
  { value: "7", key: "sun" },
] as const;

const options = computed<MultiOption[]>(() => {
  void locale.value;
  return days.map((day) => ({ value: day.value, label: t(`common.weekdays.${day.key}`) }));
});
</script>

<template>
  <SettingMulti setting-key="datetime.workdays" :options="options" numeric />
</template>