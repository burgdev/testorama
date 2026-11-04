/**
 * useUserPref (items 4+5): typed access to the user-plane settings seam
 * (PUT /me/prefs values) for the UI's own preference keys — the label-badge
 * selection (`badge_labels: string[]`) and the nav collapse state
 * (`nav_collapsed: boolean`). The existing API expresses both (verified
 * live: unknown keys persist as JSON) — no server change needed.
 *
 * Load-once, cache, save-on-set; errors stay quiet (a failed pref write
 * must never break the UI — the next session re-reads the truth).
 */
import { ref } from 'vue'
import { api } from '@/api/client'

const cache = new Map<string, unknown>()
const loaded = ref(false)
let loadPromise: Promise<void> | null = null

async function ensureLoaded(): Promise<void> {
  if (loaded.value) return
  if (!loadPromise) {
    loadPromise = (async () => {
      try {
        const res = await api<{ data: { key: string; value?: unknown }[] }>('/api/v1/me/prefs')
        for (const e of res.data ?? []) cache.set(e.key, e.value)
      } catch {
        /* prefs unreadable (scope/none) — defaults apply */
      }
      loaded.value = true
    })()
  }
  await loadPromise
}

export function useUserPref<T>(key: string, fallback: T) {
  const value = ref<T>(fallback) as { value: T }

  void ensureLoaded().then(() => {
    const stored = cache.get(key)
    if (stored !== undefined) value.value = stored as T
  })

  async function set(v: T): Promise<void> {
    const prev = value.value
    value.value = v
    cache.set(key, v)
    try {
      await api('/api/v1/me/prefs', { method: 'PUT', body: { values: { [key]: v } } })
    } catch {
      // quiet: the UI keeps the optimistic value this session; the
      // server's truth re-reads next time
      void prev
    }
  }

  return { value, set }
}
