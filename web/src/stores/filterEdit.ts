/**
 * Filter-editing focus state, shared between the topbar filter builder
 * (App.vue) and the Test runs view: while the builder's input or popover
 * has focus, the live table pauses in-place patches and debounced
 * refetches so rows never churn under the cursor (add-ui-complete rule;
 * the builder moved into the topbar with add-ui-nav, so the old
 * prop-drilled `editing` event became this store).
 */
import { defineStore } from 'pinia'

export const useFilterEditStore = defineStore('filterEdit', {
  state: () => ({ editing: false }),
  actions: {
    set(editing: boolean) {
      this.editing = editing
    },
  },
})
