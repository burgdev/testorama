<script setup lang="ts">
/**
 * CompareEntryView (openspec add-report-v3, C7): the front door of the
 * legacy direct-compare URL — /projects/:p/compare — implementing the
 * redirect ruling for the run-pairing compare page (the spec's "the
 * old /projects/:p/compare?left&right redirects in", refined by the
 * C5+C6 critic's F3 analysis):
 *
 *   - CROSS-RUN links (?left&right&leftRun=A&rightRun=B, A≠B) map
 *     cleanly and REDIRECT IN: current=A (the viewed run — the link
 *     generator's left), base=B, #caseId via ONE
 *     id=={rid} document lookup on the CURRENT side (the page is
 *     hosted on the current run; the history tab's "vs" links — the
 *     generator of these URLs — always pair the same case across
 *     runs, so one side's caseId is the pair's).
 *   - SAME-RUN links (?run=X&left&right — the matrix tab's parameter
 *     siblings, the results-list two-row pick) CANNOT map: the
 *     pairing API refuses base==current server-side, so the
 *     direct-compare view stays their home — rendered here unchanged,
 *     no interstitial friction on the in-app entries (compareEntry
 *     pins them to the old view).
 *   - A failed lookup (stale/pruned result, no case on the wire)
 *     falls back to the direct view — the honest landing for a link
 *     the run-pairing page cannot host, never a dead error page.
 *
 * Everything else (?case= default pairs, one-sided/empty links) rides
 * the direct view exactly as before. The redirect mirrors the repo's
 * established redirect-component pattern (vue-router redirects are
 * sync; the caseId resolution is a fetch — see ProjectHomeRedirect /
 * ReportRedirectView) and uses router.replace: the legacy URL never
 * earns a history entry of its own.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { ResultDetail } from '@/api/types'
import { fetchResultDoc } from '@/components/report/resultDoc'
import CompareResultsView from './CompareResultsView.vue'

const route = useRoute()
const router = useRouter()

const project = computed(() => String(route.params.project ?? ''))

function q(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v)?.toString() ?? ''
}

/** the redirectable shape: an explicit cross-run pair (leftRun ≠
 *  rightRun — a same-run pair via leftRun/rightRun falls back to the
 *  same ?run= ruling and keeps the direct view) */
const crossRun = computed(() => {
  const left = q('left')
  const right = q('right')
  const leftRun = q('leftRun')
  const rightRun = q('rightRun')
  return left && right && leftRun && rightRun && leftRun !== rightRun
    ? { left, right, leftRun, rightRun }
    : null
})

/** 'probe' = the one lookup is in flight; 'direct' renders the
 *  direct-compare view (the fallback AND the same-run home) */
const phase = ref<'probe' | 'direct'>(crossRun.value ? 'probe' : 'direct')

async function tryRedirect() {
  const cr = crossRun.value
  if (!cr) return
  try {
    // DIRECTION (review fix): the ONLY cross-run link generator is the
    // history tab's "vs" link (ComposedResultDetail): left = the run
    // being VIEWED (the current one), right = the historical result.
    // current = leftRun, base = rightRun — every delta reads forward
    // (newly failing stays newly failing); the lookup rides the LEFT
    // side's result id.
    const doc: ResultDetail = await fetchResultDoc(project.value, cr.leftRun, cr.left)
    const caseId = doc.testorama?.caseId || doc.testCase?.id || ''
    if (!caseId) throw new Error('the result document carries no case id')
    await router.replace({
      name: 'testrun-compare',
      params: { project: project.value, testrunId: cr.leftRun },
      query: { base: cr.rightRun },
      hash: `#${encodeURIComponent(caseId)}`,
    })
  } catch {
    // honest fallback: the direct view still resolves this exact query
    // (its resolveTestrunId reads leftRun/rightRun from the URL)
    phase.value = 'direct'
  }
}

onMounted(() => void tryRedirect())
/** re-entries while already mounted (an in-app surface pushing another
 *  compare-results query) re-probe; our own successful redirect unmounts
 *  this component, so the watcher never sees its own aftermath */
watch(crossRun, (cr) => {
  if (cr && phase.value === 'direct') {
    phase.value = 'probe'
    void tryRedirect()
  }
})
</script>

<template>
  <CompareResultsView v-if="phase === 'direct'" />
  <div
    v-else
    class="ce"
    role="status"
  >
    <p>Moving to the run compare…</p>
    <p class="ce-hint">
      Run comparisons now live at
      <code>/projects/&#123;project&#125;/testruns/&#123;run&#125;/compare/</code>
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
