<script setup lang="ts">
/**
 * RSQL chip filter bar (spec 04 / PoC-proven UX):
 * - chips for structured predicates, removable with x / Backspace
 * - free text entry; /query/suggest drives keys → operators → values
 *   (partial-RSQL aware, typed server-side)
 * - keyboard: arrows move in the dropdown, Enter picks, Esc closes
 * - chips render as key op value; raw tokens render monospace
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { Suggestion } from '@/api/types'
import { fromRsql, isChip, toRsql, type FilterToken } from '@/lib/rsql'
import TorIcon from './TorIcon.vue'

const props = defineProps<{ filter: string }>()
const emit = defineEmits<{ 'update:filter': [value: string] }>()

const tokens = computed<FilterToken[]>(() => fromRsql(props.filter))
const input = ref('')
const open = ref(false)
const items = ref<Suggestion[]>([])
const active = ref(-1)
const loading = ref(false)
const inputEl = ref<HTMLInputElement | null>(null)
let seq = 0

const OP_SYMBOL: Record<string, string> = {
  '==': '=',
  '!=': '≠',
  '=gt=': '>',
  '=ge=': '≥',
  '=lt=': '<',
  '=le=': '≤',
  '=in=': 'in',
  '=out=': 'not in',
}

async function suggest() {
  const q = input.value
  const mySeq = ++seq
  loading.value = true
  try {
    const resp = await api<{ suggestions?: Suggestion[] }>('/api/v1/query/suggest', {
      params: { q, project: projectForSuggest() },
    })
    if (seq === mySeq) {
      items.value = resp.suggestions ?? (resp as unknown as { data?: Suggestion[] }).data ?? []
      active.value = items.value.length ? 0 : -1
      open.value = items.value.length > 0
    }
  } catch {
    if (seq === mySeq) {
      items.value = []
      open.value = false
    }
  } finally {
    if (seq === mySeq) loading.value = false
  }
}

/** current project from the URL (/p/<project>/…) — suggest scopes to it */
function projectForSuggest(): string {
  const m = window.location.pathname.match(/^\/p\/([^/]+)/)
  return m ? m[1] : ''
}

watch(input, (v) => {
  if (v.trim()) void suggest()
  else {
    open.value = false
    items.value = []
  }
})

function pick(s: Suggestion) {
  // Suggestion completions replace the current input tail. Key suggestions
  // append "key==" so the next round suggests values; value/operator
  // suggestions append their text (server semantics mirror this).
  input.value = s.kind === 'key' ? `${s.value}==` : s.value
  open.value = false
  if (s.kind === 'value' || s.kind === 'operator') {
    commitInput()
  } else {
    void nextTick(() => inputEl.value?.focus())
  }
}

/** Commit the raw input as a token (Enter on non-suggestion text). */
function commitInput() {
  const v = input.value.trim()
  input.value = ''
  open.value = false
  if (!v) return
  // A complete "key==value" tail the user typed becomes a structured chip
  emit('update:filter', joinTokens([...tokens.value, ...tokenizeTail(v)]))
}

function tokenizeTail(v: string): FilterToken[] {
  return fromRsql(v)
}

function joinTokens(ts: FilterToken[]): string {
  return toRsql(ts)
}

function removeToken(i: number) {
  const parts = fromRsql(props.filter)
  parts.splice(i, 1)
  emit('update:filter', toRsql(parts))
}

function removeLastEmpty() {
  if (!input.value && tokens.value.length) {
    removeToken(tokens.value.length - 1)
  }
}

function onKeydown(e: KeyboardEvent) {
  if (open.value && items.value.length) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      active.value = (active.value + 1) % items.value.length
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      active.value = (active.value - 1 + items.value.length) % items.value.length
    } else if (e.key === 'Enter') {
      e.preventDefault()
      if (active.value >= 0) pick(items.value[active.value])
      else commitInput()
    } else if (e.key === 'Escape') {
      open.value = false
    } else if (e.key === 'Tab') {
      open.value = false
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    commitInput()
  } else if (e.key === 'Backspace') {
    removeLastEmpty()
  }
}

function blurClose() {
  // click on suggestion happens before blur; give it a beat
  setTimeout(() => (open.value = false), 150)
}

function chipLabel(t: FilterToken): string {
  return isChip(t) ? `${t.key} ${OP_SYMBOL[t.op] ?? t.op} ${t.value}` : t.raw
}

const chipCount = computed(() => tokens.value.length)
defineExpose({ focus: () => inputEl.value?.focus() })
onBeforeUnmount(() => {
  seq++
})
</script>

<template>
  <div
    class="filterbar"
    :class="{ 'has-chips': chipCount > 0 }"
  >
    <div
      v-if="chipCount"
      class="chips"
      aria-label="Active filters"
    >
      <span
        v-for="(t, i) in tokens"
        :key="i"
        class="chip"
        :class="{ raw: !isChip(t) }"
      >
        <span class="chip-text">{{ chipLabel(t) }}</span>
        <button
          class="chip-x"
          type="button"
          :aria-label="`Remove filter ${chipLabel(t)}`"
          @click="removeToken(i)"
        >
          <TorIcon
            name="x"
            :size="11"
          />
        </button>
      </span>
    </div>
    <div class="inputrow">
      <span
        class="search-icon"
        aria-hidden="true"
      ><TorIcon
        name="search"
        :size="14"
      /></span>
      <input
        id="launch-filter"
        ref="inputEl"
        v-model="input"
        name="filter"
        class="filter-input"
        type="text"
        role="combobox"
        :aria-expanded="open"
        aria-controls="filter-suggest"
        aria-autocomplete="list"
        placeholder="Filter: type key, operator, value (e.g. branch ==)"
        spellcheck="false"
        @keydown="onKeydown"
        @focus="input.trim() && void suggest()"
        @blur="blurClose"
      >
      <span
        v-if="loading"
        class="loading-dot"
        aria-hidden="true"
      />
      <ul
        v-if="open && items.length"
        id="filter-suggest"
        class="suggest"
        role="listbox"
        aria-label="Suggestions"
      >
        <li
          v-for="(s, i) in items"
          :key="s.kind + s.value"
          role="option"
          :aria-selected="i === active"
          class="suggest-item"
          :class="{ active: i === active, [s.kind]: true }"
          @mousedown.prevent="pick(s)"
          @mousemove="active = i"
        >
          <span
            class="suggest-kind"
            aria-hidden="true"
          >{{ s.kind }}</span>
          <span class="suggest-value">{{ s.value }}</span>
          <span
            v-if="s.label"
            class="suggest-label"
          >{{ s.label }}</span>
          <span
            v-if="s.count"
            class="suggest-count tor-nums"
          >{{ s.count }}</span>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.filterbar {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 4px 2px 10px;
  border-radius: 999px;
  border: 1px solid var(--tor-chip-border);
  background: var(--tor-chip-bg);
  font-size: var(--tor-text-xs);
  color: var(--tor-chip-text);
  max-width: 320px;
}
.chip.raw {
  font-family: var(--tor-font-mono);
}
.chip-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chip-x {
  display: inline-flex;
  border: 0;
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
  padding: 3px;
  border-radius: 50%;
}
.chip-x:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.inputrow {
  position: relative;
  display: flex;
  align-items: center;
}
.search-icon {
  position: absolute;
  left: 10px;
  color: var(--color-icon-muted);
  pointer-events: none;
}
.filter-input {
  width: 100%;
  height: 32px;
  padding: 0 32px 0 32px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-sm);
}
.filter-input::placeholder {
  font-family: var(--tor-font-ui);
  color: var(--color-text-muted);
}
.filter-input:focus {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.loading-dot {
  position: absolute;
  right: 10px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  border: 2px solid var(--color-border-default);
  border-top-color: var(--color-focus-ring);
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .loading-dot {
    animation: none;
  }
}
.suggest {
  position: absolute;
  z-index: 30;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  box-shadow: 0 6px 24px rgb(0 0 0 / 14%);
  max-height: 320px;
  overflow: auto;
}
.suggest-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 8px;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
  font-size: var(--tor-text-sm);
}
.suggest-item.active {
  background: var(--color-control-bg-hover);
}
.suggest-kind {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  min-width: 76px;
}
.suggest-value {
  font-family: var(--tor-font-mono);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.suggest-label,
.suggest-count {
  margin-left: auto;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
</style>
