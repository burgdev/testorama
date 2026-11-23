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
 */
import { computed, onMounted, ref } from 'vue'
import { fetchUsage, refreshUsage, type UsageProjectCard, type UsageTrendPoint, type UsageView } from '@/api/usage'
import { ApiError } from '@/api/client'
import { errorText } from '@/lib/errorText'
import { humanBytes } from '@/lib/format'
import { useScrollFades } from '@/composables/useScrollFades'
import MetricSparkline from '@/components/MetricSparkline.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'

const DAYS = 14

// ── the scroll-fade scroller (fable Block 0 R5, §2.3): the per-project
// table scrolls inside [data-scroll] with edge fades (only while an
// edge holds more) and pins the PROJECT column (§2.4's storage row:
// “the tor-nums table scroll-fade with a sticky first column”) — the
// identity a row keeps while its numbers scroll away
const tableScrollEl = ref<HTMLElement | null>(null)
const tableFade = useScrollFades(tableScrollEl)

const loading = ref(true)
const loadErr = ref<{ message: string; guidance?: string } | null>(null)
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
]

async function load(): Promise<void> {
  loading.value = true
  loadErr.value = null
  try {
    view.value = await fetchUsage({ scope: 'org', days: DAYS })
  } catch (e) {
    if (e instanceof ApiError && (e.status === 403 || e.status === 401)) {
      loadErr.value = {
        message: 'Storage analytics are on the admin plane',
        guidance: 'use an admin key, or ask for a key with the usage:read grant',
      }
    } else {
      // ux-overhaul F1: the server's guidance rides when present; the
      // local sentence stays as the fallback (what a retry touches)
      const c = errorText(e)
      loadErr.value = {
        message: c.message,
        guidance: c.guidance ?? 'the usage read touches the ledger and the snapshots table only; retry is safe',
      }
    }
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
    const c = errorText(e)
    refreshErr.value = `refresh failed: ${c.message}${c.guidance ? ` — ${c.guidance}` : ''}`
  } finally {
    refreshing.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="storage">
    <header class="head">
      <div class="head-text">
        <h1 class="title">
          Storage
        </h1>
        <p class="sub">
          External blobs and database bytes, per org and project, from the hourly usage rollup
          — every figure is the rollup’s as-of state; uploads landing since then appear on
          the next sweep or a refresh, never by aggregating the ledger live
        </p>
      </div>
      <div
        v-if="view"
        class="freshness"
      >
        <span
          class="stamp"
          :title="view.as_of ? 'the usage rollup’s last write — the data’s age' : 'no rollup yet: figures answered live'"
        >{{ asOfLabel }}</span>
        <button
          type="button"
          class="refresh"
          :disabled="refreshing"
          @click="refresh"
        >
          <span
            v-if="refreshing"
            class="spin tor-spin"
            aria-hidden="true"
          /> {{ refreshing ? 'Refreshing…' : 'Refresh' }}
        </button>
        <p
          v-if="refreshErr"
          class="refresh-err"
          role="alert"
        >
          {{ refreshErr }}
        </p>
      </div>
    </header>

    <TorSkeleton v-if="loading" />

    <TorErrorState
      v-else-if="loadErr"
      :message="loadErr.message"
      :guidance="loadErr.guidance"
      @retry="load"
    />

    <template v-else-if="view">
      <!-- org totals: a compact stat strip, not a card grid -->
      <section class="pane strip">
        <div class="stat">
          <span class="stat-label">Org blobs</span>
          <span class="tor-nums stat-value">{{ humanBytes(view.blob_bytes) }}</span>
          <span class="stat-note">union of distinct blobs, dedupe-aware</span>
        </div>
        <div class="stat">
          <span class="stat-label">Pinned</span>
          <span class="tor-nums stat-value">{{ humanBytes(view.pinned_blob_bytes) }}</span>
          <span class="stat-note">pin-protected, counts toward quota</span>
        </div>
        <div class="stat">
          <span class="stat-label">Database</span>
          <span class="tor-nums stat-value">{{ humanBytes(view.db_bytes) }}</span>
          <span class="stat-note">whole DB, {{ view.db_bytes_method }}</span>
        </div>
        <div class="stat">
          <span class="stat-label">Rows</span>
          <span class="tor-nums stat-value">{{ view.result_rows.toLocaleString() }}</span>
          <span class="stat-note">{{ view.attachment_count.toLocaleString() }} live attachment refs</span>
        </div>
      </section>

      <!-- quota + retention + sweep band -->
      <section class="pane band">
        <div class="quota">
          <span class="stat-label">Quota</span>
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
              >{{ i ? ' · ' : '' }}{{ view.retention[k] }}d {{ label }}</span>
            </dd>
          </div>
          <div class="ladder-row">
            <dt>Next sweep</dt>
            <dd>{{ nextSweep }}</dd>
          </div>
        </dl>
      </section>

      <!-- per-project table -->
      <section
        class="pane table-pane"
        :data-fade="tableFade === 'start' || tableFade === 'middle' ? 'right' : undefined"
      >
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
        <div
          ref="tableScrollEl"
          class="tscroll"
          :data-scroll="tableFade"
        >
          <table class="tor-nums">
            <thead>
              <tr>
                <th
                  scope="col"
                  class="pin pin-1 pin-last"
                >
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
              <tr
                v-for="p in projects"
                :key="p.id"
              >
                <th
                  scope="row"
                  class="pin pin-1 pin-last"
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
              </tr>
            </tbody>
          </table>
        </div>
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

.head .title {
  font-size: var(--tor-text-xl);
  font-weight: 600;
  margin: 0;
}

.head .sub {
  margin: 4px 0 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-base);
  max-width: 70ch;
}

.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  flex-wrap: wrap;
}

/* freshness: the as-of stamp + the refresh verb (add-usage-precompute) */
.freshness {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.stamp {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  padding: 2px 10px;
  white-space: nowrap;
}

.refresh {
  font-size: var(--tor-text-sm);
  padding: 4px 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  color: var(--color-text-primary);
  cursor: pointer;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out), border-color var(--tor-motion-fast) var(--tor-ease-out);
}

.refresh:hover:not(:disabled),
.refresh:focus-visible {
  border-color: var(--color-nav-item-text-active);
}

.refresh:disabled {
  cursor: progress;
  opacity: 0.7;
}

/* S6b (L10/L12): the spinner IS the shared .tor-spin carrier class
 * (base.css — 0.9s/rev, the deliberately mechanical period, off
 * entirely under reduced motion); this rule only sizes it */
.refresh .spin {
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

.stat-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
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

/* ── narrow + compact: the scroll-fade table (Block 0 R5, §2.3 + §2.4's
 * storage row) ─────────────────────────────────────────────────────────
 * The pane keeps its padding; the inner .tscroll is the scrollport:
 * bar hidden, the useScrollFades masks on data-scroll mark the edge
 * with more (never at rest), contain: paint keeps the wide table out
 * of the document's scrollable overflow (measured: the 8-column
 * table's box leaks through an overflow clip alone). The PROJECT
 * column pins; border-collapse flips to separate at the tiers (sticky
 * cells are unreliable under collapse; spacing 0 + the existing
 * bottom borders render identically). Wide (≥1024) never enters. */
@media (max-width: 1023px) {
  /* B0R2-02: the pane anchors the right-edge fade overlay (::after) —
   * the retired mask revealed the same-colored pane bg and measured
   * flat at scroll-0; the overlay paints OVER the scrolled content */
  .table-pane {
    position: relative;
  }
  .table-pane[data-fade='right']::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    right: 0;
    z-index: 3;
    width: 24px;
    pointer-events: none;
    background: linear-gradient(to right, transparent, var(--color-bg-canvas));
  }
  .tscroll {
    overflow-x: auto;
    scrollbar-width: none;
    contain: paint;
  }
  .tscroll::-webkit-scrollbar {
    display: none;
  }
  .tscroll table {
    border-collapse: separate;
    border-spacing: 0;
    white-space: nowrap;
    min-width: 100%;
  }
  .tscroll .pin {
    position: sticky;
    left: 0;
    z-index: 2;
    background: var(--color-bg-raised);
  }
  .tscroll .pin-last {
    border-right: 1px solid var(--color-border-subtle);
  }
  .tscroll tbody tr:hover .pin {
    background: var(--color-control-bg-hover);
  }
}
</style>
