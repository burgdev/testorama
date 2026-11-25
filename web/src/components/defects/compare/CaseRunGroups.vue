<script setup lang="ts">
/**
 * CaseRunGroups (openspec add-defect-view-refactoring, redesign B2/D4):
 * the owner's sketch, verbatim, as a data-driven grouped tree — one
 * group per case, its recent runs beneath.
 *
 *   [v] ▾ test_issue_1                                (2)
 *         ✓ RUN-AB12CD3  #21  passed                   2d
 *         ✗ RUN-EF45GH6  #22  failed     [match]       2d
 *         ⚠ RUN-JK78LM9  #23  broken                   1d
 *         ✗ RUN-NP01QR2  #24  failed     [match] base  3h
 *
 * Anatomy laws (parity with the report tree + the sketch): 36px rows,
 * no dividers, chevron rotating 90°, TreeItemIcon on every row (the
 * group's = worst status), the case name ellipsized with the full text
 * in title, the (n) = matches pill. The match tag is TEXT + a defect
 * glyph, never color alone; "changed" is the golden-amber diff mark
 * (a data mark, not a status — never the salmon broken hue); the base
 * mark names the compare's left side.
 *
 * A11y (B2): role=tree, arrow keys expand and move, x toggles the
 * group checkbox, Enter selects; the expand animation is 200 ms
 * height-free (opacity + translate, never a layout property) and
 * instant under reduced motion.
 *
 * The component is presentation + interaction only: filtering, paging
 * and the bulk bar live in the host view (DefectCompareView); D4 owns
 * this file, D3 owns the editor the split handoff feeds.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, TreeItemIcon, allureIcons } from '@allurereport/web-components/core'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorLoadMore from '@/components/ui/TorLoadMore.vue'
import { relTime, runNameTail} from '@/lib/format'

import type { CaseRunRow } from '@/api/types'
import {
  bodyDiffSentence,
  groupCheckState,
  worstStatus,
  type ViewGroup,
} from './caseRunsView'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  /** the FILTERED groups (chips + text already applied by the host) */
  viewGroups: ViewGroup[]
  /** the compare target (the #rid selection) */
  selectedRid: string
  /** the resolved base occurrence's rid (marked, not a compare target) */
  baseRid: string
  /** the checkbox selection (bulk) — v-model:selectedRids */
  selectedRids: string[]
  /** resets expansion when the defect or base changes (fresh walk) */
  resetKey: string
  loadingMore?: boolean
  hasMore?: boolean
  moreError?: string
  /** whole-set case count, for the honest showing-X-of-Y row */
  total?: number
}>()

const emit = defineEmits<{
  select: [row: CaseRunRow]
  'update:selectedRids': [rids: string[]]
  more: []
}>()

// --- expansion (the default law: groups with matches, up to the first 5) -----------

const expanded = ref(new Set<string>())
const closing = ref(new Set<string>())
const animatingIn = ref(new Set<string>())
const seen = ref(new Set<string>())
const closeTimers = new Map<string, number>()

function prefersReducedMotion(): boolean {
  return (window.matchMedia?.('(prefers-reduced-motion: reduce)'))?.matches ?? false
}

/** apply the default law to groups never seen before (a fresh load or
 * a later page): matched groups expand until 5 are expanded */
function seedExpansion(groups: ViewGroup[]) {
  let expandedMatches = 0
  for (const g of groups) {
    if (seen.value.has(g.group.caseId)) {
      if (g.group.matches > 0 && expanded.value.has(g.group.caseId)) expandedMatches++
      continue
    }
    seen.value.add(g.group.caseId)
    if (g.group.matches > 0 && expandedMatches < 5) {
      expanded.value.add(g.group.caseId)
      expandedMatches++
    }
  }
}

watch(
  () => props.resetKey,
  () => {
    for (const t of closeTimers.values()) window.clearTimeout(t)
    closeTimers.clear()
    expanded.value = new Set()
    closing.value = new Set()
    animatingIn.value = new Set()
    seen.value = new Set()
    seedExpansion(props.viewGroups)
  },
  { immediate: true },
)

watch(
  () => props.viewGroups,
  (groups) => {
    seedExpansion(groups)
    // a stale expansion key (case filtered out) leaves the sets — it
    // would otherwise pin open state across a filter round-trip
    const live = new Set(groups.map((g) => g.group.caseId))
    expanded.value = new Set([...expanded.value].filter((id) => live.has(id)))
    closing.value = new Set([...closing.value].filter((id) => live.has(id)))
  },
)

/** the selection must be visible: its group opens (the report law) */
watch(
  () => props.selectedRid,
  (rid) => {
    if (!rid) return
    const g = props.viewGroups.find((x) => x.rows.some((r) => r.rid === rid))
    if (g) expanded.value.add(g.group.caseId)
  },
  { immediate: true },
)

function isOpen(caseId: string): boolean {
  return expanded.value.has(caseId) || closing.value.has(caseId)
}

/** 200 ms HEIGHT-FREE expand: opacity + translate only (never a layout
 * property); instant under reduced motion */
function toggleExpand(caseId: string) {
  if (closing.value.has(caseId)) return
  if (expanded.value.has(caseId)) {
    if (prefersReducedMotion()) {
      expanded.value.delete(caseId)
      return
    }
    closing.value.add(caseId)
    const t = window.setTimeout(() => {
      expanded.value.delete(caseId)
      closing.value.delete(caseId)
      closeTimers.delete(caseId)
    }, 200)
    closeTimers.set(caseId, t)
    return
  }
  expanded.value.add(caseId)
  if (!prefersReducedMotion()) {
    animatingIn.value.add(caseId)
    void nextTick(() =>
      requestAnimationFrame(() =>
        requestAnimationFrame(() => animatingIn.value.delete(caseId)),
      ),
    )
  }
}

onBeforeUnmount(() => {
  for (const t of closeTimers.values()) window.clearTimeout(t)
  closeTimers.clear()
})

// --- the checkbox bulk selection -----------------------------------------------------

const selection = ref(new Set<string>())

watch(
  () => props.selectedRids,
  (rids) => {
    selection.value = new Set(rids)
  },
  { immediate: true },
)

function emitSelection() {
  emit('update:selectedRids', [...selection.value])
}

/** the group checkbox: all → clear, some/none → select every VISIBLE
 * row (a filtered-out row is never bulk-acted on) */
function toggleGroupCheck(vg: ViewGroup) {
  const state = groupCheckState(vg.rows, selection.value)
  for (const r of vg.rows) {
    if (state === 'all') selection.value.delete(r.rid)
    else selection.value.add(r.rid)
  }
  emitSelection()
}

function checkState(vg: ViewGroup): 'none' | 'some' | 'all' {
  return groupCheckState(vg.rows, selection.value)
}

// --- selection (the compare target) ---------------------------------------------------

function selectRow(row: CaseRunRow) {
  if (row.rid === props.baseRid) return // base vs base is a no-op, not a target
  emit('select', row)
}

// --- keyboard: the tree walk (arrows expand/move, x checks, Enter selects) -----------

const treeEl = ref<HTMLElement | null>(null)
const focusKey = ref('')

interface FlatItem {
  key: string
  kind: 'group' | 'row'
  caseId: string
}

/** the VISIBLE flat list (collapsed groups' rows do not exist for the
 * walk — hidden rows are not focusable) */
const flat = computed<FlatItem[]>(() => {
  const out: FlatItem[] = []
  for (const g of props.viewGroups) {
    out.push({ key: g.group.caseId, kind: 'group', caseId: g.group.caseId })
    if (isOpen(g.group.caseId)) {
      for (const r of g.rows) out.push({ key: r.rid, kind: 'row', caseId: g.group.caseId })
    }
  }
  return out
})

/** attribute-selector escape: jsdom may lack CSS.escape — a minimal
 * quotes/backslash escape is enough for the key grammar we emit */
function selEscape(s: string): string {
  if (typeof CSS !== 'undefined' && typeof CSS.escape === 'function') return CSS.escape(s)
  return s.replace(/["\\]/g, '\\$&')
}

function focusItem(key: string) {
  focusKey.value = key
  void nextTick(() => {
    treeEl.value?.querySelector<HTMLElement>(`[data-tree-key="${selEscape(key)}"]`)?.focus()
  })
}

function onTreeKeydown(e: KeyboardEvent) {
  const t = e.target as HTMLElement
  const key = t.dataset.treeKey ?? ''
  if (!key) return
  if (e.ctrlKey || e.metaKey || e.altKey) return
  const idx = flat.value.findIndex((i) => i.key === key)
  const item = flat.value[idx]
  if (!item) return
  const stop = () => {
    e.preventDefault()
    e.stopPropagation()
  }
  switch (e.key) {
    case 'ArrowDown': {
      stop()
      const next = flat.value[idx + 1]
      if (next) focusItem(next.key)
      break
    }
    case 'ArrowUp': {
      stop()
      const prev = flat.value[idx - 1]
      if (prev) focusItem(prev.key)
      break
    }
    case 'Home': {
      stop()
      if (flat.value[0]) focusItem(flat.value[0].key)
      break
    }
    case 'End': {
      stop()
      const last = flat.value[flat.value.length - 1]
      if (last) focusItem(last.key)
      break
    }
    case 'ArrowRight': {
      const vg = props.viewGroups.find((g) => g.group.caseId === item.caseId)
      if (!vg) return
      if (item.kind === 'group') {
        stop()
        if (!expanded.value.has(item.caseId)) toggleExpand(item.caseId)
        else if (vg.rows[0]) focusItem(vg.rows[0].rid)
      }
      break
    }
    case 'ArrowLeft': {
      if (item.kind === 'group') {
        stop()
        if (expanded.value.has(item.caseId)) toggleExpand(item.caseId)
      } else {
        stop()
        focusItem(item.caseId)
      }
      break
    }
    case 'Enter':
    case ' ': {
      stop()
      if (item.kind === 'row') {
        const vg = props.viewGroups.find((g) => g.group.caseId === item.caseId)
        const row = vg?.rows.find((r) => r.rid === key)
        if (row) selectRow(row)
      } else toggleExpand(item.caseId)
      break
    }
    case 'x':
    case 'X': {
      stop()
      const vg = props.viewGroups.find((g) => g.group.caseId === item.caseId)
      if (vg && vg.rows.length > 0) toggleGroupCheck(vg)
      break
    }
  }
}

onMounted(() => {
  if (!focusKey.value && flat.value[0]) focusKey.value = flat.value[0].key
})

// --- display helpers -------------------------------------------------------------------

function tail(row: { runTitle: string }): string {
  return runNameTail(row.runTitle) ?? ''
}

function isChanged(row: { body?: string | null }): boolean {
  return !!row.body && row.body !== 'same'
}
/** aria-checked speaks ARIA's own tri-state: true / mixed / false */
function ariaCheck(vg: ViewGroup): 'true' | 'mixed' | 'false' {
  const s = checkState(vg)
  return s === 'all' ? 'true' : s === 'some' ? 'mixed' : 'false'
}
</script>

<template>
  <div
    ref="treeEl"
    class="crg"
    role="tree"
    aria-label="Case runs grouped by case"
    data-testid="case-run-groups"
    @keydown="onTreeKeydown"
  >
    <div
      v-for="vg in viewGroups"
      :key="vg.group.caseId"
      class="crg-item"
    >
      <!-- the group row: tri-state checkbox, chevron, worst status, the
           case name (ellipsis + title), the (n) = matches pill -->
      <div
        class="crg-row crg-group tor-ring-inset"
        :class="{ open: isOpen(vg.group.caseId) && !closing.has(vg.group.caseId) }"
        role="treeitem"
        :aria-expanded="vg.rows.length > 0 ? isOpen(vg.group.caseId) : undefined"
        :aria-checked="vg.rows.length > 0 ? ariaCheck(vg) : undefined"
        :aria-level="1"
        :data-tree-key="vg.group.caseId"
        :data-testid="`crg-group-${vg.group.caseId}`"
        :tabindex="focusKey === vg.group.caseId ? 0 : -1"
        @click="vg.rows.length > 0 && toggleExpand(vg.group.caseId)"
      >
        <label class="tor-hit tor-hit-box" @click.stop>
          <input
            class="crg-check"
            type="checkbox"
            :data-testid="`crg-check-${vg.group.caseId}`"
            :checked="checkState(vg) === 'all'"
            :indeterminate="checkState(vg) === 'some'"
            :aria-label="`Select every run of ${vg.group.caseName}`"
            :disabled="vg.rows.length === 0"
            tabindex="-1"
            @click.stop="toggleGroupCheck(vg)"
          >
        </label>
        <span
          class="crg-chev"
          :class="{ open: isOpen(vg.group.caseId) && !closing.has(vg.group.caseId) }"
          aria-hidden="true"
        ><TorIcon
          name="chevron-right"
          :size="14"
        /></span>
        <span class="crg-sicon">
          <PreactIsland
            :comp="TreeItemIcon"
            :island-props="{ status: worstStatus(vg.group.runs) }"
          />
        </span>
        <span
          class="crg-name"
          :title="vg.group.caseName || vg.group.caseId"
        >{{ vg.group.caseName || vg.group.caseId }}</span>
        <span class="crg-spacer" />
        <span
          class="crg-pill tor-nums"
          :title="`${vg.group.matches} of ${vg.group.runs.length} recent runs match this defect`"
          :data-testid="`crg-matches-${vg.group.caseId}`"
        >({{ vg.group.matches }})</span>
      </div>

      <!-- the run rows: height-free expand (opacity + translate) -->
      <div
        v-show="isOpen(vg.group.caseId)"
        class="crg-rows"
        role="group"
        :class="{ 'anim-in': animatingIn.has(vg.group.caseId), closing: closing.has(vg.group.caseId) }"
      >
        <p
          v-if="vg.rows.length === 0"
          class="crg-empty"
        >
          No runs in the current filter: the case is still linked to this defect.
        </p>
        <div
          v-for="row in vg.rows"
          :key="row.rid"
          class="crg-row crg-run tor-ring-inset"
          :class="{ selected: row.rid === selectedRid, 'tor-row-on': row.rid === selectedRid, base: row.rid === baseRid }"
          role="treeitem"
          :aria-selected="row.rid === selectedRid ? 'true' : undefined"
          :aria-disabled="row.rid === baseRid ? 'true' : undefined"
          :aria-level="2"
          :data-tree-key="row.rid"
          :data-testid="`crg-run-${row.rid}`"
          :tabindex="focusKey === row.rid ? 0 : -1"
          @click="selectRow(row)"
        >
          <span class="crg-sicon">
            <PreactIsland
              :comp="TreeItemIcon"
              :island-props="{ status: row.status }"
            />
          </span>
          <span
            class="crg-runid tor-mono"
            :title="row.testrunId"
          >{{ shortId('run', row.testrunId) }}</span>
          <span
            v-if="tail(row)"
            class="crg-tail tor-nums"
          >{{ tail(row) }}</span>
          <span
            class="crg-status"
            :class="`crg-status-${row.status}`"
          >{{ row.status }}</span>
          <span
            v-if="row.match"
            class="crg-match"
            title="This failure is an occurrence of the defect"
            data-testid="crg-match-tag"
          >
            <PreactIsland
              class="crg-match-icon"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineDevBug2, size: 'xs' }"
            />
            match
          </span>
          <span
            v-if="isChanged(row)"
            class="crg-changed"
            :title="bodyDiffSentence(row.body!)"
            data-testid="crg-changed-tag"
          >changed</span>
          <span class="crg-spacer" />
          <span
            v-if="row.rid === baseRid"
            class="crg-base"
            title="The base this rail compares against"
            data-testid="crg-base-mark"
          >base</span>
          <span
            class="crg-time tor-nums"
            :title="new Date(row.at).toLocaleString()"
          >{{ relTime(row.at) }}</span>
        </div>
      </div>
    </div>

    <!-- the honest pager row: never silent truncation; a failed cursor
         walk surfaces INLINE (groups stay; the button retries) -->
    <div
      v-if="hasMore"
      class="crg-more"
      data-testid="crg-more-row"
    >
      <!-- S4 fix round: an honest total pages with TorLoadMore (§5.2's
           ONE copy — the label stays while the spinner fades in, the
           shared bare "x of y" counter); NO total (a cursor walk whose
           count the server never sent) is RunsSurface's ghost-button
           ruling: §5.2 minus the impossible count — the lane's own
           testids and the inline retry live HERE, and the row can
           never silently vanish under a falsified total -->
      <TorLoadMore
        v-if="total != null"
        :shown="viewGroups.length"
        :total="total"
        :loading="loadingMore"
        :error="moreError ?? null"
        label="Load more"
        @load-more="emit('more')"
        @retry="emit('more')"
      />
      <p
        v-else
        class="crg-more-ghost"
      >
        <span
          v-if="moreError"
          class="crg-more-err"
          role="alert"
          data-testid="crg-more-error"
        >{{ moreError }}</span>
        <button
          class="tor-btn ghost small"
          type="button"
          :disabled="loadingMore"
          :aria-busy="loadingMore || undefined"
          data-testid="crg-more"
          @click="emit('more')"
        >
          <TorIcon
            v-if="loadingMore"
            class="tor-spin"
            name="refresh"
            :size="12"
            aria-hidden="true"
          />
          Load more
        </button>
      </p>
    </div>
    <p
      v-else-if="viewGroups.length"
      class="crg-done tor-nums"
    >
      {{ viewGroups.length }} of {{ total ?? viewGroups.length }} cases shown
    </p>
  </div>
</template>

<style scoped>
.crg {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-2) 0 var(--tor-space-4);
}
.crg-item {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
/* 36px flat rows, NO dividers — the report tree's anatomy */
.crg-row {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  box-sizing: border-box;
  padding: 0 var(--tor-space-3) 0 var(--tor-space-2);
  min-width: 0;
  cursor: pointer;
  user-select: none;
}
.crg-group {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.crg-run {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.crg-run:hover {
  background: var(--color-control-bg-hover);
}
/* the selected run row wears the ONE shared list-activation style
 * (base.css .tor-row-on — the test-selection law); runs carry no
 * status hue, so the neutral accent default applies */
.crg-run.base {
  color: var(--color-text-secondary);
  cursor: default;
}
.crg-run.base:hover {
  background: none;
}

/* the checkbox: a real input (indeterminate mirrors the tri-state) */
.crg-check {
  flex: none;
  margin: 0;
  width: 13px;
  height: 13px;
  accent-color: var(--color-intent-primary-bg);
  cursor: pointer;
}
.crg-check:disabled {
  opacity: 0.35;
  cursor: default;
}

/* chevron: rotates 90° when expanded (the report tree's law) */
.crg-chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  flex: none;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.crg-chev.open {
  transform: rotate(90deg);
}

/* status icon: 16px (TreeItemIcon's own size) */
.crg-sicon {
  display: inline-flex;
  align-items: center;
  flex: none;
  width: 18px;
  justify-content: center;
}

/* the case name: ellipsized, full text in title */
.crg-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}
.crg-spacer {
  flex: 1;
}

/* the (n) = matches pill */
.crg-pill {
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  font-weight: 600;
}

/* the run row's identity: RUN- short id mono (#N tail beside it) */
.crg-runid {
  flex: none;
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
.crg-tail {
  flex: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.crg-status {
  flex: none;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.crg-status-failed {
  color: var(--color-status-failed-text);
}
.crg-status-broken {
  color: var(--color-status-broken-text);
}
.crg-status-passed {
  color: var(--color-status-passed-text);
}
.crg-status-skipped {
  color: var(--color-status-skipped-text);
}

/* the match tag: text + defect glyph, never color alone */
.crg-match {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--color-status-failed-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-min);
  line-height: 16px;
  font-weight: 600;
}
.crg-match-icon {
  display: inline-flex;
}

/* changed = the golden-amber DIFF mark (never the salmon broken hue) */
.crg-changed {
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
  color: var(--tor-diff-text);
  font-size: var(--tor-text-min);
  line-height: 16px;
  font-weight: 600;
}

/* the base mark: quiet, neutral — it names, it does not grade */
.crg-base {
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
}
.crg-time {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

.crg-empty {
  margin: 0;
  padding: 0 var(--tor-space-3) var(--tor-space-2) 40px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

/* the expand animation: 200 ms HEIGHT-FREE — opacity + translate only,
 * instant under reduced motion */
.crg-rows {
  display: flex;
  flex-direction: column;
  min-width: 0;
  opacity: 1;
  transform: translateY(0);
  transition:
    opacity 200ms var(--tor-ease-out),
    transform 200ms var(--tor-ease-out);
}
.crg-rows.anim-in {
  opacity: 0;
  transform: translateY(-4px);
}
.crg-rows.closing {
  opacity: 0;
  transform: translateY(-4px);
}
@media (prefers-reduced-motion: reduce) {
  .crg-rows,
  .crg-rows.anim-in,
  .crg-rows.closing {
    transition: none;
  }
  .crg-chev {
    transition: none;
  }
}

/* the pager row */
.crg-more {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--tor-space-2) var(--tor-space-3);
}
/* S4 fix round: the no-total ghost form (RunsSurface's ruling) — the
 * shared button anatomy (.tor-btn.ghost.small), no count possible */
.crg-more-ghost {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-3);
  margin: 0;
}
.crg-more-err {
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-sm);
}
.crg-done {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>
