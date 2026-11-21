/**
 * The autolink resolver client (openspec fix-case-view task 3b): one
 * batched, project-scoped GET resolves RUN|DFC|SUG|CASE tokens to their
 * full entity ids (the suffix-expression index answers server-side);
 * a module-level cache dedupes tokens across every comment on a page —
 * resolution is idempotent, so one token fetches once per session.
 *
 * Wire: GET /api/v1/projects/{p}/resolve?refs=RUN-AAA,DFC-BBB
 *   → { data: { refs: { "RUN-AAA": { id, count } | { id: "", count: 2 } … } } }
 * id === "" with count > 1 marks an AMBIGUOUS token (two entities share
 * the suffix; the chip renders ambiguous, never a wrong link); a missing
 * key (or count 0) marks unresolved — the token stays a plain chip.
 */
import { api } from '@/api/client'
import type { RefKind } from '@/lib/markdown/renderer'

export interface RefResolution {
  /** the full entity id; "" when ambiguous or unresolved */
  id: string
  /** entities sharing the suffix (0 unresolved, 1 unique, 2+ ambiguous) */
  count: number
}

export type RefResolutions = Record<string, RefResolution>

const TOKEN_TO_KIND: Record<string, RefKind> = {
  RUN: 'run',
  DFC: 'defect',
  SUG: 'suggestion',
  CASE: 'case',
}

/** the kind a token's prefix names (null = not in the autolink set). */
export function refKindOf(token: string): RefKind | null {
  const m = /^(RUN|DFC|SUG|CASE)-/.exec(token.toUpperCase())
  if (!m) return null
  return TOKEN_TO_KIND[m[1]] ?? null
}

/** the per-project cache: token → resolution (session lifetime). A
 *  failed batch answers nothing (tokens render unresolved), never a
 *  cached error — the next comment retries. */
const cache = new Map<string, RefResolution>()
const inflight = new Map<string, Promise<void>>()
let knownProject = ''

function clearIfProjectChanged(project: string) {
  if (knownProject && knownProject !== project) {
    cache.clear()
    inflight.clear()
  }
  knownProject = project
}

/** resolve a batch of tokens for one project; returns whatever the
 *  cache holds afterwards (a token may resolve when its batch mate
 *  carried it earlier). */
export async function resolveRefs(
  project: string,
  tokens: string[],
): Promise<RefResolutions> {
  clearIfProjectChanged(project)
  const wanted = [...new Set(tokens)].filter((t) => refKindOf(t) !== null)
  const pending = wanted.filter((t) => !cache.has(t))
  const toFetch = pending.filter((t) => !inflight.has(t))
  if (toFetch.length) {
    const batch = (async () => {
      try {
        const env = await api<{ data: { refs: Record<string, RefResolution> } }>(
          `/api/v1/projects/${encodeURIComponent(project)}/resolve`,
          { params: { refs: toFetch.slice(0, 50).join(',') } },
        )
        for (const [token, res] of Object.entries(env.data?.refs ?? {})) {
          cache.set(token, res)
        }
      } catch {
        /* unresolved tokens stay plain chips; the next render retries */
      } finally {
        for (const t of toFetch) inflight.delete(t)
      }
    })()
    for (const t of toFetch) inflight.set(t, batch)
    await batch
  }
  // tokens another comment's batch is already carrying: settle with it
  const waiting = pending
    .map((t) => inflight.get(t))
    .filter((p): p is Promise<void> => !!p)
  if (waiting.length) await Promise.allSettled(waiting)
  const out: RefResolutions = {}
  for (const t of wanted) {
    const hit = cache.get(t)
    if (hit) out[t] = hit
  }
  return out
}

/** test seam: reset the module cache between specs. */
export function resetRefCacheForTests() {
  cache.clear()
  inflight.clear()
  knownProject = ''
}
