/**
 * Compare view: two test-result documents diffed side by side in the
 * composed Testorama style (openspec add-result-compare). Built from
 * the same islands as ComposedResultDetail — no new API surface, two
 * per-result doc fetches, client-side diffing.
 *
 * Route: /projects/:project/compare?left={rid}&right={rid}
 * Entry points: "Compare with…" from the detail pane (history /
 * param-sibling pairings), deep links, and the compare page on the
 * report style namespace (the reserved /report/compare/ earning its
 * name for the future — the dev parity page stays as-is at its full
 * compare-awesome-testorama name).
 *
 * C7 ENTRY AUDIT (add-report-v3): the route's front component is now
 * CompareEntryView — cross-run links (?leftRun≠?rightRun) redirect
 * into the run-pairing page there, so THIS view receives: the
 * same-run entries (?run= — the matrix tab's parameter siblings, the
 * results-list two-row pick), the ?case= default pairs, one-sided /
 * empty guidance states, and the redirect's fallback path (a lookup
 * that failed — the pair still loads here through the same
 * leftRun/rightRun query). The optional embedded props
 * (leftTestrunId/rightTestrunId) are untouched and pass no caller
 * today (verified) — they stay for embedders that know both runs.
 */
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { HistoryItem, ListEnvelope, ResultDetail } from '@/api/types'
import { absTime, humanDuration } from '@/lib/format'
import { fetchResultDoc } from '@/components/report/resultDoc'
import { reapplyTheme } from '@/composables/useTheme'
import { PreactIsland } from '@/lib/preactIsland'
import { StatusLabel, SvgIcon, allureIcons } from '@allurereport/web-components/core'
import CompareSection from '@/components/report/CompareSection.vue'
import AttachmentCompare from '@/components/report/compare/AttachmentCompare.vue'
import { pairAttachments, type AttachmentSide } from '@/components/report/compare/attachmentPairing'

reapplyTheme()

const route = useRoute()
const router = useRouter()

/** the testrun for each result — the doc fetch needs it; the compare
 *  deep link carries only result ids, so the parent view passes them
 *  (the style-view / detail pane know the run context) */
const props = defineProps<{
  leftTestrunId?: string
  rightTestrunId?: string
}>()

const project = computed(() => String(route.params.project ?? ''))
const leftId = computed(() => String(route.query.left ?? ''))
const rightId = computed(() => String(route.query.right ?? ''))
/** case context for the DEFAULT pair: an empty compare (?case=…, no
 *  left/right) resolves to latest-vs-last-passed from the case history */
const caseId = computed(() => routeQuery('case'))

// --- doc fetch ----------------------------------------------------------------

const leftDoc = ref<ResultDetail | null>(null)
const rightDoc = ref<ResultDetail | null>(null)
const loading = ref(false)
const error = ref('')
/** empty-state guidance (distinct from a hard error): the link lacks the
 *  pair and we have nothing to derive one from */
const guidance = ref('')
/** the pair actually loaded — result id + its run, per side; the default
 *  pair fills these when the query carries only ?case= */
const pair = ref<{ left: string; right: string; leftRun: string; rightRun: string } | null>(null)
let loadSeq = 0

async function load() {
  const my = ++loadSeq
  error.value = ''
  guidance.value = ''
  leftDoc.value = null
  rightDoc.value = null
  pair.value = null
  if (!project.value) return

  const resolved = await resolvePair()
  if (my !== loadSeq) return
  if (!resolved) return // resolvePair set guidance/error

  if (resolved.left === resolved.right) {
    error.value = 'Pick two different results to compare.'
    return
  }
  if (!resolved.leftRun || !resolved.rightRun) {
    error.value =
      'This compare link is missing its run context: add ?run=, or ?leftRun= and ?rightRun=, so each result can be fetched.'
    return
  }
  pair.value = resolved
  loading.value = true
  try {
    const [left, right] = await Promise.all([
      fetchResultDoc(project.value, resolved.leftRun, resolved.left),
      fetchResultDoc(project.value, resolved.rightRun, resolved.right),
    ])
    if (my !== loadSeq) return
    leftDoc.value = left
    rightDoc.value = right
  } catch (err) {
    if (my !== loadSeq) return
    // the v1 document endpoint 404s a result that is not in this
    // project / run — surface it verbatim (the cross-project 404 stays
    // honest)
    error.value = (err as Error).message
  } finally {
    if (my === loadSeq) loading.value = false
  }
}

/** work out the pair to load: explicit left/right from the query, or the
 *  default latest-vs-last-passed pair when only ?case= is given. Returns
 *  null (after setting guidance/error) when nothing can be resolved. */
async function resolvePair(): Promise<{ left: string; right: string; leftRun: string; rightRun: string } | null> {
  if (leftId.value && rightId.value) {
    return {
      left: leftId.value,
      right: rightId.value,
      leftRun: resolveTestrunId(leftId.value),
      rightRun: resolveTestrunId(rightId.value),
    }
  }
  // one side only → genuine deep-link mistake, not an empty entry point
  if (leftId.value || rightId.value) {
    guidance.value = 'This compare link names only one result: a comparison needs both a left and a right.'
    return null
  }
  // empty compare: derive the default pair from the case's history
  if (caseId.value) return deriveDefaultPair()
  guidance.value =
    'Nothing to compare yet. Open a result and use “vs” on a prior run, pick two rows in the results list, or deep-link with ?left=&right=.'
  return null
}

/** the DEFAULT pair (openspec add-result-compare): newest attempt (right)
 *  vs the most recent PASSED attempt before it (left). Falls back to the
 *  immediately prior attempt when the case has never passed. */
async function deriveDefaultPair() {
  try {
    const env = await api<ListEnvelope<HistoryItem>>(
      `/api/v1/projects/${encodeURIComponent(project.value)}/testcases/${encodeURIComponent(caseId.value)}/results`,
      { params: { limit: 100, order: 'created:desc' } },
    )
    const rows = env.data ?? []
    if (rows.length < 2) {
      guidance.value = 'This case has only one recorded result: nothing to compare it against yet.'
      return null
    }
    const latest = rows[0]
    const lastPassed = rows.slice(1).find((r) => r.status === 'passed') ?? rows[1]
    return {
      left: lastPassed.id,
      right: latest.id,
      leftRun: lastPassed.testrun?.id ?? '',
      rightRun: latest.testrun?.id ?? '',
    }
  } catch (err) {
    error.value = (err as Error).message
    return null
  }
}

/** resolve the testrunId for a result: props override (embedded) >
 *  ?run= query param (same-run pair) > ?leftRun=/?rightRun= */
function resolveTestrunId(rid: string): string {
  if (rid === leftId.value && (props.leftTestrunId || routeQuery('leftRun'))) {
    return props.leftTestrunId || routeQuery('leftRun')
  }
  if (rid === rightId.value && (props.rightTestrunId || routeQuery('rightRun'))) {
    return props.rightTestrunId || routeQuery('rightRun')
  }
  return routeQuery('run')
}

function routeQuery(key: string): string {
  const v = route.query[key]
  return (Array.isArray(v) ? v[0] : v) ?? ''
}

watch([leftId, rightId, caseId, project], () => void load(), { immediate: true })

// --- header diff ---------------------------------------------------------------

/** the environment a result ran in — the `env`/`host` label (the
 *  dimension-chip convention in ComposedResultDetail); '' when neither */
function envOf(d: ResultDetail): string {
  const labels = d.labels ?? []
  return labels.find((l) => l.name === 'env')?.value || labels.find((l) => l.name === 'host')?.value || ''
}

/** the case identity for a side — testCase id when synthesized, else the
 *  fullName (the compare harness pairs by result id, so the two sides can
 *  legitimately be DIFFERENT cases; we say so rather than imply a history) */
function caseKey(d: ResultDetail): string {
  return d.testCase?.id || d.fullName || d.name || ''
}

const headerDiff = computed(() => {
  const l = leftDoc.value
  const r = rightDoc.value
  if (!l || !r || !pair.value) return null
  return {
    statusChanged: l.status !== r.status,
    leftStatus: l.status,
    rightStatus: r.status,
    durationChanged: l.duration !== r.duration,
    leftDuration: humanDuration(l.duration),
    rightDuration: humanDuration(r.duration),
    leftStart: absTime(l.start),
    rightStart: absTime(r.start),
    leftName: l.name || '',
    rightName: r.name || '',
    leftRun: pair.value.leftRun,
    rightRun: pair.value.rightRun,
    runChanged: pair.value.leftRun !== pair.value.rightRun,
    leftEnv: envOf(l),
    rightEnv: envOf(r),
    envChanged: envOf(l) !== envOf(r),
    differentCase: caseKey(l) !== caseKey(r),
  }
})

/** capitalized status label */
function capStatus(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

/** Allure's exact markers beside the status (ladder 3): ⟳ flaky
 *  (retries disagreed) / ⟳ retry (of an earlier attempt) — the same
 *  icons the flat results list and the tree leaves carry. */
function markersOf(d: ResultDetail): { flaky: boolean; retry: boolean } {
  return { flaky: !!d.flaky, retry: !d.flaky && !!(d.isRetry || d.retry) }
}

/** a run id shortened for display (full id in the title attr) */
function shortRun(id: string): string {
  return id ? id.slice(0, 14) : '—'
}

// --- attachments: C1's primitive (the ONE attachment-compare surface) ------------

/** the pairing law's sides — same shape PairDiffPane builds: byte URLs
 *  need each attachment's run + result, both known once the pair loads */
const attachmentPairs = computed(() => {
  const l = leftDoc.value
  const r = rightDoc.value
  const p = pair.value
  if (!l || !r || !p) return []
  const sides = (doc: typeof l, testrunId: string, resultId: string): AttachmentSide[] =>
    (doc.attachments ?? []).map((a) => ({ testrunId, resultId, link: a.link }))
  return pairAttachments(sides(l, p.leftRun, p.left), sides(r, p.rightRun, p.right))
})

const attachmentsChanged = computed(
  () => attachmentPairs.value.filter((x) => x.onlyBase || x.onlyCurrent || x.contentChanged).length,
)
const attachmentsIdentical = computed(
  () => attachmentPairs.value.length > 0 && attachmentPairs.value.every((x) => x.identical),
)
</script>

<template>
  <div
    class="cmp"
    data-testid="compare-results"
  >
    <!-- header (the dev note rides the title's title-attr — the UI copy
         law: every word on screen earns its place) -->
    <header class="cmp-head">
      <h1
        class="cmp-title"
        title="Client-side diff of the two synthesized result documents"
      >Compare results</h1>
      <span class="cmp-spacer" />
      <button
        type="button"
        class="cmp-close"
        title="Back"
        @click="router.back()"
      >
        <PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineArrowsArrowLeft, size: 'xs' }"
        />
        Back
      </button>
    </header>

    <!-- guidance (empty entry point) / error / loading -->
    <div
      v-if="guidance"
      class="cmp-guidance"
      data-testid="compare-guidance"
    >
      {{ guidance }}
    </div>
    <div
      v-else-if="error"
      class="cmp-error"
      role="alert"
      data-testid="compare-error"
    >
      {{ error }}
    </div>
    <div
      v-else-if="loading"
      class="cmp-loading"
      aria-busy="true"
    >
      <span class="tor-live-dot" /> loading both result docs…
    </div>

    <template v-else-if="headerDiff">
      <!-- DIFFERENT CASES: the two sides are not the same test — say so
           plainly so the diff below is not read as one case's history -->
      <div
        v-if="headerDiff.differentCase"
        class="cmp-banner"
        role="note"
        data-testid="compare-different-case"
      >
        These are two different tests: comparing them side by side, not as one case's history.
      </div>
      <!-- HEADER DIFF: status / duration / timing -->
      <section
        class="cmp-section"
        aria-label="Header comparison"
      >
        <div class="cmp-grid">
          <div class="cmp-cell left">
            <div class="cmp-status-row">
              <PreactIsland
                :comp="StatusLabel"
                :island-props="{ status: headerDiff.leftStatus, children: capStatus(headerDiff.leftStatus) }"
              />
              <span
                v-if="markersOf(leftDoc!).flaky"
                class="cmp-marker flaky"
                title="Flaky: retries disagreed"
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
                />
              </span>
              <span
                v-else-if="markersOf(leftDoc!).retry"
                class="cmp-marker"
                title="Retry of an earlier result"
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
                />
              </span>
              <span
                class="tor-nums"
                :class="{ changed: headerDiff.durationChanged }"
              >{{ headerDiff.leftDuration }}</span>
              <span class="cmp-time">{{ headerDiff.leftStart }}</span>
            </div>
            <h3 class="cmp-name">
              {{ headerDiff.leftName }}
            </h3>
            <dl class="cmp-meta">
              <div class="cmp-meta-row">
                <dt>run</dt>
                <dd
                  class="tor-mono"
                  :class="{ changed: headerDiff.runChanged }"
                  :title="headerDiff.leftRun"
                >
                  {{ shortRun(headerDiff.leftRun) }}
                </dd>
              </div>
              <div
                v-if="headerDiff.leftEnv || headerDiff.rightEnv"
                class="cmp-meta-row"
              >
                <dt>env</dt>
                <dd :class="{ changed: headerDiff.envChanged }">
                  {{ headerDiff.leftEnv || '—' }}
                </dd>
              </div>
            </dl>
          </div>
          <div class="cmp-cell right">
            <div class="cmp-status-row">
              <PreactIsland
                :comp="StatusLabel"
                :island-props="{ status: headerDiff.rightStatus, children: capStatus(headerDiff.rightStatus) }"
              />
              <span
                v-if="markersOf(rightDoc!).flaky"
                class="cmp-marker flaky"
                title="Flaky: retries disagreed"
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
                />
              </span>
              <span
                v-else-if="markersOf(rightDoc!).retry"
                class="cmp-marker"
                title="Retry of an earlier result"
              >
                <PreactIsland
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineArrowsRefreshCcw1, size: 'xs' }"
                />
              </span>
              <span
                class="tor-nums"
                :class="{ changed: headerDiff.durationChanged }"
              >{{ headerDiff.rightDuration }}</span>
              <span class="cmp-time">{{ headerDiff.rightStart }}</span>
            </div>
            <h3 class="cmp-name">
              {{ headerDiff.rightName }}
            </h3>
            <dl class="cmp-meta">
              <div class="cmp-meta-row">
                <dt>run</dt>
                <dd
                  class="tor-mono"
                  :class="{ changed: headerDiff.runChanged }"
                  :title="headerDiff.rightRun"
                >
                  {{ shortRun(headerDiff.rightRun) }}
                </dd>
              </div>
              <div
                v-if="headerDiff.leftEnv || headerDiff.rightEnv"
                class="cmp-meta-row"
              >
                <dt>env</dt>
                <dd :class="{ changed: headerDiff.envChanged }">
                  {{ headerDiff.rightEnv || '—' }}
                </dd>
              </div>
            </dl>
          </div>
        </div>
      </section>

      <!-- PROPERTIES DIFF -->
      <CompareSection
        title="Properties"
        :left="leftDoc!"
        :right="rightDoc!"
        diff-type="properties"
      />

      <!-- STEPS DIFF -->
      <CompareSection
        title="Steps"
        :left="leftDoc!"
        :right="rightDoc!"
        diff-type="steps"
      />

      <!-- ERROR DIFF -->
      <CompareSection
        title="Error"
        :left="leftDoc!"
        :right="rightDoc!"
        diff-type="error"
      />

      <!-- ATTACHMENTS: C1's primitive, the same surface the compare
           page composes — never a second, divergent attachment list
           (the parity law; C2 replaced the legacy att-rows) -->
      <section
        v-if="attachmentPairs.length > 0"
        class="cmp-attsec"
        aria-label="Attachments comparison"
      >
        <div class="cmp-attsec-head">
          <span class="cmp-attsec-title">Attachments</span>
          <span
            v-if="attachmentsIdentical"
            class="cmp-attsec-same"
          >
            <PreactIsland
              class="cmp-id-check"
              :comp="SvgIcon"
              :island-props="{ id: allureIcons.lineGeneralCheck, size: 'xs' }"
            />identical
          </span>
          <span
            v-else-if="attachmentsChanged > 0"
            class="cmp-attsec-changed tor-nums"
          >{{ attachmentsChanged }} changed</span>
        </div>
        <AttachmentCompare :pairs="attachmentPairs" />
      </section>
    </template>
  </div>
</template>

<style scoped>
.cmp {
  display: flex;
  flex-direction: column;
  min-width: 0;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
}
.cmp-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.cmp-title {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.cmp-spacer {
  flex: 1;
}
.cmp-close {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 4px 12px;
  cursor: pointer;
}
.cmp-close:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.cmp-close:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.cmp-close :deep(.preact-island),
.cmp-close :deep(svg) {
  display: inline-flex;
}

.cmp-error {
  padding: var(--tor-space-4);
  color: var(--color-status-failed-text);
  font-size: var(--tor-text-sm);
}
.cmp-guidance {
  margin: var(--tor-space-2) 0;
  padding: var(--tor-space-4);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-raised);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  line-height: 1.5;
}
.cmp-banner {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-status-broken-border, var(--color-border-default));
  border-radius: var(--tor-radius-card);
  background: var(--color-status-broken-bg-subtle);
  color: var(--color-status-broken-text);
  font-size: var(--tor-text-sm);
}
/* the per-side run/env metadata under each header name */
.cmp-meta {
  margin: var(--tor-space-1) 0 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.cmp-meta-row {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-xs);
}
.cmp-meta-row dt {
  flex: none;
  width: 2.5em;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  font-size: 10px;
}
.cmp-meta-row dd {
  margin: 0;
  min-width: 0;
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.cmp-loading {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-6) var(--tor-space-4);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* the two-column grid — every diff section uses the same geometry */
.cmp-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0;
  min-width: 0;
}
.cmp-cell {
  min-width: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
}
.cmp-cell.left {
  border-right: 1px solid var(--color-border-subtle);
}
.cmp-cell.right {
  padding-left: var(--tor-space-4);
}
.cmp-section {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  overflow: hidden;
}
.cmp-status-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin-bottom: var(--tor-space-1);
}
.cmp-name {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.cmp-time {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* ⟳ markers beside each side's status (ladder 3) */
.cmp-marker {
  display: inline-flex;
  align-items: center;
  color: var(--color-text-muted);
}
.cmp-marker.flaky {
  color: var(--color-status-broken-text);
}
.cmp-marker :deep(.preact-island),
.cmp-marker :deep(svg) {
  display: inline-flex;
}

/* changed values get a subtle tint highlight */
.changed {
  background: var(--color-accent-bg-subtle);
  border-radius: 3px;
  padding: 0 4px;
}

/* the attachments section mirrors the C2 CompareSection header grammar
   (title + count chip + identical check) over C1's AttachmentCompare */
.cmp-attsec {
  min-width: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-2) var(--tor-space-3) var(--tor-space-3);
}
.cmp-attsec-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 34px;
  padding: var(--tor-space-1) var(--tor-space-1) var(--tor-space-1) var(--tor-space-2);
  margin: calc(-1 * var(--tor-space-2)) calc(-1 * var(--tor-space-3)) var(--tor-space-2);
}
.cmp-attsec-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.cmp-attsec-changed {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-status-broken-text);
  background: var(--color-status-broken-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 1px 8px;
}
.cmp-attsec-same {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--tor-text-xs);
  color: var(--color-status-passed-text);
}
.cmp-id-check {
  display: inline-flex;
  color: var(--color-status-passed-text);
}
.cmp-id-check :deep(.preact-island),
.cmp-id-check :deep(svg) {
  display: inline-flex;
}
</style>
