#!/usr/bin/env node
/**
 * docs-versions-check.mjs — the apiversion-registry-as-truth gate
 * (openspec migrate-docs-docusaurus, the versioning task).
 *
 * The docs site carries three version surfaces that must stay in lockstep
 * with internal/apiversion's registry (the Go code is the registry — the
 * dated codes live in Default()):
 *
 *   1. static/openapi-specs/<code>.json  — the versioned spec artifacts
 *      feeding the OpenAPI plugin's version set
 *   2. versioned_docs/version-<code>/    — the native docs snapshots
 *   3. versions.json                     — Docusaurus's released list
 *
 * This script parses the registry's dated codes out of Default() and
 * fails when any surface drifts (missing artifact, extra artifact, or a
 * versions.json mismatch), so the docs build can never silently diverge
 * from the server's actual version registry.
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
 */
import { readFileSync, existsSync, readdirSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const SITE = join(dirname(fileURLToPath(import.meta.url)), '..', 'docs-site')
const REGISTRY = join(SITE, '..', 'internal', 'apiversion', 'apiversion.go')
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/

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

// 2. the native docs snapshots
for (const code of registry) {
  if (!existsSync(join(SITE, 'versioned_docs', `version-${code}`))) {
    errors.push(`versioned_docs/version-${code}/ missing (registry carries ${code})`)
  }
}

// 3. versions.json (the Docusaurus released list)
const vjPath = join(SITE, 'versions.json')
let listed = []
if (existsSync(vjPath)) {
  try {
    listed = JSON.parse(readFileSync(vjPath, 'utf8'))
  } catch (err) {
    errors.push(`versions.json is not valid JSON: ${err.message}`)
  }
}
for (const code of registry) {
  if (!listed.includes(code)) errors.push(`versions.json does not list ${code}`)
}
for (const code of listed) {
  if (!registry.includes(code)) errors.push(`versions.json lists ${code} which the registry does not carry`)
}

if (errors.length > 0) {
  console.error('docs-versions-check: FAILED')
  for (const e of errors) console.error(`  - ${e}`)
  process.exit(1)
}
console.log(`docs-versions-check: OK — registry [${registry.join(', ')}] ↔ specs ↔ snapshots ↔ versions.json all in lockstep`)
