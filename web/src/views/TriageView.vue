<script setup lang="ts">
/**
 * Triage (add-ui-complete P3 + review D2 redesign): full-width tabbed
 * surface — Queue N · Defects N · Mutes N (count-badged tabs) with a
 * master-detail layout on the Queue tab: the fingerprint list on the
 * left, the selected suggestion's full context on the right
 * (fingerprint, occurrence count, AND the affected results — fetched via
 * the case-history API the suggestion's caseId addresses). No modal:
 * every action happens inline with optimistic removal, rollback + toast
 * on failure; failures render with the failed-status pairing on the
 * subtle background (AA), icon + label — color never alone.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type { Defect, HistoryItem, ListEnvelope, Mute, TriageSuggestion } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import StatusChip from '@/components/StatusChip.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'

const route = useRoute()
const toast = useToastStore()
const project = computed(() => (route.params.project as string) ?? '')

type Tab = 'queue' | 'defects' | 'mutes'
const tab = ref<Tab>((route.query.tab as Tab) || 'queue')

const queue = ref<TriageSuggestion[]>([])
const defects = ref<Defect[]>([])
const mutes = ref<Mute[]>([])
// Badge counts: the list envelopes' page.total (the truth), NOT the
// capped fetched-page length — 'Queue 25 forever' was the fetch cap
// leaking into the UI (review honesty finding).
const queueTotal = ref(0)
const defectsTotal = ref(0)
const mutesTotal = ref(0)
const loading = ref(true)
const error = ref<Error | null>(null)
const acting = ref('') // id of the in-flight action (disables its controls)

async function load() {
  loading.value = true
  error.value = null
  try {
    const [q, d, m] = await Promise.all([
      api<ListEnvelope<TriageSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25 },
      }).catch((): ListEnvelope<TriageSuggestion> => ({ data: [] })),
      api<ListEnvelope<Defect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 15, state: 'open' },
      }).catch((): ListEnvelope<Defect> => ({ data: [] })),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { limit: 10 },
      }).catch((): ListEnvelope<Mute> => ({ data: [] })),
    ])
    queue.value = q.data
    defects.value = d.data
    mutes.value = m.data
    queueTotal.value = q.page?.total ?? q.data.length
    defectsTotal.value = d.page?.total ?? d.data.length
    mutesTotal.value = m.page?.total ?? m.data.length
    if (selected.value && !queue.value.some((s) => s.id === selected.value)) {
      selected.value = queue.value[0]?.id ?? ''
    }
  } catch (err) {
    error.value = err as Error
  } finally {
    loading.value = false
  }
}
onMounted(load)

const tabs = computed(() => [
  { key: 'queue' as Tab, label: 'Queue', count: queueTotal.value, testid: 'triage-tab-queue' },
  { key: 'defects' as Tab, label: 'Defects', count: defectsTotal.value, testid: 'triage-tab-defects' },
  { key: 'mutes' as Tab, label: 'Mutes', count: mutesTotal.value, testid: 'triage-tab-mutes' },
])

// --- queue master-detail ------------------------------------------------------

/** the selected suggestion (first by default; survives reloads by id) */
const selected = ref('')
watch(queue, (q) => {
  if (!q.some((s) => s.id === selected.value)) selected.value = q[0]?.id ?? ''
})
const selectedSuggestion = computed(
  () => queue.value.find((s) => s.id === selected.value) ?? null,
)

/** Affected results: the suggestion's case history, newest first — the
 *  runs behind the occurrence count (review D2: the detail pane must show
 *  the affected tests/results; this is the API that answers it). */
const affected = ref<HistoryItem[]>([])
const affectedLoading = ref(false)
let affSeq = 0

watch(
  () => [project.value, selectedSuggestion.value?.caseId],
  async ([, caseId]) => {
    affected.value = []
    if (!caseId) return
    const mySeq = ++affSeq
    affectedLoading.value = true
    try {
      const env = await api<ListEnvelope<HistoryItem>>(
        `/api/v1/projects/${project.value}/testcases/${caseId}/results`,
        { params: { limit: 8, order: 'created:desc' } },
      )
      if (mySeq === affSeq) affected.value = env.data
    } catch {
      /* the history is context, not a gate — the pane renders without it */
    } finally {
      if (mySeq === affSeq) affectedLoading.value = false
    }
  },
  { immediate: true },
)

// --- queue: confirm / dismiss (optimistic, inline — no modal) -----------------

async function confirmSuggestion(s: TriageSuggestion) {
  acting.value = s.id
  const prev = queue.value
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/triage/queue/${s.id}/confirm`, {
      method: 'POST',
      body: {},
    })
    toast.success(`Confirmed: defect created & linked (${s.sampleMessage ? s.sampleMessage.slice(0, 40) : s.id.slice(0, 10)}…)`)
    void load() // defects list grew
  } catch (err) {
    queue.value = prev // rollback
    toast.error(`Confirm failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

async function dismissSuggestion(s: TriageSuggestion) {
  acting.value = s.id
  const prev = queue.value
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  queueTotal.value = Math.max(0, queueTotal.value - 1) // badge follows
  try {
    await api(`/api/v1/projects/${project.value}/triage/queue/${s.id}/dismiss`, {
      method: 'POST',
      body: {},
    })
    toast.info('Suggestion dismissed')
  } catch (err) {
    queue.value = prev // rollback
    queueTotal.value += 1 // badge rollback
    toast.error(`Dismiss failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- defects: state transitions ---------------------------------------------

const DEFECT_STATES = ['new', 'known', 'fixed', 'verified', 'invalid'] as const
const stateOptions = DEFECT_STATES.map((s) => ({ label: s, value: s }))

async function transition(d: Defect, to: string) {
  if (to === d.state) return
  acting.value = d.id
  const prev = d.state
  d.state = to // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/defects/${d.id}/transition`, {
      method: 'POST',
      body: { to },
    })
    toast.success(`Defect → ${to}${to === 'fixed' || to === 'invalid' ? ' (defect-driven mutes lifted)' : ''}`)
    void load() // open list may shrink
  } catch (err) {
    d.state = prev // rollback
    toast.error(`Transition failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- mutes: lift ---------------------------------------------------------------

async function liftMute(m: Mute) {
  acting.value = m.id
  const prev = mutes.value
  mutes.value = prev.filter((x) => x.id !== m.id) // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/mutes/${m.id}`, { method: 'DELETE' })
    toast.success(`Mute lifted${m.caseName ? `: ${m.caseName}` : ''}`)
  } catch (err) {
    mutes.value = prev // rollback
    toast.error(`Unmute failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}
</script>

<template>
  <section class="triage">
    <header class="head">
      <div>
        <h1 class="title">
          Triage
        </h1>
        <p class="subtitle">
          Confirm or dismiss failure-signature suggestions, move defects through their
          states, lift mutes — actions apply immediately.
        </p>
      </div>
    </header>

    <!-- count-badged tab bar (review D2): one surface, three lanes -->
    <div
      class="tabs"
      role="tablist"
      aria-label="Triage sections"
    >
      <button
        v-for="t in tabs"
        :key="t.key"
        class="tab"
        type="button"
        role="tab"
        :aria-selected="tab === t.key"
        :data-testid="t.testid"
        @click="tab = t.key"
      >
        {{ t.label }}
        <span
          class="tab-count tor-nums"
          :class="{ zero: !t.count }"
        >{{ t.count }}</span>
      </button>
    </div>

    <LoadingSkeleton v-if="loading" />
    <ErrorState
      v-else-if="error"
      :message="error.message"
      @retry="load"
    />
    <template v-else>
      <!-- QUEUE: master-detail — list left, full context right -->
      <div
        v-if="tab === 'queue'"
        class="master-detail"
        data-testid="triage-queue"
      >
        <div class="master">
          <EmptyState
            v-if="!queue.length"
            title="Queue is empty"
            hint="Nothing is waiting for a triage decision."
          />
          <ul
            v-else
            class="qlist"
          >
            <li
              v-for="q in queue"
              :key="q.id"
            >
              <button
                class="qitem"
                type="button"
                :class="{ on: q.id === selected }"
                :data-suggestion="q.id"
                :aria-current="q.id === selected ? 'true' : undefined"
                @click="selected = q.id"
              >
                <span class="qkind">{{ q.kind }}</span>
                <span class="qname">{{ q.sampleMessage || q.id.slice(0, 24) }}</span>
                <span class="qmeta tor-nums">
                  {{ q.occurrences }}× · {{ relTime(q.lastSeenAt) }}
                </span>
              </button>
            </li>
          </ul>
        </div>

        <div
          class="detail"
          data-testid="triage-detail"
        >
          <template v-if="selectedSuggestion">
            <div class="detail-head">
              <div class="detail-head-main">
                <span class="qkind">{{ selectedSuggestion.kind }} suggestion</span>
                <StatusChip
                  :status="selectedSuggestion.sampleStatus || 'unknown'"
                  compact
                />
              </div>
              <div class="qactions">
                <button
                  class="btn primary"
                  type="button"
                  :disabled="acting === selectedSuggestion.id"
                  :title="`Confirm: create the known defect, link the case, attach, policy-mute (${selectedSuggestion.category})`"
                  data-testid="triage-confirm"
                  @click="confirmSuggestion(selectedSuggestion)"
                >
                  Confirm
                </button>
                <button
                  class="btn"
                  type="button"
                  :disabled="acting === selectedSuggestion.id"
                  data-testid="triage-dismiss"
                  @click="dismissSuggestion(selectedSuggestion)"
                >
                  Dismiss
                </button>
              </div>
            </div>

            <p class="dmsg">
              {{ selectedSuggestion.sampleMessage || '(no sample message)' }}
            </p>

            <dl class="dfacts">
              <div>
                <dt>Fingerprint</dt>
                <dd class="tor-mono">
                  {{ selectedSuggestion.fingerprint || selectedSuggestion.id }}
                </dd>
              </div>
              <div>
                <dt>Occurrences</dt>
                <dd class="tor-nums">
                  {{ selectedSuggestion.occurrences }}× · first {{ relTime(selectedSuggestion.firstSeenAt) }}
                  · last {{ relTime(selectedSuggestion.lastSeenAt) }}
                </dd>
              </div>
              <div>
                <dt>Category</dt>
                <dd>{{ selectedSuggestion.category }}</dd>
              </div>
              <div>
                <dt>Case</dt>
                <dd>
                  <router-link
                    class="tor-mono dcase"
                    :to="{ name: 'case-detail', params: { project: project, caseId: selectedSuggestion.caseId } }"
                  >{{ selectedSuggestion.caseId.slice(0, 14) }}</router-link>
                </dd>
              </div>
            </dl>

            <details
              v-if="selectedSuggestion.sampleTrace"
              class="dtrace"
            >
              <summary>Sample trace</summary>
              <pre class="tor-mono">{{ selectedSuggestion.sampleTrace }}</pre>
            </details>

            <section
              class="affected"
              aria-label="Affected results"
            >
              <h3>Affected results <span class="tor-nums affected-n">{{ affected.length }}</span></h3>
              <p
                v-if="affectedLoading"
                class="affected-note"
              >
                loading runs…
              </p>
              <p
                v-else-if="!affected.length"
                class="affected-note"
              >
                No retained runs for this case yet.
              </p>
              <ul
                v-else
                class="arows"
                data-testid="triage-affected"
              >
                <li
                  v-for="h in affected"
                  :key="h.id"
                  class="arow"
                >
                  <StatusChip
                    :status="h.status"
                    compact
                  />
                  <router-link
                    class="arow-testrun tor-mono"
                    :to="{ name: 'testrun-detail', params: { project: project, testrunId: h.testrun.id }, query: { r: h.id } }"
                    :title="`open ${h.testrun.externalRef || h.testrun.id} on this run`"
                  >{{ h.testrun.externalRef || h.testrun.title || h.testrun.id.slice(0, 14) }}</router-link>
                  <span
                    v-if="h.message"
                    class="arow-msg"
                    :title="h.message"
                  >{{ h.message }}</span>
                  <span class="arow-meta tor-nums">{{ humanDuration(h.duration) }} · {{ relTime(h.createdAt) }}</span>
                </li>
              </ul>
            </section>
          </template>
          <EmptyState
            v-else
            title="Nothing selected"
            hint="Pick a suggestion on the left to see its full context."
          />
        </div>
      </div>

      <!-- DEFECTS: full-width list with inline state transitions -->
      <div
        v-else-if="tab === 'defects'"
        class="panel"
      >
        <EmptyState
          v-if="!defects.length"
          title="No open defects"
          hint="Confirmed suggestions create defects here."
        />
        <ul
          v-else
          class="rows"
          data-testid="defect-list"
        >
          <li
            v-for="d in defects"
            :key="d.id"
            class="row drow"
            :data-defect="d.id"
          >
            <div class="row-main">
              <span class="qname">{{ d.title }}</span>
              <span class="row-sub">
                {{ d.category }} · {{ d.occurrences }}× · updated {{ relTime(d.updatedAt) }}
              </span>
            </div>
            <span
              class="state-chip"
              :data-state="d.state"
            >{{ d.state }}</span>
            <div
              class="state-select"
              :title="'State machine: new→known→fixed→verified (+invalid); fixed/invalid lift defect-driven mutes'"
            >
              <NSelect
                :value="d.state"
                :options="stateOptions"
                size="small"
                :disabled="acting === d.id"
                style="width: 116px"
                :aria-label="`Defect state for ${d.title}`"
                @update:value="(to: string) => transition(d, to)"
              />
            </div>
          </li>
        </ul>
      </div>

      <!-- MUTES -->
      <div
        v-else
        class="panel"
      >
        <EmptyState
          v-if="!mutes.length"
          title="No active mutes"
          hint="Mutes appear when a defect is confirmed (policy mute) or created from a case."
        />
        <ul
          v-else
          class="rows"
          data-testid="mute-list"
        >
          <li
            v-for="m in mutes"
            :key="m.id"
            class="row"
            :data-mute="m.id"
          >
            <div class="row-main">
              <span class="qname">{{ m.caseName || m.caseId.slice(0, 14) }}</span>
              <span class="row-sub">{{ m.reason }}<template v-if="m.until">
                · until {{ relTime(m.until) }}</template></span>
            </div>
            <span
              v-if="m.defectId"
              class="row-sub"
              :title="'defect-driven: lifts automatically when the defect is fixed/invalid'"
            >policy</span>
            <button
              class="btn"
              type="button"
              :disabled="acting === m.id"
              @click="liftMute(m)"
            >
              Lift
            </button>
          </li>
        </ul>
      </div>
    </template>
  </section>
</template>

<style scoped>
.triage {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 70ch;
}

/* tabs: count-badged, full-width surface (review D2) */
.tabs {
  display: flex;
  gap: var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-space-3);
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tab:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.tab[aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  border-bottom-color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.tab-count {
  padding: 0 7px;
  border-radius: var(--tor-control-radius);
  font-size: var(--tor-text-xs);
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tab-count.zero {
  background: var(--color-control-bg-hover);
  color: var(--color-text-muted);
}

/* master-detail: queue list left, full context right */
.master-detail {
  display: grid;
  grid-template-columns: minmax(300px, 2fr) 3fr;
  gap: var(--tor-space-4);
  align-items: start;
}
@media (max-width: 980px) {
  .master-detail {
    grid-template-columns: 1fr;
  }
}
.master,
.detail,
.panel {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
}
.qlist {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.qitem {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  width: 100%;
  padding: var(--tor-space-2);
  border: 0;
  border-radius: var(--tor-control-radius);
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.qitem:hover {
  background: var(--color-row-bg-hover);
}
.qitem:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.qitem.on {
  background: var(--color-nav-item-bg-active);
}
.qname {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.qmeta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

.detail-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.detail-head-main {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.dmsg {
  margin: var(--tor-space-2) 0;
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.dfacts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: var(--tor-space-2) var(--tor-space-4);
  margin: 0 0 var(--tor-space-3);
  padding: var(--tor-space-3) 0 0;
  border-top: 1px solid var(--color-border-subtle);
}
.dfacts dt {
  font-size: var(--tor-text-xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  margin-bottom: 2px;
}
.dfacts dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.dcase {
  color: var(--color-link-text);
  text-decoration: none;
}
.dcase:hover {
  text-decoration: underline;
}
.dtrace summary {
  cursor: pointer;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.dtrace pre {
  margin: var(--tor-space-2) 0 0;
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-control-radius);
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  max-height: 200px;
  overflow: auto;
  white-space: pre-wrap;
}

.affected {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
}
.affected h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.affected-n {
  color: var(--color-text-secondary);
  font-weight: 400;
}
.affected-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.arows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.arow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.arow:last-child {
  border-bottom: 0;
}
.arow-testrun {
  color: var(--color-link-text);
  text-decoration: none;
  white-space: nowrap;
}
.arow-testrun:hover {
  text-decoration: underline;
}
.arow-msg {
  flex: 1;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.arow-meta {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}

.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.row:last-child {
  border-bottom: 0;
}
.row-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.row-sub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.qkind {
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  font-size: 11px;
  color: var(--color-text-muted);
  white-space: nowrap;
}
.qactions {
  display: flex;
  gap: 6px;
}
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-control-radius);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  color: var(--color-intent-primary-on-bg);
}
.state-chip {
  padding: 1px 8px;
  border-radius: var(--tor-control-radius);
  font-size: 11px;
  border: 1px solid var(--color-border-default);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.drow {
  flex-wrap: wrap;
}
.state-select {
  display: inline-flex;
}
</style>
