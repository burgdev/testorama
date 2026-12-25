<script setup lang="ts">
/**
 * Storage (openspec add-storage-analytics-retention): the org-wide usage
 * analytics view. One pane, three bands: the org totals strip (the UNION
 * of distinct blob hashes, whole-DB bytes with the probe method, pinned
 * bytes), the retention + sweep band (the effective ladder, overrides,
 * the next-sweep estimate), and the per-project table with trend
 * sparklines from usage_snapshots.
 *
 * Label laws are part of the data (A3/A7) and render as copy, not
 * tooltips: per-project bytes are NOT additive (the org total is the
 * union), and per-project DB bytes are row-proportional estimates.
 * Design: product register, restrained; panes lift with the sm shadow +
 * 1px border per DESIGN.md; tabular figures on every number.
 *
 * THE ANATOMY (add-ui-page-anatomy task 4.F, design 1: a List): the page
 * name on TorPageHeader (D9: the three-line description as its one-line
 * `description`, the rest behind the "?" trigger; the as-of stamp and
 * Refresh in `actions`); the KPI labels on the licensed `.tor-eyebrow`
 * (the hand copy of its form retired); the per-project table's rows are
 * `TorListRow as="tr"` at 1024 and up and the two-line `as="li"` form
 * below (the chapter's recipe), so the sticky first column and the
 * scroll fade retire with the sideways-scrolled table (R-U6).
 */
import { computed, onMounted, ref } from 'vue'
import { fetchUsage, refreshUsage, type UsageProjectCard, type UsageTrendPoint, type UsageView } from '@/api/usage'
import { failText, failureKind } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { humanBytes, EMPTY_VALUE } from '@/lib/format'
import { useViewport } from '@/lib/viewport'
import MetricSparkline from '@/components/MetricSparkline.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'

const DAYS = 14

// ── the tier (the List tables' switch, design 2): at 1024 and up the
// semantic table with `TorListRow as="tr"`; below, the two-line rows
// (no sideways-scrolled table on a phone: R-U6) ──
const { wide } = useViewport()
/** the two-line form's recipe (TorListRow's chapter: the List table's
 *  narrow form): the project and its retention on line 1, the figures
 *  with the trend on line 2 */
const NARROW_LINES: readonly (readonly TorListRowSlot[])[] = [['title', 'meta'], ['counts']]

const loading = ref(true)
/** the usage read's failure, kept as THROWN: the error state's copy is
 *  derived BY FAILURE KIND (`loadCopy` through `useErrorCopy` — a 5xx reads
 *  "server error" with its correlation id, a network failure the
 *  reachability hint; fix-error-copy-by-kind-everywhere). THE STAND (R3):
 *  on a 401 or a 403 this surface's own credential sentence is truer than
 *  the generic hint — the reader's key IS valid, it is not an admin key —
 *  so `adminPlane` renders the admin-plane pair verbatim, as before */
const { failure: loadFailure, copy: loadCopy } = useErrorCopy('Storage analytics unavailable')
const adminPlane = computed(() => failureKind(loadFailure.value) === 'auth')
const view = ref<UsageView | null>(null)
const refreshing = ref(false)
const refreshErr = ref<string | null>(null)

const ladderKeys: Array<[keyof UsageView['retention'], string]> = [
  ['attachments_large_days', 'large attachments'],
  ['attachments_days', 'attachments'],
  ['raw_passed_days', 'raw, passed'],
  ['raw_failed_days', 'raw, failed'],
  ['result_grace_days', 'result grace'],
  ['testrun_days', 'run rows'],
  ['access_grace_days', 'access grace'],
]

/** One rung's text (add-access-aware-retention): the day number beside
 * its label, the grace's 0 rendering as the off value — never an
 * empty-number rung. */
function rungText(k: keyof UsageView['retention'], label: string): string {
  const v = view.value?.retention[k] ?? 0
  if (k === 'access_grace_days' && v === 0) return `off ${label}`
  return `${v}d ${label}`
}

async function load(): Promise<void> {
  loading.value = true
  loadFailure.value = null
  try {
    view.value = await fetchUsage({ scope: 'org', days: DAYS })
  } catch (e) {
    loadFailure.value = e
  } finally {
    loading.value = false
  }
}

const projects = computed<UsageProjectCard[]>(() => view.value?.projects ?? [])

/** sparkline points from the snapshot trend (day → epoch ms) — null
 * tolerated (contract says array; a malformed payload must never
 * white-screen the page) */
function points(trend: UsageTrendPoint[] | null | undefined): { t: number; v: number }[] {
  return (trend ?? []).map(p => ({ t: Date.parse(`${p.day}T00:00:00Z`), v: p.blob_bytes }))
}

const quota = computed(() => view.value?.quota)
const quotaPct = computed(() => {
  const q = quota.value
  if (!q || !q.pct || q.pct <= 0) return 0
  return Math.min(q.pct * 100, 100)
})
const quotaLabel = computed(() => {
  const q = quota.value
  if (!q || !q.bytes) return 'no quota configured'
  const pctText = q.pct != null ? `${(q.pct * 100).toFixed(0)}%` : ''
  return `${humanBytes(q.used)} of ${humanBytes(q.bytes)}${pctText ? ` · ${pctText}` : ''}`
})

const nextSweep = computed(() => {
  const n = view.value?.next_sweep
  if (!n) return ''
  const at = new Date(n.at)
  const rel = at.getTime() > Date.now() ? `in ${Math.max(1, Math.round((at.getTime() - Date.now()) / 3600000))} h` : 'past due'
  return `~${rel} (daily at ${n.anchor} local, estimate)`
})

/** the freshness law (add-usage-precompute): every figure is the rollup's
 * as-of state, never a live aggregation — the stamp says how old, the
 * refresh verb recomputes now. 0 = the live fallback (no rollup yet). */
const asOfLabel = computed(() => {
  const v = view.value
  if (!v || !v.as_of) return 'live figures'
  const at = new Date(v.as_of)
  const sameDay = new Date(v.as_of).toDateString() === new Date().toDateString()
  const hm = at.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return sameDay ? `as of ${hm}` : `as of ${at.toLocaleDateString([], { month: 'short', day: 'numeric' })}, ${hm}`
})

/** the manual freshness verb: recompute the rollup on demand, swap the
 * fresh envelope in place — a failure keeps the rendered figures and
 * surfaces inline (the page never blanks for a failed refresh). */
async function refresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  refreshErr.value = null
  try {
    view.value = await refreshUsage({ scope: 'org', days: DAYS })
  } catch (e) {
    refreshErr.value = failText('Refresh failed', e)
  } finally {
    refreshing.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="storage">
    <TorPageHeader title="Storage">
      <template #description>
        External blobs and database bytes, per org and project, from the hourly usage rollup: every figure is the rollup’s as-of state; uploads landing since then appear on the next sweep or a refresh, never by aggregating the ledger live
      </template>
      <template
        v-if="view"
        #actions
      >
        <span
          class="stamp"
          :title="view.as_of ? 'the usage rollup’s last write: the data’s age' : 'no rollup yet: figures answered live'"
        >{{ asOfLabel }}</span>
        <button
          type="button"
          class="tor-btn ghost tor-ring-inset tor-hit"
          :disabled="refreshing"
          data-testid="storage-refresh"
          @click="refresh"
        >
          <span
            v-if="refreshing"
            class="spin tor-spin"
            aria-hidden="true"
          /> {{ refreshing ? 'Refreshing…' : 'Refresh' }}
        </button>
      </template>
    </TorPageHeader>
    <p
      v-if="refreshErr"
      class="refresh-err"
      role="alert"
    >
      {{ refreshErr }}
    </p>

    <TorSkeleton v-if="loading" />

    <!-- R3: on a 401/403 the surface's own credential sentence stands (the
         admin plane is this page's product truth); every other kind follows
         the table -->
    <TorErrorState
      v-else-if="adminPlane"
      message="Storage analytics are on the admin plane"
      guidance="use an admin key, or ask for a key with the usage:read grant"
      @retry="load"
    />
    <TorErrorState
      v-else-if="loadCopy"
      :message="loadCopy.message"
      :guidance="loadCopy.guidance"
      :correlation-id="loadCopy.correlationId"
      @retry="load"
    />

    <template v-else-if="view">
      <!-- org totals: a compact stat strip, not a card grid -->
      <section class="pane strip">
        <div class="stat">
          <span class="tor-eyebrow">Org blobs</span>
          <span class="tor-nums stat-value">{{ humanBytes(view.blob_bytes) }}</span>
          <span class="stat-note">union of distinct blobs, dedupe-aware</span>
        </div>
        <div class="stat">
          <span class="tor-eyebrow">Pinned</span>
          <span class="tor-nums stat-value">{{ view.pinned_blob_bytes > 0 ? humanBytes(view.pinned_blob_bytes) : EMPTY_VALUE }}</span>
          <span class="stat-note">pin-protected, counts toward quota</span>
        </div>
        <div class="stat">
          <span class="tor-eyebrow">Database</span>
          <span class="tor-nums stat-value">{{ humanBytes(view.db_bytes) }}</span>
          <span class="stat-note">whole DB, {{ view.db_bytes_method }}</span>
        </div>
        <div class="stat">
          <span class="tor-eyebrow">Rows</span>
          <span class="tor-nums stat-value">{{ view.result_rows.toLocaleString() }}</span>
          <span class="stat-note">{{ view.attachment_count.toLocaleString() }} live attachment refs</span>
        </div>
      </section>

      <!-- quota + retention + sweep band -->
      <section class="pane band">
        <div class="quota">
          <span class="tor-eyebrow">Quota</span>
          <template v-if="quota && quota.bytes">
            <div
              class="bar"
              role="img"
              :aria-label="`quota use ${quotaLabel}`"
            >
              <div
                class="bar-fill"
                :class="{ soft: quota.over_soft, unreachable: quota.quota_unreachable }"
                :style="{ '--fill': quotaPct / 100 }"
              />
            </div>
            <span class="tor-nums quota-text">{{ quotaLabel }}</span>
            <span
              v-if="quota.quota_unreachable"
              class="flag"
            >quota unreachable: keep rules or pins protect everything deletable</span>
          </template>
          <span
            v-else
            class="quota-text"
          >{{ quotaLabel }}</span>
        </div>
        <dl class="ladder">
          <div class="ladder-row">
            <dt>Retention ladder</dt>
            <dd class="tor-nums">
              <span
                v-for="([k, label], i) in ladderKeys"
                :key="k"
              >{{ i ? ' · ' : '' }}{{ rungText(k, label) }}</span>
            </dd>
          </div>
          <div class="ladder-row">
            <dt>Next sweep</dt>
            <dd>{{ nextSweep }}</dd>
          </div>
        </dl>
      </section>

      <!-- per-project table: a List table (design 1): TorListRow as="tr"
           at 1024 and up, the two-line rows below (the chapter's recipe);
           the sticky first column and the scroll fade are gone (R-U6) -->
      <section class="pane table-pane">
        <div class="table-head">
          <h2 class="table-title">
            Projects
          </h2>
          <p class="table-note">
            Per-project blob bytes are dedupe-aware per project and NOT additive: a blob shared by
            two projects counts in each row, once in the org total. DB bytes per project are
            estimates ({{ projects[0]?.db_bytes_method ?? 'row-proportional' }}).
          </p>
        </div>
        <table
          v-if="wide"
          class="tor-nums"
        >
          <thead>
            <tr>
              <th scope="col">
                Project
              </th>
              <th scope="col">
                Blobs
              </th>
              <th scope="col">
                Trend ({{ DAYS }}d)
              </th>
              <th scope="col">
                Pinned
              </th>
              <th scope="col">
                DB, estimated
              </th>
              <th scope="col">
                Rows
              </th>
              <th scope="col">
                Quota
              </th>
              <th scope="col">
                Retention
              </th>
            </tr>
          </thead>
          <tbody>
            <TorListRow
              v-for="p in projects"
              :key="p.id"
              as="tr"
              :data-testid="`storage-row-${p.id}`"
            >
              <th
                scope="row"
                class="cell-project"
              >
                {{ p.id }}
              </th>
              <td>{{ humanBytes(p.blob_bytes) }}</td>
              <td>
                <MetricSparkline
                  v-if="points(p.trend).length > 1"
                  :name="`${p.id} blob bytes`"
                  :points="points(p.trend)"
                />
                <span
                  v-else
                  class="no-trend"
                >no snapshots yet</span>
              </td>
              <td>{{ humanBytes(p.pinned_blob_bytes) }}</td>
              <td>{{ humanBytes(p.db_bytes) }}</td>
              <td>{{ p.result_rows.toLocaleString() }}</td>
              <td>
                <span
                  v-if="p.quota && p.quota.bytes"
                  :class="{ soft: p.quota.over_soft }"
                >{{ humanBytes(p.quota.used) }} / {{ humanBytes(p.quota.bytes) }}</span>
                <span
                  v-else
                  class="muted"
                >none</span>
              </td>
              <td>
                <span
                  v-if="p.retention.override"
                  class="override"
                >shortened</span>
                <span
                  v-else
                  class="muted"
                >org default</span>
              </td>
            </TorListRow>
          </tbody>
        </table>
        <ul
          v-else
          class="tor-nums rows"
          data-testid="storage-rows"
        >
          <TorListRow
            v-for="p in projects"
            :key="p.id"
            as="li"
            :lines="NARROW_LINES"
            separated
            :data-testid="`storage-row-${p.id}`"
          >
            <template #title>
              <span class="cell-project">{{ p.id }}</span>
            </template>
            <template #meta>
              <span
                v-if="p.retention.override"
                class="override"
              >shortened retention</span>
              <span v-else>org retention</span>
            </template>
            <template #counts>
              <MetricSparkline
                v-if="points(p.trend).length > 1"
                :name="`${p.id} blob bytes`"
                :points="points(p.trend)"
              />
              <!-- an empty figure is said in words (the UI review of round 1, item 4:
                   humanBytes renders 0 as "-", which beside its noun reads as a negative
                   number), the way the quota already does; the wide table keeps its cell
                   placeholders (a column header names them) -->
              <span>{{ p.blob_bytes > 0 ? `${humanBytes(p.blob_bytes)} blobs` : 'no blobs' }}</span>
              <span>{{ p.pinned_blob_bytes > 0 ? `${humanBytes(p.pinned_blob_bytes)} pinned` : 'none pinned' }}</span>
              <span>{{ p.db_bytes > 0 ? `${humanBytes(p.db_bytes)} DB` : 'no DB bytes' }}</span>
              <span>{{ p.result_rows.toLocaleString() }} rows</span>
              <span :class="{ soft: p.quota?.over_soft }">{{ p.quota && p.quota.bytes ? `${humanBytes(p.quota.used)} / ${humanBytes(p.quota.bytes)}` : 'no quota' }}</span>
            </template>
          </TorListRow>
        </ul>
      </section>
    </template>
  </section>
</template>

<style scoped>
.storage {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* freshness: the as-of stamp (a fact chip) rides the header's actions
   beside the Refresh verb (add-usage-precompute; the verb is the house
   tor-btn ghost since the anatomy put it in the header) */
.stamp {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  padding: 2px 10px;
  white-space: nowrap;
}

/* the refresh verb while refreshing: progress, not disabled-looking */
.tor-btn:disabled {
  cursor: progress;
  opacity: 0.7;
}

/* S6b (L10/L12): the spinner IS the shared .tor-spin carrier class
 * (base.css — 0.9s/rev, the deliberately mechanical period, off
 * entirely under reduced motion); this rule only sizes it */
.spin {
  display: inline-block;
  width: 10px;
  height: 10px;
  border: 2px solid var(--color-text-muted);
  border-top-color: transparent;
  border-radius: 50%;
  vertical-align: -1px;
}

.refresh-err {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-intent-danger-text);
  flex-basis: 100%;
}

.pane {
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  box-shadow: var(--tor-shadow-sm);
  padding: 16px;
}

/* totals strip: one row, dividers, no card grid */
.strip {
  display: flex;
  flex-wrap: wrap;
  gap: 0;
}

.stat {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px 24px 4px 0;
  margin-right: 24px;
  border-right: 1px solid var(--color-border-subtle);
  min-width: 140px;
}

.stat:last-child {
  border-right: none;
  margin-right: 0;
}

.stat-value {
  font-size: var(--tor-text-lg);
  font-weight: 600;
}

.stat-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

/* quota + ladder band */
.band {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  align-items: flex-start;
}

.quota {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 260px;
  flex: 1;
}

.bar {
  height: 8px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-bg-canvas);
  border: 1px solid var(--color-border-subtle);
  overflow: hidden;
}

.bar-fill {
  /* S6b (§6.5): the meter animates transform: scaleX (origin left),
   * never width — the drawn fraction rides a CSS var the transform
   * reads, so the fill still animates on data refresh */
  height: 100%;
  background: var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-pill);
  transform-origin: left center;
  transform: scaleX(var(--fill, 0));
  transition: transform var(--tor-motion-base) var(--tor-ease-out);
}

.bar-fill.soft {
  background: var(--color-intent-warning-bg);
}

.bar-fill.unreachable {
  background: var(--color-intent-danger-bg);
}

.quota-text {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}

.flag {
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
  background: var(--color-accent-bg-subtle);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  padding: 2px 8px;
  width: fit-content;
}

.ladder {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex: 2;
  min-width: 320px;
}

.ladder-row {
  display: flex;
  gap: 12px;
  font-size: var(--tor-text-sm);
}

.ladder-row dt {
  color: var(--color-text-muted);
  min-width: 110px;
}

.ladder-row dd {
  margin: 0;
  color: var(--color-text-secondary);
}

/* per-project table */
.table-head {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 12px;
}

.table-title {
  font-size: var(--tor-text-lg);
  font-weight: 600;
  margin: 0;
}

.table-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  margin: 0;
  max-width: 75ch;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}

th,
td {
  text-align: left;
  padding: 8px 12px 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
  font-weight: 400;
}

thead th {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}

tbody tr:last-child td,
tbody tr:last-child th {
  border-bottom: none;
}

.muted {
  color: var(--color-text-muted);
}

.no-trend {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

.override {
  color: var(--color-nav-item-text-active);
}

.quota .soft {
  color: var(--color-intent-warning-text);
}

/* the narrow tier's two-line rows (TorListRow as="li"): the list the
   sticky table became; the figures on line 2 read as chips of text */
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
}
.rows :deep(.tor-list-row-counts) {
  /* line 2's only part: it takes the line and wraps its figures (the
     primitive's part is flex: none, sized by content; five figures
     outrun a 390 row) */
  flex: 1 1 auto;
  min-width: 0;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-3);
  color: var(--color-text-secondary);
}
.cell-project {
  font-weight: 500;
}
</style>
