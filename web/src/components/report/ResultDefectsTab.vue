<script setup lang="ts">
/**
 * ResultDefectsTab (fix-defect-surfaces-2 A + the owner's refinement 3a,
 * verbatim: "no collapsed lists… the FULL FLAT list of the test's
 * defects + suggestions (a test rarely has many). Only when >10
 * defects: show the filters, same as the other defect lists"): the
 * TEST VIEW's own defect surface — a flat two-line list of the case's
 * defects (defects?testcase==) and its pending fingerprint suggestion
 * (the queue, client-joined by caseId), the inline actions never
 * leaving the test. The run-history rail stays gone (the History tab
 * next door owns it), "Sample failure" stays dropped (the Summary tab
 * owns that error) and "Tests with this defect" stays dropped (the
 * run-level Defects tab owns it).
 *
 * THE ROWS (refinement 2): TWO LINES — line 1 the identity (glyph +
 * DFC short id + title + the one-click Confirm on T0 suggestion rows),
 * line 2 the facts (state · occurrences · category · updated). A row
 * click expands its inline detail (the consequence sentence, Dismiss,
 * Add issue, Open in Defects — and, for a plain-create suggestion, the
 * DRAFT pattern editor: the edited pair rides the confirm request
 * (add-confirm-with-pattern)).
 *
 * THE FILTERS (refinement 3a): only when the case carries MORE THAN 10
 * defects — the same chip grammar + the defects-context TorFilter the
 * other defect lists mount (imported, never forked).
 */
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { Defect, ListEnvelope, ResultItem, TriageSuggestion } from '@/api/types'
import { failText } from '@/lib/errorText'

import TorEntityId from '@/components/ui/TorEntityId.vue'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { useToastStore } from '@/stores/toast'
import TorFilter from '@/components/filter/TorFilter.vue'
import DefectStatusGlyph from '@/components/entity/DefectStatusGlyph.vue'
import IssueComposer from '@/components/defects/IssueComposer.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import DismissSuggestionAsk from '@/components/defects/DismissSuggestionAsk.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import ResultDefectLinks from '@/components/defects/ResultDefectLinks.vue'
import { stateLabel } from '@/components/defects/workflow'
import type { DraftPatternState, SignatureSuggestion } from '@/components/defects/signature'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  project: string
  testrunId: string
  result: ResultItem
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

// ── the feeds: this test's defects + its pending suggestion ──────────

const defects = ref<Defect[]>([])
const suggestion = ref<TriageSuggestion | null>(null)
const loading = ref(false)
const error = ref('')
let dseq = 0
const QUEUE_CAP = 100

async function load() {
  const mySeq = ++dseq
  loading.value = true
  error.value = ''
  const caseId = props.result.caseId
  if (!caseId) {
    defects.value = []
    suggestion.value = null
    loading.value = false
    return
  }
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
    suggestion.value = (queueEnv?.data ?? []).find((s) => s.caseId === caseId) ?? null
  } catch (err) {
    if (mySeq !== dseq) return
    error.value = (err as Error).message
    defects.value = []
    suggestion.value = null
  } finally {
    if (mySeq === dseq) loading.value = false
  }
}

/** the expanded row's id ('' = all collapsed); a click toggles */
const expandedId = ref('')
function toggleRow(id: string) {
  expandedId.value = expandedId.value === id ? '' : id
}
/** the Add issue composer opens on the expanded DEFECT row only */
const composerOpen = ref(false)

watch(
  () => [props.project, props.result.caseId],
  () => {
    expandedId.value = ''
    composerOpen.value = false
    void load()
  },
  { immediate: true },
)

watch(
  () => [defects.value.length, suggestion.value],
  () => emit('count', defects.value.length + (suggestion.value ? 1 : 0)),
  { immediate: true },
)

// ── the >10 filter lane (refinement 3a): the same grammar as the other
//    defect lists — the chip row (single-select, whole-set counts over
//    THIS test's rows) + the defects-context TorFilter ────────────────

const FILTER_THRESHOLD = 10
const showFilters = computed(() => defects.value.length > FILTER_THRESHOLD)
const chip = ref<'' | 'open' | 'closed' | 'suggested'>('')
const filterText = ref('')
const CLOSED = ['fixed', 'verified', 'invalid']

function bucketOf(state: string): 'open' | 'closed' {
  return CLOSED.includes(state) ? 'closed' : 'open'
}
/** the filtered rows: the chip scopes (suggestions = the suggested
 *  chip), the TorFilter narrows the DEFECT rows server-side… the feed
 *  is capped at 10 today, so >10 means the server answered its page —
 *  the client filter is the honest narrowing over what loaded */
const filteredDefects = computed(() =>
  defects.value.filter((d) => {
    if (chip.value === 'open' && bucketOf(d.state) !== 'open') return false
    if (chip.value === 'closed' && bucketOf(d.state) !== 'closed') return false
    if (filterText.value.trim() && chip.value === 'suggested') return false
    return true
  }),
)
const filteredSuggestion = computed(() => {
  if (chip.value === 'open' || chip.value === 'closed' || chip.value === 'suggested') return suggestion.value
  return suggestion.value
})

// ── the row disclosure: one expanded row at a time ────────────────────

watch(expandedId, () => {
  composerOpen.value = false
})

/** the consequence sentence (the registry's own words — one
 *  vocabulary, never a local drift of it) */
function consequenceSentence(s: TriageSuggestion): string {
  if (s.confidence === 'medium' && s.defectId)
    return `Confirming attaches this failure to the candidate defect and links the case. The pattern does not change.`
  return `Confirming creates the known defect, links the case, attaches its ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} and policy-mutes it.`
}

// ── the inline actions (never leaving the test) ─────────────────────

const confirming = ref(false)
/** the one-click verb's word: on the button, and as the size of its room */
const confirmWord = computed(() => (confirming.value ? 'Confirming…' : 'Confirm'))
const dismissing = ref(false)

// --- the draft pattern (add-confirm-with-pattern): the expanded row's
//     editor edits the generated pair; the Confirm verb carries it on
//     the confirm request (defect + pattern land in one transaction) ---
const draft = ref<DraftPatternState | null>(null)

/** the queue feed's row IS the signature-bearing suggestion (the wire
 *  carries signature/confidence; the type is the plain listing's) */
const draftSuggestion = computed(() => suggestion.value as SignatureSuggestion | null)

/** a plain-create suggestion is the draft's subject (the merge tier and
 *  the scope/verify kinds keep their own verbs — the same law the
 *  server pins) */
function isPlainCreate(s: TriageSuggestion): boolean {
  return s.kind === 'fingerprint' && s.confidence !== 'medium' && !s.defectId
}
/** the edit cannot ride (both sides empty / RE2-rejected): the Confirm
 *  verb refuses until the draft is fixed */
function draftInvalidFor(s: TriageSuggestion): boolean {
  return !!draft.value && draft.value.suggestionId === s.id && draft.value.invalid
}

function draftPairFor(s: TriageSuggestion): { message: string; trace: string } | null {
  const st = draft.value
  if (!st || st.suggestionId !== s.id || st.invalid || !st.pattern) return null
  return st.pattern
}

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
  if (draftInvalidFor(s)) {
    toast.error('The pattern edit cannot ride this confirm: both sides are empty or the server rejects the syntax. Fix it in the pattern draft first.')
    return
  }
  const carry = draftPairFor(s)
  confirming.value = true
  try {
    const res = await api<{
      data: { defectId?: string; defect?: { title?: string } }
    }>(`/api/v1/projects/${encodeURIComponent(props.project)}/triage/queue/${encodeURIComponent(s.id)}/confirm`, {
      method: 'POST',
      body: carry ? { pattern: { message: carry.message, trace: carry.trace } } : {},
    })
    const title = res.data.defect?.title ?? (s.sampleMessage ?? s.id).split('\n')[0]?.slice(0, 60) ?? s.id
    toast.success(`Defect "${title}" created. ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attached.`)
    if (draft.value?.suggestionId === s.id) draft.value = null // it rode
    emit('defects-changed')
    await load()
  } catch (err) {
    toast.error(failText('Confirm failed', err))
  } finally {
    confirming.value = false
  }
}

/** The dismiss ASK (fix-suggestion-lifecycle S3): the strip asks
 *  this-run vs future-ignore before the verb fires; the result's own
 *  tab carries the run context. */
const dismissAskId = ref('')
function dismissSuggestion(s: TriageSuggestion) {
  dismissAskId.value = dismissAskId.value === s.id ? '' : s.id
}
async function onDismissAskDone() {
  dismissAskId.value = ''
  emit('defects-changed')
}
</script>

<template>
  <div
    class="rdt"
    data-testid="result-defects-tab"
  >
    <!-- ── THE RESULT'S OWN LINKS (openspec add-custom-patterns §7): the
         match row as THE defect + the manual/custom evidence chips +
         the attach-another-defect verb (the manual secondary, triage
         role). Evidence, not occurrences: this list is the manual/
         custom rows' one surface (review fix 12's read ruling) ── -->
    <ResultDefectLinks
      :project="project"
      :result-id="result.id"
      @changed="emit('defects-changed'); void load()"
    />

    <!-- U12 + round 3's P2: the two lists are named by scope AND reach —
         this one is the TESTCASE's across EVERY run of the project (not
         only this run), the links block above is this FAILURE's own -->
    <h4
      v-if="defects.length || suggestion || loading"
      class="rdt-scope"
      data-testid="result-defects-scope"
    >
      This testcase
      <span class="rdt-scope-reach">· every run, not only this one</span>
    </h4>

    <p
      v-if="loading && !defects.length && !suggestion"
      class="rdt-note"
      aria-busy="true"
    >
      Loading defects…
    </p>
    <p
      v-else-if="error"
      class="rdt-error"
      role="alert"
    >
      {{ error }}
    </p>
    <p
      v-else-if="!defects.length && !suggestion"
      class="rdt-note"
      data-testid="result-defects-empty"
    >
      No defect and no pending suggestion for this test.
      <span class="rdt-dim">A failing run's unconfirmed failures pend as suggestions until triage confirms them.</span>
    </p>
    <template v-else>
      <!-- ── THE FILTERS (>10 defects only; the owner's refinement 3a):
           the same grammar as the other defect lists ── -->
      <div
        v-if="showFilters"
        class="rdt-filters"
      >
        <div
          class="rdt-chips"
          role="group"
          aria-label="Defect status filters"
        >
          <button
            v-for="c in ['', 'open', 'closed', 'suggested'] as const"
            :key="c"
            type="button"
            class="rdt-chip"
            :class="{ active: chip === c }"
            :aria-pressed="chip === c"
            :data-testid="`result-defects-chip-${c || 'total'}`"
            @click="chip = chip === c ? '' : c"
          >
            {{ c ? c : 'all' }}
          </button>
        </div>
        <TorFilter
          class="rdt-filter"
          :filter="filterText"
          context="defects"
          :project="project"
          placeholder="Filter defects: status, category, test case"
          label="Filter this test's defects"
          testid="result-defects-filter"
          @update:filter="filterText = $event"
        />
      </div>

      <!-- ── THE FLAT LIST: defects + the pending suggestion, TWO LINES
           per row (identity / facts), the inline actions on the row ── -->
      <ul
        class="rdt-rows"
        data-testid="result-defects-rows"
      >
        <li
          v-for="d in filteredDefects"
          :key="d.id"
        >
          <button
            type="button"
            class="rdt-row"
            :class="{ sel: expandedId === d.id }"
            :aria-expanded="expandedId === d.id"
            :data-testid="`result-defects-row-${d.id}`"
            :title="`${d.title}\n${d.id} · category ${d.category}`"
            @click="toggleRow(d.id)"
          >
            <span class="rdt-line1">
              <DefectStatusGlyph
                :status="d.state"
                :show-label="false"
              />
              <!-- round 3's P1-10: the entity-id law — TorEntityId owns
                   the id's rendering (never the old 9ch ellipsis span);
                   inside a clickable row, action stays none -->
              <TorEntityId
                :id="d.id"
                kind="defect"
                class="rdt-idc"
              />
              <span class="rdt-title">{{ d.title }}</span>
            </span>
            <span class="rdt-line2 tor-nums">
              <span class="rdt-fact">{{ stateLabel(d.state) }}</span>
              <span class="rdt-fact">{{ d.occurrences }}×</span>
              <span class="rdt-fact">category {{ d.category }}</span>
              <span class="rdt-fact">updated {{ relTime(d.updatedAt) }}</span>
            </span>
          </button>
          <!-- the expanded row: the actions -->
          <div
            v-if="expandedId === d.id"
            class="rdt-detail"
            data-testid="result-defects-detail"
          >
            <div class="rdt-actions">
              <button
                type="button"
                class="rdt-btn tor-hit"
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
              <router-link
                class="rdt-open tor-hit"
                :to="{ name: 'defect-detail', params: { ...projectParams(project), defectId: d.id } }"
                title="Open in Defects"
                :data-testid="`result-defects-open-${d.id}`"
              ><TorIcon
                name="external"
                :size="12"
              /> Open in Defects</router-link>
            </div>
            <IssueComposer
              v-if="composerOpen"
              :project="project"
              :defect-id="d.id"
              :defect-title="d.title"
              :open="true"
              @close="composerOpen = false"
            />
          </div>
        </li>

        <!-- the pending suggestion: the same two-line rhythm, the
             one-click Confirm riding line 1 (the tier law unchanged) -->
        <li
          v-if="filteredSuggestion && suggestion"
          class="rdt-sug"
        >
          <button
            type="button"
            class="rdt-row"
            :class="{ sel: expandedId === suggestion.id }"
            :aria-expanded="expandedId === suggestion.id"
            :data-testid="`result-defects-row-${suggestion.id}`"
            :title="`${suggestion.sampleMessage || suggestion.id}\n${suggestion.occurrences} occurrence${suggestion.occurrences === 1 ? '' : 's'}${needsStrip(suggestion) ? ' · the confirm strip states the consequence first' : ''}`"
            @click="toggleRow(suggestion.id)"
          >
            <span class="rdt-line1">
              <DefectStatusGlyph
                status="queue"
                :show-label="false"
              />
              <!-- the SUG- identity chip (the ULID law): the dismiss ask
                   names this id - it must exist on the surface it names.
                   TorEntityId (S6): inside a clickable row, action="none" -->
              <TorEntityId
                :id="suggestion.id"
                class="rdt-idc"
                kind="suggestion"
              />
              <span class="rdt-title">{{ suggestion.sampleMessage || shortId('suggestion', suggestion.id) }}</span>
              <!-- ONE-CLICK CONFIRM rides on the collapsed row (the
                   tier law: a T0 row fires here, a tiered one routes).
                   A control never stands inside another (fix-result-a11y):
                   the row keeps this empty room of the verb's own size, and
                   the verb itself is the row's next sibling, laid over it -->
              <span aria-hidden="true">
                <span
                  class="rdt-btn primary rdt-confirm-room"
                  :data-room="confirmWord"
                />
              </span>
            </span>
            <span class="rdt-line2 tor-nums">
              <span class="rdt-fact">{{ stateLabel('queue') }}</span>
              <span class="rdt-fact">{{ suggestion.occurrences }}×</span>
              <span class="rdt-fact">category {{ suggestion.category }}</span>
              <span class="rdt-fact">seen {{ relTime(suggestion.lastSeenAt) }}</span>
            </span>
          </button>
          <button
            type="button"
            class="rdt-btn primary rdt-confirm tor-hit"
            :disabled="confirming || draftInvalidFor(suggestion)"
            data-testid="result-defects-confirm"
            :title="draftInvalidFor(suggestion)
              ? 'The pattern edit cannot ride yet: both sides are empty or the server rejects the syntax'
              : needsStrip(suggestion)
                ? 'Open the registry: the confirm strip states the consequence first (the Signature tab there edits the pattern before the confirm)'
                : `Confirm: create the defect, attach its ${suggestion.occurrences} failure${suggestion.occurrences === 1 ? '' : 's'}${draftPairFor(suggestion) ? ', with the edited pattern' : ''}`"
            @click="confirmSuggestion(suggestion)"
          >
            {{ confirmWord }}
          </button>
          <!-- the expanded row: the consequence sentence, the DRAFT
               pattern editor (a T0 plain-create suggestion ONLY — the
               one-click path that confirms IN PLACE and carries the
               edit; a tiered row routes to the registry, where the
               draft editor lives on its own confirm paths, so the
               edit can never be dropped silently here), Dismiss -->
          <div
            v-if="expandedId === suggestion.id"
            class="rdt-detail"
            data-testid="result-defects-suggestion-detail"
          >
            <p class="rdt-sentence">
              {{ consequenceSentence(suggestion) }}
            </p>
            <PatternEditor
              v-if="isPlainCreate(suggestion) && !needsStrip(suggestion) && draftSuggestion"
              class="rdt-draft"
              :project="project"
              :draft="draftSuggestion"
              :occurrences="[]"
              @draft-change="draft = $event"
            />
            <div class="rdt-actions">
              <button
                type="button"
                class="rdt-btn tor-hit"
                :disabled="dismissing || dismissAskId === suggestion.id"
                :aria-expanded="dismissAskId === suggestion.id"
                data-testid="result-defects-dismiss"
                title="Dismiss: the failures stay unassigned"
                @click="dismissSuggestion(suggestion)"
              >
                {{ dismissing ? 'Dismissing…' : 'Dismiss' }}
              </button>
              <router-link
                class="rdt-open tor-hit"
                :to="{ name: 'defects', params: projectParams(project), query: { status: 'queue', s: suggestion.id } }"
                :title="needsStrip(suggestion) ? 'Open in Defects (the confirm strip states the consequence first)' : 'Open in Defects'"
                data-testid="result-defects-open-suggestion"
              ><TorIcon
                name="external"
                :size="12"
              /> Open in Defects</router-link>
            </div>
            <!-- the dismiss ask sits UNDER the actions (the UX review's
                 P2): the verb stays visible, the consequence follows -->
            <DismissSuggestionAsk
              v-if="dismissAskId === suggestion.id"
              class="rdt-dismiss-ask"
              :project="project"
              :suggestion="suggestion"
              :run-id="testrunId"
              @done="onDismissAskDone"
              @close="dismissAskId = ''"
            />
          </div>
        </li>
      </ul>
    </template>
  </div>
</template>

<style scoped>
.rdt {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  max-width: 860px;
}
.rdt-dim {
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
/* U12: the scope heading — the same grammar as the links block's
 * "This failure" head; the reach note names the cross-run universe */
.rdt-scope {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-muted);
}
.rdt-scope-reach {
  margin-left: 4px;
  font-weight: 400;
  color: var(--color-text-muted);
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

/* the >10 filter lane: the same grammar as the other defect lists */
.rdt-filters {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.rdt-chips {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
.rdt-chip {
  display: inline-flex;
  align-items: center;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.rdt-chip:hover:not(:disabled),
.rdt-chip:focus-visible {
  border-color: var(--color-border-strong);
  background: var(--color-control-bg-hover);
}
.rdt-chip.active {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}

/* ── the TWO-LINE rows (refinement 2): line 1 the identity (glyph +
 * id + title + the one-click verb), line 2 the facts ── */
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
  flex-direction: column;
  gap: 1px;
  width: 100%;
  padding: var(--tor-space-1-5) var(--tor-space-2);
  border: 1px solid transparent;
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
  border-color: var(--color-border-subtle);
  background: var(--color-control-bg-hover);
}
.rdt-row.sel {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rdt-line1 {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.rdt-line2 {
  display: flex;
  align-items: baseline;
  gap: 0;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  color: var(--color-text-muted);
  line-height: 1.3;
  padding-left: 26px;
}
.rdt-fact {
  flex: none;
}
.rdt-fact + .rtf-sep::before,
.rdt-fact + .rdt-fact::before {
  content: '·';
  margin: 0 5px;
  opacity: 0.7;
}
.rdt-row:hover .rdt-fact,
.rdt-row.sel .rdt-fact {
  color: var(--color-text-secondary);
}
/* fix-l21-muted-words-on-class-fills: the expanded defect's fact line (the
 * container) steps with its words: the muted-on-fill law (L21) applied at a
 * site its landed scanner cannot see (the row's fill arrives through a :class
 * binding). The line's own colour reaches whitespace alone (each fact is an
 * .rdt-fact, stepped above): the rule and its words now agree, and no pixel
 * moves. On the accent fill over the detail pane's primary surface the muted
 * tier reads 6.24:1 in the dark theme and 4.98:1 in the light; the secondary
 * tier reads 7.75:1 dark and 6.69:1 light. On the hovered row's fill over the
 * same surface the muted tier reads 4.52:1 in both themes, the secondary
 * 5.62:1 dark and 6.07:1 light (the contrast gate's measures). The row paints
 * the same hover fill on keyboard focus (its :focus-visible twin). The higher
 * specificity wins whatever the order */
.rdt-row:hover .rdt-line2,
.rdt-row:focus-visible .rdt-line2,
.rdt-row.sel .rdt-line2 {
  color: var(--color-text-secondary);
}
/* fix-entity-id-prefix-on-fill: the id's prefix steps with the row's three
 * fills (L21, the muted-on-fill law — a child's word under a host's fill;
 * the per-file scanner cannot see it). THE SHAPE: the step-up stands in the
 * fill's own file and reaches the id's ROOT (`.tor-eid` carries the prefix's
 * ink; the prefix span declares none), one rule, the hover and the
 * keyboard-focus parts first, the at-rest part (the selected row) last. On
 * the hover fill over the detail pane's primary surface the muted tier read
 * 4.52:1 in both themes: the secondary tier reads 6.07:1 light and 5.62:1
 * dark; on the selected row's accent fill 4.98:1 → 6.69:1 light and 6.24:1
 * → 7.75:1 dark. `.rdt-idc` declares no colour: the root's tier is the
 * primitive's alone */
.rdt-row:hover .tor-eid,
.rdt-row:focus-visible .tor-eid,
.rdt-row.sel .tor-eid {
  color: var(--color-text-secondary);
}
.rdt-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* the suggestion's Confirm, over the room its row keeps for it: the offsets
 * are the row's padding (.rdt-row's two tokens) plus its 1px border */
.rdt-sug {
  position: relative;
}
.rdt-confirm {
  position: absolute;
  top: calc(var(--tor-space-1-5) + 1px);
  right: calc(var(--tor-space-2) + 1px);
}
.rdt-confirm-room {
  visibility: hidden;
}
.rdt-confirm-room::after {
  content: attr(data-room);
}
/* pointing at Confirm is pointing at its row: the hover fill, and the words
 * stepped on it (L21), as when the verb stood inside */
.rdt-sug:has(> .rdt-confirm:hover) > .rdt-row:not(.sel) {
  border-color: var(--color-border-subtle);
  background: var(--color-control-bg-hover);
}
.rdt-sug:has(> .rdt-confirm:hover) > .rdt-row .rdt-line2,
.rdt-sug:has(> .rdt-confirm:hover) > .rdt-row .rdt-fact,
.rdt-sug:has(> .rdt-confirm:hover) > .rdt-row .tor-eid {
  color: var(--color-text-secondary);
}

/* ── the expanded row's detail ── */
.rdt-detail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  margin: 2px 8px 6px;
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
}
/* openspec fix-touch-rest (item 6d): under a finger the draft's Save and the
 * Dismiss under it stand far enough apart for both bands */
@media (pointer: coarse) {
  .rdt-draft + .rdt-actions {
    margin-top: var(--tor-space-2);
  }
}
.rdt-dismiss-ask {
  margin: var(--tor-space-2) 0 0;
}
.rdt-idc {
  flex: none;
  font-size: var(--tor-text-2xs);
}
.rdt-actions {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  align-items: center;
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
.rdt-open {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-link-text);
  font-size: var(--tor-text-min);
}
.rdt-open:hover,
.rdt-open:focus-visible {
  text-decoration: underline;
}
.rdt-sentence {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  overflow-wrap: anywhere;
}
</style>
