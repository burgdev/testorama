<script setup lang="ts">
/**
 * TorFilterQuickChips (fix-filter-unification design §4): the favorite
 * chips OUTSIDE the filter input — test runs / cases page toolbars and
 * the dashboard bar (behind a hairline divider), 28px targets with the
 * pressed check glyph (never color alone), capped at 6 visible with a
 * searchable More popover (Personal / Group / Project sections, a pin
 * toggle per row, the "Manage saved filters" footer).
 *
 * Which chips: the project quick list first (quick_filters.<context>,
 * maintainers only, the dashboard_tabs KV pattern), then the viewer's
 * per-viewer favorites, de-duplicated.
 *
 * Combining (the "platform linux and windows" case, §4.3): clicking an
 * unpressed chip adds its named token; if the new expression references
 * EXACTLY the same key set as an already-active named token they join
 * with or — Linux plus Windows reads "Linux or Windows", never an
 * empty AND. Clicking a pressed chip removes it.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import type { SavedFilter } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import {
  filterContains,
  joinConnector,
  normalizeRsql,
  quickChipFilters,
  quickFiltersSettingKey,
  scopeIcon,
  scopeWords,
  type FilterContext,
} from '@/lib/filterContexts'
import { cloneChains, fromRsqlChains, isChip, isGroup, toRsqlChains, tokenToRsql } from '@/lib/rsql'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

const props = withDefaults(
  defineProps<{
    context: FilterContext
    filter: string
    saved?: string
    /** optional trailing count island slot name (compare Counter parity) */
    project?: string
  }>(),
  { saved: '', project: '' },
)

const emit = defineEmits<{
  'update:filter': [value: string]
  'update:saved': [value: string]
}>()

const route = useRoute() as ReturnType<typeof useRoute> | undefined
const toast = useToastStore()

const project = computed(() => props.project || ((route?.params?.project as string) ?? ''))
const allFilters = ref<SavedFilter[]>([])
const projectQuickIds = ref<string[]>([])
const moreOpen = ref(false)
const moreSearch = ref('')
const rootEl = ref<HTMLElement | null>(null)
const moreSearchEl = ref<HTMLInputElement | null>(null)

/** the search takes focus when the More popover opens (the picker law:
 *  typing is the point) */
watch(moreOpen, (on) => {
  if (!on) return
  moreSearch.value = ''
  void nextTick(() => moreSearchEl.value?.focus())
})

const annotatedIds = computed(() => props.saved.split(',').map((s) => s.trim()).filter(Boolean))

async function load() {
  if (!project.value) return
  try {
    const [filters, settings] = await Promise.all([
      api<{ data: SavedFilter[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/filters`).catch(() => null),
      api<{ data: { key?: string; value?: unknown }[] }>(`/api/v1/projects/${encodeURIComponent(project.value)}/settings`).catch(() => null),
    ])
    allFilters.value = filters && Array.isArray(filters.data) ? filters.data : []
    const row = settings?.data?.find((e) => e.key === quickFiltersSettingKey(props.context))
    const raw = row?.value
    if (typeof raw === 'string') {
      try {
        const parsed = JSON.parse(raw)
        if (Array.isArray(parsed)) projectQuickIds.value = parsed.filter((x) => typeof x === 'string').slice(0, 6)
      } catch {
        projectQuickIds.value = []
      }
    } else if (Array.isArray(raw)) {
      projectQuickIds.value = raw.filter((x) => typeof x === 'string').slice(0, 6)
    }
  } catch {
    allFilters.value = []
  }
}
onMounted(load)
// the save (or remove) updates ?saved= → the prop changes → the list
// must refetch or a freshly-saved favorite stays invisible until a
// full page reload (the visual-pass finding)
watch(() => props.saved, () => { void load() })

// S6b: the More popover's ENGINE is TorPopover (L4/L17's one owner —
// outside-close and Esc ride the layer stack); the searchable rows
// are the content and keep their own anatomy

/** quick candidates: project quick list, then viewer favorites */
const candidates = computed(() => quickChipFilters(allFilters.value, projectQuickIds.value))

/** a chip is pressed when its expression is already active — the
 *  whole query, a whole chain, a parenthesized group, or a single
 *  bare term of a chain (filterContains: the combine law's other
 *  half — an already-active template is never re-added, and pressing
 *  it again removes it instead of duplicating) */
function isActive(f: SavedFilter): boolean {
  return filterContains(props.filter, f.filter)
}

/** visible chips: the cap is 6, further limited by measured width (the
 * width cap degrades to the count cap when measurement is impossible) */
const VISIBLE_CAP = 6
const visible = computed(() => candidates.value.slice(0, VISIBLE_CAP))
const overflow = computed(() => candidates.value.slice(VISIBLE_CAP))

/** clicking: toggle the named token in the query (the connector
 *  rule). The COMBINE LAW (fix 5): the add path appends (<expr>) and
 *  never replaces; serialization goes through toRsqlChains so quoted
 *  values round-trip verbatim. */
function toggle(f: SavedFilter) {
  if (isActive(f)) {
    removeFilter(f)
    return
  }
  const conn = joinConnector(props.filter, f.filter)
  // the PARSED body lands as terms (fix-filter-blocks): a real bracket
  // block for a multi-chain expression, a bare chip for one predicate
  const terms = fromRsqlChains(`(${f.filter})`).flatMap((chain) => chain)
  const chains = cloneChains(fromRsqlChains(props.filter))
  if (!terms.length) return
  if (conn === 'and' && chains.length) chains[chains.length - 1]!.push(...terms)
  else chains.push([...terms])
  emit('update:filter', toRsqlChains(chains))
  if (!annotatedIds.value.includes(f.id)) {
    emit('update:saved', [...annotatedIds.value, f.id].join(','))
  }
}

/** remove ONLY the covered term — the whole query when it IS the
 *  template, else the covered chain / bracket group (structured or
 *  raw) / bare chip. The owner's filter terms beside the template
 *  stay put. */
function removeFilter(f: SavedFilter) {
  const target = normalizeRsql(f.filter)
  const chains = cloneChains(fromRsqlChains(props.filter))
  if (!target) return
  if (normalizeRsql(props.filter) === target) {
    emit('update:filter', '')
  } else {
    for (let ci = 0; ci < chains.length; ci++) {
      const chain = chains[ci]!
      if (normalizeRsql(chain.map((t) => (isChip(t) ? `${t.key}${t.op}${t.value}` : tokenToRsql(t))).join(';')) === target) {
        chains.splice(ci, 1)
        break
      }
      const ti = chain.findIndex(
        (t) =>
          (isChip(t) && normalizeRsql(`${t.key}${t.op}${t.value}`) === target) ||
          ((isGroup(t) || (!isChip(t) && t.raw.startsWith('(') && t.raw.endsWith(')'))) && normalizeRsql(tokenToRsql(t)) === target),
      )
      if (ti >= 0) {
        chain.splice(ti, 1)
        if (!chain.length) chains.splice(ci, 1)
        break
      }
    }
    emit('update:filter', toRsqlChains(chains))
  }
  if (annotatedIds.value.includes(f.id)) {
    emit('update:saved', annotatedIds.value.filter((x) => x !== f.id).join(','))
  }
}

/** the More popover: searchable, scope sections, pin toggle per row */
const moreSections = computed(() => {
  const q = moreSearch.value.trim().toLowerCase()
  const match = (f: SavedFilter) => !q || f.name.toLowerCase().includes(q) || f.filter.toLowerCase().includes(q)
  const section = (scope: string) => overflow.value.concat(visible.value).filter((f) => (f.scope ?? 'project') === scope && match(f))
  return [
    { label: 'Personal', filters: section('personal') },
    { label: 'Group', filters: section('group') },
    { label: 'Project', filters: section('project') },
  ].filter((s) => s.filters.length)
})

async function pin(f: SavedFilter, on: boolean) {
  try {
    await api(`/api/v1/projects/${encodeURIComponent(project.value)}/filters/${f.id}`, {
      method: 'PUT',
      body: { favorite: on },
    })
    f.favorite = on
    await load()
  } catch (err) {
    toast.error(`Filter not updated: ${(err as Error).message}`)
  }
}

/** keyboard: the row is a toolbar (roving tabindex, arrows move) */
function onKeydown(e: KeyboardEvent) {
  const btns = Array.from(rootEl.value?.querySelectorAll<HTMLButtonElement>('.tqc-chip') ?? [])
  if (!btns.length) return
  const idx = btns.findIndex((b) => b === document.activeElement)
  if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
    e.preventDefault()
    const next = btns[(idx + (e.key === 'ArrowRight' ? 1 : -1) + btns.length) % btns.length]
    next?.focus()
  }
}
</script>

<template>
  <div
    ref="rootEl"
    class="tqc"
    role="toolbar"
    :aria-label="`Quick filters`"
    data-testid="tor-quick-chips"
    @keydown="onKeydown"
  >
    <button
      v-for="f in visible"
      :key="f.id"
      class="tqc-chip"
      :class="{ pressed: isActive(f) }"
      type="button"
      :aria-pressed="isActive(f)"
      :title="`${f.name}, ${scopeWords(f.scope)}: ${f.filter}`"
      :data-testid="`quick-chip-${f.id}`"
      @click="toggle(f)"
    >
      <TorIcon
        v-if="isActive(f)"
        name="check"
        :size="12"
      />
      <span class="tqc-label">{{ f.name }}</span>
      <TorIcon
        v-if="scopeIcon(f.scope)"
        :name="scopeIcon(f.scope)"
        :size="12"
        class="tqc-scope"
      />
      <slot
        name="count"
        :filter="f"
      />
    </button>

    <!-- the More popover: searchable overflow, scope sections (S6b:
         TorPopover owns the open/close/outside/Esc engine; the trigger
         keeps the aria wiring through the slot props) -->
    <TorPopover
      v-if="overflow.length"
      v-model:open="moreOpen"
      kind="dialog"
      label="More quick filters"
      placement="bottom-start"
      :width="340"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          class="tqc-chip more"
          type="button"
          data-testid="quick-chips-more"
        >
          <span class="tqc-label">More</span>
          <span class="tqc-count tor-nums">{{ candidates.length }}</span>
          <TorIcon
            name="chevron-down"
            :size="12"
          />
        </button>
      </template>
      <div
        class="tqc-pop"
        data-testid="quick-chips-popover"
      >
        <input
          ref="moreSearchEl"
          v-model="moreSearch"
          class="tqc-search"
          type="text"
          placeholder="Search filters..."
          spellcheck="false"
          data-testid="quick-chips-search"
        >
        <div
          v-for="s in moreSections"
          :key="s.label"
          class="tqc-sec"
        >
          <p class="tqc-sechead">
            {{ s.label }}
          </p>
          <div
            v-for="f in s.filters"
            :key="f.id"
            class="tqc-row"
          >
            <button
              class="tqc-rowbtn tor-ring-inset"
              type="button"
              :aria-pressed="isActive(f)"
              @click="toggle(f); moreOpen = false"
            >
              <TorIcon
                v-if="isActive(f)"
                name="check"
                :size="12"
              />
              <span class="tqc-rowname">{{ f.name }}</span>
              <span class="tqc-rowfilter tor-mono">{{ f.filter }}</span>
            </button>
            <button
              class="tqc-pin"
              type="button"
              :aria-label="f.favorite ? `Unpin ${f.name}` : `Pin ${f.name}`"
              :title="f.favorite ? 'Remove from your quick filters' : 'Pin to your quick filters'"
              @click="pin(f, !f.favorite)"
            >
              <TorIcon
                :name="f.favorite ? 'pin' : 'pin-off'"
                :size="12"
              />
            </button>
          </div>
        </div>
        <p
          v-if="!moreSections.length"
          class="tqc-empty"
        >
          No filter matches.
        </p>
        <a
          class="tqc-manage"
          href="#/settings"
          @click="moreOpen = false"
        >Manage saved filters</a>
      </div>
    </TorPopover>
  </div>
</template>

<style scoped>
.tqc {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  flex-wrap: wrap;
}
/* the chip: 28px target, radius 6 (never pill), 14px text */
.tqc-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: var(--tor-filter-quick-h);
  box-sizing: border-box;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.tqc-chip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* pressed: subtle accent + the leading check — never color alone */
.tqc-chip.pressed {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
}
.tqc-chip.pressed :deep(svg) {
  color: var(--color-nav-item-text-active);
}
.tqc-label {
  white-space: nowrap;
}
.tqc-scope {
  color: var(--color-text-muted);
}
.tqc-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the More popover */
/* the More content (S6b: TorPopover owns the surface and the
 * positioning — this is the CONTENT; the negative margin eats the
 * panel's padding so the sections read as before) */
.tqc-pop {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  margin: calc(var(--tor-space-3) * -1);
}
.tqc-search {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.tqc-sechead {
  margin: 0;
  padding: var(--tor-space-1) var(--tor-space-2) 0;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.tqc-row {
  display: flex;
  align-items: center;
  gap: 2px;
  border-radius: var(--tor-radius-control);
}
.tqc-row:hover {
  background: var(--color-control-bg-hover);
}
.tqc-rowbtn {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
  height: 32px;
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.tqc-rowname {
  flex: none;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tqc-rowfilter {
  flex: 1;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tqc-pin {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  margin-right: 4px;
}
.tqc-pin:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tqc-empty {
  margin: 0;
  padding: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.tqc-manage {
  align-self: flex-start;
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-xs);
  text-decoration: none;
  padding: var(--tor-space-1) var(--tor-space-2);
}
.tqc-manage:hover {
  text-decoration: underline;
}
</style>
