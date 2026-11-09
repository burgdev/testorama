/**
 * Milestone source rules view-model (openspec add-analytics-foundations
 * §4 item 2): the pure derivations the settings editor shares — the
 * walk-order law, rule summaries, client-side validation mirroring
 * model.ValidateMilestoneSourceRule, the name-template preview ({g0} =
 * whole match, {g1..} = groups), and the auto-create vocabulary. PURE
 * by law: no fetches, no stores; the specs import these directly.
 *
 * Wire contract (mirrors internal/query/milestones.go's source-plane
 * methods; the HTTP routes are the server lane's to mount — the card
 * degrades honestly on 404, the milestones wave-1 precedent):
 *
 *   GET    /api/v1/projects/{p}/milestones/sources      effective list
 *   POST   /api/v1/projects/{p}/milestones/sources      add project rule
 *   PATCH  /api/v1/projects/{p}/milestones/sources/{id} update own rule
 *   DELETE /api/v1/projects/{p}/milestones/sources/{id} delete own rule
 *   POST   /api/v1/projects/{p}/milestones/sources/{id}/hide|unhide
 *   GET/POST /api/v1/config/milestone-sources (+PATCH/DELETE /{id})
 *
 * The auto-create setting rides the LIVE project-settings KV (routed
 * today; the same table GetMilestoneAutoCreate reads):
 *
 *   GET /api/v1/projects/{p}/settings          → key "milestones.auto_create"
 *   PUT /api/v1/projects/{p}/settings          {values: {"milestones.auto_create": v}}
 */
// the group-name extractor shared with the typed-dimension registry
import { groupsOf } from '@/components/milestones/milestones'

export { groupsOf }

// ── the wire row ─────────────────────────────────────────────────────────────

export interface MilestoneSourceRow {
  id: string
  name: string
  propertyKey: string
  keyPattern: string
  nameTemplate: string
  kind: string
  enabled: boolean
  position: number
  origin: 'global' | 'project'
  hidden?: boolean
  updatedAt: number
  updatedBy: string
}

export const MILESTONE_SOURCE_KINDS = ['milestone', 'iteration'] as const

/** the bounds model.go enforces (mirrored for the live preview; the
 *  server stays truth) */
export const RULE_BOUNDS = {
  name: 128,
  propertyKey: 128,
  keyPattern: 512,
  nameTemplate: 256,
} as const

// ── the walk-order law ───────────────────────────────────────────────────────

/** the EFFECTIVE walk order: global plane first, then the project's own
 *  adds, each by (position, name, id) — the order the derivation engine
 *  walks; the first rule that matches wins. */
export function effectiveRuleOrder(rows: MilestoneSourceRow[]): MilestoneSourceRow[] {
  const rank = (r: MilestoneSourceRow) => (r.origin === 'global' ? 0 : 1)
  return [...rows].sort(
    (a, b) => rank(a) - rank(b) || a.position - b.position || a.name.localeCompare(b.name) || a.id.localeCompare(b.id),
  )
}

// ── validation (mirrors model.ValidateMilestoneSourceRule) ──────────────────

/** a RUN property key only: labels are result-level and multi-valued,
 *  so the label.* / label: addressing shapes are refused (the
 *  adversarial label-as-source refusal) */
export function validPropertyKey(key: string): boolean {
  const k = key.trim()
  if (!k || k.length > RULE_BOUNDS.propertyKey) return false
  const lower = k.toLowerCase()
  if (lower.startsWith('label.') || lower.startsWith('label:')) return false
  for (const c of k) {
    if (!(c === '-' || c === '_' || c === '.' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'))) {
      return false
    }
  }
  return true
}

export interface RuleInput {
  name: string
  propertyKey: string
  keyPattern: string
  nameTemplate: string
  kind: string
}

/** the server's regex grammar is Go RE2, whose named groups read
 *  `(?P<name>…)`; JavaScript's RegExp only accepts `(?<name>…)`. The
 *  client-side preview translates the P form before compiling so an
 *  RE2-legal pattern previews instead of reading as a compile error
 *  (the SERVER stays truth on both syntaxes). */
function previewRegExp(pattern: string): RegExp {
  const { body, flags } = stripLeadingFlags(pattern)
  return new RegExp(body.replace(/\(\?P<([A-Za-z_][A-Za-z0-9_]*)>/g, '(?<$1>'), flags)
}

// ── the RE2/JavaScript divergence scanner (review fix 4) ────────────────────

export interface PatternScan {
  /** '' = none: a construct the server's engine (Go RE2) REFUSES even
   *  though JavaScript accepts it (lookaround, backreferences, some
   *  escapes). Saving would fail on the server, so the client refuses
   *  it up front instead of previewing a lie. */
  refused: string
  /** '' = none: a construct Go accepts but the browser previews with a
   *  DIFFERENT meaning (`\pL`, `[[:alpha:]]`, `\z`, mid-pattern flags,
   *  `(?U)`, digit-leading group names, ...) or rejects outright. The
   *  preview degrades to 'unavailable; the server checks on save'
   *  rather than blocking a rule the server would accept. */
  divergent: string
}

/** RE2's LEADING inline flags `(?i)` / `(?ims)` have no JS spelling in
 *  the pattern body: lift them onto RegExp flags so an RE2-legal
 *  case-insensitive pattern previews (and saves) instead of reading as
 *  a compile error. (`U` has no JS twin: the scanner marks it
 *  divergent, honestly.) */
function stripLeadingFlags(pattern: string): { body: string; flags: string } {
  let flags = ''
  for (;;) {
    const lead = /^\(\?([ims]+)\)/.exec(pattern)
    if (!lead?.[1]) return { body: pattern, flags }
    flags = [...new Set(flags + lead[1])].join('')
    pattern = pattern.slice(lead[0].length)
  }
}

/** count capturing groups (positional + named): decides whether the
 *  browser reads `\NN` as a backreference (divergent) or octal (same
 *  as Go, fine). Non-capturing `(?:` groups do not count. */
function countCaptureGroups(p: string): number {
  let n = 0
  let inClass = false
  for (let i = 0; i < p.length; i++) {
    const c = p[i]!
    if (c === '\\') {
      i++
      continue
    }
    if (inClass) {
      if (c === ']') inClass = false
      continue
    }
    if (c === '[') inClass = true
    else if (c === '(') {
      if (p[i + 1] !== '?') n++
      else if ((p.startsWith('?P<', i + 1) || p.startsWith('?<', i + 1)) && !p.startsWith('?<=', i) && !p.startsWith('?<!', i)) n++
    }
  }
  return n
}

/** scan one pattern for the constructs where the browser and the
 *  server's RE2 disagree (see PatternScan). Leading `(?ims)` flags are
 *  lifted by the preview and therefore fine; anything else is
 *  construct-by-construct (Go's own rulings probed: `\1` is refused
 *  while `\12` is octal; lookaround always refused; `\pL`, `[[:…]]`,
 *  `\A`/`\z`, `(?U)`, digit-leading names always accepted). */
export function scanPattern(pattern: string): PatternScan {
  const out: PatternScan = { refused: '', divergent: '' }
  const { body } = stripLeadingFlags(pattern)
  const groups = countCaptureGroups(body)
  let inClass = false
  for (let i = 0; i < body.length; i++) {
    const c = body[i]!
    if (c === '\\') {
      const n = body[i + 1]
      if (n === undefined) break
      if (n === 'p' || n === 'P') out.divergent ||= 'Unicode classes (\\p…)'
      else if (n === 'z' || n === 'A') out.divergent ||= 'the text anchors \\A and \\z'
      else if (n === 'Q') out.divergent ||= 'literal quotes (\\Q…\\E)'
      else if (n === 'x' && body[i + 2] === '{') out.divergent ||= 'hex escapes (\\x{…})'
      else if (n >= '1' && n <= '9') {
        const twoDigits = /[0-9]/.test(body[i + 2] ?? '')
        if (!twoDigits) out.refused ||= 'backreferences (\\1…)'
        // \NN: octal in Go; a backreference in the browser when that
        // many groups exist, which would preview a different match
        else if (Number(body.slice(i + 1, i + 3)) <= groups) out.divergent ||= `the escape \\${body.slice(i + 1, i + 3)} (octal on the server, a backreference here)`
      } else if ('CeXGRKc'.includes(n)) out.refused ||= `the escape \\${n}`
      i++
      continue
    }
    if (c === '[') {
      if (!inClass) {
        inClass = true
        if (body[i + 1] === '^') i++
        if (body[i + 1] === ']') i++ // a leading ] is literal in both
      } else if (body[i + 1] === ':') out.divergent ||= 'POSIX classes ([[:alpha:]])'
      else out.divergent ||= 'nested character classes'
      continue
    }
    if (c === ']') {
      inClass = false
      continue
    }
    if (c === '&' && inClass && body[i + 1] === '&') {
      out.divergent ||= 'class intersection (&&)'
      i++
      continue
    }
    if (c === '(' && body[i + 1] === '?') {
      const rest = body.slice(i + 2)
      if (rest.startsWith('=') || rest.startsWith('!') || rest.startsWith('<=') || rest.startsWith('<!'))
        out.refused ||= 'lookaround ((?=…, (?<=…)'
      else if (rest.startsWith('#')) out.refused ||= 'comment groups ((?#…)'
      else if (rest.startsWith('P')) {
        if (rest[1] === '<') {
          const close = rest.indexOf('>')
          if (close > 2 && /^[0-9]/.test(rest.slice(2, close))) out.divergent ||= 'group names starting with a digit'
        } else out.refused ||= 'the (?P form (only (?P<name> groups are supported)'
      } else if (rest.startsWith('<')) {
        const close = rest.indexOf('>')
        if (close > 1 && /^[0-9]/.test(rest.slice(1, close))) out.divergent ||= 'group names starting with a digit'
      } else {
        // inline flags after the leading block: i/m/s/U and '-' runs
        // ending in ':' or ')' — Go honors them, the browser ignores
        // or rejects them
        let j = 0
        while ('imsU-'.includes(rest[j] ?? '')) j++
        if (j > 0 && (rest[j] === ':' || rest[j] === ')')) out.divergent ||= 'inline flags after the pattern start'
      }
    }
  }
  return out
}

/** does a ruleInputError string concern the pattern's compilation (the
 *  only error that makes the live preview line moot; a missing name or
 *  a bad template must never hide the no-match read)? */
export function isPatternCompileError(err: string): boolean {
  return err.startsWith('The pattern does not compile')
}

/** client-side validation, first error wins ('' = clean). The preview
 *  quality gate; the server's own guards stay truth. */
export function ruleInputError(in_: RuleInput): string {
  const name = in_.name.trim()
  if (!name) return 'A rule needs a name'
  if (name.length > RULE_BOUNDS.name) return `The name is longer than ${RULE_BOUNDS.name} chars`
  const key = in_.propertyKey.trim()
  if (!validPropertyKey(key)) {
    return `"${key || '(empty)'}" is not a run property key (labels are result-level and multi-valued)`
  }
  const pattern = in_.keyPattern.trim()
  if (pattern) {
    if (pattern.length > RULE_BOUNDS.keyPattern) return `The pattern is longer than ${RULE_BOUNDS.keyPattern} chars`
    const scan = scanPattern(pattern)
    if (scan.refused) return `The pattern does not compile on the server: ${scan.refused} is not supported`
    // divergent constructs are Go-valid: the server checks them on
    // save, so the client neither blocks nor previews them
    if (!scan.divergent) {
      try {
        previewRegExp(pattern)
      } catch (err) {
        return `The pattern does not compile: ${(err as Error).message}`
      }
    }
  }
  const tpl = in_.nameTemplate.trim()
  if (tpl) {
    if (tpl.length > RULE_BOUNDS.nameTemplate) return `The name template is longer than ${RULE_BOUNDS.nameTemplate} chars`
    const tokenErr = templateTokenError(tpl)
    if (tokenErr) return `The name template: ${tokenErr}`
  }
  if (in_.kind && !(MILESTONE_SOURCE_KINDS as readonly string[]).includes(in_.kind)) {
    return `"${in_.kind}" is not one of ${MILESTONE_SOURCE_KINDS.join(' | ')}`
  }
  return ''
}

/** only {gN} tokens and literal text (ValidateGroupNameTemplate) */
export function templateTokenError(tpl: string): string {
  for (let i = 0; i < tpl.length; i++) {
    if (tpl[i] !== '{') continue
    const j = tpl.indexOf('}', i)
    if (j < 0) return `unterminated '{' at offset ${i}`
    const token = tpl.slice(i + 1, j)
    const ok = /^g\d+$/.test(token)
    if (!ok) return `token "{${token}}" is not a group var ({g0} = whole match, {g1..} = groups)`
    i = j
  }
  return ''
}

// ── the derivation preview (pure ResolveMilestoneName over one rule) ────────

/** {g0} = whole match, {g1..} = groups; an out-of-range group renders
 *  EMPTY (a typo'd group must never leak braces into a name) */
export function renderNameTemplate(tpl: string, groups: string[]): string {
  let out = ''
  for (let i = 0; i < tpl.length; i++) {
    if (tpl[i] !== '{') {
      out += tpl[i]
      continue
    }
    const j = tpl.indexOf('}', i)
    if (j < 0) break
    const m = /^g(\d+)$/.exec(tpl.slice(i + 1, j))
    if (m) {
      const n = Number(m[1])
      out += groups[n] ?? ''
    }
    i = j
  }
  return out
}

export interface DerivePreview {
  /** '' = the value does not match the rule */
  name: string
  /** why the preview is empty, when it is; 'unavailable' = the pattern
   *  uses a construct whose browser preview would lie (the server
   *  checks it on save), 'invalid-name' = the derived name fails the
   *  server's milestone-name guard, so the rule does not match */
  reason: '' | 'no-match' | 'empty-name' | 'invalid-name' | 'unavailable'
}

/** the name shape the server accepts (mirrors model.ValidMilestoneName:
 *  non-empty after trim, at most 256 BYTES, no control characters). The
 *  derivation engine skips a rule whose derived name fails this guard,
 *  so the preview mirrors it instead of promising a name the server
 *  would drop. */
export const MILESTONE_NAME_MAX_BYTES = 256

export function validMilestoneName(name: string): boolean {
  const n = name.trim()
  if (!n || new TextEncoder().encode(n).length > MILESTONE_NAME_MAX_BYTES) return false
  for (const ch of n) {
    const cp = ch.codePointAt(0) ?? 0
    if (cp < 0x20 || cp === 0x7f) return false
  }
  return true
}

/** one rule against one property value, exactly the engine's semantics:
 *  no pattern = whole value; group 1 when the pattern has groups, else
 *  the whole match; the template overrides; an invalid derived name
 *  does not match.
 *
 *  ReDoS note (why the live compile is safe here): this is a
 *  client-side PREVIEW of an operator-typed pattern over an
 *  operator-typed sample, both length-bounded before the compile
 *  (RULE_BOUNDS.keyPattern / PREVIEW_VALUE_MAX); the server's own
 *  storage guard (ReDoS-bounded patterns, §1) is the real enforcement. */
const PREVIEW_VALUE_MAX = 256

export function derivePreview(rule: Pick<RuleInput, 'keyPattern' | 'nameTemplate'>, value: string): DerivePreview {
  const v = value.trim()
  if (!v) return { name: '', reason: 'no-match' }
  const pattern = rule.keyPattern.trim()
  if (pattern.length > RULE_BOUNDS.keyPattern || v.length > PREVIEW_VALUE_MAX) return { name: '', reason: 'no-match' }
  let groups: string[]
  if (!pattern) {
    groups = [v]
  } else {
    const scan = scanPattern(pattern)
    if (scan.refused || scan.divergent) return { name: '', reason: 'unavailable' }
    let m: RegExpExecArray | null
    try {
      m = previewRegExp(pattern).exec(v)
    } catch {
      return { name: '', reason: 'no-match' }
    }
    if (!m) return { name: '', reason: 'no-match' }
    // Go's FindStringSubmatch gives "" for a group that did not
    // participate; JS gives undefined. Mirror Go: a non-participating
    // group 1 yields an EMPTY name (the rule does not match), it must
    // never fall back to the whole match.
    groups = Array.from(m, (g) => g ?? '')
  }
  let name = groups.length > 1 ? (groups[1] ?? '') : (groups[0] ?? '')
  const tpl = rule.nameTemplate.trim()
  if (tpl) name = renderNameTemplate(tpl, groups)
  name = name.trim()
  if (!name) return { name: '', reason: 'empty-name' }
  if (!validMilestoneName(name)) return { name: '', reason: 'invalid-name' }
  return { name, reason: '' }
}

// ── one-line rule summaries ──────────────────────────────────────────────────

/** what a row derives, in words: "property milestone · whole value" /
 *  "property version · pattern v(.+) · name from group 1 · template {g1}" */
export function ruleSummary(r: Pick<MilestoneSourceRow, 'propertyKey' | 'keyPattern' | 'nameTemplate'>): string {
  const pattern = (r.keyPattern ?? '').trim()
  const tpl = (r.nameTemplate ?? '').trim()
  const parts = [`property ${r.propertyKey || 'milestone'}`]
  if (pattern) parts.push(`pattern ${pattern}`)
  if (tpl) parts.push(`name ${tpl}`)
  else if (pattern && groupsOf(pattern).length) parts.push('name from group 1')
  else if (!pattern) parts.push('whole value')
  return parts.join(' · ')
}

// ── the auto-create setting ──────────────────────────────────────────────────

/** the project-settings KV key (model.MilestoneAutoCreateSetting) */
export const AUTO_CREATE_KEY = 'milestones.auto_create'

export type AutoCreateValue = 'auto' | 'tracker_only' | 'off'

/** the absent-row default (model.DefaultMilestoneAutoCreate) */
export const AUTO_CREATE_DEFAULT: AutoCreateValue = 'auto'

export interface AutoCreateOption {
  value: AutoCreateValue
  label: string
  /** the consequence stated BEFORE the choice (the DefectsView law) */
  hint: string
}

export const AUTO_CREATE_OPTIONS: AutoCreateOption[] = [
  {
    value: 'auto',
    label: 'Auto-create on first sight',
    hint: 'A derived name no milestone has yet creates an open milestone (origin ingest), capped at 100 open auto-created per project; merging keeps old names resolving.',
  },
  {
    value: 'tracker_only',
    label: 'Tracker only',
    hint: 'Only milestones synced from a tracker exist; source rules assign testruns but never create milestones.',
  },
  {
    value: 'off',
    label: 'Off',
    hint: 'Source rules only assign to milestones that already exist; an unseen name leaves the testrun unassigned.',
  },
]

/** an unknown stored value degrades to the default (the server's own
 *  GetMilestoneAutoCreate law). The param is the DECODED KV value —
 *  this function IS the boundary that turns it into the enum. */
export function normalizeAutoCreate(v: string | null | undefined): AutoCreateValue {
  return v === 'tracker_only' || v === 'off' || v === 'auto' ? v : AUTO_CREATE_DEFAULT
}

export function autoCreateOption(v: AutoCreateValue): AutoCreateOption {
  // the list is a static const whose [0] IS the default; the belt-and-
  // braces fallback keeps the type honest without a non-null assert
  const fallback: AutoCreateOption = AUTO_CREATE_OPTIONS[0] ?? {
    value: AUTO_CREATE_DEFAULT,
    label: 'Auto-create on first sight',
    hint: '',
  }
  return AUTO_CREATE_OPTIONS.find((o) => o.value === v) ?? fallback
}
