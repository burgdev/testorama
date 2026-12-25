/**
 * reportCache (fix-report-overview item 6, the owner: "Are test
 * resutls properly cached? When I reaload a test detail view it
 * always takes quite long, should be almost instand the second
 * time"): the finished-run SWR cache for the report's DATA plane.
 *
 * What is cached: run detail, the results projection, the tree levels
 * and the failure census — the run-FROZEN reads a reload re-issues.
 * Live-plane reads (defects, triage, comments) never route through
 * here. NOTHING is invented about freshness: an entry exists only
 * when the SERVER said so — the finished-run cache policy stamps
 * `Cache-Control: private, max-age=…` on frozen data (runDataCaching
 * / serveSynthesized), which the onResponse tap reads. LIVE answers
 * (no-store) are NEVER stored or served: a live run's SSE true-up
 * waves must always hit the network (a dedup window would swallow
 * them), so there is no live window at all.
 *
 * SWR (stale-while-revalidate): a finished entry is served INSTANTLY
 * (memory first, then sessionStorage — the reload's whole point),
 * then revalidated in the background; a background failure leaves
 * the stale entry standing. Honest bounds: entries beyond ~1.5MB skip
 * sessionStorage (memory still works), quota failures evict the
 * oldest entries, and a property edit on a frozen run (title etc.)
 * self-heals on the next visit's revalidation — the counts/results
 * themselves are result_seq-keyed on the server side.
 */
import { api, buildUrl, type ApiOptions } from '@/api/client'

interface Entry {
  at: number
  finished: boolean
  body: unknown
}

const MEM = new Map<string, Entry>()
const PREFIX = 'tor.rc.'
/** sessionStorage per-entry cap — the multi-MB projections stay in
 *  memory only; the cap keeps the reload cache under quota */
const SESSION_BYTE_CAP = 1_500_000

function readSession(url: string): Entry | null {
  try {
    const raw = sessionStorage.getItem(PREFIX + url)
    if (!raw) return null
    const e = JSON.parse(raw) as Entry
    return e && typeof e.at === 'number' ? e : null
  } catch {
    return null
  }
}

function readEntry(url: string): Entry | null {
  return MEM.get(url) ?? readSession(url)
}

/** best-effort session write: cap the body, evict the oldest on quota */
function writeSession(url: string, e: Entry): void {
  try {
    const raw = JSON.stringify(e)
    if (raw.length > SESSION_BYTE_CAP) return
    try {
      sessionStorage.setItem(PREFIX + url, raw)
    } catch {
      // quota: drop every older report entry, then try once more
      const keys: { k: string; at: number }[] = []
      for (let i = 0; i < sessionStorage.length; i++) {
        const k = sessionStorage.key(i)
        if (!k?.startsWith(PREFIX)) continue
        keys.push({ k, at: readSession(k.slice(PREFIX.length))?.at ?? 0 })
      }
      keys.sort((a, b) => a.at - b.at)
      for (const { k } of keys.slice(0, Math.ceil(keys.length / 2) + 1)) {
        sessionStorage.removeItem(k)
      }
      try {
        sessionStorage.setItem(PREFIX + url, raw)
      } catch {
        /* still tight — memory-only is the honest fallback */
      }
    }
  } catch {
    /* storage unavailable (private mode et al.) — memory-only */
  }
}

function store(url: string, body: unknown, finished: boolean): void {
  if (!finished) return // live data is never cached (the SSE law)
  const e: Entry = { at: Date.now(), finished, body }
  MEM.set(url, e)
  writeSession(url, e)
}

/** SWR read for the report data plane — GET only (the same shape as
 *  api): path + params resolve through buildUrl, so the cache key is
 *  the EXACT request URL (every query variation caches under its own
 *  entry). `cache: 'no-store'` (add-pin-to-cli-and-ui) skips the stale
 *  serve AND reaches the network past the BROWSER's HTTP cache — a
 *  read-after-write whose write just changed a frozen run's row (the
 *  retention pin): the server's max-age stamp makes the browser's own
 *  cache serve the pre-write body for its whole window, so the honest
 *  read-back takes the no-store road. The fresh answer STORES, healing
 *  the entry for the next visit. */
export async function swrApi<T>(path: string, opts: Pick<ApiOptions, 'params' | 'signal' | 'cache'> = {}): Promise<T> {
  const url = buildUrl(path, opts.params).toString()
  const hit = readEntry(url)
  if (!opts.cache && hit && hit.finished) {
    // stale-while-revalidate: serve NOW, true up behind the paint.
    // THE SPLIT-DEPLOYMENT LAW (the retro review's fix 2): revalidate
    // with the ORIGINAL path + params — the absolute URL is the CACHE
    // KEY only. Handing api() the absolute url would re-prepend
    // apiBase() inside buildUrl ('https://api.xhttps://…') in a split
    // deployment, so every revalidation would reject and the rejection
    // is swallowed below — the stale entry would live forever.
    // The revalidation read itself is NO-STORE (add-pin-to-cli-and-ui):
    // reaching the SERVER is its whole job — under the browser's HTTP
    // cache the max-age stamp would answer it locally and the true-up
    // would be a lie for the stamp's whole window.
    let refreshed = true
    void api<unknown>(path, {
      ...opts,
      cache: 'no-store',
      onResponse: (resp) => {
        refreshed = isFinished(resp)
      },
    }).then(
      (body) => store(url, body, refreshed),
      () => {
        /* background failure: the stale entry stands */
      },
    )
    return hit.body as T
  }

  let finished = false
  const body = await api<T>(path, {
    ...opts,
    onResponse: (resp) => {
      finished = isFinished(resp)
    },
  })
  store(url, body, finished)
  return body
}

function isFinished(resp: Response): boolean {
  // the server stamps max-age ONLY on frozen-run data (runDataCaching
  // / the detail override); live answers stay no-store
  const cc = resp.headers.get('cache-control') ?? ''
  return cc.includes('max-age')
}

/** test seam: wipe the cache between assertions */
export function __resetReportCache(): void {
  MEM.clear()
  try {
    for (let i = sessionStorage.length - 1; i >= 0; i--) {
      const k = sessionStorage.key(i)
      if (k?.startsWith(PREFIX)) sessionStorage.removeItem(k)
    }
  } catch {
    /* storage unavailable */
  }
}

// THE SESSION LIFETIME LAW (the retro review's fix 3): the frozen
// projections are PRINCIPAL-scoped server-side (the etag folds the
// visibility boundary), so the client cache must never outlive the
// auth session — a logout/login swap in the same tab would otherwise
// serve the previous user's projections. Every tor:keychange (login,
// logout, an API-key swap in Settings) wipes both tiers.
if (typeof window !== 'undefined') {
  window.addEventListener('tor:keychange', () => __resetReportCache())
}
