<script setup lang="ts">
/**
 * BaseTrigger (openspec fix-compare-unified, opus M1+S3): the ONE
 * base-picker trigger — `[Base] value ▾` at control height, radius 6,
 * the RunSwitcher trigger's anatomy. Base is PINNED in row 1 of the
 * shell; the popover's content is the mode's own picker (slot):
 * history renders its attempts, matrix the parameter table, defect
 * the occurrence list. One anatomy replaces RunSwitcher-as-base and
 * the defect view's custom <details> menu (S3).
 */
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import TorIcon from '@/components/TorIcon.vue'

defineProps<{
  /** the trigger's value line (the base's short identity) */
  label: string
  /** meta after the label (the run title tail, a date) */
  meta?: string
  /** the trigger's tooltip */
  title?: string
}>()

const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)
const triggerEl = ref<HTMLElement | null>(null)

function toggle() {
  open.value = !open.value
}

function onDocClick(e: MouseEvent) {
  if (!open.value) return
  if (rootEl.value?.contains(e.target as Node)) return
  open.value = false
}

function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  if (!open.value) return
  open.value = false
  void nextTick(() => triggerEl.value?.focus())
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKeydown)
})

defineExpose({ close: () => (open.value = false) })
</script>

<template>
  <div
    ref="rootEl"
    class="bt"
  >
    <button
      ref="triggerEl"
      type="button"
      class="bt-trigger"
      :title="title ?? 'The pinned comparison base — every target in the rail compares against it'"
      :aria-expanded="open"
      aria-haspopup="true"
      data-testid="cmp-base-trigger"
      @click="toggle"
    >
      <span class="bt-label">Base</span>
      <span class="bt-value">{{ label }}</span>
      <span
        v-if="meta"
        class="bt-meta tor-nums"
      >{{ meta }}</span>
      <span class="bt-caret"><TorIcon
        name="chevron-down"
        :size="11"
      /></span>
    </button>
    <div
      v-if="open"
      class="bt-menu"
      data-testid="cmp-base-menu"
      role="dialog"
      aria-label="Pick the comparison base"
    >
      <slot @close="open = false" />
    </div>
  </div>
</template>

<style scoped>
.bt {
  position: relative;
  flex: none;
}
.bt-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 28px;
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
  white-space: nowrap;
}
.bt-trigger:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.bt-trigger:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.bt-label {
  color: var(--color-text-muted);
  font-weight: 600;
  font-size: var(--tor-text-sm);
}
.bt-value {
  color: var(--color-text-primary);
  max-width: 22ch;
  overflow: hidden;
  text-overflow: ellipsis;
}
.bt-meta {
  color: var(--color-text-muted);
}
.bt-caret {
  color: var(--color-text-muted);
  display: inline-flex;
}
.bt-menu {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  z-index: 40;
  min-width: 300px;
  max-width: min(560px, 90vw);
  max-height: 420px;
  overflow-y: auto;
  padding: 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, 8px);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
</style>
