<script setup lang="ts">
// 看板列的右键/⋯ 菜单：Teleport 到 body，fixed 定位并按视口夹取，避免被滚动容器裁掉
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";

const props = defineProps<{
  x: number;
  y: number;
  listMode: boolean;
  isInbox: boolean;
}>();
const emit = defineEmits<{
  edit: [];
  clear: [];
  hide: [];
  remove: [];
  close: [];
}>();

const { t } = useI18n();
const box = ref<HTMLElement | null>(null);
const size = ref({ w: 148, h: 132 });

const style = computed(() => {
  const margin = 8;
  const maxX = window.innerWidth - size.value.w - margin;
  const maxY = window.innerHeight - size.value.h - margin;
  return {
    left: `${Math.min(Math.max(props.x, margin), Math.max(maxX, margin))}px`,
    top: `${Math.min(Math.max(props.y, margin), Math.max(maxY, margin))}px`,
  };
});

function onDocPointerDown(event: PointerEvent) {
  if (box.value && !box.value.contains(event.target as Node)) emit("close");
}

function onKey(event: KeyboardEvent) {
  if (event.key === "Escape") emit("close");
}

onMounted(() => {
  if (box.value) size.value = { w: box.value.offsetWidth, h: box.value.offsetHeight };
  document.addEventListener("pointerdown", onDocPointerDown, true);
  document.addEventListener("keydown", onKey);
});

onBeforeUnmount(() => {
  document.removeEventListener("pointerdown", onDocPointerDown, true);
  document.removeEventListener("keydown", onKey);
});

// 先派发动作、再关闭：父级就是靠动作事件去读当前菜单 key 的，
// 提前 close 会让它读到空 key 而"点了没反应"。
function run(action: "edit" | "clear" | "hide" | "remove") {
  if (action === "edit") emit("edit");
  else if (action === "clear") emit("clear");
  else if (action === "hide") emit("hide");
  else emit("remove");
  emit("close");
}
</script>

<template>
  <Teleport to="body">
    <div ref="box" class="col-menu" :style="style" @contextmenu.prevent>
      <button type="button" @click="run('edit')">{{ t("common.edit") }}</button>
      <template v-if="listMode">
        <button type="button" @click="run('clear')">{{ t("board.clearList") }}</button>
        <button type="button" @click="run('hide')">{{ t("board.hideList") }}</button>
      </template>
      <button type="button" class="danger" @click="run('remove')">
        {{ listMode ? (isInbox ? t("board.deleteList") : t("board.deleteList")) : t("common.delete") }}
      </button>
    </div>
  </Teleport>
</template>

<style scoped>
.col-menu {
  position: fixed;
  z-index: 1200;
  min-width: 148px;
  padding: 4px;
  border-radius: 8px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  box-shadow: 0 10px 28px rgba(0, 0, 0, 0.16);
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.col-menu button {
  display: block;
  width: 100%;
  text-align: left;
  padding: 7px 10px;
  border-radius: 6px;
  font-size: calc(13px * var(--fs-scale, 1));
  color: var(--text-secondary);
  background: transparent;
}
.col-menu button:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.col-menu button.danger {
  color: var(--danger);
}
</style>
