/**
 * fix-named-card-keyboard-walk (design 4; pins 1 to 4, 6 and 7, and the pairs
 * of pin 8): THE FILTER BAR's NAMED CARD IS NO MENU. It is walked by keyboard
 * from its landing. Enter on the named token lands on the card's content
 * wrapper with the house ring; a forward Tab on a part of the card that is no
 * control (the wrapper itself; the expression block where the platform makes
 * that scrolling region keyboard-focusable) is the browser's own walk and
 * does not close the card; every control is reached in turn to Remove from
 * query; the last control's Tab, Shift+Tab and Escape close the card as the
 * popover engine's contract states.
 *
 * On the tip, and with the card's step rule dropped, the FIRST Tab from the
 * landing closes the card at once and lands after the filter's root: the
 * engine's K3 reads the wrapper (`tabindex="-1"`) as a roving menu's item.
 *
 * THE WORLD is the journey's own (design 4, hazard 3): two saved filters made
 * through the public API in `beforeAll` and removed after, each applied by
 * its `?saved=` deep link. A SHORT expression, whose block fits, and a LONG
 * one of two terms and long text (hazard 4: few terms, so the named token
 * stays visible at the widths used). Before every walk the cell reads its
 * facts: the token present and hit at its centre, the block's overflow or fit
 * (its scroll height against its client height).
 *
 * THE READS. Every focus read sits two frames past the key (Vue's flush), and
 * the card's end is waited past the exit fade (hazard 6). The ring is read
 * after a KEYBOARD open (hazard 7: a pointer open focuses the same wrapper
 * without `:focus-visible`). The first tabbable after the root is read as a
 * fact, never hand-typed (hazard 5): the engine's own K3 reader, restated.
 * The walk's stops are the card's controls as the DOM lists them, a disabled
 * one no stop (hazard 8); the expression block is a stop only while it
 * overflows, never a control.
 *
 * THE PAIRS (tasks 1.3 and 6.6, pin 8): the landing's ring shot in each theme
 * at 1440 with the long expression and at 390 with a fine pointer with the
 * short one (`named-landing-*`: the viewport, and the card's own clip), and
 * on the long walk the ring on the expression block after an ArrowDown
 * (`named-block-ring-*`). The same cells run on the tree before and after.
 *
 * THE PAGE: the Test runs list of the demo project, the seed's own. Chromium
 * alone is installed here: where the design says "where the platform makes
 * the block a stop", this engine does (since 132).
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const CARD = '[data-testid="filter-named-card"]'
const TOKEN = 'filter-named-token'
/** the house ring on the landing (the spec's scenario: the global `:focus-visible` rule) */
const RING = { light: 'rgb(4, 108, 115)', dark: 'rgb(39, 202, 133)' } as const
type Theme = keyof typeof RING
const THEMES: Theme[] = ['light', 'dark']
/** a fine pointer at both widths: 390 is a narrow window here, never a phone */
const SIZES = [
  { width: 1440, height: 900, at: '1440' },
  { width: 390, height: 844, at: '390' },
] as const

const STAMP = Date.now().toString(36)
/** few terms, long text (hazard 4): two terms whose text overflows the card's expression block at 1440 */
const SENTENCE =
  'Nightly regression across the release candidates of the payment platform: checkout, cart, pricing, invoices and refunds on linux, macos and windows runners in the eu-central-1 and us-east-2 cells, with the retry-aware flaky detection on and the attachments uploaded from every agent of the pool'
const EXPRESSIONS = {
  short: 'status==failed',
  long: `title=="${SENTENCE}" ; external_ref=="${SENTENCE}"`,
} as const
type Kind = keyof typeof EXPRESSIONS
const KINDS: Kind[] = ['short', 'long']

const world: Record<Kind, string> = { short: '', long: '' }

test.beforeAll(async ({ request }) => {
  for (const kind of KINDS) {
    const r = await request.post(`/api/v1/projects/${PROJECT}/filters`, {
      data: { name: `nck ${kind} ${STAMP}`, filter: EXPRESSIONS[kind], favorite: false, group: '', scope: 'project' },
    })
    expect(r.ok(), `the journey makes its own ${kind} saved filter through the public API`).toBe(true)
    const body = (await r.json()) as { data: { id: string } }
    world[kind] = body.data.id
  }
  console.log(`world: the journey's saved filters ${JSON.stringify(world)} (stamp ${STAMP}); the long expression ${EXPRESSIONS.long.length} characters`)
})

test.afterAll(async ({ request }) => {
  for (const id of Object.values(world)) {
    if (id) await request.delete(`/api/v1/projects/${PROJECT}/filters/${id}`)
  }
})

// ── the readers ────────────────────────────────────────────────────────

type Block = { scrollHeight: number; clientHeight: number; scrollTop: number; outlineStyle: string; outlineColor: string; outlineWidth: string; outlineOffset: string }
type Ring = { style: string; width: string; offset: string; color: string; focusVisible: boolean }
type Facts = {
  /** the card is in the document and its panel is not closing */
  cardUp: boolean
  layers: number
  /** where focus is: the card's wrapper (the landing), its expression block, one of its controls, the bar, elsewhere, nowhere */
  focus: 'wrapper' | 'block' | 'control' | 'bar' | 'outside' | 'none'
  /** the focused control's index among `controls` (-1 when focus is elsewhere) */
  control: number
  focused: string
  /** the card's controls in document order, named; a disabled one is not listed */
  controls: string[]
  block: Block | null
  ring: Ring | null
  inputFocused: boolean
  /** the bar wears its editing class (the editing overlay is open) */
  editing: boolean
  dialog: boolean
}

type NckReaders = {
  nameOf: (el: Element | null) => string
  controls: (card: HTMLElement) => HTMLElement[]
  tabbableAfter: (trigger: Element) => HTMLElement | null
}

declare global {
  interface Window {
    __nck?: NckReaders
  }
}

/** IN THE PAGE, installed before the app's scripts (one copy of each reader):
 *  an element's name; the card's controls (buttons, links and fields a user
 *  operates: an element with a `tabindex` alone is no control, so an
 *  expression block made a tab stop is never read as a stop of the walk);
 *  and the engine's K3 landing, restated from TorPopover.vue's
 *  `tabbableAfterTrigger`: the first tabbable element after the trigger in
 *  document order, outside the trigger's subtree and outside every layer. */
function installReaders() {
  const shown = (el: HTMLElement) =>
    el.getAttribute('tabindex') !== '-1' && !el.matches(':disabled') && !el.closest('[inert], [hidden]') && el.getClientRects().length > 0
  const nameOf = (el: Element | null): string => {
    if (!(el instanceof HTMLElement)) return 'nothing'
    const text = ((el.closest('label') ?? el).innerText || el.getAttribute('aria-label') || '').trim().replace(/\s+/g, ' ').slice(0, 48)
    const tid = el.getAttribute('data-testid')
    return `${el.tagName.toLowerCase()}${tid ? `[${tid}]` : ''}${text ? ` "${text}"` : ''}`
  }
  const w = window as unknown as { __nck: NckReaders }
  w.__nck = {
    nameOf,
    controls: (card: HTMLElement) =>
      Array.from(card.querySelectorAll<HTMLElement>('a[href], button, input, select, textarea')).filter(shown),
    tabbableAfter: (trigger: Element) => {
      const all = document.body.querySelectorAll<HTMLElement>('a[href], button, input, select, textarea, [tabindex], audio[controls], video[controls], summary')
      for (const el of all) {
        if (!shown(el) || el.closest('[data-tor-layer]')) continue
        if (trigger.contains(el)) continue
        if (trigger.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) return el
      }
      return null
    },
  }
}

/** IN THE PAGE: the walk's facts, at one read */
function readFacts(): Facts {
  const n = window.__nck!
  const card = document.querySelector<HTMLElement>('[data-testid="filter-named-card"]')
  const block = card?.querySelector<HTMLElement>('.named-rsql') ?? null
  const root = document.querySelector('[data-testid="tor-filter"]')
  const controls = card ? n.controls(card) : []
  const a = document.activeElement instanceof HTMLElement ? document.activeElement : null
  const at = a ? controls.indexOf(a) : -1
  const cs = card ? getComputedStyle(card) : null
  const bs = block ? getComputedStyle(block) : null
  return {
    cardUp: !!card && card.getClientRects().length > 0 && !card.closest('.tor-pop-closing'),
    layers: document.querySelectorAll('[data-tor-layer]').length,
    focus: !a || a === document.body ? 'none' : card && a === card ? 'wrapper' : block && a === block ? 'block' : at !== -1 ? 'control' : root?.contains(a) ? 'bar' : 'outside',
    control: at,
    focused: n.nameOf(a),
    controls: controls.map((c) => n.nameOf(c)),
    block: block && bs ? { scrollHeight: block.scrollHeight, clientHeight: block.clientHeight, scrollTop: block.scrollTop, outlineStyle: bs.outlineStyle, outlineColor: bs.outlineColor, outlineWidth: bs.outlineWidth, outlineOffset: bs.outlineOffset } : null,
    ring: card && cs ? { style: cs.outlineStyle, width: cs.outlineWidth, offset: cs.outlineOffset, color: cs.outlineColor, focusVisible: card.matches(':focus-visible') } : null,
    inputFocused: !!a?.matches('[data-testid="filter-input"]'),
    editing: document.querySelector('[data-testid="tor-filter-bar"]')?.classList.contains('editing') ?? false,
    dialog: !!document.querySelector('[data-testid="filter-dialog"]')?.getClientRects().length,
  }
}
const facts = (page: Page) => page.evaluate(readFacts)

/** past Vue's flush: two frames */
const frames = (page: Page) => page.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))))
/** past the engine's exit fade and the enter motion (hazard 6) */
const settle = (page: Page) => page.waitForTimeout(450)

/** the token's presence as a fact: in the bar, and the hit at its centre resolves to it (not hidden behind the bar's `+N` chip) */
function tokenState(page: Page) {
  return page.getByTestId(TOKEN).first().evaluate((el) => {
    const r = el.getBoundingClientRect()
    const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
    const vw = document.documentElement.clientWidth
    return { width: r.width, height: r.height, vw, inside: r.left >= 0 && r.right <= vw, hit: !!hit && el.contains(hit) }
  })
}

/** THE OPEN: the `?saved=` deep link, then Enter on the named token; the world stated by its facts before the walk (hazards 3 and 4) */
async function openByKeyboard(page: Page, kind: Kind, cell: string): Promise<Facts> {
  await page.goto(`/projects/${PROJECT}/testruns?saved=${world[kind]}`)
  await appReady(page)
  const token = page.getByTestId(TOKEN).first()
  await expect(token, `${cell}: the named token is in the bar`).toBeVisible()
  const t = await tokenState(page)
  console.log(`${cell}: the named token ${Math.round(t.width)} by ${Math.round(t.height)} in ${t.vw}; the hit at its centre resolves to it: ${t.hit}`)
  expect(t.inside && t.hit, `${cell}: the named token is visible at the width used (the hit at its centre resolves to it: ${t.hit})`).toBe(true)
  await token.focus()
  await page.keyboard.press('Enter')
  await expect(page.locator(CARD), `${cell}: Enter on the token opens the named card`).toBeVisible()
  await settle(page)
  const f = await facts(page)
  const b = f.block!
  const over = b.scrollHeight > b.clientHeight
  expect(over, `${cell}: the ${kind} expression ${kind === 'long' ? 'overflows' : 'fits'} the block (scroll height ${b.scrollHeight}, client height ${b.clientHeight}, read before the walk)`).toBe(kind === 'long')
  console.log(`${cell}: opened by Enter; focus on ${f.focus}; the block ${b.scrollHeight} in ${b.clientHeight}; the card's controls ${JSON.stringify(f.controls)}`)
  return f
}

/** the card's own shot: the engine's panel and a margin for the ring */
async function shootCard(page: Page, path: string) {
  const box = await page.locator(CARD).evaluate((card) => {
    const r = (card.closest('.tor-pop') ?? card).getBoundingClientRect()
    return { x: r.left, y: r.top, width: r.width, height: r.height }
  })
  await page.screenshot({ path, clip: { x: Math.max(0, box.x - 12), y: Math.max(0, box.y - 12), width: box.width + 24, height: box.height + 24 } })
}

/** THE WALK, from where focus is to the card's close. Tab rests on each stop in
 *  turn: the expression block first where the expression overflows (ArrowDown
 *  scrolls it), then the card's controls as the DOM lists them; the last
 *  control's Tab closes the card onto the first tabbable after the root, read
 *  as a fact while the card is open (the state the engine reads it in). */
async function walkOut(page: Page, cell: string, before: Facts, blockShot?: string) {
  type Stop = { name: string; rests: (f: Facts) => boolean }
  const blockFirst = before.block!.scrollHeight > before.block!.clientHeight
  const stops: Stop[] = [
    ...(blockFirst ? [{ name: 'the expression block', rests: (f: Facts) => f.focus === 'block' } as Stop] : []),
    ...before.controls.map((name, i): Stop => ({ name, rests: (f) => f.focus === 'control' && f.control === i })),
  ]
  for (const stop of stops) {
    await page.keyboard.press('Tab')
    await frames(page)
    const f = await facts(page)
    console.log(`${cell}: Tab -> ${f.focused} (${f.focus}); the card ${f.cardUp ? 'up' : 'closed'}`)
    expect(stop.rests(f), `${cell}: Tab rests on ${stop.name} (focus is on ${f.focused}; the card ${f.cardUp ? 'is up' : 'closed'})`).toBe(true)
    expect(f.cardUp, `${cell}: the card stays open at ${stop.name}`).toBe(true)
    expect(f.layers, `${cell}: one layer at ${stop.name}`).toBe(1)
    if (stop.name !== 'the expression block') continue
    const from = f.block!.scrollTop
    await page.keyboard.press('ArrowDown')
    await settle(page)
    const s = await facts(page)
    const b = s.block!
    console.log(`${cell}: ArrowDown on the block: scroll top ${from} -> ${b.scrollTop}; the block's ring ${b.outlineStyle} ${b.outlineWidth} at ${b.outlineOffset}, ${b.outlineColor}`)
    expect(b.scrollTop, `${cell}: ArrowDown scrolls the expression block`).toBeGreaterThan(from)
    expect(s.focus, `${cell}: the block keeps focus through the ArrowDown`).toBe('block')
    expect.soft(b.outlineStyle, `${cell}: the block wears the house ring under the keyboard's focus`).toBe('solid')
    if (blockShot) {
      await shootCard(page, blockShot)
      console.log(`${cell}: pair shot ${blockShot} (the ring on the expression block, its text scrolled)`)
    }
  }
  const landing = await page.evaluateHandle(() => window.__nck!.tabbableAfter(document.querySelector('[data-testid="tor-filter"]')!))
  const landingName = await landing.evaluate((el) => window.__nck!.nameOf(el))
  console.log(`${cell}: the first tabbable after the filter's root, read while the card is open: ${landingName}`)
  await page.keyboard.press('Tab')
  await expect(page.locator(CARD), `${cell}: the last control's Tab closes the card`).toHaveCount(0)
  await settle(page)
  const f = await facts(page)
  const landed = await landing.evaluate((el) => el === document.activeElement)
  console.log(`${cell}: Tab out -> ${f.focused}; the card ${f.cardUp ? 'up' : 'closed'}, ${f.layers} layer(s); the bar editing ${f.editing}`)
  expect(landed, `${cell}: the close lands on the first tabbable after the filter's root, read as a fact (${landingName}); focus is on ${f.focused}`).toBe(true)
  expect(f.cardUp, `${cell}: the card is closed`).toBe(false)
  expect(f.layers, `${cell}: no layer stays`).toBe(0)
  await landing.dispose()
}

/** the walk's cells: pins 1 and 2 at 1440, pin 7 at 390 (the short expression there) */
async function walkCell(page: Page, clean: (where: string) => void, cell: string, kind: Kind, blockShot?: string) {
  test.setTimeout(60_000)
  const before = await openByKeyboard(page, kind, cell)
  expect.soft(before.focus, `${cell}: the landing is the card's wrapper (focus is on ${before.focused})`).toBe('wrapper')
  await walkOut(page, cell, before, blockShot)
  await clean(cell)
}

for (const theme of THEMES) {
  for (const size of SIZES) {
    test.describe(`${theme} at ${size.at} with a fine pointer`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: false, isMobile: false, colorScheme: theme, deviceScaleFactor: 2 })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
        await page.addInitScript(installReaders)
      })
      const where = `${theme} ${size.at}`

      if (size.width === 1440) {
        test('pin 1, the long expression: the first Tab rests on the expression block and ArrowDown scrolls it, then each control in turn to Remove from query, whose Tab closes the card onto the first tabbable after the root', async ({ page, clean }) => {
          const cell = `${where}: pin 1`
          await walkCell(page, clean, cell, 'long', test.info().outputPath(`named-block-ring-${theme}-${size.at}.png`))
        })

        test('pin 2, the short expression: the first Tab rests on Edit expression, then each control in turn to Remove from query, whose Tab closes the card onto the first tabbable after the root', async ({ page, clean }) => {
          const cell = `${where}: pin 2`
          await walkCell(page, clean, cell, 'short')
        })
      } else {
        test('pin 7 at 390, the short expression: the first Tab rests on Edit expression, then each control in turn to Remove from query, whose Tab closes the card onto the first tabbable after the root', async ({ page, clean }) => {
          const cell = `${where}: pin 7`
          await walkCell(page, clean, cell, 'short')
        })
      }

      if (size.width === 1440) {
        test('pin 3: Shift+Tab and Escape from the landing close the card onto the bar\'s input, the editing overlay open (both expressions)', async ({ page, clean }) => {
          test.setTimeout(90_000)
          for (const kind of KINDS) {
            for (const key of ['Shift+Tab', 'Escape'] as const) {
              const cell = `${where}: pin 3, the ${kind} expression, ${key}`
              await openByKeyboard(page, kind, cell)
              await page.keyboard.press(key)
              await expect(page.locator(CARD), `${cell}: ${key} from the landing closes the card`).toHaveCount(0)
              await settle(page)
              const f = await facts(page)
              console.log(`${cell}: ${key} -> ${f.focused}; the card ${f.cardUp ? 'up' : 'closed'}, ${f.layers} layer(s); the bar editing ${f.editing}`)
              expect.soft(f.focus === 'bar' && f.inputFocused, `${cell}: focus returns to the bar's input (it is on ${f.focused})`).toBe(true)
              expect.soft(f.editing, `${cell}: the editing overlay stays open`).toBe(true)
              expect.soft(f.layers, `${cell}: no layer stays`).toBe(0)
            }
          }
          await clean(`${where}: pin 3`)
        })

        test('pin 4: a click on the card\'s words focuses the wrapper; Tab walks on as from the landing', async ({ page, clean }) => {
          test.setTimeout(60_000)
          const cell = `${where}: pin 4`
          const before = await openByKeyboard(page, 'long', cell)
          await page.locator(`${CARD} .named-title`).click()
          await frames(page)
          const f = await facts(page)
          console.log(`${cell}: a click on the card's name -> ${f.focused} (${f.focus}); the card ${f.cardUp ? 'up' : 'CLOSED'}, ${f.layers} layer(s)`)
          expect.soft(f.focus, `${cell}: the click on the card's words focuses the card's wrapper (focus is on ${f.focused})`).toBe('wrapper')
          expect.soft(f.cardUp, `${cell}: the card stays open through the click`).toBe(true)
          await walkOut(page, cell, before)
          await clean(cell)
        })
      }

      test(`pin 6: a keyboard open lands on the wrapper with the house ring; the expand shortcut on the landing opens the dialog`, async ({ page, clean }) => {
        test.setTimeout(60_000)
        const kind: Kind = size.width === 1440 ? 'long' : 'short'
        const cell = `${where}: pin 6`
        const f = await openByKeyboard(page, kind, cell)
        await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
        const ring = f.ring!
        console.log(`${cell}: the landing ${f.focus} (${f.focused.slice(0, 40)}); the ring ${ring.style} ${ring.width} at ${ring.offset}, ${ring.color}; :focus-visible ${ring.focusVisible}`)
        expect.soft(f.focus, `${cell}: the landing is the card's wrapper (focus is on ${f.focused})`).toBe('wrapper')
        expect.soft(ring.focusVisible, `${cell}: the landing matches :focus-visible after the keyboard open`).toBe(true)
        expect.soft([ring.style, ring.width, ring.offset], `${cell}: the house ring is painted on the landing`).toEqual(['solid', '1px', '2px'])
        expect.soft(ring.color, `${cell}: the ring's colour in the ${theme} theme`).toBe(RING[theme])
        // THE PAIR (tasks 1.3 and 6.6, pin 8): the landing's ring
        const shot = test.info().outputPath(`named-landing-${theme}-${size.at}.png`)
        await page.screenshot({ path: shot })
        const clip = test.info().outputPath(`named-landing-clip-${theme}-${size.at}.png`)
        await shootCard(page, clip)
        console.log(`${cell}: pair shots ${shot} and ${clip}`)
        await page.keyboard.press('Control+Shift+KeyF')
        await expect.soft(page.getByTestId('filter-dialog'), `${cell}: the expand shortcut on the landing opens the expand dialog`).toBeVisible()
        await expect.soft(page.locator(CARD), `${cell}: the card closes with it`).toHaveCount(0)
        await clean(cell)
      })
    })
  }
}
