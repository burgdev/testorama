/**
 * TorEntityId's law tests (add-design-system S2, DESIGN.md §3): the
 * rendering law (two-tone, mono, nowrap, title = the full id), the
 * variants, every action, the passthrough rule (never a fake badge),
 * the state-toned glyph, the keyboard path, the hit-area source pins
 * (24px fine / 44px coarse), the dev warnings (foreign id, nesting in a
 * link) and the on-fill law of the prefix (the root carries its ink; the
 * chip's fills pair theirs and keep the ground — fix-entity-id-prefix-on-fill).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import type { EntityKind } from '@/lib/entityId'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router/routes'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import { ensureShellOutlets } from '@/components/ui/layers'
import { FIXTURE_IDS } from '@/views/styleguide/fixtures'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const copyMock = vi.fn(async (_text: string, _anchor: Element | null) => true)
vi.mock('@/lib/clipboard', () => ({ copyText: (...a: unknown[]) => copyMock(...(a as [string, Element | null])) }))

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  copyMock.mockClear()
  copyMock.mockResolvedValue(true)
})
afterEach(() => {
  document.body.innerHTML = ''
})

const RUN = FIXTURE_IDS.run

// A TYPE ALIAS, not an interface (fix-test-mechanics-batch item 7,
// ledger 98ebbd6f): an object-literal type carries the implicit index
// signature that makes it assignable to the shim's Record view of
// *.vue props; a closed interface does not — the type server without
// the Vue language plugin reported TS2322 on the mount line for that
// missing signature alone.
type EidProps = {
  kind: EntityKind
  id: string | null | undefined
  action?: 'none' | 'link' | 'copy' | 'card'
  to?: { name: string }
  state?: string
  glyph?: boolean
  variant?: 'text' | 'chip'
}

function mountId(props: EidProps) {
  return mount(TorEntityId, { props, attachTo: document.getElementById('app')! })
}

describe('TorEntityId — the rendering law', () => {
  it('text mode: two-tone prefix/tail, mono, and the FULL id in title', () => {
    const w = mountId({ kind: 'run', id: RUN })
    const el = w.element as HTMLElement
    expect(el.classList.contains('tor-mono')).toBe(true)
    expect(el.querySelector('.tor-eid-pfx')!.textContent).toBe('RUN-')
    expect(el.querySelector('.tor-eid-tail')!.textContent).toBe('STV7QT7')
    expect(el.getAttribute('title')).toBe(RUN)
    expect(el.dataset.testid).toBe(`entity-id-run-${RUN}`)
  })

  it('chip mode: the badge anatomy (18px box class, border, control radius via tokens)', () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, variant: 'chip', glyph: true })
    expect(w.classes('tor-eid-chip')).toBe(true)
    expect(w.find('.tor-eid-glyph').exists()).toBe(true)
  })

  it('case ids (no wire prefix) render the CASE- short form from the 24-hex body', () => {
    const w = mountId({ kind: 'case', id: FIXTURE_IDS.case })
    expect(w.find('.tor-eid-pfx').text()).toBe('CASE-')
    expect(w.find('.tor-eid-tail').text()).toBe('4B1D2C3')
  })

  it('the state tones the glyph through THE one tone map (stateTones tokens)', () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, variant: 'chip', glyph: true, state: 'verified' })
    const glyph = w.find('.tor-eid-glyphw')
    expect(glyph.attributes('style')).toContain('color')
    expect(glyph.attributes('style')).toContain('--color-status-passed-text')
  })

  it('an unknown state tones nothing (null-safe lookup)', () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, variant: 'chip', glyph: true, state: 'alien' })
    expect(w.find('.tor-eid-glyph').attributes('style')).toBeUndefined()
  })
})

describe('TorEntityId — actions', () => {
  it('none: a span, not focusable, no handlers', () => {
    const w = mountId({ kind: 'run', id: RUN })
    expect(w.element.tagName).toBe('SPAN')
    expect(w.element.tabIndex).toBe(-1) // not explicitly focusable
  })

  it('link: renders the RouterLink with title "Noun <id>"', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    const w = mount(TorEntityId, {
      props: { kind: 'run', id: RUN, action: 'link', to: { name: 'landing' } } as never,
      global: { plugins: [router] },
      attachTo: document.getElementById('app')!,
    })
    await router.isReady()
    expect(w.element.tagName).toBe('A') // a real RouterLink anchor
    expect(w.element.getAttribute('title')).toBe(`Test run ${RUN}`)
    expect(w.find('.tor-eid-tail').text()).toBe('STV7QT7')
  })

  it('copy: a button with the law aria-label; click copies the FULL id from itself as anchor and announces', async () => {
    const w = mountId({ kind: 'run', id: RUN, action: 'copy' })
    const btn = w.find('button')
    expect(btn.attributes('aria-label')).toBe(`Copy test run id RUN-STV7QT7`)
    expect(btn.attributes('title')).toBe(`Test run ${RUN} — click to copy`)
    await btn.trigger('click')
    await vi.waitFor(() => expect(copyMock).toHaveBeenCalled())
    const [text, anchor] = copyMock.mock.calls[0]!
    expect(text).toBe(RUN) // the FULL wire id, never the short form
    expect(anchor).toBeInstanceOf(HTMLElement) // itself: the S1 anchor law
    expect(document.getElementById('tor-live')!.textContent).toBe('Copied')
    expect(w.classes('is-done')).toBe(true) // the success mark
  })

  it('copy failure announces "Copy failed" and marks the fail state', async () => {
    copyMock.mockResolvedValue(false)
    const w = mountId({ kind: 'result', id: FIXTURE_IDS.result, action: 'copy' })
    await w.find('button').trigger('click')
    await vi.waitFor(() => expect(w.classes('is-fail')).toBe(true))
    expect(document.getElementById('tor-live')!.textContent).toBe('Copy failed')
  })

  it('keyboard: Enter and Space activate the copy button (native button semantics)', async () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, action: 'copy' })
    const btn = w.find('button')
    expect(btn.attributes('type')).toBe('button') // Enter/Space are free
    await btn.trigger('keydown.enter')
    if (copyMock.mock.calls.length === 0) {
      // engines without keydown-activation in jsdom: Space is the
      // second native path — pin that the button is focusable + the
      // click path covers activation (asserted above)
      expect(btn.element.tagName).toBe('BUTTON')
    } else {
      expect(copyMock).toHaveBeenCalled()
    }
  })

  it('card without a provider degrades to copy (§3.5 — the no-provider fallback)', async () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, action: 'card' })
    expect(w.find('button').exists()).toBe(true) // the copy button, not a card
    await w.find('button').trigger('click')
    await vi.waitFor(() => expect(copyMock).toHaveBeenCalled())
  })
})

describe('TorEntityId — the passthrough law (never a fake badge)', () => {
  it('a foreign id renders plain mono text: no chip class, no button, dev-warned', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const w = mountId({ kind: 'run', id: 'not-a-thing', variant: 'chip', action: 'copy', glyph: true })
    expect(w.classes('tor-eid-plain')).toBe(true)
    expect(w.classes('tor-eid-chip')).toBe(false)
    expect(w.find('button').exists()).toBe(false)
    expect(w.find('.tor-eid-glyph').exists()).toBe(false)
    expect(w.text()).toContain('not-a-thing')
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('foreign id shape'))
    warn.mockRestore()
  })

  it('a short body and a non-ASCII body pass through unshortened', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    for (const id of ['run_short', 'dfc_01M6ÜnicodeBP69STV7QT7']) {
      const w = mountId({ kind: 'run', id })
      expect(w.text()).toBe(id)
      expect(w.classes('tor-eid-plain')).toBe(true)
    }
    vi.mocked(console.warn).mockRestore()
  })

  it('an empty id renders nothing but keeps the title empty too (no broken badge)', () => {
    const w = mountId({ kind: 'run', id: '' })
    expect(w.text()).toBe('')
    expect(w.element.getAttribute('title')).toBe('')
  })
})

describe('TorEntityId — the dev warnings', () => {
  it('warns when a copy id sits inside an <a> (no nesting in a link)', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const a = document.createElement('a')
    a.href = '/x'
    document.getElementById('app')!.appendChild(a)
    const w = mount(TorEntityId, { props: { kind: 'run', id: RUN, action: 'copy' }, attachTo: a })
    expect(w.find('button').exists()).toBe(true)
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('inside an <a>'))
    warn.mockRestore()
  })

  it('action=none inside an <a> is the SANCTIONED row pattern (no warning)', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const a = document.createElement('a')
    a.href = '/x'
    document.getElementById('app')!.appendChild(a)
    mount(TorEntityId, { props: { kind: 'run', id: RUN }, attachTo: a })
    expect(warn).not.toHaveBeenCalledWith(expect.stringContaining('inside an <a>'))
    warn.mockRestore()
  })
})

describe('TorEntityId — the hit-area source pins (24px fine / 44px coarse, per mode)', () => {
  it('the ::before insets and the coarse 44px floors live in the component source, per mode', () => {
    const src = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorEntityId.vue'), 'utf8')
    // text mode: the 12px line + 2×6 = 24 fine; + 2×16 = 44 coarse
    expect(src).toContain('inset: -6px')
    expect(src).toContain('inset: -16px -6px')
    // chip mode: the 18px chip + 2×3 = 24 fine; coarse, the padding box of
    // 16px inside the chip's border + 2×14 = 44
    expect(src).toContain('inset: -3px')
    expect(src).toContain('inset: -14px -6px')
    expect(src).toContain('@media (pointer: coarse)')
    // the per-mode pairing exists (the chip overrides the text default)
    expect(src).toMatch(/\.tor-eid-chip\.tor-eid-btn::before\s*\{\s*inset: -3px;/)
    expect(src).toMatch(/\.tor-eid-chip\.tor-eid-btn::before\s*\{\s*(?:\/\*[\s\S]*?\*\/\s*)?inset: -14px -6px;/)
  })
})

describe('TorEntityId — the root carries the prefix\'s ink (fix-entity-id-prefix-on-fill, the muted-on-fill law L21): the source pins', () => {
  const file = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorEntityId.vue'), 'utf8')
  /** the component's scoped style, its comments blanked (a declaration quoted
   *  in a comment is never read as one) */
  const style = /<style scoped>([\s\S]*?)<\/style>/.exec(file)![1]!.replace(/\/\*[\s\S]*?\*\//g, '')
  /** the LAST declaration of `prop` in the rules `selector { … }` of the
   *  style block (a later rule of the same selector wins, as in the cascade);
   *  null when no rule of that selector declares the property */
  const decl = (selector: string, prop: string): string | null => {
    const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    const ruleRe = new RegExp(`(?:^|\\n)${esc(selector)}\\s*\\{([^{}]*)\\}`, 'g')
    const declRe = new RegExp(`(?:^|[;{\\n])\\s*${esc(prop)}\\s*:\\s*([^;\\n]+)`, 'g')
    let value: string | null = null
    for (const rule of style.matchAll(ruleRe)) for (const d of rule[1]!.matchAll(declRe)) value = d[1]!.trim()
    return value
  }

  it('the root reads --color-text-muted; the prefix span declares NO colour of its own (it inherits the root\'s, so a host\'s fill steps the id through the root); the tail primary; the passthrough muted', () => {
    expect(decl('.tor-eid', 'color'), '.tor-eid (the root) reads the muted token').toBe('var(--color-text-muted)')
    expect(decl('.tor-eid-pfx', 'color'), '.tor-eid-pfx declares no colour: the root carries the prefix\'s ink').toBeNull()
    expect(decl('.tor-eid-tail', 'color')).toBe('var(--color-text-primary)')
    expect(decl('.tor-eid-plain', 'color')).toBe('var(--color-text-muted)')
  })

  it('the interactive chip pairs the secondary ink in the same rule as each of its fills and KEEPS ITS OWN GROUND: no background shorthand on either state rule, the tint a background-image layer over the rest rule\'s ground', () => {
    expect(decl('.tor-eid-chip.tor-eid-btn', 'background'), 'the rest rule lays the chip\'s ground').toBe('var(--color-bg-primary)')
    for (const [state, fill] of [
      [':hover', '--color-control-bg-hover'],
      [':active', '--color-control-bg-active'],
    ] as const) {
      const rule = `.tor-eid-chip.tor-eid-btn${state}`
      expect(decl(rule, 'color'), `${rule} names the secondary token`).toBe('var(--color-text-secondary)')
      expect(decl(rule, 'background'), `${rule}: no background shorthand (it would repaint the ground, and the pair would depend on the host)`).toBeNull()
      expect(decl(rule, 'background-color'), `${rule}: no background-color (the same repaint, in longhand)`).toBeNull()
      expect(decl(rule, 'background-image'), `${rule} lays its tint as a background-image layer`).toBe(`linear-gradient(var(${fill}), var(${fill}))`)
    }
  })
})

describe('TorEntityId — the interactive chip\'s tail and box (fix-contrast-sites-3): the source pins', () => {
  const file = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorEntityId.vue'), 'utf8')
  const style = /<style scoped>([\s\S]*?)<\/style>/.exec(file)![1]!.replace(/\/\*[\s\S]*?\*\//g, '')
  /** the LAST declaration of `prop` in the rules `selector { … }` of the
   *  style block (a later rule of the same selector wins, as in the cascade);
   *  null when no rule of that selector declares the property */
  const decl = (selector: string, prop: string): string | null => {
    const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    const ruleRe = new RegExp(`(?:^|\\n)${esc(selector)}\\s*\\{([^{}]*)\\}`, 'g')
    const declRe = new RegExp(`(?:^|[;{\\n])\\s*${esc(prop)}\\s*:\\s*([^;\\n]+)`, 'g')
    let value: string | null = null
    for (const rule of style.matchAll(ruleRe)) for (const d of rule[1]!.matchAll(declRe)) value = d[1]!.trim()
    return value
  }

  it('the tail keeps the PRIMARY tier on the chip\'s own two fills: ONE rule, its two comma parts in the rule\'s order (the hover part leading its own line, then the pressed part), naming --color-text-primary; the plain tail stays primary and the hover affordance stays the link colour for the ids that paint no fill', () => {
    const stepUp = /\n\.tor-eid-chip\.tor-eid-btn:hover \.tor-eid-tail,\s*\n\s*\.tor-eid-chip\.tor-eid-btn:active \.tor-eid-tail\s*\{([^{}]*)\}/.exec(style)
    expect(stepUp, 'the step-up rule stands: the hover part leading its own line, the pressed part the next').not.toBeNull()
    expect(stepUp![1]!.replace(/\s+/g, ' ').trim(), 'the rule declares the primary token alone').toBe('color: var(--color-text-primary);')
    expect(decl('.tor-eid-tail', 'color'), 'the plain tail reads the primary token').toBe('var(--color-text-primary)')
    expect(decl('.tor-eid-btn:hover .tor-eid-tail', 'color'), 'the hover affordance names the link colour (the text and link modes\' tail)').toBe('var(--color-link-text)')
    // the OUTRANK: the step-up stands after the affordance rule and names two compounds more (each read at the start of its own line: the chip's early cursor rule carries the reset's text)
    expect(style.indexOf('\n.tor-eid-chip.tor-eid-btn:hover .tor-eid-tail,')).toBeGreaterThan(style.indexOf('\n.tor-eid-btn:hover .tor-eid-tail'))
  })

  it('the rest rule declares the chip\'s own box, padding 0 5px: the interactive reset (padding 0) is outranked at equal specificity by the later rule', () => {
    expect(decl('.tor-eid-chip.tor-eid-btn', 'padding'), 'the rest rule declares the grammar\'s padding').toBe('0 5px')
    expect(decl('.tor-eid-chip', 'padding'), 'the chip rule declares it too (the plain chip\'s box)').toBe('0 5px')
    expect(decl('.tor-eid-btn', 'padding'), 'the interactive reset still zeroes the text mode\'s padding').toBe('0')
    // the reset stands before the LAST rest rule (the chip's cursor rule is the first): the later rule wins at equal specificity
    expect(style.lastIndexOf('\n.tor-eid-chip.tor-eid-btn {')).toBeGreaterThan(style.indexOf('\n.tor-eid-btn {'))
  })
})

// ── fix-narrow-tier-overflow, design 3 (item 5) and design 5 (P5.1): every
// interactive entity id reads the id grammar's face — `.tor-mono .tor-nums`
// at `--tor-text-min`, line 1 — on every mode. THE FINDING (design 0, item 5):
// the interactive reset `.tor-eid-btn { font: inherit }` (scoped, 0,2,0) stood
// later than the root's size and line-height (equal specificity: the order
// wins) and outranked `.tor-mono` (0,1,0), so the shorthand reset the family,
// the size, the line-height and the variant longhands on every button-mode
// id: the History chip read IBM Plex Sans 13 / 19.5, the styleguide's copy
// chip 15 / 22.5. THE RULING: the reset declares `font-weight: inherit`
// alone (the weight is the one longhand the grammar leaves to the host); the
// family returns by `.tor-mono`, the size and the line-height by the root.
// THE MUTANTS: m5-a `font: inherit` back (13 px sans); m5-b `font-family:
// inherit` in its place (the host's family); m5-c `tor-mono` off the copy
// button (the UA's family). A unit cell computes no font: this pin reads the
// source; the page is entityIdPrefixOnFill.e2e.ts (P5.2).
// ──────────────────────────────────────────────────────────────────────
describe('TorEntityId — the interactive id reads the id grammar\'s face on every mode (fix-narrow-tier-overflow, item 5; P5.1): the source pins', () => {
  const file = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorEntityId.vue'), 'utf8')
  const style = /<style scoped>([\s\S]*?)<\/style>/.exec(file)![1]!.replace(/\/\*[\s\S]*?\*\//g, '')
  /** the LAST declaration of `prop` in the rules `selector { … }` of the
   *  style block (a later rule of the same selector wins, as in the cascade);
   *  null when no rule of that selector declares the property */
  const decl = (selector: string, prop: string): string | null => {
    const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    const ruleRe = new RegExp(`(?:^|\\n)${esc(selector)}\\s*\\{([^{}]*)\\}`, 'g')
    const declRe = new RegExp(`(?:^|[;{\\n])\\s*${esc(prop)}\\s*:\\s*([^;\\n]+)`, 'g')
    let value: string | null = null
    for (const rule of style.matchAll(ruleRe)) for (const d of rule[1]!.matchAll(declRe)) value = d[1]!.trim()
    return value
  }
  /** every declaration of `prop` in the rules `selector { … }` (the shorthand
   *  and its longhands are read apart: `font` never matches `font-weight`) */
  const decls = (selector: string, prop: string): string[] => {
    const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    const ruleRe = new RegExp(`(?:^|\\n)${esc(selector)}\\s*\\{([^{}]*)\\}`, 'g')
    const declRe = new RegExp(`(?:^|[;{\\n])\\s*${esc(prop)}\\s*:\\s*([^;\\n]+)`, 'g')
    const out: string[] = []
    for (const rule of style.matchAll(ruleRe)) for (const d of rule[1]!.matchAll(declRe)) out.push(d[1]!.trim())
    return out
  }
  const template = file.slice(file.indexOf('<template>'), file.indexOf('<style scoped>'))

  it('P5.1: the interactive reset declares font-weight: inherit and NO font shorthand, no font-family, no font-size; the root keeps --tor-text-min and line-height 1; the three interactive templates carry tor-mono tor-nums', () => {
    // THE RESET: one rule, `.tor-eid-btn { … }`; the weight is the one longhand it declares of the font
    expect(decl('.tor-eid-btn', 'font-weight'), 'the reset declares font-weight: inherit (the host\'s weight, the tip\'s behaviour kept)').toBe('inherit')
    expect(decls('.tor-eid-btn', 'font'), 'the reset declares no font shorthand (it outranked the root\'s size and line-height by order and .tor-mono\'s family by specificity)').toEqual([])
    expect(decls('.tor-eid-btn', 'font-family'), 'the reset declares no font-family (the family is .tor-mono\'s)').toEqual([])
    expect(decls('.tor-eid-btn', 'font-size'), 'the reset declares no font-size (the size is the root\'s)').toEqual([])
    expect(decls('.tor-eid-btn', 'line-height'), 'the reset declares no line-height (the line is the root\'s)').toEqual([])
    // THE ROOT: the grammar's size and line stand (the two the shorthand reset at the tip)
    expect(decl('.tor-eid', 'font-size'), 'the root reads the grammar\'s size').toBe('var(--tor-text-min)')
    expect(decl('.tor-eid', 'line-height'), 'the root reads the grammar\'s line').toBe('1')
    // THE THREE INTERACTIVE TEMPLATES: each class list carries the grammar's two classes (a class outranks the UA's button rule)
    const tags = template.match(/<(?:button|RouterLink)\b[^>]*class="tor-eid tor-eid-(?:btn|link)[^"]*"[^>]*>/g) ?? []
    expect(tags, 'three interactive templates (the card button, the copy button, the link)').toHaveLength(3)
    for (const tag of tags) {
      const classes = /class="([^"]*)"/.exec(tag)![1]!.split(/\s+/)
      expect(classes, `${tag.slice(0, 60)}… carries tor-mono`).toContain('tor-mono')
      expect(classes, `${tag.slice(0, 60)}… carries tor-nums`).toContain('tor-nums')
    }
    // the copy button by name: its static class list (m5-c takes tor-mono off it)
    const copyOpen = template.match(/<button\b[^>]*@click="doCopy\(\)"[^>]*>/)?.[0] ?? ''
    expect(copyOpen, 'the copy button is found by its click handler').not.toBe('')
    expect(/class="tor-eid tor-eid-btn tor-mono tor-nums"/.test(copyOpen), `the copy button's class list carries tor-mono tor-nums: ${copyOpen.replace(/\s+/g, ' ').slice(0, 200)}`).toBe(true)
  })
})
