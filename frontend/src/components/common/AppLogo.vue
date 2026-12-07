<script setup lang="ts">
// 品牌标志：与 frontend/src/assets/logo.svg、托盘/任务栏图标同源。
// 内联 SVG 以便任意尺寸清晰渲染；渐变 id 用 useId 保证多实例唯一。
import { useId } from "vue";

const props = withDefaults(defineProps<{ size?: number; title?: string }>(), {
  size: 28,
  title: "Todo Flow",
});

const uid = useId().replace(/[^a-zA-Z0-9]/g, "");
const blueId = `tfBlue-${uid}`;
const glossId = `tfGloss-${uid}`;
</script>

<template>
  <svg
    :width="props.size"
    :height="props.size"
    viewBox="0 0 1024 1024"
    role="img"
    :aria-label="props.title"
    class="app-logo"
  >
    <defs>
      <linearGradient :id="blueId" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" stop-color="#5A97FF" />
        <stop offset="0.55" stop-color="#2F6BFF" />
        <stop offset="1" stop-color="#1B45C9" />
      </linearGradient>
      <linearGradient :id="glossId" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stop-color="#FFFFFF" stop-opacity="0.24" />
        <stop offset="0.6" stop-color="#FFFFFF" stop-opacity="0" />
      </linearGradient>
    </defs>
    <rect x="48" y="48" width="928" height="928" rx="228" :fill="`url(#${blueId})`" />
    <rect x="48" y="48" width="928" height="928" rx="228" :fill="`url(#${glossId})`" />
    <path
      d="M 262 792 C 430 848 612 812 754 688"
      fill="none"
      stroke="#FFFFFF"
      stroke-opacity="0.3"
      stroke-width="46"
      stroke-linecap="round"
    />
    <path
      d="M 306 510 L 452 656 C 466 670 488 670 502 656 L 742 386"
      fill="none"
      stroke="#FFFFFF"
      stroke-width="116"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
  </svg>
</template>

<style scoped>
.app-logo {
  display: block;
  flex: none;
}
</style>