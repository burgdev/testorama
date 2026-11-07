<script setup lang="ts">
/**
 * DefectDetail (openspec add-defect-view-refactoring §2.3, slice S1):
 * the registry's right pane, moved verbatim out of DefectsView — the
 * detail fetch (GET defects/{id}: defect + links + occurrences +
 * resolution policy), the per-testrun health bars, provenance links,
 * the pattern section (SignaturePopover + PatternEditor + MergeDefects,
 * the pattern-ui lane's delivered surface), the verification-policy
 * override, the embedded occurrences view, and the cases section.
 *
 * S1 keeps every embedded section as-is: OccurrenceTimeline,
 * OccurrenceTable and DefectActivity are S3; the header composition
 * (DefectHeader + StateStepper + DefectCasesSection) is the §2.3 cut.
 * The lane only mounts on the Defects tab, so mounting IS the tab
 * switch the monolith's watch implemented.
 */
import { computed, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type {
  Defect,
  DefectLink,
  DefectOccurrence,
  EffectiveResolution,
  TestRunItem,
} from '@/api/types'
import { relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import EmptyState from '@/components/EmptyState.vue'
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import DefectHeader from '@/components/defects/DefectHeader.vue'
import DefectCasesSection from '@/components/defects/DefectCasesSection.vue'
import type { SignatureDefect } from '@/components/defects/signature'

const props = defineProps<{
  project: string
  /** the selected defect ('' = nothing selected) */
  defectId: string
  /** the registry's current rows: the merge target picker's feed */
  rows: SignatureDefect[]
}>()

const emit = defineEmits<{ changed: [] }>()
const toast = useToastStore()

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
  () => props.defectId,
  async (id) => {
    if (!id) {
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
      }>(`/api/v1/projects/${props.project}/defects/${id}`)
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
 *  the detail (occurrences re-shuffled) + tell the shell to reload lanes */
async function reloadDetail() {
  const id = props.defectId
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
    }>(`/api/v1/projects/${props.project}/defects/${id}`)
    if (mySeq !== dseq) return
    detail.value = res.data
    await loadRunHealth(res.data.occurrences, mySeq)
  } catch {
    /* keep the previous detail; the toasts already said what happened */
  }
  emit('changed')
}

/** match_source visibility + the merge target picker feed off the same rows */
const isOverridden = computed(() => detail.value?.defect.matchSource === 'override')
const mergeCandidates = computed(() =>
  props.rows.filter(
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
          `/api/v1/projects/${props.project}/testruns/${h.testrunId}`,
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
    await api(`/api/v1/projects/${props.project}/defects/${d.id}/resolution-policy`, {
      method: 'PUT',
      body,
    })
    toast.success('Verification policy set for this defect')
    const res = await api<{ data: { defect: Defect; resolutionPolicy?: EffectiveResolution } }>(
      `/api/v1/projects/${props.project}/defects/${d.id}`,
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
    await api(`/api/v1/projects/${props.project}/defects/${d.id}/resolution-policy`, { method: 'DELETE' })
    toast.success('This defect inherits the project policy again')
    const res = await api<{ data: { defect: Defect; resolutionPolicy?: EffectiveResolution } }>(
      `/api/v1/projects/${props.project}/defects/${d.id}`,
    )
    detail.value = { defect: res.data.defect, links: detail.value?.links ?? [], occurrences: detail.value?.occurrences ?? [], resolutionPolicy: res.data.resolutionPolicy }
  } catch (err) {
    toast.error(`Policy not cleared: ${(err as Error).message}`)
  } finally {
    ovSaving.value = false
  }
}
</script>

<template>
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
      <DefectHeader :defect="detail.defect" />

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

      <DefectCasesSection
        :project="project"
        :links="detail.links"
      />
    </template>
  </aside>
</template>

<style scoped>
.detail {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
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
.druns {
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
.druns h3 {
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
</style>
