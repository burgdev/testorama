/**
 * useUserPref (add-settings-redesign R1): a THIN compatibility re-export
 * over the prefs store (stores/prefs.ts). The new read/write surface is
 * `usePref(key)`; this wrapper exists for the importers that have not
 * swapped yet (TestRunsView's `testruns_view` rides the first slice
 * after add-web-scale commits) and dies when the last importer moves.
 *
 * Semantics preserved: optimistic value (applied at once), quiet
 * failures (the store's offline/pending machinery owns them now), the
 * server truth landing when hydration completes.
 */
import { computed, type ComputedRef } from 'vue'
import { usePrefsStore } from '@/stores/prefs'
import { prefDef } from '@/lib/prefs/registry'

export function useUserPref<T>(key: string, fallback: T): {
  value: ComputedRef<T>
  set: (v: T) => void
} {
  const store = usePrefsStore()
  store.ensureStarted()
  const def = prefDef(key)
  const value = computed<T>(() => {
    const raw = store.get(key)
    // registered keys validate; legacy unregistered callers keep their
    // own fallback for junk (validate === default when declared)
    return def ? (raw as T) : ((raw === undefined ? fallback : raw) as T)
  })
  return {
    value,
    set: (v: T) => store.set(key, v),
  }
}
