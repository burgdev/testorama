/** Formatting helpers: times, durations, counts. UI base 14, table 13. */
import { pluralize } from '@/lib/plural'

export function relTime(ms: number | undefined, now = Date.now()): string {
  if (!ms) return ''
  const diff = Math.max(0, now - ms)
  const s = Math.floor(diff / 1000)
  if (s < 10) return 'just now'
  if (s < 60) return `${s}s ago`
  const m = Math.floor(s / 60)
  if (m < 60) return `${m}m ago`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h}h ago`
  const d = Math.floor(h / 24)
  if (d < 30) return `${d}d ago`
  const mo = Math.floor(d / 30)
  if (mo < 12) return `${mo}mo ago`
  return `${Math.floor(mo / 12)}y ago`
}

/** A COMING MOMENT READS FORWARD (openspec fix-settings-small-defects,
 *  R9): "in" and the largest whole unit, cut and never rounded up, in
 *  the units of `relTime` ("in 40s", "in 5m", "in 3h", "in 1d", "in
 *  2mo", "in 1y"); a moment that has passed reads as `relTime` says
 *  it, for the server lists ended sessions too. `relTime` keeps its
 *  floor above: a clock a second ahead of the reader's must not read
 *  "in 1s" in a list of runs. The full date rides the title. */
export function relTimeUntil(ms: number | undefined, now = Date.now()): string {
  if (!ms) return ''
  if (ms <= now) return relTime(ms, now)
  const s = Math.floor((ms - now) / 1000)
  if (s < 60) return `in ${s}s`
  const m = Math.floor(s / 60)
  if (m < 60) return `in ${m}m`
  const h = Math.floor(m / 60)
  if (h < 24) return `in ${h}h`
  const d = Math.floor(h / 24)
  if (d < 30) return `in ${d}d`
  const mo = Math.floor(d / 30)
  if (mo < 12) return `in ${mo}mo`
  return `in ${Math.floor(mo / 12)}y`
}

/** The DESIGN.md short date: "Nov 28" (month short, day without a
 *  leading zero) — the resurface dates and quiet-ledger lines read it;
 * never the long toLocaleDateString form in UI copy. */
export function shortDate(ms: number | undefined): string {
  if (!ms) return ''
  const d = new Date(ms)
  return `${d.toLocaleString(undefined, { month: 'short' })} ${d.getDate()}`
}

export function absTime(ms: number | undefined): string {
  if (!ms) return ''
  const d = new Date(ms)
  return d.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/** THE ONE TIME A RUN STATES (openspec fix-false-facts R3): its start,
 *  "started"; a run no result gave a time reads "created" and the time
 *  the server registered it, never "started" and never "uploaded". Both
 *  of the report's panes read this. */
export function runTimeFact(run: { startedAt?: number; createdAt: number }): { word: 'started' | 'created'; at: number } {
  return run.startedAt ? { word: 'started', at: run.startedAt } : { word: 'created', at: run.createdAt }
}

/** A PASS RATE NAMES THE RUN IT COMES FROM (openspec fix-false-facts
 *  R10): "Latest run 100% (4 tests)", a space's own line "Latest runs …"
 *  over its members' latest runs summed. A run without results says so,
 *  never a rate. */
export function rateSentence(lead: 'Latest run' | 'Latest runs', counters: { passed: number; total: number }): string {
  const rate = passRatePct(counters)
  return rate === null ? `${lead} has no results` : `${lead} ${rate}% (${pluralize(counters.total, 'test')})`
}

/** WHAT A PAGE MAY SAY OF A PROJECT'S RUNS (fix-false-facts R11): "no
 *  runs" comes from a known none (a real project's own count, or a virtual
 *  project's answered read), never from a missing answer. `answered` is the
 *  project's run read, newest first; undefined while unread or failed. A
 *  virtual project's listing row carries no count (the wire reads 0). */
export type ProjectRuns<R> =
  | { state: 'run'; run: R }
  | { state: 'none' }
  /** it counts runs and the read answered none: they are hidden */
  | { state: 'hidden' }
  | { state: 'unread' }
export function projectRuns<R>(project: { kind?: string; testruns?: number }, answered: R[] | undefined): ProjectRuns<R> {
  const newest = answered?.[0]
  if (newest) return { state: 'run', run: newest }
  const virtual = project.kind === 'virtual'
  if (!virtual && project.testruns === 0) return { state: 'none' }
  if (!answered) return { state: 'unread' }
  return virtual ? { state: 'none' } : { state: 'hidden' }
}

/** Human duration from ms: 842ms, 3.2s, 1m 04s, 2h 13m. */
export function humanDuration(ms: number): string {
  if (ms <= 0) return '0ms'
  if (ms < 1000) return `${Math.round(ms)}ms`
  const s = ms / 1000
  if (s < 60) return `${s < 10 ? s.toFixed(1) : Math.round(s)}s`
  const m = Math.floor(s / 60)
  if (m < 60) {
    const rs = Math.round(s % 60)
    return rs ? `${m}m ${String(rs).padStart(2, '0')}s` : `${m}m`
  }
  const h = Math.floor(m / 60)
  const rm = m % 60
  return rm ? `${h}h ${rm}m` : `${h}h`
}

export function pct(ratio: number): string {
  return `${Math.round(ratio * 100)}%`
}

/** The vendored Awesome report's duration format (fix-report-steps:
 * extracted verbatim from the vendored dist's formatter — the step
 * rows, stage headers and the header duration row all read it, so our
 * values render with EXACTLY the report oracle's rhythm):
 *   undefined        "unknown"
 *   < 0.5ms          "0s"        (the 0-length rule — a 0ms step
 *                                   renders "0s", never "0ms")
 *   otherwise        the first nonzero unit + the next smaller one,
 *                   space-joined: "12s 340ms", "1m 30s", "2h 0m",
 *                   "500ms" (a single unit when nothing larger is
 *                   nonzero)
 * Days wrap hours at 24 (fix round, the review's port gap: the
 * vendored units are d = ⌊ms/864e5⌋ and h = ⌊ms/36e5⌋ % 24 — a 25h
 * run reads "1d 1h", never "25h"). */
const ALLURE_UNITS: { suffix: string; of: (ms: number) => number }[] = [
  { suffix: 'd', of: (ms) => Math.floor(ms / 864e5) },
  { suffix: 'h', of: (ms) => Math.floor(ms / 36e5) % 24 },
  { suffix: 'm', of: (ms) => Math.floor(ms / 6e4) % 60 },
  { suffix: 's', of: (ms) => Math.floor(ms / 1e3) % 60 },
  { suffix: 'ms', of: (ms) => Math.round(ms) % 1e3 },
]

export function allureDuration(ms: number | undefined): string {
  if (ms === undefined) return 'unknown'
  if (ms < 0.5) return '0s'
  const parts: string[] = []
  for (const { suffix, of } of ALLURE_UNITS) {
    // the first unit is taken only when nonzero; every unit after it
    // is taken unconditionally — exactly two components, ever
    if (parts.length !== 0 || of(ms) !== 0) {
      parts.push(`${of(ms)}${suffix}`)
      if (parts.length > 1) break
    }
  }
  return parts.join(' ')
}

/** THE pass rate (ux-overhaul P1-3, awesome parity): passed/total.
 * Skipped never counts as passed, failed and broken stay labeled
 * separately. ONE definition for every whole-number surface. null when
 * there is nothing to rate.
 * ROUNDED DOWN, never to the nearest (openspec fix-pass-rate-rounding):
 * 100 only when every test passed, so 996 of 1,000 reads 99; 0 means
 * fewer than one in a hundred passed. Multiply before dividing: the
 * other order reads 28 for 29 of 100. */
export function passRatePct(counts: { passed: number; total: number }): number | null {
  return counts.total > 0 ? Math.floor((counts.passed * 100) / counts.total) : null
}

/** a binary ratio sits a hair under its decimal (0.29 × 100 is
 *  28.999999999999996): added before rounding down, as the Go
 *  synthesizer's donut math does */
const RATIO_EPSILON = 1e-9

/** passRatePct's rule for a ratio the server computed (0 to 1) */
export function ratioPct(ratio: number): number {
  return Math.floor(ratio * 100 + RATIO_EPSILON)
}

/** the same rule to one decimal, always printed ("99.9", "100.0"): the
 *  dashboards' pass rate */
export function ratioPctTenth(ratio: number): string {
  return (Math.floor(ratio * 1000 + RATIO_EPSILON) / 10).toFixed(1)
}

/** THE pass share, Allure's own floor rule (fix-report-overview DESIGN
 * §2c, ported from the vendored 3.16 oracle's getSuccessRate math):
 * floor to TWO decimals, printed without trailing zeros — 996/1000
 * reads "99.6%", never a rounded "100%" while four tests failed; 0
 * total reads the EMPTY_VALUE dash (Allure prints "0"; our empty law
 * carries the em dash). The donut's center alone keeps the two decimals;
 * the whole-number surfaces round down too (passRatePct). */
export function formatPassShare(counts: { passed: number; total: number }): string {
  if (counts.total <= 0) return '—'
  const pct = Math.floor((counts.passed / counts.total) * 10000) / 100
  // the oracle prints a bare "0" when nothing passed (label =
  // percentage === 0 ? "0" : `${percentage}%`)
  return pct === 0 ? '0' : `${pct}%`
}

/** COMPACT NUMERALS, truncate-never-round (fix-report-overview DESIGN
 * §2a rung 3): a 5+ digit count renders as a 3-significant-digit
 * figure — 12,480 → "12.4k", 11,980 → "11.9k", 99,999 → "99.9k".
 * TRUNCATION, not rounding, is the honesty rule: rounding made both
 * 12,480 and 11,980 read "12k" in the probe, so passed looked equal
 * to total — the same law as the donut's floor (formatPassShare).
 * The full figure always stays in the sr text + title. */
export function compactCount(n: number): string {
  if (n < 10000) return n.toLocaleString()
  const units = n / 1000
  // floor to one decimal (truncate): 11,999 → 11.9k, never 12.0k
  const t = Math.floor(units * 10) / 10
  return `${t}k`
}

export function compact(n: number): string {
  if (n < 1000) return String(n)
  if (n < 10_000) return `${(n / 1000).toFixed(1)}k`
  return `${Math.round(n / 1000)}k`
}

/** human-readable byte size, binary units (KiB/MiB…), one decimal —
 * mirrors the filesize({base: 2, round: 1}) look web-awesome renders
 * next to every attachment */
export function humanBytes(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return '-'
  const units = ['B', 'KiB', 'MiB', 'GiB']
  let v = n
  let u = 0
  while (v >= 1024 && u < units.length - 1) {
    v /= 1024
    u++
  }
  return u === 0 ? `${Math.round(v)} B` : `${v.toFixed(1)} ${units[u]!}`
}

/** strip ANSI escape sequences (colors) from ingested text — error
 * traces/messages may carry them; Awesome ANSI-colors, we render clean
 * plain text (the codes themselves are unreadable garbage in a <pre>) */
const ANSI_RE = /\u001b\[[0-9;?]*[ -/]*[@-~]/g // eslint-disable-line no-control-regex -- stripping terminal escapes is the job
export function stripAnsi(s: string): string {
  return s.replace(ANSI_RE, '')
}

/**
 * The distinguishing tail of a run title: a trailing `#N` ("Python demo
 * suite #25" → "#25"). The chart label modes render just this tail;
 * undefined when the title carries none.
 *
 * (add-design-system S1: moved here from lib/runIdentity.ts — a title
 * fact, not an identity fact; the runIdentity shim re-exports it.)
 */
export function runNameTail(title: string | undefined | null): string | undefined {
  const m = /(?:^|\s)#(\d{1,7})$/.exec((title ?? '').trimEnd())
  return m ? `#${m[1]}` : undefined
}

/**
 * THE one null mark (add-design-system S1, DESIGN.md §4.2 copy laws):
 * `EMPTY_VALUE` is the em dash a cell shows for an absent value — a
 * glyph in a cell, not punctuation in prose — and `EMPTY_VALUE_SR` is
 * the screen-reader word read instead of a bare dash. LAW L6 (fix
 * round): null marks render ONLY through this module — the law's
 * gate lands in S2 with a KNOWN ratchet seeded by today's `'—'`
 * literal sites (they are many); each slice that adopts the pair
 * deletes its entries, so the literal dies out instead of pretending
 * it already has:
 *
 *   <span aria-hidden="true">{{ EMPTY_VALUE }}</span>
 *   <span class="sr-only">{{ EMPTY_VALUE_SR }}</span>
 */
export const EMPTY_VALUE = '—'
export const EMPTY_VALUE_SR = 'none'
