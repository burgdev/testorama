/**
 * History column preferences (openspec add-report-v3, task 2.2): the
 * user's chosen label/property subset for the history tab — persisted
 * on the user-pref plane as ONE per-project map under `history_columns`
 * (a pick in project A never overwrites project B's memory, the same
 * shape as `grouping_last`). Pinia holds the session state; writes are
 * optimistic (a failed PUT never blocks the pick — the session mirror
 * outranks the stale durable until the next boot re-reads the truth).
 *
 * Key format: `label.<kind>` (an attempt label kind) or `prop.<key>`
 * (an owning-run property) — the union picker's vocabulary.
 */
import { defineStore } from 'pinia'
import { api } from '@/api/client'

const PREF_KEY = 'history_columns'

export function historyColumnKey(lane: 'label' | 'prop', key: string): string {
  return `${lane}.${key}`
}

export function parseHistoryColumnKey(token: string): { lane: 'label' | 'prop'; key: string } | null {
  if (token.startsWith('label.')) return { lane: 'label', key: token.slice(6) }
  if (token.startsWith('prop.')) return { lane: 'prop', key: token.slice(5) }
  return null
}

export const useHistoryPrefs = defineStore('historyPrefs', {
  state: () => ({
    /** project → chosen column tokens (stable union order kept by the picker) */
    columns: {} as Record<string, string[]>,
    loaded: false,
  }),
  getters: {
    columnsFor(state) {
      return (project: string): string[] => state.columns[project] ?? []
    },
  },
  actions: {
    async load() {
      if (this.loaded) return
      try {
        const res = await api<{ data: { key: string; value?: unknown }[] }>('/api/v1/me/prefs')
        const entry = (res.data ?? []).find((e) => e.key === PREF_KEY)
        if (entry && typeof entry.value === 'object' && entry.value !== null) {
          const map = entry.value as Record<string, unknown>
          for (const [project, keys] of Object.entries(map)) {
            if (Array.isArray(keys)) this.columns[project] = keys.filter((k): k is string => typeof k === 'string')
          }
        }
      } catch {
        /* prefs unreadable (no auth/embed) — the session default stands */
      }
      this.loaded = true
    },
    async setColumns(project: string, keys: string[]) {
      const next = { ...this.columns, [project]: keys }
      this.columns = next
      try {
        await api('/api/v1/me/prefs', { method: 'PUT', body: { values: { [PREF_KEY]: next } } })
      } catch {
        /* quiet: the optimistic value stands for this session */
      }
    },
  },
})
