/**
 * CompareSection (openspec add-result-compare; restyled add-report-v3
 * C2 — the item-1 anatomy): one diffed section of the compare surfaces —
 * properties, steps, or error. The diff is client-side over the two
 * synthesized docs; the same design-system islands as the composed
 * detail render each side.
 *
 * The C2 restyle (the C4 critic's F1 seam): the section header is a REAL
 * disclosure in the report's section grammar (chevron + title + count
 * chip + the changed-only filter) and the body renders BODY-FIRST — an
 * identical section is a collapsed one-line row ("Properties —
 * identical on both sides") that EXPANDS to show both sides, not a dead
 * static line. Sections with nothing on either side still render not at
 * all (the non-empty-only law).
 *
 * Diff types:
 *   properties  aligned key→values grid, changed values tinted
 *   steps        recursive tree aligned by ancestry path key; added/
 *               removed/status-changed marked; identical subtrees
 *               collapsible
 *   error        message + trace side by side; identical-text detection
 *
 * Attachments are NOT a diff type anymore (C2): the attachment compare
 * is C1's AttachmentCompare primitive (pairing by name#seq, per-kind
 * surfaces) — both compare surfaces compose it directly; the legacy
 * att-row list was a second, divergent surface (the parity law: one
 * surface, never a fork).
 */
<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import type { ResultDetail, ViewerStep } from '@/api/types'
import { PreactIsland } from '@/lib/preactIsland'
import { EMPTY_VALUE } from '@/lib/format'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import { StatusLabel, TreeItemIcon } from '@allurereport/web-components/core'
import {
  nameDiffSegments,
  paramDiffRows,
  paramsDiffer,
  volatileNameMatch,
} from './compare/comparePage'
import TracebackView from './TracebackView.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = withDefaults(
  defineProps<{
    title: string
    left: ResultDetail
    right: ResultDetail
    diffType: 'properties' | 'steps' | 'error'
    /** the two sides' display names (column headers, one-sided flags).
     *  The compare page passes Base/Current; the direct-compare view
     *  keeps its URL-honest Left/Right default. */
    sideLabels?: [string, string]
    /** start-open override; undefined = auto (open when anything
     *  changed, collapsed to the identical line when nothing did) */
    open?: boolean
  }>(),
  { sideLabels: () => ['Left', 'Right'] as [string, string], open: undefined },
)

// --- properties diff -------------------------------------------------------

interface PropRow {
  key: string
  leftValues: string[]
  rightValues: string[]
  changed: boolean
  onlyLeft: boolean
  onlyRight: boolean
}

const propRows = computed<PropRow[]>(() => {
  if (props.diffType !== 'properties') return []
  const lKeys = new Set<string>()
  const rKeys = new Set<string>()
  for (const l of props.left.labels ?? []) lKeys.add(l.name)
  for (const l of props.right.labels ?? []) rKeys.add(l.name)
  for (const p of props.left.parameters ?? []) lKeys.add(p.name)
  for (const p of props.right.parameters ?? []) rKeys.add(p.name)

  const rows: PropRow[] = []
  for (const key of new Set([...lKeys, ...rKeys])) {
    const lv = (props.left.labels ?? []).filter((l) => l.name === key).map((l) => l.value)
    const rv = (props.right.labels ?? []).filter((l) => l.name === key).map((l) => l.value)
    const lp = (props.left.parameters ?? []).filter((p) => p.name === key).map((p) => String(p.value ?? ''))
    const rp = (props.right.parameters ?? []).filter((p) => p.name === key).map((p) => String(p.value ?? ''))
    const leftValues = [...lv, ...lp]
    const rightValues = [...rv, ...rp]
    const changed =
      leftValues.length !== rightValues.length ||
      leftValues.some((v, i) => v !== rightValues[i])
    rows.push({
      key,
      leftValues,
      rightValues,
      changed,
      onlyLeft: leftValues.length > 0 && rightValues.length === 0,
      onlyRight: rightValues.length > 0 && leftValues.length === 0,
    })
  }
  return rows.sort((a, b) => a.key.localeCompare(b.key))
})

// --- steps diff ------------------------------------------------------------------

interface StepDiff {
  name: string
  /** the right side's name when the volatile-token fallback paired a
   *  rename (sess-10c6 → sess-1edf): the row renders the inline name
   *  diff instead of a removed+added pair (add-compare-structure 3) */
  rightName?: string
  depth: number
  /** unique per node within the parent: name#occurrence on the LEFT
   *  side's words (+name#occurrence for right-only rows, so a same-named
   *  pair row and a right-only row can never collide) */
  key: string
  /** this node's parent key ('' at the stage root) — lets the changed-only
   *  filter walk ancestors and the collapse indicator find descendants */
  parentKey: string
  /** direct children in document order — populated from the same keyed
   *  flat list (a parent always precedes its children there), so the
   *  collapse caret and the changed-inside count read a real tree, not
   *  a depth guess */
  children: StepDiff[]
  leftStatus?: string
  rightStatus?: string
  statusChanged: boolean
  /** paired by the volatile-name fallback (same parent, same position):
   *  one renamed row, not two one-sided rows */
  renamed: boolean
  /** both sides present and the step PARAMETERS differ — the truth-gap
   *  fix (add-compare-structure 4): the API's content digest counts
   *  them, so the section diff must show them or a "content changed"
   *  pair renders with every section identical */
  paramsDiffer: boolean
  leftParams?: { name: string; value: unknown }[]
  rightParams?: { name: string; value: unknown }[]
  onlyLeft: boolean
  onlyRight: boolean
  /** a descendant changed but this node itself did not — surfaced so a
   *  collapsed/unchanged parent still signals there is something inside */
  hasChangedChild: boolean
  /** how many changed descendants live under this node (self excluded) —
   *  the collapsed caret's badge count */
  changedInside: number
}

/** one paired-or-one-sided child of a parent: `l`/`r` carry the sides'
 *  step nodes (both = a pair). */
interface StepPairing {
  l?: ViewerStep
  r?: ViewerStep
  renamed: boolean
}

const visibleStepsOf = (steps: ViewerStep[] | undefined): ViewerStep[] =>
  (steps ?? []).filter((s) => s.type !== 'attachment')

/** pair one parent's children: EXACT name first (duplicates in document
 *  order via per-name queues — never last-wins), then the volatile-name
 *  fallback over the leftovers: same parent (inherent here),
 *  order-preserving (the first unmatched left takes the first
 *  volatile-equal unmatched right), so a shifted sibling cannot hijack
 *  the pairing. Left rows keep document order; right-only rows append. */
function pairStepChildren(L: ViewerStep[], R: ViewerStep[]): StepPairing[] {
  const rightQueue = new Map<string, number[]>()
  R.forEach((r, j) => {
    const q = rightQueue.get(r.name) ?? []
    q.push(j)
    rightQueue.set(r.name, q)
  })
  const taken = new Set<number>()
  const pairs: StepPairing[] = []
  const fuzzyL: { l: ViewerStep; idx: number }[] = []
  for (const l of L) {
    const q = rightQueue.get(l.name)
    const j = q && q.length ? q.shift()! : -1
    if (j >= 0) {
      taken.add(j)
      pairs.push({ l, r: R[j], renamed: false })
    } else {
      pairs.push({ l, renamed: false })
      fuzzyL.push({ l, idx: pairs.length - 1 })
    }
  }
  const fuzzyR = R.map((r, j) => ({ r, j })).filter(({ j }) => !taken.has(j))
  for (const { l, idx } of fuzzyL) {
    const hit = fuzzyR.find(({ r, j }) => !taken.has(j) && volatileNameMatch(l.name, r.name))
    if (hit) {
      taken.add(hit.j)
      pairs[idx] = { l, r: hit.r, renamed: true }
    }
  }
  for (const { r, j } of fuzzyR) {
    if (!taken.has(j)) pairs.push({ r, renamed: false })
  }
  return pairs
}

/** recursive tree diff: rows keyed name#occurrence within their parent
 *  (the parent's own name is NOT part of a child's key, so children
 *  under a RENAMED parent still pair), one row per pairing. */
function diffStepList(
  lSteps: ViewerStep[] | undefined,
  rSteps: ViewerStep[] | undefined,
  depth: number,
  parentKey: string,
): StepDiff[] {
  const L = visibleStepsOf(lSteps)
  const R = visibleStepsOf(rSteps)
  const leftOcc = new Map<string, number>()
  const rightOcc = new Map<string, number>()
  const out: StepDiff[] = []
  for (const p of pairStepChildren(L, R)) {
    if (p.l) {
      const n = leftOcc.get(p.l.name) ?? 0
      leftOcc.set(p.l.name, n + 1)
      const key = `${parentKey}/${p.l.name}#${n}`
      out.push({
        name: p.l.name,
        rightName: p.renamed ? p.r!.name : undefined,
        depth,
        key,
        parentKey,
        children: diffStepList(p.l.steps, p.r?.steps, depth + 1, key),
        leftStatus: p.l.status,
        rightStatus: p.r?.status,
        statusChanged: !!p.r && p.l.status !== p.r.status,
        renamed: p.renamed,
        paramsDiffer: !!p.r && paramsDiffer(p.l.parameters, p.r.parameters),
        leftParams: p.l.parameters,
        rightParams: p.r?.parameters,
        onlyLeft: !p.r,
        onlyRight: false,
        hasChangedChild: false,
        changedInside: 0,
      })
    } else if (p.r) {
      const n = rightOcc.get(p.r.name) ?? 0
      rightOcc.set(p.r.name, n + 1)
      const key = `${parentKey}/+${p.r.name}#${n}`
      out.push({
        name: p.r.name,
        depth,
        key,
        parentKey,
        children: diffStepList(undefined, p.r.steps, depth + 1, key),
        rightStatus: p.r.status,
        statusChanged: false,
        renamed: false,
        paramsDiffer: false,
        onlyLeft: false,
        onlyRight: true,
        hasChangedChild: false,
        changedInside: 0,
      })
    }
  }
  return out
}

interface StageGroup {
  stage: 'setup' | 'steps' | 'teardown'
  diffs: StepDiff[]
  hasLeft: boolean
  hasRight: boolean
  changedCount: number
}

/** a step row counts as changed for every counter and filter below:
 *  status flip, one-sided, volatile rename, or a parameter change (the
 *  truth-gap law: same-vs-different must match the server's verdict) */
const stepRowChanged = (s: StepDiff) =>
  s.statusChanged || s.onlyLeft || s.onlyRight || s.renamed || s.paramsDiffer

/** flatten a stage's diff TREE back into document order (parents
 *  before children) — the section counters, the collapse walk and the
 *  identical-subtree derivation all read the flat list */
function flattenStepDiffs(rows: StepDiff[]): StepDiff[] {
  return rows.flatMap((r) => [r, ...flattenStepDiffs(r.children)])
}

/** fold the changed-descendant signal up the tree: every ancestor of
 *  a changed row carries hasChangedChild (+ the count) so the
 *  changed-first filter keeps intact root→change paths and a collapsed
 *  parent's badge counts what it hides */
function markAncestors(flat: StepDiff[]) {
  const byKey = new Map(flat.map((d) => [d.key, d]))
  for (const d of flat) {
    if (!stepRowChanged(d)) continue
    let pk = d.parentKey
    while (pk) {
      const p = byKey.get(pk)
      if (!p) break
      p.hasChangedChild = true
      p.changedInside += 1
      pk = p.parentKey
    }
  }
}

const stageGroups = computed<StageGroup[]>(() => {
  if (props.diffType !== 'steps') return []
  const groups: StageGroup[] = []
  const stages: ('setup' | 'steps' | 'teardown')[] = ['setup', 'steps', 'teardown']
  for (const key of stages) {
    const leftSteps = props.left[key] as ViewerStep[] | undefined
    const rightSteps = props.right[key] as ViewerStep[] | undefined
    if (!leftSteps?.length && !rightSteps?.length) continue
    const diffs = diffStepList(leftSteps, rightSteps, 0, key)
    const flat = flattenStepDiffs(diffs)
    markAncestors(flat)
    groups.push({
      stage: key,
      hasLeft: !!leftSteps?.length,
      hasRight: !!rightSteps?.length,
      diffs,
      // the stage counter counts every change in the stage, NESTED
      // ones included (a regressed inner step is the stage's change)
      changedCount: flat.filter(stepRowChanged).length,
    })
  }
  return groups
})

/** count total changed steps across all stage groups (nested
 *  included — the flat walk) */
const stepDiffs = computed<StepDiff[]>(() => {
  return stageGroups.value.flatMap((g) => flattenStepDiffs(g.diffs))
})

// --- error diff -------------------------------------------------------------------

const errorDiff = computed(() => {
  if (props.diffType !== 'error') return null
  const lm = props.left.error?.message ?? ''
  const rm = props.right.error?.message ?? ''
  const lt = props.left.error?.trace ?? ''
  const rt = props.right.error?.trace ?? ''
  return {
    hasLeft: !!lm || !!lt,
    hasRight: !!rm || !!rt,
    leftMessage: lm,
    rightMessage: rm,
    leftTrace: lt,
    rightTrace: rt,
    messageIdentical: lm === rm,
    traceIdentical: lt === rt,
    /** both sides present and byte-for-byte equal — the review §3:
     *  identical error content renders ONCE with "same on both
     *  sides", never twice in full */
    identical: !!(lm || lt) && !!(rm || rt) && lm === rm && lt === rt,
  }
})

// --- section visibility + the disclosure -------------------------------------------

/** PRESENCE (the non-empty-only law): anything on either side renders
 *  the section. Identical content is NOT absence — it collapses to the
 *  one-line state (the item-1 law), it does not hide. */
const hasContent = computed(() => {
  switch (props.diffType) {
    case 'properties': return propRows.value.length > 0
    case 'steps': return stepDiffs.value.length > 0
    case 'error': return !!errorDiff.value?.hasLeft || !!errorDiff.value?.hasRight
    default: return false
  }
})

const changedCount = computed(() => {
  switch (props.diffType) {
    case 'properties': return propRows.value.filter((r) => r.changed).length
    case 'steps': return stepDiffs.value.filter(stepRowChanged).length
    case 'error': {
      const e = errorDiff.value
      if (!e) return 0
      if (e.hasLeft !== e.hasRight) return 1
      return (e.messageIdentical ? 0 : 1) + (e.traceIdentical ? 0 : 1)
    }
    default: return 0
  }
})

const totalRows = computed(() => {
  switch (props.diffType) {
    case 'properties': return propRows.value.length
    case 'steps': return stepDiffs.value.length
    default: return 0
  }
})

/** identical content on both sides (present, nothing changed) — the
 *  collapsed one-line state */
const isIdentical = computed(() => hasContent.value && changedCount.value === 0)

/** the disclosure's start state: auto = open when anything changed;
 *  an identical section starts collapsed to its one-line state */
const openState = ref(props.open ?? changedCount.value > 0)
// CHANGED-FIRST (S4, the Opus review): an open section that has both
// changes and identical rows starts in the changed-only view; the
// identical rows wait behind the summary row at the body's end
const showOnlyChanged = ref(seedsChangedOnly())
watch(
  () => props.open,
  (v) => {
    if (v !== undefined) openState.value = v
  },
)
// a NEW pair swapping in re-seeds the auto state (the docs prop
// changes wholesale; changedCount moves with them)
watch(
  () => [props.left, props.right] as const,
  () => {
    if (props.open === undefined) openState.value = changedCount.value > 0
    showOnlyChanged.value = seedsChangedOnly()
    collapsedGroups.value = new Set()
    collapsedSteps.value = identicalSubtreeKeys()
  },
)

function seedsChangedOnly(): boolean {
  return changedCount.value > 0 && changedCount.value < totalRows.value
}

const bodyId = useId()
/** the fold is ALWAYS the aria-controls target (id + role + label
 *  never unbind): a dangling reference while closed is its own a11y
 *  defect. Closed folds also go INERT — 0fr + opacity alone leaves the
 *  body in the tab order and the a11y tree (the review's blocking
 *  finding); inert removes it from both in real browsers, and the
 *  attribute is the jsdom-assertable contract. */
const foldProps = computed(() => ({
  id: bodyId,
  role: 'region',
  'aria-label': `${props.title} section body`,
  inert: !openState.value || undefined,
}))

/** collapsed stage groups (by stage key) */
const collapsedGroups = ref(new Set<string>())
function toggleGroup(stage: string) {
  const next = new Set(collapsedGroups.value)
  if (next.has(stage)) next.delete(stage)
  else next.add(stage)
  collapsedGroups.value = next
}

// --- identical subtrees (auto-collapse; the review §3 steps) ----------------------

function subtreeChanges(d: StepDiff): number {
  let n = stepRowChanged(d) ? 1 : 0
  for (const c of d.children) n += subtreeChanges(c)
  return n
}
function subtreeSize(d: StepDiff): number {
  let n = 1
  for (const c of d.children) n += subtreeSize(c)
  return n
}

/** parents whose ENTIRE subtree (self included) holds no change →
 *  collapsed by default, with the hidden descendant count for the
 *  quiet "N identical steps" label (sameness is a count, not a wall) */
const identicalSubtrees = computed(() => {
  const out = new Map<string, number>()
  for (const d of stepDiffs.value) {
    if (!d.children.length) continue
    if (subtreeChanges(d) === 0) out.set(d.key, subtreeSize(d) - 1)
  }
  return out
})
function identicalSubtreeKeys(): Set<string> {
  return new Set(identicalSubtrees.value.keys())
}

/** collapsed step subtrees (by ancestry path key) — seeded with the
 *  fully identical ones; every parent remains manually collapsible. A
 *  collapsed parent keeps its row and hides every descendant (the
 *  changed-inside badge says what is hidden). Keys are path prefixes,
 *  so `key + '/'` bounds a subtree. */
const collapsedSteps = ref(identicalSubtreeKeys())
function toggleStep(key: string) {
  const next = new Set(collapsedSteps.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  collapsedSteps.value = next
}

/** the per-step "params differ" marker's open panels (by step key) —
 *  collapsed by default: the marker says WHAT moved, the panel shows
 *  the two sides' values on demand */
const paramsOpen = ref(new Set<string>())
function toggleParams(key: string) {
  const next = new Set(paramsOpen.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  paramsOpen.value = next
}

/** the inline name diff segments for a renamed step (precomputed per
 *  row so both mids always exist) */
function nameDiffOf(step: StepDiff) {
  return nameDiffSegments(step.name, step.rightName ?? step.name)
}
/** the keys hidden by subtree collapse: every descendant of a collapsed
 * key (the collapsed node itself stays visible). Computed once per
 * collapse state, not per row. */
const hiddenByCollapse = computed(() => {
  const hidden = new Set<string>()
  for (const step of stepDiffs.value) {
    if (collapsedSteps.value.has(step.parentKey)) hidden.add(step.key)
    else if (hidden.has(step.parentKey)) hidden.add(step.key)
  }
  return hidden
})
/** a stage group's visible rows: the FLAT document-order list (parents
 *  before children) under the changed-first filter, minus rows a
 *  collapsed ancestor hides — the changed-first filter keeps changed
 *  rows AND their ancestors (hasChangedChild is true exactly on
 *  ancestors of a change), so nothing orphaned */
function visibleSteps(group: StageGroup): StepDiff[] {
  const flat = flattenStepDiffs(group.diffs)
  const kept = showOnlyChanged.value ? flat.filter((s) => stepRowChanged(s) || s.hasChangedChild) : flat
  return kept.filter((s) => !hiddenByCollapse.value.has(s.key))
}

// --- the S4 summary row (one control: show / hide the identical rows) ---------------

const rowNoun = computed(() => (props.diffType === 'properties' ? 'properties' : 'steps'))
/** identical rows the changed-first view hides — MODE-INDEPENDENT (the
 *  count never changes with the toggle; only the rows do). Kept
 *  ancestors are context, never counted */
const identicalRowCount = computed(() => {
  if (props.diffType === 'properties') return propRows.value.filter((r) => !r.changed).length
  if (props.diffType === 'steps') {
    const kept = stepDiffs.value.filter((s) => stepRowChanged(s) || s.hasChangedChild)
    return stepDiffs.value.length - kept.length
  }
  return 0
})
const summaryVisible = computed(() => changedCount.value > 0 && identicalRowCount.value > 0)
</script>

<template>
  <section
    v-if="hasContent"
    class="sec"
    :class="{ open: openState, identical: isIdentical }"
    :aria-label="`${title} comparison`"
  >
    <!-- the item-1 disclosure header: chevron + title + the count chip;
         the changed-first summary lives at the body's end (S4: one
         control, not a button plus a mode) -->
    <div class="sec-head">
      <button
        type="button"
        class="sec-toggle tor-ring-inset"
        :aria-expanded="openState"
        :aria-controls="bodyId"
        :data-testid="`sec-toggle-${title.toLowerCase()}`"
        @click="openState = !openState"
      >
        <span class="sec-chev">
          <TorIcon
            name="chevron-down"
            :size="12"
          />
        </span>
        <span class="sec-title">{{ title }}</span>
        <span
          v-if="changedCount > 0"
          class="sec-changed tor-nums"
        >{{ changedCount }} changed</span>
        <span
          v-else
          class="sec-same"
        >= identical</span>
      </button>
    </div>

    <div
      class="sec-fold"
      :class="{ open: openState }"
      v-bind="foldProps"
    >
      <div class="sec-body">
        <!-- PROPERTIES: one-sided rows carry the tint + a +/− gutter
             glyph (a difference is never dimmed — the review §3) -->
        <div
          v-if="diffType === 'properties'"
          class="prop-grid"
        >
          <div class="prop-header key">
            &nbsp;
          </div>
          <div class="prop-header">
            {{ sideLabels[0] }}
          </div>
          <div class="prop-header right">
            {{ sideLabels[1] }}
          </div>
          <template
            v-for="row in showOnlyChanged ? propRows.filter((r) => r.changed) : propRows"
            :key="row.key"
          >
            <div class="prop-key">
              {{ row.key }}
            </div>
            <div
              class="prop-val left"
              :class="{ changed: row.changed }"
              :data-side-label="sideLabels[0]"
            >
              <span
                v-if="row.onlyLeft"
                class="prop-mark"
                aria-hidden="true"
              >−</span>
              <span
                v-for="v in row.leftValues"
                :key="v"
                class="prop-chip"
              >{{ v }}</span>
              <span
                v-if="!row.leftValues.length"
                class="prop-empty"
              >—</span>
            </div>
            <div
              class="prop-val right"
              :class="{ changed: row.changed }"
              :data-side-label="sideLabels[1]"
            >
              <span
                v-if="row.onlyRight"
                class="prop-mark"
                aria-hidden="true"
              >+</span>
              <span
                v-for="v in row.rightValues"
                :key="v"
                class="prop-chip"
              >{{ v }}</span>
              <span
                v-if="!row.rightValues.length"
                class="prop-empty"
              >—</span>
            </div>
          </template>
        </div>

        <!-- STEPS: identical rows read as ONE muted dot + secondary
             name (never two status pills); differences keep the hue,
             the space and the glyphs -->
        <div
          v-else-if="diffType === 'steps'"
          class="steps-grid"
        >
          <template
            v-for="group in stageGroups"
            :key="group.stage"
          >
            <button
              type="button"
              class="stage-head"
              :aria-expanded="!collapsedGroups.has(group.stage)"
              :data-testid="`stage-head-${group.stage}`"
              @click.stop="toggleGroup(group.stage)"
            >
              <span
                class="stage-chev"
                aria-hidden="true"
              ><TorIcon
                name="chevron-down"
                :size="12"
              /></span>
              <span class="stage-label">{{ group.stage === 'setup' ? 'Set up' : group.stage === 'teardown' ? 'Tear down' : 'Test body' }}</span>
              <span
                v-if="!group.hasLeft || !group.hasRight"
                class="stage-flag"
              >{{ !group.hasLeft ? `${sideLabels[1].toLowerCase()} only` : `${sideLabels[0].toLowerCase()} only` }}</span>
              <span
                v-else-if="group.changedCount === 0"
                class="stage-same"
              >= identical</span>
              <!-- collapsed subtree still signals what it hides -->
              <span
                v-if="collapsedGroups.has(group.stage) && group.changedCount > 0"
                class="stage-changed tor-nums"
              >{{ group.changedCount }} changed</span>
            </button>
            <template v-if="!collapsedGroups.has(group.stage)">
              <template
                v-for="step in visibleSteps(group)"
                :key="`${group.stage}:${step.key}`"
              >
                <div
                  class="step-row"
                  :class="{
                    'only-left': step.onlyLeft,
                    'only-right': step.onlyRight,
                    'status-changed': step.statusChanged,
                    renamed: step.renamed,
                    'has-changed-child': step.hasChangedChild && !stepRowChanged(step),
                    same: !stepRowChanged(step),
                  }"
                  :style="{ paddingLeft: `${step.depth * 16 + 12}px` }"
                  :data-key="step.key"
                  data-testid="step-row"
                >
                  <!-- the subtree caret: a REAL toggle (aria-expanded flips,
                     descendants hide, the badge counts what is inside) -->
                  <button
                    v-if="step.children.length"
                    type="button"
                    class="step-caret tor-hit-square"
                    :aria-expanded="!collapsedSteps.has(step.key)"
                    :aria-label="`${collapsedSteps.has(step.key) ? 'Expand' : 'Collapse'} step ${step.name}`"
                    :data-testid="`step-caret-${step.key}`"
                    @click.stop="toggleStep(step.key)"
                  >
                    <span
                      class="step-caret-chev"
                      aria-hidden="true"
                    ><TorIcon
                      name="chevron-down"
                      :size="12"
                    /></span>
                    <span
                      v-if="collapsedSteps.has(step.key) && step.changedInside > 0"
                      class="step-inside tor-nums"
                    >{{ step.changedInside }}</span>
                  </button>
                  <span
                    v-else
                    class="step-caret-spacer"
                    aria-hidden="true"
                  />
                  <!-- RENAMED (the volatile-token fallback paired it): the
                     inline name diff — shared prefix/suffix quiet, the
                     changed middle carries the diff hue; statuses follow
                     the changed/quiet grammar below -->
                  <template v-if="step.renamed">
                    <PreactIsland
                      v-if="step.statusChanged && step.leftStatus"
                      class="step-status"
                      :comp="StatusLabel"
                      :island-props="{ status: step.leftStatus, children: step.leftStatus }"
                      :title="`${sideLabels[0]}: ${step.leftStatus}`"
                    />
                    <PreactIsland
                      v-else
                      class="step-dot"
                      :comp="TreeItemIcon"
                      :island-props="{ status: step.leftStatus ?? step.rightStatus ?? 'unknown' }"
                      :title="`${sideLabels[0]}: ${step.leftStatus ?? 'unknown'} · ${sideLabels[1]}: ${step.rightStatus ?? 'unknown'}`"
                    />
                    <span
                      class="step-name step-name-diff"
                      :title="`renamed: ${step.name} → ${step.rightName}`"
                      data-testid="step-renamed"
                    ><span class="nd-edge">{{ nameDiffOf(step).pre }}</span><span class="nd-old">{{ nameDiffOf(step).midLeft }}</span><span class="nd-edge">{{ nameDiffOf(step).post }}</span><span
                      class="nd-arrow"
                      aria-hidden="true"
                    >→</span><span class="nd-edge">{{ nameDiffOf(step).pre }}</span><span class="nd-new">{{ nameDiffOf(step).midRight }}</span><span class="nd-edge">{{ nameDiffOf(step).post }}</span></span>
                    <PreactIsland
                      v-if="step.statusChanged && step.rightStatus"
                      class="step-status"
                      :comp="StatusLabel"
                      :island-props="{ status: step.rightStatus, children: step.rightStatus }"
                      :title="`${sideLabels[1]}: ${step.rightStatus}`"
                    />
                  </template>
                  <!-- IDENTICAL row: one muted dot, the quiet "N identical
                     steps" label when its auto-collapsed subtree hides
                     sameness -->
                  <template v-else-if="!stepRowChanged(step)">
                    <PreactIsland
                      class="step-dot"
                      :comp="TreeItemIcon"
                      :island-props="{ status: step.leftStatus ?? step.rightStatus ?? 'unknown' }"
                      :title="`${sideLabels[0]}: ${step.leftStatus ?? 'unknown'} · ${sideLabels[1]}: ${step.rightStatus ?? 'unknown'}`"
                    />
                    <span class="step-name">{{ step.name }}</span>
                    <span
                      v-if="collapsedSteps.has(step.key) && identicalSubtrees.has(step.key)"
                      class="step-samecount tor-nums"
                    >{{ identicalSubtrees.get(step.key) }} identical steps</span>
                  </template>
                  <!-- STATUS CHANGED: both statuses, the row tinted -->
                  <template v-else-if="step.statusChanged">
                    <PreactIsland
                      v-if="step.leftStatus"
                      class="step-status"
                      :comp="StatusLabel"
                      :island-props="{ status: step.leftStatus, children: step.leftStatus }"
                      :title="`${sideLabels[0]}: ${step.leftStatus}`"
                    />
                    <span
                      v-else
                      class="step-none"
                      :title="`${sideLabels[0]}: no such step`"
                    >—</span>
                    <span class="step-name">{{ step.name }}</span>
                    <PreactIsland
                      v-if="step.rightStatus"
                      class="step-status"
                      :comp="StatusLabel"
                      :island-props="{ status: step.rightStatus, children: step.rightStatus }"
                      :title="`${sideLabels[1]}: ${step.rightStatus}`"
                    />
                    <span
                      v-else
                      class="step-none"
                      :title="`${sideLabels[1]}: no such step`"
                    >—</span>
                  </template>
                  <!-- ONE-SIDED: the present side's status + the gap glyph
                     at the missing side (+ added here, − not carried over) -->
                  <template v-else-if="step.onlyLeft">
                    <PreactIsland
                      v-if="step.leftStatus"
                      class="step-status"
                      :comp="StatusLabel"
                      :island-props="{ status: step.leftStatus, children: step.leftStatus }"
                      :title="`${sideLabels[0]}: ${step.leftStatus}`"
                    />
                    <span
                      v-else
                      class="step-none"
                      :title="`${sideLabels[0]}: no such step`"
                    >—</span>
                    <span class="step-name">{{ step.name }}</span>
                    <span
                      class="step-gap"
                      :title="`not carried over to the ${sideLabels[1].toLowerCase()} side`"
                    >−</span>
                  </template>
                  <template v-else>
                    <span
                      class="step-gap"
                      :title="`added on the ${sideLabels[1].toLowerCase()} side`"
                    >+</span>
                    <span class="step-name">{{ step.name }}</span>
                    <PreactIsland
                      v-if="step.rightStatus"
                      class="step-status"
                      :comp="StatusLabel"
                      :island-props="{ status: step.rightStatus, children: step.rightStatus }"
                      :title="`${sideLabels[1]}: ${step.rightStatus}`"
                    />
                    <span
                      v-else
                      class="step-none"
                      :title="`${sideLabels[1]}: no such step`"
                    >—</span>
                  </template>
                  <!-- PARAMS DIFFER (the truth-gap fix): the marker names what
                     moved; the panel below carries the two sides' values -->
                  <button
                    v-if="step.paramsDiffer"
                    type="button"
                    class="step-params-mark"
                    :aria-expanded="paramsOpen.has(step.key)"
                    :title="`step parameters differ between ${sideLabels[0].toLowerCase()} and ${sideLabels[1].toLowerCase()}`"
                    :data-testid="`step-params-${step.key}`"
                    @click.stop="toggleParams(step.key)"
                  >
                    params differ
                  </button>
                </div>
                <!-- the expandable parameter diff panel (per changed step) -->
                <div
                  v-if="step.paramsDiffer && paramsOpen.has(step.key)"
                  class="step-params"
                  :style="{ marginLeft: `${step.depth * 16 + 28}px` }"
                  :data-testid="`step-params-panel-${step.key}`"
                >
                  <div
                    v-for="row in paramDiffRows(step.leftParams, step.rightParams)"
                    :key="row.name"
                    class="step-params-row"
                    :class="{ changed: row.changed }"
                  >
                    <span class="step-params-name tor-mono">{{ row.name }}</span>
                    <span
                      v-if="row.leftValues.length"
                      class="step-params-val tor-mono"
                    >{{ row.leftValues.join(', ') }}</span>
                    <span
                      v-else
                      class="step-params-val tor-mono"
                    ><span aria-hidden="true">{{ EMPTY_VALUE }}</span><span class="sr-only">none</span></span>
                    <span
                      class="step-params-arrow"
                      aria-hidden="true"
                    >→</span>
                    <span
                      v-if="row.rightValues.length"
                      class="step-params-val tor-mono"
                    >{{ row.rightValues.join(', ') }}</span>
                    <span
                      v-else
                      class="step-params-val tor-mono"
                    ><span aria-hidden="true">{{ EMPTY_VALUE }}</span><span class="sr-only">none</span></span>
                  </div>
                </div>
              </template>
            </template>
          </template>
        </div>

        <!-- ERROR: identical content renders ONCE with "same on both
             sides" (the review §3); a difference keeps the two columns -->
        <div
          v-else-if="diffType === 'error' && errorDiff"
          class="err-grid"
        >
          <div
            v-if="errorDiff.identical"
            class="err-once"
          >
            <p class="code-label sameline">
              same on both sides
            </p>
            <TracebackView
              :message="errorDiff.leftMessage"
              :trace="errorDiff.leftTrace"
              variant="inline"
              testid="cmp-err-both"
            />
          </div>
          <template v-else>
            <div class="err-cell">
              <p class="prop-header err-side">
                {{ sideLabels[0] }}
              </p>
              <p
                v-if="errorDiff.messageIdentical && errorDiff.leftMessage"
                class="code-label identical"
              >
                Message (identical)
              </p>
              <TracebackView
                v-if="errorDiff.leftMessage || errorDiff.leftTrace"
                :message="errorDiff.leftMessage"
                :trace="errorDiff.leftTrace"
                variant="inline"
                testid="cmp-err-left"
              />
              <p
                v-if="!errorDiff.hasLeft"
                class="prop-empty"
              >
                No error (passed/skipped)
              </p>
            </div>
            <div class="err-cell">
              <p class="prop-header err-side">
                {{ sideLabels[1] }}
              </p>
              <p
                v-if="errorDiff.messageIdentical && errorDiff.rightMessage"
                class="code-label identical"
              >
                Message (identical)
              </p>
              <TracebackView
                v-if="errorDiff.rightMessage || errorDiff.rightTrace"
                :message="errorDiff.rightMessage"
                :trace="errorDiff.rightTrace"
                variant="inline"
                testid="cmp-err-right"
              />
              <p
                v-if="!errorDiff.hasRight"
                class="prop-empty"
              >
                No error (passed/skipped)
              </p>
            </div>
          </template>
        </div>

        <!-- the S4 summary row: ONE control that shows/hides the
             identical rows the changed-first view hides. It lives INSIDE
             the fold and unmounts with a closed section (never a dead
             control over a hidden body) -->
        <button
          v-if="openState && summaryVisible"
          type="button"
          class="sec-summary tor-ring-inset"
          :aria-pressed="!showOnlyChanged"
          data-testid="sec-summary"
          @click="showOnlyChanged = !showOnlyChanged"
        >
          <TorMetaLine :items="[`${identicalRowCount} identical ${rowNoun}`, showOnlyChanged ? 'show' : 'hide']" />
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.sec {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
/* the header row: the toggle carries the disclosure grammar, the filter
   is its right-aligned sibling */
.sec-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 34px;
  padding-right: var(--tor-space-2);
}
.sec-toggle {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
  min-height: 34px;
  padding: var(--tor-space-1) var(--tor-space-2) var(--tor-space-1) var(--tor-space-1);
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.sec-toggle:hover {
  background: var(--color-row-bg-hover);
}
.sec-chev {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  color: var(--color-text-muted);
}
.sec-chev :deep(.preact-island),
.sec-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.sec:not(.open) .sec-chev :deep(svg) {
  transform: rotate(-90deg);
}
.sec-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.sec-changed {
  flex: none;
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  /* "changed" is a DIFF mark, not a status — the diff amber, never
   * the salmon broken hue (a changed chip beside real broken tests
   * must not read as broken) */
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
}
/* sameness is a muted text mark (never green — that hue is a status,
 * and "identical" must not read as passed) */
.sec-same {
  flex: none;
  font-size: var(--tor-text-min);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
/* identical sections sit quiet: the collapsed state reads as reviewed */
.sec.identical {
  border-color: var(--color-border-subtle);
}

/* the fold: grid-rows animation (0fr→1fr). Reduced motion: instant.
 * DESIGN EXCEPTION (the layout-animation ban, CollapsibleSection's
 * precedent): a fold cannot be opacity/transform-only — containment IS
 * the geometry; the fr-interpolated grid track is the least-bad fold
 * primitive, and reduced-motion collapses it to instant.
 *
 * Closed folds also go visibility:hidden — with the flip DELAYED until
 * the fold finishes closing (visibility transitions discretely, so the
 * outgoing frames stay painted) and immediate on open. Together with
 * the inert binding this takes the closed body out of the tab order
 * AND the accessibility tree; either alone covers only one half. */
.sec-fold {
  visibility: hidden;
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s linear var(--tor-motion-base);
}
.sec-fold.open {
  visibility: visible;
  grid-template-rows: 1fr;
  opacity: 1;
  transition:
    grid-template-rows var(--tor-motion-base) var(--tor-ease-out),
    opacity var(--tor-motion-base) var(--tor-ease-out),
    visibility 0s;
}
.sec-body {
  overflow: hidden;
  min-height: 0;
  min-width: 0;
  padding: 0 var(--tor-space-3) var(--tor-space-3);
}
@media (prefers-reduced-motion: reduce) {
  .sec-fold,
  .sec-fold.open,
  .sec-chev :deep(svg),
  .stage-chev :deep(svg),
  .step-caret-chev :deep(svg) {
    transition: none;
  }
}

/* properties grid: key | left | right */
.prop-grid {
  display: grid;
  grid-template-columns: minmax(96px, 140px) 1fr 1fr;
  gap: 4px 12px;
  min-width: 0;
  /* top-align the key against the first line of (wrapping) value chips —
     the label used to float to the row's vertical centre when the value
     cell wrapped to several lines */
  align-items: start;
}
.prop-header {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  padding-bottom: 4px;
}
.prop-header.right {
  padding-left: var(--tor-space-2);
  border-left: 1px solid var(--color-border-subtle);
}
.prop-header.err-side {
  margin: 0 0 4px;
}
.prop-key {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  /* match the value chip's top padding so the label baseline lines up */
  padding-top: 2px;
}
.prop-val {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
}
/* the divider between the value columns runs through EVERY row's right
 * cell (header AND values) so the two columns read as mirrored halves
 * — the header-only border left the value bands ending at unequal x */
.prop-val.right {
  padding-left: var(--tor-space-2);
  border-left: 1px solid var(--color-border-subtle);
}
.prop-val.changed {
  /* a moved value is a DIFF mark (the diff amber), not a status */
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 2px 4px;
}
/* the quiet value chip — the detail view's meta-kv grammar, not Tag
   pills (the item-1 anatomy: a quiet grid; the CELL tints on change).
   On a changed cell the chips go OPAQUE so they read as objects on the
   band, not a tint bleeding through (the C2 critic round) */
.prop-chip {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.prop-val.changed .prop-chip {
  background: var(--color-bg-raised);
  border-color: transparent;
}
/* one-sided value cells keep the tint + a gutter glyph: a difference
 * is never dimmed (the review §3 reversed the old 50% dim) */
.prop-mark {
  flex: none;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  color: var(--tor-diff-text);
  padding-top: 2px;
}
.prop-empty {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* B1B-02 (fix-b1b-musts, FABLE-DECIDED): the compact properties stack.
 * At ≤640 the side-by-side columns clipped values mid-chip with no
 * hover to reach them (touch has no hover) — the diff's values ARE the
 * surface's primary content. Each property becomes: the key, then TWO
 * full-width rows labelled BASE / CURRENT (the caller's side words,
 * read from data-side-label), wrapping anywhere — never truncating
 * mid-value. The column headers fold away (every row carries its own
 * label); the mirror-divider quits running through stacked rows. The
 * wide grid above is untouched (the awesome report has no compare
 * surface: no parity constraint, DESIGN.md is the only oracle). */
@media (max-width: 640px) {
  .prop-grid {
    grid-template-columns: 1fr;
    gap: 4px;
  }
  .prop-grid .prop-header {
    display: none;
  }
  .prop-key {
    grid-column: 1 / -1;
    white-space: normal;
    overflow-wrap: anywhere;
    padding-top: 0;
    padding-bottom: 0;
  }
  .prop-grid .prop-val {
    grid-column: 1 / -1;
  }
  .prop-val.right {
    padding-left: 0;
    border-left: 0;
  }
  .prop-val::before {
    content: attr(data-side-label);
    flex: none;
    min-width: 4.5em;
    padding-right: 6px;
    font-size: var(--tor-text-2xs);
    text-transform: uppercase;
    letter-spacing: var(--tor-tracking-caps);
    color: var(--color-text-muted);
    align-self: flex-start;
    padding-top: 2px;
  }
  .prop-grid .prop-chip {
    white-space: normal;
    overflow: visible;
    text-overflow: clip;
    overflow-wrap: anywhere;
    max-width: 100%;
  }
}

/* steps: each row shows left status | name | right status */
.steps-grid {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.step-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 28px;
  border-radius: var(--tor-radius-control);
}
/* one-sided rows carry the FULL tint (the old 50% mix made the
 * difference quieter — reversed by the review §3); the tint is the
 * DIFF amber, never a status hue */
.step-row.only-left {
  background: var(--tor-diff-bg-subtle);
}
.step-row.only-right {
  background: var(--tor-diff-bg-subtle);
}
.step-row.status-changed {
  background: var(--tor-diff-bg-subtle);
}
.step-row.renamed {
  background: var(--tor-diff-bg-subtle);
}
/* an unchanged ancestor kept for context (its subtree changed): a quiet
   left rail so the eye can trace down to the real change */
.step-row.has-changed-child {
  box-shadow: inset 2px 0 0 var(--tor-diff-border);
}
/* the subtree collapse caret — square hit area, badge inside */
.step-caret {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  width: 20px;
  height: 20px;
  border: 0;
  background: none;
  padding: 0;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.step-caret:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
/* leaves get a spacer so statuses align across depths */
.step-caret-spacer {
  flex: none;
  width: 20px;
}
/* the collapsed caret's changed-descendant count */
.step-inside {
  font-size: var(--tor-text-min);
  line-height: 1;
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 5px;
}
.step-caret-chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.step-caret-chev :deep(.preact-island),
.step-caret-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.step-caret[aria-expanded='false'] .step-caret-chev :deep(svg) {
  transform: rotate(-90deg);
}
/* the identical row's single muted dot + its quiet count */
.step-dot {
  flex: none;
  display: inline-flex;
  opacity: 0.6;
}
.step-dot :deep(.preact-island),
.step-dot :deep(svg) {
  display: inline-flex;
}
.step-row.same .step-name {
  color: var(--color-text-secondary);
}
.step-samecount {
  flex: none;
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
}
/* the one-sided gap glyph (+ added / − not carried over) at the
 * missing side — never the em dash alone; a DIFF mark, so the amber */
.step-gap {
  flex: none;
  width: 16px;
  text-align: center;
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--tor-diff-text);
}
.step-status {
  flex: none;
}
.step-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  font-family: var(--tor-font-mono);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the RENAMED row's inline name diff: shared edges quiet, the moved
 * middle carries the diff hue (a rename is a difference, not a
 * status); the arrow gives the direction (base → current) */
.step-name-diff {
  white-space: normal;
  overflow-wrap: anywhere;
}
.nd-edge {
  color: var(--color-text-secondary);
}
.nd-old {
  color: var(--tor-diff-text);
  text-decoration: line-through;
  text-decoration-thickness: 1px;
}
.nd-new {
  color: var(--tor-diff-text);
  font-weight: 600;
}
.nd-arrow {
  padding: 0 4px;
  color: var(--color-text-muted);
}
/* the params-differ marker: the amber chip names WHAT moved; the
 * panel carries the two sides' values (collapsed by default) */
.step-params-mark {
  flex: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
  color: var(--tor-diff-text);
  font: inherit;
  font-size: var(--tor-text-min);
  line-height: 16px;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  padding: 1px 8px;
  cursor: pointer;
}
.step-params-mark:hover {
  background: var(--tor-diff-border);
}
.step-params-mark[aria-expanded='true'] {
  background: var(--tor-diff-border);
  font-weight: 600;
}
.step-params {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 1px 0 3px;
  padding: 4px 8px;
  border-left: 2px solid var(--tor-diff-border);
  max-width: 88ch;
}
.step-params-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: var(--tor-text-min);
  line-height: 1.5;
  color: var(--color-text-secondary);
}
.step-params-row.changed .step-params-val {
  color: var(--color-text-primary);
}
.step-params-name {
  flex: none;
  min-width: 10ch;
  color: var(--color-text-muted);
}
.step-params-val {
  min-width: 0;
  overflow-wrap: anywhere;
}
.step-params-arrow {
  flex: none;
  color: var(--color-text-muted);
}
.stage-head {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  border: 0;
  background: none;
  padding: 4px 8px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  cursor: pointer;
  text-align: left;
}
.stage-head:hover {
  background: var(--tor-chip-bg);
}
.stage-label {
  min-width: 0;
}
.stage-flag {
  font-size: var(--tor-text-min);
  color: var(--tor-diff-text);
}
.stage-caret {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.stage-chev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-muted);
}
.stage-chev :deep(.preact-island),
.stage-chev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.stage-head[aria-expanded='false'] .stage-chev :deep(svg) {
  transform: rotate(-90deg);
}
.stage-same {
  font-size: var(--tor-text-min);
  text-transform: none;
  letter-spacing: normal;
  color: var(--color-text-muted);
}
/* the S4 summary row: the ONE changed-first control — quiet, full-row,
 * at the body's end where the hidden identical rows would sit */
.sec-summary {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  margin-top: var(--tor-space-2);
  padding: 4px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.sec-summary:hover {
  background: var(--color-row-bg-hover);
  color: var(--color-text-secondary);
}
.sec-summary[aria-pressed='true'] {
  color: var(--color-text-secondary);
}
/* a collapsed stage group still advertises what it hides */
.stage-changed {
  font-size: var(--tor-text-min);
  text-transform: none;
  letter-spacing: normal;
  color: var(--tor-diff-text);
  background: var(--tor-diff-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
}
.step-none {
  flex: none;
  width: 16px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  text-align: center;
}

/* error side by side */
.err-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0;
}
.err-cell {
  min-width: 0;
  padding: 0 var(--tor-space-2);
}
.err-cell:first-child {
  border-right: 1px solid var(--color-border-subtle);
}
.err-cell:last-child {
  padding-left: var(--tor-space-3);
}
.err-cell .err-side {
  color: var(--color-text-muted);
}
.code-label {
  margin: 0 0 4px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.code-label.identical {
  color: var(--color-status-passed-text);
}
/* the identical error's single render spans both columns */
.err-once {
  grid-column: 1 / -1;
  min-width: 0;
  padding: 0 var(--tor-space-2);
}
.code-label.sameline {
  color: var(--color-text-muted);
}
/* fix-touch-floors, lot 2: the section's and the stage's heads and the
 * summary are controls (R10, X). The caret wears the square: a step row
 * with one stands 44, and the square stands above the status icon beside
 * it, which is no control (R3 is about neighbours one can press) */
@media (pointer: coarse) {
  .sec-head,
  .sec-toggle,
  .sec-summary,
  .stage-head,
  .step-row:has(.step-caret) {
    min-height: 44px;
  }
  .step-caret {
    z-index: 1;
  }
}
</style>
