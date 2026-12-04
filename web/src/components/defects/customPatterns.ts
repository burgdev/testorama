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
import type { MeProfile } from '@/api/types'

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
  /** WHO authored the rule and WHERE it is in its life (openspec
   *  add-plugin-supplied-rules, R-R1): every row before that change reads
   *  `authored`; a plugin's proposal lands `proposed` (inactive by law),
   *  a human's accept makes it `accepted` (the human its author), the
   *  project admin's switch `auto_merged` (fenced), and `revoked` ends it
   *  (`revokedKind` says by what). Optional on the client type only for
   *  a server predating the change and for fixtures: every row before it
   *  reads `authored`, and the client reads an absent field the same way. */
  lifecycle?: CustomPatternLifecycle
  /** `plugin:<id>` on a plugin-origin row, '' on a human's (never erased) */
  proposedBy?: string
  /** the plugin's stable key for the content */
  ruleKey?: string
  /** the SHA-256 of the proposed regex pair (the identity's third leg) */
  contentHash?: string
  /** the human who accepted, or the admin whose switch allowed a merge */
  acceptedBy?: string
  acceptedAt?: number
  revokedBy?: string
  revokedAt?: number
  revokedKind?: CustomPatternRevokedKind
}

export type CustomPatternMode = 'replace' | 'supplement'

/** the row's life (R-R1): `authored | proposed | accepted | auto_merged | revoked` */
export type CustomPatternLifecycle = 'authored' | 'proposed' | 'accepted' | 'auto_merged' | 'revoked'

/** what ended a `revoked` row: the switch, a newer content of the key, a human */
export type CustomPatternRevokedKind = '' | 'optin_off' | 'superseded' | 'human'

/** one plugin's switch as the section reads it (GET .../custom-patterns/
 *  plugin-opt-ins, R-R6): the flag, who set it and when, and how many of
 *  its proposals wait and how many rules it merged. A plugin that holds
 *  plugin-origin rows and no opt-in row reads OFF (the absence is the
 *  default), with setBy '' and setAt 0. */
export interface PluginRuleOptIn {
  pluginId: string
  autoMerge: boolean
  setBy: string
  setAt: number
  waiting: number
  merged: number
}

/** the flip's answer (PUT .../plugin-opt-ins/{id}): the model's own count
 *  of what the flip did. ON carries merged, superseded and skipped; OFF
 *  carries revoked. The TRUE counts, against the count at the last read. */
export interface PluginRuleOptInFlip {
  autoMerge: boolean
  merged: number
  superseded: number
  skipped: number
  revoked: number
}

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

/** the project's patterns. A non-list answer reads as no patterns (the
 *  law of the switches' reader below: a server without the route, or a
 *  blanket mock, never turns the section's computeds into a throw) */
export async function listCustomPatterns(project: string): Promise<CustomPattern[]> {
  const res = await api<{ data: CustomPattern[] }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns`,
  )
  return Array.isArray(res.data) ? res.data : []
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

/** accept a plugin's proposal (R-R10: accept is authorship). The body is
 *  the custom pattern input with every field optional: absent fields take
 *  the proposal's own (its pair, standalone, the flag on). The server
 *  runs the create path's whole law on the final shape, so the breadth
 *  and dedup 409s ride the same error vocabulary as a create. */
export async function acceptCustomPattern(
  project: string,
  id: string,
  input: CustomPatternInput = {},
): Promise<CustomPattern> {
  const res = await api<{ data: CustomPattern }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}/accept`,
    { method: 'POST', body: input },
  )
  return res.data
}

/** revoke a plugin-origin rule (R-R10): a tombstone. A live rule runs the
 *  release pass first and its open suggestions are released (they stay
 *  open, candidate-less). The answer is the row as it reads afterwards. */
export async function revokeCustomPattern(
  project: string,
  id: string,
  note = '',
): Promise<CustomPattern> {
  const res = await api<{ data: CustomPattern }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/${encodeURIComponent(id)}/revoke`,
    { method: 'POST', body: note ? { note } : {} },
  )
  return res.data
}

/** the switches, one per plugin that holds an opt-in row or plugin-origin
 *  rules (rides defects:read: every reader who sees the proposals sees
 *  the switch). A server without the route, or a non-list answer, reads
 *  as no switch. */
export async function listPluginRuleOptIns(project: string): Promise<PluginRuleOptIn[]> {
  const res = await api<{ data: PluginRuleOptIn[] }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/plugin-opt-ins`,
  )
  return Array.isArray(res.data) ? res.data : []
}

/** flip a plugin's switch (rides plugins:write at the project plane:
 *  the project admin's). The body names the way: the server refuses a
 *  body that does not say (the switch never moves by omission). */
export async function setPluginRuleOptIn(
  project: string,
  pluginId: string,
  autoMerge: boolean,
): Promise<PluginRuleOptInFlip> {
  const res = await api<{ data: PluginRuleOptInFlip }>(
    `/api/v1/projects/${encodeURIComponent(project)}/custom-patterns/plugin-opt-ins/${encodeURIComponent(pluginId)}`,
    { method: 'PUT', body: { autoMerge } },
  )
  return res.data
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

/** the lifecycle refusal (409 pattern-not-a-proposal, R-R10): the row is
 *  no longer a proposal (an accept on an authored or a revoked row, a
 *  second accept, a PATCH on a proposed or a revoked row) */
export function isNotAProposalRefusal(err: unknown): err is ApiError {
  return err instanceof ApiError && err.status === 409 && err.code === 'pattern-not-a-proposal'
}

/** the revoke's refusal (400 pattern-not-plugin-authored): an authored
 *  (human) row; delete it instead */
export function isNotPluginAuthored(err: unknown): err is ApiError {
  return err instanceof ApiError && err.status === 400 && err.code === 'pattern-not-plugin-authored'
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
        `Above the 10% breadth line without a confirm ask: the project carries fewer than ${MIN_SAMPLE_FAILURES} failures, too little history for a percentage to mean anything: the confirm waits for more.`,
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

// --- the plugin proposals and the opt-in (add-plugin-supplied-rules) -------------

/** the plugin id behind a row's `plugin:<id>` provenance ('' for a human's) */
export function pluginIdOf(proposedBy: string | undefined): string {
  return (proposedBy ?? '').replace(/^plugin:/, '')
}

/** a plugin-origin row: proposed, accepted, auto-merged or revoked by a
 *  human or the switch (provenance is never erased) */
export function isPluginOrigin(row: Pick<CustomPattern, 'proposedBy'>): boolean {
  return !!row.proposedBy
}

/** the proposals group's rows (task 6): waiting, or merged by the switch
 *  and still the plugin's */
export function isProposal(row: Pick<CustomPattern, 'lifecycle'>): boolean {
  return row.lifecycle === 'proposed' || row.lifecycle === 'auto_merged'
}

/** one plugin's proposals under one sub-row (the master's ruling on the
 *  UI review of record, round 3, P1-1: proposals are grouped by plugin, the
 *  plugin's id shown ONCE per group, the key alone on each row) */
export interface ProposalGroup {
  pluginId: string
  /** the plugin's proposals in the list's own order */
  rows: CustomPattern[]
  /** the waiting ones (`proposed`) and the merged ones (`auto_merged`), the
   *  switch block's own words */
  waiting: number
  merged: number
}

/** the proposals grouped by plugin, the plugins in the order the list
 *  first names them (the rows keep the server's order inside a group).
 *  Two plugins may share a key: the group is what tells their rows apart. */
export function groupProposals(rows: readonly CustomPattern[]): ProposalGroup[] {
  const groups = new Map<string, ProposalGroup>()
  for (const row of rows) {
    if (!isProposal(row)) continue
    const pluginId = pluginIdOf(row.proposedBy)
    let group = groups.get(pluginId)
    if (!group) {
      group = { pluginId, rows: [], waiting: 0, merged: 0 }
      groups.set(pluginId, group)
    }
    group.rows.push(row)
    if (row.lifecycle === 'auto_merged') group.merged++
    else group.waiting++
  }
  return [...groups.values()]
}

/** the provenance badge's words: the plugin id and the key */
export function provenanceWords(row: CustomPattern): string {
  const id = pluginIdOf(row.proposedBy)
  return row.ruleKey ? `plugin ${id} · ${row.ruleKey}` : `plugin ${id}`
}

/** a proposal row's whole provenance for its title: the plugin, the key
 *  and the author line in one string (the group's sub-row shows the plugin
 *  and the row's chip the key; the author, and the admin whose switch
 *  allowed a merge, ride the title) */
export function proposalTitle(row: CustomPattern): string {
  return `${provenanceWords(row)} · ${authorLine(row)}`
}

/** the author line (task 6: "plugin" or "accepted by"). A proposal and
 *  an auto-merged rule are the plugin's (a merge names the admin whose
 *  switch allowed it); an accepted rule is the accepting human's; a
 *  revoked row says what ended it. */
export function authorLine(row: CustomPattern): string {
  if (row.lifecycle === 'revoked') return revokedWords(row)
  if (row.lifecycle === 'accepted') return `accepted by ${row.acceptedBy || row.createdBy}`
  if (row.lifecycle === 'auto_merged' && row.acceptedBy)
    return `author: plugin · accepted by ${row.acceptedBy} (the switch)`
  return 'author: plugin'
}

/** what ended a revoked row, in words */
export function revokedWords(row: CustomPattern): string {
  switch (row.revokedKind) {
    case 'optin_off':
      return 'revoked by the switch'
    case 'superseded':
      return 'superseded by a newer proposal of its key'
    case 'human':
      return `revoked by ${row.revokedBy || 'a human'}`
    default:
      return 'revoked'
  }
}

/** the lifecycle fact on a proposal's row: what the rule does TODAY */
export function lifecycleFact(row: CustomPattern): string {
  switch (row.lifecycle) {
    case 'proposed':
      return 'proposed · matches nothing until accepted'
    case 'auto_merged':
      return 'auto-merged · gated: suggestions only, never attaches'
    case 'accepted':
      return 'accepted'
    case 'revoked':
      return 'revoked · matches nothing'
    default:
      return 'authored'
  }
}

/** the revoke consequence for a plugin-origin row (the confirm strip's
 *  copy): what ends, what stays, and why the content stays away */
export function revokeSentence(row: CustomPattern): string {
  if (row.lifecycle === 'auto_merged')
    return 'Revoke ends this rule at once: its open suggestions are released (they stay in the queue and no longer name its defect) and its defect stays. The plugin may propose the content again; it stays revoked.'
  return 'Revoke keeps this content away for good: the plugin may propose it again at its next start and it stays revoked. A proposal matches nothing today.'
}

/** the proposals group's note: the five guards in product words (design
 *  3; the text law is the renderer's: every plugin string renders through
 *  interpolation, never markup) */
export const PROPOSALS_NOTE =
  'A proposal matches nothing until you accept it or a project admin turns the plugin\u2019s switch on. An auto-merged rule is fenced: it routes after every human-authored rule, never takes over a defect a human linked, and only opens suggestions on its own defect. Every merge writes an audit row.'

/** the opt-in block's note: the switch's law (guard 4) and the cap (R-R8) */
export const OPT_INS_NOTE =
  'Off is the default and revokes every auto-merged rule of the plugin at once. A plugin holds at most 100 live or waiting rules per project.'

/** the cap, named once (R-R8: 100 live-or-waiting rows per plugin per project) */
export const PLUGIN_RULES_CAP = 100

/** the consequence BEFORE the flip (R-R6; REVIEW ROUND 1, A1): the count
 *  at the last read, so the reader knows what the click is about to do.
 *  The answer's true counts follow it (optInFlipWords). */
export function optInConsequence(entry: PluginRuleOptIn): string {
  if (!entry.autoMerge) {
    if (entry.waiting === 0)
      return 'No proposal waits: turning it on merges nothing now; proposals that land later merge at once.'
    return `Turning it on: ${entry.waiting} proposal${entry.waiting === 1 ? '' : 's'} waiting, about to be merged.`
  }
  if (entry.merged === 0)
    return 'On: new proposals merge at once. Turning it off revokes every auto-merged rule at once (none merged now).'
  return `On: new proposals merge at once. Turning it off revokes all ${entry.merged} auto-merged rule${entry.merged === 1 ? '' : 's'} at once.`
}

/** the flip's answer in words: the TRUE counts of what it did (R-R6:
 *  merged, superseded and skipped on the way ON; revoked on the way OFF) */
export function optInFlipWords(out: PluginRuleOptInFlip, on: boolean): string {
  if (!on) {
    if (out.revoked === 0) return 'Nothing to revoke: no rule of this plugin was auto-merged.'
    return `Revoked ${out.revoked} auto-merged rule${out.revoked === 1 ? '' : 's'}: their open suggestions stay in the queue, no longer naming their defects.`
  }
  const head = `Merged ${out.merged}, superseded ${out.superseded}, skipped ${out.skipped}.`
  if (out.skipped === 0) return head
  return `${head} A skipped proposal\u2019s pair is held by an active rule, or its defect was voided; it stays waiting.`
}

/** the disabled switch's reason, in words (never title-only) */
export const PLUGIN_SWITCH_DISABLED_REASON = 'Only a project admin can turn a plugin\u2019s switch.'

/** the 409 pattern-not-a-proposal in product words (R-R10: never the
 *  server's frame, never "server check failed") */
export const NOT_A_PROPOSAL_MESSAGE =
  'This rule is no longer a proposal: it was accepted or revoked since it opened. The list re-reads below.'

/** the flip plane (mirrors the server's plugins:write AT THE PROJECT
 *  PLANE, R-R6): among project roles only the admin's wildcard grants
 *  it; the org owner's content wildcard grants it; the content-blind org
 *  admin's named admin resources never do; the auth=none anonymous-admin
 *  inherits. The same shape as collab.ts's canTriageDefects (that file is
 *  outside this change's zone, so the predicate lives here, the client
 *  half's). The server's word is final on every click. */
export function canFlipPluginRules(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const inProject = profile.projects?.find((p) => p.project === project)
  const scopes = [...(inProject?.scopes ?? []), ...(profile.scopes ?? [])]
  return scopes.some((s) => s === 'plugins:write' || s === 'plugins:*' || s === '*' || s === '*:*')
}

/** the activity feed's labels for the six audit actions of design R-R7:
 *  one vocabulary, sentence case, product words. The raw action stays the
 *  addressable truth (a feed renders the label and titles the action). */
export const PATTERN_AUDIT_LABELS: Readonly<Record<string, string>> = {
  'plugin.rules_rejected': 'Plugin rules refused',
  'pattern.propose': 'Plugin rules proposed',
  'pattern.auto_merge': 'Rule auto-merged',
  'pattern.opt_in': 'Auto-merge switched',
  'pattern.accept': 'Proposal accepted',
  'pattern.revoke': 'Rule revoked',
}

/** an audit action's label; an action outside the vocabulary reads as itself */
export function patternAuditLabel(action: string): string {
  return PATTERN_AUDIT_LABELS[action] ?? action
}
