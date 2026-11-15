import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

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
    // focus and active states")
    expect(block).toContain('.primary:hover:not(:disabled)')
    expect(block).toContain('.primary:focus-visible')
    expect(block).toContain('.primary:disabled')
    expect(baseCss).toContain('--color-focus-ring')
  })

  it('the .ghost verb: the quiet control surface, hover + focus + disabled', () => {
    const block = ruleBlock(baseCss, '.ghost')
    for (const needle of [
      '--color-border-default',
      '--color-control-bg',
      '--color-text-secondary',
      '.ghost:hover:not(:disabled)',
      '.ghost:focus-visible',
      '.ghost:disabled',
    ]) {
      expect(block, `.ghost must style ${needle}`).toContain(needle)
    }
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

/** the CSS text from a selector's first occurrence to the next
 * top-level rule (enough to hold the selector family + its states) */
function ruleBlock(css: string, selector: string): string {
  const i = css.indexOf(selector)
  if (i < 0) throw new Error(`selector ${selector} has no rule anywhere — the class renders browser defaults`)
  // a generous window: the rule + its :hover/:focus-visible/:disabled
  // siblings that follow inside the same family block
  return css.slice(i, i + 2600)
}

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
      'src/components/case/CaseCommentsPanel.vue',
      'src/views/DashboardView.vue',
      'src/views/LoginView.vue',
    ] as const) {
      let src: string
      try {
        src = readFileSync(join(import.meta.dirname, '..', f), 'utf8')
      } catch {
        continue // the panel may live elsewhere; the two views carry the law
      }
      const styleAt = src.indexOf('<style')
      const template = styleAt >= 0 ? src.slice(0, styleAt) : src
      const optsIn = /class="[^"]*\btor-btn\b/.test(template)
      expect(optsIn, `${f} carries tor-btn — it must NOT (it has its own sheet)`).toBe(false)
    }
  })
})
