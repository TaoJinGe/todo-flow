<script setup lang="ts">
// 任务偏好：默认清单、优先级、日期、提醒、排序分组与完成删除行为。
import { computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import type { SelectOption } from "../../components/settings/catalog";
import GroupHead from "../../components/settings/GroupHead.vue";
import SectionShell from "../../components/settings/SectionShell.vue";
import SettingNumber from "../../components/settings/SettingNumber.vue";
import SettingRow from "../../components/settings/SettingRow.vue";
import SettingSelect from "../../components/settings/SettingSelect.vue";
import SettingToggle from "../../components/settings/SettingToggle.vue";
import { useListsStore } from "../../stores/lists";

const { t } = useI18n();
const lists = useListsStore();

onMounted(async () => {
  if (!lists.lists.length) await lists.load();
});

const listOptions = computed<SelectOption[]>(() =>
  lists.lists.filter((item) => item.kind === "list").map((item) => ({ value: item.id, label: item.name })),
);
</script>

<template>
  <SectionShell section="tasks">
    <GroupHead :title="t('settings.groups.taskDefaults')" />
    <SettingRow setting-key="tasks.defaultListId">
      <SettingSelect setting-key="tasks.defaultListId" :options="listOptions" />
    </SettingRow>
    <SettingRow setting-key="tasks.defaultPriority">
      <SettingSelect setting-key="tasks.defaultPriority" options-key="priority" />
    </SettingRow>
    <SettingRow setting-key="tasks.defaultDue">
      <SettingSelect setting-key="tasks.defaultDue" options-key="defaultDue" />
    </SettingRow>
    <SettingRow setting-key="tasks.defaultReminderMinutes">
      <SettingNumber
        setting-key="tasks.defaultReminderMinutes"
        :min="0"
        :max="10080"
        :step="5"
        unit-key="settings.units.minutes"
      />
    </SettingRow>
    <SettingRow setting-key="tasks.defaultSort">
      <SettingSelect setting-key="tasks.defaultSort" options-key="sortBy" />
    </SettingRow>
    <SettingRow setting-key="tasks.defaultGroup">
      <SettingSelect setting-key="tasks.defaultGroup" options-key="groupBy" />
    </SettingRow>
    <SettingRow setting-key="tasks.insertAtTop">
      <SettingToggle setting-key="tasks.insertAtTop" />
    </SettingRow>

    <GroupHead :title="t('settings.groups.taskBehavior')" />
    <SettingRow setting-key="tasks.hideCompleted">
      <SettingToggle setting-key="tasks.hideCompleted" />
    </SettingRow>
    <SettingRow setting-key="tasks.naturalLanguage">
      <SettingToggle setting-key="tasks.naturalLanguage" />
    </SettingRow>
    <SettingRow setting-key="tasks.confirmComplete">
      <SettingToggle setting-key="tasks.confirmComplete" />
    </SettingRow>
    <SettingRow setting-key="tasks.confirmDelete">
      <SettingToggle setting-key="tasks.confirmDelete" />
    </SettingRow>
    <SettingRow setting-key="tasks.trashRetentionDays">
      <SettingNumber
        setting-key="tasks.trashRetentionDays"
        :min="0"
        :max="365"
        :step="1"
        unit-key="settings.units.days"
      />
    </SettingRow>
  </SectionShell>
</template>