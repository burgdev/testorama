/**
 * THE two-sided law honesty test (add-design-system S2, §4.3): every
 * law FLAGS a violating fixture AND PASSES a clean one — a scan that
 * over- or under-matches fails BEFORE it gates anyone (the round-1
 * L2 lesson: a grammar matching `valid`/`grid` would have flagged
 * lines that can never be fixed).
 *
 * The pairs run the REAL scanners over synthetic files, including the
 * round-2/3 wideners: L2's `.value`, the parenthesized `|| ''` /
 * `?? ''` short-circuits, the `!`/`?` assertion markers, and the
 * optional-chaining dotted path `(row?.caseId || '').slice(0, 8)`.
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { runLaw, reachOf, missingSince, migratedPaths, textOutsideBlocks, waivedCountOf, l21CrossFilePlacements, l21CrossFilePlacementsWithCounts, type Files, type LawContext } from './designLaw/scan'
import { ANATOMY_LAW_IDS, LAW_IDS, L39_GRAMMAR_LINE, type AnatomyLawId } from './designLaw/laws'
import {
  ANATOMY_EXEMPT,
  KEPT_FILES,
  L27_LICENSED_FILES,
  L28_LICENSED_FILES,
  L32_LICENSED_FILES,
  L36_LICENSED_FILES,
  MIGRATED_VIEWS,
  type MigratedView,
} from './designLaw/migratedViews'

const V = 'web/src/fixture/violating.vue'
const C = 'web/src/fixture/clean.vue'

function pair(violating: string, clean: string): Files {
  return new Map([
    [V, violating],
    [C, clean],
  ])
}

/** bare rules placed in the fixture's style section: since G6
 *  (fix-l21-scanner-class-fills) L21 and L22 read a .vue's `<style>`
 *  sections alone, never its template or script, as a component's rules
 *  stand */
const sheet = (css: string): string => `<style>\n${css}\n</style>`

function expectFlags(law: Parameters<typeof runLaw>[0], files: Files, file = V): void {
  const hits = runLaw(law, files).filter((v) => v.file === file)
  expect(hits.length, `${law} must flag the violating fixture`).toBeGreaterThan(0)
}

function expectClean(law: Parameters<typeof runLaw>[0], files: Files, file = C): void {
  const hits = runLaw(law, files).filter((v) => v.file === file)
  expect(hits, `${law} must pass the clean fixture:\n${hits.map((h) => `${h.line}: ${h.text}`).join('\n')}`).toHaveLength(0)
}

describe('the law grammars — every law flags + passes (§4.3)', () => {
  it('L1: the id format lives in one file', () => {
    const files = pair(
      `const label = \`(RUN-\${id.slice(-7)})\``,
      `const label = shortId('run', id)`,
    )
    expectFlags('L1', files)
    expectClean('L1', files)
  })

  it('L2: every front-cut shape flags; semantic names pass', () => {
    const violating = [
      'const a = resultId.slice(0, 8)',
      'const b = row.caseId?.slice(0,10)',
      'const c = caseId.value.slice(0, 10)',
      "const d = (suggestion.defectId || '').slice(0, 10)",
      "const e = (row?.caseId || '').slice(0, 8)",
      "const f = (x.linkId ?? '').substring(0, 6)",
      'const g = s.defectId!.slice(0, 10)',
      'const h = caseIds.substring(0, 4)',
      'const i = myId.substr(0, 3)',
    ].join('\n')
    const clean = [
      'const a = valid.slice(0, 3)',
      'const b = grid.slice(0, 2)',
      'const c = shortId("run", row.testrunId)',
      'const d = name.slice(0, 10)',
      'const e = body.slice(0, 11)',
      '// a waiver still counts, but never lists: see the waiver test below',
    ].join('\n')
    const files = pair(violating, clean)
    const hits = runLaw('L2', files)
    expect(hits.length).toBe(9) // every shape, counted
    expectClean('L2', files)
  })

  it('L3: one clipboard', () => {
    const files = pair(
      `await navigator.clipboard.writeText(id)\ndocument.execCommand('copy')`,
      `const ok = await copyText(id, btn)`,
    )
    expectFlags('L3', files)
    expectClean('L3', files)
  })

  it('L4: one outside-click engine (document AND window, click/pointerdown/mousedown/touchstart)', () => {
    const files = pair(
      `document.addEventListener('click', h)\nwindow.addEventListener('pointerdown', h)`,
      `layers.ownsTheOutsideClose()`,
    )
    expectFlags('L4', files)
    expectClean('L4', files)
  })

  it('L5: the tier allowlist (router imports, api/stores/views, the root shelf)', () => {
    const files = new Map<string, string>([
      ['web/src/components/ui/Bad.vue', `import { useRoute } from 'vue-router'\nimport { api } from '@/api/client'\nimport Weird from '@/components/ToastStack.vue'\nimport Old from '@/components/EmptyState.vue'\nimport Letter from '@/components/report/StatusLetter.vue'`],
      ['web/src/components/ui/Good.vue', `import { RouterLink, type RouteLocationRaw } from 'vue-router'\nimport { shortId } from '@/lib/entityId'\nimport TorIcon from '@/components/ui/TorIcon.vue'\nimport { NPopover } from 'naive-ui'\nimport { announce } from '@/components/ui/layers'`],
    ])
    const hits = runLaw('L5', files)
    // 5 = the router's useRoute, the api client, ToastStack (the OLD
    // shelf rule) + EmptyState and report/StatusLetter (the ROOT and
    // REPORT generics the S7 review pinned: restoring the deleted
    // shelf sets must FAIL this fixture — both sides of the law)
    expect(hits.filter((h) => h.file.endsWith('Bad.vue')).length).toBe(5)
    expect(hits.filter((h) => h.file.endsWith('Good.vue'))).toHaveLength(0)
  })

  it('L6: one null mark', () => {
    const files = pair(
      `const none = '—'`,
      `import { EMPTY_VALUE } from '@/lib/format'`,
    )
    expectFlags('L6', files)
    expectClean('L6', files)
  })

  it('L7: one tone map (the dead hex fallback)', () => {
    const files = pair(
      `color: var(--tor-status-unstable-text, #b45309);`,
      `color: var(--tor-status-unstable-text);`,
    )
    expectFlags('L7', files)
    expectClean('L7', files)
  })

  it('L8: breakpoints 640 / 1023 only', () => {
    const files = pair(
      `@media (max-width: 720px) { }`,
      `@media (max-width: 640px) { }\n@media (max-width: 1023px) { }\n@media (min-width: 1024px) { }`,
    )
    expectFlags('L8', files)
    expectClean('L8', files)
  })

  it('L10: motion through tokens (raw curves/durations)', () => {
    const files = pair(
      `transition: opacity 200ms cubic-bezier(0.25, 1, 0.5, 1);\nanimation: fade 0.3s ease;`,
      `transition: opacity var(--tor-motion-base) var(--tor-ease-out);`,
    )
    expectFlags('L10', files)
    expectClean('L10', files)
  })

  it('L11: no layout animation (all included — it silently animates later adds)', () => {
    const files = pair(
      `transition: all 120ms;\ntransition: max-height 200ms;\ntransition: 200ms;`,
      `transition: opacity var(--tor-motion-base), transform var(--tor-motion-base);`,
    )
    const hits = runLaw('L11', files)
    expect(hits.length).toBe(3)
    expectClean('L11', files)
  })

  it('L12: one keyframe set', () => {
    const files = pair(`@keyframes my-fade { }`, `<div class="tor-fade"></div>`)
    expectFlags('L12', files)
    expectClean('L12', files)
  })

  it('L13: the type ladder (weights + tracking)', () => {
    const files = pair(
      `font-weight: 650;\nletter-spacing: 0.08em;`,
      `font-weight: 500;\nletter-spacing: var(--tor-tracking-caps);\nletter-spacing: 0;`,
    )
    const hits = runLaw('L13', files)
    expect(hits.length).toBe(2)
    expectClean('L13', files)
  })

  it('L14: one focus ring (focus outlines + .tor-row-on shadows)', () => {
    const violating = `.x:focus-visible {\n  outline: 2px solid red;\n}\n.r.tor-row-on {\n  box-shadow: 0 0 0 2px teal;\n}`
    const clean = `.x:focus-visible {\n  background: var(--color-control-bg-hover);\n}\n.r.tor-row-on {\n  background: var(--color-row-bg-selected);\n}`
    const files = pair(violating, clean)
    const hits = runLaw('L14', files)
    expect(hits.length).toBe(2)
    expectClean('L14', files)
  })

  it('L15: one Esc/key owner', () => {
    const files = pair(
      `document.addEventListener('keydown', h)`,
      `const closed = escThroughTheLayerStack()`,
    )
    expectFlags('L15', files)
    expectClean('L15', files)
  })

  it('L16: one modal engine', () => {
    const files = pair(`<NModal v-model:show="open" />`, `<TorDialog transient />`)
    expectFlags('L16', files)
    expectClean('L16', files)
  })

  it('L17: one containment (useFocusTrap + role=dialog)', () => {
    const files = new Map<string, string>([
      [V, `import { useFocusTrap } from '@/composables/useFocusTrap'\n<div role="dialog"></div>`],
      [C, `import { pushLayer } from '@/components/ui/layers'\n<TorPopover kind="dialog" />`],
    ])
    const hits = runLaw('L17', files)
    expect(hits.length).toBe(2)
    expectClean('L17', files)
  })

  it('L18: no native dialogs', () => {
    const files = pair(
      `if (window.confirm('Delete?')) del()\nalert('nope')\nprompt('rename')`,
      `askInline({ discard: () => del() })`,
    )
    expectFlags('L18', files)
    expectClean('L18', files)
  })

  it('L19: open state declared (TorSheet/TorFullscreen bind the URL)', () => {
    const files = pair(`<TorSheet v-model:open="s" />`, `<TorSheet v-model:open="s" url-key="summary" />`)
    expectFlags('L19', files)
    expectClean('L19', files)
  })

  it('L20: one chrome-off spelling', () => {
    const files = pair(
      `router.push({ query: { nav: '0' } })\nrouter.push({ query: { zen: '1' } })`,
      `router.push(withFlags(route, { page: 2 }))`,
    )
    expectFlags('L20', files)
    expectClean('L20', files)
  })

  it('L21: the muted-on-fill law (same-block, compound-descendant, template child)', () => {
    const violating = [
      // arm 1 — same-block: the fill and the muted color in ONE rule
      `.chip {\n  background: var(--color-control-bg);\n  color: var(--color-text-muted);\n}`,
      // arm 2 — compound descendant: `.trigger .label` under a `.trigger` fill
      `.trigger {\n  background: var(--color-control-bg);\n}\n.trigger .label {\n  color: var(--color-text-muted);\n}`,
      // status -bg-subtle fills count too
      `.tint {\n  background: var(--color-status-failed-bg-subtle);\n  color: var(--color-text-muted);\n}`,
    ].join('\n')
    const clean = [
      // muted on a SURFACE stays licensed
      `.note {\n  color: var(--color-text-muted);\n}`,
      // the fill grammar with secondary text — the law's prescribed step
      `.chip {\n  background: var(--color-control-bg);\n  color: var(--color-text-secondary);\n}`,
      // hover-conditional fills are outside the grammar (transient states)
      `.row:hover {\n  background: var(--color-control-bg-hover);\n}\n.row .cell {\n  color: var(--color-text-muted);\n}`,
      // disabled controls are WCAG-exempt
      `.btn:disabled {\n  background: var(--color-control-bg);\n  color: var(--color-text-muted);\n}`,
    ].join('\n')
    const files = pair(sheet(violating), sheet(clean))
    const hits = runLaw('L21', files)
    expect(hits.length).toBe(3) // every arm, counted
    expectClean('L21', files)
  })

  it('L21: the template arm — a flat child class under a fill element', () => {
    const violating = [
      '<template>',
      '  <div class="well">',
      '    <label class="fld"><span>Hint words</span></label>',
      '  </div>',
      '</template>',
      '<style>',
      '.well { background: var(--color-control-bg); }',
      '.fld { color: var(--color-text-muted); }',
      '</style>',
    ].join('\n')
    const clean = [
      '<template>',
      '  <div class="well">',
      '    <label class="fld"><span>Hint words</span></label>',
      '  </div>',
      '</template>',
      '<style>',
      '.well { background: var(--color-control-bg); }',
      '.fld { color: var(--color-text-secondary); }',
      '</style>',
    ].join('\n')
    const files = pair(violating, clean)
    expectFlags('L21', files)
    expectClean('L21', files)
  })

  it('L21: the template arm — icon-only glyphs sit outside the TEXT law', () => {
    const files = new Map<string, string>([
      [V, [
        '<template>',
        '  <div class="well">',
        '    <span class="glyph"><svg /></span>',
        '  </div>',
        '</template>',
        '<style>',
        '.well { background: var(--color-control-bg); }',
        '.glyph { color: var(--color-text-muted); }',
        '</style>',
      ].join('\n')],
      [C, ''],
    ])
    expectClean('L21', files)
  })

  it('L21: the template arm — G1 (fix-web-followups 4): a state fill ON the muted rule\'s own element that paints its own colour exempts that placement; a child under the fill, a state rule with no colour of its own, a second muted rule on the state compound, and the class bare under another fill each keep the hit', () => {
    const doc = (body: string, css: string): string => ['<template>', body, '</template>', '<style>', css, '</style>'].join('\n')
    const base = '.dstate { color: var(--color-text-muted); }'
    const state = '.dstate.pinned { background: var(--color-accent-bg-subtle); color: var(--color-intent-primary-text); }'
    const well = '.well { background: var(--color-control-bg); }'
    const pinned = '<span class="dstate pinned">Pinned words</span>'
    const hits = (body: string, css: string): number => runLaw('L21', pair(doc(body, css), '')).length
    // EXEMPT (the CaseDescriptionCard shape): the only placement is the
    // same element's state rule, which paints its own colour when it fills
    expect(hits(pinned, `${base}\n${state}`)).toBe(0)
    // NEAR 1: a muted element under ANOTHER element's fill
    expect(hits(`<div class="well">${pinned}</div>`, `${base}\n${state}\n${well}`)).toBe(1)
    // NEAR 2: the state rule fills but paints no colour of its own: the
    // muted base would paint on the fill
    expect(hits(pinned, `${base}\n.dstate.pinned { background: var(--color-accent-bg-subtle); }`)).toBe(1)
    // NEAR 3: a second muted rule on the state rule's own compound would
    // win there: the exemption is withdrawn
    expect(hits(pinned, `${base}\n${state}\n.dstate.pinned.is-editing { color: var(--color-text-muted); }`)).toBe(1)
    // NEAR 4: the class also sits bare under another filled element
    expect(hits(`${pinned}\n<div class="well"><span class="dstate">Bare words</span></div>`, `${base}\n${state}\n${well}`)).toBe(1)
  })

  it('L21: the template arm — G3 (fix-l21-scanner-class-fills): a fill that arrives through a :class binding is read (the RunSwitcher row shape): the row’s static class plus its bound state completes the fill rule, and the muted word inside flags; the word on the secondary tier passes', () => {
    const doc = (when: string): string => [
      '<template>',
      '  <ul>',
      '    <li v-for="r in rows" :key="r.id" class="row" :class="{ active: r.id === activeId }">',
      '      <span class="when">3 minutes ago</span>',
      '    </li>',
      '  </ul>',
      '</template>',
      '<style>',
      '.row.active { background: var(--color-control-bg-hover); }',
      when,
      '</style>',
    ].join('\n')
    const files = pair(doc('.when { color: var(--color-text-muted); }'), doc('.when { color: var(--color-text-secondary); }'))
    const hits = runLaw('L21', files)
    expect(hits.map((h) => h.text)).toEqual(['.when (muted inside a fill element)'])
    expect(hits.every((h) => h.file === V)).toBe(true)
    expectClean('L21', files)
  })

  it('L21: the template arm — G3, the binding reader reads what is written and nothing else: every readable shape’s token completes a fill and flags; every opaque shape states nothing (a fill named for what a wrong reader would state passes); a literal in an object’s value is never a class', () => {
    const doc = (tag: string, fill: string): string => ['<template>', `  <div ${tag}><span class="when">Quiet words</span></div>`, '</template>', '<style>', `${fill} { background: var(--color-control-bg-hover); }`, '.when { color: var(--color-text-muted); }', '</style>'].join('\n')
    const flags = (tag: string, fill: string): boolean => runLaw('L21', pair(doc(tag, fill), '')).length > 0
    // READABLE: the token the binding states completes a fill rule named for it
    for (const [shape, tag, fill] of [
      ['a bare object key', 'class="row" :class="{ active: on }"', '.row.active'],
      ['a quoted object key', 'class="row" :class="{ \'is-on\': on }"', '.row.is-on'],
      ['a shorthand object key', 'class="row" :class="{ embed }"', '.row.embed'],
      ['an array’s string element', 'class="row" :class="[\'wide\', \'tall\']"', '.row.tall'],
      ['a conditional’s string branch', 'class="row" :class="on ? \'open\' : \'shut\'"', '.row.shut'],
      ['a conditional’s undefined branch states nothing, its string branch does', 'class="row" :class="on ? \'open\' : undefined"', '.row.open'],
      ['a concatenation’s string operand', 'class="row" :class="(x || \'k\') + (y ? \' live\' : \'\')"', '.row.live'],
      ['a concatenation’s other operand', 'class="row" :class="(x || \'k\') + (y ? \' live\' : \'\')"', '.row.k'],
      ['a template literal that does not interpolate', 'class="row" :class="`tor-btn`"', '.row.tor-btn'],
      ['a nested object in an array', 'class="row" :class="[\'wide\', { picked: p }]"', '.row.picked'],
      ['the v-bind:class spelling', 'class="row" v-bind:class="{ active: on }"', '.row.active'],
      ['a single-quoted attribute', 'class=\'row\' :class=\'{ active: on }\'', '.row.active'],
      ['a multi-line object', 'class="row"\n       :class="{\n         active: on,\n       }"', '.row.active'],
    ] as const) {
      expect(flags(tag, fill), `${shape}: ${fill} is a fill the binding completes`).toBe(true)
    }
    // OPAQUE: nothing is stated, so a fill named for what a wrong reader
    // would state (the name, the member, the call’s argument, the computed
    // key, the template’s head, the value’s literal) passes
    for (const [shape, tag, fill] of [
      ['a bare name', 'class="row" :class="cls"', '.row.cls'],
      ['a member expression', 'class="row" :class="row.cls"', '.row.cls'],
      ['an indexed member', 'class="row" :class="items.gaps[i]"', '.row.gaps'],
      ['a call', 'class="row" :class="tone(\'on\')"', '.row.on'],
      ['a call’s callee', 'class="row" :class="toneClass(on)"', '.row.toneClass'],
      ['a computed key', 'class="row" :class="{ [\'dyn\']: on }"', '.row.dyn'],
      ['an interpolating template literal', 'class="row" :class="`t-${x}`"', '.row.t-'],
      ['an interpolating template literal', 'class="row" :class="`t-${x}`"', '.row.x'],
      ['a literal inside an interpolation', 'class="row" :class="`t-${x === \'on\' ? \'a\' : \'b\'}`"', '.row.on'],
      ['a literal in an object’s value', 'class="row" :class="{ on: view === \'table\' }"', '.row.table'],
      ['a literal in an array element’s comparison', 'class="row" :class="[a === \'x\', b]"', '.row.x'],
      ['a literal in a conditional’s condition', 'class="row" :class="view === \'table\' ? \'list\' : \'grid\'"', '.row.table'],
      ['an object in a value', 'class="row" :class="{ cls: { table: on } }"', '.row.table'],
    ] as const) {
      expect(flags(tag, fill), `${shape}: ${fill} is no fill the binding completes`).toBe(false)
    }
    // the value's own KEY still states: the same binding over a fill named for it flags
    expect(flags('class="row" :class="{ on: view === \'table\' }"', '.row.on')).toBe(true)
    expect(flags('class="row" :class="{ cls: { table: on } }"', '.row.cls')).toBe(true)
    // a static class beside the binding is read as today
    expect(flags('class="row wide" :class="cls"', '.row.wide')).toBe(true)
  })

  it('L21: the template arm — G3, the binding reader ALWAYS advances: it ends on every binding of the tree and on the shapes a value-reader can lose its way in (an unterminated bracket, string or template; a comparison inside an array; a nested template)', () => {
    const bindings: string[] = []
    const collect = (dir: string): void => {
      for (const name of readdirSync(dir)) {
        const full = join(dir, name)
        if (statSync(full).isDirectory()) {
          collect(full)
          continue
        }
        if (!name.endsWith('.vue')) continue
        for (const m of readFileSync(full, 'utf8').matchAll(/(?:^|\s)(:|v-bind:)class\s*=\s*(["'])([\s\S]*?)\2/g)) {
          bindings.push(`${m[1]}class=${m[2]}${m[3]}${m[2]}`)
        }
      }
    }
    collect(join(import.meta.dirname, '..', 'src'))
    expect(bindings.length, 'the tree’s :class / v-bind:class bindings, by attribute').toBeGreaterThan(300)
    const nasty = [
      ':class="{ active:"', // an unterminated object
      ":class='['", // an unterminated array
      ':class="\'unterminated', // an unterminated string
      ':class="`t-${', // an unterminated template
      ':class="`a${`b${c}`}d`"', // a nested template
      ':class="`x${ y(\'{\') }z`"', // a brace inside an interpolation’s string
      ':class="[a === b, \'x\']"', // the first prototype spun here
      ':class="{ \'k\': v === \'w\', [c]: d }"', // a computed key beside a value
      ':class="a ? b : c ? \'d\' : \'e\'"', // nested conditionals
      ':class="/re/ ? \'a\' : \'b\'"', // a regex condition
      ':class="x in { \'a\': 1 } ? \'b\' : \'c\'"', // a keyword operator
      ':class="(("',
      ':class="}}"',
      ':class="{{"',
      ':class="\'\\\'\'"', // an escaped quote
      ':class="=>"',
      ':class="{ \'a\': x ? { \'b\': y } : [c, { \'d\': z }] }"', // branches of every kind
    ]
    // one element per binding; the words test places nothing (no fill rule
    // is written), so the pin is the reader’s end, not its verdicts
    const tpl = [...bindings, ...nasty].map((attr, k) => `<div class="row" data-k="${k}" ${attr}><span class="when">w</span></div>`).join('\n')
    const files = new Map<string, string>([[V, ['<template>', tpl, '</template>', '<style>', '.when { color: var(--color-text-muted); }', '</style>'].join('\n')]])
    const started = performance.now()
    expect(() => runLaw('L21', files)).not.toThrow()
    // the landed arm reads the whole tree in about 400 ms: every binding of
    // the tree, read in one file, stays far inside the gate's budget
    expect(performance.now() - started).toBeLessThan(5_000)
  })

  it('L21: G4 (fix-l21-scanner-class-fills): a conditional pseudo-class excludes its comma part alone — `.row:hover, .row.on` keeps `.row.on` a fill at rest in every place a fill rule is collected (the template arm, the compound-descendant arm, a global sheet), and a muted word under a static `row on` element flags; a hover-only fill rule passes as before', () => {
    const doc = (rowClass: string, css: string): string => ['<template>', `  <div class="${rowClass}"><span class="when">Quiet words</span></div>`, '</template>', '<style>', css, '</style>'].join('\n')
    const muted = '.when { color: var(--color-text-muted); }'
    const texts = (files: Files): string[] => runLaw('L21', files).filter((v) => v.file === V).map((v) => v.text)
    // the template arm: the state part of a mixed list is a fill at rest
    expect(texts(pair(doc('row on', '.row:hover, .row.on { background: var(--color-control-bg-hover); }\n' + muted), ''))).toEqual(['.when (muted inside a fill element)'])
    // the order of the parts is nothing
    expect(texts(pair(doc('row on', '.row.on, .row:hover { background: var(--color-control-bg-hover); }\n' + muted), ''))).toEqual(['.when (muted inside a fill element)'])
    // the compound-descendant arm reads the same rule so
    expect(texts(pair(doc('row on', '.row:hover, .row.on { background: var(--color-control-bg-hover); }\n.row.on .when { color: var(--color-text-muted); }'), ''))).toEqual(['.row.on .when (muted under a fill rule)'])
    // a global sheet's mixed list feeds the file's template arm too
    const global = new Map<string, string>([
      [V, doc('g-row on', muted)],
      ['web/src/styles/base.css', '.g-row:hover, .g-row.on { background: var(--color-control-bg); }'],
    ])
    expect(texts(global)).toEqual(['.when (muted inside a fill element)'])
    // a hover-only fill is transient: outside the grammar, as before
    expect(texts(pair(doc('row', '.row:hover { background: var(--color-control-bg-hover); }\n' + muted), ''))).toEqual([])
    expect(texts(pair(doc('row', '.row:focus-within, .row:active { background: var(--color-control-bg-hover); }\n' + muted), ''))).toEqual([])
    // a conditional part on its own still paints nothing at rest: the state class alone is no fill
    expect(texts(pair(doc('row', '.row:hover, .row.on { background: var(--color-control-bg-hover); }\n' + muted), ''))).toEqual([])
  })

  it('L21: G5 (fix-l21-scanner-class-fills), the step-up line: a muted word under an ANCESTOR’s fill passes when the file steps it up on that fill (exactly the fill’s compound, then the word’s, more classes, a colour of its own); G1’s same-element shape with its state class BOUND passes too; the three hand-fixed files of the tree pass with the scan green', () => {
    const doc = (body: string, css: string): string => ['<template>', body, '</template>', '<style>', css, '</style>'].join('\n')
    const hits = (body: string, css: string): number => runLaw('L21', pair(doc(body, css), '')).length
    const base = '.when { color: var(--color-text-muted); }'
    const fill = '.row.active { background: var(--color-control-bg-hover); }'
    const step = '.row.active .when { color: var(--color-text-secondary); }'
    const row = '<div class="row" :class="{ active: on }"><span class="when">Quiet words</span></div>'
    // EXEMPT: the step-up shape, the row’s state bound
    expect(hits(row, `${base}\n${fill}\n${step}`)).toBe(0)
    // … beside a muted rule whose attribute value carries a hash: an attribute is no id
    expect(hits(row, `${base}\n${fill}\n${step}\n.lnk[href='#'] { color: var(--color-text-muted); }`)).toBe(0)
    // the same on a static state class
    expect(hits('<div class="row active"><span class="when">Quiet words</span></div>', `${base}\n${fill}\n${step}`)).toBe(0)
    // the pickers’ shape: the hover part beside the at-rest part in one rule
    expect(hits(row, `${base}\n${fill}\n.row:hover .when,\n.row.active .when {\n  color: var(--color-text-secondary);\n}`)).toBe(0)
    // two filled states, each with its step-up
    expect(hits('<div class="row" :class="{ active: on, picked: p }"><span class="when">Quiet words</span></div>', `${base}\n${fill}\n.row.picked { background: var(--color-control-bg-hover); }\n${step}\n.row.picked .when { color: var(--color-text-secondary); }`)).toBe(0)
    // a muted rule of two parts, stepped up per part (the pickers’ `-type, -tag` shape)
    expect(hits('<div class="row" :class="{ active: on }"><span class="tag">Tag</span><span class="mark">Mark</span></div>', [`.tag,`, `.mark { color: var(--color-text-muted); }`, fill, `.row.active .tag,`, `.row.active .mark { color: var(--color-text-secondary); }`].join('\n'))).toBe(0)
    // G1's same-element shape, its state class BOUND: the state rule fills and paints its own colour
    expect(hits('<span class="dstate" :class="{ pinned: p }">Pinned words</span>', '.dstate { color: var(--color-text-muted); }\n.dstate.pinned { background: var(--color-accent-bg-subtle); color: var(--color-intent-primary-text); }')).toBe(0)
    // and its near shapes keep the hit with the state class bound: a child under the fill, a state rule with no colour of its own, a second muted rule on the state compound
    const dstate = '<span class="dstate" :class="{ pinned: p }">Pinned words</span>'
    const dBase = '.dstate { color: var(--color-text-muted); }'
    const dState = '.dstate.pinned { background: var(--color-accent-bg-subtle); color: var(--color-intent-primary-text); }'
    expect(hits(`<div class="well">${dstate}</div>`, `${dBase}\n${dState}\n.well { background: var(--color-control-bg); }`)).toBe(1)
    expect(hits(dstate, `${dBase}\n.dstate.pinned { background: var(--color-accent-bg-subtle); }`)).toBe(1)
    // … a state rule whose colour is `inherit` paints no colour of its own (the landed lookahead read it as one)
    expect(hits(dstate, `${dBase}\n.dstate.pinned { background: var(--color-accent-bg-subtle); color: inherit; }`)).toBe(1)
    expect(hits(dstate, `${dBase}\n.dstate.pinned { background: var(--color-accent-bg-subtle); color:inherit; }`)).toBe(1)
    expect(hits(dstate, `${dBase}\n${dState}\n.dstate.pinned.is-editing { color: var(--color-text-muted); }`)).toBe(1)
    // THE TREE’s nine hand-fixed rules (fix-run-switcher-row-semantics,
    // fix-group-by-picker-a11y, fix-group-by-picker-body-inset) pass: the
    // three files and the three global sheets, read as the gate reads them
    const tree = new Map<string, string>()
    for (const rel of ['components/report/RunSwitcher.vue', 'components/filter/TorGroupByPicker.vue', 'components/filter/TorFilterPicker.vue', 'styles/base.css', 'styles/tokens.css', 'styles/detail-chrome.css']) {
      tree.set(`web/src/${rel}`, readFileSync(join(import.meta.dirname, '..', 'src', rel), 'utf8'))
    }
    const treeHits = runLaw('L21', tree)
    expect(treeHits.map((h) => `${h.file}:${h.line} ${h.text}`)).toEqual([])
  })

  it('L21: G5, what the line cannot read keeps the hit: the step-up on another state, a contender, a hover-only step-up, an attribute-state step-up, color: inherit, an intermediate compound or an extra class in the step-up, a step-up for another descendant, a muted part with a pseudo-class, an equal count, a muted id and a second filled state without its step-up each flag; `.row .when` under `.row.active .when` passes (the clean side of the count)', () => {
    const doc = (body: string, css: string): string => ['<template>', body, '</template>', '<style>', css, '</style>'].join('\n')
    const row = '<div class="row" :class="{ active: on, picked: p }"><span class="when">Quiet words</span></div>'
    const base = '.when { color: var(--color-text-muted); }'
    const fill = '.row.active { background: var(--color-control-bg-hover); }'
    const step = '.row.active .when { color: var(--color-text-secondary); }'
    const hits = (css: string): string[] => runLaw('L21', pair(doc(row, css), '')).map((h) => h.text)
    // THE CLEAN SIDE OF THE COUNT: a two-class muted rule under a three-class step-up
    expect(hits(`.row .when { color: var(--color-text-muted); }\n${fill}\n${step}`)).toEqual([])
    // NEAR: the step-up on another state alone
    expect(hits(`${base}\n${fill}\n.row.picked .when { color: var(--color-text-secondary); }`)).toEqual(['.when (muted inside a fill element)'])
    // NEAR: a contender, another muted rule at least as specific on the filled site (the contender
    // itself is the compound-descendant arm's hit; the plain rule's hit is the withdrawn exemption)
    expect(hits(`${base}\n${fill}\n${step}\n.row.active .when.is-x { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    // … spelled across two ancestor compounds (the same count as the step-up)
    expect(hits(`${base}\n${fill}\n${step}\n.row .active .when { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    // NEAR: a hover-only step-up
    expect(hits(`${base}\n${fill}\n.row.active:hover .when { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: an attribute-state step-up
    expect(hits(`${base}\n${fill}\n.row[aria-selected='true'] .when { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: a step-up reading color: inherit, or the muted token
    expect(hits(`${base}\n${fill}\n.row.active .when { color: inherit; }`)).toHaveLength(1)
    // (the muted step-up is the compound-descendant arm's own hit; the plain rule's hit is the withdrawn exemption)
    expect(hits(`${base}\n${fill}\n.row.active .when { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    // NEAR: an intermediate compound in the step-up
    expect(hits(`${base}\n${fill}\n.row.active .mid .when { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: an extra class on either compound (it reaches only some of the rows, or some of the words)
    expect(hits(`${base}\n${fill}\n.row.active.wide .when { color: var(--color-text-secondary); }`)).toHaveLength(1)
    expect(hits(`${base}\n${fill}\n.row.active .when.mark { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: a child combinator (it reaches the row’s own children, not every word under the fill)
    expect(hits(`${base}\n${fill}\n.row.active > .when { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: a step-up for another descendant
    expect(hits(`${base}\n${fill}\n.row.active .other { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: the muted rule wears a pseudo-class
    expect(hits(`.when:first-child { color: var(--color-text-muted); }\n${fill}\n.row.active .when:first-child { color: var(--color-text-secondary); }`)).toHaveLength(1)
    // NEAR: an equal count (`.list .row .when`, three classes, under `.row.active .when`, three)
    expect(runLaw('L21', pair(doc(`<div class="list">${row}</div>`, `.list .row .when { color: var(--color-text-muted); }\n${fill}\n${step}`), '')).map((h) => h.text)).toHaveLength(1)
    // NEAR: a muted rule carrying an id out-ranks any step-up
    // (the id rule is a hit of its own: its primary class sits under the same fill)
    expect(hits(`${base}\n${fill}\n${step}\n#x .when { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    // … in any spelling: after a class or a type in its compound, or behind a comma (an attribute's value is none, above)
    expect(hits(`${base}\n${fill}\n${step}\n.when#special { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    expect(hits(`${base}\n${fill}\n${step}\ndiv#x .when { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    expect(hits(`${base}\n${fill}\n${step}\n:is(.a,#b) .when { color: var(--color-text-muted); }`)).toContain('.when (muted inside a fill element)')
    // NEAR: a second filled state of the same row without its step-up
    expect(hits(`${base}\n${fill}\n.row.picked { background: var(--color-control-bg-hover); }\n${step}`)).toHaveLength(1)
    // NEAR: another filled ancestor without its step-up
    expect(runLaw('L21', pair(doc(`<div class="well">${row}</div>`, `${base}\n${fill}\n${step}\n.well { background: var(--color-control-bg); }`), '')).map((h) => h.text)).toHaveLength(1)
    // NEAR: the step-up without its colour is no step-up
    expect(hits(`${base}\n${fill}\n.row.active .when { font-weight: 500; }`)).toHaveLength(1)
  })

  it('L21 and L22: G6 (fix-l21-scanner-class-fills), the reader’s lines are true — a violating rule behind style comments and a blank line is named at its own line (the first rule of a style section too, by its own selector), comments are blanked never cut, and a reasoned `design-law-ok` marker on the rule’s line or the one above waives it (counted, never listed)', () => {
    const doc = (css: string): string => ['<template>', '  <div class="row active"><span class="when">Quiet words <span class="teaser">words</span></span></div>', '</template>', '<style>', css, '</style>'].join('\n')
    /** a style whose violating rule stands on line 10: the fill rule on the fifth, three comment lines (one wrapping), the ninth, then the rule */
    const FILL = '.row.active { background: var(--color-control-bg-hover); }'
    const files = (ninth: string, rule: string): Files => pair(doc([FILL, '/* one comment line */', '/* a second, longer comment', '   wrapping onto two lines */', ninth, rule].join('\n')), '')
    const lines = (law: 'L21' | 'L22', f: Files, waive = true): number[] => runLaw(law, f, waive).filter((h) => h.file === V).map((h) => h.line)
    const muted = '.when { color: var(--color-text-muted); }'
    const faded = '.teaser { font-size: var(--tor-text-xs); opacity: 0.75; }'
    // L21: the hit’s line is the rule’s own (line 10), nothing waived
    const plain = files('', muted)
    expect(lines('L21', plain)).toEqual([10])
    expect(lines('L21', plain, false)).toEqual([10])
    expect(waivedCountOf('L21', plain)).toBe(0)
    // L22 alike
    expect(lines('L22', files('', faded))).toEqual([10])
    // the marker on the line above (the ninth) waives: not listed, the waived count one
    const above = files('/* design-law-ok L21: the words step up on the row’s fill by the step-up rule below */', muted)
    expect(lines('L21', above)).toEqual([])
    expect(lines('L21', above, false)).toEqual([10])
    expect(waivedCountOf('L21', above)).toBe(1)
    // on the rule’s own line alike
    const own = files('', `${muted} /* design-law-ok L21: a recorded ruling names this site */`)
    expect(lines('L21', own)).toEqual([])
    expect(waivedCountOf('L21', own)).toBe(1)
    // a marker two lines above waives nothing, and the other law’s marker neither
    const twoAbove = pair(doc([FILL, '/* design-law-ok L21: a recorded ruling names this site */', '/* a comment */', '', muted].join('\n')), '')
    expect(lines('L21', twoAbove)).toEqual([9])
    expect(lines('L21', files('/* design-law-ok L22: a recorded ruling names this site */', muted))).toEqual([10])
    // an L22 marker waives the L22 hit the same way
    const fadedAbove = files('/* design-law-ok L22: a recorded ruling names this site */', faded)
    expect(lines('L22', fadedAbove)).toEqual([])
    expect(waivedCountOf('L22', fadedAbove)).toBe(1)
    // THE FIRST RULE of a style section is named at its own line, by its own selector (never the text above the style)
    const first = pair(['<template>', '  <div class="row active"><span class="when">Quiet words</span></div>', '</template>', '<style>', muted, '.row.active { background: var(--color-control-bg-hover); }', '</style>'].join('\n'), '')
    const firstHits = runLaw('L21', first).filter((h) => h.file === V)
    expect(firstHits.map((h) => h.line)).toEqual([5])
    expect(firstHits.map((h) => h.text)).toEqual(['.when (muted inside a fill element)'])
    // a .css file whole, its first rule behind a comment: arm 1 names the rule’s line
    const css = new Map<string, string>([['web/src/fixture/sheet.css', ['/* the sheet’s note */', '', '.chip {', '  background: var(--color-control-bg);', '  color: var(--color-text-muted);', '}'].join('\n')]])
    expect(runLaw('L21', css).map((h) => `${h.file}:${h.line}`)).toEqual(['web/src/fixture/sheet.css:3'])
  })

  const doc7b = (body: string, css: string): string => ['<template>', body, '</template>', '<style>', css, '</style>'].join('\n')
  const hits7b = (body: string, css: string): string[] => runLaw('L21', pair(doc7b(body, css), '')).filter((h) => h.file === V).map((h) => h.text)

  it('L21: 7b (K1, the ancestor compound) — `.chiprow .kind` muted (no background) does not read a `.kind` under `.primary` elsewhere', () => {
    expect(
      hits7b(
        '  <div class="primary"><span class="kind">Match</span></div>\n  <div class="chiprow"><span class="kind">Evidence</span></div>',
        '.primary { background: var(--color-control-bg); }\n.chiprow .kind { color: var(--color-text-muted); }',
      ),
      'K1: `.chiprow .kind` must not read `.primary .kind`',
    ).toEqual([])
  })

  it('L21: 7b (K2, every part) — `.row .x, .row2 .y` flags when `.row .x` is unstepped under `.row.on` even while `.row2 .y` is stepped under `.row2.on`', () => {
    const tpl = '  <div class="row" :class="{ on: a }"><span class="x">One</span></div>\n  <div class="row2" :class="{ on: b }"><span class="y">Two</span></div>'
    const css = [
      '.row.on { background: var(--color-control-bg); }',
      '.row2.on { background: var(--color-control-bg); }',
      '.row .x, .row2 .y { color: var(--color-text-muted); }',
      '.row2.on .y { color: var(--color-text-secondary); }',
    ].join('\n')
    expect(hits7b(tpl, css), 'K2: unstepped first part `.row .x` must flag').toEqual(['.row .x, .row2 .y (muted inside a fill element)'])
  })

  it('L21: 7b (K3, per part, not across) — `.row .x, .row2 .y` passes when `.row .x` is stepped by `.row.on .x` and `.row2 .y` by `.row2.on .y`', () => {
    const tpl = '  <div class="row" :class="{ on: a }"><span class="x">One</span></div>\n  <div class="row2" :class="{ on: b }"><span class="y">Two</span></div>'
    const css = [
      '.row.on { background: var(--color-control-bg); }',
      '.row2.on { background: var(--color-control-bg); }',
      '.row .x, .row2 .y { color: var(--color-text-muted); }',
      '.row.on .x { color: var(--color-text-secondary); }',
      '.row2.on .y { color: var(--color-text-secondary); }',
    ].join('\n')
    expect(hits7b(tpl, css), 'K3: each part stepped on its own fill must pass').toEqual([])
  })

  it('L21: 7b (K4, G1 as it stands) — `.navrow.dim` muted beside `.navrow.active` (paints fill + own colour) passes', () => {
    expect(
      hits7b(
        '  <button class="navrow" :class="{ dim: isDim, active: isActive }">Row label</button>',
        '.navrow.dim { color: var(--color-text-muted); }\n.navrow.active { background: var(--color-control-bg-hover); color: var(--color-text-primary); }',
      ),
      'K4: G1 as it stands keeps `.navrow.dim` beside `.navrow.active` clean',
    ).toEqual([])
  })

  it('L21: 7b (K5, a part not class-only) — `.y:first-child` muted under a fill, unstepped, flags as today', () => {
    expect(
      hits7b(
        '  <div class="row on"><span class="y">First word</span></div>',
        '.row.on { background: var(--color-control-bg); }\n.y:first-child { color: var(--color-text-muted); }',
      ),
      'K5: non-class-only muted part falls back to landed key and flags',
    ).toEqual(['.y:first-child (muted inside a fill element)'])
  })

  it('L21: 7a (fix-compare-shell-contrast, O1) — own background withdraws an ancestor placement in arms 2 and 3 ONLY when the last declaration paints a surface; same-element withdrawal stays without hiding a companion ancestor placement', () => {
    const rowTpl = '  <div class="row" :class="{ on: active }"><span class="label">Word</span></div>'
    const fill = '.row.on { background: var(--color-control-bg); }'

    // ARM 3 (template arm) — non-surface own backgrounds MUST flag under fill ancestor
    const arm3MustFlag: readonly [string, string][] = [
      ['none', 'background: none;'],
      ['transparent', 'background: transparent;'],
      ['background-color: transparent', 'background-color: transparent;'],
      ['keyword inherit', 'background: inherit;'],
      ['keyword initial', 'background: initial;'],
      ['keyword unset', 'background: unset;'],
      ['keyword revert', 'background: revert;'],
      ['keyword revert-layer', 'background: revert-layer;'],
      ['keyword currentcolor', 'background: currentcolor;'],
      ['keyword currentColor (mixed case)', 'background-color: currentColor;'],
      ['4-digit alpha hex', 'background: #fff8;'],
      ['8-digit alpha hex', 'background: #fcfdfd80;'],
      ['linear-gradient()', 'background: linear-gradient(transparent, transparent);'],
      ['color-mix()', 'background: color-mix(in oklab, var(--color-bg-raised) 50%, transparent);'],
      ['rgb()', 'background: rgb(255 255 255 / 0.5);'],
      ['oklch()', 'background: oklch(0.95 0.01 200);'],
      ['multi-token shorthand', 'background: var(--color-bg-primary) no-repeat;'],
      ['non-surface token (--tor-diff-bg-subtle)', 'background: var(--tor-diff-bg-subtle);'],
      ['last decl wins (surface then transparent)', 'background: var(--color-bg-primary); background-color: transparent;'],
    ]
    for (const [label, bgDecl] of arm3MustFlag) {
      expect(
        hits7b(rowTpl, `${fill}\n.label { ${bgDecl} color: var(--color-text-muted); }`),
        `O1 arm 3 must flag: ${label}`,
      ).toEqual(['.label (muted inside a fill element)'])
    }

    // ARM 3 (template arm) — surface own backgrounds and G5 step-up MUST pass
    const arm3MustPass: readonly [string, string][] = [
      ['var(--color-bg-primary)', 'background: var(--color-bg-primary);'],
      ['var(--color-bg-canvas)', 'background: var(--color-bg-canvas);'],
      ['var(--color-bg-raised)', 'background: var(--color-bg-raised);'],
      ['var(--color-bg-overlay)', 'background: var(--color-bg-overlay);'],
      ['background-color: var(--color-bg-raised)', 'background-color: var(--color-bg-raised);'],
      ['semicolon-less trailing var(--color-bg-canvas)', 'color: var(--color-text-muted); background: var(--color-bg-canvas)'],
      ['6-digit opaque hex #fcfdfd', 'background: #fcfdfd;'],
      ['3-digit opaque hex #fff', 'background: #fff;'],
      ['named CSS colour white', 'background: white;'],
      ['last decl wins (none then surface)', 'background: none; background-color: var(--color-bg-overlay);'],
      ['last decl wins without trailing semicolon', 'background: none; color: var(--color-text-muted); background-color: var(--color-bg-overlay)'],
    ]
    for (const [label, decls] of arm3MustPass) {
      const body = decls.includes('color:') ? decls : `${decls} color: var(--color-text-muted);`
      expect(hits7b(rowTpl, `${fill}\n.label { ${body} }`), `O1 arm 3 must pass: ${label}`).toEqual([])
    }
    // G5 step-up withdraws a `background: none` muted rule under a fill ancestor
    expect(
      hits7b(
        rowTpl,
        `${fill}\n.label { background: none; color: var(--color-text-muted); }\n.row.on .label { color: var(--color-text-secondary); }`,
      ),
      'O1 arm 3: G5 step-up passes',
    ).toEqual([])

    // ARM 3 — same-element withdrawal stays intact without hiding a companion ancestor placement
    const chipCss = [
      '.chip { background: var(--color-control-bg); }',
      '.chip.dim { background: none; color: var(--color-text-muted); }',
    ].join('\n')
    expect(
      hits7b('  <button class="chip dim">Tag</button>', chipCss),
      'O1 same-element: .chip.dim (background: none) over .chip passes alone',
    ).toEqual([])
    expect(
      hits7b('  <div class="row" :class="{ on: active }"><button class="chip dim">Tag</button></div>', `${fill}\n${chipCss}`),
      'O1 same-element + companion ancestor: .chip.dim under unstepped .row.on still flags',
    ).toEqual(['.chip.dim (muted inside a fill element)'])
    // non-class-only fallback path: same-element passes, ancestor flags
    expect(
      hits7b(
        '  <button class="chip">Tag</button>',
        '.chip { background: var(--color-control-bg); }\n.chip:first-child { background: none; color: var(--color-text-muted); }',
      ),
      'O1 fallback same-element: passes',
    ).toEqual([])
    expect(
      hits7b(
        '  <div class="row on"><span class="label">Tag</span></div>',
        `${fill}\n.label:first-child { background: none; color: var(--color-text-muted); }`,
      ),
      'O1 fallback ancestor: flags',
    ).toEqual(['.label:first-child (muted inside a fill element)'])

    // ARM 2 (compound-descendant arm) — empty template so only arm 2 fires
    const emptyTpl = '  <div />'
    for (const [label, bgDecl] of [
      ['background: none', 'background: none;'],
      ['background-color: transparent', 'background-color: transparent;'],
      ['surface then transparent (last wins)', 'background: var(--color-bg-primary); background-color: transparent;'],
    ] as const) {
      expect(
        hits7b(emptyTpl, `${fill}\n.row.on .label { ${bgDecl} color: var(--color-text-muted); }`),
        `O1 arm 2 must flag: ${label}`,
      ).toEqual(['.row.on .label (muted under a fill rule)'])
    }
    for (const [label, decls] of [
      ['background: var(--color-bg-primary)', 'background: var(--color-bg-primary); color: var(--color-text-muted);'],
      ['background-color: var(--color-bg-raised)', 'background-color: var(--color-bg-raised); color: var(--color-text-muted);'],
      ['semicolon-less trailing var(--color-bg-canvas)', 'color: var(--color-text-muted); background: var(--color-bg-canvas)'],
      ['none then surface (last wins)', 'background: none; background-color: var(--color-bg-overlay); color: var(--color-text-muted);'],
      ['opaque hex #fff', 'background: #fff; color: var(--color-text-muted);'],
    ] as const) {
      expect(
        hits7b(emptyTpl, `${fill}\n.row.on .label { ${decls} }`),
        `O1 arm 2 must pass: ${label}`,
      ).toEqual([])
    }
  })

  it('L21: G7 (fix-contrast-gate-mechanics, G1) — a mounted component\'s muted root under a parent\'s fill at rest flags the PARENT at the mount\'s line naming the child\'s root class; a parent-file step-up withdraws it', () => {
    const CHILD = 'web/src/components/ui/ToyId.vue'
    const HOST = 'web/src/components/fixture/ToyHost.vue'
    const child = [
      '<template>',
      '  <span class="toy-id">{{ id }}</span>',
      '</template>',
      '<style scoped>',
      '.toy-id { color: var(--color-text-muted); }',
      '</style>',
    ].join('\n')
    const host = (scriptImport: string, rowTag: string, mountTag: string, extraCss = ''): string => [
      '<script setup lang="ts">',
      scriptImport,
      '</script>',
      '<template>',
      `  <div ${rowTag}>`,
      `    ${mountTag}`,
      '  </div>',
      '</template>',
      '<style scoped>',
      '.row.active { background: var(--color-control-bg-hover); }',
      extraCss,
      '</style>',
    ].join('\n')
    const defaultImport = "import ToyId from '@/components/ui/ToyId.vue'"
    const namedImport = "import { ToyId } from '../ui/ToyId.vue'"

    // violating (bound fill at rest): flags HOST at mount line (line 6), naming `.toy-id`
    const boundFiles: Files = new Map([
      [CHILD, child],
      [HOST, host(defaultImport, 'class="row" :class="{ active: on }"', '<ToyId :id="x" />')],
    ])
    const boundHits = runLaw('L21', boundFiles)
    expect(boundHits.map((h) => `${h.file}:${h.line}`), 'G1: names parent file and mount line').toEqual([`${HOST}:6`])
    expect(boundHits[0]!.text).toBe(".toy-id (ui/ToyId.vue's muted root inside a fill element)")
    expect(l21CrossFilePlacements(boundFiles)).toEqual([
      {
        parent: HOST,
        mountLine: 6,
        mountTag: 'ToyId',
        child: CHILD,
        rule: '.toy-id',
        ruleLine: 5,
        placements: [{ fill: '.row.active', sameElement: false, withdrawn: false }],
        violates: true,
      },
    ])

    // static fill + kebab-case mount + named relative import: same violation
    const kebabFiles: Files = new Map([
      [CHILD, child],
      [HOST, host(namedImport, 'class="row active"', '<toy-id :id="x" />')],
    ])
    expect(runLaw('L21', kebabFiles).map((h) => `${h.file}:${h.line}`)).toEqual([`${HOST}:6`])

    // stepped in the parent's file: passes cleanly, placement recorded as withdrawn
    const steppedFiles: Files = new Map([
      [CHILD, child],
      [HOST, host(defaultImport, 'class="row" :class="{ active: on }"', '<ToyId :id="x" />', '.row.active .toy-id { color: var(--color-text-secondary); }')],
    ])
    expect(runLaw('L21', steppedFiles)).toEqual([])
    expect(l21CrossFilePlacements(steppedFiles)[0]!.placements).toEqual([
      { fill: '.row.active', sameElement: false, withdrawn: true },
    ])
  })

  it('L21: G7 (fix-contrast-gate-mechanics, G2) — near shapes (hover-only step-up, intermediate compound, extra class, parent contender, parent muted id, second filled ancestor, child-file step-up, child-side contender >= step classes, mount own-element fill without colour) each flag; two-class child contender, G1 own-colour mount fill, and the pinned limits each pass', () => {
    const CHILD = 'web/src/components/ui/ToyId.vue'
    const HOST = 'web/src/components/fixture/ToyHost.vue'
    const baseChild = (tpl: string, css: string): string => ['<template>', tpl, '</template>', '<style scoped>', css, '</style>'].join('\n')
    const stdChild = baseChild('  <span class="toy-id">{{ id }}</span>', '.toy-id { color: var(--color-text-muted); }')
    const hostDoc = (tpl: string, css: string, imp = "import ToyId from '@/components/ui/ToyId.vue'"): string => [
      '<script setup lang="ts">',
      imp,
      '</script>',
      '<template>',
      tpl,
      '</template>',
      '<style scoped>',
      css,
      '</style>',
    ].join('\n')
    const scan = (childSrc: string, hostSrc: string): string[] =>
      runLaw('L21', new Map([[CHILD, childSrc], [HOST, hostSrc]])).filter((h) => h.file === HOST).map((h) => h.text)

    const rowTpl = '  <div class="row" :class="{ active: on }"><ToyId :id="x" /></div>'
    const fill = '.row.active { background: var(--color-control-bg-hover); }'
    const step = '.row.active .toy-id { color: var(--color-text-secondary); }'

    // ── EACH FLAGS ──
    // hover-only step-up
    expect(scan(stdChild, hostDoc(rowTpl, `${fill}\n.row.active:hover .toy-id { color: var(--color-text-secondary); }`)), 'hover-only step-up').toHaveLength(1)
    // intermediate compound
    expect(scan(stdChild, hostDoc(rowTpl, `${fill}\n.row.active .mid .toy-id { color: var(--color-text-secondary); }`)), 'intermediate compound').toHaveLength(1)
    // extra class on either compound
    expect(scan(stdChild, hostDoc(rowTpl, `${fill}\n.row.active.wide .toy-id { color: var(--color-text-secondary); }`)), 'extra fill class').toHaveLength(1)
    expect(scan(stdChild, hostDoc(rowTpl, `${fill}\n.row.active .toy-id.x { color: var(--color-text-secondary); }`)), 'extra target class').toHaveLength(1)
    // contender in parent
    expect(scan(stdChild, hostDoc(rowTpl, `${fill}\n${step}\n.row.active .toy-id.x { color: var(--color-text-muted); }`)), 'parent contender').toContain(".toy-id (ui/ToyId.vue's muted root inside a fill element)")
    // id in a parent's muted rule
    expect(scan(stdChild, hostDoc(rowTpl, `${fill}\n${step}\n#x .note { color: var(--color-text-muted); }`)), 'parent muted id').toEqual([".toy-id (ui/ToyId.vue's muted root inside a fill element)"])
    // second filled ancestor without its step-up
    expect(scan(stdChild, hostDoc('  <div class="well"><div class="row active"><ToyId :id="x" /></div></div>', `${fill}\n${step}\n.well { background: var(--color-control-bg); }`)), 'second filled ancestor').toHaveLength(1)
    // step-up standing in the CHILD's file
    const childWithStep = baseChild('  <span class="toy-id">{{ id }}</span>', `.toy-id { color: var(--color-text-muted); }\n${step}`)
    expect(scan(childWithStep, hostDoc(rowTpl, fill)), 'child-file step-up').toHaveLength(1)
    // THE CHILD-SIDE CONTENDER: two-branch child where branch 2 carries `toy-on is-x`;
    // `.toy-id.toy-on.is-x` muted (3 classes >= step-up `.row.active .toy-id`'s 3 classes) -> FLAGS
    const childContender3 = baseChild(
      '  <span v-if="a" class="toy-id">{{ id }}</span>\n  <span v-else class="toy-id toy-on is-x">{{ id }}</span>',
      '.toy-id { color: var(--color-text-muted); }\n.toy-id.toy-on.is-x { color: var(--color-text-muted); }',
    )
    expect(scan(childContender3, hostDoc(rowTpl, `${fill}\n${step}`)), 'child-side contender (3 vs 3)').toEqual([".toy-id (ui/ToyId.vue's muted root inside a fill element)"])
    // fill on the mount's own element painting no colour -> FLAGS
    expect(scan(stdChild, hostDoc('  <ToyId class="on" :id="x" />', '.toy-id.on { background: var(--color-accent-bg-subtle); }')), 'mount own-element fill without colour').toHaveLength(1)

    // ── EACH PASSES ──
    // child-side contender with TWO classes (2 < step-up's 3) -> PASSES
    const childContender2 = baseChild(
      '  <span v-if="a" class="toy-id">{{ id }}</span>\n  <span v-else class="toy-id toy-on is-x">{{ id }}</span>',
      '.toy-id { color: var(--color-text-muted); }\n.toy-id.toy-on { color: var(--color-text-muted); }',
    )
    expect(scan(childContender2, hostDoc(rowTpl, `${fill}\n${step}`)), 'child-side contender (2 < 3)').toEqual([])
    // fill on the mount's own element painting its own colour (G1) -> PASSES
    expect(scan(stdChild, hostDoc('  <ToyId class="on" :id="x" />', '.toy-id.on { background: var(--color-accent-bg-subtle); color: var(--color-text-secondary); }')), 'G1 own-element fill with own colour').toEqual([])
    // LIMITS PINNED AS CHOICES:
    // muted rule on a branch class alone
    const branchOnly = baseChild('  <span v-if="a" class="toy-id">{{ id }}</span>\n  <span v-else class="toy-id toy-plain">{{ id }}</span>', '.toy-plain { color: var(--color-text-muted); }')
    expect(scan(branchOnly, hostDoc(rowTpl, fill)), 'limit: branch class alone').toEqual([])
    // muted descendant rule
    const descOnly = baseChild('  <span class="toy-id"><span class="toy-inner">{{ id }}</span></span>', '.toy-inner { color: var(--color-text-muted); }')
    expect(scan(descOnly, hostDoc(rowTpl, fill)), 'limit: descendant rule').toEqual([])
    // icon-only root (no words)
    const iconOnly = baseChild('  <span class="toy-id"><svg /></span>', '.toy-id { color: var(--color-text-muted); }')
    expect(scan(iconOnly, hostDoc(rowTpl, fill)), 'limit: icon-only root').toEqual([])
    // root rule declaring its own background
    const ownBg = baseChild('  <span class="toy-id">{{ id }}</span>', '.toy-id { background: var(--color-bg-primary); color: var(--color-text-muted); }')
    expect(scan(ownBg, hostDoc(rowTpl, fill)), 'limit: root rule declaring own background').toEqual([])
    // mount under a hover-only fill
    expect(scan(stdChild, hostDoc('  <div class="row"><ToyId :id="x" /></div>', '.row:hover { background: var(--color-control-bg-hover); }')), 'limit: hover-only fill').toEqual([])
    // mount under no fill
    expect(scan(stdChild, hostDoc('  <div class="plain"><ToyId :id="x" /></div>', '.plain { padding: 4px; }')), 'limit: no fill').toEqual([])
    // tag the parent does not import
    expect(scan(stdChild, hostDoc(rowTpl, fill, '// no import')), 'limit: unimported tag').toEqual([])
    // root branches sharing no class
    const disjoint = baseChild('  <span v-if="a" class="alpha">{{ id }}</span>\n  <span v-else class="beta">{{ id }}</span>', '.alpha { color: var(--color-text-muted); }\n.beta { color: var(--color-text-muted); }')
    expect(scan(disjoint, hostDoc(rowTpl, fill)), 'limit: root branches sharing no class').toEqual([])
  })

  it('L21: G7 (fix-contrast-gate-mechanics, G3) — a five-branch root including a popover mount shares its root classes (violating flags, stepped passes); a classless plain root reads no root class and passes even under a fill', () => {
    const CHILD = 'web/src/components/ui/ToyEntity.vue'
    const HOST = 'web/src/components/fixture/ToyHost.vue'
    const fiveBranchChild = [
      '<template>',
      '  <span v-if="m === 0" class="toy-id toy-plain">{{ id }}</span>',
      '  <span v-else-if="m === 1" class="toy-id">{{ id }}</span>',
      '  <RouterLink v-else-if="m === 2" class="toy-id toy-link" to="/">{{ id }}</RouterLink>',
      '  <TorPopover v-else-if="m === 3">',
      '    <template #trigger>',
      '      <button class="toy-id toy-btn">{{ id }}</button>',
      '    </template>',
      '    <div>Card</div>',
      '  </TorPopover>',
      '  <button v-else class="toy-id toy-btn">{{ id }}</button>',
      '</template>',
      '<style scoped>',
      '.toy-id { color: var(--color-text-muted); }',
      '</style>',
    ].join('\n')
    const hostWith = (extraCss = ''): string => [
      '<script setup lang="ts">',
      "import ToyEntity from '@/components/ui/ToyEntity.vue'",
      '</script>',
      '<template>',
      '  <div class="row active">',
      '    <ToyEntity :id="x" />',
      '  </div>',
      '</template>',
      '<style scoped>',
      '.row.active { background: var(--color-control-bg-hover); }',
      extraCss,
      '</style>',
    ].join('\n')

    // five-branch root: violating flags at mount line; stepped passes
    const badHits = runLaw('L21', new Map([[CHILD, fiveBranchChild], [HOST, hostWith()]]))
    expect(badHits.map((h) => `${h.file}:${h.line} ${h.text}`), 'G3: five-branch root with popover mount flags when unstepped').toEqual([
      `${HOST}:6 .toy-id (ui/ToyEntity.vue's muted root inside a fill element)`,
    ])
    expect(runLaw('L21', new Map([[CHILD, fiveBranchChild], [HOST, hostWith('.row.active .toy-id { color: var(--color-text-secondary); }')]])), 'G3: stepped five-branch root passes').toEqual([])

    // classless plain root (`<div><span class="toy-id">`): chain stops at plain `<div>`, reads no root class, passes (the limit)
    const classlessPlainRoot = [
      '<template>',
      '  <div><span class="toy-id">{{ id }}</span></div>',
      '</template>',
      '<style scoped>',
      '.toy-id { color: var(--color-text-muted); }',
      '</style>',
    ].join('\n')
    expect(runLaw('L21', new Map([[CHILD, classlessPlainRoot], [HOST, hostWith()]])), 'G3: classless plain root reads no root class').toEqual([])
  })

  it('L21: G7 (F1 cost bound) — l21CrossFilePlacements blanks and parses each .vue file at most once and parses styleBlocks only for muted candidates and parents importing them', () => {
    const CHILD = 'web/src/components/ui/ToyId.vue'
    const PLAIN_CHILD = 'web/src/components/ui/PlainBadge.vue'
    const HOST = 'web/src/components/fixture/ToyHost.vue'
    const files: Files = new Map([
      [CHILD, '<template>\n  <span class="toy-id">{{ id }}</span>\n</template>\n<style scoped>\n.toy-id { color: var(--color-text-muted); }\n</style>'],
      [PLAIN_CHILD, '<template>\n  <span class="badge">{{ label }}</span>\n</template>\n<style scoped>\n.badge { color: var(--color-text-primary); }\n</style>'],
      [
        HOST,
        [
          '<script setup lang="ts">',
          "import ToyId from '@/components/ui/ToyId.vue'",
          '</script>',
          '<template>',
          '  <div class="row active">',
          '    <ToyId :id="x" />',
          '  </div>',
          '</template>',
          '<style scoped>',
          '.row.active { background: var(--color-control-bg-hover); }',
          '</style>',
        ].join('\n'),
      ],
    ])
    // five unrelated parents importing a non-muted component (no --color-text-muted)
    for (let k = 0; k < 5; k++) {
      files.set(
        `web/src/components/fixture/Unrelated${k}.vue`,
        [
          '<script setup lang="ts">',
          "import PlainBadge from '@/components/ui/PlainBadge.vue'",
          '</script>',
          '<template>',
          '  <div class="box"><PlainBadge :label="x" /></div>',
          '</template>',
          '<style scoped>',
          '.box { background: var(--color-control-bg); }',
          '</style>',
        ].join('\n'),
      )
    }
    const vueCount = files.size // 8 .vue files
    const { entries, counts } = l21CrossFilePlacementsWithCounts(files)
    expect(entries.map((e) => `${e.parent}:${e.mountLine}:${e.violates}`)).toEqual([`${HOST}:6:true`])
    expect(counts.blankComments, 'blankComments runs at most once per .vue file').toBeLessThanOrEqual(vueCount)
    expect(counts.templateTree, 'templateTree runs at most once per .vue file').toBeLessThanOrEqual(vueCount)
    expect(counts.vueComponentImports, 'vueComponentImports runs at most once per .vue file').toBeLessThanOrEqual(vueCount)
    // Pass 1 parses only ToyId.vue (1); Pass 2 parses only ToyHost.vue (1) — none of the 6 unrelated files
    expect(counts.styleBlocks, 'styleBlocks runs only for muted candidates in Pass 1 and parents importing a muted component in Pass 2').toBe(2)
  })

  it('L22: the text-opacity ban (quieter text picks a token)', () => {
    const violating = [
      // the pattern class the audit found: an em hint at 0.7
      `.f em {\n  font-style: normal;\n  opacity: 0.7;\n}`,
      // a sized, opacified line — same family
      `.teaser {\n  font-size: var(--tor-text-xs);\n  opacity: 0.75;\n}`,
    ].join('\n')
    const clean = [
      // disabled states are WCAG-exempt
      `.btn:disabled {\n  font-size: var(--tor-text-xs);\n  opacity: 0.7;\n}`,
      // fully-hidden is presence toggling (hover reveal), not quietness
      `.reveal {\n  font-size: var(--tor-text-xs);\n  opacity: 0;\n}`,
      // icons carry no font property: outside a TEXT law
      `.icn {\n  opacity: 0.7;\n}`,
      // motion through tokens is the L10 lane, never opacity-on-text
      `.fade {\n  font-size: var(--tor-text-xs);\n  transition: opacity var(--tor-motion-fast);\n}`,
    ].join('\n')
    const files = pair(sheet(violating), sheet(clean))
    const hits = runLaw('L22', files)
    expect(hits.length).toBe(2)
    expectClean('L22', files)
  })

  it('L22: G2 (fix-web-followups 4) — a pseudo-element whose content has no letter and no digit draws a glyph, outside the text law; a word, in any script, or a digit still flags', () => {
    const files = new Map<string, string>([
      [V, sheet([
        // a word behind an opacity: text made quieter
        `.note::before {\n  content: 'Note';\n  font-size: var(--tor-text-xs);\n  opacity: 0.7;\n}`,
        // letters of ANY script are a word, never a glyph
        `.hint::after {\n  content: '注意';\n  font-size: var(--tor-text-xs);\n  opacity: 0.7;\n}`,
        // a digit is text too
        `.count::before {\n  content: '7';\n  font-size: var(--tor-text-xs);\n  opacity: 0.7;\n}`,
      ].join('\n'))],
      [C, sheet([
        // a decorative emoji glyph, grayscaled (the torMarkdown shape)
        `.tor-md-imagelink::before {\n  content: '🖼';\n  font-size: var(--tor-text-xs);\n  filter: grayscale(1);\n  opacity: 0.7;\n}`,
        // a punctuation-only separator
        `.sep::before {\n  content: '·';\n  font-size: var(--tor-text-xs);\n  opacity: 0.7;\n}`,
      ].join('\n'))],
    ])
    expect(runLaw('L22', files).length).toBe(3)
    expectClean('L22', files)
  })

  it('L23: the var() hex-fallback ban outside styles/', () => {
    const files = new Map<string, string>([
      [V, `color: var(--color-status-failed, #c0392b);`],
      [C, `color: var(--color-intent-danger-text);`],
      ['web/src/styles/brand.css', `--x: var(--tor-status-unstable-text, #b45309);`],
    ])
    expectFlags('L23', files)
    expectClean('L23', files)
    // the styles/ seam is the token-definition escape hatch (L7's own
    // shape stays inside it)
    const stylesHits = runLaw('L23', files).filter((h) => h.file.endsWith('brand.css'))
    expect(stylesHits).toHaveLength(0)
  })

  it('L24: one icon path — the packages, the raw icon ids and SvgIcon live in ui/TorIcon.vue alone', () => {
    const registry = 'web/src/components/ui/TorIcon.vue'
    const files = new Map<string, string>([
      [V, [
        '<script setup lang="ts">',
        "import { SvgIcon, allureIcons } from '@allurereport/web-components/core'",
        "import { Star } from 'lucide-vue-next'",
        "const sev = { blocker: 'line-arrows-chevron-up-double' }", // the bypass the audit's grep missed
        '</script>',
        '<template>',
        '  <div>',
        '    <PreactIsland :comp="SvgIcon" :island-props="{ id: allureIcons.lineGeneralEye, size: \'s\' }" />',
        '    <TorIcon :name="`line-${kind}`" />', // an id assembled in a template string
        '  </div>',
        '</template>',
      ].join('\n')],
      [C, [
        '<script setup lang="ts">',
        "// prose may name them: allureIcons.*, lucide-vue-next and SvgIcon are the registry's business",
        "/* import { SvgIcon } from '@allurereport/web-components/core' — commented out, not a bypass */",
        "import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'",
        "const icon = torAllureId('fullscreen')", // an Allure component takes the registry's id
        "const kind = 'github'", // a brand id is a plain word — outside the raw-id grammar
        '</script>',
        '<template>',
        '  <!-- SvgIcon inside an HTML comment is prose too -->',
        '  <TorIcon name="x" :size="12" />',
        '</template>',
      ].join('\n')],
      // the registry itself is the one allowed home
      [registry, "import { SvgIcon, allureIcons } from '@allurereport/web-components/core'\nconst A = { x: allureIcons.lineGeneralXClose }"],
    ])
    const ctx = { allureIconIds: ['line-arrows-chevron-up-double', 'line-general-x-close', 'github'] }
    const hits = runLaw('L24', files, true, ctx)
    // every arm, counted, the SITE named: the SvgIcon import, the Lucide
    // import, the raw id, the island, the template-string id
    expect(hits.map((h) => h.line)).toEqual([2, 3, 4, 8, 9])
    expect(hits.every((h) => h.file === V)).toBe(true)
    expectClean('L24', files, C)
    expect(runLaw('L24', files, true, ctx).filter((h) => h.file === registry)).toHaveLength(0)
    // without the context the raw-id arm sleeps; the other arms still run
    expect(runLaw('L24', files).map((h) => h.line)).toEqual([2, 3, 8, 9])
  })

  it('L25: every literal TorIcon name resolves and every size sits on the ladder', () => {
    // a miniature registry in the real file's shape (the two entry
    // regexes read the Allure block, then the Lucide block)
    const registry = [
      "import { allureIcons } from '@allurereport/web-components/core'",
      'const ALLURE: Record<string, string> = {',
      '  x: allureIcons.lineGeneralXClose,',
      '  fullscreen: allureIcons.lineLayoutsMaximize2,',
      '}',
      'const LUCIDE: Record<string, Component> = {',
      '  star: Star,',
      "  'star-off': StarOff,",
      '}',
      'const REGISTRY = { ...ALLURE, ...LUCIDE }',
    ].join('\n')
    const files = new Map<string, string>([
      [V, [
        '<template>',
        '  <TorIcon name="maximize" />', // the dot that shipped twice
        "  <TorIcon :name=\"on ? 'star' : 'nope'\" :size=\"13\" />",
        "  <TorIcon :name=\"kind === 'error' ? 'star' : 'fullscreen'\" :size=\"12\" />",
        '</template>',
        '<script setup lang="ts">',
        "import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'",
        "const icon = torAllureId('star')", // Lucide-side: no Allure id exists
        "const tabs = [{ icon: 'flaky' }]", // not in THIS registry
        '</script>',
      ].join('\n')],
      [C, [
        '<template>',
        '  <TorIcon name="fullscreen" :size="14" />',
        "  <TorIcon :name=\"on ? 'star-off' : 'x'\" />",
        "  <TorIcon :name=\"kind === 'bogus' ? 'star' : 'fullscreen'\" :size=\"16\" />",
        '  <!-- <TorIcon name="maximize" :size="13" /> — a commented-out example renders nothing -->',
        '</template>',
        '<script setup lang="ts">',
        "import TorIcon, { torAllureId } from '@/components/ui/TorIcon.vue'",
        "const icon = torAllureId(on ? 'fullscreen' : 'x')",
        "const tabs = [{ icon: 'x' }]",
        '</script>',
      ].join('\n')],
      ['web/src/components/ui/TorIcon.vue', registry],
    ])
    const hits = runLaw('L25', files)
    // the unresolved static name; the unresolved ternary result AND the
    // off-ladder size on the next tag; the Lucide-side torAllureId; the
    // unresolved config literal (the comparison operand never counts)
    expect(hits.map((h) => h.line)).toEqual([2, 3, 3, 8, 9])
    expect(hits.every((h) => h.file === V)).toBe(true)
    expect(hits.map((h) => h.text)).toEqual([
      `name="maximize" — not a registry name`,
      `:name="…nope…" — not a registry name`,
      `:size="13" — off the icon ladder (12 / 14 / 16 / 20 / 24)`,
      `torAllureId(…'star'…) — a Lucide-side name has no Allure id`,
      `icon: 'flaky' — not a registry name`,
    ])
    expectClean('L25', files)
  })

  it('L37: a filled primary never wears the inset ring (tor-btn + primary + tor-ring-inset on one static class attribute, any order, a multi-line value included); the ghost, the danger and the primary without the ring pass; a commented-out example and a reasoned marker never list', () => {
    const files = pair(
      [
        '<template>',
        '  <button class="tor-btn primary tor-ring-inset">Save</button>',
        '  <button class="tor-btn tor-ring-inset small primary tor-hit">Add</button>',
        '  <button',
        '    v-bind:class="tor-btn',
        '      primary',
        '      tor-ring-inset"',
        '  >X</button>',
        '  <!-- <button class="tor-btn primary tor-ring-inset">commented out</button> -->',
        '  <button class="tor-btn primary">Ok</button>',
        '  <button class="tor-btn ghost small tor-ring-inset">Ghost</button>',
        '  <button class="tor-btn danger tor-ring-inset">Danger</button>',
        '  <button class="tab primary tor-ring-inset">Not a tor-btn</button>',
        '  <button class="tor-btn tor-ring-inset" :class="{ primary: on }">A binding is invisible</button>',
        '</template>',
      ].join('\n'),
      [
        '<template>',
        '  <button class="tor-btn primary tor-hit">Save</button>',
        '  <button class="tor-btn ghost small tor-ring-inset">Cancel</button>',
        '</template>',
      ].join('\n'),
    )
    const hits = runLaw('L37', files)
    // the attribute's own line: the multi-line value is named where it opens (line 5)
    expect(hits.map((h) => h.line)).toEqual([2, 3, 5])
    expect(hits.map((h) => h.text)).toEqual([
      'class="tor-btn primary tor-ring-inset" — a filled primary never wears the inset ring',
      'class="tor-btn tor-ring-inset small primary tor-hit" — a filled primary never wears the inset ring',
      'v-bind:class="tor-btn primary tor-ring-inset" — a filled primary never wears the inset ring',
    ])
    expect(hits.every((h) => h.file === V)).toBe(true)
    expectClean('L37', files)
    // the waiver is the ratchet's: a reasoned marker on the same or the previous line counts, never lists
    const waived = new Map<string, string>([
      ['web/src/fixture/waived.vue', '<button class="tor-btn primary tor-ring-inset">X</button> <!-- design-law-ok L37: a recorded ruling names this site -->'],
      ['web/src/fixture/short.vue', '<button class="tor-btn primary tor-ring-inset">X</button> <!-- design-law-ok L37: no -->'],
    ])
    expect(runLaw('L37', waived).map((h) => h.file)).toEqual(['web/src/fixture/short.vue'])
  })

  it('L38: one popover engine — a <NPopover or <n-popover tag in a .vue file under web/src outside components/ui/ flags, one per tag, by file and line (a raw popover under components/dashboards/ named; the same tag under components/ui/ clean; a .ts file, a commented-out tag and a <NPopoverBody-shaped name pass)', () => {
    const files = new Map<string, string>([
      ['web/src/components/dashboards/Board.vue', [
        '<template>',
        '  <NPopover',
        '    v-model:show="open"',
        '    trigger="click"',
        '  >',
        '    <n-popover :show="other" />',
        '  </NPopover>',
        '  <!-- <NPopover trigger="hover" /> a commented-out popover is not a tag -->',
        '  <NPopoverBodyLike />',
        '</template>',
      ].join('\n')],
      ['web/src/components/ui/TorPopover.vue', '<template>\n  <NPopover :show="open" raw />\n</template>'],
      ['web/src/lib/popovers.ts', "export const tag = '<NPopover'"],
    ])
    const hits = runLaw('L38', files)
    expect(hits.map((h) => `${h.file}:${h.line}`)).toEqual([
      'web/src/components/dashboards/Board.vue:2',
      'web/src/components/dashboards/Board.vue:6',
    ])
    expect(hits[0]!.text).toContain('<NPopover')
    expect(hits[0]!.text).toContain('one popover engine')
    expect(runLaw('L38', files).filter((h) => h.file !== 'web/src/components/dashboards/Board.vue')).toEqual([])
    // the closing tag and a longer component name never match
    expect(runLaw('L38', pair('<template>\n  <div>\n    <NPopover />\n  </div>\n</NPopover>\n</template>', '<template>\n  <NPopoverBody />\n</template>')).length).toBe(1)
  })

  it('L39: no rule outside a style block (the grammar\'s line G8) — a rule after the last </style>, one between two blocks, a stray closer, a nested <style and an unclosed block flag by file and first line; a custom block, a comment (HTML, or a block comment opening the file) or a <script> after the styles passes; a .ts file is outside the law', () => {
    expect(L39_GRAMMAR_LINE, 'the law\'s grammar line is G8 (G7 is L21\'s cross-file arm, landed in fix-contrast-gate-mechanics)').toBe('G8')
    const STYLE_A = '<style scoped src="../../styles/detail-chrome.css"></style>\n'
    const run = (src: string, file = V) => runLaw('L39', new Map([[file, src]])).map((h) => `${h.file}:${h.line} ${h.text}`)
    // ── THE RED SHAPES (the pair and the near shapes), each with its line ──
    // V1 the lived shape: the base rule after the last </style>, behind a comment (the comment is not text)
    expect(run('<template><div/></template>\n<script setup>\n</script>\n' + STYLE_A + '<style scoped>\n.a { color: red }\n</style>\n\n/* a comment */\n.tags-below {\n  display: flex;\n}\n')).toEqual([
      `${V}:10 .tags-below { — text outside every block (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // V2 a rule between two blocks
    expect(run('<template><div/></template>\n\n.x { display: none }\n\n<style scoped>\n.a { color: red }\n</style>\n')).toEqual([
      `${V}:3 .x { display: none } — text outside every block (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // V3 a stray </style>
    expect(run('<template><div/></template>\n<style scoped>\n.a { color: red }\n</style>\n</style>\n')).toEqual([
      `${V}:5 </style> — a closing tag with no block open (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // V4 a <style nested in a style block: the nested opener, then its closer meets no open block
    expect(run('<template><div/></template>\n<style scoped>\n.a { color: red }\n<style>\n.b { color: blue }\n</style>\n</style>\n')).toEqual([
      `${V}:4 <style — a <style opened inside an open style block (L39: no rule outside a style block; the remedy is the move)`,
      `${V}:7 </style> — a closing tag with no block open (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // V5 an unclosed style block
    expect(run('<template><div/></template>\n<style scoped>\n.a { color: red }\n')).toEqual([
      `${V}:2 <style — the <style> block left open at the end of the file (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // V6 a stray text word outside every block
    expect(run('<template><div/></template>\n<script setup>\n</script>\n<style scoped>\n.a { color: red }\n</style>\nfoo\n')).toEqual([
      `${V}:7 foo — text outside every block (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // two text runs in one tail (rules, a comment between): two violations, each at its own first line
    expect(run(STYLE_A + '<style scoped>\n.a { color: red }\n</style>\n/* one */\n.b { color: red }\n/* two */\n.c { color: blue }\n').map((h) => h.split(' ')[0])).toEqual([`${V}:6`, `${V}:8`])
    // THE SFC TOKENIZER's LAW (verified against vue/compiler-sfc): a closing tag inside a
    // style comment ENDS the block — the rest of the block is top-level text and the real
    // closer a stray; a <style inside a style comment opens nothing
    expect(run('<template><div/></template>\n<style scoped>\n.a { color: red }\n/* naming the closer </style> in a comment */\n.b { color: blue }\n</style>\n')).toEqual([
      `${V}:4 in a comment */ — text outside every block (L39: no rule outside a style block; the remedy is the move)`,
      `${V}:6 </style> — a closing tag with no block open (L39: no rule outside a style block; the remedy is the move)`,
    ])
    expect(run('<template><div/></template>\n<style scoped>\n/* a <style in a comment opens nothing */\n.a { color: red }\n</style>\n')).toEqual([])
    // an unclosed comment reads as text from its opener
    expect(run(STYLE_A + '<style scoped>\n.a { color: red }\n</style>\n<!-- never closed\n')).toEqual([
      `${V}:5 <!-- — an unclosed HTML comment (L39: no rule outside a style block; the remedy is the move)`,
    ])
    // ── THE CLEAN SHAPES ──
    // C1 a custom block, an HTML comment and a script after the styles
    expect(run('<template><div/></template>\n' + STYLE_A + '<style scoped>\n.a { color: red }\n</style>\n\n<i18n>\n{}\n</i18n>\n\n<!-- a note -->\n\n<script>\nexport {}\n</script>\n')).toEqual([])
    // C2 a block comment opening the file (CompareSection, LangIcon, CompareResultsView's header shape)
    expect(run('/**\n * the section\'s header: a block comment before the first block\n */\n<script setup lang="ts">\nexport {}\n</script>\n<template><div/></template>\n<style scoped>\n.a { color: red }\n</style>\n')).toEqual([])
    // C3 templates nested by depth (a nested <template v-if #slot> closes by its own tag)
    expect(run('<template>\n  <div>\n    <template v-for="a in b">\n      <span/>\n    </template>\n    <template\n      v-if="x"\n      #footer\n    >\n      <button/>\n    </template>\n  </div>\n</template>\n<script setup>\nexport {}\n</script>\n<style scoped>\n.a { color: red }\n</style>\n')).toEqual([])
    // C4 an HTML comment holding a style tag (a commented-out block is no block and no text)
    expect(run('<template><div/></template>\n<!-- <style> .old { } </style> -->\n<style scoped>\n.a { color: red }\n</style>\n')).toEqual([])
    // a self-closing custom block, and a <style> ELEMENT inside a template (HTML the component renders)
    expect(run('<template>\n  <style>.x { color: red }</style>\n  <i18n />\n</template>\n<style scoped>\n.a { color: red }\n</style>\n')).toEqual([])
    // the pair through the law's own two-sided shape: the violating fixture flags, the clean one passes
    const files = pair(
      '<template><div/></template>\n<style scoped>\n.a { color: red }\n</style>\n\n.tags-below {\n  gap: 8px;\n}\n',
      '<template><div/></template>\n<style scoped>\n.a { color: red }\n.tags-below {\n  gap: 8px;\n}\n</style>\n',
    )
    expectFlags('L39', files)
    expectClean('L39', files)
    // outside the law: a .ts file, a .css file, a file outside web/src
    expect(run('.x { }\n', 'web/src/fixture/sheet.ts')).toEqual([])
    expect(run('garbage\n', 'web/src/styles/sheet.css')).toEqual([])
    expect(run('garbage\n', 'web/tests/fixture/Outside.vue')).toEqual([])
    // the reader itself: the same violations, the same order, the law's text
    expect(textOutsideBlocks(V, '</style>\nfoo\n').map((v) => v.line)).toEqual([1, 2])
  })

  it('THE WAIVER: a reasoned inline marker counts, never lists; a short reason does not count', () => {
    const files = new Map<string, string>([
      // same-line waiver with a real reason (>=12 chars after the colon)
      ['web/src/fixture/waived.vue', `const short = rowId.slice(0, 8) // design-law-ok L2: commit-style short SHA shown raw, not an entity id`],
      // the marker with too SHORT a reason: not a waiver
      ['web/src/fixture/short.vue', `const short = rowId.slice(0, 8) // design-law-ok L2: sha`],
    ])
    const hits = runLaw('L2', files)
    expect(hits.map((h) => h.file)).toEqual(['web/src/fixture/short.vue'])
    expect(hits).toHaveLength(1) // the reasoned one never lists
  })

  it('L9: the inventory (section + chapter + the STYLEGUIDE link)', () => {
    const files = new Map<string, string>([
      ['web/src/components/ui/TorWidget.vue', '<template><div /></template>'],
      // the section exists, the chapter exists, the index links it — clean
      ['web/src/views/styleguide/sections/TorWidget.vue', '<template><div /></template>'],
      ['web/styleguide/TorWidget.md', '# TorWidget'],
      ['web/STYLEGUIDE.md', 'see [TorWidget](styleguide/TorWidget.md)'],
      // this one has NO section and NO chapter — flagged twice
      ['web/src/components/ui/TorOrphan.vue', '<template><div /></template>'],
    ])
    const hits = runLaw('L9', files)
    // the orphan fails ALL THREE checks: no section, no chapter, no
    // STYLEGUIDE.md link
    expect(hits.filter((h) => h.text.includes('TorOrphan')).length).toBe(3)
    expect(hits.filter((h) => h.text.includes('TorWidget'))).toHaveLength(0)
  })
})

/**
 * THE ANATOMY LAWS (add-ui-page-anatomy, L26 to L36): the same honesty
 * test, two-sided per law, plus what each law pins beyond its grammar:
 * its licensed set BY FILE (the fixtures name the files, so none grows
 * silently), its reach (L30's rows scoping, L35's two prongs, the kept
 * files, the ui/ exception) and the growth check's pure comparison.
 * The laws take the reach's shape through the context, exactly as the
 * gate hands it to them (the corpus is filtered before they run).
 */
describe('the anatomy laws (L26 to L36): every law flags + passes, its licensed set and its reach pinned', () => {
  // a miniature zone: the view and one of its components
  const VIEW = 'web/src/views/FixtureView.vue'
  const ZONE = 'web/src/components/fixture/ZonePane.vue'
  const sfc = (body: string, style = ''): string =>
    [
      '<script setup lang="ts">',
      "import TorPageHeader from '@/components/ui/TorPageHeader.vue'",
      '</script>',
      '<template>',
      body,
      '</template>',
      style ? `<style scoped>\n${style}\n</style>` : '',
    ].join('\n')
  const view = (rows: readonly string[] = []): MigratedView => ({ path: VIEW, rows })
  /** the context: the listed views, and (by default) every file handed
   *  to the law is in the reach of each of them */
  const anatomyOf = (views: readonly MigratedView[], inReachOf: (v: MigratedView, file: string) => boolean = () => true): LawContext => ({
    anatomy: { views, inReachOf },
  })
  const run = (law: AnatomyLawId, files: Files, ctx: LawContext): string[] =>
    runLaw(law, files, true, ctx).map((h) => `${h.file}:${h.line} ${h.text}`)
  const both = (inView: string, inZone: string): Files => new Map([[VIEW, sfc(inView)], [ZONE, sfc(inZone)]])

  it('the registries: ANATOMY_LAW_IDS is L26 to L36 beside a LAW_IDS that is L1 to L25, L37 (the filled primary\'s ring), L38 (the one popover engine) and L39 (no rule outside a style block) — both in the ratchet loop, numbered after the anatomy — and every anatomy id has a scan', () => {
    expect(ANATOMY_LAW_IDS).toEqual(['L26', 'L27', 'L28', 'L29', 'L30', 'L31', 'L32', 'L33', 'L34', 'L35', 'L36'])
    expect(LAW_IDS).toEqual([...Array.from({ length: 25 }, (_, i) => `L${i + 1}`), 'L37', 'L38', 'L39'])
    expect(LAW_IDS.filter((l) => ANATOMY_LAW_IDS.includes(l as AnatomyLawId))).toEqual([])
    for (const law of ANATOMY_LAW_IDS) {
      expect(() => runLaw(law, new Map(), true, anatomyOf([])), law).not.toThrow()
      expect(runLaw(law, new Map(), true, anatomyOf([])), law).toEqual([])
    }
  })

  it('L26: one header per migrated routed view, counted over the whole reach; a level-2 header never counts; a resource-state page passes only alone', () => {
    // a second header at level 1, in the view itself: both sites named
    const two = both(
      ['  <TorPageHeader title="Test runs" />', '    <TorDetailHeader title="Second" />'].join('\n'),
      '  <div class="pane" />',
    )
    expect(run('L26', two, anatomyOf([view()]))).toEqual([
      `${VIEW}:5 L26: a page header at level 1 in the reach of ${VIEW}, 2 in all (exactly one)`,
      `${VIEW}:6 L26: a page header at level 1 in the reach of ${VIEW}, 2 in all (exactly one)`,
    ])
    // the second in a ZONE component (a Workspace's h1 may live in one)
    const zoned = both(
      '  <TorPageHeader title="Defects" />',
      '  <TorPaneHeader\n    level="1"\n    title="Registry"\n  />',
    )
    expect(run('L26', zoned, anatomyOf([view()]))).toEqual([
      `${VIEW}:5 L26: a page header at level 1 in the reach of ${VIEW}, 2 in all (exactly one)`,
      `${ZONE}:5 L26: a page header at level 1 in the reach of ${VIEW}, 2 in all (exactly one)`,
    ])
    // no header at all (a hand h1 is no header): named at the view
    expect(run('L26', both('  <div class="hand"><h1>Runs</h1></div>', ''), anatomyOf([view()]))).toEqual([
      `${VIEW}:1 L26: ${VIEW} renders no page header at level 1 in its reach (exactly one of TorPageHeader, TorPaneHeader or TorDetailHeader at level 1, or TorResourceState alone)`,
    ])
    // exactly one, with level-2 headers around it (a right pane, a nested
    // header) and kebab-case spellings: passes
    const one = both(
      ['  <TorPageHeader title="Runs" />', '  <tor-pane-header :level="2" title="Right pane" />'].join('\n'),
      '  <TorDetailHeader\n    level="2"\n    title="Nested"\n  />',
    )
    expect(run('L26', one, anatomyOf([view()]))).toEqual([])
    // the resource-state page: TorResourceState ALONE passes (NotFoundView's shape)
    const alone = new Map([[VIEW, sfc('  <TorResourceState\n    title="Nothing at this address"\n    hint="The link may be stale."\n  />')]])
    expect(run('L26', alone, anatomyOf([view()]))).toEqual([])
    // two exclusive states on one root: one renders, still alone
    const alternates = new Map([[VIEW, sfc(['  <TorResourceState v-if="a" title="A" />', '  <TorResourceState v-else title="B" />'].join('\n'))]])
    expect(run('L26', alternates, anatomyOf([view()]))).toEqual([])
    // an error branch BESIDE the page's content is no page header (the
    // reading is pinned: CaseDetailView's shape today)
    const errorBranch = new Map([[VIEW, sfc(['  <div v-if="c" class="case">', '    <h1>{{ c.title }}</h1>', '  </div>', '  <TorResourceState v-else-if="error" kind="Test case" :error="error" />'].join('\n'))]])
    expect(run('L26', errorBranch, anatomyOf([view()]))).toHaveLength(1)
    // two states rendered at once under one root: not a resource-state page, and no page header
    const twice = new Map([[VIEW, sfc(['  <TorResourceState title="A" />', '  <TorResourceState title="B" />'].join('\n'))]])
    expect(run('L26', twice, anatomyOf([view()]))).toEqual([
      `${VIEW}:1 L26: ${VIEW} renders no page header at level 1 in its reach (exactly one of TorPageHeader, TorPaneHeader or TorDetailHeader at level 1, or TorResourceState alone)`,
    ])
    // a level-2 header in the view alone (no level 1 anywhere): no page header
    const l2only = new Map([[VIEW, sfc('  <TorPaneHeader level="2" title="Only" />')]])
    expect(run('L26', l2only, anatomyOf([view()]))).toHaveLength(1)
    // a file outside the view's reach is never counted: the zone's second header is out, the view's one stands
    expect(run('L26', zoned, anatomyOf([view()], (_v, f) => f === VIEW))).toEqual([])
  })

  it('L27: no hand page-title rule outside ui/ (an h1 or a title-named class at xl/md with weight 600); the h2, another size and the licensed focus title pass', () => {
    const xl = (sel: string): string => `${sel} {\n  font-size: var(--tor-text-xl);\n  font-weight: 600;\n  letter-spacing: var(--tor-tracking-tight);\n}`
    // the planted violations: .title at xl/600, CaseOverview's .ov-title, a
    // .topic-header h1 at md/600, the .*-title arm, and one inside a media wall
    const bad = new Map([
      [ZONE, sfc('  <div />', [xl('.title'), xl('.ov-title'), '.topic-header h1 {\n  font-size: var(--tor-text-md);\n  font-weight: 600;\n}', xl('.rl-title')].join('\n'))],
      [VIEW, sfc('  <div />', '@media (max-width: 639px) {\n  .title {\n    font-size: var(--tor-text-md);\n    font-weight: 600;\n  }\n}')],
    ])
    const hits = runLaw('L27', bad, true, anatomyOf([view()]))
    expect(hits.map((h) => h.text.split(' is ')[0])).toEqual(['L27: .title', 'L27: .ov-title', 'L27: h1', 'L27: .rl-title', 'L27: .title'])
    expect(hits.map((h) => h.line)).toEqual([8, 13, 18, 22, 9])
    // the look-alikes: another size, another weight, the bare h2, a -title-less class
    const ok = new Map([
      [ZONE, sfc('  <div />', ['.title-note { font-size: var(--tor-text-sm); font-weight: 600; }', '.title { font-size: var(--tor-text-xl); font-weight: 500; }', '.title { font-size: var(--tor-text-sm); font-weight: 600; }', '.subtitle { font-size: var(--tor-text-md); font-weight: 600; }'].join('\n'))],
      // Preferences' row-group heading, as the tree declares it
      ['web/src/components/preferences/AppearanceSection.vue', sfc('  <h2>Appearance</h2>', 'h2 {\n  font-size: var(--tor-text-md);\n  font-weight: 600;\n  margin: 0;\n}')],
    ])
    expect(run('L27', ok, anatomyOf([view()]))).toEqual([])
    // the licensed site by file: DashboardRuntime.vue's .focus-title passes,
    // the same rule in any other file fails
    const FOCUS = 'web/src/components/dashboards/DashboardRuntime.vue'
    const focus = xl('.focus-title')
    expect(L27_LICENSED_FILES.map((x) => x.path)).toEqual([FOCUS])
    expect(run('L27', new Map([[FOCUS, sfc('  <div />', focus)]]), anatomyOf([view()]))).toEqual([])
    // the same rule in any other file of the reach fails (the licensed files themselves are handed in too, empty)
    const licensedEmpty: [string, string][] = L27_LICENSED_FILES.map((x) => [x.path, ''])
    expect(run('L27', new Map<string, string>([[ZONE, sfc('  <div />', focus)], ...licensedEmpty]), anatomyOf([view()]))).toHaveLength(1)
    // the primitive's own rule (ui/) is never read: the reach, not the
    // grammar, keeps it out
    expect(reachOf([view()], '```zone S2\nweb/src/views/FixtureView.vue\nweb/src/components/ui/**\n```').inReach('web/src/components/ui/TorPageHeader.vue')).toBe(false)
  })

  it('L28: a TorFilter sits inside a TorFilterBar; the edit surface\'s two pickers are licensed by file, and the board\'s own bar is no longer (lane C wrapped it)', () => {
    // planted: a TorFilter directly in the view's header row, no bar above it
    const loose = both(['  <div class="row">', '    <h1>Test runs</h1>', '    <TorFilter', '      :filter="f"', '      context="testruns"', '    />', '  </div>'].join('\n'), '  <div />')
    expect(run('L28', loose, anatomyOf([view()]))).toEqual([
      `${VIEW}:7 L28: a TorFilter outside every TorFilterBar (a filter sits inside its surface's bar)`,
    ])
    // the look-alike: the bar above it (a slot template between is fine)
    const wrapped = both('  <TorFilterBar>\n    <template #search>\n      <TorFilter :filter="f" />\n    </template>\n  </TorFilterBar>', '')
    expect(run('L28', wrapped, anatomyOf([view()]))).toEqual([])
    // the licensed set, pinned: the two pickers and no third (the board's
    // own filter was PENDING until lane C's step 3 wrapped
    // DashboardFilterBar.vue in its TorFilterBar, task 3.C)
    expect(L28_LICENSED_FILES.map((x) => x.path)).toEqual([
      'web/src/components/dashboards/DashboardSettingsPanel.vue',
      'web/src/components/dashboards/WidgetConfigPanel.vue',
    ])
    expect(L28_LICENSED_FILES.every((x) => /edit surface's picker/.test(x.reason))).toBe(true)
    expect(L28_LICENSED_FILES.some((x) => /DashboardFilterBar\.vue$/.test(x.path)), 'the board\'s own bar is licensed no more: lane C wrapped it').toBe(false)
    // each licensed file passes with its loose TorFilter; the same tag in any other file fails
    const licensed = new Map(L28_LICENSED_FILES.map((x) => [x.path, sfc('  <div class="adhoc-pop">\n    <TorFilter :filter="q" context="dashboard" />\n  </div>')] as [string, string]))
    expect(run('L28', licensed, anatomyOf([view()]))).toEqual([])
    expect(run('L28', new Map([...licensed, [ZONE, sfc('  <TorFilter :filter="q" />')]] as [string, string][]), anatomyOf([view()]))).toEqual([
      `${ZONE}:5 L28: a TorFilter outside every TorFilterBar (a filter sits inside its surface's bar)`,
    ])
    // the board's own bar, the day its wrapper is removed: the same loose
    // tag under its real path is no licensed site any more
    expect(run('L28', new Map([['web/src/components/dashboards/DashboardFilterBar.vue', sfc('  <div class="adhoc-pop">\n    <TorFilter :filter="q" context="dashboard" />\n  </div>')]]), anatomyOf([view()]))).toEqual([
      'web/src/components/dashboards/DashboardFilterBar.vue:6 L28: a TorFilter outside every TorFilterBar (a filter sits inside its surface\'s bar)',
    ])
  })

  it('L29: at most one TorFilter per TorFilterBar (a count per bar, the bar named; a nested bar\'s filter is its own)', () => {
    const two = both('  <TorFilterBar>\n    <template #search>\n      <TorFilter :filter="a" />\n      <TorFilter :filter="b" />\n    </template>\n  </TorFilterBar>', '')
    expect(run('L29', two, anatomyOf([view()]))).toEqual([`${VIEW}:5 L29: a TorFilterBar holding 2 TorFilter (at most one per bar)`])
    // the one bar passes: one filter with its words and tokens; a nested
    // bar's filter belongs to the nested bar
    const ok = both(
      ['  <TorFilterBar>', '    <TorFilter v-model="words" :tokens="tokens" />', '    <TorFilterBar v-if="nested">', '      <TorFilter :filter="n" />', '    </TorFilterBar>', '  </TorFilterBar>'].join('\n'),
      '',
    )
    expect(run('L29', ok, anatomyOf([view()]))).toEqual([])
    // an empty bar is no violation
    expect(run('L29', both('  <TorFilterBar><template #status><span /></template></TorFilterBar>', ''), anatomyOf([view()]))).toEqual([])
  })

  it('L30: list rows are TorListRow: the structural arm reads ONLY the rows files the entry names; the CSS arm stays reach-wide', () => {
    const hand = [
      '  <ul class="members">',
      '    <li v-for="m in members" :key="m.id" class="member">',
      '      <span>{{ m.name }}</span>',
      '    </li>',
      '  </ul>',
      '  <table>',
      '    <tbody>',
      '      <tr v-for="r in rows" :key="r.id">',
      '        <td>{{ r.name }}</td>',
      '      </tr>',
      '    </tbody>',
      '  </table>',
    ].join('\n')
    const li = `${VIEW}:6 L30: a hand row root (<li v-for>) in ${VIEW}, a rows file of ${VIEW} (rows are TorListRow)`
    const tr = `${VIEW}:12 L30: a hand row root (<tr v-for>) in ${VIEW}, a rows file of ${VIEW} (rows are TorListRow)`
    // the entry names the view: both hand rows fail (the planted violation)
    expect(run('L30', both(hand, ''), anatomyOf([view([VIEW])]))).toEqual([li, tr])
    // the same elements in a file the entry's rows does not name: passes
    expect(run('L30', both(hand, ''), anatomyOf([view([ZONE])]))).toEqual([])
    expect(run('L30', both(hand, ''), anatomyOf([view()]))).toEqual([])
    // a rows file outside the view's reach (another zone's) is never read
    expect(run('L30', both(hand, ''), anatomyOf([view([VIEW])], (_v, f) => f === ZONE))).toEqual([])
    // the non-row sites: a TorListRow (any as), a row inside one, a thead's
    // tr, the virtual window's spacer tbody, a link list with no container
    const ok = [
      '  <tbody>',
      '    <TorListRow v-for="r in rows" :key="r.id" as="tr" />',
      '  </tbody>',
      '  <ul>',
      '    <TorListRow v-for="m in items" :key="m" as="li">',
      '      <li v-for="c in m.children" :key="c">{{ c }}</li>',
      '    </TorListRow>',
      '  </ul>',
      '  <table>',
      '    <thead><tr><th>Test run</th></tr></thead>',
      '    <tbody v-for="s in spacers" :key="s" class="spacer" />',
      '  </table>',
      '  <nav class="subnav">',
      '    <a v-for="l in links" :key="l.to" :href="safeHref(l.to)">{{ l.name }}</a>',
      '  </nav>',
    ].join('\n')
    expect(run('L30', both(ok, ''), anatomyOf([view([VIEW])]))).toEqual([])
    // the other containers: an ol, a treegrid and a table role
    const roles = ['  <ol><li v-for="a in as">{{ a }}</li></ol>', '  <div role="table"><div role="rowgroup"><a v-for="b in bs" :key="b">{{ b }}</a></div></div>', '  <div role="tree"><RouterLink v-for="n in nodes" :key="n" :to="n.to">{{ n }}</RouterLink></div>'].join('\n')
    expect(runLaw('L30', both(roles, ''), true, anatomyOf([view([VIEW])])).map((h) => [h.line, /\(<(\S+)/.exec(h.text)![1]])).toEqual([[5, 'li'], [6, 'a'], [7, 'RouterLink']])
    // the CSS arm, reach-wide: a redeclared row height and a .tor-row-on
    // rule fail in ANY file of the reach; a reference and a host's own
    // min-height pass
    const cssBad = new Map([
      [ZONE, sfc('  <div />', '.x {\n  --tor-row-height: 40px;\n}')],
      [VIEW, sfc('  <div />', '.list .tor-row-on {\n  background: red;\n}')],
    ])
    expect(run('L30', cssBad, anatomyOf([view()]))).toEqual([
      `${ZONE}:8 L30: .x redeclares --tor-row-height outside ui/ (TorListRow owns the row height and its on state)`,
      `${VIEW}:8 L30: .list .tor-row-on declares .tor-row-on outside ui/ (TorListRow owns the row height and its on state)`,
    ])
    const cssOk = sfc('  <div />', '.hand-row {\n  height: var(--tor-row-height);\n  min-height: 56px;\n  border-bottom: 1px solid var(--color-border-subtle);\n}\n.tor-row-on-x { color: red; }')
    expect(run('L30', new Map([[ZONE, cssOk]]), anatomyOf([view()]))).toEqual([])
  })

  it('L30\'s ancestor arm (unify-defects-runs-anatomy, P4): a tree row — a native row tag with role="treeitem" repeated by an ancestor <template v-for> — fails red inside a list container; the note and the census item under the same template pass, and so does the look-alike outside a list container', () => {
    // the planted violation: the registry's hand group row as it stood
    // (the v-for rode the parent template, so the v-for arm never read it)
    const planted = [
      '  <ul role="tree">',
      '    <template v-for="g in groups" :key="g.key">',
      '      <li class="group" role="treeitem" :aria-level="1">',
      '        <button class="group-btn">{{ g.label }}</button>',
      '      </li>',
      '    </template>',
      '  </ul>',
    ].join('\n')
    expect(run('L30', both(planted, ''), anatomyOf([view([VIEW])]))).toEqual([
      `${VIEW}:7 L30: a hand row root (<li role="treeitem"> under a <template v-for>) in ${VIEW}, a rows file of ${VIEW} (rows are TorListRow)`,
    ])
    // the file the entry does not name, or a reach that excludes it: never read
    expect(run('L30', both(planted, ''), anatomyOf([view([ZONE])]))).toEqual([])
    expect(run('L30', both('', planted), anatomyOf([view([VIEW])], (_v, f) => f === VIEW))).toEqual([])
    // the non-rows under the same template: the grouped list's note and
    // Milestones' census item carry no treeitem role (none is a tree row)
    const notes = ['  <ul>', '    <template v-for="n in notes" :key="n">', '      <li class="gnote-li">{{ n }}</li>', '      <li class="census-row">{{ n }}</li>', '    </template>', '  </ul>'].join('\n')
    expect(run('L30', both(notes, ''), anatomyOf([view([VIEW])]))).toEqual([])
    // the look-alikes: the same tree row outside a list container (a
    // menu's items), a static tree row no template repeats, and a tree
    // row inside a TorListRow
    const looks = [
      '  <nav class="menu">',
      '    <template v-for="i in items" :key="i">',
      '      <li role="treeitem">{{ i }}</li>',
      '    </template>',
      '  </nav>',
      '  <ul>',
      '    <li role="treeitem">static</li>',
      '    <TorListRow v-for="r in rows" :key="r" as="li">',
      '      <template v-for="c in r.children" :key="c">',
      '        <li role="treeitem">{{ c }}</li>',
      '      </template>',
      '    </TorListRow>',
      '  </ul>',
    ].join('\n')
    expect(run('L30', both(looks, ''), anatomyOf([view([VIEW])]))).toEqual([])
  })

  it('L31: a TorDetailHeader passes its entity id (id= or :id= on the tag); a reasoned marker counts, never lists', () => {
    const why = 'L31: a TorDetailHeader without id (its subject has an entity id: pass id and kind, so the chip renders)'
    // planted: a header with a title but no id, in the view and in a zone component
    expect(run('L31', both('  <TorDetailHeader title="Case" />', '  <TorDetailHeader\n    title="Nested"\n    level="2"\n  />'), anatomyOf([view()]))).toEqual([
      `${VIEW}:5 ${why}`,
      `${ZONE}:5 ${why}`,
    ])
    // the id renders through the chip: static, bound and v-bind
    const ok = both(
      '  <TorDetailHeader title="Case" id="01JVV9Z9Z9Z9Z9Z9Z9Z9Z9Z9Z9" kind="case" />',
      ['  <TorDetailHeader :title="c.title" :id="c.id" kind="case" />', '  <TorDetailHeader v-bind:id="run.id" title="Run" />'].join('\n'),
    )
    expect(run('L31', ok, anatomyOf([view()]))).toEqual([])
    // the waiver: the marker on the previous line waives the one site, counted
    const waived = new Map([[VIEW, sfc(['  <!-- design-law-ok L31: the subject is a new unsaved item, no entity id yet -->', '  <TorDetailHeader title="New" />'].join('\n'))]])
    expect(run('L31', waived, anatomyOf([view()]))).toEqual([])
    expect(waivedCountOf('L31', waived, anatomyOf([view()]))).toBe(1)
  })

  it('L32: no text-transform uppercase outside ui/, minus the licensed set: by form (size and tracking, never the colour) and by file (seven files)', () => {
    const up = (sel: string, decls: string): string => `${sel} {\n${decls}\n  text-transform: uppercase;\n}`
    const why = 'declares text-transform: uppercase outside the licensed set (a section heading is TorSection; the one licensed uppercase style is .tor-eyebrow)'
    // planted: a section title class uppercased
    expect(run('L32', new Map([[ZONE, sfc('  <div />', up('.sec-title', '  font-size: var(--tor-text-sm);\n  font-weight: 600;'))]]), anatomyOf([view()]))).toEqual([`${ZONE}:8 L32: .sec-title ${why}`])
    // by form: the eyebrow, the strip's More menu's group heading, and a
    // 2xs/xs label with the caps tracking (a secondary label and a rule
    // declaring no colour both pass: the form reads SIZE and TRACKING)
    const form = [
      up('.tor-eyebrow', '  font-size: var(--tor-text-2xs);'),
      up('.owner-label', '  font-size: var(--tor-text-xs);\n  font-weight: 500;\n  letter-spacing: var(--tor-tracking-caps);\n  color: var(--color-text-muted);'),
      // a secondary label (CompareModeView.vue's .cmv-pdelta-title) and a rule declaring no colour (AttachmentCompare.vue's .att-cmp-same-hint)
      up('.cmv-pdelta-title', '  font-size: var(--tor-text-xs);\n  font-weight: 600;\n  letter-spacing: var(--tor-tracking-caps);\n  color: var(--color-text-secondary);'),
      up('.att-cmp-same-hint', '  margin-left: auto;\n  font-size: var(--tor-text-2xs);\n  letter-spacing: var(--tor-tracking-caps);'),
      up('.card-title', '  font-size: var(--tor-text-2xs);\n  letter-spacing: var(--tor-tracking-caps);\n  color: var(--color-text-muted);'),
      up('.more-h', '  margin: 0;\n  font-size: var(--tor-text-2xs);\n  font-weight: 600;\n  letter-spacing: var(--tor-tracking-caps);'),
    ].join('\n')
    expect(run('L32', new Map([[ZONE, sfc('  <div />', form)]]), anatomyOf([view()]))).toEqual([])
    // the form's refusals: 2xs without the caps tracking (the origin badge's
    // shape), xs with another tracking
    const refused = [up('.origin-chip', '  font-size: var(--tor-text-2xs);\n  color: var(--color-text-muted);'), up('.x-label', '  font-size: var(--tor-text-xs);\n  letter-spacing: var(--tor-tracking-tight);')].join('\n')
    expect(runLaw('L32', new Map([[ZONE, sfc('  <div />', refused)]]), true, anatomyOf([view()])).map((h) => h.line)).toEqual([8, 13])
    // by file, pinned: the four compare label files, the two origin-chip files, the report's view file
    expect(L32_LICENSED_FILES.map((x) => x.path)).toEqual([
      'web/src/components/report/compare/AttachmentPairView.vue',
      'web/src/components/report/compare/AttachmentsSection.vue',
      'web/src/components/report/compare/ChangeList.vue',
      'web/src/components/report/compare/TextCompare.vue',
      'web/src/components/analytics/MilestoneSourcesCard.vue',
      'web/src/components/settings/RequirementsSourcesSection.vue',
      'web/src/views/TestRunReportView.vue',
    ])
    // the origin badges pass by name, and the same rule in any other file of the zone fails
    const chip = up('.origin-chip', '  font-size: var(--tor-text-2xs);\n  color: var(--color-text-muted);')
    const byFile = new Map(L32_LICENSED_FILES.map((x) => [x.path, sfc('  <div />', chip)] as [string, string]))
    expect(run('L32', byFile, anatomyOf([view()]))).toEqual([])
    expect(runLaw('L32', new Map([...byFile, [ZONE, sfc('  <div />', chip)]] as [string, string][]), true, anatomyOf([view()])).map((h) => h.file)).toEqual([ZONE])
  })

  it('L32: a column head is licensed by no form: a th or a [role=columnheader] in capitals fails, small and tracked too; a section label in that form passes', () => {
    const up = (sel: string, decls: string): string => `${sel} {\n${decls}\n  text-transform: uppercase;\n}`
    const why = 'declares text-transform: uppercase on a column head (a column head is sentence case)'
    const read = (css: string): string[] => runLaw('L32', new Map([[ZONE, sfc('  <div />', css)]]), true, anatomyOf([view()])).map((h) => h.text)
    const plain = '  text-align: left;'
    const tracked = '  font-size: var(--tor-text-xs);\n  letter-spacing: var(--tor-tracking-caps);'
    const smaller = '  font-size: var(--tor-text-2xs);\n  letter-spacing: var(--tor-tracking-caps);'
    // every way a rule names a head: the tag (bare, under a class, with a
    // class, over its sort control), the role, and a list that also names a
    // licensed selector
    const heads = ['th', '.gtable th', 'thead th.num', 'th button', '.grid :deep(th)', '[role=columnheader]', ".grid [role='columnheader']", '.tor-eyebrow, th']
    for (const sel of heads) {
      for (const decls of [plain, tracked, smaller]) {
        expect(read(up(sel, decls)), `${sel} with ${decls}`).toEqual([`L32: ${sel} ${why}`])
      }
    }
    // the control: the same small tracked form on a section label passes, and
    // so does a class that only ends in those letters
    expect(read([up('.owner-label', tracked), up('.path', smaller)].join('\n'))).toEqual([])
  })

  it('L33: at most one TorToolbarMore per header, and none beside a header in the same row', () => {
    // planted: two in one header's actions (the second named), and one beside a header
    const two = both(
      ['  <TorPageHeader title="Test runs">', '    <template #actions>', '      <TorToolbarMore :items="a" />', '      <TorToolbarMore :items="b" />', '    </template>', '  </TorPageHeader>'].join('\n'),
      ['  <div class="row">', '    <TorPageHeader title="Test runs" />', '    <TorToolbarMore :items="a" />', '  </div>'].join('\n'),
    )
    expect(run('L33', two, anatomyOf([view()]))).toEqual([
      `${VIEW}:8 L33: a second TorToolbarMore inside <TorPageHeader> (at most one per header)`,
      `${ZONE}:7 L33: a TorToolbarMore beside a header in the same row (a second page menu; the header holds the one)`,
    ])
    // passes: the header's own menu; the strip's own menu (no header in its
    // row); a body row's menu under a header; nested headers, each with its own
    const ok = both(
      [
        '  <TorPageHeader title="Test runs">',
        '    <template #actions>',
        '      <TorToolbarMore :items="a" />',
        '    </template>',
        '  </TorPageHeader>',
        '  <div class="strip"><DashboardTabs /><TorToolbarMore :items="tabs" /></div>',
        '  <div class="body"><TorToolbarMore :items="rows" /></div>',
      ].join('\n'),
      [
        '  <TorPageHeader title="Test runs">',
        '    <template #nav>',
        '      <TorPaneHeader level="2" title="Pane">',
        '        <template #actions><TorToolbarMore :items="p" /></template>',
        '      </TorPaneHeader>',
        '    </template>',
        '    <template #actions><TorToolbarMore :items="a" /></template>',
        '  </TorPageHeader>',
      ].join('\n'),
    )
    expect(run('L33', ok, anatomyOf([view()]))).toEqual([])
  })

  it('L34: the count line comes from the header\'s count prop: a hand .subtitle, .page-subtitle or .page-count RULE in the VIEW file; a badge count and a zone\'s rule pass', () => {
    const why = (cls: string): string => `L34: .${cls} is a hand count line in the view (the header's count prop renders it)`
    // planted: the hand count line's rule in the view's style block (never a template element)
    const bad = new Map([
      [VIEW, sfc('  <div />', '.subtitle {\n  margin: 0;\n  color: var(--color-text-muted);\n  font-size: var(--tor-text-sm);\n}\n.view .page-subtitle { color: red; }\n.page-count.bold { color: red; }')],
      [ZONE, sfc('  <div />', '.tab-count { color: red; }')],
    ])
    expect(run('L34', bad, anatomyOf([view()]))).toEqual([`${VIEW}:8 ${why('subtitle')}`, `${VIEW}:13 ${why('page-subtitle')}`, `${VIEW}:14 ${why('page-count')}`])
    // passes: every badge count and a row's meta line, a template element with
    // no rule behind it, and the same .subtitle rule in a zone component
    const ok = new Map([
      [VIEW, sfc('  <p class="subtitle">7 test runs</p>', ['.tab-count { color: red; }', '.rl-count, .retry-count, .lt-group-count { color: red; }', '.subtitles, .x-subtitle { color: red; }', '.row-meta.tor-nums { color: red; }'].join('\n'))],
      [ZONE, sfc('  <div />', '.subtitle { color: red; }')],
    ])
    expect(run('L34', ok, anatomyOf([view()]))).toEqual([])
    // no view listed: no file is the view
    expect(run('L34', bad, anatomyOf([]))).toEqual([])
  })

  it('L35: one TorEmptyState RENDERS per pane root (exclusive branches count once), and no prose empty paragraph: by file, then by sole content', () => {
    // planted: two under one pane root, both rendered at once
    const two = new Map([[ZONE, sfc(['  <section data-testid="plant">', '    <div>', '      <TorEmptyState title="A" />', '      <TorEmptyState title="B" />', '    </div>', '  </section>'].join('\n'))]])
    expect(runLaw('L35', two, true, anatomyOf([view()])).map((h) => [h.line, h.text.slice(h.text.indexOf('L35:'))])).toEqual([
      [7, 'L35: TorEmptyState under one pane root (<section> at line 5) with 2 rendered at once (one per pane)'],
      [8, 'L35: TorEmptyState under one pane root (<section> at line 5) with 2 rendered at once (one per pane)'],
    ])
    // MetricHistoryPanel's shape: two states under ONE root, in exclusive branches (the look-alike)
    const panel = (extra: string): string =>
      [
        '  <section class="mhp" data-testid="metric-history-panel">',
        '    <TorSkeleton v-if="loading && !series" />',
        '    <TorErrorState v-else-if="error" :message="error.message" />',
        '    <TorEmptyState v-else-if="!registry.length" title="No metrics extracted" hint="Upload attachments carrying metrics." />',
        '    <template v-else>',
        '      <div class="controls"><span>Metric</span></div>',
        '      <MetricPlot v-if="option" :option="option" />',
        '      <TorEmptyState v-else-if="series && series.total === 0" title="No points in this window" hint="Widen the time window." />',
        extra,
        '    </template>',
        '  </section>',
      ]
          .filter(Boolean)
          .join('\n')
    expect(run('L35', new Map([[ZONE, sfc(panel(''))]]), anatomyOf([view()]))).toEqual([])
    // planted: a second state in the SAME branch as the panel's (both rendered
    // at once): the two that render together are named, the root's own
    // alternating state (line 8) is not
    expect(runLaw('L35', new Map([[ZONE, sfc(panel('      <TorEmptyState v-if="planted" title="Second" />'))]]), true, anatomyOf([view()])).map((h) => h.line)).toEqual([12, 13])
    // DualReport's shape: one state per side under four roots, the roots exclusive
    const side = (which: string): string[] => [
      '    <div class="dr-col-body">',
      `      <ResultPane v-if="${which}Result" />`,
      `      <div v-else-if="${which}Counterpart" data-testid="pane-counterpart-${which}">`,
      '        <TorEmptyState title="Counterpart" />',
      '      </div>',
      `      <div v-else data-testid="pane-empty-${which}">`,
      `        <TorEmptyState title="No ${which}" />`,
      '      </div>',
      '    </div>',
    ]
    const dual = ['  <div class="dr">', '    <section class="dr-col">', ...side('base'), '    </section>', '    <section class="dr-col">', ...side('current'), '    </section>', '  </div>'].join('\n')
    expect(run('L35', new Map([[ZONE, sfc(dual)]]), anatomyOf([view()]))).toEqual([])
    // two panes with one state each; two exclusive states on a root with no testid
    const panes = ['  <section data-testid="a"><TorEmptyState title="A" /></section>', '  <section data-testid="b"><TorEmptyState title="B" /></section>', '  <div class="c"><TorEmptyState v-if="x" title="C" /><TorEmptyState v-else title="D" /></div>'].join('\n')
    expect(run('L35', new Map([[ZONE, sfc(panes)]]), anatomyOf([view()]))).toEqual([])

    // the prose, prong 1 (by file): a rows file's paragraph fails wherever it sits
    const rows = new Map([[VIEW, sfc(['  <div class="lane">', '    <p class="lane-empty">Nothing here yet. Adjust the filter.</p>', '    <span class="hint">Or clear it</span>', '  </div>'].join('\n'))]])
    const whyRows = `${VIEW}:6 L35: a prose empty paragraph (<p class="lane-empty">) in ${VIEW}, a rows file of ${VIEW} (the empty state is TorEmptyState)`
    expect(run('L35', rows, anatomyOf([view([VIEW])]))).toEqual([whyRows])
    // the same paragraph in a file the rows do not name, beside its siblings: passes
    expect(run('L35', rows, anatomyOf([view()]))).toEqual([])
    expect(run('L35', rows, anatomyOf([view([ZONE])]))).toEqual([])
    // prong 2 (by sole content): fails in any file of the reach (LinksTab's shape)
    const sole = sfc([
      '  <div class="lks">',
      '    <div',
      '      v-else',
      '      class="lks-empty"',
      '      data-testid="links-empty"',
      '    >',
      '      <p class="lks-empty-line">',
      '        No links yet. Paste a URL<template v-if="firstTrackerName">, or create an issue</template>.',
      '      </p>',
      '    </div>',
      '  </div>',
    ].join('\n'))
    expect(run('L35', new Map([[ZONE, sole]]), anatomyOf([view()]))).toEqual([
      `${ZONE}:11 L35: a prose empty paragraph (<p class="lks-empty-line">) as the only child element of a pane root (<div> at line 6) (the empty state is TorEmptyState)`,
    ])
    // the look-alikes, in a non-rows file: UnassignedRunsLane's paragraph beside
    // its siblings; ChangeList's beside the section v-for; a loading line with
    // aria-busy; a paragraph inside a popover or a sheet (even a sole one); a
    // paragraph with no class; a class naming none of the three
    const lookalikes = [
      '  <div class="lane" data-testid="unassigned-lane">',
      '    <p class="hint">Runs stay here by design.</p>',
      '    <TorSkeleton v-if="loading && !runs.length" />',
      '    <TorErrorState v-else-if="error" />',
      '    <p v-else-if="!runs.length" class="empty">No unassigned runs: every run resolves to a milestone.</p>',
      '    <table v-else><tbody><tr><td>run</td></tr></tbody></table>',
      '  </div>',
      '  <div class="clist" data-testid="compare-change-list">',
      '    <div class="clist-body">',
      '      <p v-if="!groups.length" class="clist-empty" data-testid="cmp-list-empty">No pairs in this view.</p>',
      '      <section v-for="g in groups" :key="g.key" class="clist-group"><span>{{ g.label }}</span></section>',
      '    </div>',
      '  </div>',
      '  <div data-testid="picker">',
      '    <p class="cpick-empty" aria-busy="true">Loading pairs</p>',
      '    <p class="cpick-empty">Nothing selected</p>',
      '    <span class="cpick-head">Pick a pair</span>',
      '  </div>',
      '  <TorPopover>',
      '    <div class="more-menu" data-testid="dashboard-more">',
      '      <input v-model="q" type="search">',
      '      <p v-if="!sections.length" class="more-empty">Nothing matches.</p>',
      '    </div>',
      '  </TorPopover>',
      '  <TorSheet :open="open">',
      '    <div data-testid="sheet-body"><p class="empty">Nothing in the sheet</p></div>',
      '  </TorSheet>',
      '  <div data-testid="no-class"><p>Nothing here, no class</p></div>',
      '  <div data-testid="other-class"><p class="hint">A hint</p></div>',
      '  <section class="rp-sec" data-testid="rp-results">',
      '    <h3 class="rp-h">Tests in this test run</h3>',
      '    <p v-if="loading" class="rp-none" aria-busy="true">Loading</p>',
      '    <p v-else-if="resultsTotal > results.length" class="rp-none rp-deflist-cap">Capped</p>',
      '    <p v-else class="rp-none">No results</p>',
      '  </section>',
    ].join('\n')
    expect(run('L35', new Map([[ZONE, sfc(lookalikes)]]), anatomyOf([view()]))).toEqual([])
    // the reading is pinned: the sheet's paragraph, taken out of its overlay, is a sole content
    const bare = sfc('  <div data-testid="sheet-body"><p class="empty">Nothing in the sheet</p></div>')
    expect(run('L35', new Map([[ZONE, bare]]), anatomyOf([view()]))).toHaveLength(1)
  })

  it('L36: the status word\'s case: any text-transform capitalize in the reach, outside the two parity files and the licensed plane chip; no JavaScript arm', () => {
    // planted: the report overview's verdict pill, capitalized
    expect(run('L36', new Map([[ZONE, sfc('  <div />', '.ov-verdict {\n  text-transform: capitalize;\n}')]]), anatomyOf([view()]))).toEqual([
      `${ZONE}:8 L36: .ov-verdict declares text-transform: capitalize (a status word is the palette's lowercase word; TorStatusChip owns it)`,
    ])
    // the two parity files, named by the law: the counts row's labels and the report's result-status line
    const cap = sfc('  <div />', '.x {\n  text-transform: capitalize;\n}')
    const parity = ['web/src/components/ui/TorStatusCount.vue', 'web/src/components/report/ComposedResultDetail.vue']
    expect(run('L36', new Map(parity.map((p) => [p, cap] as [string, string])), anatomyOf([view()]))).toEqual([])
    // the licensed plane chip by file, pinned; the same rule in another settings file fails
    expect(L36_LICENSED_FILES.map((x) => x.path)).toEqual(['web/src/components/settings/ImportPreviewDialog.vue'])
    const chip = sfc('  <div />', '.plane-chip {\n  display: inline-flex;\n  text-transform: capitalize;\n}')
    expect(run('L36', new Map(L36_LICENSED_FILES.map((x) => [x.path, chip])), anatomyOf([view()]))).toEqual([])
    expect(run('L36', new Map([['web/src/components/settings/ReportDefaultsForm.vue', chip]]), anatomyOf([view()]))).toHaveLength(1)
    // no JavaScript arm: a capitalizing call is never read
    const js = "<script setup lang=\"ts\">\nconst cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)\n</script>\n<template>\n  <span>{{ cap(status) }}</span>\n</template>\n"
    expect(run('L36', new Map([[ZONE, js]]), anatomyOf([view()]))).toEqual([])
  })

  it('the reach: a view\'s file plus its zone\'s components (the LAST block naming it is its zone); ui/ and the kept files never; a kept file is never scanned while its zone is', () => {
    const ZONES = [
      '```zone S4',
      'web/src/components/defects/**',
      'web/src/views/DefectsView.vue',
      '```',
      '```zone S6',
      'web/src/components/report/**',
      '!web/src/components/report/TreeNodeRow.vue',
      'web/src/views/Compare*View.vue',
      '```',
      '```zone B',
      'web/src/components/defects/**',
      'web/src/views/DefectsView.vue',
      '```',
    ].join('\n')
    const defects: MigratedView = { path: 'web/src/views/DefectsView.vue', rows: ['web/src/components/defects/RegistryLane.vue'] }
    const compare: MigratedView = { path: 'web/src/views/CompareResultsView.vue', rows: [] }
    const orphan: MigratedView = { path: 'web/src/views/OrphanView.vue', rows: [] }
    const reach = reachOf([defects, compare, orphan], ZONES, KEPT_FILES)
    // the zone is the LATER block naming the view (zones.md rule 4)
    expect(reach.zoneOf(defects)).toBe('B')
    expect(reach.zoneOf(compare)).toBe('S6')
    expect(reach.zoneOf(orphan)).toBeNull()
    // a kept file is never scanned: CompareFilterBar.vue (kept) is out while
    // RegistryLane.vue, the same zone, is in
    expect(reach.inReachOf(defects, 'web/src/components/defects/compare/CompareFilterBar.vue')).toBe(false)
    expect(reach.inReachOf(defects, 'web/src/components/defects/RegistryLane.vue')).toBe(true)
    expect(reach.inReachOf(defects, defects.path)).toBe(true)
    expect(reach.inReachOf(defects, compare.path)).toBe(false)
    // the glob grammar: ** any depth including none, * within one segment, ! removes from its own block
    expect(reach.inReachOf(compare, 'web/src/components/report/SomePane.vue')).toBe(true)
    expect(reach.inReachOf(compare, 'web/src/components/report/compare/CompareShell.vue')).toBe(true)
    expect(reach.inReachOf(compare, 'web/src/components/report/compare/PairHeader.vue')).toBe(false)
    expect(reach.inReachOf(compare, 'web/src/components/report/TreeNodeRow.vue')).toBe(false)
    expect(reach.inReachOf(compare, 'web/src/components/reportX/A.vue')).toBe(false)
    // ui/ is never in the reach (the primitives are the law's source)
    expect(reach.inReach('web/src/components/ui/TorPageHeader.vue')).toBe(false)
    // a view no block names: its file alone (the gate reports it)
    expect(reach.inReach(orphan.path)).toBe(true)
    expect(reach.inReachOf(orphan, 'web/src/components/defects/RegistryLane.vue')).toBe(false)
    // the union
    expect(reach.inReach('web/src/components/defects/RegistryLane.vue')).toBe(true)
    expect(reach.inReach('web/src/components/report/compare/CompareShell.vue')).toBe(true)
    expect(reach.inReach('web/src/components/cases/CaseLinksTab.vue')).toBe(false)
    // end to end: the kept file's loose TorFilter is not read, the lane's is
    const corpus = new Map<string, string>([
      ['web/src/components/defects/compare/CompareFilterBar.vue', sfc('  <div class="bar"><TorFilter :filter="f" /></div>')],
      ['web/src/components/defects/RegistryLane.vue', sfc('  <div class="lane"><TorFilter :filter="f" /></div>')],
      [defects.path, sfc('  <div />')],
    ])
    const handed = new Map([...corpus].filter(([p]) => reach.inReach(p)))
    expect([...handed.keys()].sort()).toEqual([defects.path, 'web/src/components/defects/RegistryLane.vue'].sort())
    expect(runLaw('L28', handed, true, { anatomy: { views: [defects], inReachOf: reach.inReachOf } }).map((h) => h.file)).toEqual(['web/src/components/defects/RegistryLane.vue'])
  })

  it('the lists, pinned: the non-pages by name with their reasons, the kept files by name with their reasons, and no path in two lists', () => {
    expect(ANATOMY_EXEMPT.map((x) => x.path)).toEqual([
      'web/src/views/ReportCompareView.vue',
      'web/src/views/LoginView.vue',
      'web/src/views/StyleguideView.vue',
      'web/src/views/ReportExternalView.vue',
      'web/src/views/BareAttachmentView.vue',
      'web/src/views/AppLanding.vue',
      'web/src/views/ProjectHomeRedirect.vue',
      'web/src/views/ProjectSpaceRedirect.vue',
      'web/src/views/ReportRedirectView.vue',
      'web/src/views/DashboardsShell.vue',
      'web/src/components/dashboards/BoardWidgetView.vue',
      'web/src/views/CompareEntryView.vue',
    ])
    const kept = KEPT_FILES.map((x) => x.path)
    // design 3's: the awesome report's own anatomy (nineteen files), its tab and its overview, the ruling's compare keep; design 9's pair header
    expect(kept.slice(0, 19).every((p) => /^web\/src\/components\/report\/\w+\.vue$/.test(p))).toBe(true)
    expect(kept.slice(19, 23)).toEqual([
      'web/src/components/report/ResultDefectsTab.vue',
      'web/src/components/report/RunOverviewView.vue',
      'web/src/components/defects/compare/CompareFilterBar.vue',
      'web/src/components/report/compare/PairHeader.vue',
    ])
    // step 2's own finding, by name: the filter primitive (the ui/ exception's reason)
    expect(kept.slice(23)).toEqual(['web/src/components/filter/TorFilter.vue'])
    expect(KEPT_FILES.every((x) => x.reason.length >= 40)).toBe(true)
    expect(ANATOMY_EXEMPT.every((x) => x.reason.length >= 40)).toBe(true)
    // no product page is in the exemption list: none of the listed views is exempt, none of the exempt is listed
    const listed = new Set(MIGRATED_VIEWS.map((v) => v.path))
    for (const x of ANATOMY_EXEMPT) expect(listed.has(x.path), `${x.path} is both listed and exempt`).toBe(false)
    // a kept file is inside a zone, never the view itself: no listed view is kept
    for (const k of KEPT_FILES) expect(listed.has(k.path), `${k.path} is both listed and kept`).toBe(false)
  })

  it('missingSince: the growth check\'s pure comparison on injected lists (a removed path named; a grown, an equal and a renamed list pass; a swap is named)', () => {
    const list = (paths: string[]): string =>
      `export const MIGRATED_VIEWS: readonly MigratedView[] = [\n${paths.map((p) => `  { path: '${p}', rows: [] },`).join('\n')}\n]\n`
    const a = 'web/src/views/A.vue'
    const b = 'web/src/views/B.vue'
    const c = 'web/src/views/C.vue'
    // a path that left with nothing added is named
    expect(missingSince(list([a, b]), list([a]))).toEqual([b])
    expect(missingSince(list([a, b, c]), list([c]))).toEqual([a, b])
    // a grown list, an equal list: nothing
    expect(missingSince(list([a, b]), list([a, b, c]))).toEqual([])
    expect(missingSince(list([a, b]), list([a, b]))).toEqual([])
    // a renamed list (one path gone, one path added, the gone path's file gone too: the default reader): nothing (its reason belongs in the commit message)
    expect(missingSince(list([a, b]), list([a, c]))).toEqual([])
    // a swap is never a rename (the code review's F-2): one path gone whose
    // FILE still exists beside one added is a dropped view passing beside an
    // added one, and the gone path is named; the same two lists with the file
    // gone are the rename. The reader is asked about the gone path alone.
    const nf = 'web/src/views/NotFoundView.vue'
    const cases = 'web/src/views/CasesView.vue'
    const milestones = 'web/src/views/MilestonesView.vue'
    const asked: string[] = []
    const onDisk = (p: string): boolean => {
      asked.push(p)
      return true
    }
    expect(missingSince(list([nf, cases]), list([nf, milestones]), onDisk)).toEqual([cases])
    expect(asked).toEqual([cases])
    expect(missingSince(list([nf, cases]), list([nf, milestones]), () => false)).toEqual([])
    // no list at the base: null, never an empty pass (the gate skips there)
    expect(missingSince('export const OTHER = 1\n', list([a]))).toBeNull()
    // the reader: a prose mention before the declaration, a comment inside the
    // list, double quotes, a nested rows array and a bracket in a trailing comment
    const odd = [
      "/** MIGRATED_VIEWS: the list. A comment may say path: 'not/an/entry' */",
      'export const MIGRATED_VIEWS: readonly MigratedView[] = [',
      "  // path: 'still/not/an/entry'",
      `  { path: "${a}", rows: ['web/src/components/x/X.vue'] },`,
      `  { path: '${b}', rows: [] }, // a trailing comment with a bracket ]`,
      ']',
    ].join('\n')
    expect(migratedPaths(odd)).toEqual([a, b])
    expect(missingSince(odd, list([a, b]))).toEqual([])
    expect(missingSince(odd, list([a]))).toEqual([b])
  })
})
