/**
 * The prefs storage law (add-settings-redesign §3.3, task 1.8 —
 * hardened in the R1 fix round): every preference is declared in
 * lib/prefs/registry.ts and read only through stores/prefs.ts. DIRECT
 * localStorage access for a registered key outside stores/prefs.ts is
 * forbidden, and so is direct /api/v1/me/prefs access — a second
 * storage dialect is how the app grew six prefs loaders and two
 * accidental sync classes (the audit's DESIGN §2.3).
 *
 * The scan (fix-round hardening — the old gate could be evaded):
 *  - a banned literal ANYWHERE in code (not just on the
 *    localStorage.*Item line — `const SPLIT_KEY = '…'` with the access
 *    elsewhere used to pass);
 *  - the /me/prefs endpoint outside the ONE store (the export/import
 *    sub-paths are the data-portability surface, not key access);
 *  - named deferrals list the live legacy readers that must SHRINK to
 *    nothing as they migrate — the gate is the tracker.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'

const SRC = join(import.meta.dirname, '..', 'src')

/** the engine + its documented exceptions */
const ALLOW = new Set([
  'src/stores/prefs.ts', // THE store — the one writer of buckets
  'src/composables/useTheme.ts', // the LIVE Allure mirror (registry note)
  'src/stores/navBadges.ts', // per-uid visit stamps (registry note: reader migrates later)
  'src/api/client.ts', // the bearer slot — a credential, never a pref
])

/** the banned literals: the bucket prefix, the owner/migration markers,
 *  and every legacy pref key (the split-width keys included since the
 *  fix round — their readers map them, so they ride the deferrals) */
const BANNED = [
  'testorama.prefs.v1',
  'testorama.theme',
  'tor-projects-view',
  'tor.compare-mode.',
  'testorama.lastProject',
  'tor.compare-split',
  'tor.case.listWidth',
  'tor.defects.listWidth',
  'tor.report.treeWidth',
]

/** named deferrals: file → legacy literals it may still carry. Every
 *  entry MUST shrink to nothing as its reader migrates — the gate is
 *  the tracker, not a pardon */
const DEFERRED: Record<string, readonly string[]> = {
  // the RATIO split reader swaps to split.compare in add-web-scale's
  // first slice (DESIGN §5) — its legacy key is not swept until then
  'src/views/TestRunCompareView.vue': ['tor.compare-split'],
  // the historical per-surface identifiers map onto registry entries
  // inside the composable (pure translation — no storage access); the
  // storage-key signature argument dies when these callers' zone is
  // next touched
  'src/composables/useSplitWidth.ts': [
    'tor.case.listWidth',
    'tor.defects.listWidth',
    'tor.report.treeWidth',
  ],
  'src/views/CasesView.vue': ['tor.case.listWidth'],
  'src/views/DefectsView.vue': ['tor.defects.listWidth'],
  'src/views/TestRunReportView.vue': ['tor.report.treeWidth'],
}

function walk(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walk(p))
    else if (/\.(vue|ts)$/.test(name)) out.push(p)
  }
  return out
}

/** code lines only: comment lines (//, /*, leading *) are stripped — a
 *  literal in a comment is never executed, so this opens no evasion
 *  (the access still needs a code line to live) */
function codeLines(text: string): Array<{ line: string; no: number }> {
  return text
    .split('\n')
    .map((line, i) => ({ line: line.trim(), no: i + 1 }))
    .filter(
      ({ line }) =>
        line !== '' && !line.startsWith('//') && !line.startsWith('/*') && !line.startsWith('*'),
    )
}

describe('the prefs storage law (registered keys live in ONE store)', () => {
  it('no banned storage literal outside stores/prefs.ts (anywhere on a code line, deferrals tracked)', () => {
    const offenders: string[] = []
    for (const file of walk(SRC)) {
      const rel = relative(join(SRC, '..'), file).split(sep).join('/')
      if (ALLOW.has(rel)) continue
      const deferred = DEFERRED[rel] ?? []
      for (const { line, no } of codeLines(readFileSync(file, 'utf8'))) {
        for (const lit of BANNED) {
          if (line.includes(lit) && !deferred.includes(lit)) {
            offenders.push(`${rel}:${no}: ${line}`)
            break
          }
        }
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('no direct /api/v1/me/prefs access outside stores/prefs.ts (§3.3 — the store owns the plane)', () => {
    const offenders: string[] = []
    for (const file of walk(SRC)) {
      const rel = relative(join(SRC, '..'), file).split(sep).join('/')
      if (ALLOW.has(rel)) continue
      for (const { line, no } of codeLines(readFileSync(file, 'utf8'))) {
        // the export/import sub-paths are the data-portability surface
        // (ConnectionDataSection), not registered-key access
        if (
          line.includes('/api/v1/me/prefs') &&
          !line.includes('/api/v1/me/prefs/export') &&
          !line.includes('/api/v1/me/prefs/import')
        ) {
          offenders.push(`${rel}:${no}: ${line}`)
        }
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('the registry declares the R1 call-site keys (the loaders all moved)', async () => {
    const { PREF_REGISTRY, ACCOUNT_PREF_KEYS } = await import('@/lib/prefs/registry')
    for (const key of [
      'theme',
      'density',
      'motion',
      'start_page',
      'testruns_view',
      'projects_view',
      'history_columns',
      'grouping_last',
      'compare_mode',
      'dashboards',
      'nav_collapsed',
      'split.report',
      'split.defects',
      'split.case',
      'split.compare',
      'navbadges.visits',
    ]) {
      expect(PREF_REGISTRY, `registry must declare key: ${key}`).toHaveProperty(key)
    }
    // the sync classes the design table rules: nav_collapsed and the
    // splits are DEVICE; the rest follow the account
    for (const key of ['theme', 'density', 'motion', 'start_page', 'testruns_view', 'projects_view', 'history_columns', 'grouping_last', 'compare_mode', 'dashboards']) {
      expect(ACCOUNT_PREF_KEYS, `${key} must be account-synced`).toContain(key)
    }
    expect(PREF_REGISTRY.nav_collapsed.sync).toBe('device')
    expect(PREF_REGISTRY['split.report'].sync).toBe('device')
  })
})
