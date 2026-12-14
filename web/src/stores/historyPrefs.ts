/**
 * History column preferences (openspec add-report-v3, task 2.2): the
 * user's chosen label/property subset for the history tab — persisted
 * as ONE per-project map under the registered `history_columns` pref
 * (a pick in project A never overwrites project B's memory, the same
 * shape as `grouping_last`).
 *
 * add-settings-redesign R1: a THIN client of the prefs store — the
 * bucket/sync machinery (offline pending, coalesced PUT, first-sign-in
 * seeding) lives there; this store keeps its historical pinia shape
 * (columns map + loaded flag + columnsFor) for its importers. Deleted
 * when the last importer reads usePref directly.
 *
 * Key format: `label.<kind>` (an attempt label kind) or `prop.<key>`
 * (an owning-run property) — the union picker's vocabulary.
 */
import { watch } from 'vue'
import { defineStore } from 'pinia'
import { usePrefsStore } from '@/stores/prefs'
import { PREF_REGISTRY } from '@/lib/prefs/registry'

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
    /** mirror the pref once the store settles (boot/local or hydration),
     *  then follow it live (hydration answers, other tabs, resets) */
    async load() {
      if (this.loaded) return
      const prefs = usePrefsStore()
      prefs.ensureStarted()
      const mirror = () => {
        const map = prefs.read(PREF_REGISTRY.history_columns)
        this.columns = { ...map }
      }
      await prefs.whenSettled()
      mirror()
      this.loaded = true
      watch(() => prefs.get(PREF_KEY), mirror)
    },
    async setColumns(project: string, keys: string[]) {
      const prefs = usePrefsStore()
      const next = { ...this.columns, [project]: keys }
      this.columns = next
      prefs.set(PREF_KEY, next)
    },
  },
})
