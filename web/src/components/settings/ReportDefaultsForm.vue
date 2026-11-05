<script setup lang="ts">
/**
 * ReportDefaultsForm: the project's report view settings (M1 Project
 * tab). One decision today — defaultGroupBy, the grouping that drives
 * the test-selection hierarchy — fed by the server's own group-by
 * options (GET /results/group-by), never a hand-list.
 */
import { onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import type { ReportSettings } from '@/api/types'

/** GET /results/group-by rows: {key, label, source} */
interface GroupByOption {
  key: string
  label?: string
  source?: string
}

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const current = ref('')
const options = ref<{ label: string; value: string }[]>([])
const loading = ref(true)
const saving = ref(false)
const loadedGroupBy = ref('')

async function load() {
  if (!props.project) return
  loading.value = true
  try {
    const [rep, groupBy] = await Promise.all([
      api<{ data?: ReportSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`),
      api<{ data?: GroupByOption[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/results/group-by`),
    ])
    current.value = rep.data?.defaultGroupBy ?? ''
    loadedGroupBy.value = current.value
    const keys = groupBy.data ?? []
    options.value = keys.map((k) => ({ label: k.label || k.key, value: k.key }))
    // the stored key must stay selectable even if the option list changed
    if (current.value && !keys.some((k) => k.key === current.value)) {
      options.value.unshift({ label: `${current.value} (stored)`, value: current.value })
    }
  } catch (err) {
    toast.error(`Report defaults not loaded: ${(err as Error).message}`)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

async function save(v: string | null) {
  if (!v) return
  saving.value = true
  try {
    const res = await api<{ data?: ReportSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`, {
      method: 'PUT',
      body: { defaultGroupBy: v },
    })
    current.value = res.data?.defaultGroupBy ?? v
    loadedGroupBy.value = current.value
    toast.success('Report defaults saved')
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
    current.value = loadedGroupBy.value
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="rd-h"
  >
    <header class="head">
      <div>
        <h2 id="rd-h">
          Report defaults
        </h2>
        <p class="hint">
          The default grouping for the test-selection hierarchy in reports —
          and the single place it is set (the settings planes no longer
          carry a competing default_group_by key).
        </p>
      </div>
    </header>

    <div class="row">
      <label
        id="rgb-lbl"
        class="lbl"
      >Default group by</label>
      <NSelect
        :value="current || null"
        :options="options"
        :loading="loading"
        :disabled="saving || !options.length"
        placeholder="Choose a grouping"
        data-testid="report-default-groupby"
        style="width: 260px"
        aria-labelledby="rgb-lbl"
        @update:value="save"
      />
    </div>
  </section>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.head h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.lbl {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
</style>
