/** Projects: list + current (route-driven). */
import { defineStore } from 'pinia'
import { api } from '@/api/client'
import { loadFailureCopy, type FailureCopy } from '@/lib/errorText'
import type { ProjectItem, ListEnvelope } from '@/api/types'

/** the projects list's error state's `what` (the ONE error-copy helper
 *  composes the rest by failure kind: fix-alpha3-key-and-error-contract) */
const UNAVAILABLE = 'Projects unavailable'

export const useProjectsStore = defineStore('projects', {
  state: () => ({
    items: [] as ProjectItem[],
    loaded: false,
    loading: false,
    /** the thrown value of the last failed load (null = none): the error
     *  state's copy is derived from it BY FAILURE KIND (`errorCopy`), never
     *  from a message flattened here */
    error: null as unknown,
  }),
  getters: {
    /** the error state's copy, by failure kind; null while nothing failed */
    errorCopy(state): FailureCopy | null {
      return state.error === null || state.error === '' ? null : loadFailureCopy(state.error, UNAVAILABLE)
    },
  },
  actions: {
    async load(force = false) {
      if (this.loaded && !force) return
      this.loading = true
      this.error = null
      try {
        const env = await api<ListEnvelope<ProjectItem>>('/api/v1/projects')
        this.items = env.data
        this.loaded = true
      } catch (err) {
        this.error = err
      } finally {
        this.loading = false
      }
    },
  },
})
