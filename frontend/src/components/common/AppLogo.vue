<script setup lang="ts">
// 品牌标志：直接引用 frontend/src/assets/logo.svg —— 界面 logo、托盘图标、任务栏图标
// 三者同源（托盘/任务栏的 ico 由 build/appicon.png 生成，appicon.png 就是这张 svg 的位图版本）。
import logoUrl from "../../assets/logo.svg";

const props = withDefaults(defineProps<{ size?: number; title?: string }>(), {
  size: 28,
  title: "Todo Flow",
});
</script>

<template>
  <img :src="logoUrl" :width="props.size" :height="props.size" :alt="props.title" class="app-logo" />
</template>

<style scoped>
.app-logo {
  display: block;
  flex: none;
  user-select: none;
  -webkit-user-drag: none;
}
</style>
