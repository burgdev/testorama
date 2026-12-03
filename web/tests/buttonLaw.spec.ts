import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'

const baseCss = readFileSync(join(import.meta.dirname, '..', 'src', 'styles', 'base.css'), 'utf8')

/** every file the judgment names as an unstyled class user */
const CALL_SITES = [
  'src/views/MilestonesView.vue',
  'src/components/milestones/ReDerivePanel.vue',
  'src/components/milestones/MilestonesTable.vue',
  'src/components/settings/PropertyTypeRegistry.vue',
] as const

describe('B1B-01 — the button law is DEFINED (one shared floor in base.css)', () => {
  it('the .primary verb: the intent fill, the house geometry, every state', () => {
    const block = ruleBlock(baseCss, '.primary')
    for (const needle of [
      '--color-intent-primary-bg',
      '--color-intent-primary-on-bg',
      'var(--tor-radius-control)',
      'cursor: pointer',
    ]) {
      expect(block, `.primary must style ${needle}`).toContain(needle)
    }
    // the states: hover, disabled, and FOCUS-VISIBLE in the token (the
    // judgment: "the browser defaults also replace the token hover,
    // focus and active states"). S1b fix round (review finding 3):
    // the family's focus-visible rule is GONE BY DESIGN — a per-family
    // `outline: none` at (0,3,0) beat the forced-colors fallback and
    // primary/ghost lost ALL focus indication under forced colors. The
    // family's focus state is now the GLOBAL halo ring (§5.1.7): one
    // composed rule for every interactive element, with the
    // forced-colors outline fallback right after it.
    expect(block).toContain('.primary:hover:not(:disabled)')
    expect(block).toContain('.primary:disabled')
    expect(baseCss).toContain('--color-focus-ring')
    expect(baseCss).toContain('box-shadow: var(--tor-row-mark, 0 0 #0000), var(--tor-ring, 0 0 #0000), var(--tor-elev, 0 0 #0000)')
    expect(baseCss).toContain('outline: 2px solid Highlight')
  })

  it('the .ghost verb: the quiet control surface, hover + focus + disabled', () => {
    const block = ruleBlock(baseCss, '.ghost')
    for (const needle of [
      '--color-border-default',
      '--color-control-bg',
      '--color-text-secondary',
      '.ghost:hover:not(:disabled)',
      '.ghost:disabled',
    ]) {
      expect(block, `.ghost must style ${needle}`).toContain(needle)
    }
    // focus-visible: the GLOBAL halo ring owns it (see the .primary
    // verb — S1b fix round, review finding 3); no per-family rule
    expect(baseCss).toContain('box-shadow: var(--tor-row-mark, 0 0 #0000), var(--tor-ring, 0 0 #0000), var(--tor-elev, 0 0 #0000)')
  })

  it('the .small modifier: the compact 24px geometry on the 12px text floor', () => {
    const small = ruleBlock(baseCss, '.small')
    expect(small).toContain('height: 24px')
    // xs (13px) sits above the 12px content floor; nothing smaller
    expect(small).toContain('var(--tor-text-xs)')
  })

  it('the shared anatomy sets the house geometry (28px control, the sm body size)', () => {
    const shared = ruleBlock(baseCss, '.tor-btn.primary,')
    for (const needle of ['height: 28px', 'var(--tor-text-sm)', 'var(--tor-radius-control)']) {
      expect(shared, `the shared block must carry ${needle}`).toContain(needle)
    }
  })

  it('every judgment-named call site still uses the vocabulary (the classes now resolve)', () => {
    for (const f of CALL_SITES) {
      const src = readFileSync(join(import.meta.dirname, '..', f), 'utf8')
      expect(src, `${f} uses the button vocabulary`).toMatch(/class="tor-btn (primary|ghost)( small| small inline-retry)?"/)
    }
  })
})

/** every .vue/.css under web/src (the family scan's corpus) */
function walkVue(dir = join(import.meta.dirname, '..', 'src')): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walkVue(p))
    else if (/\.vue$/.test(name)) out.push(p)
  }
  return out
}

function walkSrc(dir = join(import.meta.dirname, '..', 'src')): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walkSrc(p))
    else if (/\.(vue|css)$/.test(name)) out.push(p)
  }
  return out
}

/** the CSS text from a selector's first occurrence to the next
 * top-level rule (enough to hold the selector family + its states) */
function ruleBlock(css: string, selector: string): string {
  const i = css.indexOf(selector)
  if (i < 0) throw new Error(`selector ${selector} has no rule anywhere — the class renders browser defaults`)
  // a generous window: the rule + its :hover/:focus-visible/:disabled
  // siblings that follow inside the same family block
  return css.slice(i, i + 2600)
}

describe('B2-02 — the primary family pairs -bg with -on-bg (every implementation)', () => {
  // the settings Save button shipped with -text on the fill (1.36:1
  // light / 1.42:1 dark — a near-invisible label). The family check:
  // EVERY rule in web/src that paints the intent-primary fill and sets
  // a text color must read the -on-bg ink; label-less surfaces (dots,
  // fills, underlines) carry no text and are exempt.
  it('no rule pairs the primary fill with a non-on-bg text color', () => {
    const offenders: string[] = []
    for (const file of walkSrc()) {
      const rel = relative(join(import.meta.dirname, '..'), file).split(sep).join('/')
      const css = readFileSync(file, 'utf8')
      for (const m of css.matchAll(/[^{}]*\{[^}]*\}/g)) {
        const rule = m[0]
        if (!/background(?:-color)?\s*:\s*[^;]*var\(--color-intent-primary-bg\)/.test(rule)) continue
        const color = rule.match(/(?<![-\w])color\s*:\s*([^;}]+)/)?.[1]?.trim()
        if (color && !color.includes('--color-intent-primary-on-bg')) {
          offenders.push(`${rel}: ${color} on the primary fill — ${rule.split('{')[0].trim().slice(-70)}`)
        }
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})

describe('B1BR2-03 — the vocabulary law walks EVERY file (not just the named four)', () => {
  // the round-2 proof: UnassignedRunsLane shipped class="ghost small more"
  // with no tor-btn and no scoped rule, and no gate caught it because the
  // law was pinned per file. The generalized check: EVERY <button> in
  // web/src whose static class list uses the vocabulary (primary/ghost/
  // small) must carry the tor-btn carrier, or the file's OWN <style> must
  // define that vocabulary class (the opt-out surfaces: CaseCommentsPanel
  // and LoginView style their own .ghost/.primary; DashboardView's own
  // sheet burned down with add-ui-page-anatomy task 3.C, its header's
  // primary and its dialog's buttons on the tor-btn carrier).
  const VOCAB = ['primary', 'ghost', 'small'] as const
  it('no <button> uses the vocabulary without the carrier or its own sheet', () => {
    const offenders: string[] = []
    for (const file of walkVue()) {
      const rel = relative(join(import.meta.dirname, '..'), file).split(sep).join('/')
      const src = readFileSync(file, 'utf8')
      const styleAt = src.indexOf('<style')
      // comments cannot opt anyone in: strip them before the tag scan
      const tpl = (styleAt >= 0 ? src.slice(0, styleAt) : src).replace(/<!--[\s\S]*?-->/g, '')
      const sheet = styleAt >= 0 ? src.slice(styleAt) : ''
      for (const m of tpl.matchAll(/<button\b[^>]*>/gs)) {
        const cls = m[0].match(/(?:^|\s)class="([^"]*)"/)?.[1]
        if (!cls) continue
        const classes = cls.split(/\s+/).filter(Boolean)
        const used = VOCAB.filter((v) => classes.includes(v))
        if (!used.length || classes.includes('tor-btn')) continue
        const own = used.some((v) => new RegExp(`\\.${v}\\s*[,{:.\\[]`).test(sheet))
        if (!own) offenders.push(`${rel}: <button class="${cls}"> — no tor-btn, no .${used.join('/.')} rule in this file`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})

describe('the floor is opt-in (the review fix: no leak into scoped sheets)', () => {
  it('the floor selectors REQUIRE the tor-btn carrier — a bare .primary never matches', () => {
    // every floor rule is scoped: no bare '.primary {' / '.ghost {' / '.small {' remains
    const bare = baseCss.match(/(^|\n)\.(primary|ghost|small)\s*[,{:]/g) ?? []
    expect(bare, `bare floor selectors remain: ${bare.join(' | ')}`).toEqual([])
    // and the tor-btn-scoped floor exists
    expect(baseCss).toMatch(/\.tor-btn\.primary,/)
    expect(baseCss).toMatch(/\.tor-btn\.small\s*\{/)
  })

  it('scoped sheets with their own .primary/.ghost do NOT opt in (the leak surfaces)', () => {
    for (const f of [
      'src/components/cases/CaseCommentsPanel.vue',
      'src/views/LoginView.vue',
    ] as const) {
      let src: string
      try {
        src = readFileSync(join(import.meta.dirname, '..', f), 'utf8')
      } catch {
        throw new Error(`leak-surface check: named file ${f} not found — fix the path`)
      }
      const styleAt = src.indexOf('<style')
      const template = styleAt >= 0 ? src.slice(0, styleAt) : src
      const optsIn = /class="[^"]*\btor-btn\b/.test(template)
      expect(optsIn, `${f} carries tor-btn — it must NOT (it has its own sheet)`).toBe(false)
    }
  })
})
