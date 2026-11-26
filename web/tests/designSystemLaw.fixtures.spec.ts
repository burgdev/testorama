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
import { runLaw } from './designLaw/scan'
import type { Files } from './designLaw/scan'

const V = 'web/src/fixture/violating.vue'
const C = 'web/src/fixture/clean.vue'

function pair(violating: string, clean: string): Files {
  return new Map([
    [V, violating],
    [C, clean],
  ])
}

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
    const files = pair(violating, clean)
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
    const files = pair(violating, clean)
    const hits = runLaw('L22', files)
    expect(hits.length).toBe(2)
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
