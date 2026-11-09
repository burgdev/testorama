<script setup lang="ts">
/**
 * CaseChangelogPanel (add-case-collaboration slices 2.1 + 3.3): the
 * per-case change log — a VIEW over the append-only audit plane, newest
 * first, paginated. Every comment lifecycle step, membership change,
 * defect/requirement link change and case-field edit (hide/unhide/
 * purge/resurrect) lands here with actor + field-level before/after.
 * Nothing is editable from this surface; "load more" walks the history.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, storedKey } from '@/api/client'
import type { ChangelogEntry, ListEnvelope } from '@/api/types'
import { absTime, relTime } from '@/lib/format'
import { useLiveStore } from '@/stores/live'
import EmptyState from '@/components/EmptyState.vue'

const PAGE = 30

const props = defineProps<{
  project: string
  caseId: string
}>()

const entries = ref<ChangelogEntry[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref<Error | null>(null)
let seq = 0

async function load(more = false) {
  const mySeq = ++seq
  loading.value = true
  error.value = null
  try {
    const env = await api<ListEnvelope<ChangelogEntry>>(
      `/api/v1/projects/${props.project}/testcases/${props.caseId}/changelog`,
      { params: { limit: PAGE, offset: more ? entries.value.length : 0 } },
    )
    if (mySeq !== seq) return
    entries.value = more ? [...entries.value, ...(env.data ?? [])] : (env.data ?? [])
    total.value = env.page?.total ?? entries.value.length
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err as Error
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(() => [props.project, props.caseId], () => { entries.value = []; void load() }, { immediate: true })
onBeforeUnmount(() => seq++)

const hasMore = computed(() => entries.value.length < total.value)

/** action → human label (the raw action stays in the row title: the
 * vocabulary is the changelog's addressable truth) */
const ACTION_LABELS: Record<string, string> = {
  'case.comment.create': 'comment added',
  'case.comment.edit': 'comment edited',
  'case.comment.delete': 'comment deleted',
  'case.member.set': 'member set',
  'case.member.remove': 'member removed',
  'requirement.link': 'requirement linked',
  'requirement.unlink': 'requirement unlinked',
  'defect.link': 'defect linked',
  'defect.unlink': 'defect unlinked',
  'testcase.hide': 'case hidden',
  'testcase.unhide': 'case unhidden',
  'testcase.resurrect': 'case resurrected',
}

function label(action: string): string {
  return ACTION_LABELS[action] ?? action
}

/** compact value render for the snapshot columns */
function snapValue(v: unknown): string {
  if (v === null || v === undefined) return ''
  if (typeof v === 'string') return v
  if (typeof v === 'number' || typeof v === 'boolean') return String(v)
  try {
    return JSON.stringify(v)
  } catch {
    return String(v)
  }
}

function snapshotPairs(e: ChangelogEntry): { key: string; before: string; after: string }[] {
  const keys = new Set([...Object.keys(e.before ?? {}), ...Object.keys(e.after ?? {})])
  return [...keys].map((key) => ({
    key,
    before: snapValue((e.before as Record<string, unknown> | undefined)?.[key]),
    after: snapValue((e.after as Record<string, unknown> | undefined)?.[key]),
  }))
}

function actorShort(actor: string): string {
  return actor.startsWith('user:') ? actor.slice(5) : actor
}

// --- live: this case's events refresh the log ---------------------------------
const live = useLiveStore()
let unsub: (() => void) | null = null
let settleTimer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  unsub = live.subscribe(
    {
      topics: [`project.${props.project}`],
      onEvent: (ev) => {
        const mine =
          ev.event.startsWith('case.comment.') ||
          ev.event.startsWith('case.member.') ||
          ev.event === 'testcase.hidden' ||
          ev.event === 'testcase.unhidden' ||
          ev.event === 'testcase.resurrected'
        if (!mine || ev.data.caseId !== props.caseId) return
        if (settleTimer) clearTimeout(settleTimer)
        settleTimer = setTimeout(() => void load(), 250)
      },
    },
    { apiKey: () => storedKey() },
  )
})
onBeforeUnmount(() => {
  unsub?.()
  unsub = null
  if (settleTimer) clearTimeout(settleTimer)
})
</script>

<template>
  <section
    class="clog"
    aria-label="Case change log"
    data-testid="case-changelog"
  >
    <header class="head">
      <h2 class="card-title">
        Change log <span class="tor-nums">{{ total }}</span>
      </h2>
      <p class="head-note">
        immutable audit history, newest first
      </p>
    </header>

    <p
      v-if="error"
      class="merror"
    >
      {{ error.message }}
      <button
        class="ghost"
        type="button"
        @click="load()"
      >
        retry
      </button>
    </p>

    <EmptyState
      v-else-if="!entries.length && !loading"
      title="Nothing recorded yet"
      hint="Comments, membership changes, link changes and case-field edits land here."
    />

    <ol
      v-if="entries.length"
      class="log"
    >
      <li
        v-for="e in entries"
        :key="e.id"
        class="lrow"
        :data-action="e.action"
        :title="e.action"
      >
        <div class="lhead">
          <span class="llabel">{{ label(e.action) }}</span>
          <span class="lactor">{{ actorShort(e.actor) }}</span>
          <span
            class="lwhen tor-nums"
            :title="absTime(e.createdAt)"
          >{{ relTime(e.createdAt) }}</span>
        </div>
        <dl
          v-if="snapshotPairs(e).length"
          class="lsnap"
        >
          <div
            v-for="p in snapshotPairs(e)"
            :key="p.key"
            class="lpair"
          >
            <dt class="tor-mono">
              {{ p.key }}
            </dt>
            <dd>
              <span
                v-if="p.before"
                class="lold"
              >{{ p.before }}</span>
              <span
                v-if="p.before && p.after"
                class="larrow"
                aria-hidden="true"
              >→</span>
              <span
                v-if="p.after"
                class="lnew"
              >{{ p.after }}</span>
              <span
                v-if="!p.before && !p.after"
                class="lempty"
              >(set)</span>
            </dd>
          </div>
        </dl>
      </li>
    </ol>

    <button
      v-if="hasMore"
      class="ghost more"
      type="button"
      :disabled="loading"
      @click="load(true)"
    >
      load more ({{ total - entries.length }} older)
    </button>
  </section>
</template>

<style scoped>
.clog {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--tor-space-3);
}
.card-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.head-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.log {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.lrow {
  padding: 8px var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.lrow:first-child {
  border-top: 1px solid var(--color-border-subtle);
}
.lhead {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
}
.llabel {
  color: var(--color-text-primary);
  font-weight: 500;
}
.lactor {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.lwhen {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.lsnap {
  margin: 4px 0 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.lpair {
  display: flex;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-xs);
  align-items: baseline;
}
.lpair dt {
  color: var(--color-text-muted);
  min-width: 90px;
}
.lpair dd {
  margin: 0;
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.lold {
  text-decoration: line-through;
  text-decoration-color: var(--color-border-strong);
  color: var(--color-text-muted);
}
.larrow {
  color: var(--color-text-muted);
  padding: 0 2px;
}
.lempty {
  color: var(--color-text-muted);
  font-style: italic;
}
.merror {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
}
.ghost {
  appearance: none;
  border: 0;
  background: none;
  color: var(--color-link-text);
  text-decoration: underline;
  cursor: pointer;
  font: inherit;
  font-size: inherit;
}
.ghost:disabled {
  opacity: 0.5;
  cursor: default;
}
.more {
  align-self: flex-start;
  font-size: var(--tor-text-sm);
}
</style>
