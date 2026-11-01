/** Projects: list + current (route-driven). */
import { defineStore } from 'pinia'
import { api } from '@/api/client'
import type { ProjectItem, ListEnvelope } from '@/api/types'

export const useProjectsStore = defineStore('projects', {
  state: () => ({
    items: [] as ProjectItem[],
    loaded: false,
    loading: false,
    error: '' as string,
  }),
  actions: {
    async load(force = false) {
      if (this.loaded && !force) return
      this.loading = true
      this.error = ''
      try {
        const env = await api<ListEnvelope<ProjectItem>>('/api/v1/projects')
        this.items = env.data
        this.loaded = true
      } catch (err) {
        this.error = (err as Error).message
      } finally {
        this.loading = false
      }
    },
  },
})
