/**
 * fix-generated-mdx.mjs — post-gen sanitizer for the OpenAPI plugin's
 * generated MDX (run by `pnpm gen:api` after generation).
 *
 * The plugin escapes `>` in prose descriptions but not `<`, so spec
 * text like `progress events for project.<id>` lands in the generated
 * MDX as the half-escaped `<id&gt;` — which MDX parses as an opening
 * JSX tag and fails the strict build. This pass completes the escape:
 * `<name&gt;` → `&lt;name&gt;` (renders as the literal text `<name>`).
 *
 * Code fences keep the raw form (never half-escaped), so the targeted
 * pattern is unambiguous.
 */
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const API_DIR = join(import.meta.dirname, '..', 'api')
const HALF_ESCAPED = /<([A-Za-z0-9_.\-/+]+)&gt;/g
const MDX = /\.(api|info|tag|schema)\.mdx$/

let files = 0
let fixes = 0

function walk(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true }).sort()) {
    const abs = join(dir, entry.name)
    if (entry.isDirectory()) {
      walk(abs)
      continue
    }
    if (!MDX.test(entry.name)) continue
    const before = readFileSync(abs, 'utf8')
    const after = before.replace(HALF_ESCAPED, '&lt;$1&gt;')
    if (after !== before) {
      fixes += (before.match(HALF_ESCAPED) ?? []).length
      writeFileSync(abs, after)
    }
    files++
  }
}

walk(API_DIR)
console.log(`fix-generated-mdx: ${files} generated pages scanned, ${fixes} half-escaped tag(s) completed → ${API_DIR}`)
