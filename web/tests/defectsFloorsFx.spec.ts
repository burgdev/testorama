/**
 * FX-4: type floors and case laws across the defect view zone
 * (openspec add-defect-view-refactoring, "Type floors and case laws
 * (FX-4)" — the Opus sweep's M6/M7/m8).
 *
 * Laws under test (all RECORDED rulings, not taste):
 *   M6/R12  — NO UPPERCASE small caps anywhere in the defect view:
 *             heads read sentence case at --tor-text-sm 600, no
 *             letter-spacing.
 *   M7/X7   — the 12px content floor (RECORDED USER RULING
 *             2026-11-09, verbatim in tokens.css): inside
 *             .tor-type-v1 --tor-text-2xs is 11px and carries ONLY
 *             ids and auxiliary chips; every content use (state
 *             words, action labels, values, guidance, reading text,
 *             diff marks) reads --tor-text-min. The classification is
 *             the per-file LEDGER below — exact on purpose, the
 *             ux-overhaul lane E precedent (reportTypeFloor.spec.ts):
 *             a NEW --tor-text-2xs use in the zone fails until it is
 *             classified (moved to --tor-text-min / a head size, or
 *             added here with a reason).
 *   m8      — no em-dashes in visible copy (period or colon).
 *
 * THE REGISTRY'S SCALE (openspec unify-defects-runs-anatomy, Q1, the
 * FX-4 scenario "the registry reads the app scale at every tier"): the
 * registry's root (DefectsView.vue) carries NO .tor-type-v1 — the class
 * was a copy of the report's head, not one of DESIGN.md's four parity
 * roots — so the registry reads the app scale, where --tor-text-2xs
 * equals --tor-text-min and the 11px step has nothing left to license.
 * ITS per-use ledger reduces to the floor: no content rule under
 * --tor-text-min — the registry's three files hold no --tor-text-2xs use
 * and no raw size under 12px (REGISTRY below). The DETAIL's files (the
 * tabs, the header, the compare surface) keep the per-use ledger: they
 * are the registry's copies of the report's chrome, and their 2xs step
 * reads 12 under the registry's root by the scale itself.
 *
 * jsdom cannot lay out, so these are source scans over the SFC bytes
 * (the defectsFrameV3 / defectsHeaderFx precedent); the visual walk
 * at 1440/1180/980 belongs to the lane evidence.
 */
import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'

vi.mock('@/api/client', () => ({
  api: vi.fn().mockResolvedValue({
    data: [{ id: 'case_1', name: 'loginTimeout', fullName: 'com.demo.LoginTest.loginTimeout' }],
  }),
}))

vi.mock('@/lib/spaceNav', () => ({
  useSpaceNav: () => ({ projectParams: (p: string) => ({ spaceId: 'general', project: p }) }),
}))

const DefectCasesSection = (await import('@/components/defects/DefectCasesSection.vue')).default

const WEB = join(import.meta.dirname, '..')
const SRC = join(WEB, 'src')

/** every .vue under the FX-4 zone: components/defects/** +
 * DefectsView (the zone's root). fix-compare-unified moved the defect
 * COMPARE surface into the unified shell (views/CompareModeView.vue +
 * components/report/compare/**) — the report zone's own laws govern it;
 * the one head-law carryover (.dcv-baselabel) lives on as the shared
 * BaseTrigger's .bt-label (not pinned by M6: a control label, S-C3 #4). */
function zoneFiles(): string[] {
  const out: string[] = []
  const walk = (dir: string) => {
    for (const e of readdirSync(dir)) {
      const p = join(dir, e)
      if (statSync(p).isDirectory()) walk(p)
      else if (p.endsWith('.vue')) out.push(p)
    }
  }
  walk(join(SRC, 'components', 'defects'))
  out.push(join(SRC, 'views', 'DefectsView.vue'))
  // S3 moved DefectStatusGlyph to components/entity/ (the defects path
  // is the re-export shim until S7 deletes it): the glyph IS this
  // zone's row grammar — its floors stay ledgered here
  out.push(join(SRC, 'components', 'entity', 'DefectStatusGlyph.vue'))
  return out.sort()
}

const rel = (f: string) => f.slice(SRC.length + 1)

/** THE REGISTRY's three files (Q1): the per-use ledger does not govern
 *  them; the floor does (no --tor-text-2xs use, no raw size under 12) */
const REGISTRY: readonly string[] = [
  'views/DefectsView.vue',
  'components/defects/RegistryLane.vue',
  'components/defects/RegistryRow.vue',
]

/** strip comments (HTML + CSS block + JS line) so copy scans only see
 * code: text nodes, attribute values, selectors, declarations. */
function stripComments(text: string): string {
  return text
    .replace(/<!--[\s\S]*?-->/g, '')
    .replace(/\/\*[\s\S]*?\*\//g, '')
    .replace(/(^|\s)\/\/[^\n]*/g, '$1')
}

/** the classified [aux (2xs), content (min)] counts per zone file.
 * Baseline = FX-4's classification of every use. Reasons per use:
 *
 * AUXILIARY (11px, --tor-text-2xs — ids + auxiliary chips only):
 *   CaseRunGroups      .crg-base (the base ROLE mark — the 'vs'
 *                      connector's grammar, lane E kept row-compare
 *                      'vs' auxiliary)
 *   CompareFilterBar   .cfb-slash (the '/' keycap hint in the input)
 *   DefectCasesSection .dlink-id (mono case id) + .cid (the CASE-
 *                      badge chip, fix-defect-list-ux ask 5) +
 *                      .cpath (the hierarchy path, muted)
 *   KeyboardHelp       kbd (keycap chips)
 *   PatternEditor      .pat-splitmark (the "split" auxiliary mark
 *                      chip — sentence case since FX-4)
 *   ServerPreview      .svp-rids (mono run ids)
 *   RegistryLane       (none: the .rl-caret chevrons are TorIcon chevron-down at the 12 rung, not typed glyphs; fix-icon-ledgers)
 *   RegistryRow        .ovr ("override" pattern-source mark) + .kind
 *                      (the M10 kind suffix chip, the sweep's own
 *                      11px license: an auxiliary mark chip on
 *                      SUGGESTION rows only, always rendered) + .idc
 *                      (the DFC-/CASE- badge chip, fix-defect-list-ux
 *                      ask 1: the id IS an auxiliary chip) + the
 *                      compact tier's .facts (≤640 steps down)
 *   ActivityTab        .a-dot (actor initials) + .a-meta (actor · time
 *                      attribution, lane E's attribution category)
 *   CaseResultsTab     .c-meta (duration · time attribution bundle)
 *   LinksTab           .lks-meta (source · state · addedBy · time · LNK-
 *                      id) + .lks-typebtn (the type-picker chip)
 *   OverviewTab        .ov-issue-link (issueRef/url id chip)
 *   RunsGroupHeader    .r-branch (branch ref chip) + .r-when (time)
 *                      + .r-vs (the M8 per-row vs verb, auxiliary
 *                      like row-compare 'vs' and the base mark)
 *                      + .r-rid (the owner round 2026-11-10: the
 *                      auxiliary res_ id) + .r-att-latest (the
 *                      attempt list's 'latest' mark) *   SignatureTab       .src-chip (computed/override mono source chip)
 *                      + .ktag (entry/root-cause window tags)
 *                      + .split-rows li (run-id chips)
 *                      + .split-x (the chips' × glyph)
 *
 * CONTENT (>=12px, --tor-text-min):
 *   CaseRunGroups      .crg-match ("match" verdict word) + .crg-changed
 *                      ("changed" diff mark — lane E moved sec-changed)
 *   DefectCasesSection .dmute ("muted" state word) + .dlink-go ("Link"
 *                      action)
 *   DefectHeader       .state-item-tag ("confirm" state word)
 *   DefectStatusGlyph  .glyph (the base of every state word outside
 *                      the pill — the sweep's named M7 target)
 *   DefectsOverview    (no classified uses since fix-defect-icon-system
 *                      §2a.6 replaced .state-chip with the row glyph)
 *   RegistryRow        .verb (the row's primary action)
 *   CasesTab           .hint (the mutes guidance sentence)
 *   CaseResultsTab     .c-muted-tag ("muted" state word) + .c-msg
 *                      (the failure message line)
 *   RunsRow            .r-status-word is GONE (fix-ui-polish item 1:
 *                      the shape-coded icon carries the word in
 *                      title/aria); .r-rid + .r-runctx + .r-branch
 *                      (the By-test-name first chip, item 4) +
 *                      .r-att-latest + .r-vs ride aux; the content
 *                      floor marks (.r-dur, .r-msg, .r-changed, the
 *                      accent .r-attached (item 3), .r-match,
 *                      .r-retrycount, .r-prop, .r-att-no) read min
 *   SignatureTab       .kgap (frames-between note) + .knote (the
 *                      deduped-frames + Maintainers notes) + .tcases
 *                      (case-count value) + .tmeta ("the pinned merge
 *                      candidate") + .pat-hint ("Edit pattern (e)") +
 *                      .split-sub ("from the compare view")
 *   RegistryLane       2 pre-existing --tor-text-min count badges
 *                      (FX-3's own — kept in the ledger unchanged)
 *                      + .rl-rail-btn + .rl-rail-label (the group-by
 *                      rail, fix-defect-list-ux ask 3 — controls are
 *                      content: the 12px floor)
 *
 * HEADS (M6 — sentence case, --tor-text-sm 600, no tracking): left
 * the 2xs/min ledger entirely: KeyboardHelp .khelp-sec h4,
 * DefectCasesSection .dcases h3, PatternEditor .pat-preview h4,
 * DefectComparePicker .cpick-field > span (Base/Current), IssueComposer
 * .c-sections legend, ServerPreview .svp-h, MuteDefectCases
 * .mc-cases legend (consistency with the composer legend). The unified
 * compare shell's BaseTrigger .bt-label (the .dcv-baselabel carryover
 * after fix-compare-unified retired DefectCompareView) is not pinned by
 * M6: a control label, S-C3 #4 (add-ui-page-anatomy 4.D, review R3).
 */
const LEDGER: Record<string, [number, number]> = {
  'components/defects/compare/CaseRunGroups.vue': [1, 2],
  'components/defects/compare/CompareFilterBar.vue': [1, 0],
  'components/defects/DefectCasesSection.vue': [3, 2],
  'components/defects/DefectHeader.vue': [0, 1],
  // S3 moved the glyph to components/entity/ (the defects path is the
  // re-export shim until S7 deletes it): the ledger follows the home
  'components/entity/DefectStatusGlyph.vue': [0, 1],
  'components/defects/KeyboardHelp.vue': [1, 0],
  // fix-mobile-defects-comments: the VALUE-LABEL LAW gave the plot
  // one content use (.bval reads the 12px floor — the bar's number is
  // content, never an aux chip)
  'components/defects/overview/DefectBars.vue': [0, 1],
  // fix-defect-icon-system §2a.6: .state-chip is gone (the Overview
  // renders DefectStatusGlyph's row grammar — its own floors live in
  // DefectStatusGlyph's ledger entry)
  'components/defects/overview/DefectsOverview.vue': [0, 0],
  'components/defects/PatternEditor.vue': [1, 0],
  'components/defects/pattern/ServerPreview.vue': [1, 0],
  // RegistryLane + RegistryRow LEFT the per-use ledger (openspec
  // unify-defects-runs-anatomy, Q1): the registry reads the app scale,
  // and its law is the floor (REGISTRY above: no 2xs use at all)
  'components/defects/tabs/ActivityTab.vue': [2, 0],
  'components/defects/tabs/CasesTab.vue': [0, 1],
  // add-defect-typed-links: LinksTab replaces IssuesTab — 2 aux (the
  // type-picker buttons at the licensed 2xs chip step + the row meta
  // line: source · state · addedBy · when · LNK- id)
  'components/defects/tabs/LinksTab.vue': [2, 0],
  'components/defects/tabs/OverviewTab.vue': [1, 0],
  // fix-defect-runs-parity: the runs surface extraction (opus 4.3) —
  // RunsTab's ledger split across the family: RunsRow keeps the aux
  // ids (.r-rid, .r-runctx, .r-att-latest) and the content
  // floor marks (match/duration/message/props/changed/retry/attempt
  // words); RunsGroupHeader's branch chip + when read aux, its prop
  // chips + overflow + popover keys ride min as content.
  // fix-ui-polish: RunsRow +.r-branch aux (item 4), +.r-attached min
  // (item 3), -.r-status-word (item 1: the word rides the icon's
  // title/aria), the res_ id moved into the expanded panel (item 2,
  // still .r-rid aux there)
  // fix-compare-unified M6: -.r-vs aux — the 'vs' text affordance is
  // gone; the compare entry is the shared CompareButton (report zone)
  'components/defects/runs/RunsRow.vue': [4, 8],
  'components/defects/runs/RunsGroupHeader.vue': [2, 3],
  'components/defects/tabs/SignatureTab.vue': [5, 7],
  // add-custom-patterns (the customs world's two new files):
  // CustomRuleControls — the 2×2 block (mode/auto merge/priority) —
  // carries the match observability line at min (content: 'matched
  // N times · last …'); the chips themselves ride the component
  // grammar (sm/xs), never 2xs.
  'components/defects/CustomRuleControls.vue': [0, 1],
  // ResultDefectLinks — the result's defect-links list (§7): every
  // verb (the attach trigger, detach × / Detach / Keep, the picker's
  // Attach) rides the base .tor-btn ghost small family (the cp fix
  // round's P2 — no local button chrome, min by the family's own
  // sheet); the six min uses are the notes (loading / empty /
  // no-match / display-form) and the when/linked/kind meta.
  'components/defects/ResultDefectLinks.vue': [0, 6],
  // CustomPatternsSection — the registry lane's customs list: the one
  // aux 2xs is the standalone badge (a licensed auxiliary chip); the
  // row verbs ride the base .tor-btn small family (min by its own
  // sheet), and every note + the row facts ride the xs grammar. The
  // three min uses are the provenance badge, the lifecycle state chip
  // and the plugin sub-row's count (add-plugin-supplied-rules): the
  // plugin id, the key, the state's word and the group's waiting and
  // merged counts are CONTENT the reader must read, at the content
  // floor (the plugin state chip's own size; the count in TorSection's
  // own count-badge grammar, FIX ROUND 4).
  'components/defects/CustomPatternsSection.vue': [1, 3],
}

describe('FX-4 floors and caps — the defect view type laws', () => {
  it('M6: no UPPERCASE small caps anywhere in the zone (R12)', () => {
    // the one LEDGERED exception: RegistryLane's TABLE anatomy column
    // heads (.reg th) — FX-4's zone carved RegistryLane out (CSS
    // values only where M7 demands; this is M6), so the one-line fix
    // (sentence case, --tor-text-sm 600, drop transform + tracking)
    // is flagged to the frame owner. A SECOND hit anywhere fails.
    const KNOWN_REMAINING: string[] = [] // RegistryLane's table heads joined the law 2026-11-10

    const hits = zoneFiles()
      .map((f) => ({ f: rel(f), t: readFileSync(f, 'utf8') }))
      .filter(({ t }) => t.includes('text-transform: uppercase'))
      .map(({ f }) => f)

    const unexpected = hits.filter((f) => !KNOWN_REMAINING.includes(f))
    expect(
      unexpected,
      `R12 bans uppercase small caps in the defect view; new hits: ${unexpected.join(', ')}` +
        ' (RegistryLane .reg th is the ledgered exception)',
    ).toEqual([])
    expect(hits, 'the ledgered exception must be exactly RegistryLane (or empty once fixed)').toEqual(
      hits.filter((h) => KNOWN_REMAINING.includes(h)),
    )
  })

  it('M7: the classification ledger matches every zone file exactly (the registry\'s three files are the floor\'s, Q1)', () => {
    const drift: string[] = []
    for (const f of zoneFiles()) {
      if (REGISTRY.includes(rel(f))) continue // the floor governs them (the test below)
      const text = readFileSync(f, 'utf8')
      const aux = (text.match(/var\(--tor-text-2xs\)/g) ?? []).length
      const content = (text.match(/var\(--tor-text-min\)/g) ?? []).length
      const want = LEDGER[rel(f)]
      if (!want) {
        if (aux || content) {
          drift.push(
            `${rel(f)}: not in the ledger, found [aux=${aux}, content=${content}] — classify the use`,
          )
        }
        continue
      }
      if (aux !== want[0] || content !== want[1]) {
        drift.push(
          `${rel(f)}: ledger [aux=${want[0]}, content=${want[1]}], found [aux=${aux}, content=${content}]` +
            ' — classify the new use (auxiliary id/chip -> 2xs + ledger, content -> --tor-text-min, head -> --tor-text-sm 600)',
        )
      }
    }
    // a ledger entry whose file vanished is drift too
    for (const key of Object.keys(LEDGER)) {
      if (!zoneFiles().some((f) => rel(f) === key)) drift.push(`${key}: ledger entry but no such file`)
    }
    expect(drift.join('\n')).toBe('')
  })

  it('the registry reads the app scale at every tier (unify-defects-runs-anatomy, Q1; P5\'s static clause)', () => {
    // the root carries no parity scale: md reads 16, the chips 12
    const view = readFileSync(join(SRC, 'views/DefectsView.vue'), 'utf8')
    expect(view).not.toMatch(/class="[^"]*tor-type-v1/)
    // no stylesheet of the zone renders under 12px at any tier: no raw
    // size under the floor, no sub-floor token
    for (const f of zoneFiles()) {
      const code = stripComments(readFileSync(f, 'utf8'))
      const raw = [...code.matchAll(/font-size:\s*([\d.]+)px/g)].map((m) => Number(m[1]))
      expect(raw.filter((px) => px < 12), rel(f)).toEqual([])
      expect(code, rel(f)).not.toContain('--tor-text-3xs')
    }
    // the registry's three files: the 11px step is gone from them (the
    // floor is the only license; the compact rule on .facts is retired)
    for (const r of REGISTRY) {
      const code = stripComments(readFileSync(join(SRC, r), 'utf8'))
      expect((code.match(/var\(--tor-text-2xs\)/g) ?? []).length, r).toBe(0)
    }
    // P5's static clause: no rule whose selector names .facts steps it
    // to 2xs (the compact rule `@media (max-width: 640px) { .facts {
    // font-size: var(--tor-text-2xs) } }` is retired; the regex reads
    // nested blocks too, so a rule inside a media wall is seen)
    const row = stripComments(readFileSync(join(SRC, 'components/defects/RegistryRow.vue'), 'utf8'))
    const factsRules = [...row.matchAll(/([^{}]+)\{([^{}]*)\}/g)]
      .filter((m) => m[1]!.split(/[\s,]+/).includes('.facts'))
      .map((m) => m[2])
    expect(factsRules.length).toBeGreaterThan(0)
    for (const body of factsRules) expect(body).not.toContain('var(--tor-text-2xs)')
  })

  it('M7: the sweep-named content uses read the floor token (spot asserts)', () => {
    const block = (file: string, sel: string) => {
      const text = readFileSync(join(SRC, file), 'utf8')
      const i = text.indexOf(sel)
      expect(i, `${file}: ${sel} not found`).toBeGreaterThan(-1)
      return text.slice(i, text.indexOf('}', i))
    }
    // state words
    expect(block('components/entity/DefectStatusGlyph.vue', '.glyph {')).toContain(
      'var(--tor-text-min)',
    )
    expect(block('components/defects/DefectHeader.vue', '.state-item-tag {')).toContain(
      'var(--tor-text-min)',
    )
    // fix-ui-polish item 1: .r-status-word is gone; the accent
    // 'attached' mark (item 3) joins the content floor spots
    expect(block('components/defects/runs/RunsRow.vue', '.r-attached {')).toContain(
      'var(--tor-text-min)',
    )
    expect(block('components/defects/runs/RunsRow.vue', '.r-dur {')).toContain(
      'var(--tor-text-min)',
    )
    // the owner round 2026-11-10: the match-state words + the retry
    // count + the attempt words read the floor, never the 11px step
    expect(block('components/defects/runs/RunsRow.vue', '.r-match {')).toContain(
      'var(--tor-text-min)',
    )
    expect(block('components/defects/runs/RunsRow.vue', '.r-retrycount {')).toContain(
      'var(--tor-text-min)',
    )
    expect(block('components/defects/runs/RunsRow.vue', '.r-att-no {')).toContain(
      'var(--tor-text-min)',
    )
    // actions
    expect(block('components/defects/RegistryRow.vue', '.verb {')).toContain('var(--tor-text-min)')
    expect(block('components/defects/tabs/SignatureTab.vue', '.pat-hint {')).toContain(
      'var(--tor-text-min)',
    )
    // guidance (the deduped-frames note)
    expect(block('components/defects/tabs/SignatureTab.vue', '.knote {')).toContain(
      'var(--tor-text-min)',
    )
  })

  // M6 (R12): the seven swept section heads. BaseTrigger's .bt-label left
  // the list (add-ui-page-anatomy 4.D, review R3): it is a CONTROL label on
  // the trigger's control fill, not a section head, and its 500 is the
  // S-C3 #4 / R0-a ruling (32bc56bc).
  it('M6: the swept heads read the R12 head law (sm 600, sentence case, no tracking)', () => {
    const heads: [file: string, sel: string][] = [
      ['components/defects/KeyboardHelp.vue', '.khelp-sec h4 {'],
      ['components/defects/DefectCasesSection.vue', '.dcases h3 {'],
      ['components/defects/PatternEditor.vue', '.pat-preview h4 {'],
      ['components/defects/compare/DefectComparePicker.vue', '.cpick-field > span {'],
      ['components/defects/IssueComposer.vue', '.c-sections legend {'],
      ['components/defects/MuteDefectCases.vue', '.mc-cases legend {'],
      ['components/defects/pattern/ServerPreview.vue', '.svp-h {'],
    ]
    for (const [file, sel] of heads) {
      const text = readFileSync(join(SRC, file), 'utf8')
      const i = text.indexOf(sel)
      expect(i, `${file}: ${sel} not found`).toBeGreaterThan(-1)
      const b = text.slice(i, text.indexOf('}', i))
      expect(b, `${file} ${sel}`).toContain('font-size: var(--tor-text-sm)')
      expect(b, `${file} ${sel}`).toContain('font-weight: 600')
      expect(b, `${file} ${sel}`).not.toContain('text-transform')
      expect(b, `${file} ${sel}`).not.toContain('letter-spacing')
    }
  })

  it('m8: no em-dashes in visible copy (comment-stripped zone scan)', () => {
    const offenders: string[] = []
    for (const f of zoneFiles()) {
      const code = stripComments(readFileSync(f, 'utf8'))
      // em-dash inside an attribute value or a text run
      const m = code.match(/"[^"]*—[^"]*"|—/)
      if (m) offenders.push(`${rel(f)}: ${m[0].slice(0, 40)}`)
    }
    expect(offenders.join('\n'), 'em-dashes are banned in copy: use a period or colon').toBe('')
  })
})

describe('Item 3 (fix-product-follow-ups-batch-3): P4 DefectCasesSection search input & clear verb', () => {
  it('P4: link-case-search uses type="text" + .dlink-search; link-case-search-clear absent when empty, clears & refocuses when filled; source pins .tor-hit, coarse 44px width, and hover media', async () => {
    const w = mount(DefectCasesSection, {
      props: { project: 'demo', links: [], mutes: [] },
      attachTo: document.body,
      global: { stubs: { RouterLink: true } },
    })
    await w.find('[data-testid="link-case-open"]').trigger('click')
    await flushPromises()

    const input = w.find<HTMLInputElement>('[data-testid="link-case-search"]')
    expect(input.exists()).toBe(true)
    expect(input.element.type, 'link-case-search must be type="text"').toBe('text')
    expect(input.classes(), 'link-case-search wears .dlink-search').toContain('dlink-search')
    expect(w.find('[data-testid="link-case-search-clear"]').exists(), 'clear verb absent when empty').toBe(false)

    await input.setValue('login')
    await flushPromises()
    const clearBtn = w.find<HTMLButtonElement>('[data-testid="link-case-search-clear"]')
    expect(clearBtn.exists(), 'clear verb visible when non-empty').toBe(true)
    expect(clearBtn.attributes('type')).toBe('button')
    expect(clearBtn.attributes('aria-label')).toBe('Clear case search')
    expect(clearBtn.classes()).toContain('tor-hit')

    await clearBtn.trigger('click')
    await flushPromises()
    expect(input.element.value, 'clear verb empties query').toBe('')
    expect(document.activeElement, 'clear verb refocuses input').toBe(input.element)
    expect(w.find('[data-testid="link-case-search-clear"]').exists(), 'clear verb hides once empty').toBe(false)
    w.unmount()

    // Source CSS pins
    const raw = readFileSync(join(SRC, 'components', 'defects', 'DefectCasesSection.vue'), 'utf8')
    const style = [...raw.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
      .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
      .join('\n')
    expect(style, 'no stale input[type=search] selector').not.toMatch(/input\[type\s*=\s*['"]search['"]\]/)
    expect(style, '.dlink-search selector styled').toMatch(/\.dlink-search\s*\{/)
    expect(style, 'coarse floor sets min-width: 44px on .dlink-search-x').toMatch(
      /@media\s*\(pointer:\s*coarse\)\s*\{[\s\S]*?\.dlink-search-x\s*\{[^}]*min-width:\s*44px/,
    )
    expect(style, '.dlink-search-x:hover sits inside @media (hover: hover)').toMatch(
      /@media\s*\(hover:\s*hover\)\s*\{[\s\S]*?\.dlink-search-x:hover\s*\{/,
    )
    const strippedHoverBlocks = style.replace(/@media\s*\(hover:\s*hover\)\s*\{[\s\S]*?\n\}/g, '')
    expect(strippedHoverBlocks, 'no bare .dlink-search-x:hover outside @media (hover: hover)').not.toMatch(
      /\.dlink-search-x:hover/,
    )
  })
})
