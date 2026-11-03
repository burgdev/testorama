/**
 * CompareSection (openspec add-result-compare): one diffed section of
 * the compare view — properties, steps, error, or attachments. The diff
 * is client-side over the two synthesized docs; the same design-system
 * islands as ComposedResultDetail render each side.
 *
 * Diff types:
 *   properties  aligned key→values grid, changed values tinted
 *   steps        recursive tree aligned by (name, depth); added/removed/
 *               status-changed marked; identical subtrees collapsible
 *   error        message + trace side by side; identical-text detection
 *   attachments  by name, flagged if only on one side
 */
<script setup lang="ts">
import { computed, ref } from 'vue'
import type { ResultDetail, ViewerAttachmentLink, ViewerStep } from '@/api/types'
import { PreactIsland } from '@/lib/preactIsland'
import { StatusLabel, Tag } from '@allurereport/web-components/core'
import { CodeViewer } from '@allurereport/web-components/CodeViewer'

const props = defineProps<{
  title: string
  left: ResultDetail
  right: ResultDetail
  diffType: 'properties' | 'steps' | 'error' | 'attachments'
}>()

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
  return rows
})

// --- steps diff ------------------------------------------------------------------

interface StepDiff {
  name: string
  depth: number
  /** full ancestry path key — parent chain of name#occurrence segments;
   *  unique per node, so duplicate names across different parents never
   *  collide (the depth:name:seq key used to) */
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
  onlyLeft: boolean
  onlyRight: boolean
  /** a descendant changed but this node itself did not — surfaced so a
   *  collapsed/unchanged parent still signals there is something inside */
  hasChangedChild: boolean
  /** how many changed descendants live under this node (self excluded) —
   *  the collapsed caret's badge count */
  changedInside: number
}

interface FlatStep {
  name: string
  depth: number
  status?: string
  key: string
  parentKey: string
}

/** flatten a step tree into nodes carrying a full ancestry path key: each
 * segment is name#occurrence (occurrence = the Nth same-named sibling), so
 * duplicate names (loops/retries) align in order AND siblings under
 * different parents never collide. */
function flattenSteps(steps: ViewerStep[] | undefined, depth: number, parentKey: string, out: FlatStep[]) {
  const nameCount = new Map<string, number>()
  for (const s of steps ?? []) {
    if (s.type === 'attachment') continue
    const n = nameCount.get(s.name) ?? 0
    nameCount.set(s.name, n + 1)
    const key = `${parentKey}/${s.name}#${n}`
    out.push({ name: s.name, depth, status: s.status, key, parentKey })
    flattenSteps(s.steps, depth + 1, key, out)
  }
}

/** ordered diff: match by the ancestry path key (duplicates in order). */
function diffStepsOrdered(leftFlat: FlatStep[], rightFlat: FlatStep[]): StepDiff[] {
  const rightByKey = new Map(rightFlat.map((s) => [s.key, s]))
  const out: StepDiff[] = []
  const seen = new Set<string>()

  for (const l of leftFlat) {
    seen.add(l.key)
    const r = rightByKey.get(l.key)
    out.push({
      name: l.name,
      depth: l.depth,
      key: l.key,
      parentKey: l.parentKey,
      children: [],
      leftStatus: l.status,
      rightStatus: r?.status,
      statusChanged: !!r && l.status !== r.status,
      onlyLeft: !r,
      onlyRight: false,
      hasChangedChild: false,
      changedInside: 0,
    })
  }
  for (const r of rightFlat) {
    if (!seen.has(r.key)) {
      out.push({
        name: r.name,
        depth: r.depth,
        key: r.key,
        parentKey: r.parentKey,
        children: [],
        leftStatus: undefined,
        rightStatus: r.status,
        statusChanged: false,
        onlyLeft: false,
        onlyRight: true,
        hasChangedChild: false,
        changedInside: 0,
      })
    }
  }
  // mark every ancestor of a changed node with hasChangedChild so a
  // collapsed/unchanged parent still signals there is a change inside,
  // then assemble the parent→children tree (out is document order, so a
  // node's parent has always been seen before it) and fold each node's
  // changed-descendant count up the tree
  const byKey = new Map(out.map((d) => [d.key, d]))
  const selfChanged = (d: StepDiff) => d.statusChanged || d.onlyLeft || d.onlyRight
  for (const d of out) {
    const parent = d.parentKey ? byKey.get(d.parentKey) : undefined
    if (parent) parent.children.push(d)
    if (!selfChanged(d)) continue
    let pk = d.parentKey
    while (pk) {
      const p = byKey.get(pk)
      if (!p) break
      p.hasChangedChild = true
      p.changedInside += 1
      pk = p.parentKey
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

const stageGroups = computed<StageGroup[]>(() => {
  if (props.diffType !== 'steps') return []
  const groups: StageGroup[] = []
  const stages: ('setup' | 'steps' | 'teardown')[] = ['setup', 'steps', 'teardown']
  for (const key of stages) {
    const leftSteps = props.left[key] as ViewerStep[] | undefined
    const rightSteps = props.right[key] as ViewerStep[] | undefined
    if (!leftSteps?.length && !rightSteps?.length) continue
    const leftFlat: FlatStep[] = []
    const rightFlat: FlatStep[] = []
    flattenSteps(leftSteps, 0, key, leftFlat)
    flattenSteps(rightSteps, 0, key, rightFlat)
    const diffs = diffStepsOrdered(leftFlat, rightFlat)
    groups.push({
      stage: key,
      hasLeft: !!leftSteps?.length,
      hasRight: !!rightSteps?.length,
      diffs,
      changedCount: diffs.filter((s) => s.statusChanged || s.onlyLeft || s.onlyRight).length,
    })
  }
  return groups
})

/** count total changed steps across all stage groups */
const stepDiffs = computed<StepDiff[]>(() => {
  return stageGroups.value.flatMap((g) => g.diffs)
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
  }
})

// --- attachments diff -------------------------------------------------------------

interface AttDiff {
  name: string
  seq: number
  left?: ViewerAttachmentLink
  right?: ViewerAttachmentLink
  onlyLeft: boolean
  onlyRight: boolean
  /** both present, blob hashes differ → content genuinely changed */
  contentChanged: boolean
  /** both present, blob hashes equal → bit-for-bit identical content */
  identical: boolean
}

/** index each attachment by its occurrence within its name (document
 *  order) so duplicate names pair in order rather than last-wins. */
function indexByName(links: ViewerAttachmentLink[]): { link: ViewerAttachmentLink; name: string; seq: number }[] {
  const seen = new Map<string, number>()
  return links.map((link) => {
    const n = seen.get(link.name) ?? 0
    seen.set(link.name, n + 1)
    return { link, name: link.name, seq: n }
  })
}

const attDiffs = computed<AttDiff[]>(() => {
  if (props.diffType !== 'attachments') return []
  // link.id IS the blob content hash (synthesize_result.go), so content
  // identity is honest here — equal id = identical bytes, no size-guess.
  const left = indexByName((props.left.attachments ?? []).map((a) => a.link))
  const right = indexByName((props.right.attachments ?? []).map((a) => a.link))
  const rByKey = new Map(right.map((x) => [`${x.name}:${x.seq}`, x.link]))
  const seen = new Set<string>()
  const rows: AttDiff[] = []
  for (const x of left) {
    const key = `${x.name}:${x.seq}`
    seen.add(key)
    const r = rByKey.get(key)
    rows.push({
      name: x.name,
      seq: x.seq,
      left: x.link,
      right: r,
      onlyLeft: !r,
      onlyRight: false,
      contentChanged: !!r && x.link.id !== r.id,
      identical: !!r && x.link.id === r.id,
    })
  }
  for (const x of right) {
    const key = `${x.name}:${x.seq}`
    if (!seen.has(key)) {
      rows.push({
        name: x.name,
        seq: x.seq,
        left: undefined,
        right: x.link,
        onlyLeft: false,
        onlyRight: true,
        contentChanged: false,
        identical: false,
      })
    }
  }
  return rows
})

// --- section visibility ------------------------------------------------------------

const hasContent = computed(() => {
  switch (props.diffType) {
    case 'properties': return propRows.value.some((r) => r.changed)
    case 'steps': return stepDiffs.value.length > 0
    case 'error': return errorDiff.value?.hasLeft || errorDiff.value?.hasRight
    case 'attachments': return attDiffs.value.length > 0
    default: return false
  }
})

const showOnlyChanged = ref(false)
/** collapsed stage groups (by stage key) */
const collapsedGroups = ref(new Set<string>())
function toggleGroup(stage: string) {
  const next = new Set(collapsedGroups.value)
  if (next.has(stage)) next.delete(stage)
  else next.add(stage)
  collapsedGroups.value = next
}

/** collapsed step subtrees (by ancestry path key) — every parent is
 *  collapsible, changed or not; a collapsed parent keeps its row and
 *  hides every descendant (the changed-inside badge says what is
 *  hidden). Keys are path prefixes, so `key + '/'` bounds a subtree. */
const collapsedSteps = ref(new Set<string>())
function toggleStep(key: string) {
  const next = new Set(collapsedSteps.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  collapsedSteps.value = next
}
/** the keys hidden by subtree collapse: every descendant of a collapsed
 *  key (the collapsed node itself stays visible). Computed once per
 *  collapse state, not per row. */
const hiddenByCollapse = computed(() => {
  const hidden = new Set<string>()
  for (const step of stepDiffs.value) {
    if (collapsedSteps.value.has(step.parentKey)) hidden.add(step.key)
    else if (hidden.has(step.parentKey)) hidden.add(step.key)
  }
  return hidden
})
/** a stage group's visible rows: the changed-only filter, minus rows a
 *  collapsed ancestor hides */
function visibleSteps(group: StageGroup): StepDiff[] {
  return filterSteps(group.diffs).filter((s) => !hiddenByCollapse.value.has(s.key))
}
const hasFilterableDiff = computed(() => changedCount.value > 0 && changedCount.value < totalRows.value)
const totalRows = computed(() => {
  switch (props.diffType) {
    case 'properties': return propRows.value.length
    case 'steps': return stepDiffs.value.length
    case 'attachments': return attDiffs.value.length
    default: return 0
  }
})

/** filter: keep changed steps AND their ancestors (depth context
 *  preserved) — hasChangedChild is true exactly on ancestors of a change,
 *  so the kept rows form intact root→change paths, nothing orphaned. */
function filterSteps(diffs: StepDiff[]): StepDiff[] {
  if (!showOnlyChanged.value) return diffs
  return diffs.filter((s) => s.statusChanged || s.onlyLeft || s.onlyRight || s.hasChangedChild)
}
const changedCount = computed(() => {
  switch (props.diffType) {
    case 'properties': return propRows.value.filter((r) => r.changed).length
    case 'steps': return stepDiffs.value.filter((s) => s.statusChanged || s.onlyLeft || s.onlyRight).length
    case 'error': {
      const e = errorDiff.value
      if (!e) return 0
      if (e.hasLeft !== e.hasRight) return 1
      return (e.messageIdentical ? 0 : 1) + (e.traceIdentical ? 0 : 1)
    }
    case 'attachments': return attDiffs.value.filter((a) => a.onlyLeft || a.onlyRight || a.contentChanged).length
    default: return 0
  }
})
</script>

<template>
  <section
    v-if="hasContent"
    class="sec"
    :aria-label="`${title} comparison`"
  >
    <div class="sec-head">
      <span class="sec-title">{{ title }}</span>
      <span
        v-if="changedCount > 0"
        class="sec-changed tor-nums"
      >{{ changedCount }} changed</span>
      <span
        v-else
        class="sec-same"
      >identical</span>
      <button
        v-if="hasFilterableDiff"
        type="button"
        class="sec-filter"
        :aria-pressed="showOnlyChanged"
        @click="showOnlyChanged = !showOnlyChanged"
      >
        {{ showOnlyChanged ? 'show all' : 'show changed only' }}
      </button>
    </div>

    <!-- PROPERTIES -->
    <div
      v-if="diffType === 'properties'"
      class="sec-body"
    >
      <div class="prop-grid">
        <div class="prop-header left">
          Left
        </div>
        <div class="prop-header right">
          Right
        </div>
        <template
          v-for="row in showOnlyChanged ? propRows.filter((r) => r.changed) : propRows"
          :key="row.key"
        >
          <div class="prop-key">
            {{ row.key }}
          </div>
          <div
            class="prop-val"
            :class="{ changed: row.changed, dim: row.onlyLeft }"
          >
            <PreactIsland
              v-for="v in row.leftValues"
              :key="v"
              :comp="Tag"
              :island-props="{ skin: row.changed ? 'warning-light' : 'neutral', children: v }"
            />
            <span
              v-if="!row.leftValues.length"
              class="prop-empty"
            >—</span>
          </div>
          <div
            class="prop-val"
            :class="{ changed: row.changed, dim: row.onlyRight }"
          >
            <PreactIsland
              v-for="v in row.rightValues"
              :key="v"
              :comp="Tag"
              :island-props="{ skin: row.changed ? 'warning-light' : 'neutral', children: v }"
            />
            <span
              v-if="!row.rightValues.length"
              class="prop-empty"
            >—</span>
          </div>
        </template>
      </div>
    </div>

    <!-- STEPS -->
    <div
      v-else-if="diffType === 'steps'"
      class="sec-body"
    >
      <div class="steps-grid">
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
            <span class="stage-label">{{ group.stage === 'setup' ? 'Set up' : group.stage === 'teardown' ? 'Tear down' : 'Test body' }}</span>
            <span
              v-if="!group.hasLeft || !group.hasRight"
              class="stage-flag"
            >{{ !group.hasLeft ? 'right only' : 'left only' }}</span>
            <!-- collapsed subtree still signals what it hides -->
            <span
              v-if="collapsedGroups.has(group.stage) && group.changedCount > 0"
              class="stage-changed tor-nums"
            >{{ group.changedCount }} changed</span>
            <span class="stage-caret">{{ collapsedGroups.has(group.stage) ? '▸' : '▾' }}</span>
          </button>
          <template v-if="!collapsedGroups.has(group.stage)">
            <div
              v-for="step in visibleSteps(group)"
              :key="`${group.stage}:${step.key}`"
              class="step-row"
              :class="{
                'only-left': step.onlyLeft,
                'only-right': step.onlyRight,
                'status-changed': step.statusChanged,
                'has-changed-child': step.hasChangedChild && !step.statusChanged && !step.onlyLeft && !step.onlyRight,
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
                class="step-caret"
                :aria-expanded="!collapsedSteps.has(step.key)"
                :aria-label="`${collapsedSteps.has(step.key) ? 'Expand' : 'Collapse'} step ${step.name}`"
                :data-testid="`step-caret-${step.key}`"
                @click.stop="toggleStep(step.key)"
              >
                <span aria-hidden="true">{{ collapsedSteps.has(step.key) ? '▸' : '▾' }}</span>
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
              <PreactIsland
                v-if="step.leftStatus"
                :comp="StatusLabel"
                :island-props="{ status: step.leftStatus, children: step.leftStatus }"
              />
              <span
                v-else
                class="step-none"
              >—</span>
              <span class="step-name">{{ step.name }}</span>
              <PreactIsland
                v-if="step.rightStatus"
                :comp="StatusLabel"
                :island-props="{ status: step.rightStatus, children: step.rightStatus }"
              />
              <span
                v-else
                class="step-none"
              >—</span>
            </div>
          </template>
        </template>
      </div>
    </div>

    <!-- ERROR -->
    <div
      v-else-if="diffType === 'error' && errorDiff"
      class="sec-body"
    >
      <div class="err-grid">
        <div class="err-cell">
          <p
            v-if="errorDiff.leftMessage"
            class="code-label"
            :class="{ identical: errorDiff.messageIdentical }"
          >
            Message{{ errorDiff.messageIdentical ? ' (identical)' : '' }}
          </p>
          <PreactIsland
            v-if="errorDiff.leftMessage"
            :comp="CodeViewer"
            :island-props="{ code: errorDiff.leftMessage }"
          />
          <p
            v-if="errorDiff.leftTrace"
            class="code-label"
            :class="{ identical: errorDiff.traceIdentical }"
          >
            Trace{{ errorDiff.traceIdentical ? ' (identical)' : '' }}
          </p>
          <PreactIsland
            v-if="errorDiff.leftTrace"
            :comp="CodeViewer"
            :island-props="{ code: errorDiff.leftTrace }"
          />
          <p
            v-if="!errorDiff.hasLeft"
            class="prop-empty"
          >
            No error (passed/skipped)
          </p>
        </div>
        <div class="err-cell">
          <p
            v-if="errorDiff.rightMessage"
            class="code-label"
            :class="{ identical: errorDiff.messageIdentical }"
          >
            Message{{ errorDiff.messageIdentical ? ' (identical)' : '' }}
          </p>
          <PreactIsland
            v-if="errorDiff.rightMessage"
            :comp="CodeViewer"
            :island-props="{ code: errorDiff.rightMessage }"
          />
          <p
            v-if="errorDiff.rightTrace"
            class="code-label"
            :class="{ identical: errorDiff.traceIdentical }"
          >
            Trace{{ errorDiff.traceIdentical ? ' (identical)' : '' }}
          </p>
          <PreactIsland
            v-if="errorDiff.rightTrace"
            :comp="CodeViewer"
            :island-props="{ code: errorDiff.rightTrace }"
          />
          <p
            v-if="!errorDiff.hasRight"
            class="prop-empty"
          >
            No error (passed/skipped)
          </p>
        </div>
      </div>
    </div>

    <!-- ATTACHMENTS -->
    <div
      v-else-if="diffType === 'attachments'"
      class="sec-body"
    >
      <div
        v-for="att in showOnlyChanged ? attDiffs.filter((a) => a.onlyLeft || a.onlyRight || a.contentChanged) : attDiffs"
        :key="`${att.name}:${att.seq}`"
        class="att-row"
        :class="{ 'only-left': att.onlyLeft, 'only-right': att.onlyRight, 'content-changed': att.contentChanged }"
        :data-att="`${att.name}:${att.seq}`"
      >
        <span class="att-side left">{{ att.left ? '✓' : '—' }}</span>
        <span class="att-name">{{ att.name }}</span>
        <span class="att-side right">{{ att.right ? '✓' : '—' }}</span>
        <span
          v-if="att.contentChanged"
          class="att-flag"
          title="blob content hashes differ"
        >content differs</span>
        <span
          v-else-if="att.identical"
          class="att-flag same"
          title="identical blob content (same hash)"
        >identical</span>
        <span
          v-if="att.onlyLeft"
          class="att-flag"
        >left only</span>
        <span
          v-if="att.onlyRight"
          class="att-flag"
        >right only</span>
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
.sec-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: default;
}
.sec-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.sec-changed {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-radius: 8px;
  padding: 1px 8px;
}
.sec-same {
  font-size: 10px;
  color: var(--color-status-passed-text);
}
.sec-body {
  padding: 0 var(--tor-space-3) var(--tor-space-3);
  min-width: 0;
}

/* properties grid: key | left | right */
.prop-grid {
  display: grid;
  grid-template-columns: 120px 1fr 1fr;
  gap: 4px 12px;
  min-width: 0;
  /* top-align the key against the first line of (wrapping) value pills —
     the label used to float to the row's vertical centre when the value
     cell wrapped to several lines */
  align-items: start;
}
.prop-header {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding-bottom: 4px;
}
.prop-header.right {
  padding-left: var(--tor-space-2);
}
.prop-key {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  /* match the Tag pill's top padding so the label baseline lines up with
     the first row of value pills */
  padding-top: 2px;
}
.prop-val {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
}
.prop-val.changed {
  background: var(--color-status-broken-bg-subtle);
  border-radius: 4px;
  padding: 2px 4px;
}
.prop-val.dim {
  opacity: 0.5;
}
.prop-empty {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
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
  border-radius: 4px;
}
.step-row.only-left {
  background: color-mix(in oklab, var(--color-status-broken-bg-subtle) 50%, transparent);
}
.step-row.only-right {
  background: color-mix(in oklab, var(--color-status-broken-bg-subtle) 50%, transparent);
}
.step-row.status-changed {
  background: var(--color-status-broken-bg-subtle);
}
/* an unchanged ancestor kept for context (its subtree changed): a quiet
   left rail so the eye can trace down to the real change */
.step-row.has-changed-child {
  box-shadow: inset 2px 0 0 var(--color-status-broken-bg-subtle);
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
  font-size: 10px;
  cursor: pointer;
}
.step-caret:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
.step-caret:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* leaves get a spacer so statuses align across depths */
.step-caret-spacer {
  flex: none;
  width: 20px;
}
/* the collapsed caret's changed-descendant count */
.step-inside {
  font-size: 10px;
  line-height: 1;
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-radius: 8px;
  padding: 1px 5px;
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
  letter-spacing: 0.06em;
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
  font-size: 10px;
  color: var(--color-status-broken-text);
}
.stage-caret {
  font-size: 10px;
  color: var(--color-text-muted);
}
.sec-filter {
  font-size: 10px;
  color: var(--color-link-text);
  text-transform: none;
  letter-spacing: normal;
  margin-left: auto;
  border: 0;
  background: none;
  font-family: inherit;
  padding: 2px 4px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.sec-filter:hover {
  color: var(--color-link-text-hover);
  background: var(--tor-chip-bg);
}
.sec-filter[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
}
.sec-filter:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* a collapsed stage group still advertises what it hides */
.stage-changed {
  font-size: 10px;
  text-transform: none;
  letter-spacing: normal;
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-radius: 8px;
  padding: 1px 8px;
}
.step-none {
  flex: none;
  width: 16px;
  color: var(--color-text-muted);
  font-size: 10px;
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
.code-label {
  margin: 0 0 4px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.code-label.identical {
  color: var(--color-status-passed-text);
}

/* attachments */
.att-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 28px;
  border-radius: 4px;
  padding: 2px 4px;
}
.att-row.only-left,
.att-row.only-right {
  background: var(--color-status-broken-bg-subtle);
}
.att-side {
  flex: none;
  width: 16px;
  text-align: center;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.att-name {
  flex: 1;
  min-width: 0;
  font-size: var(--tor-text-xs);
  font-family: var(--tor-font-mono);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.att-flag {
  flex: none;
  font-size: 10px;
  color: var(--color-status-broken-text);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.att-flag.same {
  color: var(--color-status-passed-text);
}
</style>
