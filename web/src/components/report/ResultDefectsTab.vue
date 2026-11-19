<script setup lang="ts">
/**
 * ResultDefectsTab (fix-report-defects-ux task 3 — the heart of the
 * owner's batch): the TEST VIEW's own defect surface, the same
 * master-detail the defects view reads, WITHOUT leaving the test.
 *
 * The owner's asks, verbatim anchors:
 *   "I would like to see the same defect info as in the defect tab.
 *    I want without leaving the test confirm or add issue or so.
 *    But also on the left I want to see all test runs for this
 *    selected test."  (image 2's shape: the DefectView detail)
 *
 * LAYOUT (image 2's master-detail, adapted into the detail pane):
 *   LEFT  — ALL test runs of this selected test (the case's history,
 *           one bounded fetch over the routed case-results endpoint;
 *           the current run marked, a click opens THAT run's report
 *           with that attempt selected — the #rid law)
 *   RIGHT — the defect surface for THIS test: the case's defects
 *           (defects?testcase==<caseId>) and its pending fingerprint
 *           suggestion (the queue, client-joined by caseId) as
 *           clickable master rows (DefectStatusGlyph — the defects
 *           view's own vocabulary, task 4's parity law), the selected
 *           entity's detail below (state pill, facts, the sample
 *           failure via the SAME ResultErrorBlock the report uses,
 *           the consequence sentence), INLINE Confirm / Dismiss /
 *           Add issue, and the entity's TESTS (its occurrences:
 *           "List with tests for this defect", image 3's annotation).
 *
 * The confirm tier law (the registry's own, one implementation of the
 * rule): a plain T0 suggestion confirms in place; a tiered row
 * (occurrences > 1, or a merge candidate) routes to the registry
 * detail where the consequence strip states the merge/attach
 * consequence before it fires. Confirm/Dismiss refetch this tab's
 * feeds and notify the host (the run's defects tab follows live).
 */
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { Defect, ListEnvelope, ResultItem, TriageSuggestion } from '@/api/types'
import { relTime } from '@/lib/format'
import { failText } from '@/lib/errorText'
import { reportRoutePath } from '@/lib/reportUrls'
import { useSpaceNav } from '@/lib/spaceNav'
import { useToastStore } from '@/stores/toast'
import DefectStatusGlyph from '@/components/defects/DefectStatusGlyph.vue'
import IssueComposer from '@/components/defects/IssueComposer.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{
  project: string
  testrunId: string
  result: ResultItem
  /** the sample failure's text (the detail doc's message/trace): the
   *  host owns the doc fetch — one fetch per selection, never two */
  sampleMessage?: string
  sampleTrace?: string
  sampleStatus?: string
}>()

const emit = defineEmits<{
  /** the defect data changed (confirm/dismiss): the host's run-scoped
   *  feeds refetch so the run's Defects tab and the tree's defect
   *  marks follow live */
  'defects-changed': []
  /** the badge count (defects + suggestions for this test; 0 hides) */
  count: [n: number]
}>()

const router = useRouter()
const toast = useToastStore()
const { projectParams } = useSpaceNav()

// ── the LEFT rail: all test runs of this selected test ────────────────

interface HistoryRow {
  id: string
  status: string
  runId: string
  runTitle: string
  createdAt: number
  startMs: number
}
const history = ref<HistoryRow[]>([])
const historyLoading = ref(false)
let hseq = 0

async function loadHistory() {
  const mySeq = ++hseq
  historyLoading.value = true
  try {
    // the wire nests the run under `testrun` (the routed case-history
    // envelope: {id, status, createdAt, startMs, testrun:{id, title}})
    const env = await api<
      ListEnvelope<{
        id: string
        status: string
        createdAt: number
        startMs: number
        testrun?: { id: string; title?: string }
      }>
    >(
      `/api/v1/projects/${encodeURIComponent(props.project)}/testcases/${encodeURIComponent(props.result.caseId)}/results`,
      { params: { limit: 60, order: 'created:desc' } },
    )
    if (mySeq !== hseq) return
    history.value = (env.data ?? []).map((h) => ({
      id: h.id,
      status: h.status,
      runId: h.testrun?.id ?? '',
      runTitle: h.testrun?.title ?? '',
      createdAt: h.createdAt,
      startMs: h.startMs,
    }))
  } catch {
    if (mySeq === hseq) history.value = [] // the rail degrades honestly
  } finally {
    if (mySeq === hseq) historyLoading.value = false
  }
}

/** a history row opens THAT run's report with the attempt selected —
 *  the same #rid push law every result open follows */
function openHistoryRow(row: HistoryRow) {
  if (row.runId === props.testrunId && row.id === props.result.id) return
  void router.push({
    path: reportRoutePath(props.project, row.runId, projectParams(props.project).spaceId),
    hash: `#${encodeURIComponent(row.id)}`,
  })
}

// ── the RIGHT surface: this test's defects + its pending suggestion ───

const defects = ref<Defect[]>([])
const suggestion = ref<TriageSuggestion | null>(null)
const surfaceLoading = ref(false)
const surfaceError = ref('')
let dseq = 0
const QUEUE_CAP = 100

async function loadSurface() {
  const mySeq = ++dseq
  surfaceLoading.value = true
  surfaceError.value = ''
  const caseId = props.result.caseId
  try {
    const [defectEnv, queueEnv] = await Promise.all([
      api<ListEnvelope<Defect>>(`/api/v1/projects/${encodeURIComponent(props.project)}/defects`, {
        params: { filter: `testcase==${caseId}`, state: 'all', limit: 10 },
      }),
      api<ListEnvelope<TriageSuggestion>>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue`,
        { params: { state: 'open', kind: 'fingerprint', limit: QUEUE_CAP } },
      ).catch(() => null),
    ])
    if (mySeq !== dseq) return
    defects.value = [...(defectEnv.data ?? [])].sort((a, b) => b.updatedAt - a.updatedAt)
    // the queue has no case dimension: the client join is the honest
    // scope (bounded by QUEUE_CAP; a longer queue degrades to the
    // registry's own queue surface)
    suggestion.value =
      (queueEnv?.data ?? []).find((s) => s.caseId === caseId) ?? null
    if (!selectedId.value) selectedId.value = entities.value[0]?.id ?? ''
  } catch (err) {
    if (mySeq !== dseq) return
    surfaceError.value = (err as Error).message
    defects.value = []
    suggestion.value = null
  } finally {
    if (mySeq === dseq) surfaceLoading.value = false
  }
}

/** the master rows: this test's defects + its pending suggestion */
interface EntityRow {
  id: string
  kind: 'defect' | 'suggestion'
  state: string
  title: string
  occurrences: number
  updatedAt: number
  defect?: Defect
  suggestion?: TriageSuggestion
}
const entities = computed<EntityRow[]>(() => [
  ...defects.value.map<EntityRow>((d) => ({
    id: d.id,
    kind: 'defect',
    state: d.state,
    title: d.title,
    occurrences: d.occurrences,
    updatedAt: d.updatedAt,
    defect: d,
  })),
  ...(suggestion.value
    ? [
        {
          id: suggestion.value.id,
          kind: 'suggestion' as const,
          state: 'queue',
          title: suggestion.value.sampleMessage || suggestion.value.id,
          occurrences: suggestion.value.occurrences,
          updatedAt: suggestion.value.lastSeenAt,
          suggestion: suggestion.value,
        },
      ]
    : []),
])

const selectedId = ref('')
const selected = computed(
  () => entities.value.find((e) => e.id === selectedId.value) ?? entities.value[0] ?? null,
)

watch(
  entities,
  (rows) => {
    emit('count', rows.length)
    if (!rows.some((r) => r.id === selectedId.value)) selectedId.value = rows[0]?.id ?? ''
  },
  { immediate: true },
)

// ── the selected entity's TESTS (image 3: "List with tests for this defect") ──

interface OccurrenceRow {
  resultId: string
  testrunId: string
  runTitle: string
  caseName: string
  status: string
  createdAt: number
}
const occurrences = ref<OccurrenceRow[]>([])
const occurrencesLoading = ref(false)
let oseq = 0
const OCCURRENCE_PAGE = 50

async function loadOccurrences(defectId: string) {
  const mySeq = ++oseq
  occurrences.value = []
  occurrencesLoading.value = true
  try {
    const env = await api<ListEnvelope<OccurrenceRow>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/defects/${encodeURIComponent(defectId)}/occurrences`,
      { params: { limit: OCCURRENCE_PAGE } },
    )
    if (mySeq !== oseq) return
    occurrences.value = env.data ?? []
  } catch {
    if (mySeq === oseq) occurrences.value = []
  } finally {
    if (mySeq === oseq) occurrencesLoading.value = false
  }
}

watch(
  selected,
  (sel) => {
    if (sel?.kind === 'defect') void loadOccurrences(sel.id)
    else occurrences.value = []
  },
  { immediate: true },
)

function openOccurrence(o: OccurrenceRow) {
  if (o.testrunId === props.testrunId && o.resultId === props.result.id) return
  void router.push({
    path: reportRoutePath(props.project, o.testrunId, projectParams(props.project).spaceId),
    hash: `#${encodeURIComponent(o.resultId)}`,
  })
}

// ── the inline actions (never leaving the test) ───────────────────────

const confirming = ref(false)
const dismissing = ref(false)
const composerOpen = ref(false)

/** the confirm tier law (the registry's own): a T0 row (single
 *  occurrence, no merge candidate) confirms straight from here; a
 *  tiered row routes to the registry where the strip states the
 *  consequence first */
function needsStrip(s: TriageSuggestion): boolean {
  if (s.confidence === 'medium' && s.defectId) return true // the merge tier
  return !s.defectId && s.occurrences > 1 // >1 occurrence when creating
}

function confirmSuggestion(s: TriageSuggestion) {
  if (needsStrip(s)) {
    void router.push({
      name: 'defects',
      params: projectParams(props.project),
      query: { status: 'queue', s: s.id },
    })
    return
  }
  void confirmInPlace(s)
}

async function confirmInPlace(s: TriageSuggestion) {
  if (confirming.value) return
  confirming.value = true
  try {
    const res = await api<{
      data: { defectId?: string; defect?: { title?: string } }
    }>(`/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue/${encodeURIComponent(s.id)}/confirm`, {
      method: 'POST',
      body: {},
    })
    const title = res.data.defect?.title ?? (s.sampleMessage ?? s.id).split('\n')[0]?.slice(0, 60) ?? s.id
    toast.success(`Defect "${title}" created. ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attached.`)
    emit('defects-changed')
    await loadSurface()
  } catch (err) {
    toast.error(failText('Confirm failed', err))
  } finally {
    confirming.value = false
  }
}

async function dismissSuggestion(s: TriageSuggestion) {
  if (dismissing.value) return
  dismissing.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue/${encodeURIComponent(s.id)}/dismiss`, {
      method: 'POST',
      body: {},
    })
    toast.info('Suggestion dismissed')
    emit('defects-changed')
    await loadSurface()
  } catch (err) {
    toast.error(failText('Dismiss failed', err))
  } finally {
    dismissing.value = false
  }
}

/** the consequence sentence (the registry's own words — one
 *  vocabulary, never a local drift of it) */
const consequenceSentence = computed(() => {
  const sel = selected.value
  if (!sel) return ''
  if (sel.kind === 'suggestion' && sel.suggestion) {
    const s = sel.suggestion
    if (s.confidence === 'medium' && s.defectId)
      return `Confirming attaches this failure to the candidate defect and links the case. The pattern does not change.`
    return `Confirming creates the known defect, links the case, attaches its ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} and policy-mutes it.`
  }
  return ''
})

// ── lifecycle ─────────────────────────────────────────────────────────

watch(
  () => [props.project, props.result.caseId],
  () => {
    void loadHistory()
    void loadSurface()
  },
  { immediate: true },
)
</script>

<template>
  <div
    class="rdt"
    data-testid="result-defects-tab"
  >
    <!-- the LEFT rail: all test runs of this selected test -->
    <aside
      class="rdt-rail"
      aria-label="Test runs of this test"
      data-testid="result-defects-runs"
    >
      <p class="rdt-rail-h">
        Test runs
        <span class="rdt-dim tor-nums">{{ history.length }}</span>
      </p>
      <p
        v-if="historyLoading && !history.length"
        class="rdt-note"
        aria-busy="true"
      >
        loading runs…
      </p>
      <ul
        v-else-if="history.length"
        class="rdt-runs"
      >
        <li
          v-for="h in history"
          :key="h.id"
        >
          <button
            type="button"
            class="rdt-run"
            :class="{ now: h.runId === testrunId }"
            :aria-current="h.runId === testrunId ? 'true' : undefined"
            :data-testid="`result-defects-run-${h.id}`"
            :title="`${h.runTitle || h.runId} · ${h.status}; click to open that run's report`"
            @click="openHistoryRow(h)"
          >
            <StatusLabel :status="h.status" />
            <span class="rdt-run-name">{{ h.runTitle || h.runId }}</span>
            <span class="rdt-dim tor-nums">{{ relTime(h.createdAt) }}</span>
          </button>
        </li>
      </ul>
      <p
        v-else
        class="rdt-note"
      >
        No recorded runs for this test.
      </p>
    </aside>

    <!-- the RIGHT surface: this test's defect master-detail -->
    <div class="rdt-main">
      <p
        v-if="surfaceLoading && !entities.length"
        class="rdt-note"
        aria-busy="true"
      >
        loading defects…
      </p>
      <p
        v-else-if="surfaceError"
        class="rdt-error"
        role="alert"
      >
        {{ surfaceError }}
      </p>

      <!-- the master rows (clickable: the same defect info as the
           defect tab; the selected entity's detail renders below) -->
      <ul
        v-else-if="entities.length"
        class="rdt-rows"
        data-testid="result-defects-rows"
      >
        <li
          v-for="e in entities"
          :key="e.id"
        >
          <button
            type="button"
            class="rdt-row"
            :class="{ sel: selected?.id === e.id }"
            :aria-current="selected?.id === e.id ? 'true' : undefined"
            :data-testid="`result-defects-row-${e.id}`"
            :title="`${e.title}\n${e.occurrences} occurrence${e.occurrences === 1 ? '' : 's'}`"
            @click="selectedId = e.id"
          >
            <DefectStatusGlyph :status="e.state" />
            <span class="rdt-row-title">{{ e.title }}</span>
            <span class="rdt-dim tor-nums">{{ e.occurrences }}×</span>
          </button>
        </li>
      </ul>
      <p
        v-else
        class="rdt-note"
        data-testid="result-defects-empty"
      >
        No defect and no pending suggestion for this test.
        <span class="rdt-dim">A failing run's unconfirmed failures pend as suggestions until triage confirms them.</span>
      </p>

      <!-- the selected entity's DETAIL -->
      <template v-if="selected">
        <div
          class="rdt-detail"
          data-testid="result-defects-detail"
        >
          <div class="rdt-head">
            <DefectStatusGlyph
              :status="selected.state"
              variant="pill"
            />
            <span class="rdt-dim tor-nums">{{ selected.occurrences }} occurrence{{ selected.occurrences === 1 ? '' : 's' }}</span>
            <span
              v-if="selected.kind === 'defect' && selected.defect"
              class="rdt-dim"
            >category {{ selected.defect.category }}</span>
            <span class="rdt-head-spacer" />
            <router-link
              class="rdt-open"
              :to="selected.kind === 'defect'
                ? { name: 'defect-detail', params: { ...projectParams(project), defectId: selected.id } }
                : { name: 'defects', params: projectParams(project), query: { status: 'queue', s: selected.id } }"
              :title="`Open in Defects`"
            ><TorIcon
              name="external"
              :size="12"
            /></router-link>
          </div>
          <h3 class="rdt-title">
            {{ selected.title }}
          </h3>

          <!-- the INLINE actions: never leaving the test -->
          <div class="rdt-actions">
            <template v-if="selected.kind === 'suggestion' && selected.suggestion">
              <button
                type="button"
                class="rdt-btn primary"
                :disabled="confirming"
                data-testid="result-defects-confirm"
                :title="needsStrip(selected.suggestion) ? 'Open the registry: the confirm strip states the consequence first' : `Confirm: create the defect, attach its ${selected.suggestion.occurrences} failure${selected.suggestion.occurrences === 1 ? '' : 's'}`"
                @click="confirmSuggestion(selected.suggestion)"
              >
                {{ confirming ? 'Confirming…' : 'Confirm' }}
              </button>
              <button
                type="button"
                class="rdt-btn"
                :disabled="dismissing"
                data-testid="result-defects-dismiss"
                title="Dismiss: the failures stay unassigned"
                @click="dismissSuggestion(selected.suggestion)"
              >
                {{ dismissing ? 'Dismissing…' : 'Dismiss' }}
              </button>
            </template>
            <template v-if="selected.kind === 'defect'">
              <button
                type="button"
                class="rdt-btn"
                data-testid="result-defects-add-issue"
                title="Link an issue from the tracker"
                @click="composerOpen = true"
              >
                <TorIcon
                  name="link"
                  :size="12"
                />
                Add issue
              </button>
            </template>
          </div>

          <!-- the sample failure: the SAME renderer the report uses -->
          <section
            v-if="sampleMessage || sampleTrace"
            class="rdt-sec"
            aria-label="Sample failure"
          >
            <h4 class="rdt-sec-h">
              Sample failure
            </h4>
            <ResultErrorBlock
              :status="sampleStatus || 'failed'"
              :message="sampleMessage || ''"
              :trace="sampleTrace || ''"
            />
          </section>

          <section
            v-if="selected.kind === 'suggestion' && selected.suggestion"
            class="rdt-sec"
          >
            <h4 class="rdt-sec-h">
              Confirming
            </h4>
            <p class="rdt-sentence">
              {{ consequenceSentence }}
            </p>
          </section>
        </div>

        <!-- the entity's TESTS (image 3: "List with tests for this
             defect") — a confirmed defect's occurrences -->
        <section
          v-if="selected.kind === 'defect'"
          class="rdt-sec"
          aria-label="Tests with this defect"
        >
          <h4 class="rdt-sec-h">
            Tests with this defect
            <span class="rdt-dim tor-nums">{{ occurrences.length }}</span>
          </h4>
          <p
            v-if="occurrencesLoading && !occurrences.length"
            class="rdt-note"
            aria-busy="true"
          >
            loading tests…
          </p>
          <ul
            v-else-if="occurrences.length"
            class="rdt-occs"
            data-testid="result-defects-tests"
          >
            <li
              v-for="o in occurrences"
              :key="o.resultId"
            >
              <button
                type="button"
                class="rdt-occ"
                :class="{ now: o.testrunId === testrunId && o.resultId === result.id }"
                :data-testid="`result-defects-test-${o.resultId}`"
                :title="`${o.caseName} · ${o.status} in ${o.runTitle || o.testrunId}; click to open`"
                @click="openOccurrence(o)"
              >
                <StatusLabel :status="o.status" />
                <span class="rdt-occ-name">{{ o.caseName }}</span>
                <span class="rdt-dim">{{ o.runTitle || o.testrunId }}</span>
                <span class="rdt-dim tor-nums">{{ relTime(o.createdAt) }}</span>
              </button>
            </li>
          </ul>
          <p
            v-else
            class="rdt-note"
          >
            No tests listed for this defect (occurrences pruned or hidden).
          </p>
        </section>
      </template>
    </div>

    <!-- the issue composer (the defects view's own component) -->
    <IssueComposer
      v-if="composerOpen && selected?.kind === 'defect'"
      :project="project"
      :defect-id="selected.id"
      :defect-title="selected.title"
      :open="true"
      @close="composerOpen = false"
    />
  </div>
</template>

<style scoped>
.rdt {
  display: grid;
  grid-template-columns: minmax(180px, 240px) minmax(0, 1fr);
  gap: var(--tor-space-4);
  align-items: start;
}
/* the narrow detail stacks: the run history above the surface */
@media (max-width: 720px) {
  .rdt {
    grid-template-columns: minmax(0, 1fr);
  }
}
.rdt-dim {
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.rdt-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.rdt-error {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-min);
}

/* ── the LEFT rail (the test's run history) ── */
.rdt-rail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
  padding-right: var(--tor-space-3);
  border-right: 1px solid var(--color-border-subtle);
}
@media (max-width: 720px) {
  .rdt-rail {
    padding-right: 0;
    border-right: 0;
    border-bottom: 1px solid var(--color-border-subtle);
    padding-bottom: var(--tor-space-3);
  }
}
.rdt-rail-h {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
  display: flex;
  align-items: baseline;
  gap: 6px;
}
.rdt-runs {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
  max-height: 320px;
  overflow-y: auto;
  scrollbar-width: thin;
}
.rdt-run {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  min-height: 26px;
  padding: 2px 4px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-min);
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.rdt-run:hover,
.rdt-run:focus-visible {
  background: var(--color-control-bg-hover);
}
.rdt-run:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rdt-run.now {
  background: var(--color-accent-bg-subtle);
}
.rdt-run-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ── the master rows ── */
.rdt-main {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.rdt-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rdt-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 5px 8px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-min);
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.rdt-row:hover,
.rdt-row:focus-visible {
  border-color: var(--color-border-strong);
  background: var(--color-control-bg-hover);
}
.rdt-row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rdt-row.sel {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rdt-row-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ── the detail ── */
.rdt-detail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.rdt-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.rdt-head-spacer {
  flex: 1;
}
.rdt-open {
  color: var(--color-link-text);
}
.rdt-title {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.rdt-actions {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.rdt-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.rdt-btn:hover:not(:disabled),
.rdt-btn:focus-visible {
  border-color: var(--color-border-strong);
  background: var(--color-control-bg-hover);
}
.rdt-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.rdt-btn:disabled {
  opacity: 0.6;
  cursor: default;
}
.rdt-btn.primary {
  border-color: var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  /* the button law (B2-02): a primary fill pairs with its OWN on-bg
   * ink, never a surface token */
  color: var(--color-intent-primary-on-bg);
}
.rdt-btn.primary:hover:not(:disabled) {
  filter: brightness(1.05);
}

/* ── the sections ── */
.rdt-sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.rdt-sec-h {
  margin: 0;
  font-size: var(--tor-text-min);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
  display: flex;
  align-items: baseline;
  gap: 6px;
}
.rdt-sentence {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
.rdt-occs {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.rdt-occ {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 26px;
  padding: 2px 4px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-min);
  text-align: left;
  cursor: pointer;
  min-width: 0;
}
.rdt-occ:hover,
.rdt-occ:focus-visible {
  background: var(--color-control-bg-hover);
}
.rdt-occ:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.rdt-occ.now {
  background: var(--color-accent-bg-subtle);
}
.rdt-occ-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
