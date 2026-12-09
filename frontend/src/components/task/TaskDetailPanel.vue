<script setup lang="ts">
// 任务详情弹窗外壳：居中浮窗 + 半透明遮罩，Esc / 点遮罩关闭。
// 只负责外壳与关闭行为，详情内容仍由 TaskDetail 承担。
import { onBeforeUnmount, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import TaskDetail from "./TaskDetail.vue";
import AppIcon from "../common/AppIcon.vue";

const tasks = useTasksStore();
const { t } = useI18n();

function close() {
  tasks.clearSelection();
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === "Escape") close();
}

onMounted(() => window.addEventListener("keydown", onKeydown));
onBeforeUnmount(() => window.removeEventListener("keydown", onKeydown));
</script>

<template>
  <div class="detail-modal" @click.self="close">
    <div class="sheet" role="dialog" aria-modal="true">
      <button type="button" class="close" :title="t('common.close')" @click="close">
        <AppIcon name="x" :size="16" />
      </button>
      <TaskDetail />
    </div>
  </div>
</template>

<style scoped>
.detail-modal {
  position: fixed;
  inset: 0;
  z-index: 90;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(17, 20, 26, 0.28);
  backdrop-filter: blur(1px);
}
.sheet {
  position: relative;
  display: flex;
  flex-direction: column;
  width: min(560px, calc(100vw - 32px));
  height: min(660px, calc(100vh - 48px));
  min-width: 0;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow-md);
  overflow: hidden;
}
.close {
  position: absolute;
  top: 8px;
  right: 8px;
  z-index: 5;
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--text-muted);
}
.close:hover {
  background: var(--bg-hover);
  color: var(--text);
}
@media (max-width: 720px) {
  .detail-modal {
    padding: 8px;
  }
  .sheet {
    width: 100%;
    height: calc(100vh - 16px);
  }
}
</style>
