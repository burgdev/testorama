/**
 * THE design-system law gate (add-design-system S2, DESIGN.md §4.3):
 * a source-scan ratchet in the house `buttonLaw.spec.ts` pattern —
 * vitest, not ESLint, because the laws are structural and the scan
 * needs no plugin code. Runs inside `just check` / `just check
 * committed-full` via the web vitest tier.
 *
 * THE RATCHET (review M5): each law has a KNOWN allowlist seeded with
 * today's violators, one JSON file per OWNING slice in
 * `web/tests/designLaw/known/<slice>.json` (round-3 review: never a
 * shared file — parallel lanes would collide). The test fails when a
 * file NOT on a list violates (no new drift from day one) AND when a
 * listed file no longer violates (it must leave the list — the lists
 * only shrink). Migration lanes delete entries; slice 7 asserts every
 * list empty.
 *
 * THE WAIVERS: a legitimate line carries
 * `design-law-ok L<n>: <reason of at least 12 chars>` on the same or
 * the previous line; the exact per-law count lives in the owning
 * slice's `"waivers"` key and must equal the real count in EITHER
 * direction — the spec file holds no totals.
 *
 * SEED MODE (dev only): `SEED_DESIGN_LAW=1` rewrites the known files
 * from the actual scan, mapping every violator to its zones.md
 * bucket. A violator with no bucket FAILS the seed — an ownerless
 * violation is a zones.md update, never a silent listing.
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync, writeFileSync, mkdirSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { join, relative } from 'node:path'
import { allureIcons } from '@allurereport/web-components/core'
import { LAW_IDS } from './designLaw/laws'
import { runLaw, violationsOf, waivedCountOf, type Files, type LawContext, type Violation } from './designLaw/scan'

const webRoot = join(import.meta.dirname, '..')

/** the icon laws' context: the pinned package's REAL icon ids — L24's
 *  raw-id arm bans every `line-*` / `solid-*` literal outside the
 *  registry (scan.ts stays a pure module; the package is imported here) */
const LAW_CTX: LawContext = { allureIconIds: Object.values(allureIcons) as readonly string[] }

/** the SHARED-TREE rule: other lanes' UNTRACKED WIP files are invisible
 *  to the committed tree this gate ultimately guards (the master lands
 *  by pathspec), so they stay out of the corpus — while THIS slice's
 *  own new files (untracked until the master lands them) stay IN, or
 *  the gate would never check them locally. On a git-archive extract
 *  (no .git — `just check committed-full`) everything present is
 *  tracked and everything is included. */
function trackedPlusS2Untracked(): { tracked: Set<string>; failed: boolean } {
  try {
    const out = execFileSync('git', ['ls-files', 'web/src', 'web/STYLEGUIDE.md', 'web/styleguide'], { cwd: join(webRoot, '..'), encoding: 'utf8' })
    return { tracked: new Set(out.split('\n').filter(Boolean)), failed: false }
  } catch {
    return { tracked: new Set(), failed: true }
  }
}

const S2_ZONE = (webPath: string): boolean => {
  const p = webPath.replace(/^web\//, '')
  return (
    p.startsWith('src/components/ui/') ||
    p.startsWith('src/views/StyleguideView.vue') ||
    p.startsWith('src/views/styleguide/') ||
    p.startsWith('src/composables/useLayerRouter.ts') ||
    p.startsWith('src/components/ToastStack.vue') ||
    p.startsWith('STYLEGUIDE.md') ||
    p.startsWith('styleguide/')
  )
}

/** the JS detector slice's own zone (openspec add-js-detector-runtime, Zone
 *  F: the authoring GUI): its NEW files are untracked until the master
 *  lands them by pathspec. The same shared-tree rule as S2's — this
 *  slice's own files stay IN the corpus, or the gate would never check
 *  them before the committed-tree run. */
const JS_DETECTOR_ZONE = (webPath: string): boolean => {
  const p = webPath.replace(/^web\//, '')
  return p.startsWith('src/components/detectors/') || p.startsWith('src/api/detectors.ts')
}

/** the corpus: everything under web/src (vue/ts/css) + the styleguide
 *  docs (L9's inventory checks their existence) */
function loadCorpus(): Files {
  const files: Files = new Map()
  const walk = (dir: string): void => {
    for (const name of readdirSync(dir)) {
      const full = join(dir, name)
      const st = statSync(full)
      if (st.isDirectory()) {
        walk(full)
        continue
      }
      if (/\.(vue|ts|css|md)$/.test(name)) {
        const rel = relative(webRoot, full)
        files.set(`web/${rel.split('\\').join('/')}`, readFileSync(full, 'utf8'))
      }
    }
  }
  walk(join(webRoot, 'src'))
  // the docs the inventory reads ( chapters + the index)
  try {
    files.set('web/STYLEGUIDE.md', readFileSync(join(webRoot, 'STYLEGUIDE.md'), 'utf8'))
    for (const name of readdirSync(join(webRoot, 'styleguide'))) {
      files.set(`web/styleguide/${name}`, readFileSync(join(webRoot, 'styleguide', name), 'utf8'))
    }
  } catch {
    /* chapters may not exist yet on a fresh slice — L9 reports them */
  }
  // the shared-tree rule (see trackedPlusS2Untracked): drop OTHER
  // lanes' untracked WIP; keep this slice's own new files
  const { tracked, failed } = trackedPlusS2Untracked()
  if (!failed) {
    for (const path of [...files.keys()]) {
      if (!tracked.has(path) && !S2_ZONE(path) && !JS_DETECTOR_ZONE(path)) {
        if (process.env.DEBUG_DESIGN_LAW) console.warn(`[design-law] skipping foreign untracked WIP: ${path}`)
        files.delete(path)
      }
    }
  }
  return files
}

/** the owning slices, in zones.md order — the seed maps each violator
 *  to exactly one bucket; anything else is a zone-map gap */
/** SETTINGS cohabits: add-settings-redesign's known/SETTINGS.json has
 *  its own schema (`zone`/`change`/`laws`) — the design-system keys
 *  live under a namespaced `designSystem` sub-object inside it, so
 *  neither change's gate ever rewrites the other's entries (zones.md
 *  lists the file in BOTH zones; the hand-over note). */
// S7 DONE: the slice files stay (all lists empty, the closeout block
// above pins it) as the record of who owed what — FROZEN (the §2.4
// shelf: useFocusTrap deleted, the generics relocated), SCALE
// (add-web-scale, landed), REPORT-OVERVIEW (fix-report-overview's
// status/**, promoted into ui/ by the relocation ruling)
const KNOWN_SLICES = ['S3', 'S-N', 'S-L', 'S4', 'S5', 'S6', 'S6b', 'SCALE', 'FROZEN', 'REPORT-OVERVIEW', 'SETTINGS', 'JS-DETECTORS'] as const
type Slice = (typeof KNOWN_SLICES)[number]

interface KnownFile {
  [law: string]: unknown
  waivers?: { [law: string]: number }
}

const knownDir = join(webRoot, 'tests', 'designLaw', 'known')

function loadKnown(): Map<Slice, KnownFile> {
  const map = new Map<Slice, KnownFile>()
  for (const slice of KNOWN_SLICES) {
    try {
      const parsed = JSON.parse(readFileSync(join(knownDir, `${slice}.json`), 'utf8')) as KnownFile & {
        designSystem?: KnownFile
      }
      map.set(slice, slice === 'SETTINGS' ? (parsed.designSystem ?? {}) : parsed)
    } catch {
      map.set(slice, {})
    }
  }
  return map
}

/** zones.md's bucket map, as path predicates (web/-prefixed) */
function bucketOf(file: string): Slice | 'S2' | null {
  const p = file.replace(/^web\//, '')
  const has = (x: string) => p.startsWith(x)
  if (p.startsWith('src/components/report/ResultsTreeSidebar.vue') || p.startsWith('src/components/report/TreeNodeRow.vue')) return 'SCALE'
  if (
    has('src/components/settings/') || has('src/components/preferences/') ||
    p.startsWith('src/views/SettingsView.vue') || p.startsWith('src/views/PreferencesView.vue') ||
    p.startsWith('src/stores/prefs.ts') || p.startsWith('src/stores/auth.ts') || p.startsWith('src/stores/historyPrefs.ts') ||
    has('src/lib/prefs/') || p.startsWith('src/lib/settingsIndex.ts') || p.startsWith('src/composables/useUserPref.ts') ||
    p.startsWith('src/composables/useSplitWidth.ts') || p.startsWith('src/stores/dashboards.ts')
  ) return 'SETTINGS'
  // S2's own zone: clean by construction — a violation here is a bug in
  // the slice, never a listing
  if (
    has('src/components/ui/') || p.startsWith('src/views/StyleguideView.vue') || has('src/views/styleguide/') ||
    p.startsWith('src/composables/useLayerRouter.ts') || p.startsWith('src/components/ToastStack.vue') ||
    p.startsWith('src/styles/base.css') || p.startsWith('STYLEGUIDE.md') || has('styleguide/')
  ) return 'S2'
  // S3
  if (
    has('src/components/entity/') || p.startsWith('src/components/ui/TorEntityId.vue') ||
    p.startsWith('src/components/report/DefectTooltip.vue') || p.startsWith('src/components/report/ComposedResultDetail.vue')
  ) return 'S3'
  // S-N
  if (
    /^src\/components\/ui\/(TorDialog|TorSheet|TorFullscreen|TorZenPill|layers|keys)\.(vue|ts)$/.test(p) ||
    /^src\/composables\/(useZen|useSelectionRoute|useOverlayRoute)\.ts$/.test(p) ||
    p.startsWith('src/lib/chromeFlags.ts') || p.startsWith('src/App.vue') || p.startsWith('src/router/routes.ts')
  ) return 'S-N'
  // S-L
  if (
    p.startsWith('src/composables/useLiveList.ts') || p.startsWith('src/composables/useLiveEntity.ts') ||
    /^src\/components\/ui\/(TorNewItemsPill|TorLiveDot)\.vue$/.test(p) ||
    p.startsWith('src/components/ToastStack.vue') ||
    p.startsWith('src/components/RefreshStaleNote.vue') || p.startsWith('src/stores/live.ts') || p.startsWith('src/stores/toast.ts')
  ) return 'S-L'
  // S4
  if (has('src/components/defects/') || p.startsWith('src/views/DefectsView.vue') || p.startsWith('src/composables/useDefectsRoute.ts') || p.startsWith('src/composables/useRegistryBulk.ts')) return 'S4'
  // S5
  if (
    /^src\/components\/(TestRunCard|TestRunTable|Metric[\w]*)\.vue$/.test(p) ||
    has('src/components/runs/') || has('src/components/cases/') || has('src/components/case/') ||
    has('src/components/milestones/') || has('src/components/analytics/') || has('src/components/markdown/') ||
    p.startsWith('src/lib/markdown/') || // the markdown family's lib half (S2 fix round: renderer.ts had NO bucket — its legacy "alert(1)" comment trips L18's regex and needs a list)

    p.startsWith('src/views/TestRunsView.vue') || p.startsWith('src/views/Case') || p.startsWith('src/views/MilestonesView.vue')
  ) return 'S5'
  // S6
  if (
    has('src/components/report/') || p.startsWith('src/views/TestRunReportView.vue') ||
    p.startsWith('src/views/TestRunCompareView.vue') || p.startsWith('src/views/Compare') ||
    p.startsWith('src/views/ReportCompareView.vue') || p.startsWith('src/views/ReportExternalView.vue') ||
    p.startsWith('src/views/ReportRedirectView.vue') || p.startsWith('src/views/BareAttachmentView.vue') ||
    p.startsWith('src/lib/reportHash.ts') || p.startsWith('src/styles/detail-chrome.css')
  ) return 'S6'
  // S6b
  if (
    has('src/components/filter/') || has('src/components/nav/') || has('src/components/dashboards/') ||
    p.startsWith('src/components/ToolbarMore.vue') || p.startsWith('src/components/FilterHelpDialog.vue') ||
    p.startsWith('src/components/ThemeToggle.vue') || p.startsWith('src/views/Dashboard') ||
    p.startsWith('src/views/StorageView.vue') || p.startsWith('src/views/SpaceView.vue') ||
    p.startsWith('src/views/AppLanding.vue') || p.startsWith('src/views/LoginView.vue') ||
    p.startsWith('src/views/NotFoundView.vue') || p.startsWith('src/views/ProjectHomeRedirect.vue') ||
    p.startsWith('src/views/ProjectSpaceRedirect.vue') || p.startsWith('src/composables/useDashboardDraft.ts')
  ) return 'S6b'
  // the JS detector authoring GUI (add-js-detector-runtime, Zone F): born
  // clean — its known file holds empty lists and the closeout pins them
  if (has('src/components/detectors/') || p.startsWith('src/api/detectors.ts')) return 'JS-DETECTORS'
  return null
}

const corpus = loadCorpus()
const known = loadKnown()
const SEED = process.env.SEED_DESIGN_LAW === '1'

/** THE AUDIT-CLUSTER-2 DEBT RECORD (fix-audit-cluster-2): the
 *  L21/L22 scans (the muted-on-fill law, the text-opacity ban) run
 *  CORPUS-WIDE — the law is the law — but the zones this change
 *  did not own keep their pre-existing violations, LISTED on the
 *  owning slices' known files (the ratchet's designed mechanism:
 *  shrink-only, the owning zone's lane burns them down). This change
 *  fixed every in-zone site (compare/, settings/, preferences/,
 *  filter/TorGroupByPicker, CasesView, the report header's own
 *  chips); the map below is the exact out-of-zone remainder. */
const AUDIT_CLUSTER2_DEBT: Partial<Record<Slice, Partial<Record<'L21' | 'L22', string[]>>>> = {
  S4: {
    L21: [
      'web/src/components/defects/CustomRuleControls.vue',
      'web/src/components/defects/ResultDefectLinks.vue',
      'web/src/components/defects/tabs/SignatureTab.vue',
    ],
  },
  S5: {
    L21: [
      'web/src/components/cases/CaseDescriptionCard.vue',
      'web/src/views/TestRunsView.vue',
    ],
    L22: [
      'web/src/components/markdown/torMarkdown.css',
    ],
  },
  S6: {
    L21: [
      'web/src/components/report/ComposedResultDetail.vue',
      'web/src/components/report/RunSwitcher.vue',
      'web/src/components/report/StepRows.vue',
    ],
  },
  S6b: {
    L21: [
      'web/src/components/dashboards/BoardBareHeader.vue',
      'web/src/components/dashboards/DashboardFilterBar.vue',
      'web/src/components/dashboards/DashboardTabs.vue',
      'web/src/components/filter/TorFilter.vue',
      'web/src/components/filter/TorFilterLane.vue',
      'web/src/components/filter/TorFilterPicker.vue',
    ],
    L22: [
      'web/src/components/filter/TorFilter.vue',
      'web/src/components/filter/TorFilterLane.vue',
    ],
  },
}

/** THE S7 CLOSEOUT (task 7.3): the migration is DONE — every known
 *  list is empty and stays empty, EXCEPT the audit-cluster-2 debt
 *  recorded above (L21/L22, shrink-only). The ratchet still runs
 *  (any new violator fails with no list to land on); this block pins
 *  the end state so a regression back into listing cannot slip
 *  through a quiet seed. WAIVERS are exempt: they are rulings (inline
 *  `design-law-ok` markers), not migration debt — their exactness is
 *  asserted per-law above (the anchored-overlay ruling, DESIGN §8.9,
 *  is the one standing waiver: S6b's L4). */
describe('the S7 closeout — the ratchets are empty and stay empty', () => {
  for (const slice of KNOWN_SLICES) {
    it(`${slice}: every known list is empty or the recorded audit-cluster-2 debt`, () => {
      const lists = known.get(slice) ?? {}
      const allowed = AUDIT_CLUSTER2_DEBT[slice] ?? {}
      const nonEmpty = Object.entries(lists)
        .filter(([law, v]) => law !== 'waivers' && Array.isArray(v) && v.length > 0)
        .map(([law, v]) => {
          const allowedList = (allowed as Record<string, string[]>)[law]
          if (allowedList && JSON.stringify([...(v as string[])].sort()) === JSON.stringify([...allowedList].sort())) return null
          return `${law}: ${(v as string[]).join(', ')}`
        })
        .filter((x): x is string => x !== null)
      expect(nonEmpty, `${slice} still lists design-system debt beyond the audit-cluster-2 record:\n${nonEmpty.join('\n')}`).toEqual([])
    })
  }

  it('the audit-cluster-2 debt record matches the seeded lists exactly (no silent growth)', () => {
    const slices = Object.keys(AUDIT_CLUSTER2_DEBT) as (keyof typeof AUDIT_CLUSTER2_DEBT & Slice)[]
    for (const slice of slices) {
      const laws = AUDIT_CLUSTER2_DEBT[slice]
      if (!laws) continue
      for (const law of ['L21', 'L22'] as const) {
        const files = laws[law]
        if (!files) continue
        const listed = (known.get(slice)?.[law] as string[] | undefined) ?? []
        expect([...listed].sort(), `${slice} ${law}`).toEqual([...files].sort())
      }
    }
  })

  it('the standing waivers are exactly the recorded rulings (S6b L4: the anchored overlay)', () => {
    const allWaivers: string[] = []
    for (const slice of KNOWN_SLICES) {
      for (const [law, n] of Object.entries(known.get(slice)?.waivers ?? {})) {
        if (typeof n === 'number' && n > 0) allWaivers.push(`${slice} ${law}=${n}`)
      }
    }
    expect(allWaivers).toEqual(['S6b L4=1'])
  })
})

describe('the design-system law ratchet (L1–L25, §4.3)', () => {
  for (const law of LAW_IDS) {
    it(`${law}: the known lists are exactly the violators (shrink-only)`, () => {
      const actual = violationsOf(law, corpus, LAW_CTX)
      const expected = new Map<string, number>()
      for (const slice of KNOWN_SLICES) {
        const list = known.get(slice)?.[law]
        if (Array.isArray(list)) for (const f of list) expected.set(f, (expected.get(f) ?? 0) + 1)
      }
      const actualFiles = [...actual.keys()].sort()
      const expectedFiles = [...expected.keys()].sort()
      // no NEW drift: every violator is listed
      const unlisted = actualFiles.filter((f) => !expected.has(f))
      // the lists only shrink: every listed file still violates
      const stale = expectedFiles.filter((f) => !actual.has(f))
      if (unlisted.length || stale.length) {
        throw new Error(
          [
            `${law} ratchet mismatch:`,
            unlisted.length ? `  NOT on a known list (add the fix or the owning slice's list — SEED_DESIGN_LAW=1 re-seeds):\n${unlisted.map((f) => `    ${f}`).join('\n')}` : '',
            stale.length ? `  listed but no longer violating (must LEAVE the list):\n${stale.map((f) => `    ${f}`).join('\n')}` : '',
          ]
            .filter(Boolean)
            .join('\n'),
        )
      }
    })

    it(`${law}: the waiver counts are exact (summed per slice, both directions)`, () => {
      const real = waivedCountOf(law, corpus, LAW_CTX)
      let summed = 0
      for (const slice of KNOWN_SLICES) {
        const w = known.get(slice)?.waivers?.[law]
        if (typeof w === 'number') summed += w
      }
      expect(summed, `${law} waiver total (summed from known/*.json) must equal the real waived count`).toBe(real)
    })
  }

  it('the corpus is non-empty and the laws all ran', () => {
    expect(corpus.size).toBeGreaterThan(300)
    for (const law of LAW_IDS) expect(() => runLaw(law, corpus, true, LAW_CTX)).not.toThrow()
  })
})

describe('SEED MODE — rewrite the known lists from the actual scan', () => {
  it.skipIf(!SEED)('seeds known/*.json; a violator with no bucket fails the seed', () => {
    const next = new Map<Slice, KnownFile>(KNOWN_SLICES.map((s) => [s, { waivers: {} }]))
    for (const law of LAW_IDS) {
      const actual = violationsOf(law, corpus, LAW_CTX)
      for (const slice of KNOWN_SLICES) (next.get(slice)! as Record<string, string[]>)[law] = []
      for (const [file, list] of actual) {
        const bucket = bucketOf(file)
        if (bucket === null) {
          throw new Error(
            `violation in a file with NO zones.md bucket — re-home it by a zones.md spec update, never list it silently:\n  ${law} ${file}:${list[0]!.line}`,
          )
        }
        if (bucket === 'S2') {
          throw new Error(`violation inside S2's own zone (fix it in this slice, never list it):\n  ${law} ${file}:${list[0]!.line}`)
        }
        ;(next.get(bucket)! as Record<string, string[]>)[law]!.push(file)
      }
      const waived = waivedCountOf(law, corpus, LAW_CTX)
      if (waived > 0) {
        // waivers belong to the slice of the file carrying them (all
        // current waivers live in phase-E files; a foundation waiver
        // re-homes when it appears)
        const perSlice = new Map<Slice, number>()
        for (const slice of KNOWN_SLICES) perSlice.set(slice, 0)
        for (const v of runLaw(law, corpus, false, LAW_CTX)) {
          if (!runLaw(law, corpus, true, LAW_CTX).some((x: Violation) => x.file === v.file && x.line === v.line)) {
            const bucket = bucketOf(v.file)
            if (bucket !== null && bucket !== 'S2' && bucket !== 'SCALE' && bucket !== 'SETTINGS') {
              perSlice.set(bucket, (perSlice.get(bucket) ?? 0) + 1)
            }
          }
        }
        for (const [slice, n] of perSlice) {
          if (n > 0) (next.get(slice)!.waivers as Record<string, number>)[law] = n
        }
      }
    }
    for (const slice of KNOWN_SLICES) {
      for (const law of LAW_IDS) {
        const list = (next.get(slice) as Record<string, string[]>)[law]
        if (list) list.sort()
      }
      mkdirSync(knownDir, { recursive: true })
      if (slice === 'SETTINGS') {
        // MERGE under the namespaced key: the file's foreign schema
        // entries survive untouched
        const path = join(knownDir, 'SETTINGS.json')
        let existing: Record<string, unknown> = {}
        try {
          existing = JSON.parse(readFileSync(path, 'utf8')) as Record<string, unknown>
        } catch {
          /* absent — create fresh */
        }
        existing.designSystem = next.get(slice)
        writeFileSync(path, `${JSON.stringify(existing, null, 2)}\n`)
      } else {
        writeFileSync(join(knownDir, `${slice}.json`), `${JSON.stringify(next.get(slice), null, 2)}\n`)
      }
    }
  })
})
