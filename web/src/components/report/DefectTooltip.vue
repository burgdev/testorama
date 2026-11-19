<script lang="ts">
/** ONE tooltip popover at a time (MODULE state — a plain <script>
 * block shares it across every DefectTooltip instance; script-setup
 * top-level lets would be per-instance and the handoff would never
 * fire) */
let closeOpenTooltip: (() => void) | null = null
</script>

<script setup lang="ts">
/**
 * DefectTooltip (fix-defect-surfaces-2, the owner 2026-11-19: "on
 * click show defect tooltip (create a defect tooltip component)"):
 * the ONE defect badge + popover pair every history-bearing surface
 * reuses. The badge is the ULID display law's defect form (AGENTS.md
 * rule 9): the bug glyph + DFC-<last 7>, the FULL id riding the title
 * attribute. The click opens the popover, which lazily fetches the
 * defect by id (one fetch per open, seq-guarded) and carries the
 * glyph, the title, the state pill's word, the occurrence count and
 * the deep link — the wire pair {id, state} alone answers none of
 * those, and the badge surface must never fan out fetches per row.
 *
 * Interaction correctness: the badge is a real button (aria-expanded,
 * aria-haspopup); the popover is role=dialog with an aria-label, Esc
 * closes and returns focus to the badge, click-outside closes, one
 * popover at a time (the module-level close handoff). Position:
 * viewport-clamped fixed under the badge (Teleport to body — never
 * trapped in the history list's overflow). Reduced motion: the fade
 * collapses to instant.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { Defect } from '@/api/types'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import { shortDefectId } from '@/lib/defectIdentity'
import { useSpaceNav } from '@/lib/spaceNav'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{
  project: string
  /** the defect's full id (dfc_…); the badge shows DFC- + last 7 */
  id: string
  /** the defect's CURRENT wire state (rides the badge until the fetch lands) */
  state: string
}>()

const { projectParams } = useSpaceNav()
const route = useRoute()

const open = ref(false)
const badgeEl = ref<HTMLButtonElement | null>(null)
const popEl = ref<HTMLDivElement | null>(null)
/** the popover's viewport-fixed position (measured from the badge) */
const popStyle = ref<{ left: string; top: string } | null>(null)

// ── the lazily fetched detail (one fetch per open) ────────────────────

const defect = ref<Defect | null>(null)
const loading = ref(false)
const failed = ref(false)
let fseq = 0

async function loadDetail() {
  const mySeq = ++fseq
  loading.value = true
  failed.value = false
  try {
    const res = await api<{ data: { defect: Defect } }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/defects/${encodeURIComponent(props.id)}`,
    )
    if (mySeq !== fseq) return
    defect.value = res.data?.defect ?? null
    if (!defect.value) failed.value = true
  } catch {
    if (mySeq === fseq) {
      defect.value = null
      failed.value = true
    }
  } finally {
    if (mySeq === fseq) loading.value = false
  }
}

// ── one popover at a time (the module-level handoff above) ──────

function measure() {
  const r = badgeEl.value?.getBoundingClientRect()
  if (!r) return
  const W = 340
  const left = Math.min(Math.max(8, r.left), Math.max(8, window.innerWidth - W - 8))
  const top = r.bottom + 6
  popStyle.value = { left: `${Math.round(left)}px`, top: `${Math.round(top)}px` }
}

async function show() {
  closeOpenTooltip?.()
  closeOpenTooltip = close
  measure()
  open.value = true
  void loadDetail()
  await nextTick()
  popEl.value?.focus()
}
function close(focusBadge = true) {
  if (!open.value) return
  open.value = false
  if (closeOpenTooltip === close) closeOpenTooltip = null
  if (focusBadge) badgeEl.value?.focus()
}
function toggle() {
  if (open.value) close()
  else void show()
}

/** a route change under an open popover leaves it dangling over the
 *  wrong page — close without focus juggling (navigation moved it) */
function onDocClick(e: MouseEvent) {
  if (!open.value) return
  const t = e.target as HTMLElement
  if (t.closest('.dtip-pop') || t.closest('.dtip-badge')) return
  close(false)
}
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && open.value) {
    e.stopPropagation()
    close()
  }
}
onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', onResize)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKeydown)
  window.removeEventListener('resize', onResize)
  if (closeOpenTooltip === close) closeOpenTooltip = null
})
function onResize() {
  if (open.value) close(false) // stale geometry is worse than a reopen
}

const short = computed(() => shortDefectId(props.id))
const detailRoute = computed(() => ({
  name: 'defect-detail',
  params: { ...projectParams(props.project), defectId: props.id },
  query: route.query.tab ? { tab: String(route.query.tab) } : undefined,
}))
</script>

<template>
  <span class="dtip">
    <button
      ref="badgeEl"
      type="button"
      class="dtip-badge"
      :class="`st-${state}`"
      :aria-expanded="open"
      aria-haspopup="dialog"
      :data-testid="`defect-badge-${id}`"
      :title="`Defect ${id} · ${state}; click for details`"
      @click="toggle"
      @keydown.arrow-down.prevent="show"
      @keydown.esc.stop.prevent="close()"
    >
      <PreactIsland
        class="dtip-ico"
        :comp="SvgIcon"
        :island-props="{ id: allureIcons.lineDevBug2, size: 'xs' }"
      />
      <span class="tor-mono tor-nums">{{ short }}</span>
    </button>

    <!-- the popover: teleported + viewport-fixed (never clipped by the
         history list's overflow), a labelled dialog, Esc returns focus -->
    <Teleport to="body">
      <div
        v-if="open"
        ref="popEl"
        class="dtip-pop"
        role="dialog"
        aria-label="Defect details"
        :style="popStyle ?? undefined"
        tabindex="-1"
        data-testid="defect-tooltip"
        @keydown.esc.stop.prevent="close()"
      >
        <p
          v-if="loading"
          class="dtip-note"
          aria-busy="true"
        >
          loading defect…
        </p>
        <template v-else-if="defect">
          <div class="dtip-head">
            <DefectStatusGlyph
              :status="defect.state"
              variant="pill"
            />
          </div>
          <p class="dtip-title">
            {{ defect.title || short }}
          </p>
          <p class="dtip-facts tor-nums">
            <span>{{ defect.occurrences }} occurrence{{ defect.occurrences === 1 ? '' : 's' }}</span>
            <span aria-hidden="true">·</span>
            <span>category {{ defect.category }}</span>
          </p>
        </template>
        <p
          v-else-if="failed"
          class="dtip-note"
          role="alert"
        >
          Defect unavailable (pruned or hidden): {{ short }} · {{ state }}
        </p>
        <!-- THE SHORT-ID LAW (the owner's refinement 3b: "the SHORT
             ULID for anything shown in the UI… the long id only in
             title attributes"): the visible line reads DFC-<last 7>,
             the FULL id rides this line's title attribute -->
        <p
          class="dtip-id tor-mono"
          :title="id"
        >{{ short }}</p>
        <router-link
          class="dtip-open"
          :to="detailRoute"
          :title="`Open ${defect?.title || id} in Defects`"
          data-testid="defect-tooltip-open"
          @click="close(false)"
        ><TorIcon
          name="external"
          :size="12"
        /> Open in Defects</router-link>
      </div>
    </Teleport>
  </span>
</template>

<style scoped>
.dtip {
  display: inline-flex;
  max-width: 100%;
}
/* the badge: the defect state's own tone on the icon (status is data),
   the id in mono; hover + focus ring per the control law */
.dtip-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  height: 18px;
  padding: 0 5px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  line-height: 1;
  cursor: pointer;
  white-space: nowrap;
}
.dtip-badge:hover,
.dtip-badge:focus-visible {
  border-color: var(--color-border-strong);
  background: var(--color-control-bg-hover);
}
.dtip-badge:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dtip-ico {
  flex: none;
  display: inline-flex;
}
/* the icon carries the state's tinted hue (paired with the id text and
   the title's state word — never color alone) */
.dtip-badge.st-new .dtip-ico {
  color: var(--color-status-failed-text);
}
.dtip-badge.st-known .dtip-ico {
  color: var(--color-status-broken-text);
}
.dtip-badge.st-fixed .dtip-ico {
  color: var(--tor-status-unstable-text, #b45309);
}
.dtip-badge.st-verified .dtip-ico {
  color: var(--color-status-passed-text);
}
.dtip-badge.st-invalid .dtip-ico {
  color: var(--color-status-skipped-text);
}
.dtip-badge .dtip-ico {
  color: var(--color-text-secondary);
}

/* the popover (global: teleported out of the scoped tree) */
.dtip-pop {
  position: fixed;
  z-index: 60;
  width: 340px;
  max-width: calc(100vw - 16px);
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay, 0 8px 24px rgb(0 0 0 / 0.16));
  animation: dtip-in var(--tor-motion-fast) var(--tor-ease-out);
}
.dtip-pop:focus {
  outline: none;
}
@keyframes dtip-in {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .dtip-pop {
    animation: none;
  }
}
.dtip-head {
  display: flex;
  align-items: center;
  min-width: 0;
}
.dtip-title {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.dtip-facts {
  margin: 0;
  display: flex;
  gap: 6px;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
.dtip-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.dtip-id {
  margin: 0;
  padding-top: 4px;
  border-top: 1px solid var(--color-border-subtle);
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
  overflow-wrap: anywhere;
}
.dtip-open {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-link-text);
  font-size: var(--tor-text-min);
}
.dtip-open:hover,
.dtip-open:focus-visible {
  text-decoration: underline;
}
.dtip-open:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>
