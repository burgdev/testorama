<script setup lang="ts">
/**
 * CompareEntryView (openspec fix-compare-unified, retargeted by opus
 * M1/M8): the front door of the legacy direct-compare URL —
 * /projects/:p/compare — routing every legacy ?left/?right link INTO
 * the unified shell (pure URL mapping, no fetches: the shell resolves
 * the case from the anchor's own document):
 *
 *   - CROSS-RUN links (?left&right&leftRun=A&rightRun=B, A≠B — the
 *     old history-tab "vs" links) → HISTORY mode (opus M2: the test's
 *     own attempts, case-scoped — NEVER the whole-run page). Anchor =
 *     left (the run being viewed), base = left (the attempt the user
 *     came from), target = right (#rid).
 *   - SAME-RUN links (?run=X&left&right — the matrix tab's parameter
 *     siblings, the results-list two-row pick) → MATRIX mode: anchor
 *     = left, base = left, target = right.
 *   - Everything else (one-sided, empty, ?case= default pairs) rides
 *     the direct CompareResultsView — the honest fallback for links
 *     the shell cannot host (no run context, nothing to resolve).
 *
 * The redirect mirrors the repo's redirect-component pattern
 * (ProjectHomeRedirect / ReportRedirectView) and uses router.replace:
 * the legacy URL never earns a history entry of its own.
 */
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSpaceNav } from '@/lib/spaceNav'
import CompareResultsView from './CompareResultsView.vue'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()

const project = computed(() => String(route.params.project ?? ''))

function q(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v)?.toString() ?? ''
}

/** a pair the unified shell can host: an explicit two-sided link with
 *  its run context (cross-run → history, same-run → matrix) */
const mappable = computed(() => {
  const left = q('left')
  const right = q('right')
  if (!left || !right) return null
  const run = q('run')
  const leftRun = q('leftRun')
  const rightRun = q('rightRun')
  if (run) return { mode: 'matrix' as const, run, left, right }
  if (leftRun && rightRun && leftRun !== rightRun) {
    return { mode: 'history' as const, run: leftRun, left, right }
  }
  if (leftRun && leftRun === rightRun) return { mode: 'matrix' as const, run: leftRun, left, right }
  return null
})

/** non-own query keys ride along (the back-link law: ?tab, ?nav
 *  (+ its navcol rename), ?show) */
const passthrough = computed<Record<string, string>>(() => {
  const out: Record<string, string> = {}
  for (const k of ['tab', 'nav', 'navcol', 'show']) {
    const v = q(k)
    if (v) out[k] = v
  }
  return out
})

const target = computed(() => {
  const m = mappable.value
  if (!m) return null
  return {
    name: 'compare-mode',
    params: { ...projectParams(project.value), mode: m.mode },
    query: { run: m.run, result: m.left, base: m.left, ...passthrough.value },
    hash: `#${encodeURIComponent(m.right)}`,
  }
})

// replace-redirect the moment a mappable pair is present; the direct
// view renders otherwise (and stays mounted for re-entries — a later
// push onto another legacy query re-runs this watcher)
watch(
  target,
  (t) => {
    if (t) void router.replace(t)
  },
  { immediate: true },
)
</script>

<template>
  <CompareResultsView v-if="!target" />
  <div
    v-else
    class="ce"
    role="status"
  >
    <p>Moving to the compare shell…</p>
    <p class="ce-hint">
      Run comparisons now live at
      <code>/projects/&#123;project&#125;/compare/&#123;history|matrix|defect&#125;/</code>
    </p>
  </div>
</template>

<style scoped>
.ce {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-2);
  min-height: 60vh;
  padding: var(--tor-space-6);
  text-align: center;
  color: var(--color-text-secondary);
}
.ce p {
  margin: 0;
}
.ce-hint {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 46ch;
}
.ce-hint code {
  font-size: var(--tor-text-xs);
}
</style>
