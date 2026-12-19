/**
 * FreshnessNote — the screenshot-capture freshness line, rendered from
 * the meta registry written by scripts/docs-screenshots.mjs --ensure
 * (docs-site/src/generated/shots-meta.json; openspec
 * add-docs-screenshots-ci, design R8 and 6).
 *
 * THE NOTE NEVER LIES IN EITHER DIRECTION: it says "N of T kinds captured
 * <date> (<sha7>)", then the web verdict — matching the web source of
 * this build (the content address equals the capture's), older than it,
 * or not comparable — then the kinds older than that date (named, with
 * their own dates) and the kinds without a capture (named). It never
 * says fresh while one kind is old or without a pair, and never stale
 * while the web source equals the capture's: the `--stale` class rides
 * the line when the web moved OR a kind is old or missing.
 */
import React from 'react'
import meta from '@site/src/generated/shots-meta.json'

type Older = { name: string; when: string | null; state: string }
type Meta =
  | { state: 'none' }
  | {
      state: 'fresh' | 'stale'
      when: string
      sha: string
      total: number
      captured: number
      older: Older[]
      missing: string[]
      web: 'fresh' | 'stale' | 'unknown'
    }

function verdict(web: Meta['web']): React.ReactNode {
  if (web === 'unknown') return '; the web source of this build could not be compared'
  if (web === 'fresh') return ', matching the web source of this build'
  return (
    <>
      {' '}
      — older than the web source of this build; the refresh pull request follows, or run <code>just docs screenshots</code>
    </>
  )
}

export default function FreshnessNote(): React.JSX.Element | null {
  const m = meta as Meta
  if (m.state === 'none') {
    return (
      <small className="shot-freshness">
        Screenshots on these pages are generated from a live demo — this build has none yet. Run{' '}
        <code>just docs screenshots</code>, then <code>just docs</code>.
      </small>
    )
  }
  const sha = (m.sha ?? 'unknown').slice(0, 7)
  const incomplete = m.older.length > 0 || m.missing.length > 0
  const staleClass = m.web === 'stale' || incomplete ? ' shot-freshness--stale' : ''
  return (
    <small className={`shot-freshness${staleClass}`}>
      Screenshots: {m.captured} of {m.total} kinds captured {m.when} ({sha})
      {verdict(m.web)}
      {m.older.length > 0 ? (
        <>
          ; {m.older.length} older — {m.older.map((k) => `${k.name}${k.when ? ` (${k.when.slice(0, 10)})` : ''}`).join(', ')}
        </>
      ) : null}
      {m.missing.length > 0 ? <>; {m.missing.length} without a capture — {m.missing.join(', ')}</> : null}.
    </small>
  )
}
