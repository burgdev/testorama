/**
 * The product landing (improve-docs-landing task 2, the design's
 * sections 2-3): the docs site root is Testorama's main page — the
 * hero (the real report capture), the four-surface tour, the proof
 * band (one server, one push, the report opens), the ops pillars and
 * the three doors into the handbook.
 *
 * Copy is FINAL per the design's section 3 (no em dashes; testrun/
 * testcase vocabulary; no banned wording). Everything server-renders; JS
 * only enhances (tour tabs, capsule fill, the lightbox inside <Shot/>).
 */
import React, { useRef, useState } from 'react'
import Layout from '@theme/Layout'
import Link from '@docusaurus/Link'
import useBaseUrl from '@docusaurus/useBaseUrl'
import { PageMetadata } from '@docusaurus/theme-common'
import Shot from '@site/src/components/Shot'
import Tour from '@site/src/components/landing/Tour'
import StatusCapsules from '@site/src/components/landing/StatusCapsules'
import styles from './index.module.css'

/* PROOF_COMMANDS — the quick start's three commands, shortened for the
 * landing (every flag verified against `testorama run --help` and
 * `testorama serve --help`). Source of truth: docs/quick-start.md.
 * scripts/docs-versions-check.mjs greps this constant's flags against
 * the quick start, so the landing cannot drift silently. */
const PROOF_COMMANDS = `# 1  start the server
$ testorama serve --addr 127.0.0.1:8080

# 2  wrap your test command; results stream in while it runs
$ testorama run -a http://127.0.0.1:8080 -p demo \\
    -d .allure-results -- pytest

# 3  open the report
$ open http://127.0.0.1:8080
`

interface ProofBlock {
  comment: string
  lines: string[]
  copy: string
}

function proofBlocks(src: string): ProofBlock[] {
  const out: ProofBlock[] = []
  for (const chunk of src.trim().split(/\n\s*\n/)) {
    const rows = chunk.split('\n').map((l) => l.replace(/\s+$/, ''))
    const comment = rows.find((l) => l.startsWith('#'))?.replace(/^#\s*/, '') ?? ''
    const lines = rows.filter((l) => !l.startsWith('#'))
    // the copyable form: one pasteable line, continuations joined
    const copy = lines.map((l) => l.replace(/^\$\s*/, '')).join('\n').replace(/\\\n\s*/g, ' ')
    out.push({ comment, lines, copy })
  }
  return out
}

function CopyButton({ text, step }: { text: string; step: number }): React.JSX.Element {
  const [copied, setCopied] = useState(false)
  const timer = useRef<number | undefined>(undefined)
  const onClick = () => {
    void navigator.clipboard
      .writeText(text)
      .then(() => {
        setCopied(true)
        window.clearTimeout(timer.current)
        timer.current = window.setTimeout(() => setCopied(false), 1500)
      })
      .catch(() => {
        // clipboard unavailable (insecure context): the button no-ops
      })
  }
  return (
    <>
      <button type="button" className={styles.proofCopy} onClick={onClick}>
        {copied ? 'Copied' : 'Copy'}
      </button>
      {/* the announcement lives here, not on an aria-label (the label
          would win as the accessible name and mute the toggle) */}
      <span role="status" className={styles.srOnly}>
        {copied ? `Copied command ${step} of 3` : ''}
      </span>
    </>
  )
}

function GitHubMark(): React.JSX.Element {
  return (
    <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" className={styles.githubMark}>
      <path
        d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.11.79-.25.79-.55v-2.17c-3.2.7-3.87-1.37-3.87-1.37-.52-1.33-1.28-1.68-1.28-1.68-1.04-.71.08-.7.08-.7 1.15.08 1.76 1.19 1.76 1.19 1.03 1.75 2.69 1.25 3.34.95.1-.74.4-1.25.72-1.54-2.55-.29-5.23-1.28-5.23-5.68 0-1.26.45-2.28 1.19-3.09-.12-.29-.52-1.46.11-3.05 0 0 .97-.31 3.18 1.18a11 11 0 0 1 5.79 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.76.12 3.05.74.81 1.18 1.83 1.18 3.09 0 4.41-2.69 5.38-5.25 5.67.41.35.77 1.05.77 2.12v3.14c0 .3.21.67.8.55A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z"
        fill="currentColor"
      />
    </svg>
  )
}

function Hero(): React.JSX.Element {
  return (
    <section className={styles.hero} aria-labelledby="hero-title">
      <div className={`${styles.container} ${styles.heroGrid}`}>
        <div className={styles.heroCopy}>
          <h1 id="hero-title" className={styles.heroTitle}>
            Test results that outlive the CI job.
          </h1>
          <p className={styles.heroSub}>
            Testorama keeps every test run from every pipeline in one place you host: the history, the
            Allure-compatible report, and the triage around it. One Go binary, SQLite out of the box,
            Postgres and S3 when you grow.
          </p>
          <div className={styles.ctaRow}>
            <Link to="/quick-start" className={`${styles.cta} ${styles.ctaPrimary}`}>
              Start in five minutes
            </Link>
            <Link to="/self-hosting/install" className={`${styles.cta} ${styles.ctaSecondary}`}>
              Install on your server
            </Link>
            <a href="https://github.com/burgdev/testorama" className={styles.ctaGhost}>
              <GitHubMark />
              Source on GitHub
            </a>
          </div>
          <p className={styles.facts}>Linux, macOS, Windows · Docker image · AGPL-3.0</p>
        </div>
        <div className={styles.heroCapture}>
          <Shot
            name="report-summary"
            alt="A Testorama test run report: the run totals donut at 60 percent passed, the status counts, and the results tree of a 10-test nightly suite."
            bare
            loading="eager"
            fetchPriority="high"
            className={styles.heroShot}
          />
        </div>
      </div>
    </section>
  )
}

function Proof(): React.JSX.Element {
  const blocks = proofBlocks(PROOF_COMMANDS)
  return (
    <section className={styles.proof} aria-labelledby="proof-title">
      <div className={`${styles.container} ${styles.proofGrid}`}>
        <div className={styles.proofLead}>
          <h2 id="proof-title" className={`${styles.sectionTitle} ${styles.proofTitle}`}>
            One server. One push. The report opens.
          </h2>
          <p className={styles.proofLeadText}>
            No config file, no database to set up, no report to build. The quick start uses a real pytest
            suite.
          </p>
          <Link to="/quick-start" className={`${styles.cta} ${styles.ctaOnBand}`}>
            Follow the quick start
          </Link>
        </div>
        <div className={styles.proofRight}>
          <div className={styles.proofCodeBlock}>
            {blocks.map((b, i) => (
              <div key={b.copy} className={styles.proofCmd}>
                {b.comment ? <span className={styles.proofComment}>{`# ${b.comment}`}</span> : null}
                <div className={styles.proofCmdRow}>
                  <code className={styles.proofCode}>
                    {b.lines.map((l, i) => (
                      <React.Fragment key={i}>
                        {i > 0 ? '\n' : null}
                        {l.startsWith('$ ') ? (
                          <>
                            <span className={styles.proofPrompt}>$ </span>
                            {l.slice(2)}
                          </>
                        ) : (
                          l
                        )}
                      </React.Fragment>
                    ))}
                  </code>
                  <CopyButton text={b.copy} step={i + 1} />
                </div>
              </div>
            ))}
          </div>
          <div className={styles.proofResult}>
            <StatusCapsules />
            <p className={styles.proofNote}>
              Failed, on purpose. The example suite ships with failures so your first run has something to
              triage.
            </p>
          </div>
        </div>
      </div>
    </section>
  )
}

const PILLARS = [
  {
    claim: 'One binary, or one container.',
    body: 'A static Go binary for Linux, macOS and Windows, or the Docker image. Migrations run at boot; there is no setup step to forget.',
    linkLabel: 'Install',
    linkTo: '/self-hosting/install',
  },
  {
    claim: 'SQLite today. Postgres and S3 when you grow.',
    body: 'Start on a laptop. Move to Postgres and object storage later without changing how your pipelines send results.',
    linkLabel: 'Database and storage',
    linkTo: '/self-hosting/database-storage',
  },
  {
    claim: 'Your data stays yours.',
    body: 'Raw results are stored immutably on disk or in S3, the database is a rebuildable index, and configuration lives in git.',
    linkLabel: 'How it works',
    linkTo: '/self-hosting/how-it-works',
  },
  {
    claim: 'Extend it in any language.',
    body: 'Plugins for trackers, notifiers and result formats, closed source allowed. A versioned HTTP API and an MCP endpoint for agents.',
    linkLabel: 'Write a plugin',
    linkTo: '/developers/write-a-plugin',
  },
]

function Pillars(): React.JSX.Element {
  return (
    <section className={styles.pillars} aria-labelledby="pillars-title">
      <div className={styles.container}>
        <h2 id="pillars-title" className={styles.sectionTitle}>
          Boring to run, on purpose.
        </h2>
        <div className={styles.pillarsGrid}>
          {PILLARS.map((p) => (
            <div key={p.claim} className={styles.pillar}>
              <h3 className={styles.pillarClaim}>{p.claim}</h3>
              <p className={styles.pillarBody}>{p.body}</p>
              <Link to={p.linkTo} className={styles.pillarLink}>
                {p.linkLabel} <span aria-hidden="true">→</span>
              </Link>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}

const DOORS = [
  {
    name: 'Use it',
    line: 'Send test runs and read them: the web UI, reports, triage, defects and the terminal dashboard.',
    primary: { label: 'Quick start', to: '/quick-start' },
    secondary: [
      { label: 'Concepts', to: '/concepts' },
      { label: 'Guides', to: '/guides' },
      { label: 'Send results', to: '/send-results' },
    ],
  },
  {
    name: 'Host it',
    line: 'Run the server for your team: install, configure, sign in through your identity provider, back up and upgrade.',
    primary: { label: 'Install', to: '/self-hosting/install' },
    secondary: [
      { label: 'Set up for your team', to: '/self-hosting/set-up-for-your-team' },
      { label: 'Configuration', to: '/self-hosting/configuration' },
      { label: 'Authentication', to: '/self-hosting/auth' },
      { label: 'Upgrade', to: '/self-hosting/upgrade' },
    ],
  },
  {
    name: 'Build on it',
    line: 'Automate and extend: the HTTP API, plugins, and LLM agents over MCP.',
    primary: { label: 'Use the API', to: '/developers/api' },
    secondary: [
      { label: 'HTTP API reference', to: '/api/testorama-api' },
      { label: 'Write a plugin', to: '/developers/write-a-plugin' },
      { label: 'Connect LLM agents', to: '/developers/mcp' },
    ],
  },
]

function Doors(): React.JSX.Element {
  return (
    <section className={styles.doors} aria-labelledby="doors-title">
      <div className={styles.container}>
        <h2 id="doors-title" className={styles.sectionTitle}>
          Pick your door.
        </h2>
        <nav aria-label="Documentation" className={styles.doorsGrid}>
          {DOORS.map((d) => (
            <div key={d.name} className={styles.door}>
              <div className={styles.doorHead}>
                <h3 className={styles.doorName}>{d.name}</h3>
                <p className={styles.doorLine}>{d.line}</p>
              </div>
              <div className={styles.doorLinks}>
                <Link to={d.primary.to} className={styles.doorPrimary}>
                  {d.primary.label} <span className={styles.doorArrow} aria-hidden="true">→</span>
                </Link>
                <ul className={styles.doorList}>
                  {d.secondary.map((s) => (
                    <li key={s.to}>
                      <Link to={s.to}>{s.label}</Link>
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          ))}
        </nav>
        <p className={styles.doorMore}>
          Looking for everything?{' '}
          <Link to="/docs" className={styles.doorMoreLink}>
            <strong>Browse the documentation</strong>
          </Link>
        </p>
      </div>
    </section>
  )
}

export default function Home(): React.JSX.Element {
  return (
    <Layout
      title="Self-hosted test results"
      description="Testorama keeps every test run from every pipeline in one place you host: history, Allure-compatible reports, triage. One Go binary."
    >
      <main className={styles.landing}>
        {/* og:image: the real report capture until a social card exists (design 5.7) */}
        <PageMetadata image={useBaseUrl('screenshots/report-summary-light.png')} />
        <Hero />
        <Tour />
        <Proof />
        <Pillars />
        <Doors />
      </main>
    </Layout>
  )
}
