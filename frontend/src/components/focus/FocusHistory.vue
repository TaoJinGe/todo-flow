<script setup lang="ts">
// 今日专注记录列表：展示时间、模式、关联任务、时长与完成状态。
import { useI18n } from "vue-i18n";
import type { FocusSession } from "../../types";
import { clockFromTimestamp, durationClock } from "../../utils/format";
import AppIcon from "../common/AppIcon.vue";
import EmptyState from "../common/EmptyState.vue";

defineProps<{
  sessions: FocusSession[];
  titles: Record<string, string>;
  timeFormat: "12" | "24";
}>();
const emit = defineEmits<{ remove: [id: string] }>();

const { t } = useI18n();
</script>

<template>
  <section class="history">
    <header>
      <h3>{{ t("focus.history") }}</h3>
      <span class="muted">{{ t("focus.sessionsCount", { n: sessions.length }) }}</span>
    </header>
    <EmptyState v-if="sessions.length === 0" icon="focus" :title="t('focus.noHistory')" />
    <ul v-else class="list scroll">
      <li v-for="session in sessions" :key="session.id" class="row">
        <div class="time">
          <strong>{{ clockFromTimestamp(session.startedAt, timeFormat) }}</strong>
          <span class="muted">→ {{ clockFromTimestamp(session.endedAt, timeFormat) }}</span>
        </div>
        <div class="body">
          <span class="mode">{{ t(`focus.${session.mode}`) }}</span>
          <span class="task text-truncate">
            {{ titles[session.taskId] || t("focus.noTask") }}
          </span>
        </div>
        <div class="end">
          <span class="duration">{{ durationClock(session.actualSeconds) }}</span>
          <span v-if="!session.completed" class="unfinished">{{ t("focus.unfinished") }}</span>
          <button
            type="button"
            class="delete"
            :title="t('focus.deleteRecord')"
            @click="emit('remove', session.id)"
          >
            <AppIcon name="trash" :size="13" />
          </button>
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.history {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow: hidden;
}
header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
}
header h3 {
  font-size: calc(13px * var(--fs-scale, 1));
}
header span {
  font-size: calc(11px * var(--fs-scale, 1));
}
.list {
  flex: 1;
  min-height: 0;
}
.row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  font-size: calc(12px * var(--fs-scale, 1));
}
.row:hover {
  background: var(--bg-hover);
}
.time {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 74px;
  font-variant-numeric: tabular-nums;
  font-size: calc(11px * var(--fs-scale, 1));
}
.time strong {
  font-weight: 600;
}
.body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.mode {
  align-self: flex-start;
  font-size: calc(10px * var(--fs-scale, 1));
  color: var(--text-secondary);
  background: var(--bg-hover);
  border-radius: 4px;
  padding: 0 5px;
}
.task {
  min-width: 0;
}
.end {
  display: flex;
  align-items: center;
  gap: 6px;
}
.duration {
  font-variant-numeric: tabular-nums;
  color: var(--text-secondary);
}
.unfinished {
  font-size: calc(10px * var(--fs-scale, 1));
  color: var(--warning);
}
.delete {
  padding: 2px;
  color: var(--text-muted);
  opacity: 0;
}
.row:hover .delete {
  opacity: 1;
}
.delete:hover {
  color: var(--danger);
}
</style>