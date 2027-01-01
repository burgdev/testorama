<script setup lang="ts">
/**
 * BaseTrigger (openspec fix-compare-unified, opus M1+S3): the ONE
 * base-picker trigger — `[Base] value ▾` at control height, radius 6,
 * the RunSwitcher trigger's anatomy. Base is PINNED in row 1 of the
 * shell; the popover's content is the mode's own picker (slot):
 * history renders its attempts, matrix the parameter table, defect
 * the occurrence list. One anatomy replaces RunSwitcher-as-base and
 * the defect view's custom <details> menu (S3).
 *
 * THE MENU ON THE SCREEN, AT ITS MARK (openspec fix-touch-rest, R4, R5):
 * the card shifts itself into the viewport, and on opening the list scrolls
 * to the current base.
 */
import { ref, watch } from 'vue'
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

/** the current base as the mode's picker marks it: the run's own entry
 *  (History, Defect), the base's row of the parameter table (Matrix) */
const MARK = '[aria-current="true"], [data-testid="pvt-base-mark"]'

const menuEl = ref<HTMLElement | null>(null)

const scrolls = (el: HTMLElement): boolean =>
  el.scrollHeight > el.clientHeight && /auto|scroll/.test(getComputedStyle(el).overflowY)

/** brings the mark into view by scrolling the nearest box of the menu that
 *  scrolls, and that box alone: `scrollIntoView` would move the page too.
 *  A mark already in view does not move */
function showMark(menu: HTMLElement): void {
  const found = menu.querySelector<HTMLElement>(MARK)
  if (!found) return
  const mark = found.closest('tr') ?? found
  let box = mark.parentElement!
  while (box !== menu && !scrolls(box)) box = box.parentElement!
  const m = mark.getBoundingClientRect()
  const b = box.getBoundingClientRect()
  if (m.top >= b.top && m.bottom <= b.bottom) return
  // the card may still be scaling in (tor-pop): the rects are scaled, scrollTop is not
  const k = box.offsetHeight && b.height ? box.offsetHeight / b.height : 1
  box.scrollTop += (m.top - b.top - (b.height - m.height) / 2) * k
}

// the menu is mounted by the opening alone, so rows that arrive while it is
// open move nothing
watch(menuEl, (menu) => {
  if (menu) showMark(menu)
}, { flush: 'post' })
</script>

<template>
  <div class="bt">
    <TorPopover
      v-model:open="open"
      kind="dialog"
      label="Pick the comparison base"
      placement="bottom-end"
      :width="460"
      shift-into-view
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
        ref="menuEl"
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
/* FROM 1024 UP the head's verbs stay on one line (openspec fix-touch-rest,
 * R8): where the line is short the date gives way, never the word "Base"
 * nor the run's id */
@media (min-width: 1024px) {
  .bt {
    flex: 0 1 auto;
    min-width: 0;
  }
  .bt-trigger {
    max-width: 100%;
  }
  .bt-label,
  .bt-value,
  .bt-caret {
    flex: none;
  }
  .bt-meta {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    /* the clip box 1px wider than the words, the layout unmoved: it cut the
     * first glyph's anti-aliased edge */
    padding-inline: 1px;
    margin-inline: -1px;
  }
}
/* the menu CONTENT (S6: TorPopover owns surface/positioning); wide
 * enough for the mode pickers' two-line rows */
.bt-menu {
  max-height: 420px;
  overflow-y: auto;
  margin: calc(var(--tor-space-2) * -1); /* eat the panel's padding */
}
</style>
