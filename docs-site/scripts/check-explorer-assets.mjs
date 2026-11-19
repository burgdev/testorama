/**
 * check-explorer-assets.mjs — regression gate for the Scalar standalone's
 * own asset references (the fix-round finding: static/api-reference/
 * index.html links ../assets/favicon.svg + ../assets/fonts.css, which
 * silently 404'd after the tree move).
 *
 * Parses every relative href/src reference in the standalone and asserts
 * each resolves against the BUILD output (default: docs-site/build).
 * Absolute, scheme'd, and anchor refs are skipped; a miss fails the
 * build gate.
 */
import { existsSync, readFileSync } from 'node:fs'
import { join, dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const STANDALONE = resolve(here, '..', 'static', 'api-reference', 'index.html')
const BUILD = resolve(here, '..', process.argv[2] ?? 'build')

const html = readFileSync(STANDALONE, 'utf8')
const refs = new Set()
for (const m of html.matchAll(/(?:href|src)="([^"]+)"/g)) refs.add(m[1])

const errors = []
let checked = 0
for (const ref of refs) {
  if (/^(?:[a-z]+:)?\/\//i.test(ref) || ref.startsWith('#') || ref.startsWith('data:')) continue
  checked++
  const inBuild = join(BUILD, 'api-reference') // the page's served location
  const normalized = resolve(inBuild, ref) // resolve like the served page does
  if (!existsSync(normalized)) {
    errors.push(`${ref} → ${normalized.replace(BUILD, '')} missing from the build`)
  }
}

if (errors.length > 0) {
  console.error(`check-explorer-assets: FAILED (${checked} relative refs checked)`)
  for (const e of errors) console.error(`  - ${e}`)
  process.exit(1)
}
console.log(`check-explorer-assets: OK — ${checked} relative asset reference(s) all resolve in ${BUILD}`)
