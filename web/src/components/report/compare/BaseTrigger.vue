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
import { ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

defineProps<{
  /** the trigger's value line (the base's short identity) */
  label: string
  /** meta after the label (the run title tail, a date) */
  meta?: string
  /** the trigger's tooltip */
  title?: string
}>()

// S6: TorPopover owns open/close/outside/Esc/focus (L4/L15/L17)
const open = ref(false)

defineExpose({ close: () => (open.value = false) })
</script>

<template>
  <div class="bt">
    <TorPopover
      v-model:open="open"
      kind="dialog"
      label="Pick the comparison base"
      placement="bottom-end"
      :width="460"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          type="button"
          class="bt-trigger tor-hit"
          :title="title ?? 'The pinned comparison base — every target in the rail compares against it'"
          data-testid="cmp-base-trigger"
        >
          <span class="bt-label">Base</span>
          <span class="bt-value">{{ label }}</span>
          <span
            v-if="meta"
            class="bt-meta tor-nums"
          >{{ meta }}</span>
          <span class="bt-caret"><TorIcon
            name="chevron-down"
            :size="12"
          /></span>
        </button>
      </template>
      <div
        class="bt-menu"
        data-testid="cmp-base-menu"
      >
        <slot @close="open = false" />
      </div>
    </TorPopover>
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
/* S-C3 #4 (audit cluster 2, R0-a): the label sits ON the trigger's
 * control fill — muted is licensed only on the surface ramp (L21);
 * the label steps to secondary 500, the meta to secondary 400 (the
 * weight carries the step); the caret is an ICON — the 3:1 non-text
 * law, muted holds 3.99/4.80 on the fill */
.bt-label {
  color: var(--color-text-secondary);
  font-weight: 500;
  font-size: var(--tor-text-sm);
}
.bt-value {
  color: var(--color-text-primary);
  max-width: 22ch;
  overflow: hidden;
  text-overflow: ellipsis;
}
.bt-meta {
  color: var(--color-text-secondary);
  font-weight: 400;
}
.bt-caret {
  color: var(--color-text-muted);
  display: inline-flex;
}
/* the menu CONTENT (S6: TorPopover owns surface/positioning); wide
 * enough for the mode pickers' two-line rows */
.bt-menu {
  max-height: 420px;
  overflow-y: auto;
  margin: calc(var(--tor-space-2) * -1); /* eat the panel's padding */
}
</style>
