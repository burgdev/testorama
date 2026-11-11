/**
 * runContext (fix-one-shell, the audit's M4): the loaded CURRENT run's
 * detail, shared with the app shell. The report and compare views
 * already fetch the run; the shell's top-bar trail (the RunSwitcher
 * tail on the report route, the run-name link on the compare route)
 * needs the same detail for its label - this store is the one seam, so
 * the shell never re-fetches what the view below already loaded.
 *
 * KEYED BY RUN ID (never "the last one loaded"): `runFor(id)` answers
 * only for the id it was written under, so a stale detail can never
 * render under a different run's URL - the badrun case (fetch fails,
 * nothing written) leaves the shell honestly on the raw id.
 */
import { defineStore } from 'pinia'
import type { TestRunDetail } from '@/api/types'

export const useRunContextStore = defineStore('runContext', {
  state: () => ({ byId: {} as Record<string, TestRunDetail> }),
  actions: {
    /** the view's own successful fetch: remember THIS run's detail */
    setRun(detail: TestRunDetail) {
      this.byId[detail.id] = detail
    },
    /** forget a run's detail (hide/unhide refetches write fresh; a
     * purge leaves nothing worth remembering) */
    dropRun(id: string) {
      delete this.byId[id]
    },
  },
})
