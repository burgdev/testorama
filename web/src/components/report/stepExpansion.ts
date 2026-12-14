/**
 * Step-tree expansion — a port of the vendored awesome semantics
 * (@allurereport/web-awesome TrSteps/stepTreeExpansion.ts +
 * web-commons treeSubtreeToggle.js), read from the actual source in
 * node_modules (user order: "make sure test steps open exactly as in
 * allure awesome. Check their code.").
 *
 * Policy (their default, `expand_failed_only`): a step is OPENED BY
 * DEFAULT when its status is failed/broken OR ANY descendant is — so the
 * full path to a failure reveals itself. Everything else starts closed.
 *
 * The stage's SUBTREE control (the ghost IconButton beside the stage
 * header — fix-report-stage-toggle R2) cycles a TRI-STATE (their
 * getNextSubtreeToggleState):
 *   collapsed-all → first-level-only → all|none (alternating, remembered)
 *   expanded-all  → first-level-only
 * The stage HEADER is a plain boolean over its section alone (R1) and
 * never drives the cycle: opening or closing the section writes nothing
 * here, so the store keeps the reader's place across both. The ghost
 * opens a closed section (so its act is seen) and never closes one.
 *
 * Expansion state is PER-RESULT (keyed by the result's uid) and survives
 * switching to another result and back — a module store, not component
 * state, so unmounting the detail view keeps the user's place.
 */
import type { ViewerStep } from '@/api/types'
import { reactive, ref } from 'vue'

const FAILED = new Set(['failed', 'broken'])

export function isFailedStatus(status?: string): boolean {
  return FAILED.has(status ?? '')
}

/** any step (or error child) in the subtree failed — recursive */
export function hasFailedContext(steps: ViewerStep[]): boolean {
  return steps.some((s) => {
    if (s.type === 'attachment') return false
    return isFailedStatus(s.status) || hasFailedContext(s.steps ?? [])
  })
}

/** Awesome's hasStepContent: expandable only when it has something to show */
export function hasStepContent(step: ViewerStep): boolean {
  const children = (step.steps ?? []).filter((s) => s.type !== 'attachment')
  const sw = step as ViewerStep & { message?: string; trace?: string }
  const inlineError = Boolean(sw.message || sw.trace)
  return children.length > 0 || (step.parameters?.length ?? 0) > 0 || inlineError
}

/** the expand_failed_only policy: failed status OR failed subtree context */
export function openedByDefault(step: ViewerStep): boolean {
  if (!hasStepContent(step)) return false
  return isFailedStatus(step.status) || hasFailedContext(step.steps ?? [])
}

export function stepKey(step: ViewerStep, index: number): string {
  return step.stepId || `${index}:${step.name}`
}

/** one expandable node in a subtree (Awesome's collectExpandableStepNodes) */
export interface ExpandableNode {
  key: string
  openedByDefault: boolean
  isRoot: boolean
}

/** the test-level error item's node key — Awesome's own id for the
 * synthetic error step (`__test-error__:{resultId}`; our store is already
 * per-result, so the bare key suffices). The error item is a ROOT node
 * of the body stage: opened by default when failed (their Mr(policy,
 * failed) under the default expand_failed_only policy). */
export const TEST_ERROR_KEY = '__test-error__'

export function collectExpandable(steps: ViewerStep[], isRoot = true): ExpandableNode[] {
  const out: ExpandableNode[] = []
  steps.forEach((s, i) => {
    if (s.type === 'attachment') return
    if (hasStepContent(s)) {
      out.push({ key: stepKey(s, i), openedByDefault: openedByDefault(s), isRoot })
    }
    out.push(...collectExpandable(s.steps ?? [], false))
  })
  return out
}

// --- the per-result store -----------------------------------------------------------

interface ResultExpansion {
  open: Map<string, boolean>
  /** the stage-level tri-state memory ('all' | 'none' | null) — Awesome's
   * lastSubtreeToggle: from first-level-only, the toggle alternates */
  lastStageToggle: Map<string, 'all' | 'none'>
}

const STORE = new Map<string, ResultExpansion>()

/** SHARED-FIXTURE VISIBILITY (fix-report-steps, the owner's "maybe even
 * enable/disable this"): session-scoped, NOT per-result — hiding shared
 * fixtures is a reading preference about a whole report session, not a
 * per-test expansion decision (re-toggling it on every test would be
 * the annoyance). Default: VISIBLE (faded + noted). */
export const sharedFixturesHidden = ref(false)

/** reactive: Map mutations made here must re-render the step rows —
 * plain Maps are invisible to Vue's dependency tracking */
function forResult(resultUid: string): ResultExpansion {
  let r = STORE.get(resultUid)
  if (!r) {
    r = reactive({ open: new Map<string, boolean>(), lastStageToggle: new Map<string, 'all' | 'none'>() })
    STORE.set(resultUid, r)
  }
  return r
}

/** a bound view over one result's expansion state */
export function expansionOf(resultUid: string) {
  const r = forResult(resultUid)
  return {
    /** a node's open state: an explicit toggle wins; otherwise ROOTS
     * default OPEN (the measured oracle default — the vendored dist
     * renders the body as first-level-only on a fresh load: every root
     * row open regardless of status, nested rows closed) and non-roots
     * fall back to the expand_failed_only policy */
    isOpen(step: ViewerStep, index: number, isRoot = false): boolean {
      return r.open.get(stepKey(step, index)) ?? (isRoot || openedByDefault(step))
    },
    toggle(step: ViewerStep, index: number): void {
      const key = stepKey(step, index)
      r.open.set(key, !this.isOpen(step, index))
    },
    /** the test-level error item (item 12): a root node of the body
     * stage, open by default — toggled through the same store so its
     * state survives result switches and rides the stage tri-state */
    errorItemOpen(): boolean {
      return r.open.get(TEST_ERROR_KEY) ?? true
    },
    toggleErrorItem(): void {
      r.open.set(TEST_ERROR_KEY, !this.errorItemOpen())
    },
    /** apply a stage-level toggle state to the whole subtree (their
     * applySubtreeToggleState): 'first' = roots only (incl. the error
     * item when the stage is the body), honoring each root's
     * openedByDefault; 'all'/'none' = every expandable node */
    applyStage(stageId: string, steps: ViewerStep[], state: 'first' | 'all' | 'none'): void {
      const nodes = collectExpandable(steps)
      for (const n of nodes) {
        if (state === 'first') {
          r.open.set(n.key, n.isRoot)
        } else {
          r.open.set(n.key, state === 'all')
        }
      }
      // the error item is collected into the SAME node list by Awesome
      // (their Er(): "error"-typed body items join the expandable set) —
      // 'first'/'all' open it (a root), 'none' closes it
      if (stageId === 'body') {
        r.open.set(TEST_ERROR_KEY, state !== 'none')
      }
      if (state !== 'first') r.lastStageToggle.set(stageId, state)
    },
    /** their resolveNextSubtreeToggleState — the tri-state cycle */
    nextStageState(stageId: string, steps: ViewerStep[]): 'first' | 'all' | 'none' {
      const nodes = collectExpandable(steps)
      const root = nodes.find((n) => n.isRoot)
      if (!root || !nodes.length) return 'first'
      // the fallback mirrors isOpen: roots default open (the oracle's
      // first-level-only default), non-roots honor expand_failed_only
      const isOpen = (n: ExpandableNode) => r.open.get(n.key) ?? (n.isRoot || n.openedByDefault)
      const collapsedAll = !isOpen(root)
      const firstLevelOnly =
        isOpen(root) && nodes.filter((n) => !n.isRoot).every((n) => !isOpen(n))
      const expandedAll = nodes.every((n) => isOpen(n))
      const onlyLeaves = nodes.every((n) => n.isRoot)
      const last = r.lastStageToggle.get(stageId) ?? null
      if (onlyLeaves) return collapsedAll ? 'all' : 'none'
      if (collapsedAll) return 'first'
      if (firstLevelOnly) return last === 'all' ? 'none' : 'all'
      if (expandedAll) return 'first'
      return 'all'
    },
    /** forget one result's state (detail view unmount is NOT a forget —
     * the state survives switching results and back) */
    drop(resultUidToDrop: string): void {
      STORE.delete(resultUidToDrop)
    },
  }
}
