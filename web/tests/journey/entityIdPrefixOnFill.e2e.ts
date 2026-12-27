/**
 * entityIdPrefixOnFill (openspec fix-entity-id-prefix-on-fill, design 3 P7 —
 * the standing suite's JOURNEY tier): TorEntityId's two-tone PREFIX on the
 * fills that reach it, gated on the page.
 *
 * THE FINDING: the prefix read muted on every fill that reached an id — a
 * child component's own word under a host's fill, invisible to the per-file
 * scanner (L21's blind set). The tip's numbers: the Defects picker's cursor
 * row 3.67:1 dark, the match row (a fill at rest) 4.42:1 light at rest and
 * 4.09:1 under the pointer, the Defects tab's row 4.52:1 on hover, the
 * interactive chip on the History base row 3.86:1 dark hovered.
 *
 * WHAT IS GATED (design 3, P7; both themes at 1440 and 390 unless named):
 *   (a) axe's color-contrast over `.tor-pop` with the cursor on an ENABLED
 *       option: NO node on a rendered id, and the cursor row's prefix READ
 *       (a pass, never a withheld verdict: a scan that skipped it is no
 *       pass). The other nodes were printed, never asserted (the Attach
 *       verb's label was RETURNED to the master: the button family's);
 *       fix-contrast-sites-3 closes that return: the verb's label reads the
 *       PRIMARY tier on the cursor's row (the row's hover state), so NO node
 *       fires at all and the label measures at least 4.5:1 on its wash over
 *       the row's hover wash (it read 3.23:1 dark). Since
 *       refine-control-look the live verb rests on the raised surface, so
 *       the wash stands on that and the row no longer shows through: dark
 *       about 13.50, light about 16.38;
 *   (b) the computed pair on the cursor row: the prefix's colour is the
 *       secondary token's, at least 4.5:1 on the painted fill (dark about
 *       4.56), the tail the primary token's;
 *   (c) the match row at rest and (a fine pointer) under the pointer:
 *       secondary, at least 4.5:1 (light about 5.94 and 5.50); and
 *       (fix-contrast-sites-3) the row's KIND BADGE reads the accent ink at
 *       rest (dark about 4.90) and, a fine pointer on the row, the nav active
 *       ink (dark about 5.04; it read 4.27 there), each at least 4.5:1, and
 *       axe over the section fires on nothing;
 *   (d) the Defects tab's row: the muted token at rest, the secondary token
 *       on hover (a fine pointer), on keyboard focus and on select;
 *   (e) the History tab's base row (the current run's, `.tor-row-on`), both
 *       themes at 1440: its defect chip under the pointer reads secondary,
 *       at least 4.5:1 (dark about 5.62; the ground repainted reads 3.86
 *       there); and (fix-contrast-sites-3) the chip's TAIL on the chip's own
 *       fills reads the PRIMARY tier at least 4.5:1 — under the pointer
 *       (dark about 8.71) and pressed, read before the release (dark about
 *       7.52; it read the link colour, 4.81 and 4.15 there) — and the chip's
 *       computed padding is `0px 5px`, the grammar's box (the interactive
 *       reset's 0 outranked it: the chip computed `0px`).
 * A panel screenshot per cell, its path printed.
 *
 * THE NUMBER is this file's own compositing: every ancestor's background
 * (its colour, then its flat gradient layer) composited root to element in
 * sRGB, the ink over the painted surface, WCAG's ratio — over the shapes
 * Chrome serializes a computed color to (rgb(), rgba(), color(srgb),
 * oklab()); a shape it does not know, an image that is no flat gradient, or
 * an opacity group on the way FAILS the cell (never a skip). (e) reads a
 * PIXEL beside it: axe cannot measure the hovered chip (it reads the
 * gradient ground as incomplete), so the pixel is the paint's own witness.
 *
 * THE WORLD is its own (listbox-hosts-kind's shape), in a DEDICATED project,
 * never demo (a new run there moves every other journey's seeded surface):
 * a defect whose title carries the word; a custom pattern targeting it
 * (messageRe and traceRe the word; replace, auto-merge: a match link is
 * automation's alone); ONE run with TWO failed results — the matched one
 * (its message and its trace carry the word: the match row, the History
 * chip) and the picker's (no link: its search answers ONE enabled
 * candidate). Idempotent by external ref, by title and by regex.
 *
 * fix-narrow-tier-overflow ADDS TWO CELLS at 1440 (design 5, P5.2 and P7.2;
 * the second page installer below carries their readers):
 *   (f) P5.2, EVERY INTERACTIVE ID READS THE ID GRAMMAR'S FACE: the History
 *       chip, the styleguide's copy chip and its text-mode copy compute the
 *       `--tor-font-mono` family at 12 px and line 12 (the plain id beside
 *       them the control; the link mode the same before and after), their
 *       boxes 107 by 18, 122 by 18 and 95 by 12. ON THE TIP the interactive
 *       reset's `font: inherit` read the host's face: IBM Plex Sans 13 / 19.5
 *       (117 by 18) and 15 / 22.5 (142 by 18, 114 by 22.5).
 *   (g) P7.2, A GHOST VERB's OWN HOVER KEEPS THE FAMILY'S MARGIN (at least
 *       7:1) ON ANY GROUND: the pointer on the cursor row's verb reads 7.0 or
 *       more (dark about 7.08; the tip's doubled wash read 4.5028), light
 *       about 10.23 unchanged; the Milestones page's "Show archived" under
 *       the pointer reads dark #465050 (the wash over the overlay), light
 *       #ced4d5 unchanged.
 *
 * THE MUTANTS (design 3): the picker's step-up dropped reds (a) and (b) in
 * dark (3.67:1); the prefix given its own color again reds (b), (c), (d);
 * the chip's ground repainted reds (e) in dark (3.86:1).
 * fix-contrast-sites-3: the tail's step-up dropped reds (e) on the COLOUR
 * (the link colour again); the padding declaration dropped reds (e) on
 * `0px`; the Attach verb's step-up dropped reds (a) in dark (axe on
 * `.rdl-cand-btn`, about 3.23:1, and the label's colour); the badge's
 * step-up dropped reds (c) in dark (axe on `.rdl-kind`, about 4.24:1, and
 * the badge's colour). fix-narrow-tier-overflow: m5-a (`font: inherit`
 * back), m5-b (`font-family: inherit` in its place) and m5-c (`tor-mono` off
 * the copy button) red (f); m7-a (the dark rule dropped: 4.50), m7-b (its
 * token swapped to bg-primary: dark #3b4242 on the canvas) and m7-c (the
 * dark scope dropped: light #dfe3e3) red (g).
 */
import { test, expect, appReady } from './helpers'
import type { Locator, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

type AxeResult = Awaited<ReturnType<AxeBuilder['analyze']>>
type AxeNode = AxeResult['violations'][number]['nodes'][number]
type AxeBucket = 'violations' | 'passes' | 'incomplete'
type Theme = 'light' | 'dark'

const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const RULE = 'color-contrast'
const PANEL = '.tor-pop'
/** the fixture's own project (the run's create auto-creates it) */
const PROJECT = 'eid-prefix'
const REF = 'eidpof#1'
const WORD = 'eid-prefix-on-fill'
const DEFECT_TITLE = `${WORD}: the defect whose title carries the word`
/** the two failures of the one run: the picker's (no link) and the matched one */
const PICKER_RESULT = 'cart/summary'
const MATCHED_RESULT = 'api/login'
const AA = 4.5

interface World {
  run: string
  defect: string
  picker: string
  matched: string
}

type ResultRow = { id: string; name?: string }

async function api<T>(path: string, init?: RequestInit): Promise<{ ok: boolean; body: T }> {
  const res = await fetch(`${baseURL}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  const body = (await res.json().catch(() => null)) as T
  return { ok: res.ok, body }
}

/** THE FIXTURE (idempotent by external ref, by title and by regex): the run
 *  is created when absent; the defect when no title carries the word; the
 *  pattern when none targets the defect with the word; a run with no
 *  results gets its two failures and its finish (a match needs the pattern
 *  in place BEFORE the ingest: the custom matcher attaches at ingest), then
 *  both results' ids, by name. */
async function fixture(): Promise<World> {
  const runsPath = `/api/v1/projects/${PROJECT}/testruns`
  const runPath = (id: string) => `${runsPath}/${id}`
  const resultsOf = async (id: string): Promise<ResultRow[] | undefined> =>
    (await api<{ data?: ResultRow[] }>(`${runPath(id)}/results?limit=100`)).body.data
  const idOf = (b: { data?: { id: string }; id?: string }): string => b.data?.id ?? b.id ?? ''
  const runs = (await api<{ data?: { id: string; externalRef?: string }[] }>(`${runsPath}?limit=20`)).body.data ?? []
  let run = runs.find((r) => r.externalRef === REF)?.id ?? ''
  if (!run) {
    const created = await api<{ data?: { id: string }; id?: string }>(runsPath, {
      method: 'POST',
      body: JSON.stringify({ external_ref: REF, title: 'Entity id prefix on fill' }),
    })
    expect(created.ok, 'the fixture run creates').toBe(true)
    run = idOf(created.body)
    expect(run, 'the create answers a run id').toBeTruthy()
  }
  const defectsPath = `/api/v1/projects/${PROJECT}/defects`
  const defects = (await api<{ data?: { id: string; title: string }[] }>(`${defectsPath}?limit=8&q=${WORD}&state=all`)).body.data ?? []
  let defect = defects.find((d) => d.title === DEFECT_TITLE)?.id ?? ''
  if (!defect) {
    const created = await api<{ data?: { id: string }; id?: string }>(defectsPath, {
      method: 'POST',
      body: JSON.stringify({ title: DEFECT_TITLE, category: 'test', note: 'journey-created (entityIdPrefixOnFill)' }),
    })
    expect(created.ok, 'the fixture defect creates').toBe(true)
    defect = idOf(created.body)
    expect(defect, 'the create answers a defect id').toBeTruthy()
  }
  const patternsPath = `/api/v1/projects/${PROJECT}/custom-patterns`
  const patterns = (await api<{ data?: { messageRe: string; targetDefectId?: string }[] }>(patternsPath)).body.data ?? []
  if (!patterns.some((p) => p.messageRe === WORD && p.targetDefectId === defect)) {
    const created = await api(patternsPath, {
      method: 'POST',
      body: JSON.stringify({ messageRe: WORD, traceRe: WORD, mode: 'replace', autoMerge: true, targetDefectId: defect, active: true, note: 'journey-created (entityIdPrefixOnFill)' }),
    })
    expect(created.ok, 'the fixture pattern creates (a replace rule targeting the defect)').toBe(true)
  }
  let rows = await resultsOf(run)
  if (!rows?.length) {
    const now = Date.now()
    const failure = (uuid: string, historyId: string, name: string, fullName: string, message: string, trace?: string) => ({
      uuid,
      historyId,
      name,
      fullName,
      status: 'failed',
      stage: 'finished',
      start: now,
      stop: now + 900,
      statusDetails: trace ? { message, trace } : { message },
    })
    const posted = await api(`${runPath(run)}/results`, {
      method: 'POST',
      body: JSON.stringify([
        // the picker's failure: no word anywhere, so no rule routes it and no
        // title search on the word ever answers it
        failure('eidpof-r1', 'eidpof-h1', PICKER_RESULT, 'com.eidpof.PickerTest.cartSummary', 'AssertionError: expected 4 items in the cart, got 3'),
        // the matched failure: both halves of the pattern's pair
        failure('eidpof-r2', 'eidpof-h2', MATCHED_RESULT, 'com.eidpof.MatchTest.apiLogin', `AssertionError: ${WORD} the match row's word`, `Traceback: at com.eidpof.MatchTest.apiLogin(${WORD}:42)`),
      ]),
    })
    expect(posted.ok, "the fixture's two failures post").toBe(true)
    const finished = await api(`${runPath(run)}/finish`, { method: 'POST', body: JSON.stringify({ finish_reason: 'explicit' }) })
    expect(finished.ok, 'the fixture run finishes').toBe(true)
    // polled: the batch's ingest can outlive the POST's answer
    for (let poll = 0; poll < 40 && (rows?.length ?? 0) < 2; poll++) {
      await new Promise((r) => setTimeout(r, 250))
      rows = await resultsOf(run)
    }
  }
  const byName = (name: string): string => {
    const id = rows?.find((r) => r.name === name)?.id ?? ''
    expect(id, `the result ${name} has its id`).toBeTruthy()
    return id
  }
  return { run, defect, picker: byName(PICKER_RESULT), matched: byName(MATCHED_RESULT) }
}

// ── the page's own reader: ONE installer, run on every document ───────────

interface Pair {
  colorRaw: string
  ratio: number | null
  note: string
  /** the painted chain under the element, root to element (the last: its own) */
  chain: string[]
}

interface PageTools {
  pair: (el: Element | null) => Pair
  tokenColor: (name: string) => string
  parse: (s: string) => number[] | null
  ratio: (a: number[], b: number[]) => number
}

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
      const L = Number(m[1])
      const a = Number(m[2])
      const b = Number(m[3])
      const alpha = m[4] === undefined ? 1 : Number(m[4])
      const l_ = L + 0.3963377774 * a + 0.2158037573 * b
      const m_ = L - 0.1055613458 * a - 0.0638541728 * b
      const s_ = L - 0.0894841775 * a - 1.291485548 * b
      const l = l_ ** 3
      const mm = m_ ** 3
      const ss = s_ ** 3
      const lin = [
        4.0767416621 * l - 3.3077115913 * mm + 0.2309699292 * ss,
        -1.2684380046 * l + 2.6097574011 * mm - 0.3413193965 * ss,
        -0.0041960863 * l - 0.7034186148 * mm + 1.707614701 * ss,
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
    const la = lum(a)
    const lb = lum(b)
    return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05)
  }
  /** source-over, in sRGB: the top color at its own alpha over an opaque base */
  const over = (top: number[], base: number[]): number[] => [0, 1, 2].map((k) => top[k]! * top[3]! + base[k]! * (1 - top[3]!))
  /** a flat `linear-gradient(c, c)` layer's FIRST stop, split at the comma
   *  outside every bracket; null for any other image */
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
  interface Painted {
    surface: number[]
    chain: string[]
  }
  /** the surface painted UNDER an element: every ancestor's background, root
   *  to element, composited in sRGB over white (an element's own color, then
   *  its flat gradient layer) */
  const painted = (el: Element): Painted | null => {
    const nodes: Element[] = []
    for (let n: Element | null = el; n; n = n.parentElement) nodes.unshift(n)
    let surface: number[] = [255, 255, 255]
    const chain: string[] = []
    for (const n of nodes) {
      const cs = getComputedStyle(n)
      if (Number(cs.opacity) < 1) return null
      const bg = parse(cs.backgroundColor)
      if (!bg) return null
      const cls = typeof n.className === 'string' ? n.className.split(/\s+/).filter(Boolean).slice(0, 3).join(' ') : ''
      const name = `<${n.tagName.toLowerCase()}${cls ? ` class="${cls}"` : ''}>`
      if (cs.backgroundImage && cs.backgroundImage !== 'none') {
        const stop = flatGradientStop(cs.backgroundImage)
        const tint = stop ? parse(stop) : null
        if (!stop || !tint) return null
        surface = over(bg, surface)
        surface = over(tint, surface)
        chain.push(`${name} ${cs.backgroundColor} + ${stop}`)
      } else {
        surface = over(bg, surface)
        chain.push(`${name} ${cs.backgroundColor}`)
      }
    }
    return { surface, chain }
  }
  /** one text element's ink over its painted surface: the WCAG ratio, or
   *  null with the reason in `note` (a translucent ink, a color this reader
   *  does not know, an image that is no flat gradient, an opacity group) */
  const pair = (el: Element | null): Pair => {
    if (!el) return { colorRaw: '', ratio: null, note: 'no element', chain: [] }
    const colorRaw = getComputedStyle(el).color
    const ink = parse(colorRaw)
    if (!ink) return { colorRaw, ratio: null, note: `the ink's shape is not read: ${colorRaw}`, chain: [] }
    const under = painted(el)
    if (ink[3] !== 1) return { colorRaw, ratio: null, note: `the ink carries alpha: ${colorRaw}`, chain: under?.chain ?? [] }
    if (!under) return { colorRaw, ratio: null, note: 'the surface under the element is not read (an unknown color, a non-flat image, or an opacity group)', chain: [] }
    return { colorRaw, ratio: Math.round(ratio(ink, under.surface) * 100) / 100, note: '', chain: under.chain }
  }
  /** a token's computed color on this page: a hidden probe's, serialized as
   *  the browser serializes an element's computed color */
  const tokenColor = (name: string): string => {
    const probe = document.createElement('span')
    probe.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;color:var(${name})`
    document.body.appendChild(probe)
    const color = getComputedStyle(probe).color
    probe.remove()
    return color
  }
  ;(window as unknown as { __eid: PageTools }).__eid = { pair, tokenColor, parse, ratio }
}

/** THE SECOND INSTALLER (fix-narrow-tier-overflow, cells (f) and (g)): the
 *  painted surface UNDER an element as a hex (the hovered verb's own box: the
 *  chain composited root to element, the same reader as `pair`), a font
 *  token's computed family and size as the browser serializes them, and an
 *  element's computed face. Reads `__eid.parse` (the first installer runs
 *  before it). */
interface EidExtraTools {
  surfaceHex: (el: Element | null) => string | null
  tokenFont: (name: string) => string
  tokenSize: (name: string) => string
  face: (el: Element | null) => { family: string; size: string; lineHeight: string } | null
}

function PAGE_TOOLS_EXTRA(): void {
  const eid = () => (window as unknown as { __eid: PageTools }).__eid
  const over = (top: number[], base: number[]): number[] => [0, 1, 2].map((k) => top[k]! * top[3]! + base[k]! * (1 - top[3]!))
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
  const painted = (el: Element): number[] | null => {
    const nodes: Element[] = []
    for (let n: Element | null = el; n; n = n.parentElement) nodes.unshift(n)
    let surface: number[] = [255, 255, 255]
    for (const n of nodes) {
      const cs = getComputedStyle(n)
      if (Number(cs.opacity) < 1) return null
      const bg = eid().parse(cs.backgroundColor)
      if (!bg) return null
      surface = over(bg, surface)
      if (cs.backgroundImage && cs.backgroundImage !== 'none') {
        const stop = flatGradientStop(cs.backgroundImage)
        const tint = stop ? eid().parse(stop) : null
        if (!tint) return null
        surface = over(tint, surface)
      }
    }
    return surface
  }
  const surfaceHex = (el: Element | null): string | null => {
    if (!el) return null
    const surface = painted(el)
    return surface ? `#${surface.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')}` : null
  }
  const probe = (css: string): { family: string; size: string } => {
    const p = document.createElement('span')
    p.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;${css}`
    document.body.appendChild(p)
    const cs = getComputedStyle(p)
    const read = { family: cs.fontFamily, size: cs.fontSize }
    p.remove()
    return read
  }
  const tokenFont = (name: string): string => probe(`font-family:var(${name})`).family
  const tokenSize = (name: string): string => probe(`font-size:var(${name})`).size
  const face = (el: Element | null) => {
    if (!el) return null
    const cs = getComputedStyle(el)
    return { family: cs.fontFamily, size: cs.fontSize, lineHeight: cs.lineHeight }
  }
  ;(window as unknown as { __eidExtra: EidExtraTools }).__eidExtra = { surfaceHex, tokenFont, tokenSize, face }
}

/** THE ASSERTION of every cell: the prefix reads exactly the token's color
 *  on the page and measures at least AA over its painted surface */
async function expectPrefix(
  root: Locator,
  token: '--color-text-secondary' | '--color-text-muted',
  where: string,
  atLeast = AA,
): Promise<{ ratio: number | null; chain: string[]; colorRaw: string }> {
  const read = await root.evaluate((el, name) => {
    const t = (window as unknown as { __eid: PageTools }).__eid
    return { pfx: t.pair(el.querySelector('.tor-eid-pfx')), tail: getComputedStyle(el.querySelector('.tor-eid-tail')!).color, token: t.tokenColor(name) }
  }, token)
  const line = `${where}: the prefix reads ${read.pfx.colorRaw} (the token ${token}: ${read.token}); the tail ${read.tail}; the prefix measures ${read.pfx.ratio ?? 'UNMEASURED'}:1 over ${read.pfx.chain.slice(-3).join(' < ')}${read.pfx.note ? ` — ${read.pfx.note}` : ''}`
  console.log(`eid-prefix ${line}`)
  expect(read.pfx.ratio, `${where}: ${read.pfx.note}`).not.toBeNull()
  expect(read.pfx.colorRaw, `${where}: the prefix's color is the ${token} token's`).toBe(read.token)
  expect(read.pfx.ratio!, `${where}: the prefix measures at least ${atLeast}:1 (${line})`).toBeGreaterThanOrEqual(atLeast)
  return { ratio: read.pfx.ratio, chain: read.pfx.chain, colorRaw: read.pfx.colorRaw }
}

/** THE CHIP's TAIL on the chip's own fill (fix-contrast-sites-3): the primary
 *  token's color exactly, at least AA over its painted surface (the chip's
 *  opaque ground under its tint) */
async function expectTailOnFill(root: Locator, where: string, atLeast = AA): Promise<{ ratio: number | null; colorRaw: string }> {
  const read = await root.evaluate((el) => {
    const t = (window as unknown as { __eid: PageTools }).__eid
    const p = t.pair(el.querySelector('.tor-eid-tail'))
    return { colorRaw: p.colorRaw, ratio: p.ratio, note: p.note, chain: p.chain, token: t.tokenColor('--color-text-primary') }
  })
  const line = `${where}: the tail reads ${read.colorRaw} (the primary token: ${read.token}); it measures ${read.ratio ?? 'UNMEASURED'}:1 over ${read.chain.slice(-3).join(' < ')}${read.note ? ` — ${read.note}` : ''}`
  console.log(`eid-prefix ${line}`)
  expect(read.ratio, `${where}: ${read.note}`).not.toBeNull()
  expect(read.colorRaw, `${where}: the tail's color is the primary token's`).toBe(read.token)
  expect(read.ratio!, `${where}: the tail measures at least ${atLeast}:1 (${line})`).toBeGreaterThanOrEqual(atLeast)
  return { ratio: read.ratio, colorRaw: read.colorRaw }
}

/** the tail of an id reads exactly the primary token's color */
async function expectTailPrimary(root: Locator, where: string): Promise<void> {
  const read = await root.evaluate((el) => {
    const t = (window as unknown as { __eid: PageTools }).__eid
    return { tail: getComputedStyle(el.querySelector('.tor-eid-tail')!).color, token: t.tokenColor('--color-text-primary') }
  })
  expect(read.tail, `${where}: the tail's color is the primary token's`).toBe(read.token)
}

interface AxeRead {
  /** the node's element, as text */
  el: string
  /** the node sits on a rendered id (it is one, or is inside one) */
  onEid: boolean
}

/** one axe node read back to its element: its tag, classes and text, and
 *  whether it sits on a rendered id */
async function nodeOn(page: Page, node: AxeNode): Promise<AxeRead> {
  return page.evaluate((target) => {
    let el: Element | Document | null = document
    for (const part of target) el = el?.querySelector(part) ?? null
    if (!(el instanceof Element)) return { el: `unresolved ${target.join(' ')}`, onEid: true }
    const cls = el.getAttribute('class')
    return {
      el: `<${el.tagName.toLowerCase()}${cls ? ` class="${cls}"` : ''}> "${(el.textContent ?? '').trim().slice(0, 40)}"`,
      onEid: el.closest('.tor-eid') !== null,
    }
  }, node.target as string[])
}

async function nodesOf(page: Page, results: AxeResult, bucket: AxeBucket): Promise<AxeRead[]> {
  const found: AxeNode[] = []
  for (const r of results[bucket]) if (r.id === RULE) found.push(...r.nodes)
  const out: AxeRead[] = []
  for (const n of found) out.push(await nodeOn(page, n))
  return out
}

/** axe's color-contrast over a selector: the nodes it FIRES on, read back to their elements (the real paint's witness) */
async function firesOn(page: Page, selector: string): Promise<AxeRead[]> {
  const results = await new AxeBuilder({ page }).include(selector).withRules([RULE]).analyze()
  return nodesOf(page, results, 'violations')
}

/** whether axe's rule read THIS element in the bucket (the element itself,
 *  or an element containing it: the id's root) */
async function readIn(results: AxeResult, bucket: AxeBucket, el: Locator): Promise<boolean> {
  const found: AxeNode[] = []
  for (const r of results[bucket]) if (r.id === RULE) found.push(...r.nodes)
  const targets = found.map((n) => n.target as string[])
  return el.evaluate((own, list) => {
    let hit = false
    for (const target of list) {
      let el: Element | Document | null = document
      for (const part of target) el = el?.querySelector(part) ?? null
      if (el instanceof Element && (el === own || el.contains(own))) hit = true
    }
    return hit
  }, targets)
}

/** the report of a result, its detail tab `tab` open */
async function openTab(page: Page, world: World, nodeName: string, tab: string, theme: Theme, cell: string): Promise<void> {
  await page.goto(`/projects/${PROJECT}/testruns/${world.run}/report`)
  await appReady(page)
  await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
  await page.locator(`[data-testid="tree-node-${nodeName}"]`).first().click()
  await page.getByTestId(tab).click()
}

/** a crop of a box's visible part (a crop scrolls nothing: an element
 *  screenshot would, and a panel inside a phone's sheet moves with it) */
async function shotBox(page: Page, box: { x: number; y: number; width: number; height: number }, path: string): Promise<void> {
  const vw = page.viewportSize()!.width
  const vh = page.viewportSize()!.height
  const x = Math.max(0, Math.floor(box.x))
  const y = Math.max(0, Math.floor(box.y))
  await page.screenshot({ path, clip: { x, y, width: Math.max(1, Math.min(Math.ceil(box.width + box.x), vw) - x), height: Math.max(1, Math.min(Math.ceil(box.height + box.y), vh) - y) } })
}

/** THE PIXEL: the FILL inside a box's border (one pixel in) — the color the
 *  crop paints most, read as a cluster: Chrome dithers a gradient's paint by
 *  a level per channel, so the mode alone holds no majority on a dark chip;
 *  every color within two levels per channel of the mode (the dither, the
 *  anti-aliasing's nearest edge) counts to the fill, whose mean comes back
 *  as `rgb(…)`. '' when that cluster is under half the crop (a busier crop
 *  is no chip): the glyph, the text and the copy mark are a chip's minority */
async function dominantColor(page: Page, box: { x: number; y: number; width: number; height: number }): Promise<string> {
  const clip = { x: Math.floor(box.x) + 1, y: Math.floor(box.y) + 1, width: Math.max(1, Math.ceil(box.width) - 2), height: Math.max(1, Math.ceil(box.height) - 2) }
  const b64 = (await page.screenshot({ clip })).toString('base64')
  return page.evaluate(async (data) => {
    const img = new Image()
    img.src = `data:image/png;base64,${data}`
    await img.decode()
    const c = document.createElement('canvas')
    c.width = img.width
    c.height = img.height
    const ctx = c.getContext('2d')!
    ctx.drawImage(img, 0, 0)
    const d = ctx.getImageData(0, 0, c.width, c.height).data
    const counts = new Map<string, number>()
    for (let i = 0; i + 3 < d.length; i += 4) {
      const key = `#${[d[i]!, d[i + 1]!, d[i + 2]!].map((v) => v.toString(16).padStart(2, '0')).join('')}`
      counts.set(key, (counts.get(key) ?? 0) + 1)
    }
    const crop = c.width * c.height
    const [mode] = [...counts.entries()].sort((x, y) => y[1] - x[1])[0] ?? ['', 0]
    if (!mode) return ''
    const channels = (key: string): number[] => [1, 3, 5].map((i) => parseInt(key.slice(i, i + 2), 16))
    const m = channels(mode)
    let n = 0
    const sum = [0, 0, 0]
    for (const [key, count] of counts) {
      const v = channels(key)
      if (v.every((x, i) => Math.abs(x - m[i]!) <= 2)) {
        n += count
        for (let i = 0; i < 3; i++) sum[i] = sum[i]! + v[i]! * count
      }
    }
    return n * 2 >= crop ? `rgb(${sum.map((t) => Math.round(t! / n)).join(', ')})` : ''
  }, b64)
}

const CELL_WIDTHS = [1440, 390] as const
const finePointer = (width: number): boolean => width >= 1024

for (const theme of ['light', 'dark'] as const) {
  for (const width of CELL_WIDTHS) {
    const cell = `${theme} ${width}`
    test.describe(`the id prefix on the fills that reach it, ${cell}`, () => {
      if (!finePointer(width)) test.use({ viewport: { width, height: 844 }, hasTouch: true, isMobile: true })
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
        await page.addInitScript(PAGE_TOOLS_EXTRA)
      })

      test("(a), (b): the picker's cursor row: axe's color-contrast fires on nothing (the Attach verb's label reads the primary tier at AA), and the prefix reads the secondary token at AA on the cursor's fill", async ({ page, clean }) => {
        test.setTimeout(90_000)
        const world = await fixture()
        await openTab(page, world, PICKER_RESULT, 'detail-tab-defects', theme, cell)
        await page.getByTestId('result-defect-links-attach').first().click()
        await expect(page.locator(PANEL).first(), `${cell}: the picker's panel`).toBeVisible()
        await page.getByTestId('result-defect-links-picker-input').fill(WORD)
        const option = page.locator(`${PANEL} [role="option"]`)
        await expect(option.first(), `${cell}: the search answers`).toBeVisible()
        // the search answers ONE ENABLED candidate, the cursor parked on it
        await expect(option, `${cell}: one candidate for the word`).toHaveCount(1)
        const cursor = option.first()
        await expect(cursor, `${cell}: the candidate is enabled (no link on this failure)`).not.toHaveAttribute('aria-disabled', /.*/)
        await expect(cursor, `${cell}: the cursor is parked on the candidate`).toHaveClass(/(^|\s)active(\s|$)/)
        await expect(cursor, `${cell}: aria-selected names the cursor's row`).toHaveAttribute('aria-selected', 'true')
        const root = cursor.locator('.tor-eid')
        await expect(root, `${cell}: the candidate carries the fixture's defect`).toHaveAttribute('title', world.defect)
        const shot = test.info().outputPath(`a-picker-cursor-${theme}-${width}.png`)
        await shotBox(page, (await page.locator(PANEL).first().boundingBox())!, shot)
        console.log(`shot ${cell} (a): ${shot}`)

        // (a) THE SCAN: axe's color-contrast over the panel, gated on the ids
        const results = await new AxeBuilder({ page }).include(PANEL).withRules([RULE]).analyze()
        const fired = await nodesOf(page, results, 'violations')
        const withheld = await nodesOf(page, results, 'incomplete')
        const eidFired = fired.filter((n) => n.onEid).map((n) => n.el)
        const eidWithheld = withheld.filter((n) => n.onEid).map((n) => n.el)
        const others = fired.filter((n) => !n.onEid).map((n) => n.el)
        // the cursor row's prefix and tail: read as PASSES (a scan that skipped them is no pass)
        const pfxRead = await readIn(results, 'passes', cursor.locator('.tor-eid-pfx'))
        const tailRead = await readIn(results, 'passes', cursor.locator('.tor-eid-tail'))
        console.log(`axe ${cell} (a): fired on the ids ${JSON.stringify(eidFired)}; fired elsewhere ${JSON.stringify(others)}; withheld on the ids ${JSON.stringify(eidWithheld)}; the cursor row's prefix read as a pass: ${pfxRead}, its tail: ${tailRead}`)
        expect(eidFired, `${cell}: axe ${RULE} fires on a rendered id`).toEqual([])
        // fix-contrast-sites-3: the returned finding is closed — the verb's label no longer fires: NO node of the panel
        expect(fired.map((n) => n.el), `${cell}: axe ${RULE} fires on the panel (the Attach verb's label read the secondary tier: 3.23:1 dark)`).toEqual([])
        // THE VERB's LABEL (fix-contrast-sites-3): the primary token's color on the cursor's row (the keyboard's
        // cursor: the pointer stands off it), at least 4.5:1 on its wash over the row's hover wash — asked AFTER axe's
        // verdict, so a dropped step-up reds in dark by axe's own number (about 3.23:1) before the colour is read
        const label = await cursor.locator('.rdl-cand-btn').evaluate((el) => {
          const t = (window as unknown as { __eid: PageTools }).__eid
          const p = t.pair(el)
          return { text: (el.textContent ?? '').trim(), colorRaw: p.colorRaw, ratio: p.ratio, note: p.note, chain: p.chain, token: t.tokenColor('--color-text-primary') }
        })
        console.log(`eid-prefix ${cell} (a): the Attach verb's label "${label.text}" reads ${label.colorRaw} (the primary token: ${label.token}); it measures ${label.ratio ?? 'UNMEASURED'}:1 over ${label.chain.slice(-3).join(' < ')}${label.note ? ` — ${label.note}` : ''}`)
        expect(label.colorRaw, `${cell} (a): the Attach verb's label reads the PRIMARY token's color on the cursor's row`).toBe(label.token)
        expect(label.ratio, `${cell} (a): ${label.note}`).not.toBeNull()
        expect(label.ratio!, `${cell} (a): the Attach verb's label measures at least 4.5:1 (${label.ratio}:1)`).toBeGreaterThanOrEqual(AA)
        if (theme === 'dark') expect(label.ratio!, `${cell} (a): dark about 13.50`).toBeCloseTo(13.5, 1)
        if (theme === 'light') expect(label.ratio!, `${cell} (a): light about 16.38`).toBeCloseTo(16.38, 1)
        expect(eidWithheld, `${cell}: axe withholds its ${RULE} verdict on a rendered id (a pass by omission is no pass)`).toEqual([])
        expect(pfxRead, `${cell}: axe read the cursor row's prefix as a pass`).toBe(true)
        expect(tailRead, `${cell}: axe read the cursor row's tail as a pass`).toBe(true)

        // (b) THE PAIR on the cursor row: the keyboard's cursor (the pointer stands off it)
        expect(await cursor.evaluate((el) => el.matches(':hover')), `${cell}: the pointer stands off the cursor row`).toBe(false)
        const b = await expectPrefix(root, '--color-text-secondary', `${cell} (b) the cursor row`)
        if (theme === 'dark') expect(b.ratio!, `${cell} (b): dark about 4.56`).toBeCloseTo(4.56, 1)
        if (theme === 'light') expect(b.ratio!, `${cell} (b): light about 6.37`).toBeCloseTo(6.37, 1)
        await expectTailPrimary(root, `${cell} (b) the cursor row`)

        // the pointer's cursor is the same row, the same pair (a fine pointer)
        if (finePointer(width)) {
          const box = await cursor.boundingBox()
          await page.mouse.move(box!.x + box!.width / 2, box!.y + box!.height / 2, { steps: 4 })
          await expect(cursor, `${cell}: the pointer's cursor row carries .active`).toHaveClass(/(^|\s)active(\s|$)/)
          await expect(option, `${cell}: still the one candidate under the pointer`).toHaveCount(1)
          await expectPrefix(root, '--color-text-secondary', `${cell} (b) the pointer's cursor row`)
          await page.mouse.move(2, 2)
        }
        clean(`${cell} (a), (b): zero failed fetches`)
      })

      test('(c): the match row reads the secondary token at rest and (a fine pointer) under the pointer, at AA; its kind badge the accent ink at rest and the nav active ink under the pointer, at AA, axe firing on nothing', async ({ page, clean }) => {
        test.setTimeout(90_000)
        const world = await fixture()
        await openTab(page, world, MATCHED_RESULT, 'detail-tab-defects', theme, cell)
        const row = page.locator(`[data-testid="result-defect-links-primary-${world.defect}"]`)
        await expect(row, `${cell}: the match row`).toBeVisible()
        await expect(row, `${cell}: the match row is the filled link`).toHaveClass(/(^|\s)rdl-primary(\s|$)/)
        await page.mouse.move(2, 2)
        const root = row.locator('.tor-eid')
        const rest = await expectPrefix(root, '--color-text-secondary', `${cell} (c) the match row at rest`)
        if (theme === 'light') expect(rest.ratio!, `${cell} (c): light about 5.94 at rest`).toBeCloseTo(5.94, 1)
        if (theme === 'dark') expect(rest.ratio!, `${cell} (c): dark about 7.11 at rest`).toBeCloseTo(7.11, 1)
        await expectTailPrimary(root, `${cell} (c) the match row`)
        // THE KIND BADGE (fix-contrast-sites-3): the accent ink at rest on the row's rest fill (dark about 4.90), at AA;
        // axe over the section fires on nothing
        const badge = row.locator('.rdl-kind')
        const readBadge = () =>
          badge.evaluate((el) => {
            const t = (window as unknown as { __eid: PageTools }).__eid
            const p = t.pair(el)
            return { colorRaw: p.colorRaw, ratio: p.ratio, note: p.note, intent: t.tokenColor('--color-intent-primary-text'), active: t.tokenColor('--color-nav-item-text-active') }
          })
        const badgeRest = await readBadge()
        console.log(`eid-prefix ${cell} (c): the kind badge at rest reads ${badgeRest.colorRaw} (the accent ink ${badgeRest.intent}); it measures ${badgeRest.ratio ?? 'UNMEASURED'}:1`)
        expect(badgeRest.ratio, `${cell} (c): the badge at rest ${badgeRest.note}`).not.toBeNull()
        expect(badgeRest.colorRaw, `${cell} (c): the kind badge reads the ACCENT ink at rest`).toBe(badgeRest.intent)
        expect(badgeRest.ratio!, `${cell} (c): the badge at rest measures at least 4.5:1 (${badgeRest.ratio}:1)`).toBeGreaterThanOrEqual(AA)
        if (theme === 'dark') expect(badgeRest.ratio!, `${cell} (c): dark about 4.90 at rest`).toBeCloseTo(4.9, 1)
        if (theme === 'light') expect(badgeRest.ratio!, `${cell} (c): light about 5.35 at rest`).toBeCloseTo(5.35, 1)
        expect(await firesOn(page, '.rdl'), `${cell} (c): axe ${RULE} fires on the section at rest`).toEqual([])
        const shot = test.info().outputPath(`c-match-row-${theme}-${width}.png`)
        await shotBox(page, (await page.getByTestId('result-defect-links').first().boundingBox())!, shot)
        console.log(`shot ${cell} (c): ${shot}`)
        if (finePointer(width)) {
          const box = await row.boundingBox()
          await page.mouse.move(box!.x + box!.width / 2, box!.y + box!.height / 2, { steps: 4 })
          expect(await row.evaluate((el) => el.matches(':hover')), `${cell}: the pointer rests on the match row`).toBe(true)
          const hovered = await expectPrefix(root, '--color-text-secondary', `${cell} (c) the match row under the pointer`)
          if (theme === 'light') expect(hovered.ratio!, `${cell} (c): light about 5.50 under the pointer`).toBeCloseTo(5.50, 1)
          if (theme === 'dark') expect(hovered.ratio!, `${cell} (c): dark about 6.12 under the pointer`).toBeCloseTo(6.12, 1)
          // THE KIND BADGE under the pointer (fix-contrast-sites-3): the nav active ink on the stacked washes (dark
          // about 5.04; the accent ink read 4.27 there) — the same teal-700 in light (4.97:1, no pixel moves); axe
          // over the section fires on nothing (it fired on .rdl-kind in dark, about 4.24:1)
          const firedHover = await firesOn(page, '.rdl')
          const badgeHover = await readBadge()
          console.log(`eid-prefix ${cell} (c): the kind badge under the pointer reads ${badgeHover.colorRaw} (the nav active ink ${badgeHover.active}); it measures ${badgeHover.ratio ?? 'UNMEASURED'}:1; axe fires on ${JSON.stringify(firedHover.map((n) => n.el))}`)
          expect(firedHover, `${cell} (c): axe ${RULE} fires on the section under the pointer (the badge read the accent ink: 4.24:1 dark)`).toEqual([])
          expect(badgeHover.ratio, `${cell} (c): the badge under the pointer ${badgeHover.note}`).not.toBeNull()
          expect(badgeHover.colorRaw, `${cell} (c): the kind badge reads the NAV ACTIVE ink under the pointer`).toBe(badgeHover.active)
          expect(badgeHover.ratio!, `${cell} (c): the badge under the pointer measures at least 4.5:1 (${badgeHover.ratio}:1)`).toBeGreaterThanOrEqual(AA)
          if (theme === 'dark') expect(badgeHover.ratio!, `${cell} (c): dark about 5.04 under the pointer`).toBeCloseTo(5.04, 1)
          if (theme === 'light') expect(badgeHover.ratio!, `${cell} (c): light about 4.97 under the pointer (unchanged)`).toBeCloseTo(4.97, 1)
          await page.mouse.move(2, 2)
        } else {
          console.log(`eid-prefix ${cell} (c): no hover on a coarse pointer (the rest pair is this cell's)`)
        }
        clean(`${cell} (c): zero failed fetches`)
      })

      test("(d): the Defects tab's row reads the muted token at rest, the secondary token on hover, on keyboard focus and on select", async ({ page, clean }) => {
        test.setTimeout(90_000)
        const world = await fixture()
        await openTab(page, world, MATCHED_RESULT, 'detail-tab-defects', theme, cell)
        const row = page.locator(`[data-testid="result-defects-row-${world.defect}"]`)
        await expect(row, `${cell}: the matched defect's row on the Defects tab`).toBeVisible()
        const root = row.locator('.tor-eid')
        await page.mouse.move(2, 2)
        await expect(row, `${cell}: nothing selected at rest`).not.toHaveClass(/(^|\s)sel(\s|$)/)
        await expectPrefix(root, '--color-text-muted', `${cell} (d) the row at rest`)
        const states: string[] = ['rest: muted']
        if (finePointer(width)) {
          const box = await row.boundingBox()
          await page.mouse.move(box!.x + box!.width / 2, box!.y + box!.height / 2, { steps: 4 })
          expect(await row.evaluate((el) => el.matches(':hover')), `${cell}: the pointer rests on the row`).toBe(true)
          await expectPrefix(root, '--color-text-secondary', `${cell} (d) the row hovered`)
          states.push('hover: secondary')
          await page.mouse.move(2, 2)
        }
        // the keyboard's focus: Tab lands on the row from the element before it
        await row.focus()
        await page.keyboard.press('Shift+Tab')
        await page.keyboard.press('Tab')
        expect(await row.evaluate((el) => document.activeElement === el), `${cell}: the keyboard focus lands on the row`).toBe(true)
        expect(await row.evaluate((el) => el.matches(':focus-visible')), `${cell}: the row is focus-visible`).toBe(true)
        expect(await row.evaluate((el) => el.matches(':hover')), `${cell}: the pointer stands off the focused row`).toBe(false)
        await expectPrefix(root, '--color-text-secondary', `${cell} (d) the row keyboard-focused`)
        states.push('focus: secondary')
        const shotFocus = test.info().outputPath(`d-tab-focus-${theme}-${width}.png`)
        await shotBox(page, (await row.locator('xpath=ancestor::ul[1]').first().boundingBox())!, shotFocus)
        // the select: the row expands (a click's focus is no focus-visible)
        await row.click()
        await expect(row, `${cell}: the row is selected (expanded)`).toHaveClass(/(^|\s)sel(\s|$)/)
        await page.mouse.move(2, 2)
        expect(await row.evaluate((el) => el.matches(':hover')), `${cell}: the pointer stands off the selected row (its own fill alone)`).toBe(false)
        const selected = await expectPrefix(root, '--color-text-secondary', `${cell} (d) the row selected`)
        if (theme === 'light') expect(selected.ratio!, `${cell} (d): light about 6.69 selected`).toBeCloseTo(6.69, 1)
        if (theme === 'dark') expect(selected.ratio!, `${cell} (d): dark about 7.75 selected`).toBeCloseTo(7.75, 1)
        states.push('select: secondary')
        const shot = test.info().outputPath(`d-tab-selected-${theme}-${width}.png`)
        await shotBox(page, (await row.locator('xpath=ancestor::ul[1]').first().boundingBox())!, shot)
        console.log(`shot ${cell} (d): ${shotFocus} ; ${shot}`)
        console.log(`eid-prefix ${cell} (d): ${states.join(' | ')}`)
        clean(`${cell} (d): zero failed fetches`)
      })

      if (finePointer(width)) {
        test("(e): the History base row's defect chip under the pointer reads the secondary token at AA on its own ground, the pixel beside; its tail the primary tier hovered and pressed (at AA); its padding the grammar's 0 5px", async ({ page, clean }) => {
          test.setTimeout(90_000)
          const world = await fixture()
          await openTab(page, world, MATCHED_RESULT, 'detail-tab-history', theme, cell)
          const base = page.locator(`li.tor-row-on[data-testid="history-run-${world.run}"]`)
          await expect(base, `${cell}: the current run's row, banded`).toBeVisible()
          const chip = base.locator(`[data-testid="entity-id-defect-${world.defect}"]`)
          await expect(chip, `${cell}: the base row carries the matched defect's chip`).toBeVisible()
          await expect(chip, `${cell}: the chip is the interactive chip`).toHaveClass(/(^|\s)tor-eid-chip(\s|$)/)
          // THE BOX (fix-contrast-sites-3): the interactive chip's padding is the grammar's, `0 5px` — the
          // interactive reset's `padding: 0` outranked the chip rule's by source order at the tip (it computed `0px`)
          const padding = await chip.evaluate((el) => getComputedStyle(el).padding)
          console.log(`eid-prefix ${cell} (e): the chip's computed padding ${padding}`)
          expect(padding, `${cell} (e): the chip's computed padding is the grammar's box`).toBe('0px 5px')
          await page.mouse.move(2, 2)
          await expectPrefix(chip, '--color-text-muted', `${cell} (e) the chip at rest`)
          // UNDER THE POINTER (read at once: the card mode previews after
          // 300 ms; its panel opens BESIDE the chip, never over it)
          const box = await chip.boundingBox()
          const rowBox = await base.boundingBox()
          await page.mouse.move(box!.x + box!.width / 2, box!.y + box!.height / 2, { steps: 3 })
          expect(await chip.evaluate((el) => el.matches(':hover')), `${cell}: the pointer rests on the chip`).toBe(true)
          // the hovered row, cropped at once (a crop needs no stability wait)
          const shot = test.info().outputPath(`e-history-chip-${theme}-${width}.png`)
          await shotBox(page, rowBox!, shot)
          const hovered = await expectPrefix(chip, '--color-text-secondary', `${cell} (e) the chip under the pointer`)
          if (theme === 'dark') expect(hovered.ratio!, `${cell} (e): dark about 5.62 (the ground repainted reads 3.86)`).toBeCloseTo(5.62, 1)
          if (theme === 'light') expect(hovered.ratio!, `${cell} (e): light about 6.07`).toBeCloseTo(6.07, 1)
          // THE TAIL on the chip's own fill (fix-contrast-sites-3): the primary tier at AA (it read the link colour:
          // 4.56:1 light and 4.81:1 dark here)
          const tailHovered = await expectTailOnFill(chip, `${cell} (e) the chip's tail under the pointer`)
          if (theme === 'dark') expect(tailHovered.ratio!, `${cell} (e): dark about 8.71`).toBeCloseTo(8.71, 1)
          if (theme === 'light') expect(tailHovered.ratio!, `${cell} (e): light about 12.31`).toBeCloseTo(12.31, 1)
          // THE CHIP'S OWN LAYERS: the opaque ground under the gradient tint
          const chipLayers = hovered.chain.find((c) => c.startsWith('<button'))
          expect(chipLayers, `${cell} (e): the chip paints an opaque ground and its tint (${hovered.chain.join(' < ')})`).toMatch(/^<button[^>]*> rgb\(\d+, \d+, \d+\) \+ /)
          // THE PIXEL: the chip's dominant color while the pointer rests on it
          // (the ink was read hovered, above: the prefix's colorRaw)
          const px = await dominantColor(page, box!)
          // PRESSED (fix-contrast-sites-3): the button down, the tail read BEFORE the release (a pressed chip is
          // hovered too; it read the link colour here, 4.29:1 light and 4.15:1 dark: under AA)
          await page.mouse.down()
          await page.waitForTimeout(120)
          expect(await chip.evaluate((el) => el.matches(':active')), `${cell} (e): the chip is pressed`).toBe(true)
          const tailPressed = await expectTailOnFill(chip, `${cell} (e) the chip's tail pressed`)
          if (theme === 'dark') expect(tailPressed.ratio!, `${cell} (e): dark about 7.52 pressed`).toBeCloseTo(7.52, 1)
          if (theme === 'light') expect(tailPressed.ratio!, `${cell} (e): light about 11.58 pressed`).toBeCloseTo(11.58, 1)
          const shotPressed = test.info().outputPath(`e-history-chip-pressed-${theme}-${width}.png`)
          await shotBox(page, rowBox!, shotPressed)
          await page.mouse.up()
          // the release was a click: the chip's card pins; close it, the pointer off
          await page.keyboard.press('Escape')
          await page.mouse.move(2, 2)
          await page.waitForTimeout(500)
          const pixelRatio = await page.evaluate(
            ({ color, ink }) => {
              const t = (window as unknown as { __eid: PageTools }).__eid
              const a = t.parse(color)
              const b = t.parse(ink)
              return a && b ? Math.round(t.ratio(a, b) * 100) / 100 : null
            },
            { color: px, ink: hovered.colorRaw },
          )
          console.log(`eid-prefix ${cell} (e): the chip's pixel ${px || '(no dominant color)'} under the hovered prefix ${hovered.colorRaw} reads ${pixelRatio ?? 'UNMEASURED'}:1 (the compositing: ${hovered.ratio}:1)`)
          expect(pixelRatio, `${cell} (e): the prefix over the chip's own pixel measures (${px || 'no dominant color in the crop'})`).not.toBeNull()
          expect(pixelRatio!, `${cell} (e): the prefix over the chip's own pixel at least 4.5:1`).toBeGreaterThanOrEqual(AA)
          expect(Math.abs(pixelRatio! - hovered.ratio!), `${cell} (e): the compositing and the pixel agree to a sixth (${hovered.ratio} vs ${pixelRatio})`).toBeLessThanOrEqual(0.17)
          console.log(`shot ${cell} (e): ${shot} ; ${shotPressed}`)
          clean(`${cell} (e): zero failed fetches`)
        })

        // ── fix-narrow-tier-overflow ───────────────────────────────────────
        test("(f) P5.2: every interactive id computes the id grammar's face (the --tor-font-mono family at 12 px, line 12): the History chip, the styleguide's copy chip and its text-mode copy, their boxes 107 by 18, 122 by 18 and 95 by 12; the plain id beside them the control; the link mode the same", async ({ page, clean }) => {
          test.setTimeout(90_000)
          const world = await fixture()
          await page.evaluate(() => document.fonts.ready)
          const readFace = (loc: Locator) =>
            loc.evaluate((el) => {
              const t = (window as unknown as { __eidExtra: EidExtraTools }).__eidExtra
              const r = el.getBoundingClientRect()
              return { ...t.face(el)!, box: [Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10] as [number, number], mono: t.tokenFont('--tor-font-mono'), min: t.tokenSize('--tor-text-min') }
            })
          const expectGrammarFace = async (loc: Locator, where: string, box: [number, number]) => {
            const f = await readFace(loc)
            console.log(`eid-prefix ${cell} (f): ${where}: ${f.family} ${f.size} / line ${f.lineHeight}, box ${f.box.join(' by ')} (the grammar's: ${f.mono} ${f.min})`)
            expect(f.family, `${where}: computes the --tor-font-mono family`).toBe(f.mono)
            // the browser quotes a family name with a space: `"JetBrains Mono", ui-monospace, …`
            expect(f.family.replace(/^["']/, '').startsWith('JetBrains Mono'), `${where}: the family's first face is JetBrains Mono`).toBe(true)
            expect(f.size, `${where}: computes --tor-text-min (12px)`).toBe(f.min)
            expect(f.min, 'the size token reads 12px on this page').toBe('12px')
            expect(f.lineHeight, `${where}: line 1 of the 12px size`).toBe('12px')
            expect(f.box, `${where}: the box`).toEqual(box)
          }
          // THE HISTORY TAB: the interactive chip (the button mode, chip variant) and the plain run id in the head (the control)
          await openTab(page, world, MATCHED_RESULT, 'detail-tab-history', theme, cell)
          const base = page.locator(`li.tor-row-on[data-testid="history-run-${world.run}"]`)
          const chip = base.locator(`[data-testid="entity-id-defect-${world.defect}"]`)
          await expect(chip, `${cell} (f): the History chip`).toHaveClass(/(^|\s)tor-eid-btn(\s|$)/)
          await expectGrammarFace(chip, 'the History chip', [107, 18])
          await expectGrammarFace(page.locator('.rp-sub span.tor-eid:not(.tor-eid-btn):not(.tor-eid-link)').first(), 'the plain run id beside it (the control)', [80, 12])
          // THE STYLEGUIDE: the copy chip, its text-mode copy, the link mode, the plain id (the control)
          await page.goto('/_styleguide?s=TorEntityId')
          await page.getByTestId('styleguide').waitFor({ state: 'visible' })
          await expect(page.locator('html'), `${cell} (f): the theme on the styleguide`).toHaveAttribute('data-theme', theme)
          await page.evaluate(() => document.fonts.ready)
          const copyChip = page.locator('[data-testid="styleguide"] button.tor-eid-btn.tor-eid-chip').first()
          const textCopy = page.locator('[data-testid="styleguide"] button.tor-eid-btn:not(.tor-eid-chip)').first()
          await expect(copyChip, `${cell} (f): the styleguide mounts a copy chip`).toBeVisible()
          await expect(textCopy, `${cell} (f): the styleguide mounts a text-mode copy`).toBeVisible()
          await expectGrammarFace(copyChip, "the styleguide's copy chip", [122, 18])
          await expectGrammarFace(textCopy, "the styleguide's text-mode copy", [95, 12])
          await expectGrammarFace(page.locator('[data-testid="styleguide"] a.tor-eid-link').first(), 'the link mode (the same before and after)', [80, 12])
          await expectGrammarFace(page.locator('[data-testid="styleguide"] span.tor-eid:not(.tor-eid-plain)').first(), 'the plain id (the control)', [80, 12])
          clean(`${cell} (f): zero failed fetches`)
        })

        test('(g) P7.2: a ghost verb\'s own hover keeps the family\'s margin on any ground: the pointer on the cursor row\'s verb reads 7.0 or more (dark about 7.08; the tip 4.5028), light about 10.23; the Milestones page\'s "Show archived" under the pointer reads dark #465050, light #ced4d5', async ({ page, clean }) => {
          test.setTimeout(90_000)
          const world = await fixture()
          await openTab(page, world, PICKER_RESULT, 'detail-tab-defects', theme, cell)
          await page.getByTestId('result-defect-links-attach').first().click()
          await expect(page.locator(PANEL).first(), `${cell} (g): the picker's panel`).toBeVisible()
          await page.getByTestId('result-defect-links-picker-input').fill(WORD)
          const cursor = page.locator(`${PANEL} [role="option"]`).first()
          await expect(cursor, `${cell} (g): the cursor is parked on the candidate`).toHaveClass(/(^|\s)active(\s|$)/)
          await page.evaluate(() => document.fonts.ready)
          const verb = cursor.locator('.rdl-cand-btn')
          expect(verb, `${cell} (g): the verb is the family's`).toHaveClass(/(^|\s)tor-btn(\s|$)/)
          await expect(verb, `${cell} (g): the verb is the family's`).toHaveClass(/(^|\s)ghost(\s|$)/)
          const read = (loc: Locator) =>
            loc.evaluate((el) => {
              const p = (window as unknown as { __eid: PageTools }).__eid.pair(el)
              const surface = (window as unknown as { __eidExtra: EidExtraTools }).__eidExtra.surfaceHex(el)
              return { colorRaw: p.colorRaw, ratio: p.ratio, note: p.note, surface, chain: p.chain.slice(-4), text: (el.textContent ?? '').trim() }
            })
          // AT REST on the keyboard's cursor row (the pointer off it): the control — unchanged by the hover ruling
          const box = (await verb.boundingBox())!
          await page.mouse.move(2, 2)
          const rest = await read(verb)
          console.log(`eid-prefix ${cell} (g): "${rest.text}" at rest on the cursor row: ${rest.colorRaw} over ${rest.surface} reads ${rest.ratio ?? 'UNMEASURED'}:1 over ${rest.chain.join(' < ')}${rest.note ? ` — ${rest.note}` : ''}`)
          expect(rest.ratio, `${cell} (g) at rest: ${rest.note}`).not.toBeNull()
          if (theme === 'dark') expect(rest.ratio!, `${cell} (g): dark about 13.50 at rest (the control)`).toBeCloseTo(13.5, 1)
          if (theme === 'light') expect(rest.ratio!, `${cell} (g): light about 16.38 at rest (the control)`).toBeCloseTo(16.38, 1)
          // THE POINTER ON THE VERB: its own hover on the cursor row's hover wash
          await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 4 })
          expect(await verb.evaluate((el) => el.matches(':hover')), `${cell} (g): the pointer rests on the verb`).toBe(true)
          await expect(cursor, `${cell} (g): the row is still the cursor's`).toHaveClass(/(^|\s)active(\s|$)/)
          const hovered = await read(verb)
          console.log(`eid-prefix ${cell} (g): "${hovered.text}" under the pointer on the cursor row: ${hovered.colorRaw} over ${hovered.surface} reads ${hovered.ratio ?? 'UNMEASURED'}:1 over ${hovered.chain.join(' < ')}${hovered.note ? ` — ${hovered.note}` : ''}`)
          expect(hovered.ratio, `${cell} (g) hovered: ${hovered.note}`).not.toBeNull()
          expect(hovered.ratio!, `${cell} (g): the label under the pointer measures at least 7:1 (the family's margin; the tip's doubled wash read 4.5028 dark)`).toBeGreaterThanOrEqual(7)
          if (theme === 'dark') {
            expect(hovered.ratio!, `${cell} (g): dark about 7.08 under the pointer`).toBeCloseTo(7.08, 1)
            expect(hovered.surface?.toLowerCase(), `${cell} (g): dark — the hovered verb's box is its own ground: #465050`).toBe('#465050')
          }
          if (theme === 'light') expect(hovered.ratio!, `${cell} (g): light about 10.23 under the pointer (unchanged)`).toBeCloseTo(10.23, 1)
          // THE CANVAS GHOST: the Milestones page's "Show archived", under the pointer on the page's canvas
          await page.goto('/projects/demo/milestones')
          await appReady(page)
          await expect(page.locator('html'), `${cell} (g): the theme on the Milestones page`).toHaveAttribute('data-theme', theme)
          const show = page.getByTestId('milestones-show-archived')
          await expect(show, `${cell} (g): "Show archived" stands on the Milestones page`).toBeVisible()
          expect(await show.evaluate((el) => el.getAttribute('aria-pressed')), `${cell} (g): unpressed at rest`).toBe('false')
          await page.mouse.move(2, 2)
          await page.waitForTimeout(150)
          const canvasRest = await read(show)
          const sb = (await show.boundingBox())!
          await page.mouse.move(sb.x + sb.width / 2, sb.y + sb.height / 2, { steps: 4 })
          expect(await show.evaluate((el) => el.matches(':hover')), `${cell} (g): the pointer rests on "Show archived"`).toBe(true)
          const canvasHover = await read(show)
          console.log(`eid-prefix ${cell} (g): "Show archived" on the canvas: at rest ${canvasRest.colorRaw} over ${canvasRest.surface} reads ${canvasRest.ratio ?? 'UNMEASURED'}:1; under the pointer ${canvasHover.colorRaw} over ${canvasHover.surface} reads ${canvasHover.ratio ?? 'UNMEASURED'}:1 over ${canvasHover.chain.join(' < ')}${canvasHover.note ? ` — ${canvasHover.note}` : ''}`)
          expect(canvasHover.ratio, `${cell} (g) canvas hovered: ${canvasHover.note}`).not.toBeNull()
          expect(canvasHover.ratio!, `${cell} (g): "Show archived" under the pointer measures at least 7:1`).toBeGreaterThanOrEqual(7)
          expect(canvasHover.surface?.toLowerCase(), `${cell} (g): "Show archived" under the pointer on the canvas reads its ruled ground`).toBe(theme === 'dark' ? '#465050' : '#ced4d5')
          // at rest the canvas ghost is a live neutral control (refine-control-look, R2): the raised surface, #1b2424 dark,
          // #fcfdfd light (the hover ruling above moves the HOVER alone, and its two grounds stay)
          expect(canvasRest.surface?.toLowerCase(), `${cell} (g): at rest the canvas ghost keeps its rest box`).toBe(theme === 'dark' ? '#1b2424' : '#fcfdfd')
          expect(canvasRest.ratio!, `${cell} (g): at rest the canvas ghost reads the secondary tier`).toBeGreaterThan(4.5)
          await page.mouse.move(2, 2)
          clean(`${cell} (g): zero failed fetches`)
        })
      }
    })
  }
}
