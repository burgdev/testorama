/**
 * Filter-editing state, shared between every TorFilter and the surfaces
 * that read it. TWO FACTS (fix-registry-key-race):
 *
 *  - `editing`: the bar is in its editing state. It LINGERS 160 ms after
 *    the focus leaves it (TorFilter's `scheduleCollapse`: the pointer gap
 *    of a browser that does not focus a button on click, and the +N
 *    overlay's collapse). Test runs pauses its live patches on it (rows
 *    never churn under a cursor that just left the bar).
 *  - `hasKeys`: the bar HAS THE KEYS, now: the focus sits in it, or one
 *    of its panels or its expand dialog is open. A panel counts as open
 *    until its close begins; through its fade it holds the keys only while
 *    the focus is still in it. It drops the moment the focus leaves. A
 *    surface's keymap yields to THIS fact alone: a reader's quick j/k/x
 *    after leaving the bar must not be dropped on the grace the first fact
 *    keeps (RegistryLane `overlayOpen`).
 *
 * History: the store began as the builder's `editing` event, moved into
 * the topbar with add-ui-nav so Test runs could read it without prop
 * drilling (add-ui-complete: rows pause while the builder has focus).
 */
import { defineStore } from 'pinia'

export const useFilterEditStore = defineStore('filterEdit', {
  state: () => ({ editing: false, hasKeys: false }),
  actions: {
    set(editing: boolean) {
      this.editing = editing
    },
    setKeys(hasKeys: boolean) {
      this.hasKeys = hasKeys
    },
  },
})
