/**
 * markdownEditorDragFill (openspec fix-contrast-sites-3, item 4 — the
 * standing suite's JOURNEY tier: the real paint's witness beside the
 * contrast gate's two sites, P1 and P1b).
 *
 * THE FINDING: in the drag state three washes stack under the markdown
 * editor's active mode pill — the drag's accent wash (a background shorthand,
 * which REPLACES the editor's rest ground), the segment control's, the pill's
 * band — and the nav active ink read 4.49:1 light and 4.47:1 dark on them
 * (axe's readings on the comments composer; the compositing 4.50 and 4.48);
 * on the description card's editor, whose stack stands on the section card's
 * surface, 4.90:1 light and 4.18:1 dark. THE RULING: the label reads the
 * primary tier on the drag fill — 8.91:1 light and 6.87:1 dark on the
 * composer's canvas, 9.69:1 and 6.42:1 on the card — through the same
 * step-up shape as the editor's four muted words; at rest nothing moves
 * (5.55:1 and 5.14:1).
 *
 * WHAT IS GATED, both themes at 1440 and 390 (touch), on the editor's two
 * mounts:
 *   - AT REST the label reads the nav active ink (the token's colour) at
 *     least 4.5:1, and axe's color-contrast over the editor fires on nothing;
 *   - THE DRAG STATE, dispatched on the editor's root (the root's own
 *     `dragover` handler sets `dragging`): the root carries the class, axe
 *     over the editor fires on NO node (today the pill fires at 4.49 and
 *     4.47), and the label reads --color-text-primary, its computed pair at
 *     least 4.5:1 by this file's own compositing (dark about 6.87 on the
 *     canvas, 6.42 on the card; light about 8.91 and 9.69);
 *   - ON DRAGLEAVE the root drops `dragging` and the label reads the nav
 *     active ink again.
 * A crop of the editor's bar at rest and in the drag state, its path
 * printed.
 *
 * THE NUMBER is this file's own compositing (entityIdPrefixOnFill's reader):
 * every ancestor's background (its colour, then its flat gradient layer)
 * composited root to element in sRGB, the ink over the painted surface,
 * WCAG's ratio — a shape it does not know, or an opacity group on the way,
 * FAILS the cell (never a skip).
 *
 * THE WORLD is the clean seed's own (no fixture is created): the demo case
 * `api/login`'s comments composer (`?tab=comments`: the stack stands on the
 * page's canvas) and the description card's editor (the edit control opens
 * it inside the section card: the stack stands on the card's surface).
 *
 * THE MUTANT (the unit gate names it; this cell is the real paint's witness):
 * the step-up dropped reds this cell in BOTH themes on the composer (axe at
 * 4.49 light and 4.47 dark) and in dark on the card (4.15), and on the
 * label's colour everywhere.
 */
import { test, expect, appReady } from './helpers'
import type { Locator, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const RULE = 'color-contrast'
const AA = 4.5
const PROJECT = 'demo'
/** the editor's two mounts: the label, the tab query, and whether the edit control opens it */
const MOUNTS = [
  { mount: 'the comments composer (the canvas)', tab: 'comments', edit: false, tag: 'composer' },
  { mount: "the description card's editor (the card)", tab: 'metadata', edit: true, tag: 'card' },
] as const

interface PageTools {
  pair: (el: Element | null) => { colorRaw: string; ratio: number | null; note: string; chain: string[] }
  tokenColor: (name: string) => string
}

// ── the page's own reader: ONE installer, run on every document ───────────

function PAGE_TOOLS(): void {
  const parse = (s: string): number[] | null => {
    if (!s) return null
    let m: RegExpExecArray | null
    if ((m = /^rgba?\(([^)]+)\)$/.exec(s))) {
      const p = m[1]!.split(/[,\s/]+/).filter(Boolean).map(Number)
      return [p[0]!, p[1]!, p[2]!, p.length > 3 ? p[3]! : 1]
    }
    if ((m = /^color\(srgb ([^)]+)\)$/.exec(s))) {
      const p = m[1]!.split(/[\s/]+/).filter(Boolean).map(Number)
      return [p[0]! * 255, p[1]! * 255, p[2]! * 255, p.length > 3 ? p[3]! : 1]
    }
    // Chrome's computed value of a color-mix(in oklab, …): oklab(L a b / alpha)
    if ((m = /^oklab\(\s*([\d.eE+-]+)\s+([\d.eE+-]+)\s+([\d.eE+-]+)\s*(?:\/\s*([\d.eE+-]+))?\)$/.exec(s))) {
      const L = Number(m[1]), a = Number(m[2]), b = Number(m[3]), alpha = m[4] === undefined ? 1 : Number(m[4])
      const l_ = L + 0.3963377774 * a + 0.2158037573 * b
      const m_ = L - 0.1055613458 * a - 0.0638541728 * b
      const s_ = L - 0.0894841775 * a - 1.2914855487 * b
      const l = l_ ** 3, mm = m_ ** 3, ss = s_ ** 3
      const lin = [
        4.0767416621 * l - 3.3077115913 * mm + 0.2309699292 * ss,
        -1.2684380046 * l + 2.6097574011 * mm - 0.3413193965 * ss,
        -0.0041960863 * l - 0.7034186147 * mm + 1.707614701 * ss,
      ]
      const enc = (v: number): number => {
        const x = Math.min(1, Math.max(0, v))
        return 255 * (x <= 0.0031308 ? 12.92 * x : 1.055 * x ** (1 / 2.4) - 0.055)
      }
      return [enc(lin[0]!), enc(lin[1]!), enc(lin[2]!), alpha]
    }
    if (s === 'transparent') return [0, 0, 0, 0]
    return null
  }
  const lum = (c: number[]): number => {
    const f = (v: number): number => {
      const x = v / 255
      return x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4
    }
    return 0.2126 * f(c[0]!) + 0.7152 * f(c[1]!) + 0.0722 * f(c[2]!)
  }
  const ratio = (a: number[], b: number[]): number => {
    const la = lum(a), lb = lum(b)
    return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05)
  }
  const over = (top: number[], base: number[]): number[] => [0, 1, 2].map((k) => top[k]! * top[3]! + base[k]! * (1 - top[3]!))
  /** a flat `linear-gradient(c, c)` layer's FIRST stop; null for any other image */
  const flatGradientStop = (image: string): string | null => {
    if (!image.startsWith('linear-gradient(') || !image.endsWith(')')) return null
    const inner = image.slice('linear-gradient('.length, -1)
    let depth = 0
    for (let i = 0; i < inner.length; i++) {
      const ch = inner[i]!
      if (ch === '(') depth++
      else if (ch === ')') depth--
      else if (ch === ',' && depth === 0) return inner.slice(0, i).trim()
    }
    return null
  }
  /** the surface painted UNDER an element: every ancestor's background colour, then its flat gradient layer, root to element, composited in sRGB over white */
  const painted = (el: Element): number[] | null => {
    const nodes: Element[] = []
    for (let n: Element | null = el; n; n = n.parentElement) nodes.unshift(n)
    let surface: number[] = [255, 255, 255]
    for (const n of nodes) {
      const cs = getComputedStyle(n)
      if (Number(cs.opacity) < 1) return null
      const bg = parse(cs.backgroundColor)
      if (!bg) return null
      surface = over(bg, surface)
      if (cs.backgroundImage && cs.backgroundImage !== 'none') {
        const stop = flatGradientStop(cs.backgroundImage)
        const tint = stop ? parse(stop) : null
        if (!tint) return null
        surface = over(tint, surface)
      }
    }
    return surface
  }
  const pair = (el: Element | null): ReturnType<PageTools['pair']> => {
    if (!el) return { colorRaw: '', ratio: null, note: 'no element', chain: [] }
    const colorRaw = getComputedStyle(el).color
    const ink = parse(colorRaw)
    if (!ink) return { colorRaw, ratio: null, note: `the ink's shape is not read: ${colorRaw}`, chain: [] }
    const under = painted(el)
    if (ink[3] !== 1) return { colorRaw, ratio: null, note: `the ink carries alpha: ${colorRaw}`, chain: [] }
    if (!under) return { colorRaw, ratio: null, note: 'the surface under the element is not read (an unknown colour, a non-flat image, or an opacity group)', chain: [] }
    return { colorRaw, ratio: Math.round(ratio(ink, under) * 100) / 100, note: '', chain: [] }
  }
  const tokenColor = (name: string): string => {
    const probe = document.createElement('span')
    probe.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;color:var(${name})`
    document.body.appendChild(probe)
    const color = getComputedStyle(probe).color
    probe.remove()
    return color
  }
  ;(window as unknown as { __md: PageTools }).__md = { pair, tokenColor }
}

/** axe's color-contrast over a selector: the nodes it fires on, as text */
async function axeFires(page: Page, selector: string): Promise<string[]> {
  const results = await new AxeBuilder({ page }).include(selector).withRules([RULE]).analyze()
  const rule = results.violations.find((r) => r.id === RULE)
  return (rule?.nodes ?? []).map((n) => `${n.target.join(' ')} :: ${(n.any?.[0]?.message ?? '').replace(/\s+/g, ' ').slice(0, 110)}`)
}

/** the active pill's label: its colour, its pair, the two tokens it reads by state */
const readLabel = (root: Locator) =>
  root.evaluate((el) => {
    const t = (window as unknown as { __md: PageTools }).__md
    const on = el.querySelector('.tme-mode-btn.on')
    const p = t.pair(on)
    return { dragging: el.classList.contains('dragging'), text: (on?.textContent ?? '').trim(), colorRaw: p.colorRaw, ratio: p.ratio, note: p.note, primary: t.tokenColor('--color-text-primary'), active: t.tokenColor('--color-nav-item-text-active'), pressed: on?.getAttribute('aria-pressed') }
  })

/** THE ASSERTION of every state: the label reads exactly the named token's colour and measures at least AA over its painted surface */
async function expectLabel(root: Locator, token: 'primary' | 'active', where: string): Promise<{ ratio: number | null; colorRaw: string }> {
  const read = await readLabel(root)
  const want = token === 'primary' ? read.primary : read.active
  const line = `${where}: the label "${read.text}" reads ${read.colorRaw} (the ${token === 'primary' ? 'primary' : 'nav active'} token: ${want}); it measures ${read.ratio ?? 'UNMEASURED'}:1${read.note ? ` — ${read.note}` : ''}`
  console.log(`markdown-editor-drag-fill ${line}`)
  expect(read.ratio, `${where}: ${read.note}`).not.toBeNull()
  expect(read.colorRaw, `${where}: the label reads the ${token === 'primary' ? 'PRIMARY' : 'NAV ACTIVE'} token's colour`).toBe(want)
  expect(read.ratio!, `${where}: the label measures at least ${AA}:1 (${line})`).toBeGreaterThanOrEqual(AA)
  return { ratio: read.ratio, colorRaw: read.colorRaw }
}

/** a crop of the editor's bar (a crop scrolls nothing) */
async function shotBar(page: Page, root: Locator, path: string): Promise<void> {
  const bar = (await root.locator('.tme-bar').first().boundingBox())!
  const vw = page.viewportSize()!.width
  const x = Math.max(0, Math.floor(bar.x) - 8)
  await page.screenshot({ path, clip: { x, y: Math.max(0, Math.floor(bar.y) - 8), width: Math.max(1, Math.min(Math.ceil(bar.width) + 16, vw) - x), height: Math.ceil(bar.height) + 16 } })
}

/** the demo case of the clean seed: `api/login`, else the first */
async function demoCase(): Promise<string> {
  const res = await fetch(`${baseURL}/api/v1/projects/${PROJECT}/testcases?limit=20`)
  const body = (await res.json().catch(() => null)) as { data?: { id: string; name?: string }[] } | null
  const tc = body?.data?.find((c) => c.name === 'api/login') ?? body?.data?.[0]
  expect(tc?.id, 'the demo seed lists a test case').toBeTruthy()
  return tc!.id
}

const CELL_WIDTHS = [1440, 390] as const

for (const theme of ['light', 'dark'] as const) {
  for (const width of CELL_WIDTHS) {
    const cell = `${theme} ${width}`
    test.describe(`the markdown editor's active mode pill on the drag fill, ${cell}`, () => {
      if (width < 1024) test.use({ viewport: { width, height: 844 }, hasTouch: true, isMobile: true })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await page.addInitScript((t) => {
          try {
            localStorage.setItem('theme', t)
          } catch {
            /* private mode: the emulated scheme stands */
          }
        }, theme)
        await page.addInitScript(PAGE_TOOLS)
      })

      for (const { mount, tab, edit, tag } of MOUNTS) {
        test(`${tag}: at rest the nav active ink at AA; in the drag state the primary tier at AA and axe fires on nothing; on dragleave the nav active ink again (${cell})`, async ({ page, clean }) => {
          test.setTimeout(90_000)
          const id = await demoCase()
          await page.goto(`/projects/${PROJECT}/testcases/${id}${tab ? `?tab=${tab}` : ''}`)
          await appReady(page)
          await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
          if (edit) {
            await page.getByTestId('case-description-edit').click()
            await page.locator('[data-testid="case-description-editor"] .tme').waitFor({ state: 'visible', timeout: 15_000 })
          }
          const root = page.locator(edit ? '[data-testid="case-description-editor"] .tme' : '.tme').first()
          await root.locator('.tme-mode-btn.on').waitFor({ state: 'visible', timeout: 15_000 })
          expect(await page.locator('.tme').count(), `${cell} ${tag}: the one editor on the page`).toBe(1)
          const where = `${cell} ${mount}`

          // AT REST: the nav active ink on its band over the segment's wash (nothing moves here)
          expect((await readLabel(root)).dragging, `${where}: not dragging at rest`).toBe(false)
          expect((await readLabel(root)).pressed, `${where}: the active pill carries aria-pressed (the state is never colour alone)`).toBe('true')
          const rest = await expectLabel(root, 'active', `${where}, at rest`)
          if (theme === 'light') expect(rest.ratio!, `${where}: light about 5.55 at rest`).toBeCloseTo(5.55, 1)
          if (theme === 'dark') expect(rest.ratio!, `${where}: dark about 5.14 at rest`).toBeCloseTo(5.14, 1)
          expect(await axeFires(page, '.tme'), `${where}: axe ${RULE} fires on the editor at rest`).toEqual([])
          const shotRest = test.info().outputPath(`pill-${tag}-${theme}-${width}-rest.png`)
          await shotBar(page, root, shotRest)

          // THE DRAG STATE: the root's own dragover handler sets `dragging`
          await root.evaluate((el) => {
            const dt = new DataTransfer()
            el.dispatchEvent(new DragEvent('dragenter', { bubbles: true, cancelable: true, dataTransfer: dt }))
            el.dispatchEvent(new DragEvent('dragover', { bubbles: true, cancelable: true, dataTransfer: dt }))
          })
          await expect(root, `${where}: the root carries the dragging class`).toHaveClass(/(^|\s)dragging(\s|$)/)
          await page.waitForTimeout(450)
          // THE REAL PAINT's witness FIRST: axe over the editor, gated (a dropped step-up reds HERE, by axe's own
          // number — the pill read 4.49 light and 4.47 dark on the composer, 4.15 dark on the card — before the
          // label's colour is asked)
          const fired = await axeFires(page, '.tme')
          expect(fired, `${where}: axe ${RULE} fires on the editor in the drag state`).toEqual([])
          const drag = await expectLabel(root, 'primary', `${where}, in the drag state`)
          if (theme === 'light') expect(drag.ratio!, `${where}: light about ${edit ? '9.69' : '8.91'} in the drag state`).toBeCloseTo(edit ? 9.69 : 8.91, 1)
          if (theme === 'dark') expect(drag.ratio!, `${where}: dark about ${edit ? '6.42' : '6.87'} in the drag state`).toBeCloseTo(edit ? 6.42 : 6.87, 1)
          const shotDrag = test.info().outputPath(`pill-${tag}-${theme}-${width}-drag.png`)
          await shotBar(page, root, shotDrag)

          // ON DRAGLEAVE: the class drops, the nav active ink again
          await root.evaluate((el) => {
            el.dispatchEvent(new DragEvent('dragleave', { bubbles: true, cancelable: true }))
          })
          await expect(root, `${where}: the root drops the dragging class on dragleave`).not.toHaveClass(/(^|\s)dragging(\s|$)/)
          await expectLabel(root, 'active', `${where}, after dragleave`)
          console.log(`shot ${cell} ${tag}: ${shotRest} ; ${shotDrag}`)
          clean(`${cell} ${tag}: zero failed fetches`)
        })
      }
    })
  }
}
