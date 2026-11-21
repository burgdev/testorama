/** Formatting helpers: times, durations, counts. UI base 14, table 13. */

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

/** THE pass rate (ux-overhaul P1-3, awesome parity): passed/total.
 * Skipped never counts as passed, failed and broken stay labeled
 * separately. ONE definition for every surface — dashboards, report
 * summaries, overviews. null when there is nothing to rate. */
export function passRatePct(counts: { passed: number; total: number }): number | null {
  return counts.total > 0 ? Math.round((counts.passed / counts.total) * 100) : null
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
