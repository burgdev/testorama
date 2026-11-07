<script setup lang="ts">
/**
 * Defects (openspec add-ui-nav, task 1.4 — TriageView renamed + deepened
 * to the TestOps defect-overview pattern): three lanes as tabs —
 * Defects · Queue · Mutes — where the Defects tab is a master-detail
 * registry: sortable columns, bulk-select with bulk transitions, an
 * Open|Closed lifecycle switch, server-side title search, and a detail
 * pane carrying provenance ("created from test run X / last found at
 * test run Y"), per-testrun stacked red/green health bars, and the
 * affected cases. No modal: every action is inline, optimistic, rolled
 * back + toasted on failure.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type {
  Defect,
  DefectLink,
  DefectOccurrence,
  EffectiveResolution,
  HistoryItem,
  ListEnvelope,
  Mute,
  TestRunItem,
} from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import StatusChip from '@/components/StatusChip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import EmptyState from '@/components/EmptyState.vue'
import TorIcon from '@/components/TorIcon.vue'
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import {
  generatePatterns,
  type SignatureDefect,
  type SignatureSuggestion,
} from '@/components/defects/signature'

const route = useRoute()
const router = useRouter()
const toast = useToastStore()
const project = computed(() => (route.params.project as string) ?? '')

type Tab = 'defects' | 'queue' | 'mutes'
/** whether the URL chose the tab (a deep link always wins; only a bare
 *  landing may auto-pick the lane with the work in it) */
const tabFromUrl = !!(route.query.tab as Tab)
const tab = ref<Tab>((route.query.tab as Tab) || 'defects')

const loading = ref(true)
const error = ref<Error | null>(null)
const acting = ref('') // id of the in-flight action (disables its controls)

// badge counts: list envelopes' page.total (the truth), never the capped
// fetched-page length — 'Queue 25 forever' was the fetch cap leaking in.
const queueTotal = ref(0)
const openTotal = ref(0)
const closedTotal = ref(0)
const mutesTotal = ref(0)

const tabs = computed(() => [
  { key: 'defects' as Tab, label: 'Defects', count: openTotal.value, testid: 'triage-tab-defects' },
  { key: 'queue' as Tab, label: 'Queue', count: queueTotal.value, testid: 'triage-tab-queue' },
  { key: 'mutes' as Tab, label: 'Mutes', count: mutesTotal.value, testid: 'triage-tab-mutes' },
])

watch(tab, (t) => {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && k !== 'tab') q[k] = String(v)
  }
  if (t !== 'defects') q.tab = t
  router.replace({ query: q })
})

// --- defects registry (master) ----------------------------------------------------

const CLOSED_STATES = ['fixed', 'verified', 'invalid']

/** Open shows the open set; Closed fetches the server's closed set
 *  (state=closed — fixed|verified|invalid) with its own page: the badge
 *  reads page.total (server truth), so >60-closed projects show the
 *  honest count over an honestly-paged table. */
const lifecycle = ref<'open' | 'closed'>('open')
const openRows = ref<SignatureDefect[]>([])
const closedRows = ref<SignatureDefect[]>([])
const search = ref('')
let searchTimer: ReturnType<typeof setTimeout> | null = null

type SortKey = 'title' | 'occurrences' | 'cases' | 'lastFound' | 'updated'
const sortKey = ref<SortKey>('updated')
const sortDir = ref<'asc' | 'desc'>('desc')

const selectedIds = ref<Set<string>>(new Set())
const selectedDefectId = ref('')

const sortValue = (d: Defect, k: SortKey): string | number => {
  switch (k) {
    case 'title':
      return d.title.toLowerCase()
    case 'occurrences':
      return d.occurrences
    case 'cases':
      return d.caseCount ?? 0
    case 'lastFound':
      return d.lastOccurrenceAt ?? d.updatedAt
    case 'updated':
      return d.updatedAt
  }
}

const rows = computed(() => {
  const base = lifecycle.value === 'open' ? openRows.value : closedRows.value
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...base].sort((a, b) => {
    const va = sortValue(a, sortKey.value)
    const vb = sortValue(b, sortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
})

const allShownSelected = computed(
  () => rows.value.length > 0 && rows.value.every((d) => selectedIds.value.has(d.id)),
)

function toggleSort(k: SortKey) {
  if (sortKey.value === k) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = k
    sortDir.value = k === 'title' ? 'asc' : 'desc'
  }
}

function sortAria(k: SortKey): 'ascending' | 'descending' | undefined {
  return sortKey.value === k ? (sortDir.value === 'desc' ? 'descending' : 'ascending') : undefined
}

function toggleRow(d: Defect, on: boolean) {
  const next = new Set(selectedIds.value)
  if (on) next.add(d.id)
  else next.delete(d.id)
  selectedIds.value = next
}

function toggleAll(on: boolean) {
  selectedIds.value = on ? new Set(rows.value.map((d) => d.id)) : new Set()
}

const DEFECT_STATES = ['new', 'known', 'fixed', 'verified', 'invalid'] as const
const stateOptions = DEFECT_STATES.map((s) => ({ label: s, value: s }))

async function load() {
  loading.value = true
  error.value = null
  try {
    const [q, open, closed, m] = await Promise.all([
      api<ListEnvelope<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25 },
      }).catch((): ListEnvelope<SignatureSuggestion> => ({ data: [] })),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 30, state: 'open', ...(search.value ? { q: search.value } : {}) },
      }).catch((): ListEnvelope<SignatureDefect> => ({ data: [] })),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 60, state: 'closed', ...(search.value ? { q: search.value } : {}) },
      }).catch((): ListEnvelope<SignatureDefect> => ({ data: [] })),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { limit: 10 },
      }).catch((): ListEnvelope<Mute> => ({ data: [] })),
    ])
    queue.value = q.data
    queueTotal.value = q.page?.total ?? q.data.length
    openRows.value = open.data
    openTotal.value = open.page?.total ?? open.data.length
    closedRows.value = closed.data
    closedTotal.value = closed.page?.total ?? closed.data.length
    mutes.value = m.data
    mutesTotal.value = m.page?.total ?? m.data.length
    // DEFAULT TO THE WORK (ux-overhaul P2): a bare landing with zero open
    // defects but a non-empty triage queue opens on Queue — the tab with
    // the decision waiting, never an empty registry plus a buried badge
    if (!tabFromUrl && tab.value === 'defects' && openTotal.value === 0 && queueTotal.value > 0) {
      tab.value = 'queue'
    }
    if (selected.value && !queue.value.some((s) => s.id === selected.value)) {
      selected.value = queue.value[0]?.id ?? ''
    }
    // selection survives reloads only for rows still shown
    const shown = new Set([...openRows.value, ...closedRows.value].map((d) => d.id))
    selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
    if (selectedDefectId.value && !shown.has(selectedDefectId.value)) selectedDefectId.value = ''
  } catch (err) {
    error.value = err as Error
  } finally {
    loading.value = false
  }
}
onMounted(load)

watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => void load(), 300)
})
onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})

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
    void load() // the open/closed sets re-shuffle
  } catch (err) {
    d.state = prev // rollback
    toast.error(`Transition failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

/** bulk transitions ride the bulk endpoint (cap 500; per-id failures
 *  counted server-side) — optimistic deselect, then an honest reload. */
async function bulkTransition(to: string) {
  const ids = [...selectedIds.value]
  if (!ids.length) return
  acting.value = 'bulk'
  try {
    const res = await api<{ data: { applied: number; failed: number } }>(
      `/api/v1/projects/${project.value}/defects/bulk`,
      { method: 'POST', body: { ids, action: 'transition', to } },
    )
    const { applied, failed } = res.data
    if (applied) toast.success(`${applied} defect${applied === 1 ? '' : 's'} → ${to}`)
    if (failed) toast.error(`${failed} transition${failed === 1 ? '' : 's'} failed (state machine rejected)`)
    selectedIds.value = new Set()
    void load()
  } catch (err) {
    toast.error(`Bulk action failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- defect detail (the right pane) ------------------------------------------------
//
// GET defects/{id} → defect + links (affected cases) + occurrences (the
// provenance + per-run facts). Occurrences group by testrun: red = this
// defect's results in that run, green = the run's remaining results
// (run counters fetched per shown run — bounded at 5).

const detail = ref<{
  defect: SignatureDefect
  links: DefectLink[]
  occurrences: DefectOccurrence[]
  resolutionPolicy?: EffectiveResolution
} | null>(null)
const detailLoading = ref(false)
let dseq = 0

interface RunHealth {
  testrunId: string
  red: number
  green: number | null
  total: number | null
  lastAt: number
}
const runHealth = ref<RunHealth[]>([])

watch(
  [selectedDefectId, tab],
  async ([id, t]) => {
    if (t !== 'defects' || !id) {
      detail.value = null
      runHealth.value = []
      return
    }
    const mySeq = ++dseq
    detailLoading.value = true
    detail.value = null
    try {
      const res = await api<{
        data: {
          defect: SignatureDefect
          links: DefectLink[]
          occurrences: DefectOccurrence[]
          resolutionPolicy?: EffectiveResolution
        }
      }>(`/api/v1/projects/${project.value}/defects/${id}`)
      if (mySeq !== dseq) return
      detail.value = res.data
      await loadRunHealth(res.data.occurrences, mySeq)
    } catch {
      if (mySeq === dseq) detail.value = null
    } finally {
      if (mySeq === dseq) detailLoading.value = false
    }
  },
  { immediate: true },
)

/** pattern ops (editor save/clear, merge) swap the defect in place: refetch
 *  the detail (occurrences re-shuffled) + the registry lanes */
async function reloadDetail() {
  const id = selectedDefectId.value
  if (!id) return
  const mySeq = ++dseq
  try {
    const res = await api<{
      data: {
        defect: SignatureDefect
        links: DefectLink[]
        occurrences: DefectOccurrence[]
        resolutionPolicy?: EffectiveResolution
      }
    }>(`/api/v1/projects/${project.value}/defects/${id}`)
    if (mySeq !== dseq) return
    detail.value = res.data
    await loadRunHealth(res.data.occurrences, mySeq)
  } catch {
    /* keep the previous detail; the toasts already said what happened */
  }
  void load()
}

/** match_source visibility + the merge target picker feed off the same rows */
const isOverridden = computed(() => detail.value?.defect.matchSource === 'override')
const mergeCandidates = computed(() =>
  rows.value.filter(
    (d) => d.id !== detail.value?.defect.id && ['new', 'known', 'fixed'].includes(d.state),
  ),
)

async function loadRunHealth(occs: DefectOccurrence[], mySeq: number) {
  // group by run, newest run first, bounded to the 5 most recent
  const byRun = new Map<string, { red: number; lastAt: number }>()
  for (const o of occs) {
    const cur = byRun.get(o.testrunId) ?? { red: 0, lastAt: 0 }
    cur.red += 1
    cur.lastAt = Math.max(cur.lastAt, o.createdAt)
    byRun.set(o.testrunId, cur)
  }
  const top = [...byRun.entries()]
    .sort((a, b) => b[1].lastAt - a[1].lastAt)
    .slice(0, 5)
  const health: RunHealth[] = top.map(([testrunId, v]) => ({
    testrunId,
    red: v.red,
    green: null,
    total: null,
    lastAt: v.lastAt,
  }))
  runHealth.value = health
  // run totals for the green share (a miss keeps the bar red-only)
  await Promise.allSettled(
    health.map(async (h, i) => {
      try {
        const env = await api<{ data: TestRunItem }>(
          `/api/v1/projects/${project.value}/testruns/${h.testrunId}`,
        )
        if (mySeq !== dseq) return
        const total = env.data.counters.total
        health[i] = { ...h, total, green: Math.max(0, total - h.red) }
        runHealth.value = [...health]
      } catch {
        /* red-only bar: the run may be compacted away */
      }
    }),
  )
}

/** provenance: first + last occurrence, addressed as deep links */
const provenance = computed(() => {
  const occs = detail.value?.occurrences ?? []
  if (!occs.length) return null
  let first = occs[0]
  let last = occs[0]
  for (const o of occs) {
    if (o.createdAt < first.createdAt) first = o
    if (o.createdAt > last.createdAt) last = o
  }
  return { first, last }
})

// --- resolution policy (add-resolution-policies): badge + override ------

const SOURCE_WORD: Record<string, string> = {
  override: 'this defect',
  project: 'the project policy',
  global: 'the global policy',
  default: 'the built-in default',
}

/** the effective policy in one glance (the provenance badge) */
const resolutionSummary = computed(() => {
  const eff = detail.value?.resolutionPolicy
  if (!eff) return null
  const p = eff.policy
  const bits: string[] = [p.mode]
  if (p.mode === 'occurrence') bits.push(`N=${p.n ?? 3}`)
  const days = p.withinDays ?? 0
  if (p.mode === 'quietWindow') bits.push(`${days || 'config'} day quiet window`)
  else bits.push(days ? `bounded by ${days}d` : 'unbounded')
  return { text: bits.join(' · '), source: SOURCE_WORD[eff.source] ?? eff.source, eff }
})

/** the per-defect override editor (partial; empty = inherit) */
const ovMode = ref<'' | 'manual' | 'occurrence' | 'quietWindow'>('')
const ovN = ref<number | null>(null)
const ovDays = ref<number | null>(null)
const ovSaving = ref(false)

watch(detail, (d) => {
  const ov = d?.defect.resolutionOverride
  ovMode.value = (ov?.mode as typeof ovMode.value) ?? ''
  ovN.value = ov?.n ?? null
  ovDays.value = ov?.withinDays ?? null
})

const ovDirty = computed(() => {
  const ov = detail.value?.defect.resolutionOverride
  return (
    JSON.stringify({ m: ovMode.value, n: ovN.value, d: ovDays.value }) !==
    JSON.stringify({ m: ov?.mode ?? '', n: ov?.n ?? null, d: ov?.withinDays ?? null })
  )
})

async function saveOverride() {
  const d = detail.value?.defect
  if (!d) return
  ovSaving.value = true
  try {
    const body: Record<string, unknown> = {}
    if (ovMode.value) body.mode = ovMode.value
    if (ovN.value !== null) body.n = ovN.value
    if (ovDays.value !== null) body.withinDays = ovDays.value
    await api(`/api/v1/projects/${project.value}/defects/${d.id}/resolution-policy`, {
      method: 'PUT',
      body,
    })
    toast.success('Verification policy set for this defect')
    const res = await api<{ data: { defect: Defect; resolutionPolicy?: EffectiveResolution } }>(
      `/api/v1/projects/${project.value}/defects/${d.id}`,
    )
    detail.value = { defect: res.data.defect, links: detail.value?.links ?? [], occurrences: detail.value?.occurrences ?? [], resolutionPolicy: res.data.resolutionPolicy }
  } catch (err) {
    toast.error(`Policy not saved: ${(err as Error).message}`)
  } finally {
    ovSaving.value = false
  }
}

async function clearOverride() {
  const d = detail.value?.defect
  if (!d) return
  ovSaving.value = true
  try {
    await api(`/api/v1/projects/${project.value}/defects/${d.id}/resolution-policy`, { method: 'DELETE' })
    toast.success('This defect inherits the project policy again')
    const res = await api<{ data: { defect: Defect; resolutionPolicy?: EffectiveResolution } }>(
      `/api/v1/projects/${project.value}/defects/${d.id}`,
    )
    detail.value = { defect: res.data.defect, links: detail.value?.links ?? [], occurrences: detail.value?.occurrences ?? [], resolutionPolicy: res.data.resolutionPolicy }
  } catch (err) {
    toast.error(`Policy not cleared: ${(err as Error).message}`)
  } finally {
    ovSaving.value = false
  }
}

// --- queue (master-detail, unchanged pattern) --------------------------------------

const queue = ref<SignatureSuggestion[]>([])
const mutes = ref<Mute[]>([])
const selected = ref('')
watch(queue, (q) => {
  if (!q.some((s) => s.id === selected.value)) selected.value = q[0]?.id ?? ''
})
const selectedSuggestion = computed(
  () => queue.value.find((s) => s.id === selected.value) ?? null,
)

/** the suggestion popover's generated pair: suggestions carry the stored
 *  signature, the regex pair is generated client-side (the GeneratePatterns
 *  port) — identical to what the created defect will carry */
function suggestionGenerated(s: SignatureSuggestion) {
  return s.signature ? generatePatterns(s.signature) : { message: '', trace: '' }
}

/** message-tier rows (confidence medium, candidate linked) are one-click
 *  MERGES on the confirm endpoint: attach + case link, no fingerprint rewrite */
const queueMerge = computed(() => {
  const s = selectedSuggestion.value
  return !!s && s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
})
const confirmLabel = computed(() => {
  const s = selectedSuggestion.value
  if (!s) return 'Confirm'
  if (s.kind === 'verify') return 'Verify'
  if (queueMerge.value) return 'Merge'
  return 'Confirm'
})
const confirmTitle = computed(() => {
  const s = selectedSuggestion.value
  if (!s) return ''
  if (s.kind === 'verify')
    return 'Verify the defect: the withinDays bound passed without N consecutive green runs'
  if (queueMerge.value)
    return 'One-click merge: attach this occurrence, link the case, policy-mute it. The fingerprint is not rewritten.'
  return `Confirm: create the known defect, link the case, attach, policy-mute (${s.category})`
})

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

/** open a defect from the queue's verify row in the Defects lane */
function openDefect(id: string) {
  if (!id) return
  selectedDefectId.value = id
  tab.value = 'defects'
}

async function confirmSuggestion(s: SignatureSuggestion) {
  acting.value = s.id
  const prev = queue.value
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  const merging = s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
  try {
    await api(`/api/v1/projects/${project.value}/triage/queue/${s.id}/confirm`, {
      method: 'POST',
      body: merging ? { note: 'merged from the triage queue: attach + case link' } : {},
    })
    if (s.kind === 'verify') {
      toast.success('Defect verified: the human decision is recorded')
    } else if (merging) {
      toast.success(
        `Merged into defect ${s.defectId!.slice(0, 10)}: occurrence attached, case linked (fingerprint untouched)`,
      )
    } else {
      toast.success(`Confirmed: defect created & linked (${s.sampleMessage ? s.sampleMessage.slice(0, 40) : s.id.slice(0, 10)}…)`,
      )
    }
    void load() // defects registry grew
  } catch (err) {
    queue.value = prev // rollback
    toast.error(`${merging ? 'Merge' : 'Confirm'} failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

async function dismissSuggestion(s: SignatureSuggestion) {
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

// --- mutes --------------------------------------------------------------------------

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

const sortedMutes = computed(() => mutes.value)
</script>

<template>
  <section class="defects">
    <header class="head">
      <div>
        <h1 class="title">
          Defects
        </h1>
        <p class="subtitle">
          Confirm failure-signature suggestions, move defects through their states, lift mutes:
          every action applies immediately.
        </p>
      </div>
    </header>

    <!-- count-badged tab bar: one surface, three lanes -->
    <div
      class="tabs"
      role="tablist"
      aria-label="Defects sections"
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
      <!-- DEFECTS: sortable registry + bulk-select, master-detail -->
      <div
        v-if="tab === 'defects'"
        class="master-detail"
        data-testid="defect-list"
      >
        <div class="master">
          <div class="reg-toolbar">
            <div
              class="segmented"
              role="tablist"
              aria-label="Defect lifecycle"
            >
              <button
                v-for="lk in ['open', 'closed'] as const"
                :key="lk"
                class="seg"
                type="button"
                role="tab"
                :aria-selected="lifecycle === lk"
                :data-testid="`lifecycle-${lk}`"
                @click="lifecycle = lk"
              >
                {{ lk === 'open' ? 'Open' : 'Closed' }}
                <span class="seg-n tor-nums">{{ lk === 'open' ? openTotal : closedTotal }}</span>
              </button>
            </div>
            <input
              v-model="search"
              class="find"
              type="search"
              placeholder="Find defect…"
              aria-label="Find defect by title"
              data-testid="defect-search"
            >
          </div>

          <div
            v-if="selectedIds.size"
            class="bulkbar"
            data-testid="bulk-bar"
          >
            <span class="tor-nums">{{ selectedIds.size }} selected</span>
            <button
              class="btn"
              type="button"
              :disabled="acting === 'bulk'"
              @click="bulkTransition('fixed')"
            >
              Close as fixed
            </button>
            <button
              class="btn"
              type="button"
              :disabled="acting === 'bulk'"
              @click="bulkTransition('known')"
            >
              Reopen
            </button>
            <button
              class="btn"
              type="button"
              :disabled="acting === 'bulk'"
              @click="bulkTransition('invalid')"
            >
              Invalidate
            </button>
            <button
              class="btn ghost"
              type="button"
              @click="selectedIds = new Set()"
            >
              Clear
            </button>
          </div>

          <!-- quiet lane empty (ux-overhaul P2): NO second watermark —
               the detail pane's empty state is the one illustration */ -->
          <p
            v-if="!rows.length"
            class="lane-empty"
            data-testid="defect-lane-empty"
          >
            {{ lifecycle === 'open' ? 'No open defects: confirmed suggestions create defects here.' : 'No closed defects: fixed, verified, or invalid defects collect here.' }}
          </p>
          <table
            v-else
            class="reg"
          >
            <thead>
              <tr>
                <th scope="col">
                  <input
                    type="checkbox"
                    class="checkbox"
                    :checked="allShownSelected"
                    aria-label="Select all shown defects"
                    data-testid="bulk-all"
                    @change="toggleAll(($event.target as HTMLInputElement).checked)"
                  >
                </th>
                <th
                  scope="col"
                  :aria-sort="sortAria('title')"
                >
                  <button
                    class="th-sort"
                    type="button"
                    @click="toggleSort('title')"
                  >
                    Defect <TorIcon
                      :name="sortKey === 'title' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                      :size="11"
                    />
                  </button>
                </th>
                <th
                  scope="col"
                  :aria-sort="sortAria('occurrences')"
                >
                  <button
                    class="th-sort"
                    type="button"
                    @click="toggleSort('occurrences')"
                  >
                    Count <TorIcon
                      :name="sortKey === 'occurrences' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                      :size="11"
                    />
                  </button>
                </th>
                <th
                  scope="col"
                  :aria-sort="sortAria('cases')"
                >
                  <button
                    class="th-sort"
                    type="button"
                    @click="toggleSort('cases')"
                  >
                    Cases <TorIcon
                      :name="sortKey === 'cases' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                      :size="11"
                    />
                  </button>
                </th>
                <th
                  scope="col"
                  :aria-sort="sortAria('lastFound')"
                >
                  <button
                    class="th-sort"
                    type="button"
                    @click="toggleSort('lastFound')"
                  >
                    Last found <TorIcon
                      :name="sortKey === 'lastFound' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                      :size="11"
                    />
                  </button>
                </th>
                <th
                  scope="col"
                  :aria-sort="sortAria('updated')"
                >
                  <button
                    class="th-sort"
                    type="button"
                    @click="toggleSort('updated')"
                  >
                    Updated <TorIcon
                      :name="sortKey === 'updated' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                      :size="11"
                    />
                  </button>
                </th>
                <th scope="col">
                  State
                </th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="d in rows"
                :key="d.id"
                :class="{ on: d.id === selectedDefectId }"
                :data-defect="d.id"
              >
                <td>
                  <input
                    type="checkbox"
                    class="checkbox"
                    :checked="selectedIds.has(d.id)"
                    :aria-label="`Select ${d.title}`"
                    @change.stop="toggleRow(d, ($event.target as HTMLInputElement).checked)"
                  >
                </td>
                <td class="dtitle">
                  <button
                    class="dopen"
                    type="button"
                    @click.stop="selectedDefectId = d.id"
                  >
                    <span class="dname">{{ d.title }}</span>
                    <span class="dsub">{{ d.category }}<template v-if="d.matchSource === 'override'"> · <span
                      class="ovr-mark"
                      title="Human pattern override: overrides match first, computed fingerprints after"
                    >pattern override</span></template></span>
                  </button>
                </td>
                <td class="tor-nums num">
                  {{ d.occurrences }}×
                </td>
                <td class="tor-nums num">
                  {{ d.caseCount ?? '—' }}
                </td>
                <td class="tor-nums">
                  {{ d.lastOccurrenceAt ? relTime(d.lastOccurrenceAt) : '—' }}
                </td>
                <td class="tor-nums">
                  {{ relTime(d.updatedAt) }}
                </td>
                <td class="dstate">
                  <span
                    class="state-chip"
                    :class="{ closed: CLOSED_STATES.includes(d.state) }"
                    :data-state="d.state"
                  >{{ d.state }}</span>
                  <NSelect
                    :value="d.state"
                    :options="stateOptions"
                    size="small"
                    :disabled="acting === d.id"
                    style="width: 104px"
                    :aria-label="`Defect state for ${d.title}`"
                    @update:value="(to: string) => transition(d, to)"
                  />
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <aside
          class="detail"
          data-testid="defect-detail"
        >
          <p
            v-if="detailLoading"
            class="dnote"
          >
            loading defect…
          </p>
          <EmptyState
            v-else-if="!detail"
            title="Nothing selected"
            hint="Pick a defect on the left for provenance, affected runs, and cases."
          />
          <template v-else>
            <div class="detail-head">
              <span
                class="state-chip"
                :class="{ closed: CLOSED_STATES.includes(detail.defect.state) }"
              >{{ detail.defect.state }}</span>
              <div class="detail-head-main">
                <p class="dtitle-main">
                  {{ detail.defect.title }}
                </p>
                <p class="dsub">
                  <!-- 23×-vs-8 (ux-overhaul P2): occurrences is the ALL-TIME
                       counter; the Test runs section below lists only runs
                       that still RETAIN one — two different numbers, now
                       labeled as such -->
                  {{ detail.defect.category }} · {{ detail.defect.occurrences }}× all-time · updated
                  {{ relTime(detail.defect.updatedAt) }}
                </p>
              </div>
            </div>

            <!-- provenance: where this defect was born + last seen -->
            <dl
              v-if="provenance"
              class="dfacts"
            >
              <div>
                <dt>Created from</dt>
                <dd>
                  <router-link
                    class="tor-mono dlink"
                    :to="{ name: 'testrun-report', params: { project: project, testrunId: provenance.first.testrunId } }"
                    :title="`open the test run that first hit this defect`"
                  >test run {{ provenance.first.testrunId.slice(0, 10) }}</router-link>
                  <span class="dwhen"> · {{ relTime(provenance.first.createdAt) }}</span>
                </dd>
              </div>
              <div>
                <dt>Last found at</dt>
                <dd>
                  <router-link
                    class="tor-mono dlink"
                    :to="{ name: 'testrun-report', params: { project: project, testrunId: provenance.last.testrunId } }"
                    :title="`open the most recent test run that hit this defect`"
                  >test run {{ provenance.last.testrunId.slice(0, 10) }}</router-link>
                  <span class="dwhen"> · {{ relTime(provenance.last.createdAt) }}</span>
                </dd>
              </div>
              <div v-if="detail.defect.fingerprint">
                <dt>Fingerprint</dt>
                <dd>
                  <!-- FINGERPRINT CHIP (ux-overhaul P2): compact mono chip,
                       truncated by default, full value in the title — never
                       a wall of hash text -->
                  <code
                    class="fp-chip tor-mono"
                    :title="detail.defect.fingerprint"
                  >{{ detail.defect.fingerprint }}</code>
                </dd>
              </div>
            </dl>

            <!-- pattern (add-defect-pattern-ui): the signature popover + the
                 editor (split preview inside) + merge-two-defects -->
            <section
              class="dpat"
              aria-label="Failure pattern"
              data-testid="defect-pattern"
            >
              <h3>
                Pattern
                <span
                  class="pat-chip"
                  :class="{ ovr: isOverridden }"
                  data-testid="pattern-source-chip"
                  :title="isOverridden
                    ? 'Human pattern override: overrides match first, computed fingerprints after; the abandoned fingerprint is unclaimed'
                    : 'Computed fingerprint matching: message + trace normalized-identical'"
                >{{ isOverridden ? 'override' : 'computed' }}</span>
                <SignaturePopover
                  variant="defect"
                  :signature="detail.defect.signature"
                  :generated="detail.defect.generatedPattern ?? { message: '', trace: '' }"
                  :match-source="detail.defect.matchSource"
                  :pattern-override="detail.defect.patternOverride"
                  :occurrences="detail.occurrences"
                  :sample-message="detail.defect.message"
                />
              </h3>
              <PatternEditor
                :project="project"
                :defect="detail.defect"
                :occurrences="detail.occurrences"
                @changed="reloadDetail"
              />
              <MergeDefects
                :project="project"
                :defect="detail.defect"
                :candidates="mergeCandidates"
                @merged="reloadDetail"
              />
            </section>

            <!-- verification: the effective policy badge + per-defect override -->
            <section
              v-if="resolutionSummary"
              class="dres"
              aria-label="Verification policy"
            >
              <h3>
                Verification
                <span
                  class="res-badge"
                  data-testid="resolution-badge"
                  :title="`the effective policy comes from ${resolutionSummary.source}`"
                >{{ resolutionSummary.text }}</span>
                <span class="res-from">via {{ resolutionSummary.source }}</span>
              </h3>
              <p
                v-if="resolutionSummary.eff.exempt"
                class="res-exempt"
                data-testid="resolution-exempt"
              >
                A human reopened this defect: automation never auto-verifies
                it (manual verify or void ends the exemption).
              </p>

              <!-- the per-defect override: partial fields, empty inherits -->
              <div class="res-override">
                <span class="res-ov-label">This defect</span>
                <NSelect
                  :value="ovMode || null"
                  :options="[
                    { label: 'Inherit', value: '' },
                    { label: 'Occurrence', value: 'occurrence' },
                    { label: 'Manual', value: 'manual' },
                    { label: 'Quiet window', value: 'quietWindow' },
                  ]"
                  size="small"
                  style="width: 150px"
                  aria-label="Verification mode for this defect"
                  data-testid="resolution-override-mode"
                  @update:value="(v: string | null) => (ovMode = (v ?? '') as typeof ovMode)"
                />
                <label
                  v-if="ovMode !== 'quietWindow' && ovMode !== 'manual'"
                  class="res-field"
                >
                  N
                  <input
                    v-model.number="ovN"
                    class="res-input tor-nums"
                    type="number"
                    min="1"
                    max="50"
                    aria-label="Consecutive green runs for this defect"
                  >
                </label>
                <label class="res-field">
                  days
                  <input
                    v-model.number="ovDays"
                    class="res-input tor-nums"
                    type="number"
                    min="0"
                    max="3650"
                    :aria-label="ovMode === 'quietWindow' ? 'Quiet window days for this defect' : 'Bound in days for this defect (0 = unbounded)'"
                  >
                </label>
                <button
                  class="btn"
                  type="button"
                  :disabled="ovSaving || !ovDirty"
                  data-testid="resolution-override-save"
                  @click="saveOverride"
                >
                  Save
                </button>
                <button
                  v-if="detail.defect.resolutionOverride"
                  class="btn ghost"
                  type="button"
                  :disabled="ovSaving"
                  @click="clearOverride"
                >
                  Clear
                </button>
              </div>
            </section>

            <!-- per-testrun health: red = this defect's results, green = the rest -->
            <section
              class="druns"
              aria-label="Affected test runs"
            >
              <h3>
                Test runs
                <span class="tor-nums">{{ runHealth.length }}</span>
                <span
                  class="h3-note"
                  title="Runs that still retain this defect's occurrences; older ones may have been retention-pruned"
                >recent, retaining</span>
              </h3>
              <p
                v-if="!runHealth.length"
                class="dnote"
              >
                No retained occurrences for this defect.
              </p>
              <ul
                v-else
                class="drun-rows"
              >
                <li
                  v-for="h in runHealth"
                  :key="h.testrunId"
                  class="drun"
                >
                  <router-link
                    class="tor-mono dlink"
                    :to="{ name: 'testrun-report', params: { project: project, testrunId: h.testrunId } }"
                    :title="`open test run ${h.testrunId}`"
                  >{{ h.testrunId.slice(0, 10) }}</router-link>
                  <span
                    class="hbar"
                    :title="`${h.red} with this defect${h.total !== null ? ` of ${h.total} results` : ''}`"
                  >
                    <span
                      class="hseg red"
                      :style="{ width: h.total ? ((h.red / h.total) * 100).toFixed(1) + '%' : '100%' }"
                    />
                    <span
                      v-if="h.green"
                      class="hseg green"
                      :style="{ width: h.total ? ((h.green / h.total) * 100).toFixed(1) + '%' : '0%' }"
                    />
                  </span>
                  <span class="tor-nums dcounts">{{ h.red }}<template v-if="h.total !== null">
                    / {{ h.total }}
                  </template></span>
                  <span class="dwhen">{{ relTime(h.lastAt) }}</span>
                </li>
              </ul>
            </section>

            <!-- affected cases -->
            <section
              class="dcases"
              aria-label="Affected cases"
            >
              <h3>
                Affected cases
                <span class="tor-nums">{{ detail.links.length }}</span>
              </h3>
              <p
                v-if="!detail.links.length"
                class="dnote"
              >
                No linked cases.
              </p>
              <ul
                v-else
                class="dcase-rows"
              >
                <li
                  v-for="l in detail.links.slice(0, 8)"
                  :key="l.caseId"
                >
                  <router-link
                    class="dlink"
                    :to="{ name: 'case-detail', params: { project: project, caseId: l.caseId } }"
                  >{{ l.fullName || l.caseId.slice(0, 14) }}</router-link>
                </li>
              </ul>
              <p
                v-if="detail.links.length > 8"
                class="dnote tor-nums"
              >
                + {{ detail.links.length - 8 }} more
              </p>
            </section>
          </template>
        </aside>
      </div>

      <!-- QUEUE: master-detail: list left, full context right -->
      <div
        v-else-if="tab === 'queue'"
        class="master-detail"
        data-testid="triage-queue"
      >
        <div class="master">
          <!-- quiet lane empty (ux-overhaul P2): no second watermark here -->
          <p
            v-if="!queue.length"
            class="lane-empty"
            data-testid="queue-lane-empty"
          >
            Queue is empty: nothing is waiting for a triage decision.
          </p>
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
                />
              </div>
              <div class="qactions">
                <button
                  class="btn primary"
                  type="button"
                  :disabled="acting === selectedSuggestion.id"
                  :title="confirmTitle"
                  data-testid="triage-confirm"
                  @click="confirmSuggestion(selectedSuggestion)"
                >
                  {{ confirmLabel }}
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

            <!-- message-tier rows are one-click merges: state exactly what the
                 confirm endpoint does (attach + link) and does not (rewrite) -->
            <div
              v-if="queueMerge"
              class="merge-callout"
              data-testid="queue-merge-callout"
            >
              <p class="mc-title">
                Merge candidate <span class="qkind">medium confidence</span>
              </p>
              <p class="mc-copy">
                Same normalized message as
                <button
                  class="dlink"
                  type="button"
                  title="open the defect in the Defects lane"
                  @click="openDefect(selectedSuggestion.defectId || '')"
                >
                  defect {{ selectedSuggestion.defectId!.slice(0, 10) }}
                </button>,
                different surviving trace frames. Merge attaches this occurrence,
                links the case, and policy-mutes the case for the defect (the
                mute lifts when the defect is fixed or voided); it never rewrites
                the defect's fingerprint. If the candidate was closed as invalid
                meanwhile, the server refuses the merge. To absorb this shape
                going forward, edit the defect's pattern.
              </p>
            </div>

            <dl
              v-if="selectedSuggestion.kind !== 'verify'"
              class="dfacts"
            >
              <div>
                <dt>Fingerprint</dt>
                <dd class="tor-mono">
                  {{ selectedSuggestion.fingerprint || selectedSuggestion.id }}
                </dd>
              </div>
              <div v-if="selectedSuggestion.signature">
                <dt>Signature</dt>
                <dd>
                  <SignaturePopover
                    variant="suggestion"
                    :signature="selectedSuggestion.signature"
                    :generated="suggestionGenerated(selectedSuggestion)"
                    :sample-message="selectedSuggestion.sampleMessage"
                    :sample-trace="selectedSuggestion.sampleTrace"
                    :merge-candidate-id="selectedSuggestion.defectId ?? ''"
                  />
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
                    class="tor-mono dlink"
                    :to="{ name: 'case-detail', params: { project: project, caseId: selectedSuggestion.caseId } }"
                  >{{ selectedSuggestion.caseId.slice(0, 14) }}</router-link>
                </dd>
              </div>
            </dl>

            <!-- verify rows: the defect, not a case, is the subject -->
            <dl
              v-if="selectedSuggestion.kind === 'verify'"
              class="dfacts"
            >
              <div>
                <dt>Defect</dt>
                <dd>
                  <button
                    class="dlink"
                    type="button"
                    title="open the defect in the Defects lane"
                    @click="openDefect(selectedSuggestion.defectId || '')"
                  >
                    {{ selectedSuggestion.defectId }}
                  </button>
                </dd>
              </div>
              <div>
                <dt>Decision</dt>
                <dd>Verify now, or dismiss to keep waiting (never re-surfaces on this fix)</dd>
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
                  <StatusLabel :status="h.status" />
                  <router-link
                    class="arow-testrun tor-mono"
                    :to="{ name: 'testrun-report', params: { project: project, testrunId: h.testrun.id }, hash: `#${h.id}` }"
                    :title="`open this exact test in ${h.testrun.externalRef || h.testrun.id}`"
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

      <!-- MUTES -->
      <div
        v-else
        class="panel"
      >
        <p
          v-if="!sortedMutes.length"
          class="lane-empty"
        >
          No active mutes: mutes appear when a defect is confirmed (policy
          mute) or created from a case.
        </p>
        <ul
          v-else
          class="rows"
          data-testid="mute-list"
        >
          <li
            v-for="m in sortedMutes"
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
.defects {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 70ch;
}

/* tabs: count-badged, full-width surface */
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
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tab-count.zero {
  background: var(--color-control-bg-hover);
  color: var(--color-text-muted);
}

/* master-detail */
.master-detail {
  display: grid;
  grid-template-columns: minmax(360px, 3fr) 2fr;
  gap: var(--tor-space-4);
  align-items: start;
}
@media (max-width: 1080px) {
  .master-detail {
    grid-template-columns: 1fr;
  }
}
.master,
.detail,
.panel {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
}
/* the registry's nowrap columns (title + counts + state select) exceed a
 * narrow pane — the pane scrolls horizontally instead of clipping the
 * state column off-screen (vision review catch) */
.master {
  overflow-x: auto;
}

/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the detail pane's empty state */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}

/* the fingerprint chip (ux-overhaul P2): compact mono chip, truncated */
.fp-chip {
  display: inline-block;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: middle;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}

/* the disambiguating note beside the Test runs count */
.h3-note {
  margin-left: 6px;
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  color: var(--color-text-muted);
  cursor: help;
}

/* --- defects registry --- */
.reg-toolbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  flex-wrap: wrap;
}
.segmented {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.seg {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border: 0;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.seg + .seg {
  border-left: 1px solid var(--color-border-default);
}
.seg[aria-selected='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.seg-n {
  font-size: var(--tor-text-xs);
  opacity: 0.85;
}
.find {
  flex: 1;
  min-width: 160px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.bulkbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-intent-primary-text);
  flex-wrap: wrap;
}
.bulkbar .btn {
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
}
.reg {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.reg th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
.th-sort {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
  padding: 0;
}
.th-sort:hover {
  color: var(--color-text-primary);
}
.reg td {
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  white-space: nowrap;
}
.reg tbody tr:last-child td {
  border-bottom: 0;
}
.reg .checkbox {
  accent-color: var(--color-intent-primary-bg);
}
.reg tbody tr.on td {
  background: var(--tor-row-selected);
}
.dopen {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1px;
  border: 0;
  background: none;
  padding: 0;
  max-width: 360px;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.dname {
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}
.dopen:hover .dname {
  color: var(--color-link-text);
}
.dsub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.num {
  text-align: right;
}
.dstate {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.state-chip {
  padding: 1px 8px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  border: 1px solid var(--color-border-default);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.state-chip.closed {
  color: var(--color-text-muted);
  border-color: var(--color-border-subtle);
}

/* --- detail pane (defect + queue share it) --- */
.detail-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  justify-content: space-between;
  flex-wrap: wrap;
}
.detail-head-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.dtitle-main {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.dnote {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.dlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.dlink:hover {
  text-decoration: underline;
}
.dwhen {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.dfacts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--tor-space-2) var(--tor-space-4);
  margin: var(--tor-space-3) 0;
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

/* per-run health bars: 6px stacked red/green on a quiet track */
.druns,
.dcases,
.affected {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
}

/* verification: the effective-policy badge + override row */
.dres {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
}

/* pattern (add-defect-pattern-ui): the editor + merge section */
.dpat {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dpat h3 {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.pat-chip {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  text-transform: none;
  letter-spacing: 0;
  white-space: nowrap;
}
.pat-chip.ovr {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.ovr-mark {
  color: var(--color-intent-primary-text);
}

/* the queue's merge callout (message-tier suggestions) */
.merge-callout {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.mc-title {
  margin: 0 0 4px;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-intent-primary-text);
  display: flex;
  align-items: center;
  gap: 6px;
}
.mc-copy {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.mc-copy .dlink {
  font-family: var(--tor-font-mono);
}
.dres h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.res-badge {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  text-transform: none;
  letter-spacing: 0;
  white-space: nowrap;
}
.res-from {
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  text-transform: none;
  letter-spacing: 0;
  color: var(--color-text-muted);
}
.res-exempt {
  margin: 0 0 var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.res-override {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  font-size: var(--tor-text-sm);
}
.res-ov-label {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.res-input {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.res-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.res-field {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.res-input {
  width: 64px;
}
.res-override .btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.res-override .btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.res-override .btn.ghost {
  background: none;
}
.druns h3,
.dcases h3,
.affected h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.drun-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.drun {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 5px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.drun:last-child {
  border-bottom: 0;
}
.hbar {
  flex: 1;
  min-width: 60px;
  height: 6px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-border-subtle);
  display: flex;
  overflow: hidden;
}
.hseg.red {
  background: var(--tor-seg-failed);
}
.hseg.green {
  background: var(--tor-seg-passed);
}
.dcounts {
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.dcase-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--tor-text-sm);
}

/* queue */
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
  border-radius: var(--tor-radius-control);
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
  background: var(--tor-row-selected);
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
.qkind {
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.qactions {
  display: flex;
  gap: 6px;
}
.dmsg {
  margin: var(--tor-space-2) 0;
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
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
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  max-height: 200px;
  overflow: auto;
  white-space: pre-wrap;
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

/* mutes */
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
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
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
.btn.ghost {
  background: none;
}
</style>
