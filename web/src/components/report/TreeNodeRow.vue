<script setup lang="ts">
/**
 * TreeNodeRow (tree rebuild, work-order items 1-3): flat Allure-style
 * rows — ~36px, NO dividers, hierarchy by indentation only (~30px/level).
 * Row recipe: [chevron 10px, rotates 90° expanded] [status icon 16px on
 * LEAVES only] [label] [flex-spacer] [count pills: worst-first stadium
 * aggregates] [duration on leaves, right-aligned, dim].
 *
 * Selection (fix-status-styles, owner round 2026-11-11 — the awesome
 * anatomy; the light band strengthened in fix-light-row-tint): awesome's
 * OWN selected-row token (--color-row-bg-selected: a soft slate band on
 * light, a subtle lighter fill on dark) plus a thin status-colored
 * accent on the LEFT edge (the row's own status; worst
 * status for groups), text unchanged. Expanded/collapsed SOLELY by
 * chevron rotation. The tree shares the flat list's visual language
 * (same family, not a different widget).
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon, TreeStatusBar, SvgIcon, allureIcons } from '@allurereport/web-components/core'
import TorIcon from '@/components/TorIcon.vue'
import StatusLetter from '@/components/report/StatusLetter.vue'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import { treeRowKey } from '@/lib/treeMerge'
import type { TreeNode } from '@/api/types'

export interface TreeStateMaps {
  childrenOf: Map<string, TreeNode[]>
  capOf: Map<string, { loaded: number; total: number; limit: number }>
  expanded: Set<string>
  selectedPath: string
}

const props = defineProps<{
  node: TreeNode
  depth: number
  childrenOf: Map<string, TreeNode[]>
  capOf: Map<string, { loaded: number; total: number; limit: number }>
  expanded: Set<string>
  selectedPath: string
  /** SELECTION PRECISION (add-report-redesign) + PHANTOM-SELECTION FIX
   *  (add-report-refinements item 6): result leaves share their level's
   *  expansion path (the server's leaf rows carry the PARENT node's
   *  path), so a leaf may ONLY ever match by its unique result id —
   *  path-matching leaves ringed EVERY sibling of a selected group
   *  (the phantom: expanded group, all children outlined, nothing
   *  picked). Path matching stays for GROUP rows alone. */
  selectedResultId?: string
  /** the leaf's ORDER NUMBER within its group (1-based, awesome's
   *  groupOrder — the number awesome prints on every leaf row; the
   *  host computes it over the start-sorted sibling leaves) */
  order?: number
  /** LEAF-ONLY SELECTION (ux-overhaul P1-5): the paths of the selected
   *  leaf's ANCESTOR groups — those rows render a muted .has-selected
   *  treatment, never the selection outline or aria-selected (the
   *  audit's S6/S11: a test click used to select its parent too). */
  hasSelectedPaths?: Set<string>
  /** the RUN's result total (post-filter) — TreeStatusBar's
   *  reportStatistic: Allure scales each group's bar width
   *  log-proportionally against the whole run (add-grouping-settings
   *  deep-dive; threaded through the recursion verbatim). */
  runTotal?: number
  /** report-v3 item 8 (flat view): the row's SMALL SUBTITLE — the full
   *  test ID/name under the label. Flat rows only; tree rows pass none
   *  (their hierarchy carries the path). */
  subtitle?: string
  /** report-v3 item 8: the CASE's retry count — the flat list collapses
   *  a retried case to its LAST attempt; the badge (awesome's verified
   *  tree-leaf-retries anatomy: lineArrowsRefreshCcw1 + the count,
   *  muted) says how many attempts came before it. */
  retries?: number
  /** ROVING TABINDEX (ux-overhaul F4, audit #10): the key of the tree's
   *  ONE tab stop — the row whose key matches renders tabindex=0, every
   *  other row -1 (a large run was hundreds of Tab presses before).
   *  ABSENT (the report's flat list) keeps every row a tab stop: that
   *  surface migrates on its own lane's cadence. */
  rovingKey?: string
  /** THE DEFECT MARK (fix-report-defects-ux task 3, the owner: "If it
   *  is muted, confirmed or suggestion should be quickly visible as
   *  icon in the test view (like flaky)"): caseId → the defect
   *  vocabulary's own state word (new/known/fixed/verified/invalid/
   *  queue); a leaf whose case carries a mark renders the registry's
   *  glyph beside the flaky marker. The map threads the recursion
   *  (children look themselves up). */
  defectStates?: Map<string, string>
}>()

const emit = defineEmits<{
  toggle: [node: TreeNode]
  select: [node: TreeNode]
  'load-more': [parent: string]
}>()

/** the row's identity: the ONE stable-key definition (treeMerge's
 *  treeRowKey) — the result id on leaves (their path is shared with
 *  the group), the group path otherwise; the SAME key the v-for :key
 *  and the roving tab stop use, so a merge (in-place node updates)
 *  never re-keys a row */
const rowKey = computed(() => treeRowKey(props.node))
/** the tab stop: the roving target when the scheme is on, else 0 */
const rowTabindex = computed(() =>
  props.rovingKey === undefined || props.rovingKey === rowKey.value ? 0 : -1,
)

const isLeaf = computed(() => props.node.type === 'result')
const isBranch = computed(() => props.node.expandable)
const isExpanded = computed(() => props.expanded.has(props.node.path))
/** the leaf's defect mark (task 3): the case's state from the threaded
 *  map — the registry's own vocabulary word, '' when unmarked */
const defectState = computed(() =>
  isLeaf.value && props.node.result ? (props.defectStates?.get(props.node.result.caseId) ?? '') : '',
)
/** LEAF-ONLY SELECTION (P1-5): leaves select by result id (path when no
 *  id is given — the flat list's unique paths); groups select only on
 *  their OWN explicit click (the compare view's group-browse), never
 *  because a child leaf was picked (the sidebar keeps selectedPath
 *  empty on leaf picks — leaves share the level path with their group). */
const isSelected = computed(() => {
  // PHANTOM-SELECTION FIX (add-report-refinements item 6): leaves match
  // by result id ONLY — their path is the shared level path, so a
  // path match would ring every sibling under a selected group.
  if (isLeaf.value) {
    return props.selectedResultId !== undefined && props.node.result?.id === props.selectedResultId
  }
  if (props.selectedPath === '') return false
  return props.selectedPath === props.node.path
})
/** an ancestor of the selected leaf — muted treatment, never selected */
const hasSelected = computed(() =>
  isBranch.value && !!props.hasSelectedPaths?.has(props.node.path),
)
const children = computed(() => props.childrenOf.get(props.node.path) ?? [])
const cap = computed(() => props.capOf.get(props.node.path))

function onToggle() {
  emit('toggle', props.node)
}
function onSelect() {
  emit('select', props.node)
}
function onLoadMore(parent: string) {
  emit('load-more', parent)
}

/** subtree status aggregates → upstream's Statistic shape, fed to
 *  Allure's own TreeStatusBar (the parity law's reuse-over-reinvention:
 *  the segmented bar IS their component — add-grouping-settings
 *  deep-dive folded the critic's P1 here) */
const counters = computed(() => props.node.counters)

/** SELECTION ACCENT (fix-status-styles): the worst status the row
 * carries — the leaf's own result status, or the subtree's worst
 * counter (failed > broken > passed > skipped > unknown, the
 * severity order the clusters read). Colors the selected row's thin
 * left accent line; no statuses → the neutral accent steps in. */
const WORST = ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const
const accentStatus = computed<string | undefined>(() => {
  if (isLeaf.value) return props.node.result?.status || undefined
  const c = counters.value
  if (!c) return undefined
  return WORST.find((s) => (c as Record<string, number | undefined>)[s]) || undefined
})
const accentVar = computed(() =>
  accentStatus.value ? `var(--color-status-${accentStatus.value}-bg)` : 'var(--color-accent-border)',
)
const statistic = computed(() => {
  const c = counters.value
  if (!c) return undefined
  const st: Record<string, number> = { total: c.total ?? 0 }
  if (c.failed) st.failed = c.failed
  if (c.broken) st.broken = c.broken
  if (c.passed) st.passed = c.passed
  if (c.skipped) st.skipped = c.skipped
  if (c.unknown) st.unknown = c.unknown
  return st
})

/** the upstream status bar's props, HOISTED (fix-round small): a new
 *  object literal per render made every selection repaint re-render
 *  every group's island — a stable computed reference keeps Preact's
 *  diff cheap */
const statusBarProps = computed(() =>
  statistic.value
    ? { statistic: statistic.value, statusFilter: 'total', reportStatistic: { total: props.runTotal ?? statistic.value.total } }
    : undefined,
)

/** duration on leaves: right-aligned, dim — 0 renders as "0s"
 *  (awesome's own formatter: sub-half-second reads 0s, never blank —
 *  ux-overhaul P1-9: instant tests still show a duration) */
function fmtDuration(ms: number): string {
  if (ms <= 0) return '0s'
  if (ms < 1000) return `${Math.round(ms)}ms`
  const s = ms / 1000
  if (s < 60) return `${s < 10 ? s.toFixed(1) : Math.round(s)}s`
  const m = Math.floor(s / 60)
  return m < 60 ? `${m}m` : `${Math.floor(m / 60)}h`
}

const duration = computed(() => {
  const r = props.node.result
  return isLeaf.value && r ? fmtDuration(r.duration) : ''
})

/** a leaf's order number: its 1-based index among the level's RESULT
 *  children (awesome's groupOrder — groups never number). Leaves share
 *  their level's expansion PATH (the server's contract), so the match
 *  rides the unique result id. */
function leafOrder(child: TreeNode): number | undefined {
  if (child.type !== 'result' || !child.result) return undefined
  let n = 0
  for (const c of children.value) {
    if (c.type === 'result' && c.result) {
      n += 1
      if (c.result.id === child.result.id) return n
    }
  }
  return undefined
}
</script>

<template>
  <!-- aria-level only on TREE rows (fix-round minor #8): the flat list
       passes no rovingKey and is not a role=tree — a constant level=1
       on every flat row is hierarchy noise, so it strips there -->
  <div
    class="trow"
    :class="{ selected: isSelected, 'has-selected': hasSelected, leaf: isLeaf, branch: isBranch }"
    :style="{ paddingLeft: `calc(${props.depth} * var(--tor-tree-indent, 24px) + 8px)`, '--tor-row-accent': accentVar }"
    role="treeitem"
    :aria-expanded="isBranch ? isExpanded : undefined"
    :aria-selected="isSelected"
    :aria-level="rovingKey === undefined ? undefined : props.depth + 1"
    :data-testid="`tree-node-${node.name}`"
    :data-tree-key="rowKey"
    :tabindex="rowTabindex"
    @keydown.enter.prevent="onSelect(); if (isBranch) onToggle()"
    @keydown.space.prevent="onSelect(); if (isBranch) onToggle()"
    @click="onSelect(); if (isBranch) onToggle()"
  >
    <!-- chevron: branches only, rotates 90° when expanded. THE ONE
         LEADING COLUMN (fix-mobile-report, the owner's alignment law):
         a leaf does NOT reserve an empty arrow slot — its status icon
         sits at the ARROW's x, exactly awesome's own leaf anatomy
         (their tree puts TreeItemIcon first on test rows) -->
    <span
      v-if="isBranch"
      class="chev"
      :class="{ open: isExpanded }"
    >
      <TorIcon
        name="chevron-right"
        :size="14"
      />
    </span>

    <!-- status icon + markers: LEAVES only (Allure's exact anatomy);
         the ORDER NUMBER follows the icon (awesome's tree-leaf-order:
         muted, centered, min 16px: ux-overhaul P1-9). The LETTER is the
         compact tier's glyph (StatusLetter carries its own tier swap) -->
    <span
      v-if="isLeaf"
      class="sicon"
    >
      <PreactIsland
        class="trow-sicon-svg"
        :comp="TreeItemIcon"
        :island-props="{ status: node.result?.status || 'unknown' }"
      />
      <StatusLetter :status="node.result?.status || 'unknown'" />
    </span>
    <span
      v-if="isLeaf && order !== undefined"
      class="ord tor-nums"
      aria-hidden="true"
    >{{ order }}</span>
    <!-- markers: LEAVES only (Allure's exact anatomy) — the DEFECT
         mark (task 3, the registry's own glyph: icon + state tone,
         never color alone), ⟳ flaky (retries disagreed, broken-tinted)
         and ⟳ retry (of an earlier attempt, muted); NEW stays
         run-level (no per-result flag ships on the wire). ITEM 8: a
         flat row that already carries the CASE retry-count badge
         suppresses the attempt marker — the badge tells the whole
         story (awesome's per-case rows show only the badge; the
         doubled icon was a vision-critic finding) -->
    <span
      v-if="isLeaf && defectState"
      class="leaf-marker defect"
      :title="`Defect: ${defectState === 'queue' ? 'suggested, waiting for triage' : defectState}`"
    >
      <DefectStatusGlyph
        :status="defectState"
        :show-label="false"
      />
    </span>
    <span
      v-if="isLeaf && node.result?.flaky"
      class="leaf-marker flaky"
      title="Flaky (retries disagreed)"
    >
      <PreactIsland
        :comp="SvgIcon"
        :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
      />
    </span>
    <span
      v-else-if="isLeaf && node.result?.retryOf && !(retries && retries > 0)"
      class="leaf-marker retry"
      title="Retry of an earlier result"
    >
      <PreactIsland
        :comp="SvgIcon"
        :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
      />
    </span>

    <!-- label (+ the flat view's full-ID subtitle, item 8: small, muted,
         truncated — the whole string rides the title). fix-mobile-report:
         the name text rides the .end-bidi span so the compact tier can
         clip the FRONT (...long_name, the owner's end-truncation law —
         the rtl trick needs plaintext on a CHILD, verified in-browser) -->
    <span class="trow-main">
      <span
        class="label tnode-name"
        :title="node.name"
      ><span class="end-bidi">{{ node.name }}</span></span>
      <span
        v-if="subtitle"
        class="trow-sub tor-mono"
        :title="subtitle"
      ><span class="end-bidi">{{ subtitle }}</span></span>
    </span>

    <!-- flex spacer -->
    <span class="flex-spacer" />

    <!-- ITEM 8 (flat rows): the case's RETRY COUNT — awesome's
         tree-leaf-retries anatomy (vendored bundle, verified):
         [refresh icon + count], muted, in the info cluster before the
         duration; tooltip "N retries" -->
    <span
      v-if="isLeaf && retries && retries > 0"
      class="retry-count"
      :title="`${retries} retries`"
      data-testid="tree-leaf-retries"
    >
      <PreactIsland
        :comp="SvgIcon"
        :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
      />
      <span class="tor-nums">{{ retries }}</span>
    </span>

    <!-- the status bar: BRANCH rows only — Allure's own TreeStatusBar
         (segmented, proportional, their exact anatomy — the parity
         law's component, worn through a PreactIsland). statusFilter
         'total' shows every defined status segment; reportStatistic
         scales the bar against the run (upstream defaults). -->
    <PreactIsland
      v-if="isBranch && statusBarProps"
      class="statusbar"
      :comp="TreeStatusBar"
      :island-props="statusBarProps"
    />

    <!-- duration: leaves only, right-aligned, dim -->
    <span
      v-if="duration"
      class="dur tor-nums"
    >{{ duration }}</span>
  </div>

  <!-- recursive children: the expanded subtree -->
  <div
    v-if="isBranch && isExpanded && children.length"
    class="children"
    role="group"
  >
    <TreeNodeRow
      v-for="child in children"
      :key="treeRowKey(child)"
      :node="child"
      :depth="props.depth + 1"
      :children-of="props.childrenOf"
      :cap-of="props.capOf"
      :expanded="props.expanded"
      :selected-path="props.selectedPath"
      :selected-result-id="props.selectedResultId"
      :order="leafOrder(child)"
      :has-selected-paths="props.hasSelectedPaths"
      :run-total="props.runTotal"
      :roving-key="props.rovingKey"
      :defect-states="props.defectStates"
      @toggle="(n: TreeNode) => emit('toggle', n)"
      @select="(n: TreeNode) => emit('select', n)"
      @load-more="(p: string) => emit('load-more', p)"
    />
    <!-- the load-more row for capped levels -->
    <div
      v-if="cap && cap.loaded < cap.total"
      class="load-more-row"
      :style="{ paddingLeft: `calc(${props.depth + 1} * var(--tor-tree-indent, 24px) + 8px)` }"
      :data-testid="`tree-node-cap-${props.depth}`"
    >
      <button
        class="load-more-btn"
        type="button"
        @click="onLoadMore(props.node.path)"
      >
        showing {{ cap.loaded }} of {{ cap.total }}: load more
      </button>
    </div>
  </div>
</template>

<style scoped>
/* Allure tree row: flat, ~36px, no dividers, indentation-only hierarchy */
.trow {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding-right: 12px;
  cursor: pointer;
  user-select: none;
  outline: none;
  /* selection: full-width lighter band — no accent border */
}
.trow:hover {
  background: var(--color-row-bg-hover);
}
/* SELECTED (fix-status-styles, owner round 2026-11-11 — the awesome
 * anatomy; light band fixed in fix-light-row-tint): the package's own
 * --color-row-bg-selected band — the SAME token awesome's tree wears
 * (DESIGN.md's --color-row-bg-* family; the :hover rule above already
 * consumes its hover sibling) + a thin 2px status-colored accent on
 * the LEFT edge (the row's own status, worst-first for groups —
 * --tor-row-accent), text unchanged. WHY NOT the old 8% white overlay:
 * on light it measured 1.009 vs the pane (invisible) and UNDER hover
 * (1.090) — the selected row vanished under the cursor (the badge
 * review's finding). The token band measures 1.181 light / 1.298 dark
 * — visible on both themes and above hover on both; it is translucent,
 * so the sweep harness's contrast law walks past it (label on the
 * composited band still reads 13.3:1 light / 11.5:1 dark).
 * The accent is a SELECTION indicator the owner asked for by name, not
 * a decorative side-stripe: 2px, inset, worn only by the genuinely
 * selected row. Keyboard focus keeps its own ring below. */
.trow.selected {
  background: var(--color-row-bg-selected);
  box-shadow: inset 2px 0 0 var(--tor-row-accent, var(--color-accent-border));
}
/* hover stays alive on the selected row — awesome's own third token of
 * the family (selected-hover), otherwise the band above eats the hover
 * feedback; MUST follow .trow.selected to win the cascade */
.trow.selected:hover {
  background: var(--color-row-bg-selected-hover);
}
/* an ANCESTOR of the selected leaf: muted context, never a selection —
 * label steps up to primary + 500 weight, no band, no ring */
.trow.has-selected .label {
  color: var(--color-text-primary);
  font-weight: 500;
}
.trow:focus-visible {
  box-shadow: inset 0 0 0 2px var(--color-focus-ring);
  outline: none;
}

/* chevron: 10px, rotates 90° when expanded */
.chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
  flex: none;
  /* work order B: larger, thicker chevrons */
  font-weight: 600;
  font-size: var(--tor-text-base);
}
.chev.open {
  transform: rotate(90deg);
}

/* status icon: 16px, leaves only */
.sicon {
  display: inline-flex;
  align-items: center;
  flex: none;
  width: 20px;
}
.sicon :deep(.preact-island),
.sicon :deep(svg) {
  display: inline-flex;
}

/* the order number (awesome's tree-leaf-order): muted, centered,
 * fixed width so the name column aligns across 1–2–3-digit orders */
.ord {
  flex: none;
  min-width: 16px;
  text-align: center;
  /* 11px AUXILIARY (RECORDED USER RULING 2, reportTypeFloor ledger:
   * tertiary row annotation — awesome's own tree-leaf-order is muted
   * metadata, not reading text) */
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  user-select: none;
}

/* label: truncate with tooltip */
.trow-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 0 1 auto;
  justify-content: center;
}
.label {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}
/* the flat row's full-ID subtitle (item 8): one quiet line, never
 * wraps, never competes with the label */
.trow-sub {
  font-size: var(--tor-text-2xs);
  line-height: 1.25;
  color: var(--color-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}

/* the retry count badge (item 8 — awesome's tree-item-retries: flex,
 * gap 4px, muted icon, plain count text; sizes are ours per tokens) */
.retry-count {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  margin-left: 6px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.retry-count :deep(svg) {
  display: inline-flex;
}

/* spacer */
.flex-spacer {
  flex: 1;
}

/* the upstream status bar island: flex none at the row's right edge
 * (the component's own CSS carries the segments/numerals) */
.statusbar {
  flex: none;
  margin-left: 8px;
}

/* duration: right-aligned, dim */
.dur {
  flex: none;
  margin-left: 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  min-width: 40px;
  text-align: right;
}

/* ══ REVIVED (fix-ui-polish): the block below once sat PAST the
 * style block's closing tag — silently dropped by the SFC parser
 * (an end tag inside a CSS comment still closes the element), so the
 * features it styles rendered unstyled (children reveal, load-more,
 * the reduced-motion chevron, leaf markers). Moved back inside; a
 * source-scan spec (treeStylesRevival.spec.ts) keeps it here — and
 * never write the literal end tag in a comment again. */

/* recursive children container: the reveal (ux-overhaul P2, purposeful
 * motion — expansion explains containment). Opacity + 2px rise only,
 * never layout properties; reduced-motion: instant */
.children {
  display: flex;
  flex-direction: column;
  animation: tor-tree-reveal var(--tor-motion-fast) var(--tor-ease-out);
}
@keyframes tor-tree-reveal {
  from {
    opacity: 0;
    transform: translateY(-2px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .children {
    animation: none;
  }
}

/* load-more row */
.load-more-row {
  min-height: 36px;
  display: flex;
  align-items: center;
}
.load-more-btn {
  border: none;
  background: none;
  padding: 4px 8px;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.load-more-btn:hover {
  text-decoration: underline;
}

/* reduced motion: the chevron rotation is instant, never animated */
@media (prefers-reduced-motion: reduce) {
  .chev {
    transition: none;
  }
}

/* flaky/new markers in tree leaf rows (Allure parity) */
.leaf-marker {
  display: inline-flex;
  align-items: center;
  flex: none;
  margin-left: -2px;
  color: var(--color-text-muted);
}
.leaf-marker.flaky {
  /* flaky is the amber unstable family — never a broken-red (P1-4) */
  color: var(--tor-status-unstable-text);
}
.leaf-marker :deep(svg) {
  display: inline-flex;
}

/* ══ THE COMPACT TIER (fix-mobile-report, ≤640 — the one literal ══
 * The owner's density + letter + end-truncation laws:
 *  - rows go 36 → 30px, tighter right padding, the duration column
 *    narrows (ms/s read at 12px);
 *  - the icon island hides (StatusLetter's own tier rule shows the
 *    letter in the same 20px slot — one leading column);
 *  - long names clip the FRONT: direction rtl + a plaintext child
 *    puts the ellipsis LEFT and the tail (...long_name) visible —
 *    verified in-browser; the full name stays in the title.
 * Indentation itself keys on --tor-tree-indent (set by the host
 * surface), not on a width query here — the host owns the ladder. */
@media (max-width: 640px) {
  .trow {
    min-height: 30px;
    padding-right: 8px;
  }
  .trow .sicon {
    width: 16px;
  }
  .trow .sicon :deep(.preact-island) {
    display: none; /* the letter is the glyph on this tier */
  }
  .trow .ord {
    min-width: 14px;
  }
  .label,
  .trow-sub {
    direction: rtl;
    text-align: left;
  }
  .end-bidi {
    unicode-bidi: plaintext;
  }
  .dur {
    min-width: 34px;
    margin-left: 4px;
    font-size: var(--tor-text-2xs);
  }
  .statusbar {
    margin-left: 4px;
  }
  .retry-count {
    margin-left: 4px;
  }
}
</style>
