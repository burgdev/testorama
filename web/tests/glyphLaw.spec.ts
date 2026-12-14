/**
 * glyphLaw (fix-defect-icon-system §2b.4 + §2d.3): the pins that keep
 * the icon system ONE system. The ruling is the change's DESIGN.md;
 * these tests freeze its five laws against drift:
 *
 *   1. THE MENU IS CANONICAL — every NAV_ITEMS icon (and the rail's
 *      TAIL_SETTINGS) reads lib/glyphs ENTITY_GLYPH by section name.
 *   2. NO ENTITY DRIFT — no file outside glyphs.ts/TorIcon.vue names
 *      the audited entity glyph literals ('play', 'layers', 'bug',
 *      'charts') as an icon value; entities go through ENTITY_GLYPH.
 *      The two verified non-entity verbs ride an explicit allowlist;
 *      the link palette (lib/linkIcons.ts) names registry keys as
 *      DATA, not as renders — it rides a file-level skip.
 *   3. RESERVED NAMES — the defect- and suggestion-family TorIcon
 *      names appear only in glyphs.ts (and TorIcon.vue): the circle
 *      grammar is the defect lifecycle's alone. AND (law 8) the five
 *      lifecycle SVG SOURCES are exclusive to the lifecycle names:
 *      pinned by SOURCE, not name — no stray alias may borrow an
 *      Open/New glyph (the fix-round `dot` leak is why).
 *   4. THE STOPWATCH STAYS TIME-ONLY — 'clock' /
 *      lineTimeClockStopwatch never appears in components/defects/**
 *      and never on an entity tab (a tab whose label is an entity).
 *   5. DEFECT_STATE_GLYPH completeness — every wire state plus
 *      queue/dismissed/muted has an entry; every icon resolves in the
 *      TorIcon registry; no two states share an icon.
 *
 * Plus the raw-Allure RATCHET (§2d.3): the count of files referencing
 * raw `allureIcons.*` outside TorIcon.vue must never RISE above the
 * baseline this change leaves. fix-icon-consistency CLOSED it: every
 * bypass migrated through the registry, the baseline is 0 — and the
 * design-system law L24 (tests/designSystemLaw.spec.ts) now fails the
 * gate on the first new reference with the site named.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { allureIcons } from '@allurereport/web-components/core'
import { ENTITY_GLYPH, DEFECT_STATE_GLYPH, defectGlyph } from '@/lib/glyphs'
import { NAV_ITEMS } from '@/lib/nav'

const WEB = join(import.meta.dirname, '..')
const SRC = join(WEB, 'src')

/** every .vue/.ts file under src/ */
function walkSrc(dir: string = SRC): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walkSrc(p))
    else if (name.endsWith('.vue') || name.endsWith('.ts')) out.push(p)
  }
  return out
}
const rel = (f: string) => 'src/' + f.slice(SRC.length + 1)
const read = (f: string) => readFileSync(f, 'utf8')

// the icon vocabulary TorIcon can render (extracted from its source —
// the registry's two halves are not exported; the component is the
// contract, the source is the law, same move as torIconRegistry.spec)
const torSource = read(join(SRC, 'components', 'ui', 'TorIcon.vue'))
const registryNames = new Set(
  [
    ...[...torSource.matchAll(/(?:^|\s)'?([\w-]+)'?:\s*allureIcons\.(\w+)/gm)].map((m) => m[1]),
    ...[...torSource.matchAll(/(?:^|\s)'?([\w-]+)'?:\s*[A-Z]\w*,?\s*$/gm)].map((m) => m[1]),
  ],
)

describe('glyphLaw 1 — the menu is canonical (NAV_ITEMS reads ENTITY_GLYPH)', () => {
  it('every nav item wears its entity glyph from the map (cases maps to testcases)', () => {
    const keyOf = (name: string): keyof typeof ENTITY_GLYPH =>
      (name === 'cases' ? 'testcases' : name) as keyof typeof ENTITY_GLYPH
    for (const item of NAV_ITEMS) {
      expect(
        item.icon,
        `NAV_ITEMS[${item.name}] must read ENTITY_GLYPH.${keyOf(item.name)}`,
      ).toBe(ENTITY_GLYPH[keyOf(item.name)])
    }
    expect(new Set(NAV_ITEMS.map((i) => i.icon)).size).toBe(NAV_ITEMS.length) // no accidental sharing
  })

  it("the rail's TAIL_SETTINGS reads the map (App.vue's own tail item)", () => {
    const app = read(join(SRC, 'App.vue'))
    const m = app.match(/TAIL_SETTINGS[^=]*=\s*\{[^}]*icon:\s*([^,}]+)/)
    expect(m, 'the TAIL_SETTINGS literal must exist in App.vue').toBeTruthy()
    expect(m![1].trim()).toBe('ENTITY_GLYPH.settings')
  })

  it('the entity map is complete: every section name resolves to a registry icon', () => {
    for (const [concept, icon] of Object.entries(ENTITY_GLYPH)) {
      expect(registryNames.has(icon), `ENTITY_GLYPH.${concept} = '${icon}' resolves in TorIcon`).toBe(
        true,
      )
    }
  })
})

describe('glyphLaw 2 — no entity drift (the four audited literals)', () => {
  /** the entity literals the audit found drifting; a NON-entity use of
   * the same glyph is allowed only on this explicit, commented list —
   * every entry cites the concept it legitimately names */
  const ALLOWLIST: Record<string, string> = {
    // 'src/components/milestones/ReDerivePanel.vue': the "Run dry-run
    // preview" VERB (a play button, not the Test runs entity)
    'src/components/milestones/ReDerivePanel.vue': 'play',
    // 'src/views/CaseDetailView.vue': the "Unmute" VERB in the case
    // menu (resume, not the Test runs entity)
    'src/views/CaseDetailView.vue': 'play',
    // ('shield' left the audited set when the Defects entity became
    // `bug` — the owner's 2026-11-22 ruling; AttachmentChip's security
    // shield is no longer an entity collision and needs no entry)
  }

  const DRIFT_NAMES = ['play', 'layers', 'bug', 'charts'] as const

  it('no file names an audited entity literal as an icon value outside glyphs.ts/TorIcon.vue', () => {
    const offenders: string[] = []
    for (const f of walkSrc()) {
      const r = rel(f)
      if (r === 'src/lib/glyphs.ts' || r === 'src/components/ui/TorIcon.vue') continue
      // the LINK PALETTE (fix round, the opus review P1-2): linkIcons.ts
      // NAMES registry keys as stored data (the curated palette a
      // picker offers) — it renders nothing, so a palette entry is not
      // an icon value. 'bug' sits in it legitimately (lineDevBug2 is
      // the link-type bug concept too). A file-level skip, not an
      // ALLOWLIST entry: the alive-test's patterns read renders
      if (r === 'src/lib/linkIcons.ts') continue
      const text = read(f)
      const hits = new Set<string>()
      // static attributes: name="play"
      for (const n of DRIFT_NAMES)
        if (text.includes(`name="${n}"`)) hits.add(n)
      // object literals: icon: 'play' / torIcon: 'play'
      for (const m of text.matchAll(/\b(?:icon|torIcon):\s*['"]([\w-]+)['"]/g)) {
        if ((DRIFT_NAMES as readonly string[]).includes(m[1])) hits.add(m[1])
      }
      // expression results in :name="… 'play' …" (ternary branches;
      // comparison operands are comparisons, not renders)
      for (const m of text.matchAll(/:name="([^"]+)"/g)) {
        const expr = m[1].replace(/[=!]==\s*'[^']*'/g, '')
        for (const x of expr.matchAll(/['"]([\w-]+)['"]/g))
          if ((DRIFT_NAMES as readonly string[]).includes(x[1])) hits.add(x[1])
      }
      for (const h of hits) {
        if (ALLOWLIST[r] === h) continue
        offenders.push(`${r}: '${h}' as an icon value — read ENTITY_GLYPH (or pick a non-entity glyph)`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('the allowlist is alive (no stale entries for code that changed)', () => {
    for (const [r, name] of Object.entries(ALLOWLIST)) {
      const p = join(SRC, r.slice('src/'.length))
      const text = read(p)
      expect(
        text.includes(`name="${name}"`) ||
          new RegExp(`\\b(?:icon|torIcon):\\s*['"]${name}['"]`).test(text) ||
          [...text.matchAll(/:name="([^"]+)"/g)].some((m) =>
            m[1].replace(/[=!]==\s*'[^']*'/g, '').includes(`'${name}'`),
          ),
        `${r} allowlisted for '${name}' but no longer uses it — prune the entry`,
      ).toBe(true)
    }
  })
})

describe('glyphLaw 3 — reserved names (the circle grammar is the lifecycle alone)', () => {
  const RESERVED = [
    'defect-new',
    'defect-open',
    'defect-fixed',
    'defect-closed',
    'defect-invalid',
    'suggestion',
    'suggestion-dismissed',
  ] as const

  it('the defect- and suggestion-family names appear only in glyphs.ts and TorIcon.vue (as icon values)', () => {
    // icon positions only: an icon:/torIcon: literal, a static
    // name="…" attribute, or a literal inside a :name expression —
    // the WORD "suggestion" in prose or aria text is not a glyph use
    const offenders: string[] = []
    for (const f of walkSrc()) {
      const r = rel(f)
      if (r === 'src/lib/glyphs.ts' || r === 'src/components/ui/TorIcon.vue') continue
      const text = read(f)
      for (const name of RESERVED) {
        const used =
          new RegExp(`\\b(?:icon|torIcon):\\s*['"]${name}['"]`).test(text) ||
          text.includes(`name="${name}"`) ||
          [...text.matchAll(/:name="([^"]+)"/g)].some((m) =>
            m[1].replace(/[=!]==\s*'[^']*'/g, '').includes(`'${name}'`),
          )
        if (used)
          offenders.push(`${r}: '${name}' is reserved — render it through DefectStatusGlyph or DEFECT_STATE_GLYPH`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})

describe('glyphLaw 4 — the stopwatch stays time-only', () => {
  it("no component under defects/ renders the stopwatch (clock / lineTimeClockStopwatch)", () => {
    const offenders: string[] = []
    const defectsDir = join(SRC, 'components', 'defects')
    const walk = (dir: string): string[] => {
      const out: string[] = []
      for (const name of readdirSync(dir)) {
        const p = join(dir, name)
        if (statSync(p).isDirectory()) out.push(...walk(p))
        else out.push(p)
      }
      return out
    }
    for (const f of walk(defectsDir)) {
      if (!f.endsWith('.vue') && !f.endsWith('.ts')) continue
      const text = read(f)
      if (text.includes('lineTimeClockStopwatch') || text.includes("name=\"clock\"") || text.includes("'clock'"))
        offenders.push(`${rel(f)}: the stopwatch means TIME (History, Set up, duration, slow) — never a defect surface`)
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('no tab whose label is an entity renders the stopwatch', () => {
    const ENTITY_LABELS = ['Test runs', 'Test cases', 'Defects', 'Dashboards', 'Milestones', 'Storage']
    const offenders: string[] = []
    for (const f of walkSrc()) {
      if (!f.endsWith('.vue')) continue
      const text = read(f)
      for (const m of text.matchAll(/\{[^{}]*label:\s*'([^']+)'[^{}]*\}/g)) {
        if (!ENTITY_LABELS.includes(m[1])) continue
        const tab = m[0]
        if (tab.includes('lineTimeClockStopwatch') || /(?:icon|torIcon):\s*['"]clock['"]/.test(tab))
          offenders.push(`${rel(f)}: the "${m[1]}" tab is an ENTITY — wear ENTITY_GLYPH, never the stopwatch`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})

describe('glyphLaw 5 — DEFECT_STATE_GLYPH completeness (the §2a table)', () => {
  it('covers every wire state plus queue/dismissed/muted, with the ruled tones', () => {
    expect(Object.keys(DEFECT_STATE_GLYPH).sort()).toEqual(
      ['dismissed', 'fixed', 'invalid', 'known', 'muted', 'new', 'queue', 'verified'].sort(),
    )
    // the tone table (§2a): the lane colors, known riding failed
    expect(DEFECT_STATE_GLYPH.new.tone).toBe('failed')
    expect(DEFECT_STATE_GLYPH.known.tone).toBe('failed') // was broken — one lane, one red
    expect(DEFECT_STATE_GLYPH.fixed.tone).toBe('unstable')
    expect(DEFECT_STATE_GLYPH.verified.tone).toBe('passed')
    expect(DEFECT_STATE_GLYPH.invalid.tone).toBe('skipped')
    expect(DEFECT_STATE_GLYPH.queue.tone).toBe('unknown')
    expect(DEFECT_STATE_GLYPH.dismissed.tone).toBe('muted')
    expect(DEFECT_STATE_GLYPH.muted.tone).toBe('muted')
  })

  it('every state icon resolves in the TorIcon registry, and no two states share one', () => {
    const seen = new Map<string, string>()
    for (const [state, g] of Object.entries(DEFECT_STATE_GLYPH)) {
      expect(registryNames.has(g.icon), `DEFECT_STATE_GLYPH.${state} icon '${g.icon}' resolves in TorIcon`).toBe(
        true,
      )
      const owner = seen.get(g.icon)
      expect(
        owner,
        `states ${owner} and ${state} share the icon '${g.icon}' — the inner mark must tell them apart`,
      ).toBeUndefined()
      seen.set(g.icon, state)
    }
  })

  it('the icons are the ruled sources: the circle grammar reads Allure, the candidates Lucide', () => {
    // (the exact TorIcon → source pairs are pinned in
    // torIconRegistry.spec.ts; this pins the DESIGN table's backbone)
    expect(DEFECT_STATE_GLYPH.new.icon).toBe('defect-new')
    expect(DEFECT_STATE_GLYPH.known.icon).toBe('defect-open')
    expect(DEFECT_STATE_GLYPH.fixed.icon).toBe('defect-fixed')
    expect(DEFECT_STATE_GLYPH.verified.icon).toBe('defect-closed')
    expect(DEFECT_STATE_GLYPH.invalid.icon).toBe('defect-invalid')
    expect(DEFECT_STATE_GLYPH.queue.icon).toBe('suggestion')
    expect(DEFECT_STATE_GLYPH.dismissed.icon).toBe('suggestion-dismissed')
    expect(DEFECT_STATE_GLYPH.muted.icon).toBe('bell-off')
  })

  it('defectGlyph answers null for unknown states (no silent fallback glyph)', () => {
    expect(defectGlyph('known')).toEqual({ icon: 'defect-open', tone: 'failed' })
    expect(defectGlyph('dismissed')).toEqual({ icon: 'suggestion-dismissed', tone: 'muted' })
    expect(defectGlyph('warp-field')).toBeNull()
  })
})

describe('glyphLaw 6 — the raw-Allure ratchet (§2d.3)', () => {
  it('no file references raw allureIcons.* outside TorIcon.vue (the ratchet is closed at 0)', () => {
    // BASELINE: 0 since fix-icon-consistency (it was 28 when the
    // fix-defect-icon-system round left it — the audit then counted 128
    // references in 28 files, all migrated through the registry). The
    // gate can never rise again: the registry is the only importer.
    const BASELINE = 0
    const files: string[] = []
    for (const f of walkSrc()) {
      if (rel(f) === 'src/components/ui/TorIcon.vue') continue
      if (read(f).includes('allureIcons.')) files.push(rel(f))
    }
    expect(
      files,
      `${files.length} files import raw allureIcons.* (baseline ${BASELINE}): ${files.join(', ')} — migrate through TorIcon or torAllureId`,
    ).toEqual([])
  })
})

/** the package's real icon ids — the allure side of the registry must
 * point at real glyphs (extends torIconRegistry's own package check to
 * the lifecycle names) */
describe('glyphLaw 7 — the lifecycle sources exist in the pinned package', () => {
  it("the ruled allure ids are real (the DESIGN table backbone)", () => {
    const want: Record<string, string> = {
      lineAlertsNew: 'defect-new',
      lineShapesDotCircle: 'defect-open',
      lineAlertsFixed: 'defect-fixed',
      solidCheckCircle: 'defect-closed',
      solidMinusCircle: 'defect-invalid',
      lineDevBug2: 'bug',
    }
    const ids = new Set(Object.values(allureIcons) as readonly string[])
    for (const [key, concept] of Object.entries(want)) {
      const id = (allureIcons as Record<string, string>)[key]
      expect(id, `allureIcons.${key} exists`).toBeDefined()
      expect(ids.has(id), `allureIcons.${key} is in the package set`).toBe(true)
      expect(
        new RegExp(`'?${concept}'?:\\s*allureIcons\\.${key}\\b`).test(torSource),
        `TorIcon registers '${concept}' from allureIcons.${key}`,
      ).toBe(true)
    }
  })
})

/** THE SOURCE PIN (fix round, the opus review P1-1, DESIGN §2e): the
 *  reserved-NAMES law (glyphLaw 3) could not see a leak that arrives
 *  under a DIFFERENT name — the comparison-base mark rendered
 *  `dot`, which mapped to lineShapesDotCircle, so the base mark wore
 *  the defect-OPEN glyph while every reserved name stayed clean. The
 *  pin is therefore by SOURCE, not name: each of the five lifecycle
 *  SVG sources may be mapped by its ONE lifecycle name and nothing
 *  else in the registry.
 *
 *  THE REPORT-EXCEPTION ALLOWLIST (fix-icon-consistency 3.3): Allure's
 *  own status-change marks on REPORT surfaces — the run report's
 *  transition quick filter — are report parity by the written ruling
 *  (DESIGN.md §2a). They used to escape this pin by referencing the RAW
 *  ids outside the registry; now they are NAMED registry aliases and
 *  the exception is this explicit, tested list: `status-new` shares
 *  lineAlertsNew with `defect-new`, `status-fixed` shares
 *  lineAlertsFixed with `defect-fixed`. Nothing else may alias a
 *  lifecycle source. */
describe('glyphLaw 8 — the lifecycle sources are exclusive (pin by source)', () => {
  it('each of the five lifecycle SVG sources maps from its lifecycle name and only the listed report aliases', () => {
    // allure source id → EVERY registry name allowed to map it: the
    // lifecycle name first, then the report-exception aliases
    const EXCLUSIVE: Record<string, string[]> = {
      lineAlertsNew: ['defect-new', 'status-new'],
      lineShapesDotCircle: ['defect-open'],
      lineAlertsFixed: ['defect-fixed', 'status-fixed'],
      solidCheckCircle: ['defect-closed'],
      solidMinusCircle: ['defect-invalid'],
    }
    // the report aliases, by name → the status-family source they wear
    const REPORT_ALIASES: Record<string, string> = {
      'status-new': 'lineAlertsNew',
      'status-fixed': 'lineAlertsFixed',
      // these two sources are no lifecycle glyph's — a second name on
      // them breaks nothing; listed so the family is whole and tested
      'status-regressed': 'lineAlertsRegressed',
      'status-malfunctioned': 'lineAlertsMalfunctioned',
    }
    // every name→source pair on the registry's allure side
    const bySource = new Map<string, string[]>()
    for (const m of torSource.matchAll(/'?(\w[\w-]*)'?:\s*allureIcons\.(\w+)/g)) {
      const names = bySource.get(m[2]) ?? []
      names.push(m[1])
      bySource.set(m[2], names)
    }
    for (const [alias, source] of Object.entries(REPORT_ALIASES)) {
      // the alias EXISTS in the registry under its own name …
      expect(bySource.get(source), `the report alias '${alias}' maps allureIcons.${source}`).toContain(alias)
      // … and where its source is a lifecycle glyph's, it is on the allowlist
      const allowed = EXCLUSIVE[source]
      if (allowed) expect(allowed, `'${alias}' shares a lifecycle source — it must be listed`).toContain(alias)
    }
    // no stale allowlist entry: every listed name is the lifecycle name
    // itself or a real report alias
    for (const allowed of Object.values(EXCLUSIVE))
      for (const name of allowed)
        expect(name.startsWith('defect-') || name in REPORT_ALIASES, `'${name}' is listed but is no report alias`).toBe(true)

    for (const [source, allowed] of Object.entries(EXCLUSIVE)) {
      // the guard against vacuous passes: the lifecycle name itself
      // must be FOUND mapping its source (a broken regex must fail,
      // not silently pass)
      expect(
        bySource.get(source),
        `allureIcons.${source} must be mapped by '${allowed[0]}' — the walk found nothing; the TorIcon registry table changed shape`,
      ).toContain(allowed[0])
      const names = (bySource.get(source) ?? []).filter((n) => !allowed.includes(n))
      expect(
        names,
        `allureIcons.${source} is mapped only by ${allowed.join(' / ')} — these names alias it too: ${names.join(', ')}. ` +
          'The circle family is the defect lifecycle\'s alone (DESIGN §2a/§2e): pick a non-lifecycle glyph.',
      ).toEqual([])
    }
  })
})

// ── glyphLaw 9 — no typed arrow in app UI (fix-icon-consistency fix round 1) ──
// A dropdown caret is the registry's `chevron-down` (TorIcon, rung 12 or
// 14), never a typed unicode character: the typed '▾' drew a second arrow
// style right beside the registry chevrons (the owner's "style is not
// always consistent"). The scan reads TEMPLATE element text only — a
// comment, a code sample in a script string or a data arrow (↑ ↓ deltas)
// is not a caret. The regex also catches the HTML-entity spellings.
const TYPED_CARET = /[▾▸▴▼▲⌄⏷⏶˅˄]|&#(?:9662|9656|9652|9660|9650|x25be|x25b8|x25b4|x25bc|x25b2);|&(?:blacktriangledown|blacktriangleright|blacktriangle);/i

/**
 * Template element text that is JUST a caret glyph. The template body is
 * scanned as ONE string (comments blanked, newlines kept), so a caret on
 * its own line (`<button>\n  ▾\n</button>`) is caught. Two arms:
 *  1. text between `>` and `<` (the node's text, any number of lines);
 *  2. string literals inside `{{ … }}` (`{{ open ? '▾' : '▸' }}`).
 * LIMIT: a caret built in script (a computed returning '▾') is not a
 * template site and is not scanned.
 */
export function typedCaretSites(file: string, content: string): string[] {
  const at = Math.max(0, content.search(/^<template\b/m))
  const lead = content.slice(0, at).split('\n').length - 1 // lines before the template
  const tpl = content.slice(at)
  const end = tpl.lastIndexOf('</template>')
  const body = (end < 0 ? tpl : tpl.slice(0, end)).replace(/<!--[\s\S]*?-->/g, (c) => c.replace(/[^\n]/g, ' '))
  const lines = new Set<number>()
  const lineOf = (offset: number) => lead + body.slice(0, offset).split('\n').length
  const scan = (re: RegExp, pick: (m: RegExpMatchArray) => { text: string; off: number }) => {
    for (const m of body.matchAll(re)) {
      const { text, off } = pick(m)
      const g = new RegExp(TYPED_CARET.source, 'gi')
      for (const c of text.matchAll(g)) lines.add(lineOf(off + c.index!))
    }
  }
  // arm 1: text runs between > and <
  scan(/>([^<>]*)</g, (m) => ({ text: m[1]!, off: m.index! + 1 }))
  // arm 2: quoted literals inside {{ }}
  for (const m of body.matchAll(/\{\{([\s\S]*?)\}\}/g)) {
    const inner = m[1]!
    for (const q of inner.matchAll(/(['"`])((?:\\.|(?!\1)[^\\])*)\1/g)) {
      const off = m.index! + 2 + q.index! + 1
      for (const c of q[2]!.matchAll(new RegExp(TYPED_CARET.source, 'gi'))) lines.add(lineOf(off + c.index!))
    }
  }
  return [...lines].sort((x, y) => x - y).map((n) => `${file}:${n}`)
}

describe('glyphLaw 9 — a caret is the registry chevron, never a typed glyph', () => {
  it('the scan catches a planted typed caret (and ignores comments)', () => {
    const planted = '<template>\n  <span class="c"\n  >▾</span>\n  <!-- Flat ▾ -->\n  <b>↑ 3</b>\n</template>'
    expect(typedCaretSites('x.vue', planted)).toEqual(['x.vue:3'])
    expect(typedCaretSites('y.vue', '<template><i>▾</i></template>')).toEqual(['y.vue:1'])
    expect(typedCaretSites('z.vue', '<template><i>&#9662;</i></template>')).toEqual(['z.vue:1'])
  })

  it('catches a caret on its own line (multi-line element text)', () => {
    const planted = '<template>\n  <div>\n    <button>\n      ▾\n    </button>\n  </div>\n</template>'
    expect(typedCaretSites('m.vue', planted)).toEqual(['m.vue:4'])
  })

  it('catches a caret inside a {{ }} string literal', () => {
    const planted = "<template>\n  <div>\n    <b>{{ open ? '▾' : '▸' }}</b>\n  </div>\n</template>"
    expect(typedCaretSites('i.vue', planted)).toEqual(['i.vue:3'])
    const multi = '<template>\n  <b>\n    {{\n      open ? "▴" : "ok"\n    }}\n  </b>\n</template>'
    expect(typedCaretSites('j.vue', multi)).toEqual(['j.vue:4'])
  })

  it('no .vue template in src/ carries a typed caret', () => {
    const hits = walkSrc()
      .filter((f) => f.endsWith('.vue'))
      .flatMap((f) => typedCaretSites(rel(f), read(f)))
    expect(hits, 'use <TorIcon name="chevron-down" :size="12|14" /> (typed carets are forbidden)').toEqual([])
  })
})
