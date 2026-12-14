/**
 * FreshnessNote — the screenshot-capture freshness line (the generated
 * _freshness.md fragment of old), rendered from the meta registry
 * written by scripts/docs-screenshots.mjs --ensure.
 */
import React from 'react'
import meta from '@site/src/generated/shots-meta.json'

type Meta = { state: 'none' | 'fresh' | 'stale'; when?: string; sha?: string }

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
  const sha = m.sha ?? 'unknown'
  if (m.state === 'stale') {
    return (
      <small className="shot-freshness shot-freshness--stale">
        Screenshots: captured {m.when} ({sha.slice(0, 7)}), older than the latest web changes — rerun{' '}
        <code>just docs screenshots</code>.
      </small>
    )
  }
  return (
    <small className="shot-freshness">
      Screenshots: captured {m.when} from the demo build ({sha.slice(0, 7)}) — regenerate with{' '}
      <code>just docs screenshots</code>.
    </small>
  )
}
