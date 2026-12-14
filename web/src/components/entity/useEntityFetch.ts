/**
 * THE entity fetch behind every card (add-design-system S3, DESIGN.md
 * §3.5): `(kind, id, project) → { data, loading, error }` —
 * seq-guarded (a slow stale answer never lands over a fresh one) and
 * LRU-cached (50 entries for 60s), so a hover sweep down a list of ids
 * never refetches what the last sweep just loaded.
 *
 * THE ENDPOINT MAP (one fetcher per kind; the wire shapes are the
 * API's own):
 *   defect     GET /projects/{p}/defects/{id}          → data.defect
 *   run        GET /projects/{p}/testruns/{id}         → data
 *   case       GET /projects/{p}/testcases?filter=id==… (the list
 *              addressed by id, limit 1, show=hidden — the same call
 *              CaseDetailView uses; there is no single-case GET)
 *   suggestion GET /projects/{p}/triage/queue/{id}     → data
 *   link       NONE (S3 ruling, recorded in EntityCard.md): links are
 *              listed per OWNER (defect/case extlinks); no endpoint
 *              answers (kind=link, id, project). The fetcher rejects,
 *              the frame renders its failed state, and no zone ever
 *              opens a link card (§3.7 gives link ids `copy`) — when
 *              the wire grows a single-link GET, the registry line and
 *              this entry land together.
 *
 * The card contract (§3.5): a card RECEIVES `{ id, project, data }` —
 * when the caller already holds the entity (tests, a fixture), the
 * `provided` getter short-circuits the fetch entirely.
 */
import { ref, toValue, watchEffect, type Ref } from 'vue'
import { api } from '@/api/client'
import type { CaseItem, Defect, TestRunItem, TriageSuggestion } from '@/api/types'
import type { DefectLinkView } from '@/components/defects/links'

/** the kinds that HAVE a card (§3.5): the registry type is the allowed
 *  set — `result` and `caseRevision` reject `action="card"` and fall
 *  back to copy (runtime mirror: registry.component returns null) */
export type EntityCardKind = 'defect' | 'run' | 'case' | 'suggestion' | 'link'

/** the wire entity each card renders */
export interface EntityDataMap {
  defect: Defect
  run: TestRunItem
  case: CaseItem
  suggestion: TriageSuggestion
  link: DefectLinkView
}

export type EntityData<K extends EntityCardKind> = EntityDataMap[K]

/** one fetcher per kind: unwraps the wire envelope to THE entity */
const FETCHERS: { [K in EntityCardKind]: (project: string, id: string) => Promise<EntityDataMap[K]> } = {
  defect: async (project, id) => {
    const env = await api<{ data: { defect: Defect } }>(
      `/api/v1/projects/${encodeURIComponent(project)}/defects/${encodeURIComponent(id)}`,
    )
    return env.data.defect
  },
  run: async (project, id) => {
    // show=hidden matches the case fetcher and the detail endpoint's
    // own maintainer gate (the review's should-fix 9 ruling, recorded
    // in EntityCard.md): the server role-checks the flag, a reader
    // sees exactly what they always saw, a maintainer peeking at a
    // hidden run gets the card instead of the failed state
    const env = await api<{ data: TestRunItem }>(
      `/api/v1/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(id)}`,
      { params: { show: 'hidden' } },
    )
    return env.data
  },
  case: async (project, id) => {
    // the list addressed by id — one row however old the case is
    // (CaseDetailView's own pattern); show=hidden lets a maintainer
    // peek a hidden case, the server role-gates the flag
    const env = await api<{ data: CaseItem[] }>(
      `/api/v1/projects/${encodeURIComponent(project)}/testcases`,
      { params: { filter: `id==${id}`, limit: 1, show: 'hidden' } },
    )
    const row = env.data[0]
    if (!row) throw new Error('case not found')
    return row
  },
  suggestion: async (project, id) => {
    const env = await api<{ data: TriageSuggestion }>(
      `/api/v1/projects/${encodeURIComponent(project)}/triage/queue/${encodeURIComponent(id)}`,
    )
    return env.data
  },
  link: async () => {
    // the honest answer, not a fake 404: the wire has no single-link
    // GET (see the header ruling); unreachable in the wild because
    // link ids take action="copy" (§3.7)
    throw new Error('no single-link endpoint: links are listed per owner')
  },
}

// ── the LRU (module scope: shared by every card instance) ────────────

interface CacheEntry {
  at: number
  promise: Promise<unknown>
}

/** 50 entries / 60s (§3.5): a hover sweep down a 50-id list refetches
 *  nothing on the way back */
const CACHE_MAX = 50
const CACHE_TTL_MS = 60_000

const cache = new Map<string, CacheEntry>()

function cachedFetch(kind: EntityCardKind, project: string, id: string): Promise<unknown> {
  const key = `${project}|${kind}|${id}`
  const hit = cache.get(key)
  if (hit && Date.now() - hit.at < CACHE_TTL_MS) {
    // refresh recency (Map keeps insertion order = LRU order)
    cache.delete(key)
    cache.set(key, hit)
    return hit.promise
  }
  const promise = FETCHERS[kind](project, id)
  // a rejected answer never caches: a transient network error must not
  // pin the failed state for the whole TTL — the entry leaves the cache
  // so the next open retries
  void promise.catch(() => {
    if (cache.get(key)?.promise === promise) cache.delete(key)
  })
  cache.set(key, { at: Date.now(), promise })
  while (cache.size > CACHE_MAX) cache.delete(cache.keys().next().value as string)
  return promise
}

/** test seam: reset the module cache between specs. */
export function resetEntityFetchCacheForTests(): void {
  cache.clear()
}

export interface EntityFetchState<K extends EntityCardKind> {
  data: Ref<EntityDataMap[K] | null>
  loading: Ref<boolean>
  error: Ref<boolean>
}

/**
 * The fetch half of every card. Reactive to id/project/provided: a
 * change refetches (seq-guarded — only the LATEST request may land).
 * `provided` is data already in hand (the card contract's `data`
 * prop): while present, NO fetch runs — the fixture/test path.
 */
export function useEntityFetch<K extends EntityCardKind>(
  kind: K,
  id: () => string,
  project: () => string,
  provided?: () => EntityDataMap[K] | null | undefined,
): EntityFetchState<K> {
  const data = ref<EntityDataMap[K] | null>(null) as Ref<EntityDataMap[K] | null>
  const loading = ref(false)
  const error = ref(false)
  let seq = 0

  watchEffect(() => {
    const idVal = toValue(id)
    const projectVal = toValue(project)
    const providedVal = provided ? toValue(provided) : null
    if (providedVal) {
      seq++ // invalidate any in-flight fetch
      data.value = providedVal
      loading.value = false
      error.value = false
      return
    }
    if (!idVal || !projectVal) {
      // an id/project going EMPTY mid-flight must not let the stale
      // fetch land (the review's should-fix 8): bump the seq past it
      // and settle the state honestly
      seq++
      data.value = null
      loading.value = false
      error.value = false
      return
    }
    const mySeq = ++seq
    loading.value = true
    error.value = false
    data.value = null
    cachedFetch(kind, projectVal, idVal)
      .then((row) => {
        if (mySeq !== seq) return
        data.value = row as EntityDataMap[K]
        loading.value = false
      })
      .catch(() => {
        if (mySeq !== seq) return
        data.value = null
        error.value = true
        loading.value = false
      })
  })

  return { data, loading, error }
}
