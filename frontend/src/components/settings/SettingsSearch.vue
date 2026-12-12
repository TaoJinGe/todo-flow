<script setup lang="ts">
// 设置搜索：按 settings.labels 过滤并高亮，回车或点击跳转分类。
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import { sectionForKey, type SectionKey } from "./catalog";
import { isDesktop } from "../../platform";
import { useSettingText } from "./useSettingControls";

interface SearchHit {
  key: string;
  label: string;
  section: SectionKey;
}

const emit = defineEmits<{ navigate: [section: SectionKey] }>();

const { t, locale } = useI18n();
const { labels } = useSettingText();

const query = ref("");
const focused = ref(false);
const active = ref(0);

const WEB_HIDDEN_SECTIONS: readonly SectionKey[] = ["launch", "window", "shortcuts", "data", "update"];

const hits = computed<SearchHit[]>(() => {
  void locale.value;
  const keyword = query.value.trim().toLowerCase();
  if (!keyword) return [];
  const result: SearchHit[] = [];
  for (const [key, label] of Object.entries(labels.value)) {
    if (result.length >= 14) break;
    const text = String(label ?? "");
    if (!text.toLowerCase().includes(keyword) && !key.toLowerCase().includes(keyword)) continue;
    const target = sectionForKey(key);
    if (!target) continue;
    if (!isDesktop && WEB_HIDDEN_SECTIONS.includes(target)) continue;
    result.push({ key, label: text, section: target });
  }
  return result;
});

watch(hits, () => {
  active.value = 0;
});

function segments(text: string): Array<{ text: string; hit: boolean }> {
  const keyword = query.value.trim();
  const index = keyword ? text.toLowerCase().indexOf(keyword.toLowerCase()) : -1;
  if (index < 0 || !keyword) return [{ text, hit: false }];
  const parts: Array<{ text: string; hit: boolean }> = [];
  if (index > 0) parts.push({ text: text.slice(0, index), hit: false });
  parts.push({ text: text.slice(index, index + keyword.length), hit: true });
  const rest = text.slice(index + keyword.length);
  if (rest) parts.push({ text: rest, hit: false });
  return parts;
}

function moveActive(step: number) {
  if (!hits.value.length) return;
  active.value = (active.value + step + hits.value.length) % hits.value.length;
}

function choose(section: SectionKey) {
  query.value = "";
  focused.value = false;
  emit("navigate", section);
}

function submit() {
  const hit = hits.value[active.value] ?? hits.value[0];
  if (hit) choose(hit.section);
}

function clear() {
  query.value = "";
  focused.value = false;
}

function onFocusOut(event: FocusEvent) {
  const next = event.relatedTarget as Node | null;
  const container = event.currentTarget as HTMLElement;
  if (next && container.contains(next)) return;
  focused.value = false;
}
</script>

<template>
  <div class="search-wrap" @focusout="onFocusOut">
    <div class="search" :class="{ focused }">
      <AppIcon name="search" :size="15" />
      <input
        v-model="query"
        type="search"
        :placeholder="t('settings.searchPlaceholder')"
        spellcheck="false"
        @focus="focused = true"
        @keydown.down.prevent="moveActive(1)"
        @keydown.up.prevent="moveActive(-1)"
        @keydown.enter.prevent="submit"
        @keydown.esc="clear"
      />
      <kbd>↵</kbd>
    </div>
    <div v-if="query && focused" class="results" @mousedown.prevent>
      <p v-if="!hits.length" class="no-results">{{ t("settings.noResults") }}</p>
      <button
        v-for="(hit, index) in hits"
        :key="hit.key"
        type="button"
        class="result"
        :class="{ active: index === active }"
        @click="choose(hit.section)"
        @mouseenter="active = index"
      >
        <span class="result-label">
          <template v-for="(part, partIndex) in segments(hit.label)" :key="partIndex">
            <mark v-if="part.hit">{{ part.text }}</mark>
            <template v-else>{{ part.text }}</template>
          </template>
        </span>
        <span class="result-section">{{ t(`settings.sections.${hit.section}.title`) }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.search-wrap {
  position: relative;
  max-width: 420px;
}
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 32px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg);
  color: var(--text-muted);
}
.search.focused {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent);
}
.search input {
  flex: 1;
  border: none;
  background: transparent;
  padding: 0;
  height: 28px;
  font-size: calc(13px * var(--fs-scale, 1));
}
.search input:focus {
  box-shadow: none;
}
.search kbd {
  font-size: calc(10px * var(--fs-scale, 1));
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 0 4px;
  color: var(--text-muted);
}
.results {
  position: absolute;
  top: 38px;
  left: 0;
  width: min(460px, 100%);
  max-height: 320px;
  overflow: auto;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: var(--shadow-md);
  padding: 4px;
  z-index: 20;
}
.no-results {
  margin: 0;
  padding: 12px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
}
.result {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 6px 8px;
  border-radius: 6px;
  text-align: left;
  color: var(--text-secondary);
}
.result.active {
  background: var(--bg-active);
  color: var(--text);
}
.result-label {
  flex: 1;
  font-size: calc(13px * var(--fs-scale, 1));
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.result-label mark {
  background: color-mix(in srgb, var(--accent) 28%, transparent);
  color: inherit;
  border-radius: 3px;
  padding: 0 1px;
}
.result-section {
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  flex: none;
}
</style>