<script setup lang="ts">
/**
 * CaseRequirementsTab (openspec fix-case-view task 4): the structured
 * requirement records linked to this case — the REQUIREMENTS tab is its
 * own surface (the ruling: structured traceability lives here; the
 * Links tab holds external URL references). Data path: the requirements
 * list endpoint with the case==<id> set-membership filter (the one
 * field this lane added to the requirement registry — no new endpoint).
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import type { ListEnvelope } from '@/api/types'
import { errorText } from '@/lib/errorText'
import { passRatePct } from '@/lib/format'
import { safeHref } from '@/lib/safeUrl'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

/** GET /projects/{p}/requirements items (the server's RequirementItem) */
interface RequirementRecord {
  id: string
  key: string
  title: string
  description: string
  status: string
  source: string
  externalUrl: string
  cases: number
  passed: number
  coveragePct: number | null
  updatedAt: number
}

const props = defineProps<{
  project: string
  caseId: string
}>()

const rows = ref<RequirementRecord[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref<ReturnType<typeof errorText> | null>(null)
let seq = 0

async function load() {
  const my = ++seq
  loading.value = true
  error.value = null
  try {
    const env = await api<ListEnvelope<RequirementRecord>>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/requirements`,
      { params: { filter: `case==${props.caseId}`, limit: 50 } },
    )
    if (my !== seq) return
    rows.value = env.data ?? []
    total.value = env.page?.total ?? rows.value.length
  } catch (err) {
    if (my !== seq) return
    error.value = errorText(err)
  } finally {
    if (my === seq) loading.value = false
  }
}

onMounted(() => void load())

const sourceLabel = computed(() => (s: string) =>
  s === 'code' ? 'from code' : s === 'import' ? 'imported' : 'manual',
)
</script>

<template>
  <div
    class="rt"
    data-testid="case-requirements-tab"
  >
    <p
      v-if="error"
      class="rt-note"
    >
      {{ error.message }}
      <button
        class="ghost"
        type="button"
        @click="load()"
      >
        Retry
      </button>
    </p>
    <TorSkeleton v-else-if="loading && !rows.length" />
    <TorEmptyState
      v-else-if="!rows.length"
      title="No requirements linked"
      hint="Requirement links arrive from code markers, imports or the traceability matrix."
    />
    <ul
      v-else
      class="rt-list"
      data-testid="case-requirements-list"
    >
      <li
        v-for="r in rows"
        :key="r.id"
        class="rt-row"
      >
        <TorStatusLabel :status="r.status === 'active' ? 'passed' : r.status === 'deprecated' ? 'skipped' : 'unknown'" />
        <div class="rt-main">
          <span class="rt-title">
            <span class="rt-key tor-mono">{{ r.key }}</span>
            {{ r.title || 'Untitled requirement' }}
          </span>
          <span class="rt-meta tor-nums">
            {{ sourceLabel(r.source) }}
            <template v-if="r.coveragePct !== null && r.coveragePct !== undefined">
              · {{ passRatePct({ passed: r.passed, total: r.cases }) }}% passing under this requirement
            </template>
          </span>
          <p
            v-if="r.description"
            class="rt-desc"
          >
            {{ r.description }}
          </p>
        </div>
        <a
          v-if="safeHref(r.externalUrl)"
          class="rt-ext"
          :href="safeHref(r.externalUrl)"
          target="_blank"
          rel="noopener noreferrer"
          title="Open the requirement's external page"
          aria-label="Open the requirement's external page"
        ><TorIcon
          name="external"
          :size="14"
        /></a>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.rt {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.rt-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.rt-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.rt-row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
}
.rt-row:last-child {
  border-bottom: 0;
}
.rt-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rt-title {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
.rt-key {
  color: var(--color-text-secondary);
  margin-right: 6px;
}
.rt-meta {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.rt-desc {
  margin: 2px 0 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.rt-ext {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  flex: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
}
.rt-ext:hover {
  color: var(--color-link-text);
  background: var(--color-control-bg-hover);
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
</style>
