<script setup lang="ts">
/**
 * ActivityTab (openspec add-defect-view-refactoring, redesign A3): the
 * triage log feed — GET /defects/{id}/activity (the S0 endpoint),
 * newest first: who did what, when. The actor is humanized (user: →
 * "someone", key: → "an API key", system/plugin stay verbatim); the
 * note is the content — it already carries the design's copy from
 * every transition, merge and policy write.
 */
import { computed, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { DefectActivityEntry } from '@/api/types'
import { errorText } from '@/lib/errorText'
import { absTime, relTime } from '@/lib/format'
import TorLoadMore from '@/components/ui/TorLoadMore.vue'

const props = defineProps<{
  project: string
  defectId: string
}>()

const emit = defineEmits<{
  /** the feed's server total: the tab badge + empty-tab rule */
  total: [n: number]
}>()

const rows = ref<DefectActivityEntry[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref('')

/** how many rows are shown (offset paging, "More" while under total) */
const shown = computed(() => rows.value.length)

const PAGE = 50

let seq = 0
async function load(reset: boolean) {
  const mySeq = ++seq
  if (reset) {
    rows.value = []
    total.value = 0
  }
  loading.value = true
  error.value = ''
  try {
    const res = await api<{
      data: DefectActivityEntry[]
      page: { total: number }
    }>(`/api/v1/projects/${props.project}/defects/${props.defectId}/activity`, {
      params: { limit: PAGE, offset: shown.value },
    })
    if (mySeq !== seq) return
    rows.value = reset ? res.data : [...rows.value, ...res.data]
    total.value = res.page?.total ?? rows.value.length
    emit('total', total.value)
  } catch (err) {
    // guidance rides along (errorText): the tab's inline error line
    if (mySeq === seq) {
      const { message, guidance } = errorText(err)
      error.value = guidance ? `${message} ${guidance}` : message
    }
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [props.project, props.defectId] as const,
  () => void load(true),
  { immediate: true },
)

function actorLabel(actor: string): string {
  if (actor === 'system') return 'system'
  if (actor.startsWith('user:')) return actor.slice(5)
  if (actor.startsWith('key:')) return `API key ${actor.slice(4)}`
  if (actor.startsWith('plugin:')) return actor
  return actor
}
</script>

<template>
  <div
    class="act"
    data-testid="activity-tab"
  >
    <p
      v-if="loading && !rows.length"
      class="a-note"
      aria-busy="true"
    >
      Loading the triage log…
    </p>
    <p
      v-else-if="error && !rows.length"
      class="a-note a-err"
    >
      The log did not load: {{ error }}
      <button
        class="a-more tor-hit"
        type="button"
        @click="load(true)"
      >
        Retry
      </button>
    </p>
    <p
      v-else-if="!rows.length"
      class="a-note"
    >
      No triage actions recorded yet. State changes, merges and policy
      edits land here.
    </p>
    <template v-else>
      <ol class="a-list">
        <li
          v-for="r in rows"
          :key="r.id"
          class="a-row"
          :data-testid="`activity-row-${r.id}`"
        >
          <span class="a-dot tor-mono">{{ actorLabel(r.actor).slice(0, 2) }}</span>
          <span class="a-body">
            <span class="a-note-text">{{ r.note }}</span>
            <span class="a-meta">
              <span class="a-actor">{{ actorLabel(r.actor) }}</span>
              <span :title="absTime(r.createdAt)"> · {{ relTime(r.createdAt) }}</span>
            </span>
          </span>
        </li>
      </ol>
      <!-- S4: the pager is TorLoadMore — one copy, one count, the
           label stays while the spinner fades in; the fix round wires
           the paging error INLINE (§5.2: "Did not load. Retry" — the
           list stays up, the failed page retries in place) -->
      <TorLoadMore
        class="a-more-row"
        :shown="shown"
        :total="total"
        :loading="loading"
        :error="error"
        label="More"
        @load-more="load(false)"
        @retry="load(false)"
      />
    </template>
  </div>
</template>

<style scoped>
.act {
  min-width: 0;
}
.a-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.a-err {
  color: var(--color-text-primary);
}
.a-list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.a-row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
}
.a-row:hover {
  background: var(--color-control-bg-hover);
}
.a-dot {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-top: 1px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  overflow: hidden;
}
.a-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.a-note-text {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  overflow-wrap: anywhere;
}
.a-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.a-actor {
  color: var(--color-text-secondary);
}
.a-more-row {
  margin: var(--tor-space-2) 0 0;
}
.a-more {
  padding: 1px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.a-more:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.a-more:disabled {
  opacity: 0.55;
  cursor: default;
}
</style>
