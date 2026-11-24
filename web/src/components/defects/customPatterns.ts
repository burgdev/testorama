/**
 * The custom-patterns client half (openspec add-custom-patterns, the
 * UI tasks): the wire types of the tier-0 authoring surface
 * (/projects/{id}/custom-patterns CRUD + preview + the optional
 * backfill) and of the manual secondary defect links
 * (/results/{id}/defects), plus the one vocabulary of copy the two
 * editor surfaces share — the 2×2 (ref × auto_merge, the owner's ask
 * verbatim: "User can decide for auto merge, then the signature ref is
 * needed"), the breadth numbers sentence (the 10% confirm dialog's
 * payload), and the link-kind labels.
 *
 * The server stays authoritative: the client validates nothing it does
 * have to (RE2 compile honesty lives in pattern/regexTokens), it only
 * prevents the shapes the server would 400 (standalone + auto_merge,
 * standalone + supplement) and shapes the 409s it can answer
 * (pattern-breadth-confirm re-asks with the preview's numbers;
 * conflict surfaces the dedup's existing pattern id).
 */
import { api } from '@/api/client'
import { ApiError } from '@/api/client'

// --- the wire types -----------------------------------------------------------

/** one tier-0 routing rule (GET/POST/PATCH /projects/{id}/custom-patterns) */
export interface CustomPattern {
  id: string
  projectId: string
  messageRe: string
  traceRe: string
  /** the optional signature ref ('' = standalone: the pattern-born defect) */
  targetDefectId?: string
  targetTitle?: string
  targetState?: string
  priority: number
  mode: CustomPatternMode
  autoMerge: boolean
  /** mirrors targetDefectId === '' (the client's 2×2 branch) */
  standalone: boolean
  matchCount: number
  lastMatchedAt?: number
  createdBy: string
  createdAt: number
  updatedAt: number
  active: boolean
}

export type CustomPatternMode = 'replace' | 'supplement'

/** the create/edit body (nil keys keep their values on edit; the
 *  server's shape — only the fields the UI sends) */
export interface CustomPatternInput {
  messageRe?: string
  traceRe?: string
  targetDefectId?: string
  priority?: number
  mode?: CustomPatternMode
  autoMerge?: boolean
  active?: boolean
  /** answers the >10% breadth guard affirmatively */
  confirmBreadth?: boolean
  note?: string
}

/** the breadth answer (POST /custom-patterns/preview): what fraction of
 *  the project's failures the pair would claim, split by ownership */
export interface CustomPatternPreview {
  messageRe: string
  traceRe: string
  total: number
  matched: number
  /** matched results no primary owns yet (what a replace attaches) */
  unowned: number
  /** matched results another defect's primary owns (backfill-only) */
  owned: number
  percent: number
  needsConfirm: boolean
  sampleRids: string[]
  historicalMatchCount: number
  lastMatchedAt?: number
}

/** the optional backfill job's live progress (start/status/cancel) */
export interface PatternBackfillStatus {
  state: 'idle' | 'running' | 'done' | 'failed' | 'canceled'
  total: number
  scanned: number
  attached: number
  customLinks: number
  startedAt: number
  finishedAt: number
  error?: string
  trigger?: string
}

/** one result-to-defect link row (GET/POST/DELETE /results/{id}/defects) */
export interface ResultDefectLink {
  defectId: string
  title: string
  state: string
  kind: 'match' | 'manual' | 'custom'
  createdAt: number
}

// --- the verbs ------------------------------------------------------------------

export async function listCustomPatterns(project: string): Promise<CustomPattern[]> {
  const res = await api<{ data: CustomPattern[] }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns`,
  )
  return res.data ?? []
}

export async function getCustomPattern(project: string, id: string): Promise<CustomPattern> {
  const res = await api<{ data: CustomPattern }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}`,
  )
  return res.data
}

export async function createCustomPattern(
  project: string,
  input: CustomPatternInput,
): Promise<CustomPattern> {
  const res = await api<{ data: CustomPattern }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns`,
    { method: 'POST', body: input },
  )
  return res.data
}

export async function updateCustomPattern(
  project: string,
  id: string,
  input: CustomPatternInput,
): Promise<CustomPattern> {
  const res = await api<{ data: CustomPattern }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}`,
    { method: 'PATCH', body: input },
  )
  return res.data
}

export async function deleteCustomPattern(project: string, id: string): Promise<void> {
  await api(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}`,
    { method: 'DELETE' },
  )
}

/** the MANDATORY authoring preview: a named pattern previews its stored
 *  pair (or the edits), an unnamed pair validates and walks */
export async function previewCustomPattern(
  project: string,
  body: { patternId?: string; messageRe: string; traceRe: string },
): Promise<CustomPatternPreview> {
  const res = await api<{ data: CustomPatternPreview }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/preview`,
    { method: 'POST', body },
  )
  return res.data
}

export async function startPatternBackfill(
  project: string,
  id: string,
): Promise<PatternBackfillStatus> {
  const res = await api<{ data: PatternBackfillStatus }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}/backfill`,
    { method: 'POST', body: {} },
  )
  return res.data
}

export async function patternBackfillStatus(
  project: string,
  id: string,
): Promise<PatternBackfillStatus> {
  const res = await api<{ data: PatternBackfillStatus }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}/backfill`,
  )
  return res.data
}

export async function cancelPatternBackfill(
  project: string,
  id: string,
): Promise<PatternBackfillStatus> {
  const res = await api<{ data: PatternBackfillStatus }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}/backfill/cancel`,
    { method: 'POST', body: {} },
  )
  return res.data
}

export async function listResultDefects(project: string, resultId: string): Promise<ResultDefectLink[]> {
  const res = await api<{ data: ResultDefectLink[] }>(
    `/api/v1/projects/${encodeURIComponent(project)}/results/${encodeURIComponent(resultId)}/defects`,
  )
  return res.data ?? []
}

export async function attachResultDefect(
  project: string,
  resultId: string,
  defectId: string,
): Promise<ResultDefectLink> {
  const res = await api<{ data: ResultDefectLink }>(
    `/api/v1/projects/${encodeURIComponent(project)}/results/${encodeURIComponent(resultId)}/defects`,
    { method: 'POST', body: { defectId } },
  )
  return res.data
}

export async function detachResultDefect(
  project: string,
  resultId: string,
  defectId: string,
): Promise<void> {
  await api(
    `/api/v1/projects/${encodeURIComponent(project)}/results/${encodeURIComponent(resultId)}/defects/${encodeURIComponent(defectId)}`,
    { method: 'DELETE' },
  )
}

// --- the error vocabulary ---------------------------------------------------------

/** the breadth refusal's shape (409 pattern-breadth-confirm): the
 *  numbers rode the error's message; the client re-runs the preview
 *  for the full payload and re-asks */
export function isBreadthRefusal(err: unknown): err is ApiError {
  return err instanceof ApiError && err.status === 409 && err.code === 'pattern-breadth-confirm'
}

/** the dedup refusal (409 conflict): the message names the existing
 *  pattern's id */
export function isDedupRefusal(err: unknown): err is ApiError {
  return err instanceof ApiError && err.status === 409 && err.code === 'conflict'
}

// --- the copy (one vocabulary, both editors) ---------------------------------------

/**
 * THE 2×2 in product words (the proposal's table, what saving does to
 * the NEXT failure that matches):
 *   ref + auto_merge on   -> new failures that match go straight to
 *                            the target
 *   ref + supplement + on -> they keep their own defect and also
 *                            show the target as evidence beside it
 *   ref + off (either)    -> they open a suggestion on the target
 *                            for a human to confirm
 *   standalone            -> they go straight to the defect this
 *                            pattern creates
 * `target` is the reader-facing name ("DFC-2S4RW67" or "this defect").
 */
export function ruleSentence(
  standalone: boolean,
  mode: CustomPatternMode,
  autoMerge: boolean,
  target = 'this defect',
): string {
  if (standalone)
    return 'New failures that match go straight to the defect this pattern creates.'
  if (autoMerge)
    return mode === 'supplement'
      ? `New failures that match keep their own defect and also show ${target} as evidence beside it.`
      : `New failures that match go straight to ${target}.`
  return mode === 'supplement'
    ? `New failures that match keep their own defect and open a suggestion on ${target} for you to confirm.`
    : `New failures that match open a suggestion on ${target} for you to confirm; nothing attaches until you do.`
}

/** the breadth numbers in product words (the UX review's reframe):
 *  what the past looks like, what saving changes (nothing past), and
 *  what the optional backfill would do — never "would match N of M"
 *  beside "existing results are untouched" (the contradiction the
 *  review pinned). The server's counts, never the browser's estimate.
 *  THE ZERO CASE gets its own sentence (round 3: "0 past failures
 *  (0%) look like this" is a non-answer); and when a percentage sits
 *  above the 10% line WITHOUT the strong confirm, the copy names the
 *  server's minimum-sample rule (the small-world floor: below 10
 *  failures a percentage is noise, so the confirm waits). */
export function breadthNumbers(p: CustomPatternPreview): string {
  const pct = p.total > 0 ? Math.round((100 * p.matched) / p.total) : 0
  const bits: string[] = []
  if (p.matched === 0) {
    bits.push('No past failure looks like this yet: saving changes nothing that exists; new matching failures route here.')
  } else {
    bits.push(`${p.matched} past failure${p.matched === 1 ? '' : 's'} (${pct}%) look${p.matched === 1 ? 's' : ''} like this. Saving changes none of them; new matching failures route here.`)
    if (!p.needsConfirm && pct > 10) {
      bits.push(
        `Above the 10% breadth line without a confirm ask: the project carries fewer than ${MIN_SAMPLE_FAILURES} failures, too little history for a percentage to mean anything — the confirm waits for more.`,
      )
    }
    const moves: string[] = []
    if (p.unowned > 0) moves.push(`attach ${p.unowned} that ${p.unowned === 1 ? 'has' : 'have'} no defect yet`)
    if (p.owned > 0) moves.push(`move ${p.owned} that ${p.owned === 1 ? 'belongs' : 'belong'} to other defects`)
    if (moves.length) bits.push(`A backfill would ${moves.join(' and ')}.`)
  }
  return bits.join(' ')
}

/** the breadth gate's minimum-sample floor (the server's small-world
 *  rule, custom_patterns.go): the confirm asks only once the project
 *  carries at least this many failures */
export const MIN_SAMPLE_FAILURES = 10

/** the delete/clear consequence (the UX review's wording): what
 *  releasing the pattern does to the results it routed */
export function releaseSentence(matchCount: number, standalone = false): string {
  const n = Math.max(0, matchCount)
  const head = `Releases the ${n} result${n === 1 ? '' : 's'} this pattern routed; they return to normal matching.`
  if (standalone) return `${head} Its defect stays, closed to new matches.`
  return head
}

/** the link-kind labels (the evidence-chip grammar, §7's read ruling) */
export const LINK_KIND_LABELS: Record<ResultDefectLink['kind'], string> = {
  match: 'the defect',
  manual: 'added by hand',
  custom: 'also matched by a pattern',
}

/** the link-kind one-liners for titles */
export const LINK_KIND_TITLES: Record<ResultDefectLink['kind'], string> = {
  match: 'The defect automatic matching chose (at most one per failure; it moves only through a full re-triage or a pattern backfill).',
  manual: 'A second defect a human attached by hand (evidence; it survives re-triage).',
  custom: 'A custom pattern also matched this failure beside its own defect (evidence, never the primary).',
}

/** the display form of a custom-pattern id (model/ids.go's note: cpt_
 *  renders CPT-XXXXXXX under the ULID display law — the same algorithm
 *  as shortId; the kind is not one of the design system's seven
 *  citable entities, so the client formats it here) */
export function patternShortId(id: string): string {
  const m = /^cpt_(.+)$/i.exec(id)
  const body = m?.[1] ?? id
  if (!/^[\x20-\x7e]*$/.test(body) || body.length < 7) return id
  return `CPT-${body.slice(-7).toUpperCase()}`
}

/** the dedup 409's copy (the existing pattern never surfaces as a raw
 *  cpt_ ULID — the verb opens the row instead) */
export const DEDUP_MESSAGE = 'An active pattern with this exact pair already exists.'

/** the existing pattern's id out of the dedup 409's message (the id
 *  rides in parentheses); '' when the shape does not match */
export function dedupExistingId(err: unknown): string {
  if (!isDedupRefusal(err)) return ''
  const m = /\((cpt_[0-9A-Za-z]+)\)/.exec(err.message)
  return m?.[1] ?? ''
}
