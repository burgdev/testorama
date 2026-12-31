<script setup lang="ts">
/**
 * BoardBareHeader (add-dashboard-refactoring §5.1, slice D; zen per
 * improve-dashboards-2 R1.3/R1.4/R1.5): the slim 40px header of the
 * fullscreen board (`?zen=1`): the board name (WHERE THE STRIP DOES
 * NOT — under zen the tab strip names the active board, the bar's name
 * yields; on a TV wall, no strip, the bar names it: `show-name`), the
 * active filter summary as READ-ONLY chips (management sees what they
 * are looking at — the interactive filter bar stays on the normal
 * view), the "updated HH:MM" stamp with a live dot when auto-refresh
 * is on, and on the right browser fullscreen. NO EXIT: the shell's
 * "Exit zen" pill is zen's one exit (§7.6); the bar's end reserves the
 * pill's corner above 640 (R1.4, the zenPillReserve read).
 *
 * TV mode (`&tv=1`): the header overlays the board (fixed, full width)
 * and AUTO-HIDES after 3s of no pointer movement — any pointermove
 * brings it back. The hide/show transition is transform+opacity only
 * through the motion tokens (0ms under prefers-reduced-motion), and
 * :focus-within always keeps it on screen (keyboard users tabbing to
 * Exit must never lose the header). No modals, no layout shift: the
 * board underneath never reflows.
 */
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useBoardRefreshState } from './boardRefresh'
import { useZenPillReserve } from './zenPillReserve'
import type { DashboardDoc } from '@/api/types'
import type { FilterSelection } from '@/lib/dashboardFilters'
import { fromRsqlChains, isChip, tokenToRsql } from '@/lib/rsql'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = withDefaults(
  defineProps<{
    name: string
    doc: DashboardDoc
    selection: FilterSelection
    /** the board row's updatedAt (the stamp's fallback before the first
     *  completed data load) */
    updatedAt: number
    /** the live dot: auto-refresh (timer or run-finish) is active */
    live: boolean
    /** TV mode: fixed overlay + the 3s auto-hide */
    tv: boolean
    /** the strip names the active board when it shows one (zen, not
     *  TV, at every tier): the bar's name yields (R1.5, the name once) */
    showName?: boolean
  }>(),
  { showName: true },
)

/** the pill's corner (R1.4): the bar's end reserves the pill's box
 *  plus its right inset, above 640; 0 with no pill */
const pillReserve = useZenPillReserve()

const { lastRefreshAt } = useBoardRefreshState()

// ── the read-only filter summary (§5.1) ────────────────────────────────

interface SummaryChip { text: string; pinned?: boolean }
const chips = computed<SummaryChip[]>(() => {
  const out: SummaryChip[] = []
  const pinned = (props.doc.filters?.pinned ?? '').trim()
  if (pinned) {
    // the same chip rendering as the filter bar, minus every control
    for (const chain of fromRsqlChains(pinned)) {
      for (const t of chain) {
        if (isChip(t)) out.push({ text: `${t.key} ${t.op === '==' ? '=' : t.op} ${t.value}`, pinned: true })
        else out.push({ text: tokenToRsql(t), pinned: true })
      }
    }
  }
  for (const v of props.doc.filters?.vars ?? []) {
    const values = props.selection.vars[v.key] ?? []
    if (values.length) out.push({ text: `${v.label || v.key}: ${values.join(', ')}` })
  }
  if (props.selection.adhoc) out.push({ text: props.selection.adhoc })
  if (props.selection.from || props.selection.to) {
    const fmt = (ms: number) => new Date(ms).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
    const f = props.selection.from
    const t = props.selection.to
    if (f && t) out.push({ text: `${fmt(f)} to ${fmt(t)}` })
    else if (f) out.push({ text: `since ${fmt(f)}` })
    else out.push({ text: `until ${fmt(t ?? Date.now())}` })
  }
  return out
})

// ── the updated stamp + live dot ───────────────────────────────────────

const stamp = computed(() => {
  const at = lastRefreshAt.value || props.updatedAt
  if (!at) return ''
  const d = new Date(at)
  const sameDay = new Date().toDateString() === d.toDateString()
  // same-day: the wall clock (design's "last updated 12:04"); older: the day
  return sameDay
    ? `Updated ${d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })}`
    : `Updated ${d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })}`
})

// ── browser fullscreen (the ⛶ button) ─────────────────────────────────

const isFs = ref(false)
function syncFs() {
  isFs.value = typeof document !== 'undefined' && !!document.fullscreenElement
}
function toggleFullscreen() {
  const el = document.documentElement
  if (document.fullscreenElement) void document.exitFullscreen?.()
  else void el.requestFullscreen?.()
}
onMounted(() => document.addEventListener('fullscreenchange', syncFs))
onBeforeUnmount(() => document.removeEventListener('fullscreenchange', syncFs))

// ── the TV auto-hide: 3s of no pointer movement (§5.1) ─────────────────

const AUTO_HIDE_MS = 3000
const hidden = ref(false)
let hideTimer: ReturnType<typeof setTimeout> | null = null

function poke() {
  hidden.value = false
  if (hideTimer) clearTimeout(hideTimer)
  hideTimer = setTimeout(() => {
    hidden.value = true
  }, AUTO_HIDE_MS)
}

onMounted(() => {
  if (!props.tv) return
  window.addEventListener('pointermove', poke)
  poke()
})
onBeforeUnmount(() => {
  window.removeEventListener('pointermove', poke)
  if (hideTimer) clearTimeout(hideTimer)
})

defineExpose({ chips, stamp, hidden, isFs, toggleFullscreen, poke })
</script>

<template>
  <header
    class="bare-head"
    :class="{ tv: props.tv, hidden: props.tv && hidden }"
    data-testid="board-bare-header"
  >
    <span
      v-if="props.showName"
      class="bname"
    >{{ props.name }}</span>
    <span
      v-else
      class="bname-gap"
      aria-hidden="true"
    />

    <!-- the filter summary: READ-ONLY chips (no controls in the dark) -->
    <span
      v-for="(c, i) in chips"
      :key="`bc${i}`"
      class="bchip"
      :class="{ pinned: c.pinned }"
      :title="c.pinned ? 'Fixed by the dashboard author' : undefined"
    >
      <TorIcon
        v-if="c.pinned"
        name="lock"
        :size="12"
      />
      <span class="tor-mono">{{ c.text }}</span>
    </span>

    <span class="spacer" />

    <!-- the updated stamp + the live dot (auto-refresh on) -->
    <span
      v-if="stamp"
      class="bstamp"
      data-testid="board-updated-stamp"
    >
      <span
        v-if="props.live"
        class="ldot"
        aria-hidden="true"
      />
      {{ stamp }}
    </span>

    <!-- right cluster: browser fullscreen (the bar renders NO Exit:
         the shell's pill is zen's one exit, R1.3); the pill's corner
         stays free above 640 (R1.4: the trailing reserve) -->
    <button
      class="bbtn icon tor-hit"
      type="button"
      data-testid="board-bare-fullscreen"
      :aria-label="isFs ? 'Exit browser fullscreen' : 'Enter browser fullscreen'"
      :title="isFs ? 'Exit browser fullscreen' : 'Enter browser fullscreen'"
      :aria-pressed="isFs"
      @click="toggleFullscreen"
    >
      <TorIcon
        :name="isFs ? 'exit-fullscreen' : 'fullscreen'"
        :size="14"
      />
    </button>
    <span
      class="pill-reserve"
      :style="{ minWidth: `${pillReserve}px` }"
      aria-hidden="true"
    />
  </header>
</template>

<style scoped>
.bare-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 40px;
  flex: none;
  padding: 0 var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
  min-width: 0;
}
/* TV mode: the header OVERLAYS the board (fixed, full width) so the
 * auto-hide never reflows the board underneath */
.bare-head.tv {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 40;
}
/* the auto-hide: transform+opacity only (the motion law), 0ms under
 * prefers-reduced-motion through the token; :focus-within keeps the
 * header reachable for keyboard users no matter the idle timer.
 * pointer-events:none is the belt under the suspenders (review
 * fix-first 4): the fixed overlay must never eat clicks at the top
 * edge while hidden or mid-transition */
.bare-head.tv {
  transition: transform var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out);
}
.bare-head.tv.hidden:not(:focus-within) {
  transform: translateY(-100%);
  opacity: 0;
  pointer-events: none;
}
.bname {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 240px;
  flex: none;
}
.bchip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 22px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  max-width: 220px;
}
.bchip .tor-mono {
  overflow: hidden;
  text-overflow: ellipsis;
}
.bchip.pinned {
  color: var(--color-text-secondary);
  border-style: dashed;
}
.spacer {
  flex: 1;
}
.bstamp {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
  flex: none;
}
/* the live dot: the intent color (live is a state, not a status hue);
 * a soft opacity pulse — purposeful motion ("this board is live"),
 * transform-free and dropped under reduced motion */
/* the live dot's pulse (S6b, §6.2 ambient): the ONE shimmer carrier
 * from base.css — an opacity oscillation over the ambient cycle, off
 * under reduced motion by the carrier's own rule (no local keyframes,
 * L10/L12; the depth 0.35→0.55 is the shared preset's) */
.ldot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--color-intent-primary-bg);
  animation: tor-shimmer var(--tor-motion-ambient) ease-in-out infinite;
}
.bbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  flex: none;
  transition: background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.bname-gap {
  /* the name's slot when the strip names the board (R1.5): the row
     keeps its height, the name yields */
  flex: 0 1 0px;
}
.pill-reserve {
  flex: none;
  display: inline-block;
  width: 0;
}
.bbtn:hover,
.bbtn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.bbtn.icon {
  width: 26px;
  padding: 0;
}
/* under a finger (openspec fix-touch-floors-rest): 44 wide by its box; the
 * height is the band's (tor-hit) */
@media (pointer: coarse) {
  .bbtn.icon {
    min-width: 44px;
  }
}
</style>
