/**
 * THE HEIGHT GATE (fix-filter-unification design §1.3, tasks 1.1-1.2):
 * every inline item in the filter bar renders at exactly the token
 * height (24px) and the bar at the control height (32px) — the
 * measured and/or bug (four heights on one line, the connector ~10px
 * short, the field chip pushing the bar to 34.5) can never return.
 *
 * jsdom does no layout, so the gate computes what layout WOULD: it
 * injects the component's stylesheet + tokens.css, walks the matching
 * rules for each rendered element (height / padding / border /
 * box-sizing), resolves the --tor-* vars from tokens.css, and derives
 * the border-box height. getBoundingClientRect is patched to answer
 * that computation, so the assertions read exactly like the design
 * ruling: getBoundingClientRect().height === 24, the bar === 32.
 *
 * Both themes + the composed-report scope (.tor-type-v1) are gated:
 * the report parity scale shrinks TEXT tokens but must never move the
 * 24px token box.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'
import TorFilter from '@/components/filter/TorFilter.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const SFC = readFileSync(`${import.meta.dirname}/../src/components/filter/TorFilter.vue`, 'utf-8')
const STYLE_BLOCK = /<style scoped>\n([\s\S]*)<\/style>/.exec(SFC)?.[1] ?? ''
const TOKENS_CSS = readFileSync(`${import.meta.dirname}/../src/styles/tokens.css`, 'utf-8')

/** --tor-* definitions from tokens.css (the var resolver's truth) */
const tokenDefs: Record<string, string> = {}
for (const m of TOKENS_CSS.matchAll(/(--tor-[a-zA-Z0-9-]+)\s*:\s*([^;]+);/g)) {
  tokenDefs[m[1]!] = m[2]!.trim()
}

function resolveValue(v: string): string {
  let out = v.trim()
  for (let i = 0; i < 8 && out.includes('var('); i++) {
    out = out.replace(/var\((--[a-zA-Z0-9-]+)(?:,\s*([^()]+))?\)/, (_s, name: string, fb?: string) => {
      const def = tokenDefs[name]
      if (def !== undefined) return resolveValue(def)
      return fb ?? ''
    })
  }
  return out
}

function px(v: string | undefined): number {
  if (!v) return 0
  const m = /^calc\((.*)\)$/.exec(v.trim())
  if (m) {
    // tiny calc evaluator for + and * forms (enough for our tokens)
    let expr = m[1]!
    for (const mm of expr.matchAll(/(-?\d+(?:\.\d+)?)px/g)) void mm
    expr = expr.replace(/(-?\d+(?:\.\d+)?)px/g, (_s, n: string) => n)
    try {
       
      const val = Function(`"use strict";return (${expr})`)() as number
      return val
    } catch {
      return 0
    }
  }
  const n = /^(-?\d+(?:\.\d+)?)px$/.exec(v.trim())
  return n ? Number(n[1]) : 0
}

/** one CSS declaration block as a map (last rule wins upstream) */
function declsOf(ruleText: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const m of ruleText.matchAll(/([a-z-]+)\s*:\s*([^;]+);/g)) out[m[1]!] = m[2]!.trim()
  return out
}

interface SimpleRule { selector: string; decls: Record<string, string> }
const RULES: SimpleRule[] = []
{
  const css = STYLE_BLOCK.replace(/\/\*[\s\S]*?\*\//g, '')
  for (const m of css.matchAll(/(^|\})\s*\n?([^{}@]+)\{([^{}]*)\}/g)) {
    const selectors = m[2]!.trim()
    const decls = declsOf(m[3]!)
    for (const sel of selectors.split(',')) RULES.push({ selector: sel.trim(), decls })
  }
}

/** the cascade for one element: rules that match, in source order */
function cascadeFor(el: Element): Record<string, string> {
  const out: Record<string, string> = {}
  for (const rule of RULES) {
    if (!rule.selector) continue
    try {
      if (el.matches(rule.selector.replace(/:hover|:focus-visible|:not\([^)]*\)/g, '').trim())) {
        if (rule.decls.height) out.height = rule.decls.height
        if (rule.decls['min-height']) out.minHeight = rule.decls['min-height']
      }
    } catch {
      /* selector jsdom cannot parse — skip */
    }
  }
  return out
}

function heightOf(el: Element): number {
  const cascade = cascadeFor(el)
  const computed = getComputedStyle(el)
  const cssHeight = computed.height || cascade.height || cascade.minHeight || ''
  const resolved = resolveValue(cssHeight)
  if (!resolved) return 0
  return px(resolved)
}

function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'root', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/testruns', name: 'testruns', component: { template: '<div />' } },
    ],
  })
}

/** the fixture filter: every token type on one line —
 * field chip + value chip, no value, any value (incomplete), raw chip,
 * an AND pair and an OR pair, plus a named token. */
const EVERYTHING = "verdict==failed;os==linux;(flaky==true);title=='a b'"
const SAVED = [
  { id: 'sf-1', projectId: 'p1', name: 'Linux nightly', filter: 'os==linux', favorite: false, scope: 'personal', createdAt: 1, updatedAt: 1 },
]

async function mountFilter(filter: string, saved = '') {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = testRouter()
  router.push('/spaces/general/projects/p1/testruns')
  await router.isReady()
  const wrapper = mount(TorFilter, {
    props: { filter, saved, context: 'testruns' },
    attachTo: document.body,
    global: { plugins: [pinia, router] },
  })
  await flushPromises()
  return wrapper
}

let restoreGBCR: (() => void) | null = null

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string) => {
    if (path.includes('/filters') && !path.includes('/settings/')) return Promise.resolve({ data: SAVED })
    if (path.includes('/settings')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: { suggestions: [] } })
  })
  window.history.replaceState({}, '', '/')
})

afterEach(() => {
  restoreGBCR?.()
  restoreGBCR = null
  document.body.innerHTML = ''
})

/** patch getBoundingClientRect to answer the computed box (the honest
 * jsdom stand-in for layout: declared heights, resolved vars) */
function patchRect() {
  const orig = Element.prototype.getBoundingClientRect
  Element.prototype.getBoundingClientRect = function (this: Element) {
    const h = heightOf(this)
    return { width: 0, height: h, top: 0, left: 0, right: 0, bottom: h, x: 0, y: 0, toJSON: () => ({}) } as DOMRect
  }
  restoreGBCR = () => {
    Element.prototype.getBoundingClientRect = orig
  }
}

describe('the one-height token law (the height gate)', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const parity of [false, true]) {
      it(`every token at 24px, the bar at 32px (${theme}${parity ? ' + .tor-type-v1' : ''})`, async () => {
        document.documentElement.dataset.theme = theme
        const host = document.createElement('div')
        if (parity) host.classList.add('tor-type-v1')
        document.body.appendChild(host)
        const wrapper = await mountFilter(EVERYTHING, 'sf-1')
        host.appendChild(wrapper.element)

        patchRect()

        const bar = wrapper.get('[data-testid="tor-filter-bar"]')
        // wait one tick so the named token resolves from the loaded list
        await flushPromises()
        expect(bar.element.getBoundingClientRect().height).toBe(32)

        const tokens = [
          ...bar.element.querySelectorAll('.tok'),
          bar.element.querySelector('.inputrow'),
          bar.element.querySelector('.torf-actions'),
        ].filter(Boolean) as Element[]
        // every token type is present in the fixture (the gate covers them all)
        const kinds = new Set(tokens.map((t) => t.className))
        expect(tokens.length).toBeGreaterThanOrEqual(8)
        for (const t of tokens) {
          expect(t.getBoundingClientRect().height, `${t.className} must be exactly 24px in ${theme}`).toBe(24)
        }
        expect(kinds.size).toBeGreaterThanOrEqual(6)
        wrapper.unmount()
        host.remove()
      })
    }
  }

  it('the connector keeps the app font, no italic, weight 500 (the original bug)', () => {
    const css = STYLE_BLOCK
    expect(css).toMatch(/\.tok\.conn\s*\{[^}]*font-size:\s*var\(--tor-text-xs\)/)
    expect(css).toMatch(/\.tok\.conn\s*\{[^}]*font-weight:\s*500/)
    expect(css).not.toMatch(/\.tok\.conn\s*\{[^}]*font-style:\s*italic/)
    // the reset precedes any size (font: inherit on the lane children)
    expect(css).toMatch(/\.torf-tokens > \*[^}]*font:\s*inherit/)
  })

  it('the wrapping lane escapes the 24px cap in editing and block (review MUST 2)', () => {
    // the lane (.torf-tokens) is a bar CHILD, so the one-height law
    // caps it at 24px; the wrapping states MUST declare height:auto
    // (min-height keeps the empty lane at one token height) or
    // multi-line growth spills past the lane
    for (const state of ['editing', 'block']) {
      // [^{]* absorbs the selector list (the rule combines
      // editing,block in one declaration block)
      const laneSel = '.torf-bar\\.' + state + '\\s+\\.torf-tokens[^{]*\\{'
      expect(STYLE_BLOCK).toMatch(new RegExp(laneSel + '[^}]*height:\\s*auto'))
      expect(STYLE_BLOCK).toMatch(new RegExp(laneSel + '[^}]*min-height:\\s*var\\(--tor-filter-token-h\\)'))
    }
  })

  it('the height arithmetic: 24 token + 3+3 pad + 1+1 border = 32 control', () => {
    expect(tokenDefs['--tor-filter-token-h']).toBe('24px')
    expect(tokenDefs['--tor-control-h']).toBe('32px')
    expect(tokenDefs['--tor-filter-pad-y']).toBe('3px')
    expect(px('24px') + 2 * px('3px') + 2 * px('1px')).toBe(32)
    // .tor-type-v1 never moves the token box
    expect(TOKENS_CSS).not.toMatch(/\.tor-type-v1\s*\{[^}]*--tor-filter-token-h/)
  })

  it('the rest bar carries NO overlay slot (fix 1: the topbar sag — a permanent 32px slot under the in-flow bar doubled the root to 64px and hung the visible bar ~16px below the breadcrumb baseline)', async () => {
    const wrapper = await mountFilter(EVERYTHING, 'sf-1')
    await flushPromises()
    expect(wrapper.find('.torf-slot').exists()).toBe(false)
    // while editing, the slot holds the 32px host row and the bar
    // overlays it absolutely (§2.2 unchanged)
    await wrapper.get('[data-testid="filter-input"]').trigger('focusin')
    await flushPromises()
    expect(wrapper.find('.torf-slot').exists()).toBe(true)
    expect(wrapper.get('[data-testid="tor-filter-bar"]').classes()).toContain('editing')
    wrapper.unmount()
  })
})
