/**
 * Tour — the landing's four real surfaces (improve-docs-landing design
 * 2.2 + 5.4): the WAI-ARIA tabs pattern, fully server-rendered (every
 * panel's text and capture is in the SSR HTML; inactive panels carry
 * the `hidden` attribute, so crawlers and no-JS readers see all copy
 * and the hidden panels' lazy captures do not fetch until shown).
 *
 * JS only enhances: tab switching (roving tabindex, arrow/Home/End
 * keys, automatic activation — the panels are cheap) and the crossfade
 * (panels share one grid cell; outgoing 120ms, incoming 200ms,
 * ease-out; instant under reduced motion).
 */
import React, { useEffect, useRef, useState } from 'react'
import Link from '@docusaurus/Link'
import Shot from '@site/src/components/Shot'
import styles from '@site/src/pages/index.module.css'

interface TourTab {
  id: string
  label: string
  claim: string
  body: string
  shot: string
  alt: string
  linkLabel: string
  linkTo: string
}

/** Copy: the design's section 2.2 table + section 3 alts, verbatim. */
const TABS: TourTab[] = [
  {
    id: 'test-runs',
    label: 'Test runs',
    claim: 'Every run, every branch, one list.',
    body: 'Filter by branch, environment, device or any property with RSQL, then group, facet, or export to CSV. Live runs stream in while the tests are still running.',
    shot: 'testruns-list',
    alt: 'The test runs list: verdict, triage marks, duration and status counts for every run of the project.',
    linkLabel: 'Send results',
    linkTo: '/send-results',
  },
  {
    id: 'compare',
    label: 'Compare',
    claim: 'See what changed between two runs.',
    body: 'Pick a base and a current run: still failing, newly failing, fixed, and every changed property or error, side by side.',
    shot: 'compare-diff',
    alt: 'Comparing two runs: still failing and changed tests on the left, the changed property and error side by side on the right.',
    linkLabel: 'Compare runs',
    linkTo: '/guides/compare',
  },
  {
    id: 'triage',
    label: 'Triage',
    claim: 'Known failures stay known.',
    body: 'Fingerprints match repeat failures to their defect, mutes carry a reason and an expiry, and defects verify themselves when the tests go green.',
    shot: 'defects-registry',
    alt: 'The defects registry: open and suggested defects matched by fingerprint, with occurrences per run.',
    linkLabel: 'Defects',
    linkTo: '/guides/defects',
  },
  {
    id: 'dashboards',
    label: 'Dashboards',
    claim: 'Boards for the team and the wall.',
    body: 'Verdict trends, new versus known failures, flaky tests per run. Share a board with the project or put it on a TV.',
    shot: 'dashboard-board',
    alt: 'A dashboard board with the verdict trend and new versus known failures per run.',
    linkLabel: 'Dashboards',
    linkTo: '/guides/dashboards',
  },
]

const FAST = 120 // --tor-motion-fast, the outgoing fade (ms)

export default function Tour(): React.JSX.Element {
  const [active, setActive] = useState(0)
  const [fading, setFading] = useState<number | null>(null)
  const [vertical, setVertical] = useState(true)
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([])
  const fadeTimer = useRef<number | undefined>(undefined)

  // the tablist orientation follows the layout tier (>=1024 vertical);
  // SSR defaults vertical and the listener corrects it on hydration
  useEffect(() => {
    const mq = window.matchMedia('(min-width: 1024px)')
    const apply = () => setVertical(mq.matches)
    apply()
    mq.addEventListener('change', apply)
    return () => mq.removeEventListener('change', apply)
  }, [])

  useEffect(() => () => window.clearTimeout(fadeTimer.current), [])

  const activate = (i: number) => {
    if (i === active) return
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      setFading(null)
      setActive(i)
      return
    }
    setFading(active)
    setActive(i)
    window.clearTimeout(fadeTimer.current)
    fadeTimer.current = window.setTimeout(() => setFading(null), FAST)
  }

  const onKeyDown = (e: React.KeyboardEvent<HTMLButtonElement>, i: number) => {
    let next: number | null = null
    if (e.key === 'Home') next = 0
    else if (e.key === 'End') next = TABS.length - 1
    else if (vertical && e.key === 'ArrowDown') next = (i + 1) % TABS.length
    else if (vertical && e.key === 'ArrowUp') next = (i - 1 + TABS.length) % TABS.length
    else if (!vertical && e.key === 'ArrowRight') next = (i + 1) % TABS.length
    else if (!vertical && e.key === 'ArrowLeft') next = (i - 1 + TABS.length) % TABS.length
    if (next === null) return
    e.preventDefault()
    activate(next)
    tabRefs.current[next]?.focus()
  }

  return (
    <section className={styles.tourSection} aria-labelledby="tour-title">
      <div className={styles.container}>
        <h2 id="tour-title" className={styles.sectionTitle}>
          Where your results go after the pipeline ends.
        </h2>
        <div className={styles.tourGrid} data-orientation={vertical ? 'vertical' : 'horizontal'}>
          <div
            role="tablist"
            aria-orientation={vertical ? 'vertical' : 'horizontal'}
            aria-label="Product tour"
            className={styles.tourTabs}
          >
            {TABS.map((t, i) => (
              <button
                key={t.id}
                type="button"
                role="tab"
                id={`tour-tab-${t.id}`}
                className={styles.tourTab}
                aria-selected={i === active}
                aria-controls={`tour-panel-${t.id}`}
                tabIndex={i === active ? 0 : -1}
                data-active={i === active ? 'true' : undefined}
                ref={(el) => {
                  tabRefs.current[i] = el
                }}
                onClick={() => activate(i)}
                onKeyDown={(e) => onKeyDown(e, i)}
              >
                <span className={styles.tourTabLabel}>{t.label}</span>
                <span className={styles.tourTabClaim}>{t.claim}</span>
              </button>
            ))}
          </div>
          <div className={styles.tourPanels}>
            {TABS.map((t, i) => (
              <div
                key={t.id}
                role="tabpanel"
                id={`tour-panel-${t.id}`}
                aria-labelledby={`tour-tab-${t.id}`}
                tabIndex={0}
                className={styles.tourPanel}
                hidden={i !== active && i !== fading}
                data-state={i === active ? 'in' : 'out'}
              >
                <p className={styles.tourBody}>{t.body}</p>
                <Shot name={t.shot} alt={t.alt} bare className={styles.tourShot} />
                <p className={styles.tourLinkLine}>
                  <Link to={t.linkTo} className={styles.tourLink}>
                    {t.linkLabel} <span aria-hidden="true">→</span>
                  </Link>
                </p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  )
}
