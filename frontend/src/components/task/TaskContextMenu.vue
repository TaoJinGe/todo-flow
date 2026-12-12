<script setup lang="ts">
// 任务右键菜单：参考滴答清单的常用项，只保留本项目真实支持的能力。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useTaskMenu } from "../../composables/useTaskMenu";
import { useTasksStore } from "../../stores/tasks";
import { useListsStore } from "../../stores/lists";
import { useUiStore } from "../../stores/ui";
import { addDays, todayString } from "../../utils/date";
import AppIcon from "../common/AppIcon.vue";

const { t } = useI18n();
const { state, close } = useTaskMenu();
const tasks = useTasksStore();
const lists = useListsStore();
const ui = useUiStore();

const menuRef = ref<HTMLElement | null>(null);
const pos = ref({ left: 0, top: 0 });
const moving = ref(false);

const task = computed(() => state.value?.task ?? null);
const done = computed(() => task.value?.status === "done");

const priorities = computed(() => [
  { value: 5, label: t("task.priorityHigh"), cls: "p5" },
  { value: 3, label: t("task.priorityMedium"), cls: "p3" },
  { value: 1, label: t("task.priorityLow"), cls: "p1" },
  { value: 0, label: t("task.priorityNone"), cls: "p0" },
]);

// Excel 式边界收敛：靠近窗口右边/下边时向内收，避免菜单被裁掉。
async function place() {
  pos.value = { left: state.value?.x ?? 0, top: state.value?.y ?? 0 };
  await nextTick();
  const el = menuRef.value;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  const left = Math.min(pos.value.left, window.innerWidth - rect.width - 8);
  const top = Math.min(pos.value.top, window.innerHeight - rect.height - 8);
  pos.value = { left: Math.max(8, left), top: Math.max(8, top) };
}

async function run(action: () => Promise<void> | void) {
  await action();
  close();
}

function setPriority(value: number) {
  void run(async () => {
    if (!task.value) return;
    await tasks.patch(task.value.id, { priority: value });
  });
}

function setDue(days: number) {
  void run(async () => {
    if (!task.value) return;
    await tasks.patch(task.value.id, { dueDate: addDays(todayString(), days), allDay: true });
  });
}

function clearDue() {
  void run(async () => {
    if (!task.value) return;
    await tasks.patch(task.value.id, { dueDate: "", dueTime: "", allDay: false });
  });
}

function moveTo(listId: string) {
  void run(async () => {
    if (!task.value) return;
    await tasks.move(task.value.id, listId);
  });
}

function duplicate() {
  void run(async () => {
    if (task.value) await tasks.duplicate(task.value.id);
  });
}

function toggleDone() {
  void run(async () => {
    if (task.value) await tasks.toggleDone(task.value);
  });
}

function openDetail() {
  void run(() => {
    if (task.value) void tasks.select(task.value.id);
  });
}

function remove() {
  const target = task.value;
  close();
  if (!target) return;
  void (async () => {
    const ok = await ui.askConfirm({
      title: t("common.delete"),
      message: t("task.deleteConfirm", { title: target.title }),
      danger: true,
    });
    if (ok) await tasks.remove(target.id);
  })();
}

function onGlobalDown(event: MouseEvent) {
  if (!state.value) return;
  if (menuRef.value && !menuRef.value.contains(event.target as Node)) close();
}

function onKey(event: KeyboardEvent) {
  if (event.key === "Escape") close();
}

watch(state, (value) => {
  moving.value = false;
  if (value) void place();
});

onMounted(() => {
  window.addEventListener("pointerdown", onGlobalDown, true);
  window.addEventListener("keydown", onKey);
  window.addEventListener("resize", close);
});
onBeforeUnmount(() => {
  window.removeEventListener("pointerdown", onGlobalDown, true);
  window.removeEventListener("keydown", onKey);
  window.removeEventListener("resize", close);
});
</script>

<template>
  <Teleport to="body">
    <div
      v-if="task"
      ref="menuRef"
      class="task-menu"
      :style="{ left: `${pos.left}px`, top: `${pos.top}px` }"
      role="menu"
      @contextmenu.prevent
    >
      <div class="row">
        <span class="row-label">{{ t("task.priority") }}</span>
        <button
          v-for="item in priorities"
          :key="item.value"
          type="button"
          class="flag"
          :class="[item.cls, { active: (task.priority ?? 0) === item.value }]"
          :title="item.label"
          :aria-label="item.label"
          @click="setPriority(item.value)"
        >
          <AppIcon name="flag" :size="14" />
        </button>
      </div>

      <div class="sep" />

      <button type="button" class="item" @click="setDue(0)">
        <AppIcon name="calendar" :size="14" />
        <span>{{ t("common.today") }}</span>
      </button>
      <button type="button" class="item" @click="setDue(1)">
        <AppIcon name="calendar" :size="14" />
        <span>{{ t("common.tomorrow") }}</span>
      </button>
      <button v-if="task.dueDate" type="button" class="item" @click="clearDue()">
        <AppIcon name="x" :size="14" />
        <span>{{ t("task.clearDate") }}</span>
      </button>

      <div class="sep" />

      <button type="button" class="item" @click="moving = !moving">
        <AppIcon name="folder" :size="14" />
        <span>{{ t("task.moveTo") }}</span>
        <AppIcon class="tail" name="chevronRight" :size="13" />
      </button>
      <div v-if="moving" class="submenu">
        <button
          v-for="list in lists.taskLists"
          :key="list.id"
          type="button"
          class="item sub"
          @click="moveTo(list.id)"
        >
          <span class="dot" :style="{ background: list.color || 'var(--text-muted)' }" />
          <span>{{ list.name }}</span>
        </button>
      </div>

      <button type="button" class="item" @click="toggleDone()">
        <AppIcon name="check" :size="14" />
        <span>{{ done ? t("task.markIncomplete") : t("task.complete") }}</span>
      </button>
      <button type="button" class="item" @click="duplicate()">
        <AppIcon name="restore" :size="14" />
        <span>{{ t("task.duplicate") }}</span>
      </button>
      <button type="button" class="item" @click="openDetail()">
        <AppIcon name="board" :size="14" />
        <span>{{ t("task.detail") }}</span>
      </button>

      <div class="sep" />

      <button type="button" class="item danger" @click="remove()">
        <AppIcon name="trash" :size="14" />
        <span>{{ t("common.delete") }}</span>
      </button>
    </div>
  </Teleport>
</template>

<style scoped>
.task-menu {
  position: fixed;
  z-index: 340;
  min-width: 196px;
  max-width: 260px;
  padding: 5px;
  border-radius: 10px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  box-shadow: 0 10px 28px rgba(15, 23, 42, 0.16);
}
.row {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px 6px 4px;
}
.row-label {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
  margin-right: auto;
}
.flag {
  width: 24px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--text-muted);
}
.flag:hover {
  background: var(--bg-hover);
}
.flag.active {
  background: var(--bg-active);
}
.flag.p5.active { color: #e5484d; }
.flag.p3.active { color: #f5a524; }
.flag.p1.active { color: #3b82f6; }
.flag.p0.active { color: var(--text-secondary); }
.sep {
  height: 1px;
  margin: 4px 6px;
  background: var(--border);
}
.item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 6px 8px;
  border-radius: 7px;
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text);
  text-align: left;
}
.item:hover {
  background: var(--bg-hover);
}
.item .tail {
  margin-left: auto;
  color: var(--text-muted);
}
.item.danger {
  color: var(--danger);
}
.item.danger:hover {
  background: color-mix(in srgb, var(--danger) 12%, transparent);
}
.submenu {
  max-height: 190px;
  overflow-y: auto;
  margin: 2px 0 2px 10px;
  padding-left: 6px;
  border-left: 1px solid var(--border);
}
.item.sub {
  font-size: calc(12px * var(--fs-scale, 1));
  padding: 5px 8px;
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
}
</style>
