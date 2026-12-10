<script setup lang="ts">
// 统一图标组件：只负责按名称渲染 SVG，不承载业务逻辑。
const props = withDefaults(defineProps<{ name: string; size?: number }>(), { size: 18 });

const paths: Record<string, string> = {
  plus: "M12 5v14M5 12h14",
  minus: "M5 12h14",
  search: "M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16Zm10 2-4.35-4.35",
  settings:
    "M12 15.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Zm8.4-2.1.9.7-2 3.4-1.1-.4a7.9 7.9 0 0 1-1.7 1l-.2 1.2h-4l-.2-1.2a7.9 7.9 0 0 1-1.7-1l-1.1.4-2-3.4.9-.7a8 8 0 0 1 0-2l-.9-.7 2-3.4 1.1.4a7.9 7.9 0 0 1 1.7-1l.2-1.2h4l.2 1.2a7.9 7.9 0 0 1 1.7 1l1.1-.4 2 3.4-.9.7a8 8 0 0 1 0 2Z",
  calendar: "M4 6h16v14H4V6Zm4-3v5m8-5v5M4 11h16",
  inbox: "M4 13h4l2 3h4l2-3h4M4 13 6 5h12l2 8v6H4v-6Z",
  today: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Zm0-13v5l3 2",
  sun: "M12 4V2m0 20v-2m8-8h2M2 12h2m13.7-5.7 1.4-1.4M4.9 19.1l1.4-1.4m11.4 1.4 1.4 1.4M4.9 4.9l1.4 1.4M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0Z",
  moon: "M20 14.5A8.5 8.5 0 0 1 9.5 4 8.5 8.5 0 1 0 20 14.5Z",
  monitor: "M4 5h16v11H4V5Zm4 15h8m-4-4v4",
  check: "m5 13 4 4 10-11",
  chevronDown: "m6 9 6 6 6-6",
  chevronRight: "m9 6 6 6-6 6",
  chevronLeft: "m15 6-6 6 6 6",
  x: "M6 6l12 12M18 6 6 18",
  square: "M5 5h14v14H5V5Z",
  restore: "M8 8h11v11H8V8Zm-3 8V5h11",
  more: "M5 12h.01M12 12h.01M19 12h.01",
  flag: "M5 21V4h9l-1 4h6l-2 5 2 5h-6l-1-3H5",
  tag: "M20 12 12 20 3 11V4h7l10 8Z",
  bell: "M6 8a6 6 0 1 1 12 0c0 5 2 6 2 6H4s2-1 2-6Zm4 10a2 2 0 0 0 4 0",
  repeat: "M4 10V8a4 4 0 0 1 4-4h9m0 0-3-3m3 3-3 3M20 14v2a4 4 0 0 1-4 4H7m0 0 3 3m-3-3 3-3",
  paperclip: "M9 12 15 6a3 3 0 1 1 4 4l-7 7a5 5 0 1 1-7-7l7-7",
  focus: "M12 3v3m0 12v3M3 12h3m12 0h3M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8Z",
  // 习惯：圆圈打勾（与「统计」的柱状图区分开）
  habit: "M12 21a9 9 0 1 1 0-18 9 9 0 0 1 0 18Zm-4.2-9.4 2.7 2.7 5.5-5.6",
  chart: "M4 20V10m5 10V4m5 16v-7m5 7V7",
  list: "M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01",
  board: "M3 5h5v14H3V5Zm6.5 0h5v9h-5V5Zm6.5 0h5v12h-5V5Z",
  trash: "M4 7h16M9 7V4h6v3m-8 0 1 13h8l1-13",
  folder: "M3 6h6l2 2h10v11H3V6Z",
  edit: "m4 20 4-1 11-11-3-3L5 16l-1 4Zm10-14 3 3",
  clock: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Zm0-13v5l3 2",
  download: "M12 3v12m0 0 4-4m-4 4-4-4M4 19h16",
  upload: "M12 15V3m0 0L8 7m4-4 4 4M4 19h16",
  refresh: "M20 7v5h-5M4 17v-5h5m-4.5-3A8 8 0 0 1 19 8m1 8a8 8 0 0 1-14.5 3",
  external: "M14 4h6v6m0-6-9 9M19 14v6H4V5h6",
  drag: "M9 5h.01M9 12h.01M9 19h.01M15 5h.01M15 12h.01M15 19h.01",
  star: "m12 3 2.7 5.6 6.3.9-4.5 4.4 1 6.1L12 17l-5.5 3 1-6.1L3 9.5l6.3-.9L12 3Z",
  filter: "M3 5h18l-7 8v6l-4 2v-8L3 5Z",
  sort: "M4 6h10M4 12h7M4 18h4m8-12h4m-2-2v12m0 0 2-2m-2 2-2-2",
  light: "M9 18h6m-5 3h4M12 3a6 6 0 0 0-3 11v1h6v-1a6 6 0 0 0-3-11Z",
  coffee: "M4 8h12v7a5 5 0 0 1-5 5H9a5 5 0 0 1-5-5V8Zm12 1h2a2 2 0 0 1 0 4h-2",
  play: "m8 5 11 7-11 7V5Z",
  pause: "M8 5h3v14H8V5Zm5 0h3v14h-3V5Z",
  stop: "M6 6h12v12H6V6Z",
  reset: "M4 12a8 8 0 1 0 2.3-5.6M4 4v4h4",
  arrowRight: "M5 12h14m0 0-6-6m6 6-6 6",
  arrowLeft: "M19 12H5m0 0 6-6m-6 6 6 6",
  link: "M10 14a5 5 0 0 0 7 0l2-2a5 5 0 0 0-7-7l-1 1m-2 8a5 5 0 0 1-7 0l-2-2a5 5 0 0 1 7-7l1 1",
  pin: "M12 17v5m-6-9h12l-2-3V4H8v6l-2 3Z",
  chartPie: "M12 3v9h9a9 9 0 1 1-9-9Z",
  folderPlus: "M3 6h6l2 2h10v11H3V6Zm10 9v-4m-2 2h4",
  grid: "M4 4h7v7H4V4Zm9 0h7v7h-7V4ZM4 13h7v7H4v-7Zm9 0h7v7h-7v-7Z",
  attachment: "M21 11.5 12.5 20a5 5 0 0 1-7-7L14 4.5a3.5 3.5 0 0 1 5 5L10.5 18a2 2 0 0 1-3-3L15 7.5",
  info: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Zm0-13v.01M12 11v6",
  alert: "M12 3 2 21h20L12 3Zm0 6v6m0 3v.01",
};

const d = paths[props.name] ?? paths.info;
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.7"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path :d="d" />
  </svg>
</template>
<style scoped>
/* 图标作为 flex 子项时禁止被压缩：否则会出现宽度塌陷（曾导致勾选框与箭头几乎不可见）。 */
svg {
  flex: none;
}
</style>
