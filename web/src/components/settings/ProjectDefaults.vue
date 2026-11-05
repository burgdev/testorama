<script setup lang="ts">
/**
 * ProjectDefaults: the project-plane KV defaults + their provenance (M1
 * Project tab). The five overlapping keys (theme, density,
 * default_group_by, table_columns, default_project) resolve user >
 * project > global > built-in — this editor sets the PROJECT leg and
 * shows, per key, which plane actually answers (SourceBadge from
 * /settings/effective). Resetting a row deletes the project override
 * (the next plane down answers).
 *
 * Value editors are typed per key: enums select, free strings input,
 * table_columns a comma-separated editor of column ids (KvEditors.ts).
 * Writes are validated shapes server-side (PUT /settings) — a refusal
 * rolls back with a refetch.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import SourceBadge from './SourceBadge.vue'
import { StringEditor, ColumnsEditor } from './KvEditors'
import TorIcon from '@/components/TorIcon.vue'
import type { EffectiveEntry, SettingsEntry } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const entries = ref<SettingsEntry[]>([])
const effective = ref<EffectiveEntry[]>([])
const loading = ref(true)
const savingKey = ref('')
const draftId = ref(0) /* force-edit re-render on reload */

const THEME_OPTIONS = ['system', 'light', 'dark'].map((v) => ({ label: v, value: v }))
const DENSITY_OPTIONS = ['comfortable', 'compact'].map((v) => ({ label: v, value: v }))
/** default_project's vocabulary: the real project list (P1-8 — the
 *  key was a free-string editor for what is always a project id) */
const projectOptions = ref<{ label: string; value: string }[]>([])

async function loadProjectOptions() {
  try {
    const env = await api<{ data: { id: string; name?: string }[] }>('/api/v1/projects', { params: { limit: 100 } })
    projectOptions.value = (env.data ?? []).map((p) => ({ label: p.name || p.id, value: p.id }))
  } catch {
    projectOptions.value = []
  }
}

const byKey = computed(() => {
  const m = new Map<string, SettingsEntry>()
  for (const e of entries.value) m.set(e.key, e)
  return m
})
const effByKey = computed(() => {
  const m = new Map<string, EffectiveEntry>()
  for (const e of effective.value) m.set(e.key, e)
  return m
})

/** ONE SOURCE (ux-overhaul P1-8): default_group_by is GONE from the KV
 *  planes — it duplicated Report defaults in a second vocabulary
 *  ('suite' vs 'Packages') while no report surface read it (the report
 *  tree follows /report/settings only). Report defaults owns the
 *  concept; this table carries the keys reports never read. One
 *  control per column: enum keys select, table_columns the list editor. */
const ROWS: { key: string; label: string; kind: 'theme' | 'density' | 'project' | 'columns' }[] = [
  { key: 'theme', label: 'Theme', kind: 'theme' },
  { key: 'density', label: 'Density', kind: 'density' },
  { key: 'table_columns', label: 'Table columns', kind: 'columns' },
  { key: 'default_project', label: 'Default project', kind: 'project' },
]

async function load() {
  if (!props.project) return
  loading.value = true
  try {
    const [kv, eff] = await Promise.all([
      api<{ data: SettingsEntry[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`),
      api<{ data: EffectiveEntry[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/effective`),
    ])
    entries.value = kv.data ?? []
    effective.value = eff.data ?? []
    draftId.value++
  } catch (err) {
    toast.error(`Defaults not loaded: ${(err as Error).message}`)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  void loadProjectOptions()
})
watch(() => props.project, () => void load())

function setValue(key: string, value: unknown) {
  void write(key, value)
}

async function write(key: string, value: unknown) {
  savingKey.value = key
  try {
    const res = await api<{ data: SettingsEntry[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`, {
      method: 'PUT',
      body: { values: { [key]: value } },
    })
    entries.value = res.data ?? entries.value
    const eff = await api<{ data: EffectiveEntry[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/effective`)
    effective.value = eff.data ?? effective.value
    draftId.value++
  } catch (err) {
    toast.error(`"${key}" not saved: ${(err as Error).message}`)
    await load()
  } finally {
    savingKey.value = ''
  }
}

async function clearKey(key: string) {
  savingKey.value = key
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/${encodeURIComponent(key)}`, { method: 'DELETE' })
    await load()
  } catch (err) {
    toast.error(`"${key}" not reset: ${(err as Error).message}`)
  } finally {
    savingKey.value = ''
  }
}

/** rows the user unlocked for overriding (no project value yet; the
 *  inherited global/user value shows LOCKED until Override is clicked) */
const overrideOpen = ref(new Set<string>())

function unlockOverride(key: string) {
  overrideOpen.value = new Set([...overrideOpen.value, key])
  draftId.value++
}

/** the inherited value that would answer if this project set nothing */
function inheritedEntry(key: string): { source?: string; value?: unknown } | undefined {
  return effByKey.value.get(key)
}

function fmtEff(v: unknown): string {
  if (v === null || v === undefined) return 'unset'
  if (Array.isArray(v)) return v.join(', ')
  return String(v)
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="pd-h"
  >
    <header class="head">
      <div>
        <h2 id="pd-h">
          Project defaults
        </h2>
        <p class="hint">
          Defaults this project sets for its users. Each key shows which plane
          actually answers for <em>you</em> right now — user beats project,
          project beats global, global beats the built-in. Report grouping
          lives in Report defaults below: one source, never two.
        </p>
      </div>
    </header>

    <table
      v-if="!loading || entries.length"
      class="tbl"
    >
      <thead>
        <tr>
          <th>Key</th>
          <th>Project value</th>
          <th>Effective for you</th>
          <th><span class="tor-sr">Reset</span></th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="row in ROWS"
          :key="`${row.key}-${draftId}`"
          :class="{ busy: savingKey === row.key }"
        >
          <td class="keycell">
            <span
              class="keyname tor-mono"
              :title="byKey.has(row.key) ? `set ${relTime(byKey.get(row.key)?.updatedAt)} by ${byKey.get(row.key)?.updatedBy || 'unknown'}` : 'not set at this plane'"
            >{{ row.key }}</span>
          </td>
          <td class="valcell">
            <!-- the OVERRIDE PATTERN (add-settings-ux P2): no project value +
                 an inherited global/user value → the inherited value shows
                 LOCKED with an Override affordance (unlock = set a project
                 value; the editor appears). A set project value keeps the
                 editor + Clear override (falls back). -->
            <div
              v-if="!byKey.has(row.key) && !overrideOpen.has(row.key) && inheritedEntry(row.key) && ['global', 'user', 'space'].includes(String(inheritedEntry(row.key)?.source))"
              class="locked-row"
            >
              <span
                class="lockchip"
                :title="`Inherited from the ${inheritedEntry(row.key)?.source} plane; Override sets a project value`"
              >
                <TorIcon
                  name="eye"
                  :size="11"
                />
                Inherited
              </span>
              <code class="locked-val tor-mono">{{ fmtEff(inheritedEntry(row.key)?.value) }}</code>
              <button
                class="ovbtn"
                type="button"
                :data-testid="`pd-override-${row.key}`"
                @click="unlockOverride(row.key)"
              >
                Override
              </button>
            </div>
            <NSelect
              v-else-if="row.kind === 'theme'"
              :value="(byKey.get(row.key)?.value as string) || null"
              :options="THEME_OPTIONS"
              size="small"
              placeholder="not set (inherit)"
              style="width: 150px"
              :aria-label="`${row.label} project value`"
              @update:value="(v: string) => setValue(row.key, v)"
            />
            <NSelect
              v-else-if="row.kind === 'density'"
              :value="(byKey.get(row.key)?.value as string) || null"
              :options="DENSITY_OPTIONS"
              size="small"
              placeholder="not set (inherit)"
              style="width: 150px"
              :aria-label="`${row.label} project value`"
              @update:value="(v: string) => setValue(row.key, v)"
            />
            <NSelect
              v-else-if="row.kind === 'project'"
              :value="(byKey.get(row.key)?.value as string) || null"
              :options="projectOptions"
              size="small"
              placeholder="not set (inherit)"
              clearable
              filterable
              style="width: 190px"
              :aria-label="`${row.label} project value`"
              @update:value="(v: string | null) => (v === null ? clearKey(row.key) : setValue(row.key, v))"
            />
            <ColumnsEditor
              v-else-if="row.kind === 'columns'"
              :model-value="(byKey.get(row.key)?.value as string[]) ?? null"
              @save="(cols: string[]) => setValue(row.key, cols)"
            />
            <StringEditor
              v-else
              :model-value="(byKey.get(row.key)?.value as string) ?? ''"
              placeholder="not set (inherit)"
              :aria="`${row.label} project value`"
              :testid="`pd-${row.key}`"
              @save="(v: string) => setValue(row.key, v)"
            />
          </td>
          <td class="effcell">
            <SourceBadge :source="effByKey.get(row.key)?.source" />
            <span class="effval">{{ fmtEff(effByKey.get(row.key)?.value) }}</span>
          </td>
          <td class="rm">
            <button
              v-if="byKey.has(row.key)"
              class="iconbtn"
              type="button"
              :title="`Clear override — ${row.key} falls back to the ${effByKey.get(row.key)?.source ?? 'next'} plane`"
              :aria-label="`Clear override ${row.key}`"
              :data-testid="`pd-reset-${row.key}`"
              @click="clearKey(row.key)"
            >
              <TorIcon
                name="refresh"
                :size="13"
              />
            </button>
          </td>
        </tr>
      </tbody>
    </table>
    <p
      v-else
      class="state"
    >
      Loading defaults…
    </p>
    <p
      v-if="entries.length"
      class="meta"
    >
      <template
        v-for="(e, i) in entries"
        :key="e.key"
      >
        <template v-if="i > 0">
          ·
        </template>
        <span class="tor-mono">{{ e.key }}</span> set {{ relTime(e.updatedAt) }} by {{ e.updatedBy || 'unknown' }}
      </template>
    </p>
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
  max-width: 68ch;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: 12px;
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 8px 8px 8px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
tr.busy {
  opacity: 0.55;
}
.keycell {
  min-width: 170px;
}
.keyname {
  display: block;
  font-size: 13px;
  color: var(--color-text-secondary);
}
.effcell {
  white-space: nowrap;
}
.effval {
  margin-left: 8px;
  color: var(--color-text-secondary);
  font-size: 13px;
}
.rm {
  width: 36px;
  text-align: right;
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.meta {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-muted);
}
/* the locked inherited value + Override affordance */
.locked-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.lockchip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-muted);
  font-size: 11px;
  line-height: 16px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.locked-val {
  font-size: 13px;
  color: var(--color-text-secondary);
}
.ovbtn {
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.ovbtn:hover {
  background: var(--color-nav-item-bg-active-hover, var(--color-accent-bg-subtle));
}

.meta :deep(.tor-mono) {
  font-size: 12px;
}

/* the KvEditors inputs live unscoped above — style them through :deep */
.valcell :deep(.in) {
  height: 28px;
  width: 220px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: 13px;
}
.valcell :deep(.in.wide) {
  width: 320px;
}
.valcell :deep(.in:focus) {
  border-color: var(--color-focus-ring);
  outline: none;
}
.valcell :deep(.setbtn) {
  /* the dashed ghost-chip vocabulary now ships globally (base.css
   * .tor-ghost-chip — ux-overhaul P1-2); only surface sizing stays */
  padding: 2px 10px;
  font-size: 13px;
}
.valcell :deep(.setbtn:hover) {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
</style>
