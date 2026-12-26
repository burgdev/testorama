/**
 * pageNames (openspec add-page-titles R4): the names only a view has (the
 * selected test, the test case, the defect, the open section of Settings
 * and Preferences), for the browser title.
 *
 * KEYED BY ID, the runContext law: a view writes `id -> name` when its
 * fetch lands, under the id of what it LOADED, and the title asks for the
 * id in the address. So an old name never appears under a new address, an
 * embedded mount writes a name the title does not ask for, and nothing is
 * cleared on unmount.
 */
import { defineStore } from 'pinia'

export const usePageNamesStore = defineStore('pageNames', {
  state: () => ({ byId: {} as Record<string, string> }),
  actions: {
    /** an empty name forgets the id: the title falls back */
    set(id: string, name: string | undefined) {
      if (name) this.byId[id] = name
      else delete this.byId[id]
    },
  },
})
