#!/usr/bin/env node
/**
 * docs-versions-check.mjs — the two version axes' gate
 * (openspec migrate-docs-docusaurus + improve-docs-landing).
 *
 * The site carries TWO independent version axes with different naming
 * laws (improve-docs-landing task 3):
 *
 *   API AXIS (dated names): internal/apiversion's registry is the truth
 *   (the Go code is the registry — the dated codes live in Default()).
 *   static/openapi-specs/<code>.json feeds the OpenAPI plugin's version
 *   set; every registry code must have its artifact and vice versa.
 *
 *   HANDBOOK AXIS (semver names): the handbook's native versioning
 *   carries SEMVER names only. The dated 2026-11-09 handbook snapshot
 *   was a category error (no product version ever shipped under a
 *   date) and is gone; versions.json + versioned_docs/ must contain
 *   only semver names, exactly one snapshot dir per entry.
 *
 * THE SHAPER GAP (documented in docs-site/README.md): the registry's
 * dated versions register response shapers to present non-canonical
 * views, but no CLI exists today that emits a versioned OpenAPI artifact
 * through those shapers (the only generator, `testorama openapi`, emits
 * the canonical/rolling spec). While that is true, every dated artifact
 * IS THE CANONICAL SPEC AS OF ITS CUT DATE (which may postdate the
 * version's release date — 2026-11-09's artifact was cut after later
 * canonical additions; its dated view is unaffected, since the version
 * registers no shapers). The check therefore content-compares every
 * dated artifact against api/openapi-v1.json and fails on drift. When a
 * shaper-carrying version lands, replace the content-compare: those
 * artifacts must be cut through the shaper, never by copying the
 * rolling spec.
 *
 * Also gates the LANDING's proof commands (improve-docs-landing design
 * 5.2): the three commands embedded in src/pages/index.tsx must stay in
 * flag-for-flag step with docs/quick-start.md, so the landing cannot
 * drift from the handbook.
 */
import { readFileSync, existsSync, readdirSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const SITE = join(dirname(fileURLToPath(import.meta.url)), '..', 'docs-site')
const REGISTRY = join(SITE, '..', 'internal', 'apiversion', 'apiversion.go')
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/
// loose semver: MAJOR.MINOR.PATCH with optional prerelease/build
const SEMVER_RE = /^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$/

// the registry's dated codes: Version literals inside Default()
function registryCodes() {
  const src = readFileSync(REGISTRY, 'utf8')
  const start = src.indexOf('func Default()')
  const body = src.slice(start)
  const end = body.indexOf('\n}') // end of the Default() body
  const codes = [...body.slice(0, end).matchAll(/Code:\s*"([^"]+)"/g)].map((m) => m[1])
  return codes.filter((c) => DATE_RE.test(c))
}

const errors = []
const registry = registryCodes()
if (registry.length === 0) errors.push(`no dated versions parsed from ${REGISTRY} — did Default() move?`)

// ── the API axis: dated names, registry as truth ─────────────────────

// 1. the versioned spec artifacts
const specsDir = join(SITE, 'static', 'openapi-specs')
const specs = existsSync(specsDir)
  ? readdirSync(specsDir).filter((f) => f.endsWith('.json') && f !== 'current.json').map((f) => f.replace(/\.json$/, '')).sort()
  : []
for (const code of registry) {
  if (!specs.includes(code)) errors.push(`static/openapi-specs/${code}.json missing (registry carries ${code})`)
}
for (const code of specs) {
  if (!registry.includes(code)) errors.push(`static/openapi-specs/${code}.json has no registry entry (stale artifact)`)
  if (!DATE_RE.test(code)) errors.push(`static/openapi-specs/${code}.json: API version names are DATED (the registry's codes) — ${code} is not`)
}

// 1b. artifact content: while no shaper CLI exists, every dated
// artifact must equal the canonical spec byte-for-byte (see the header)
const canonical = readFileSync(join(SITE, '..', 'api', 'openapi-v1.json'), 'utf8')
for (const code of specs) {
  const artifact = readFileSync(join(specsDir, `${code}.json`), 'utf8')
  if (artifact !== canonical) {
    errors.push(
      `static/openapi-specs/${code}.json differs from api/openapi-v1.json — while no shaper CLI exists, dated artifacts are the canonical spec as of their cut date (recut or drop the divergence)`,
    )
  }
}

// ── the handbook axis: semver names only ─────────────────────────────

// 2. versions.json (the Docusaurus released list)
const vjPath = join(SITE, 'versions.json')
let listed = []
if (existsSync(vjPath)) {
  try {
    listed = JSON.parse(readFileSync(vjPath, 'utf8'))
    if (!Array.isArray(listed)) throw new Error('not an array')
  } catch (err) {
    errors.push(`versions.json is not a valid JSON array: ${err.message}`)
  }
}
for (const name of listed) {
  if (!SEMVER_RE.test(name)) {
    errors.push(`versions.json lists ${JSON.stringify(name)}: handbook versions are SEMVER names (dated names belong to the API axis only)`)
  }
  if (DATE_RE.test(name)) {
    errors.push(`versions.json lists the dated ${JSON.stringify(name)}: the dated handbook snapshot was removed (improve-docs-landing); cut handbook versions as semver`)
  }
}

// 3. the native docs snapshots: exactly one dir per versions.json entry
const snapshotsDir = join(SITE, 'versioned_docs')
const snapshots = existsSync(snapshotsDir)
  ? readdirSync(snapshotsDir).filter((d) => d.startsWith('version-')).map((d) => d.replace(/^version-/, '')).sort()
  : []
for (const name of listed) {
  if (!snapshots.includes(name)) errors.push(`versioned_docs/version-${name}/ missing (versions.json lists it)`)
}
for (const name of snapshots) {
  if (!listed.includes(name)) errors.push(`versioned_docs/version-${name}/ exists but versions.json does not list it`)
  if (!SEMVER_RE.test(name)) errors.push(`versioned_docs/version-${name}/: handbook snapshots are SEMVER names — ${name} is not`)
}

// ── the landing's proof commands ↔ the quick start (design 5.2) ─────

const LANDING = join(SITE, 'src', 'pages', 'index.tsx')
const QUICKSTART = join(SITE, 'docs', 'quick-start.md')
if (existsSync(LANDING)) {
  const landingSrc = readFileSync(LANDING, 'utf8')
  const block = landingSrc.match(/const PROOF_COMMANDS = `([\s\S]*?)`/)
  if (!block) {
    errors.push('src/pages/index.tsx: no PROOF_COMMANDS constant found (the landing proof band embeds its commands there — keep the marker)')
  } else {
    const quick = readFileSync(QUICKSTART, 'utf8')
    // every flag on the landing's $ command lines must appear in the
    // quick start (flag-for-flag drift gate; bare `-` options like
    // the `--` separator count too)
    const flagRe = /(?:^|\s)(-{1,2}(?:[A-Za-z][\w-]*|-))(?=[\s=]|$)/g
    const flags = new Set()
    // join \<newline> continuations first: a flag may live on the
    // wrapped tail of a $ command (the review's -d case)
    const joined = block[1].replace(/\\\n/g, ' ').replace(/\n(\s+)/g, ' ')
    for (const line of joined.split('\n')) {
      if (!line.trimStart().startsWith('$')) continue
      for (const m of line.matchAll(flagRe)) flags.add(m[1])
    }
    for (const flag of flags) {
      // whole-token match in the quick start, not a substring (the
      // review's -p-in-docker-run case)
      const tokenRe = new RegExp(`(?:^|\\s)${flag.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}(?=[\\s=]|$)`)
      if (!tokenRe.test(quick)) {
        errors.push(`the landing proof command uses ${flag} but docs/quick-start.md does not — the landing has drifted from the handbook (recopy from the quick start)`)
      }
    }
  }
}

if (errors.length > 0) {
  console.error('docs-versions-check: FAILED')
  for (const e of errors) console.error(`  - ${e}`)
  process.exit(1)
}
console.log(
  `docs-versions-check: OK — API axis: registry [${registry.join(', ')}] ↔ dated specs in lockstep; handbook axis: semver-only [${listed.join(', ')}] ↔ snapshots`,
)
