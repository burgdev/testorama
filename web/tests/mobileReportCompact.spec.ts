/**
 * fix-mobile-report — THE COMPACT LAWS of the mobile pass (the owner's
 * nine asks, 2026-11-20): the tier is the repo's ONE compact literal
 * ((max-width: 640px), lib/viewport); these specs pin the delivered
 * rules where jsdom cannot lay out (the source-scan law — the
 * treeStylesRevival precedent) and the real DOM where it can (the
 * letter glyphs, the DetailSheet chrome class).
 *
 *   ask 1  headers collapse on scroll; the 2nd header row (theme+user)
 *          moves into the More sheet; the navbar leaves the test
 *          detail at compact
 *   ask 3  quick filters touch-scroll; icon-only collapse
 *   ask 5  T/P/B/F/S letters; dense rows; end-truncated names
 *   ask 7  History 3-line rows; the detail padding diet
 *   ask 8  the tree: tighter indent (desktop too), the guide below the
 *          arrow, no-arrow rows keep the status icon at the arrow's x,
 *          the fullscreen z fix
 *   ask 9  the defect view: the same treatment
 */
import { describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref } from 'vue'
import TorStatusLetter from '@/components/ui/TorStatusLetter.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import { useScrollFold } from '@/composables/useScrollFold'

// E1's behavioral tier: the sidebar fetches groupings/settings/tree
// through BOTH api and swrApi — the mock needs buildUrl (reportCache
// resolves its cache keys through it) or every tree load dies quietly
const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  buildUrl: (p: string) => new URL(`http://test${p}`),
}))

const read = (rel: string) => readFileSync(join(import.meta.dirname, '..', 'src', rel), 'utf8')
const styleOf = (src: string) => src.slice(src.indexOf('<style'), src.lastIndexOf('</style>'))

/** THE RULE READER (openspec fix-rl-quick-snap-spec; the law: test-strategy
 *  "The tiers and what each may depend on" — a web unit pin that reads a
 *  style block binds what it asserts to THE RULE THAT HOLDS IT: the
 *  selector, the media prelude when the rule stands under one, and the
 *  declaration in that rule's body). The style tags styleOf keeps and every
 *  comment go first (a comment may hold a brace, or a declaration's words);
 *  a balanced-brace walk then reads each rule as its selector WITH the
 *  prelude it stands under (`@media (pointer: coarse) .rl-quick`) — the
 *  walk defectsLook.spec.ts keeps as its `rules`, local here as every unit
 *  spec's reader is. NEVER a window of characters measured from another
 *  rule: that pins the length of whatever stands between the two, a comment
 *  included. The ask-9 cell below read 900 characters from the strip's
 *  base rule and never the media: green even with the snap moved into
 *  the base rule, at every tier; green through the wheel trap (the snap
 *  238 on, under the coarse-or-compact pair); 12 characters of slack at
 *  fix-grouping-control-and-defect-head's parent (the declaration ended
 *  at 888 of 900); red on that change's landing (4b03b24d), which moved
 *  the snap under the touch tier and grew the comment before its rule
 *  — the product stood; the pin was the stale one */
function cssRules(css: string): { selector: string; body: string }[] {
  const out: { selector: string; body: string }[] = []
  const text = css
    .replace(/<\/?style\b[^>]*>/g, '')
    .replace(/\/\*[\s\S]*?\*\//g, '')
  const walk = (t: string, prelude: string): void => {
    let i = 0
    while (i < t.length) {
      const open = t.indexOf('{', i)
      if (open === -1) break
      const selector = t.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < t.length && depth > 0) {
        if (t[j] === '{') depth++
        else if (t[j] === '}') depth--
        j++
      }
      const body = t.slice(open + 1, j - 1)
      // an at-rule's block (@media, @container, @supports) holds rules:
      // they stand under its prelude
      if (selector.startsWith('@')) walk(body, `${prelude}${selector} `)
      else out.push({ selector: `${prelude}${selector}`, body })
      i = j
    }
  }
  walk(text, '')
  return out
}

/** THE RULE PIN (fix-test-mechanics-batch item 1, the sweep): the one
 *  rule whose selector names `sel` (an exact comma member) under
 *  `media` ('' = the base rules). The pin reads the rule's BODY —
 *  the law's own shape (test-strategy: bind what it asserts to the
 *  rule that holds it: the selector, the media prelude when the rule
 *  stands under one, and the declaration in that rule's body) —
 *  NEVER a window of characters measured from another rule: that
 *  pins the length of whatever stands between its anchor and its
 *  content, and a comment alone flips it. */
/** the rules of `css` whose own selector has `sel` as a comma member
 *  — the walk folds the prelude into the selector string
 *  (`@media … .trow`); it is cut before the match. `media` ('' = the
 *  base rules, '*' = any prelude) filters by the prelude the rule
 *  stands under. */
const rulesNaming = (css: string, sel: string, media = ''): { selector: string; body: string }[] => {
  const norm = (s: string): string => s.replace(/\s+/g, ' ')
  /** the selector minus its folded at-rule prelude (an own selector
   *  never starts with '@'; the prelude is at-rule text up to the
   *  space before the selector's first simple selector) */
  const ownOf = (whole: string): string =>
    whole.replace(/^@[a-z-]+[^{}]*?(?= [.#:[\]a-zA-Z*])/, '').trimStart()
  return cssRules(css).filter((r) => {
    const whole = norm(r.selector)
    if (media === '*') return ownOf(whole).split(',').some((m) => m.trim() === sel)
    if (media === '') {
      if (whole.startsWith('@')) return false
      return whole.split(',').some((m) => m.trim() === sel)
    }
    const pre = `${norm(media)} `
    return whole.startsWith(pre) && whole.slice(pre.length).split(',').some((m) => m.trim() === sel)
  })
}

/** THE RULE PIN: the ONE rule of that selector under that prelude —
 *  the pin names its rule and its media verbatim */
const ruleOf = (css: string, sel: string, media = ''): { selector: string; body: string } => {
  const hit = rulesNaming(css, sel, media)
  expect(hit.map((r) => r.selector), `${sel} under ${media || 'the base rules'}`).toHaveLength(1)
  return hit[0]!
}

const TREE = read('components/report/TreeNodeRow.vue')
const STEPS = read('components/report/StepRows.vue')
const TOKENS = read('styles/tokens.css')
const ATT = read('components/report/AttachmentChip.vue')
const REPORT = read('views/TestRunReportView.vue')
const SCROLLFOLD = read('composables/useScrollFold.ts')
// the unified status badge (fix-report-overview §2a): the chip
// capsule's law lives here now
const COUNT = read('components/ui/TorStatusCount.vue')
const SHELL = read('App.vue')
const LANE = read('components/defects/RegistryLane.vue')
const REGROW = read('components/defects/RegistryRow.vue')
const TORROW = read('components/ui/TorListRow.vue')
const CHROME = read('styles/detail-chrome.css').toString()
const DETAIL = read('components/report/ComposedResultDetail.vue')
const BOTTOMBAR = read('components/nav/BottomBar.vue')
const SIDEBAR = read('components/report/ResultsTreeSidebar.vue')

/** THE AUDIT PIN (add-frontend-audit task 4 — the standing suite's
 *  unit tier): the fold composable's 32/8 hysteresis + range guard,
 *  LANDED by fix-mobile-parity-2, pinned here BEHAVIORALLY — the
 *  source-scan pins above prove the law's words; these drive a real
 *  element through the scroll positions and prove the law's MOTION
 *  (the sweep's fold cells regression-matter exactly this). */
function foldSurface(clientHeight: number, scrollHeight: number) {
  const el = document.createElement('div')
  document.body.appendChild(el)
  Object.defineProperty(el, 'clientHeight', { configurable: true, value: clientHeight })
  Object.defineProperty(el, 'scrollHeight', { configurable: true, value: scrollHeight })
  const holder = ref<HTMLElement | null>(el)
  const fold = useScrollFold(holder)
  const drive = (scrollTop: number) => {
    el.scrollTop = scrollTop
    fold.onScroll()
    return fold.folded.value
  }
  return { el, drive }
}

describe('useScrollFold — the 32/8 hysteresis and the range guard, driven (add-frontend-audit T4)', () => {
  it('folds past 32, HOLDS through the dead band, unfolds only back under 8', () => {
    // range 300 (600-300) far exceeds freesPx(96)+foldAt(32): foldable
    const { el, drive } = foldSurface(300, 600)
    expect(drive(20), 'below the fold line: not folded').toBe(false)
    expect(drive(33), 'past 32: folded').toBe(true)
    expect(drive(12), 'inside the 24px dead band: STAYS folded (no flip)').toBe(true)
    expect(drive(9), 'just above the unfold line: stays folded').toBe(true)
    expect(drive(8), 'the unfold line is strict (scrollTop > 8): at exactly 8 it unfolds').toBe(false)
    expect(drive(7), 'back under 8: unfolds').toBe(false)
    el.remove()
  })

  it('the RANGE GUARD: a scroll range the fold could exhaust never folds (the short-list law)', () => {
    // range 100 ≤ 96+32 — folding would clamp scrollTop back under the
    // fold line and flip-flop (the measured repro); a short list stays put
    const { el, drive } = foldSurface(300, 400)
    expect(drive(33), 'past the fold line but the range is too short: NOT folded').toBe(false)
    expect(drive(99), 'even at the very bottom: not folded').toBe(false)
    el.remove()
  })

  it('a list that SHRINKS under the guard while folded unfolds immediately (the filter repro)', () => {
    // long list folds; the content then shrinks (a filter applied) so
    // the range collapses under the threshold — the guard must unfold
    // the head on the very next scroll event, not wait for the line
    const el = document.createElement('div')
    document.body.appendChild(el)
    let sh = 600
    Object.defineProperty(el, 'clientHeight', { configurable: true, value: 300 })
    Object.defineProperty(el, 'scrollHeight', { configurable: true, get: () => sh })
    const { folded, onScroll } = useScrollFold(ref(el))
    el.scrollTop = 33
    onScroll()
    expect(folded.value).toBe(true)
    // the folded pane is already one head-height (96) taller: a live
    // range of 100 is an UNFOLDED range of 196 — still foldable, and it
    // must STAY folded (task 8: the old live-range guard un-folded it
    // and the next scroll folded it again — the two-state jump)
    sh = 400
    el.scrollTop = Math.min(el.scrollTop, 100)
    onScroll()
    expect(folded.value, 'a still-long list stays folded (no ghost un-fold)').toBe(true)
    // the filter really shrinks the list: unfolded range 30 + 96 ≤ 128
    sh = 330
    el.scrollTop = Math.min(el.scrollTop, 30)
    onScroll()
    expect(folded.value, 'the guard un-folds a now-short surface').toBe(false)
    el.remove()
  })
})

describe('ask 5: the status letters (T/P/B/F/S) are the compact glyph', () => {
  const MAP: Record<string, string> = { total: 'T', passed: 'P', broken: 'B', failed: 'F', skipped: 'S' }
  for (const [status, letter] of Object.entries(MAP)) {
    it(`renders ${letter} for ${status} with the word as the accessible name`, () => {
      const w = mount(TorStatusLetter, { props: { status } })
      expect(w.text()).toBe(letter)
      expect(w.attributes('aria-label')).toBe(status)
      expect(w.attributes('role')).toBe('img')
    })
  }

  it('never renders below the 12px floor and swaps itself in at the tier line', () => {
    const css = styleOf(read('components/ui/TorStatusLetter.vue'))
    expect(css).toContain('font-size: var(--tor-text-2xs)')
    expect(css).toContain('display: none')
    expect(css).toContain('@media (max-width: 640px)')
    expect(css.match(/@media \(max-width: 640px\)/g)).toHaveLength(1)
  })

  it('the report status row hosts the unified TorStatusCount chips (icons not letters)', () => {
    // THE ICON LAW (the owner, 2026-11-22) → THE UNIFIED BADGE
    // (fix-report-overview §2a/§5.3): every .rp-sbtn hosts a
    // TorStatusCount chip — the icon ALWAYS rides the capsule
    // (TorCounterBar's fixed icon box), the name ladder is MEASURED, and
    // Total carries Σ. The word/badge markup and the ≤640 tier swap
    // are retired (no letters anywhere, no >T< total glyph)
    expect(REPORT).toContain('<TorStatusCount')
    expect(REPORT).toContain('ref="statusGroup"')
    expect(REPORT).toContain('overflow="scroll"')
    expect(REPORT).not.toContain('rp-sbtn-word')
    expect(REPORT).not.toContain('rp-sbtn-icon')
    expect(REPORT).not.toContain('rp-sbtn-letter')
    expect(REPORT).not.toContain('>T</span>')
    // the chip's own anatomy: the icon box + the capsule (the law
    // lives in TorStatusCount now, verbatim TorCounterBar's)
    expect(COUNT).toContain('--tree-item-icon-fg: currentColor')
    expect(COUNT).toContain('width: 14px')
    // detail-chrome's word/icon SWAP block is gone — the compact tier
    // only diets the padding and keeps the touch chip height
    expect(CHROME).not.toContain('.rp-sbtn .rp-sbtn-icon')
    expect(CHROME).not.toContain('.rp-sbtn:not(.rp-sbtn-total) .rp-sbtn-word')
  })
})

describe('ask 5: the tree rows densify and end-truncate at the tier', () => {
  it('ONE leading column: no reserved arrow spacer — the leaf icon sits at the arrow x', () => {
    expect(TREE).not.toContain('chev-spacer')
    // task 7: the status ICON is the glyph at every tier — no letter swap
    expect(TREE).not.toContain('TorStatusLetter')
  })

  it('the indent ladder reads --tor-tree-indent (24 default, 14 at compact)', () => {
    expect(TREE).toContain('calc(${props.depth} * var(--tor-tree-indent, 24px) + 8px)')
    // fix-case-view-parity's gate round: the ladder lives in the TOKEN
    // REGISTRY (the token-lint law — only tokens.css/brand.css may
    // define --tor-*); the report reads the registry's var
    expect(TOKENS).toContain('--tor-tree-indent: 24px')
    expect(TOKENS).toContain('--tor-tree-indent: 14px')
    expect(TOKENS).toContain('@media (max-width: 640px)')
  })

  it('the compact block: 30px rows, the icon island STAYS (no letters), names clip the FRONT', () => {
    const css = styleOf(TREE)
    // the sweep: each pin names its rule under the tier's media (the
    // old zone window matched the declaration in ANY rule after the
    // media anchor)
    expect(ruleOf(css, '.trow', '@media (max-width: 640px)').body).toContain('min-height: 30px')
    // the letter-swap comment is gone from the whole style block
    expect(css).not.toContain('the letter is the glyph on this tier')
    expect(ruleOf(css, '.trow-sub', '@media (max-width: 640px)').body).toContain('direction: rtl')
    expect(ruleOf(css, '.end-bidi', '@media (max-width: 640px)').body).toContain('unicode-bidi: plaintext')
  })

  it('the name text rides the .end-bidi child (the rtl trick needs a plaintext child)', () => {
    expect(TREE).toContain('<span class="end-bidi">')
  })
})

describe('ask 8: the steps tree — indent, the guide below the arrow, alignment', () => {
  it('indent decreased (20px, 16 at compact) and the guide sits at the arrow x', () => {
    const css = styleOf(STEPS)
    // the guide x rides the REGISTRY token (the lint law; hoisted by
    // fix-case-view-parity's gate round)
    expect(TOKENS).toContain('--tor-step-guide-x: 18px')
    expect(css).toContain('left: var(--tor-step-guide-x)')
    expect(css).toContain('padding-left: 20px')
    // the sweep: the tier's indent is the step rule under the media
    expect(ruleOf(css, '.step-content', '@media (max-width: 640px)').body).toContain('padding-left: 16px')
  })

  it('leaf steps carry no empty caret slot (padding 8px, the branch start)', () => {
    const css = styleOf(STEPS)
    expect(css).not.toContain('padding-left: 26px')
    expect(css).toContain('padding-left: 8px')
  })
})

describe('ask 8: the screenshot fullscreen opens above the sheet (the z fix)', () => {
  it('the modal clears Naive drawer stack (z 2000+)', () => {
    // S6: the att modal is a TorFullscreen ARTIFACT — the stacking is
    // the LAYER ENGINE's own law, no longer a private z literal: the
    // engine's containers step z by depth (1000 + depth*10), each
    // layer clearing everything beneath it by construction
    const LAYERS = read('components/ui/layers.ts')
    expect(LAYERS).toContain('1000 + depth * 10')
    expect(ATT).toContain('<TorFullscreen')
    expect(ATT).toContain('url-key="fs"')
    // the old private literal is gone (the naive z 2000 race died
    // with the hand-rolled modal)
    const css = styleOf(ATT)
    expect(css).not.toContain('z-index: 3000')
  })

  it('the attachment controls keep 44px touch targets under a coarse pointer (the floor\'s media since fix-narrow-tier-overflow)', () => {
    const css = styleOf(ATT)
    // the sweep: the 44px floor is the actions' button rule under the
    // POINTER's media (the old zone window matched any rule after the
    // anchor — the row's height rules carry min-height too).
    // fix-narrow-tier-overflow, item 3: the floor stood under the tier's
    // width line and never fired at 820 touch (the sheet) nor at 1024 touch
    // (the plane); it stands on (pointer: coarse) now — the same two
    // declarations, the media the pointer answers
    const buttons = ruleOf(css, '.att-actions :deep(button)', '@media (pointer: coarse)')
    expect(buttons.body).toContain('min-width: 44px')
    expect(buttons.body).toContain('min-height: 44px')
  })
})

describe('ask 1/3: the header folds and the filter strips touch-scroll', () => {
  it('the tests pane scroll drives the rp-scrolled fold (JS law)', () => {
    // fix-mobile-parity-2: the fold's JS law lives in ONE composable
    // now (useScrollFold — extracted verbatim); the view adopts it and
    // keeps the template bindings
    expect(REPORT).toContain('useScrollFold(testsPaneEl, {')
    expect(REPORT).toContain("@scroll.passive=\"onTestsPaneScroll\"")
    expect(REPORT).toContain("'rp-scrolled': rpScrolled")
    const css = styleOf(REPORT)
    expect(css).toContain('.rp-scrolled .rp-titleblock')
    // motion-safe (S6 §6.2): the fold's HEIGHT SNAPS (layout never
    // animates — L11); the transition rides opacity, and reduced
    // motion kills it (the block below)
    expect(css).toMatch(/\.rp-titleblock \{[^}]*transition: opacity/s)
    expect(css).toContain('max-height: 0')
  })

  it('FIX ROUND: the fold has a range guard + hysteresis (no short-list flip)', () => {
    // the law moved to useScrollFold VERBATIM (fix-mobile-parity-2) —
    // the composable is the one home; the defects lane wears it too
    expect(SCROLLFOLD).toContain('foldAt = opts.foldAt ?? 32')
    expect(SCROLLFOLD).toContain('unfoldAt = opts.unfoldAt ?? 8')
    expect(SCROLLFOLD).toContain('freesPx = opts.freesPx ?? 96')
    // the range guard: a short/filtered list (range below what the
    // fold frees + margin) never folds — the flip loop died here
    // judged on the UNFOLDED geometry (task 8: a folded pane is one
    // head-height taller — the live range alone un-folded lists near the line)
    expect(SCROLLFOLD).toContain('node.scrollHeight - node.clientHeight + (folded.value ? freed : 0)')
    expect(SCROLLFOLD).toContain('range <= freed + foldAt')
    // hysteresis: the fold and unfold thresholds differ
    expect(SCROLLFOLD).toContain('node.scrollTop > (folded.value ? unfoldAt : foldAt)')
    // the defects lane adopts the SAME composable (the owner's ask 4:
    // "same as tests") — its whole head block folds
    expect(LANE).toContain('useScrollFold(laneScrollEl)')
    const laneCss = styleOf(LANE)
    expect(laneCss).toContain('.lane-scrolled .rl-head')
  })

  it('THE FADE LAW: the strips scroll + fade ONLY under touch/coarse or the tier', () => {
    const css = styleOf(REPORT)
    // fix-report-overview item 3 (the owner: "Transisiton is only
    // needed when I can scroll it (only on mobile or with touch)"):
    // fine-pointer desktop WRAPS — every chip reachable, no
    // hidden-scrollbar trap, no decorative transparency; the scroll
    // strip + the edge fades live under (pointer: coarse) or the
    // ≤640 compact tier
    const coarse = '@media (pointer: coarse), (max-width: 640px)'
    // the sweep (fix-test-mechanics-batch item 1): every pin below
    // names its rule and its prelude. The old pins read windows of
    // characters measured from another rule (700/800/1000/200 from
    // the strip anchor, the wrap zone between two rules' anchors):
    // green at 839, red at 1377 with the law unmoved — a comment
    // alone flipped them, and a snap past the window's end greened
    expect(ruleOf(css, '.rp-quick-scroll').body).toContain('flex-wrap: wrap')
    const strip = ruleOf(css, '.rp-quick-scroll', coarse)
    expect(strip.body).toContain('overflow-x: auto')
    // NO scroll-snap (task 1): a snap container that flips to overflowing
    // during load lands on the strip's END (the first chip cut off)
    // — no rule naming the scroller carries a snap at ANY tier
    for (const r of cssRules(css).filter((x) => x.selector.includes('.rp-quick-scroll')))
      expect(r.body, `${r.selector} carries the snap`).not.toContain('scroll-snap-type')
    expect(strip.body).toContain('-webkit-overflow-scrolling: touch')
    // the wrapper stays overflow-free so the Transition menu escapes
    // — no rule naming the wrapper (its comma group included, any
    // tier) declares overflow (the old window read the standalone
    // base rule between two anchors only)
    for (const r of rulesNaming(css, '.rp-quick', '*'))
      expect(r.body, `${r.selector} clips the popover`).not.toContain('overflow')
    // the EDGE LAW: 'start' fades the edge that HOLDS MORE (the
    // right) — the old pair dissolved the first chip ("Failures is
    // cut of")
    expect(ruleOf(css, ".rp-quick-scroll[data-scroll='start']", coarse).body).toContain(
      'linear-gradient(to left, transparent 0, #fff 24px)',
    )
    expect(ruleOf(css, ".rp-statusrow[data-scroll='start']", coarse).body).toContain(
      'linear-gradient(to left, transparent 0, #fff 20px)',
    )
    expect(REPORT).toContain(':data-scroll="quickFade"')
    expect(REPORT).toContain(':data-scroll="statusFade"')
  })

  it('FIX ROUND: the popovers never live inside a scroll container', () => {
    // the Transition menu stays .rp-quick's direct child, a SIBLING of
    // .rp-quick-scroll — an absolute popover inside an overflow-x:auto
    // row is clipped at every width (the sonnet review's 1280 repro).
    // S6: the menus ride TorPopover — the panel TELEPORTS into its own
    // layer container on <body>, so a scroll parent can never clip it
    // by construction; the pins read the S6 structure (the trigger in
    // place, no hand-rolled .rp-pop markup anywhere)
    const quickOpen = REPORT.indexOf('class="rp-quick"')
    const scrollOpen = REPORT.indexOf('class="rp-quick-scroll"', quickOpen)
    const chipsZone = REPORT.slice(scrollOpen, REPORT.indexOf('class="rp-trans"'))
    expect(chipsZone).not.toContain('TorPopover')
    expect(chipsZone).not.toContain('rp-sortwrap')
    // the hand-rolled positioning form is gone (rp-pop-in is panel
    // CONTENT inside TorPopover, a different thing — the pin is the
    // dead rp-pop/rp-pop-right positioning engine)
    expect(REPORT).not.toContain('rp-pop rp-pop-right')
    const quickZone = REPORT.slice(quickOpen, REPORT.indexOf('ref="statusGroup"'))
    expect(quickZone).toContain('<TorPopover')
    // THE ORDER MENU MOVED (fix-report-overview item 4, the owner:
    // "move the order menu down to the hierarchy selection, and just
    // with a order icon"): the icon-only sort trigger rides the
    // sidebar's head-tools slot — .rp-quick keeps its slack for the
    // filter chips (the Failures cut-off)
    expect(quickZone).not.toContain('rp-sort-pop')
    expect(REPORT).toContain('#head-tools')
    expect(REPORT).toContain('class="rp-sortbtn rp-sortbtn-ico tor-hit"')
    // the flat list's fallback mount (the sidebar hides under
    // search/transition/defect filters — sorting keeps its handle)
    expect(REPORT).toContain('class="rp-flat-head"')
    expect(REPORT).toContain('<TorPopover')
  })

  it('the chips KEEP their labels (task 1 — supersedes the icon-only collapse: a tooltip is no name on a touch screen)', () => {
    expect(REPORT).toContain('rp-qbtn rp-qbtn-low')
    const css = styleOf(REPORT)
    expect(css).not.toMatch(/\.rp-qbtn(\.rp-qbtn-low)? \.rp-qbtn-text\s*{\s*display:\s*none/)
    expect(css).toContain('@container (width < 340px)')
  })
})

describe('ask 1: the shell — the 2nd header row and the detail chrome', () => {
  it('the identity/theme cluster leaves the compact topbar for the More sheet', () => {
    expect(SHELL).toContain('topbar-right')
    // the compact block (the tier literal) hides the cluster's topbar
    // copy — the sweep: the pin names the cluster's rule under the
    // tier's media (the old 80-character window from the cluster's
    // anchor)
    expect(ruleOf(styleOf(SHELL), '.topbar-right', '@media (max-width: 640px)').body).toContain('display: none')
    expect(SHELL).toContain('IdentityCluster')
    expect(BOTTOMBAR).toContain('sheet-extra')
  })

  it('the shell chrome steps aside while a detail sheet is open (html.tor-detail-open)', () => {
    expect(SHELL).toContain('html.tor-detail-open')
    expect(SHELL).toContain('.shell-bottombar')
  })
})

describe('ask 7: the history rows go three-line at the tier; the padding diet', () => {
  it('the compact history row: wrap, the title truncates, meta+dims own lines', () => {
    const css = styleOf(DETAIL)
    // the sweep: the pins name their rules under the tier's media (the
    // old zone window matched the declaration in ANY rule after the
    // media anchor)
    expect(ruleOf(css, '.rows .row', '@media (max-width: 640px)').body).toContain('flex-wrap: wrap')
    const main = ruleOf(css, '.row-main', '@media (max-width: 640px)')
    expect(main.body).toContain('white-space: nowrap')
    expect(main.body).toContain('overflow-wrap: normal')
    expect(ruleOf(css, '.row-meta', '@media (max-width: 640px)').body).toContain('flex-basis: 100%')
  })

  it('the detail padding diet: 24px sides halve at the tier', () => {
    expect(CHROME).toContain('padding: 8px 12px 16px')
    expect(CHROME).toContain('margin: 0 -12px')
    expect(CHROME).toContain('.tabs {')
  })
})

describe('ask 9: the defect view gets the same treatment', () => {
  it('the lane quick row + chip row touch-scroll with fades; the count folds on scroll', () => {
    const css = styleOf(LANE)
    // by a parse of the rules (cssRules above), never a window: the old
    // 900-character window went red on 4b03b24d's COMMENT, the rules unmoved
    const rs = cssRules(css)
    for (const row of ['.rl-quick', '.chiprow']) {
      // the strip: a sideways scroller by its ONE base rule, which
      // carries no snap at any width
      const base = rs.filter((r) => r.selector === row)
      expect(base, `${row}: one base rule`).toHaveLength(1)
      expect(base[0]!.body).toContain('overflow-x: auto')
      expect(base[0]!.body, `${row}: the base rule carries no snap`).not.toContain('scroll-snap')
      // THE SNAP IS THE TOUCH TIER'S ALONE (openspec web-ui-defects, "The
      // registry's filter bar is three one-line rows"; ruled by
      // fix-grouping-control-and-defect-head's D2, landed 4b03b24d):
      // exactly one rule, under the coarse pointer's media and no other
      // (the compact tier is not a touch tier: at 640 or less on a fine
      // pointer the strip scrolls free, a wheel step its own pixels), and
      // its items align to their start there alone. NOT the report's own
      // quick strip (ask 3 above, THE FADE LAW cell): that one carries no
      // snap at any tier, its own ruling (fix-mobile-report, task 1)
      const snap = rs.filter((r) => /scroll-snap-type/.test(r.body) && r.selector.endsWith(row))
      expect(snap.map((r) => r.selector).join(' | '), `${row}: the snap's rule and media`)
        .toBe(`@media (pointer: coarse) ${row}`)
      expect(snap[0]!.body).toContain('scroll-snap-type: x proximity')
      const align = rs.filter((r) => /scroll-snap-align/.test(r.body) && r.selector.endsWith(`${row} > *`))
      expect(align.map((r) => r.selector).join(' | '), `${row}: its items' align and media`)
        .toBe(`@media (pointer: coarse) ${row} > *`)
    }
    expect(LANE).toContain(':data-scroll="rlQuickFade"')
    expect(LANE).toContain(':data-scroll="chipRowFade"')
    // fix-mobile-parity-2: the WHOLE head block folds now (the owner's
    // report 4: "same as tests") — the old count-only rule's selector
    // never matched (the count lives outside the scroller)
    expect(css).toContain('.lane-scrolled .rl-head')
  })

  it('the registry row diets and end-truncates at the tier', () => {
    const css = styleOf(REGROW)
    // the registry row's tall form is TorListRow's (the owner's ruling, the
    // "never a min-height in the host file" law, L30's CSS arm): the compact
    // 44px floor rides the SHARED row since Lane B (4e4773fa), not the host
    // — the sweep: the floor is the shared row's tall-form rule under the
    // tier's media, and NO rule in the host file carries a min-height (the
    // old zone window read only the rules after the media anchor)
    expect(
      ruleOf(styleOf(TORROW), '.tor-list-row.tor-list-row-tall', '@media (max-width: 640px)').body,
    ).toContain('min-height: 44px')
    for (const r of cssRules(css))
      expect(r.body, `${r.selector} carries the host min-height`).not.toContain('min-height')
    // the row's name front-clips at the tier: its rule under the 640
    // media reads direction rtl (the host carries two .dname rules
    // there — the clamp and the clip; the pin names the clip's)
    const dnames = rulesNaming(css, '.dname', '@media (max-width: 640px)')
    expect(
      dnames.some((r) => r.body.includes('direction: rtl')),
      `the compact .dname rules: ${dnames.map((r) => r.selector).join(' | ')}`,
    ).toBe(true)
    expect(REGROW).toContain('<span class="end-bidi">')
  })
})

describe('ask 1: the detail sheet toggles the chrome class (live DOM)', () => {
  it('open adds html.tor-detail-open; close and unmount remove it', async () => {
    const documentElement = document.documentElement
    const w = mount(TorSheet, {
      props: { open: false, title: 't' },
      global: { stubs: { teleport: true } },
    })
    expect(documentElement.classList.contains('tor-detail-open')).toBe(false)
    // setProps' Partial<> typing cannot see SFC prop names (the
    // analyzer's known gap — the caseCollab precedent); the runtime
    // contract is the component's own defineProps
    await w.setProps({ open: true } as never)
    expect(documentElement.classList.contains('tor-detail-open')).toBe(true)
    await w.setProps({ open: false } as never)
    expect(documentElement.classList.contains('tor-detail-open')).toBe(false)
    await w.setProps({ open: true } as never)
    w.unmount()
    expect(documentElement.classList.contains('tor-detail-open')).toBe(false)
  })
})

// ── E1 (fix-ux-escalations): Group + Sort fold into the ⋯ menu at ≤640 ──
// The designer's proposal, owner-greenlit: at compact the grouping row
// and its sort twin fold out of the tree's head (the toolbar stopped
// filling half a 390 screen before the tree); the ⋯ menu carries them
// as named drills with their current values shown. Above 640 NOTHING
// changes — the desktop toolbar keeps every row in place.

describe('E1 (fix-ux-escalations): the grouping row folds out of the compact toolbar', () => {
  it('the report asks the sidebar for the fold; the fold is prop+tier gated, never a blanket CSS death', () => {
    // the prop rides the report's sidebar usage
    expect(REPORT).toContain(':fold-head-compact="true"')
    // the head folds ONLY behind the host's ask AND the tier — embeds
    // (the compare view's sidebar) and featureless jsdom keep the head
    expect(SIDEBAR).toContain('v-if="!hideGroupBy && !headFolded"')
    expect(SIDEBAR).toContain('!!props.foldHeadCompact && compactTier.value')
    // the flat list's sort row folds the SAME way — inside the tier's
    // own media block (the 640 literal, viewport.ts's law), never a
    // global rule — the sweep: the pin names the rule and its media
    expect(ruleOf(styleOf(REPORT), '.rp-flat-head', '@media (max-width: 640px)').body).toContain('display: none')
    // the wide tier keeps every handle: the head-tools mount, the
    // flat-head renders, the icon-only sort trigger lives in both
    expect(REPORT).toContain('#head-tools')
    expect(REPORT).toContain('class="rp-flat-head"')
    expect(REPORT).toContain('class="rp-sortbtn rp-sortbtn-ico tor-hit"')
  })

  it('Group and Sort are labeled dropdowns next to the filter, never ⋯ drills (fix-mobile-report-regressions task 3)', () => {
    expect(REPORT).toContain('data-testid="report-arrange"')
    expect(REPORT).toContain('data-testid="report-group"')
    expect(REPORT).toContain('data-testid="report-order-compact"')
    expect(REPORT).toContain('rp-arrange-name')
    expect(REPORT).toContain('rp-arrange-val')
    // the retired E1 state machine stays dead
    expect(REPORT).not.toContain('data-testid="menu-group"')
    expect(REPORT).not.toContain('menuPage')
    // the sidebar stays the one owner of grouping state: the dropdown
    // drives its exposed seam, never a lifted copy
    expect(REPORT).toContain('treeRef.value?.pickGroup(v)')
  })

  it('BEHAVIORAL: the head folds at the tier when the host asks, stays wide without the ask', async () => {
    // the tier truth is matchMedia (viewport.ts): stub the compact
    // query ON before mount, OFF in the second mount — the same
    // makeMql shape the compact suites use
    const stubTier = (compact: boolean) => {
      const mql = { matches: compact, addEventListener: vi.fn(), removeEventListener: vi.fn() }
      vi.stubGlobal('matchMedia', vi.fn((q: string) => ({
        matches: q.includes('max-width: 640px)') ? compact : !compact,
        addEventListener: mql.addEventListener,
        removeEventListener: mql.removeEventListener,
      })))
    }
    const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
    // the tree answers: root '' → the group; the expanded group 'g' →
    // a LEAF (a group feeding itself would recurse forever — the
    // groupingSettings stubApi law)
    const groupNode = { type: 'group' as const, key: 'g', name: 'Web', path: 'g', counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true }
    const leafNode = { type: 'result' as const, key: 'leaf', name: 'a test', path: 'g', counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: { id: 'leaf', caseId: 'c', stableKey: 'sk', status: 'passed', duration: 1, startMs: 1, stopMs: 2, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 1, name: 'a test' } }
    apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
      const u = String(url)
      if (u.includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }] })
      if (u.includes('/report/settings')) return Promise.resolve({ data: {} })
      if (u.includes('/me/prefs')) return Promise.resolve({ data: [] })
      if (u.includes('/results/tree')) {
        const node = String(opts?.params?.node ?? '')
        return Promise.resolve({ data: { groupBy: 'suite', levels: ['suite'], node, nodeName: node, children: [node ? leafNode : groupNode], truncated: false, totalChildren: 1, results: 1 } })
      }
      return Promise.resolve({ data: {} })
    })

    setActivePinia(createPinia())
    // settle the prefs plane (the sidebar's groupings fetch parks on
    // prefs.whenSettled() while auth is 'loading' — anonymous is the
    // honest jsdom posture, the dashboardTabs precedent)
    ;(await import('@/stores/auth')).useAuthStore().$patch({ status: 'anonymous' })
    stubTier(true)
    let w = mount(ResultsTreeSidebar, { props: { project: 'demo', testrunId: 'r1', foldHeadCompact: true }, attachTo: document.body })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.find('.tree-head').exists()).toBe(false)
    // the tree itself still renders below the fold (the head is the only thing that left)
    expect(w.find('[data-testid="results-tree"]').exists()).toBe(true)
    w.unmount()

    // WITHOUT the ask the head stays at every tier (the embed law)
    w = mount(ResultsTreeSidebar, { props: { project: 'demo', testrunId: 'r1', foldHeadCompact: false }, attachTo: document.body })
    await flushPromises()
    expect(w.find('.tree-head').exists()).toBe(true)
    w.unmount()
    vi.unstubAllGlobals()

    // and at the wide tier the host's ask changes nothing
    stubTier(false)
    setActivePinia(createPinia())
    w = mount(ResultsTreeSidebar, { props: { project: 'demo', testrunId: 'r1', foldHeadCompact: true }, attachTo: document.body })
    await flushPromises()
    expect(w.find('.tree-head').exists()).toBe(true)
    expect(w.find('[data-testid="tree-group-by"]').exists()).toBe(true)
    w.unmount()
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  it('BEHAVIORAL: the exposed grouping seam answers the menu (options, label, pick)', async () => {
    const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
    apiMock.mockImplementation((url: string | URL) => {
      const u = String(url)
      if (u.includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }, { key: 'story', label: 'Stories' }] })
      if (u.includes('/report/settings')) return Promise.resolve({ data: {} })
      if (u.includes('/me/prefs')) return Promise.resolve({ data: [] })
      if (u.includes('/results/tree'))
        return Promise.resolve({ data: { groupBy: 'suite', levels: ['suite'], node: '', nodeName: '', children: [], truncated: false, totalChildren: 0, results: 0 } })
      return Promise.resolve({ data: {} })
    })
    setActivePinia(createPinia())
    ;(await import('@/stores/auth')).useAuthStore().$patch({ status: 'anonymous' })
    const w = mount(ResultsTreeSidebar, { props: { project: 'demo', testrunId: 'r1', offerFlat: true }, attachTo: document.body })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const seam = w.vm as unknown as {
      groupingOptions: { value: string; label: string }[]
      groupingLabel: string
      groupingActive: string
      pickGroup: (v: string) => void
    }
    // Flat is pinned first (offerFlat), then the fetched groupings
    expect(seam.groupingOptions.map((g) => g.value)).toEqual(['flat', 'suite', 'story'])
    expect(seam.groupingLabel).toBe('Suites')
    expect(seam.groupingActive).toBe('suite')
    seam.pickGroup('story')
    await flushPromises()
    expect((w.vm as unknown as { groupingActive: string }).groupingActive).toBe('story')
    expect(w.emitted('group-by')?.at(-1)).toEqual(['story'])
    w.unmount()
    document.body.innerHTML = ''
  })
})
