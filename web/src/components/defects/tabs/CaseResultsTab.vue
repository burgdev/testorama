<script setup lang="ts">
/**
 * CaseResultsTab (DETAIL V2 §4, the suggestion/mute Test runs body):
 * the subject case's recent results — the retired QueueDetail's
 * affected feed (GET /testcases/{id}/results, newest first), grouped
 * by test run for the v2 grammar. A mute's failures carry the muted
 * tag (bell-off glyph + word, never color alone).
 *
 * V3-C: rows are 36px tree rows and an EXPANDED failure renders
 * through the report's ONE error renderer (ResultErrorBlock, fetched
 * once per row on first expand — same anatomy as the report by
 * construction).
 *
 * The suggestion-scoped occurrences endpoint (V2-B2) will replace this
 * feed; until then the case history is the honest source.
 */
import { computed, ref, watch } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { api } from '@/api/client'
import type { HistoryItem, ListEnvelope, ResultDetail } from '@/api/types'
import { humanDuration, relTime } from '@/lib/format'
import { resultReportPath } from '@/lib/reportUrls'
import { shortRunId } from '@/lib/runIdentity'
import TorIcon from '@/components/TorIcon.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import { fetchResultDoc } from '@/components/report/resultDoc'

const props = defineProps<{
  project: string
  caseId: string
  /** the mute variant: failed/broken rows carry the muted tag */
  muted?: boolean
}>()

const results = ref<HistoryItem[]>([])
const loading = ref(false)
let seq = 0

watch(
  () => [props.project, props.caseId] as const,
  async ([, caseId]) => {
    results.value = []
    if (!caseId) return
    const mySeq = ++seq
    loading.value = true
    try {
      const env = await api<ListEnvelope<HistoryItem>>(
        `/api/v1/projects/${props.project}/testcases/${caseId}/results`,
        { params: { limit: 8, order: 'created:desc' } },
      )
      if (mySeq === seq) results.value = env.data
    } catch {
      /* the history is context, not a gate — the pane renders without it */
    } finally {
      if (mySeq === seq) loading.value = false
    }
  },
  { immediate: true },
)

/** grouped by test run, newest first (the v2 grammar) */
const groups = computed(() => {
  const byRun = new Map<string, HistoryItem[]>()
  for (const h of results.value) {
    const key = h.testrun?.id ?? ''
    const list = byRun.get(key)
    if (list) list.push(h)
    else byRun.set(key, [h])
  }
  return [...byRun.entries()].map(([testrunId, rows]) => ({ testrunId, rows }))
})

function isMutedFailure(h: HistoryItem): boolean {
  return !!props.muted && (h.status === 'failed' || h.status === 'broken')
}

// --- the expanded failure: the ONE renderer (V3 §2) -------------------------------

/** one result's failure text, once fetched */
interface RowDoc {
  status: string
  message: string
  trace: string
}

const expandedRows = ref<ReadonlySet<string>>(new Set())
const rowDocs = ref<Map<string, RowDoc | 'loading'>>(new Map())

watch(
  () => [props.project, props.caseId] as const,
  () => {
    expandedRows.value = new Set()
    rowDocs.value = new Map()
  },
)

function isRowExpanded(h: HistoryItem): boolean {
  return expandedRows.value.has(h.id)
}

function toggleRow(h: HistoryItem, testrunId: string) {
  const next = new Set(expandedRows.value)
  if (next.has(h.id)) {
    next.delete(h.id)
    expandedRows.value = next
    return
  }
  next.add(h.id)
  expandedRows.value = next
  void ensureRowDoc(h, testrunId)
}

async function ensureRowDoc(h: HistoryItem, testrunId: string) {
  if (rowDocs.value.has(h.id)) return
  rowDocs.value.set(h.id, 'loading')
  try {
    const doc: ResultDetail = await fetchResultDoc(props.project, testrunId, h.id)
    rowDocs.value.set(h.id, {
      status: doc.status || h.status || 'failed',
      message: doc.error?.message ?? h.message ?? '',
      trace: doc.error?.trace ?? '',
    })
  } catch {
    // retention-pruned or hidden: the feed's own line rides the SAME block
    rowDocs.value.set(h.id, {
      status: h.status || 'failed',
      message: h.message ?? '',
      trace: '',
    })
  }
}
</script>

<template>
  <div
    class="crt"
    data-testid="testruns-tab"
  >
    <p
      v-if="loading"
      class="c-note"
    >
      loading test runs…
    </p>
    <p
      v-else-if="!groups.length"
      class="c-note"
    >
      No retained test runs for this case yet.
    </p>
    <ul
      v-else
      class="c-rows"
      data-testid="triage-affected"
    >
      <li
        v-for="g in groups"
        :key="g.testrunId"
        class="c-group"
      >
        <router-link
          class="c-run tor-mono"
          :to="{ name: 'testrun-report', params: { project: project, testrunId: g.testrunId } }"
          :title="`open test run ${g.testrunId}`"
        >{{ shortRunId(g.testrunId) }}</router-link>
        <div
          v-for="h in g.rows"
          :key="h.id"
          class="c-rowwrap"
        >
          <div class="c-row">
            <button
              class="c-expand"
              type="button"
              :aria-expanded="isRowExpanded(h)"
              :aria-controls="`c-row-doc-${h.id}`"
              :data-testid="`c-expand-${h.id}`"
              :title="isRowExpanded(h) ? 'Hide this failure' : 'Show this failure'"
              :aria-label="isRowExpanded(h) ? `Hide the failure of ${h.id.slice(0, 14)}` : `Show the failure of ${h.id.slice(0, 14)}`"
              @click="toggleRow(h, g.testrunId)"
            >
              <span
                class="c-caret"
                :class="{ open: isRowExpanded(h) }"
                aria-hidden="true"
              ><TorIcon
                name="chevron-down"
                :size="12"
              /></span>
            </button>
            <PreactIsland
              class="c-status"
              :comp="TreeItemIcon"
              :island-props="{ status: h.status || 'unknown' }"
            />
            <router-link
              class="c-case"
              :to="resultReportPath(project, g.testrunId, h.id)"
              :title="`open this exact test (${h.id})`"
            >{{ h.id.slice(0, 14) }}</router-link>
            <span
              v-if="isMutedFailure(h)"
              class="c-muted-tag"
              title="This failure is muted: recorded, but it does not fail the verdict"
            >muted</span>
            <span
              v-if="h.message"
              class="c-msg tor-mono"
              :title="h.message"
            >{{ h.message }}</span>
            <span class="c-fill" />
            <span class="c-meta tor-nums">{{ humanDuration(h.duration) }} · {{ relTime(h.createdAt) }}</span>
          </div>
          <!-- the expanded failure: the report's ONE error renderer -->
          <div
            v-if="isRowExpanded(h)"
            :id="`c-row-doc-${h.id}`"
            class="c-doc"
          >
            <p
              v-if="rowDocs.get(h.id) === 'loading'"
              class="c-note"
            >
              loading the failure text…
            </p>
            <ResultErrorBlock
              v-else-if="rowDocs.get(h.id)"
              :status="(rowDocs.get(h.id) as RowDoc).status"
              :message="(rowDocs.get(h.id) as RowDoc).message"
              :trace="(rowDocs.get(h.id) as RowDoc).trace"
            />
            <p
              v-else
              class="c-note"
            >
              No failure text retained for this result.
            </p>
          </div>
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.crt {
  min-width: 0;
}
.c-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.c-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.c-group {
  display: flex;
  flex-direction: column;
  border-bottom: 1px solid var(--color-border-subtle);
  padding-bottom: 2px;
}
.c-run {
  display: inline-flex;
  align-items: center;
  height: 36px;
  padding: 0 var(--tor-space-1);
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
}
.c-run:hover {
  text-decoration: underline;
}
.c-rowwrap {
  min-width: 0;
}
/* 36px tree rows (V3-C); the chevron sits outside the case link */
.c-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 36px;
  padding: 0 var(--tor-space-1) 0 2px;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-table);
}
.c-row:hover {
  background: var(--color-control-bg-hover);
}
.c-expand {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  align-self: stretch;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.c-expand:hover {
  color: var(--color-text-primary);
}
.c-expand:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
  border-radius: var(--tor-radius-control);
}
.c-caret {
  transition: transform var(--tor-motion-fast) cubic-bezier(0.25, 1, 0.5, 1);
}
.c-caret:not(.open) {
  transform: rotate(-90deg);
}
@media (prefers-reduced-motion: reduce) {
  .c-caret {
    transition: none;
  }
}
/* the expanded failure's block */
.c-doc {
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-2) 26px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.c-status {
  flex: none;
  display: inline-flex;
}
.c-case {
  flex: none;
  max-width: 38%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-link-text);
  text-decoration: none;
}
.c-row:hover .c-case {
  text-decoration: underline;
}
.c-muted-tag {
  flex: none;
  display: inline-flex;
  align-items: center;
  padding: 0 7px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
.c-msg {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
.c-fill {
  flex: 1;
}
.c-meta {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}
</style>
