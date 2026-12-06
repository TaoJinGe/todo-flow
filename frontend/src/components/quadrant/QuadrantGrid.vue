<script setup lang="ts">
// 四象限 2x2 网格：只负责布局与事件转发。
import QuadrantCell from "./QuadrantCell.vue";
import type { QuadrantKey } from "./useQuadrant";
import type { Task } from "../../types";

const props = withDefaults(
  defineProps<{
    groups: Record<QuadrantKey, Task[]>;
    counts: Record<QuadrantKey, number>;
    titles: Record<QuadrantKey, string>;
    draggable?: boolean;
  }>(),
  { draggable: false },
);

const emit = defineEmits<{
  open: [id: string];
  toggle: [task: Task];
  drop: [quadrant: QuadrantKey, id: string];
}>();

const keys: QuadrantKey[] = [1, 2, 3, 4];

function onDrop(quadrant: QuadrantKey, id: string) {
  emit("drop", quadrant, id);
}
</script>

<template>
  <div class="grid">
    <QuadrantCell
      v-for="key in keys"
      :key="key"
      :quadrant="key"
      :title="props.titles[key]"
      :count="props.counts[key]"
      :tasks="props.groups[key]"
      :draggable="props.draggable"
      @open="emit('open', $event)"
      @toggle="emit('toggle', $event)"
      @drop="onDrop"
    />
  </div>
</template>

<style scoped>
.grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: repeat(2, minmax(0, 1fr));
  gap: 12px;
  padding: 12px;
}
@media (max-width: 900px) {
  .grid {
    gap: 8px;
    padding: 8px;
  }
}
</style>