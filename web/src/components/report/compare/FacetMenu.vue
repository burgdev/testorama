<script setup lang="ts">
/**
 * FacetMenu (openspec fix-compare-unified, opus S1): the per-mode
 * facet dropdown — a `[label ▾ n]` trigger chip after the filter
 * text, its values a checkbox list with per-value counts (value
 * multi-select). A pressed facet shows its selection count in the
 * trigger. Zero-count values disable (the CompareFilterBar chip law).
 *
 * Used by: history's branch/env run-property facets, matrix's
 * per-varying-param facets.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{
  label: string
  values: { value: string; count: number }[]
  chosen: Set<string>
}>()

const emit = defineEmits<{
  toggle: [value: string]
  clear: []
}>()

const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)
const triggerEl = ref<HTMLElement | null>(null)

const chosenCount = computed(() => props.chosen.size)

function toggleOpen() {
  open.value = !open.value
  if (open.value) void nextTick(() => rootEl.value?.querySelector<HTMLInputElement>('input')?.focus())
}

function onDocClick(e: MouseEvent) {
  if (!open.value) return
  if (rootEl.value?.contains(e.target as Node)) return
  open.value = false
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && open.value) {
    open.value = false
    void nextTick(() => triggerEl.value?.focus())
  }
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKey)
})
</script>

<template>
  <div
    ref="rootEl"
    class="fm"
  >
    <button
      ref="triggerEl"
      type="button"
      class="fm-trigger"
      :class="{ on: chosenCount > 0 }"
      :aria-expanded="open"
      aria-haspopup="true"
      :title="`Filter by ${label}`"
      :data-testid="`cmp-facet-${label}`"
      @click="toggleOpen"
    >
      <span class="fm-label">{{ label }}</span>
      <span
        v-if="chosenCount"
        class="fm-count tor-nums"
      >{{ chosenCount }}</span>
      <span class="fm-caret"><TorIcon
        name="chevron-down"
        :size="10"
      /></span>
    </button>
    <div
      v-if="open"
      class="fm-menu"
      role="group"
      :aria-label="`Filter by ${label}`"
    >
      <label
        v-for="v in values"
        :key="v.value"
        class="fm-opt"
        :data-testid="`cmp-facet-${label}-${v.value}`"
      >
        <input
          type="checkbox"
          class="fm-check"
          :checked="chosen.has(v.value)"
          :disabled="v.count === 0 && !chosen.has(v.value)"
          @change="emit('toggle', v.value)"
        >
        <span class="fm-val tor-mono">{{ v.value || '∅' }}</span>
        <span class="fm-n tor-nums">{{ v.count }}</span>
      </label>
      <button
        v-if="chosenCount"
        type="button"
        class="fm-clear"
        data-testid="cmp-facet-clear"
        @click="emit('clear')"
      >
        Clear
      </button>
    </div>
  </div>
</template>

<style scoped>
.fm {
  position: relative;
  flex: none;
}
.fm-trigger {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 24px;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
}
.fm-trigger:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.fm-trigger:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.fm-trigger.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.fm-caret {
  display: inline-flex;
  color: var(--color-text-muted);
}
.fm-menu {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 40;
  min-width: 200px;
  max-width: 320px;
  max-height: 280px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, 8px);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.fm-opt {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 3px 6px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  cursor: pointer;
}
.fm-opt:hover {
  background: var(--color-control-bg-hover);
}
.fm-opt:has(.fm-check:focus-visible) {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.fm-check:disabled {
  cursor: default;
}
.fm-opt:has(.fm-check:disabled) {
  color: var(--color-text-muted);
}
.fm-val {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.fm-n {
  margin-left: auto;
  color: var(--color-text-muted);
}
.fm-clear {
  border: 0;
  background: none;
  margin-top: 2px;
  padding: 2px 6px;
  align-self: flex-start;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.fm-clear:hover {
  text-decoration: underline;
}
.fm-clear:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>
