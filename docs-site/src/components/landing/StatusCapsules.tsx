/**
 * StatusCapsules — the proof band's result row (improve-docs-landing
 * design 2.3 + 5.5): the quick start's actual outcome (16 tests: 2
 * failed, 1 broken, 12 passed, 1 skipped) rendered in the app's real
 * status-capsule grammar, worst-first — opaque status fills, the ink
 * law per fill (passed takes the dark ink), glyph + number so status
 * is never color alone, an sr-only "N failed" reading per capsule,
 * tabular numerals.
 *
 * Static markup + ONE IntersectionObserver: when the band is 40% in
 * view the capsules appear worst-first (opacity + scale, 40ms stagger,
 * 200ms each). The hidden start state is armed by JS only
 * (data-armed), so no-JS and reduced-motion readers see the row
 * fully rendered; the observer disconnects after firing once.
 */
import React, { useEffect, useRef } from 'react'
import styles from '@site/src/pages/index.module.css'

const CAPSULES = [
  { kind: 'failed', glyph: '✕', count: 2, label: '2 failed' },
  { kind: 'broken', glyph: '!', count: 1, label: '1 broken' },
  { kind: 'passed', glyph: '✓', count: 12, label: '12 passed' },
  { kind: 'skipped', glyph: '−', count: 1, label: '1 skipped' },
] as const

export default function StatusCapsules(): React.JSX.Element {
  const rowRef = useRef<HTMLParagraphElement>(null)

  useEffect(() => {
    const row = rowRef.current
    if (!row) return
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
    // JS present: arm the hidden start state, then fire once in view
    row.dataset.armed = 'true'
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            row.dataset.fired = 'true'
            io.disconnect()
          }
        }
      },
      { threshold: 0.4 },
    )
    io.observe(row)
    return () => io.disconnect()
  }, [])

  return (
    <p className={styles.capsuleRow} ref={rowRef}>
      <span className={styles.capsuleTotal}>16 total</span>
      {CAPSULES.map((c, i) => (
        <span
          key={c.kind}
          className={styles.capsule}
          data-kind={c.kind}
          style={{ '--i': i } as React.CSSProperties}
        >
          <span aria-hidden="true">
            {c.glyph} {c.count}
          </span>
          <span className={styles.srOnly}>{c.label}</span>
        </span>
      ))}
    </p>
  )
}
