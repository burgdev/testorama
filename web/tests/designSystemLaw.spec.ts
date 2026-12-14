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
 *
 * THE ANATOMY LAWS (add-ui-page-anatomy, L26 to L36): a separate block
 * BESIDE the ratchet, never inside it (the loop iterates LAW_IDS alone,
 * and SEED writes nothing for them). They scan the reach of the views
 * listed in designLaw/migratedViews.ts and assert zero violations and
 * zero waivers per law, with no known list to land on; a growth check
 * reads the base's list (skipped, never green, where the base cannot be
 * read or holds no list); the closeout pins that no known file carries
 * an anatomy entry and ASSERTS, since task 5 (2026-12-04), that the two
 * lists equal the set of page views: a view in neither list fails.
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync, writeFileSync, mkdirSync, existsSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { join, relative } from 'node:path'
import { allureIcons } from '@allurereport/web-components/core'
import { ANATOMY_LAW_IDS, LAW_IDS } from './designLaw/laws'
import { ANATOMY_EXEMPT, KEPT_FILES, L28_LICENSED_FILES, MIGRATED_VIEWS } from './designLaw/migratedViews'
import { runLaw, violationsOf, waivedCountOf, reachOf, missingSince, closeoutGaps, migratedPaths, l21CrossFilePlacementsWithCounts, type Files, type LawContext, type Violation } from './designLaw/scan'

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

/** THE S7 CLOSEOUT (task 7.3): the migration is DONE — every known
 *  list is empty and stays empty. The audit-cluster-2 debt (L21/L22
 *  once listed on the owning slices' files, shrink-only) is CLOSED by
 *  fix-web-followups: every real site fixed at its rule, the four
 *  misreads resolved by the true spelling or by the grammar (G1, G2),
 *  and the record that allowed it deleted with its exactness test. The
 *  ratchet still runs (any new violator fails with no list to land
 *  on); this block pins the end state so a regression back into
 *  listing cannot slip through a quiet seed. WAIVERS are exempt: they
 *  are rulings (inline
 *  `design-law-ok` markers), not migration debt — their exactness is
 *  asserted per-law above. NO waiver stands: the filter card's local
 *  outside-tap close (S6b's L4, DESIGN §8.9) retired with its routing
 *  onto the popover engine (fix-run-view-filter-card-clipped). */
describe('the S7 closeout — the ratchets are empty and stay empty', () => {
  for (const slice of KNOWN_SLICES) {
    it(`${slice}: every known list is empty`, () => {
      const lists = known.get(slice) ?? {}
      const nonEmpty = Object.entries(lists)
        .filter(([law, v]) => law !== 'waivers' && Array.isArray(v) && v.length > 0)
        .map(([law, v]) => `${law}: ${(v as string[]).join(', ')}`)
      expect(nonEmpty, `${slice} still lists design-system debt:\n${nonEmpty.join('\n')}`).toEqual([])
    })
  }

  it('no waiver stands: the recorded list is empty', () => {
    const allWaivers: string[] = []
    for (const slice of KNOWN_SLICES) {
      for (const [law, n] of Object.entries(known.get(slice)?.waivers ?? {})) {
        if (typeof n === 'number' && n > 0) allWaivers.push(`${slice} ${law}=${n}`)
      }
    }
    expect(allWaivers).toEqual([])
  })
})

describe('the design-system law ratchet (L1–L25, L37 to L39, §4.3)', () => {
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

  it("L39 (fix-phone-tier-report-and-picker-defects, G8): the corpus reads ZERO — no text outside a block in any .vue under web/src (the law of a file's own shape) — and its known lists and waivers are empty; the SELF-CHECK leg: the same scan over the tree's file with its rule put back after the last </style> reds naming file and line", () => {
    // THE BEFORE-RED on the spec's tip named the two files and their lines:
    // web/src/components/report/ComposedResultDetail.vue:3927 (.tags-below, dead
    // since 9628e6c6) and web/src/components/settings/FilterGroupsEditor.vue:582
    // (nine rules, dead since 20e93fa8). The move is the remedy; the lists stay empty.
    const raw = runLaw('L39', corpus, false, LAW_CTX) // the RAW scan: no waiver to hide behind either
    expect(raw.map((v) => `${v.file}:${v.line}`), 'L39: no rule, no text, outside a style block (the remedy is the move)').toEqual([])
    for (const slice of KNOWN_SLICES) {
      expect(known.get(slice)?.L39 ?? [], `${slice}.json carries no L39 list entry`).toEqual([])
      expect(known.get(slice)?.waivers?.L39 ?? 0, `${slice}.json carries no L39 waiver`).toBe(0)
    }
    // THE SELF-CHECK LEG: the scan is not vacuous — over the tree's own file
    // with the dead rule put back where it lived (after the last </style>,
    // the tip's shape), the same law reds naming the file and the text's
    // first line; and over the same rule INSIDE the block it passes
    const file = 'web/src/components/report/ComposedResultDetail.vue'
    const content = corpus.get(file)
    expect(content, `${file} is in the corpus`).toBeTypeOf('string')
    const lastClose = content!.lastIndexOf('</style>')
    expect(lastClose, `${file} carries a style block`).toBeGreaterThan(0)
    const outside = `${content!}\n\n/* tags below the title (a comment is not text) */\n.tags-below {\n  display: flex;\n}\n`
    const red = runLaw('L39', new Map([[file, outside]]), false, LAW_CTX)
    const expectLine = content!.split('\n').length + 3 // the blank, the comment, then the rule
    expect(red.map((v) => `${v.file}:${v.line}`)).toEqual([`${file}:${expectLine}`])
    expect(red[0]!.text).toContain('.tags-below {')
    expect(red[0]!.text).toContain('text outside every block')
    const moved = `${content!.slice(0, lastClose)}\n.tags-below {\n  display: flex;\n}\n${content!.slice(lastClose)}`
    expect(runLaw('L39', new Map([[file, moved]]), false, LAW_CTX)).toEqual([])
    // every .vue of the corpus is read: the law is corpus-wide over the files the gate holds
    const vues = [...corpus.keys()].filter((f) => f.startsWith('web/src/') && f.endsWith('.vue'))
    expect(vues.length).toBeGreaterThan(200)
    expect(runLaw('L39', new Map(vues.map((f) => [f, corpus.get(f)!])), false, LAW_CTX)).toEqual([])
  })

  it('L21 (fix-contrast-gate-mechanics, G4, K6 and F1 cost bound): the widened scan reads ZERO on the corpus; the cross-file arm finds exactly four at-rest TorEntityId placements, each withdrawn through its host step-up, and blanks/parses each .vue file at most once', () => {
    expect(runLaw('L21', corpus, true, LAW_CTX)).toEqual([])
    const vueCount = [...corpus.keys()].filter((f) => f.startsWith('web/src/') && f.endsWith('.vue')).length
    const { entries, counts } = l21CrossFilePlacementsWithCounts(corpus)
    expect(counts.blankComments, 'G7 F1: blankComments at most once per .vue file').toBeLessThanOrEqual(vueCount)
    expect(counts.templateTree, 'G7 F1: templateTree at most once per .vue file').toBeLessThanOrEqual(vueCount)
    expect(counts.vueComponentImports, 'G7 F1: vueComponentImports at most once per .vue file').toBeLessThanOrEqual(vueCount)
    expect(counts.styleBlocks, 'G7 F1: styleBlocks gated in both passes (far below Pass 1 + Pass 2 over all .vue files)').toBeLessThan(vueCount)
    expect(entries, 'exactly four at-rest cross-file placements on the tree').toHaveLength(4)
    const summary = entries
      .map((e) => ({
        parent: e.parent,
        child: e.child,
        rule: e.rule,
        fills: e.placements.map((p) => p.fill),
        allWithdrawn: e.placements.length > 0 && e.placements.every((p) => p.withdrawn),
        violates: e.violates,
      }))
      .sort((a, b) => `${a.parent}:${a.fills.join(',')}`.localeCompare(`${b.parent}:${b.fills.join(',')}`))
    expect(summary).toEqual([
      {
        parent: 'web/src/components/defects/ResultDefectLinks.vue',
        child: 'web/src/components/ui/TorEntityId.vue',
        rule: '.tor-eid',
        fills: ['.rdl-cand.active'],
        allWithdrawn: true,
        violates: false,
      },
      {
        parent: 'web/src/components/defects/ResultDefectLinks.vue',
        child: 'web/src/components/ui/TorEntityId.vue',
        rule: '.tor-eid',
        fills: ['.rdl-primary'],
        allWithdrawn: true,
        violates: false,
      },
      {
        parent: 'web/src/components/report/ResultDefectsTab.vue',
        child: 'web/src/components/ui/TorEntityId.vue',
        rule: '.tor-eid',
        fills: ['.rdt-row.sel'],
        allWithdrawn: true,
        violates: false,
      },
      {
        parent: 'web/src/components/report/ResultDefectsTab.vue',
        child: 'web/src/components/ui/TorEntityId.vue',
        rule: '.tor-eid',
        fills: ['.rdt-row.sel'],
        allWithdrawn: true,
        violates: false,
      },
    ])
  })

  it('L21 (fix-compare-shell-contrast, O3): 7a narrowed own-background reads ZERO on the corpus with all 12 known lists empty and 0 waivers; in-memory self-checks flag CompareModeView .cmv-setbase and ParamVariantTable .pvt-setbase when their target step-up is dropped', () => {
    expect(runLaw('L21', corpus, true, LAW_CTX)).toEqual([])
    expect(waivedCountOf('L21', corpus, LAW_CTX)).toBe(0)
    expect(KNOWN_SLICES).toHaveLength(12)
    for (const slice of KNOWN_SLICES) {
      const file = known.get(slice) ?? {}
      for (const [law, list] of Object.entries(file)) {
        if (law === 'waivers') continue
        expect(list, `${slice}.json ${law} must stay empty`).toEqual([])
      }
      for (const [law, count] of Object.entries(file.waivers ?? {})) {
        expect(count, `${slice}.json waivers.${law} must stay 0`).toBe(0)
      }
    }

    // self-check 1: dropping `.cmv-hist-row.target .cmv-setbase` from CompareModeView.vue reads 1 hit
    const cmvPath = 'web/src/views/CompareModeView.vue'
    const cmvOrig = corpus.get(cmvPath)
    expect(cmvOrig, `${cmvPath} in corpus`).toBeDefined()
    const cmvDropRe = /\.cmv-hist-row\.target \.cmv-setbase\s*\{[^}]*\}/
    expect(cmvDropRe.test(cmvOrig!), 'CompareModeView.vue declares .cmv-hist-row.target .cmv-setbase').toBe(true)
    const cmvMut = new Map(corpus)
    cmvMut.set(cmvPath, cmvOrig!.replace(cmvDropRe, ''))
    const cmvHits = runLaw('L21', cmvMut, true, LAW_CTX)
    expect(cmvHits, 'dropping .cmv-hist-row.target .cmv-setbase must flag exactly 1 L21 hit').toHaveLength(1)
    expect(cmvHits[0]!.file).toBe(cmvPath)
    expect(cmvHits[0]!.text).toContain('.cmv-setbase')

    // self-check 2: dropping `.pvt-row.target .pvt-setbase` from ParamVariantTable.vue reads 1 hit
    const pvtPath = 'web/src/components/report/compare/ParamVariantTable.vue'
    const pvtOrig = corpus.get(pvtPath)
    expect(pvtOrig, `${pvtPath} in corpus`).toBeDefined()
    const pvtDropRe = /\.pvt-row\.target \.pvt-setbase\s*\{[^}]*\}/
    expect(pvtDropRe.test(pvtOrig!), 'ParamVariantTable.vue declares .pvt-row.target .pvt-setbase').toBe(true)
    const pvtMut = new Map(corpus)
    pvtMut.set(pvtPath, pvtOrig!.replace(pvtDropRe, ''))
    const pvtHits = runLaw('L21', pvtMut, true, LAW_CTX)
    expect(pvtHits, 'dropping .pvt-row.target .pvt-setbase must flag exactly 1 L21 hit').toHaveLength(1)
    expect(pvtHits[0]!.file).toBe(pvtPath)
    expect(pvtHits[0]!.text).toContain('.pvt-setbase')
  })

  it('L38 (fix-a11y-floors-and-popovers, P7): the corpus reads ZERO, TorPopover.vue is the one file under web/src with an <NPopover tag, and its known lists and waivers are empty', () => {
    expect(runLaw('L38', corpus, false, LAW_CTX)).toEqual([]) // the RAW scan: no waiver to hide behind either
    const withTag = [...corpus].filter(([, content]) => /<(?:NPopover|n-popover)\b/.test(content)).map(([f]) => f)
    expect(withTag).toEqual(['web/src/components/ui/TorPopover.vue'])
    for (const slice of KNOWN_SLICES) {
      expect(known.get(slice)?.L38 ?? [], `${slice}.json carries no L38 list entry`).toEqual([])
      expect(known.get(slice)?.waivers?.L38 ?? 0, `${slice}.json carries no L38 waiver`).toBe(0)
    }
  })
})

/** a line printed in EVERY run, whatever the reporter: vitest 4 hides the
 *  console output of passing tests and shows neither a skip's note nor an
 *  annotation under the default reporter (probed on 4.1.12), and a gate's
 *  skips and open tasks must be read where the gate runs. */
const say = (line: string): void => {
  process.stderr.write(`${line}\n`)
}

/** THE GROWTH CHECK (add-ui-page-anatomy, design 3): MIGRATED_VIEWS only
 *  grows. The base is the branch the lanes land on: `@{u}` when set, else
 *  the constant below. The reason for the constant: never `origin/main`,
 *  which sits at the Initial commit (a1ec62be), 1450 commits behind this
 *  branch when the spec was written, a base where migratedViews.ts does
 *  not exist, so a read there throws and the check would print skipped
 *  for the change's whole life (the re-review, item 1). */
const GROWTH_BASE_FALLBACK = 'origin/design-testorama-allure-architecture'
const GROWTH_LIST_PATH = 'web/tests/designLaw/migratedViews.ts'

/** what ONE `git show <base>:<path>` says when it fails: the ref itself
 *  is unreadable (a shallow clone, the `git archive` of task 6), or the
 *  ref reads but the path is absent at it (P's own base: it predates
 *  the file). Told apart by git's own words, so the skip names its cause. */
const BASE_UNREADABLE = null
const LIST_ABSENT = ''

/** the base text's reader: ONE `git show <base>:<path>`; BASE_UNREADABLE
 *  when the ref cannot be read, LIST_ABSENT when the path is not at it.
 *  Injected, so the verdicts are unit-tested without git
 *  (trackedPlusS2Untracked is not reused: its cwd is hard-wired to the
 *  repo, and it lists files). */
type BaseReader = (base: string, path: string) => string | null
const gitShow: BaseReader = (base, path) => {
  try {
    return execFileSync('git', ['show', `${base}:${path}`], {
      cwd: join(webRoot, '..'),
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    })
  } catch (err) {
    const stderr = String((err as { stderr?: unknown }).stderr ?? '')
    // git's own words: a path missing at a readable ref (either wording),
    // anything else an unreadable ref
    return /does not exist in |exists on disk, but not in /.test(stderr) ? LIST_ABSENT : BASE_UNREADABLE
  }
}

/** the upstream of the checked-out branch, or null (a detached clone, CI) */
function upstreamRef(): string | null {
  try {
    const out = execFileSync('git', ['rev-parse', '--abbrev-ref', '--symbolic-full-name', '@{u}'], {
      cwd: join(webRoot, '..'),
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim()
    return out && !out.includes('@{u}') && !out.startsWith('HEAD') ? out : null
  } catch {
    return null
  }
}

type GrowthVerdict =
  | { kind: 'pass'; base: string }
  | { kind: 'skip'; base: string; why: string }
  | { kind: 'fail'; base: string; missing: string[] }

/** the verdict from the base text and the working text: the pure comparison
 *  (missingSince) and the two skips, nothing else */
function growthVerdict(read: BaseReader, base: string, workingText: string): GrowthVerdict {
  const baseText = read(base, GROWTH_LIST_PATH)
  if (baseText === BASE_UNREADABLE) {
    return { kind: 'skip', base, why: `the base cannot be read (git show ${base}:${GROWTH_LIST_PATH} failed on the ref: a shallow clone, or the ref is absent)` }
  }
  if (baseText === LIST_ABSENT || migratedPaths(baseText) === null) {
    return { kind: 'skip', base, why: `the list is absent at the base (${GROWTH_LIST_PATH} declares no MIGRATED_VIEWS there: the base predates the list)` }
  }
  // the gone path's file on the working tree tells a rename from a swap (missingSince)
  const missing = missingSince(baseText, workingText, (p) => existsSync(join(webRoot, '..', p))) ?? []
  return missing.length ? { kind: 'fail', base, missing } : { kind: 'pass', base }
}

/** the page views (design 3's closeout set): every web/src/views/*.vue file
 *  plus every routed component outside views/, DERIVED from routes.ts's
 *  imports rather than named */
function pageViews(): { views: string[]; routed: string[] } {
  const views = readdirSync(join(webRoot, 'src', 'views'))
    .filter((name) => name.endsWith('.vue'))
    .map((name) => `web/src/views/${name}`)
    .sort()
  const routes = readFileSync(join(webRoot, 'src', 'router', 'routes.ts'), 'utf8')
  const routed = [...new Set([...routes.matchAll(/import\(\s*['"]@(\/(?!views)[^'"]+)['"]\s*\)/g)].map((m) => `web/src${m[1]}`))].sort()
  return { views, routed }
}

describe('the anatomy laws, scoped to the migrated views (L26 to L36)', () => {
  const zonesMd = readFileSync(join(webRoot, '..', 'openspec/changes/archive/2026-11-24-add-design-system/zones.md'), 'utf8')
  /** the reach corpus: reachOf(MIGRATED_VIEWS, zones.md) minus KEPT_FILES
   *  (reachOf applies the ui/ exception and the kept files itself) */
  const reach = reachOf(MIGRATED_VIEWS, zonesMd, KEPT_FILES)
  const anatomyFiles: Files = new Map([...corpus].filter(([path]) => reach.inReach(path)))
  const ANATOMY_CTX: LawContext = { anatomy: { views: MIGRATED_VIEWS, inReachOf: reach.inReachOf } }

  it('the registries: ANATOMY_LAW_IDS is L26 to L36, LAW_IDS is L1 to L25, L37 (the filled primary\'s ring), L38 (the one popover engine) and L39 (no rule outside a style block), both numbered after the anatomy took L26 to L36, and the two never meet', () => {
    expect(ANATOMY_LAW_IDS).toEqual(['L26', 'L27', 'L28', 'L29', 'L30', 'L31', 'L32', 'L33', 'L34', 'L35', 'L36'])
    expect(LAW_IDS).toEqual([...Array.from({ length: 25 }, (_, i) => `L${i + 1}`), 'L37', 'L38', 'L39'])
  })

  it('the reach is whole: every listed view has a zones.md block, and every rows file exists and sits in its view\'s reach', () => {
    const noZone = MIGRATED_VIEWS.filter((v) => reach.zoneOf(v) === null).map((v) => v.path)
    expect(noZone, 'listed views that no zones.md block names (the orphan rule: a zones.md update, never a silently narrow reach)').toEqual([])
    const badRows = MIGRATED_VIEWS.flatMap((v) =>
      v.rows.filter((r) => !corpus.has(r) || !reach.inReachOf(v, r)).map((r) => `${v.path} names rows file ${r}`),
    )
    expect(badRows, 'rows files that do not exist, or sit outside their view\'s reach').toEqual([])
    say(
      `[design-law] the anatomy's reach: ${MIGRATED_VIEWS.map((v) => `${v.path.split('/').pop()} (zone ${reach.zoneOf(v)})`).join(', ')}; ${anatomyFiles.size} file(s) read by L26 to L36`,
    )
  })

  for (const law of ANATOMY_LAW_IDS) {
    it(`${law}: the reach of the migrated views holds no violation (no list to land on)`, () => {
      const hits = runLaw(law, anatomyFiles, true, ANATOMY_CTX)
      if (hits.length) {
        throw new Error(
          [
            `${law}: ${hits.length} violation(s) in the reach of ${MIGRATED_VIEWS.map((v) => v.path).join(', ')} (the anatomy laws take no known entries and no waivers: fix the file, or its lane's task names it):`,
            ...hits.map((h) => `    ${h.file}:${h.line}  ${h.text}`),
          ].join('\n'),
        )
      }
    })

    it(`${law}: no waiver (the count is exactly zero; a design-law-ok comment fails by construction)`, () => {
      expect(
        waivedCountOf(law, anatomyFiles, ANATOMY_CTX),
        `${law}: a design-law-ok marker in the reach waives a violation, which the anatomy laws forbid`,
      ).toBe(0)
    })
  }

  it('a PENDING licence still earns its keep: its file holds the loose TorFilter the entry defers (the day its lane wraps it, the entry goes)', () => {
    // the licence is by path, so the law reads the file's content under a
    // path no licence names: the same grammar on the same lines, raw (the
    // reach skips a licensed file whole, so a waiver inside it is never
    // counted, and none may stand in for the filter the entry is for)
    const pending = L28_LICENSED_FILES.filter((x) => /^PENDING\b/.test(x.reason))
    const spent = pending.flatMap((x) => {
      const content = corpus.get(x.path)
      if (content === undefined) return [`${x.path}: not in the corpus (the entry names a file the tree does not hold): remove it from L28_LICENSED_FILES`]
      const lifted = x.path.replace(/^web\/src\//, 'web/src/__licence_lifted__/')
      const loose = runLaw('L28', new Map([[lifted, content]]), false, ANATOMY_CTX)
      say(`[design-law] PENDING licence ${x.path}: ${loose.length} loose TorFilter (${loose.map((l) => `:${l.line}`).join(', ')}), its entry ${loose.length ? 'still earned' : 'SPENT'}`)
      return loose.length ? [] : [`${x.path}: L28 reads no TorFilter outside a TorFilterBar any more, so its PENDING entry is spent: remove it from L28_LICENSED_FILES (${x.reason})`]
    })
    say(`[design-law] PENDING licences: ${pending.length} to expire, ${spent.length} spent`)
    expect(spent, 'PENDING entries whose file no longer needs them').toEqual([])
  })

  it('the list only grows: missingSince against the base (skipped, never green, where the base cannot be read or the list is absent at it)', (ctx) => {
    const base = upstreamRef() ?? GROWTH_BASE_FALLBACK
    const workingText = readFileSync(join(webRoot, 'tests', 'designLaw', 'migratedViews.ts'), 'utf8')
    const verdict = growthVerdict(gitShow, base, workingText)
    if (verdict.kind === 'skip') {
      say(`[design-law] growth check SKIPPED at base ${verdict.base}: ${verdict.why}`)
      ctx.skip(`growth check skipped at base ${verdict.base}: ${verdict.why}`)
    }
    if (verdict.kind === 'fail') {
      throw new Error(
        [
          `the MIGRATED_VIEWS list shrank against ${verdict.base} (the list only grows; a rename is a removal and an addition in one commit, with its reason in the message):`,
          ...verdict.missing.map((p) => `    ${p}`),
        ].join('\n'),
      )
    }
    say(`[design-law] growth check passed at base ${verdict.base}`)
  })

  it('the growth check\'s three verdicts, with an injected reader and the working list', () => {
    const working = readFileSync(join(webRoot, 'tests', 'designLaw', 'migratedViews.ts'), 'utf8')
    expect(working).toContain('MIGRATED_VIEWS')
    // the base cannot be read: skipped, never green
    expect(growthVerdict(() => BASE_UNREADABLE, 'some/ref', working)).toMatchObject({ kind: 'skip', base: 'some/ref', why: expect.stringContaining('cannot be read') })
    // the list is absent at the base (P's own base): skipped, by git's own word
    expect(growthVerdict(() => LIST_ABSENT, 'some/ref', working)).toMatchObject({ kind: 'skip', why: expect.stringContaining('absent at the base') })
    expect(growthVerdict(() => 'export const OTHER = 1\n', 'some/ref', working)).toMatchObject({ kind: 'skip', why: expect.stringContaining('absent at the base') })
    // equal: passed
    expect(growthVerdict(() => working, 'some/ref', working)).toMatchObject({ kind: 'pass' })
    // grown (the working list has one more than the base): passed
    const grown = working.replace(/^\]\n/m, "  { path: 'web/src/views/GrownView.vue', rows: [] },\n]\n")
    expect(grown).not.toBe(working)
    expect(growthVerdict(() => working, 'some/ref', grown)).toMatchObject({ kind: 'pass' })
    // a path of the base list missing from the working tree: fails naming it
    expect(growthVerdict(() => grown, 'some/ref', working)).toEqual({
      kind: 'fail',
      base: 'some/ref',
      missing: ['web/src/views/GrownView.vue'],
    })
    // a rename (one path gone, one path added; the gone path's file is gone too): passed, its reason in the message
    const renamed = working.replace('web/src/views/NotFoundView.vue', 'web/src/views/RenamedView.vue')
    expect(renamed).not.toBe(working)
    expect(growthVerdict(() => renamed, 'some/ref', working)).toMatchObject({ kind: 'pass' })
    // a swap (one path gone whose file still exists, one added): fails naming the gone path (an exempt view: on disk, and never a MIGRATED_VIEWS entry)
    const swapped = working.replace('web/src/views/NotFoundView.vue', 'web/src/views/LoginView.vue')
    expect(swapped).not.toBe(working)
    expect(growthVerdict(() => swapped, 'some/ref', working)).toEqual({
      kind: 'fail',
      base: 'some/ref',
      missing: ['web/src/views/LoginView.vue'],
    })
  })
})

describe('the anatomy closeout (L26 to L36): no known entry, and the list against the page views', () => {
  it('no known/<slice>.json carries an entry or a waiver for L26 to L36 (the lists are empty and stay empty)', () => {
    const offenders: string[] = []
    for (const slice of KNOWN_SLICES) {
      const file: KnownFile = known.get(slice) ?? {}
      for (const law of ANATOMY_LAW_IDS) {
        const entry = file[law]
        if (entry !== undefined) offenders.push(`${slice}.json ${law}: ${JSON.stringify(entry)}`)
        const waived = file.waivers?.[law]
        if (waived !== undefined) offenders.push(`${slice}.json waivers.${law}: ${String(waived)}`)
      }
    }
    expect(offenders, 'the anatomy laws take no known entries and no waiver counts').toEqual([])
  })

  it('every listed path is a page view, and in exactly one list', () => {
    const { views, routed } = pageViews()
    const pages = new Set([...views, ...routed])
    expect(routed.length, 'routes.ts imports at least one component outside views/ (the derivation reads its import() paths)').toBeGreaterThan(0)
    const listed = [...MIGRATED_VIEWS.map((v) => v.path), ...ANATOMY_EXEMPT.map((x) => x.path)]
    const notPages = listed.filter((p) => !pages.has(p))
    expect(notPages, 'listed, but no page view (a typo, or a file the views directory and the routes do not name)').toEqual([])
    const twice = listed.filter((p, i) => listed.indexOf(p) !== i)
    expect(twice, 'in MIGRATED_VIEWS and ANATOMY_EXEMPT both').toEqual([])
    // every exemption carries its reason (design 9: never silently)
    expect(ANATOMY_EXEMPT.filter((x) => x.reason.trim().length < 20).map((x) => x.path)).toEqual([])
    expect(KEPT_FILES.filter((x) => x.reason.trim().length < 20).map((x) => x.path)).toEqual([])
  })

  it('the closeout\'s comparison, both ways: a page view in neither list is named missing; a listed path that is no page view is named unknown; equal lists name nothing', () => {
    // until task 5 this gate printed the missing set and skipped; task 5 (2026-12-04) turned the assertion on
    expect(closeoutGaps(['a', 'b', 'c'], ['a'], ['b'])).toEqual({ missing: ['c'], unknown: [] })
    expect(closeoutGaps(['a'], ['a'], ['zz'])).toEqual({ missing: [], unknown: ['zz'] })
    expect(closeoutGaps(['a', 'b'], ['b', 'a'], [])).toEqual({ missing: [], unknown: [] })
    // the order of the inputs is no fact: sorted outputs
    expect(closeoutGaps(['c', 'b', 'a'], ['c'], ['a'])).toEqual({ missing: ['b'], unknown: [] })
  })

  it('MIGRATED_VIEWS plus ANATOMY_EXEMPT equals the page views (the assertion is ON since task 5: a view in neither list fails the gate)', () => {
    const { views, routed } = pageViews()
    const pages = [...new Set([...views, ...routed])].sort()
    const gaps = closeoutGaps(
      pages,
      MIGRATED_VIEWS.map((v) => v.path),
      ANATOMY_EXEMPT.map((x) => x.path),
    )
    say(
      `[design-law] the anatomy's closeout: ${pages.length} page view(s); ${MIGRATED_VIEWS.length} migrated, ${ANATOMY_EXEMPT.length} exempt; ${gaps.missing.length} missing, ${gaps.unknown.length} unknown`,
    )
    expect(
      gaps.missing,
      'page views in neither list (a view on the anatomy joins MIGRATED_VIEWS in its lane\'s commit; a deliberate non-page joins ANATOMY_EXEMPT with its reason)',
    ).toEqual([])
    expect(gaps.unknown, 'listed, but no page view').toEqual([])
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
