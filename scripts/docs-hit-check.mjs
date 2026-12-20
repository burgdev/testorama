#!/usr/bin/env node
/**
 * docs-hit-check.mjs — the docs hit-area check (openspec
 * fix-docs-copy-button-floor): every Copy button of the BUILT docs site
 * takes a tap over a hit area at least 44 by 44 pixels under a coarse
 * pointer, at the default root font size and at a 14 px root, and a fine
 * pointer gets nothing.
 *
 * The set: the landing (the quick-start band's three Copy buttons), one
 * handbook page with code blocks (`/quick-start/`) and one API operation
 * page (the first route under `/api/` in byte order that is neither a
 * dated version directory nor the entry page); at 390 × 844 and 1440 ×
 * 844. A button with no box (a hidden tab item) is counted, not judged.
 *
 * The legs:
 *  - COARSE, the default root: `hasTouch: true` (`isMobile` at 390). Per
 *    rendered button THE SWEEP JUDGES: `document.elementFromPoint` is
 *    stepped outward from the centre (0.5 px) while it resolves to the
 *    button or inside it, and the reach is read TO THE FIRST MISS (never
 *    to the last hit: a 44.0 px band whose edge falls on a sample reads
 *    21.5 as its last hit) — 22 px or farther on every side. The eight
 *    points of the centred 44 px square (the edge midpoints and the
 *    corners, 1 px inside) must land on the button. THE TAP WITNESSES: a
 *    real `touchscreen.tap` on those eight points, its target recorded by
 *    a capture-phase listener that stops the event (no copy, wrap or
 *    expand fires); Chromium's touch adjustment pulls a near-miss onto a
 *    clickable target (today's band copies from 9 px outside its box), so
 *    a tap alone would pass the defect — it witnesses, never judges.
 *  - FINE, the default root: the same pages; each box equals the coarse
 *    leg's (no box grew) and `::before` reads `none` (no band exists).
 *  - COARSE, a 14 px ROOT (a second browser started with
 *    `--blink-settings=defaultFontSize=14`, Blink's own setting — the one
 *    a reader's font-size preference changes): the two code-block pages
 *    at 390; the landing is px throughout and is not re-judged.
 * The tier and the root are READ in every context (`matchMedia`, the
 * computed root font size): a context whose tier or root is not the one
 * asked is a harness fault, as is a page of the set with no rendered
 * button (no vacuous pass) and a button a scroll container's edge would
 * cut (each is centred in its scrollers and the viewport first). The
 * theme's code-block buttons are client-only and mount after hydration
 * group by group: each page is read once the hydration signal has fired and its button list has settled.
 *
 * Usage:
 *   node scripts/docs-hit-check.mjs [--pages /,/quick-start/]
 *     [--widths 390,1440] [--base <url>] [--json <file>] [--quiet]
 *   (through the recipe: `just docs hit-check <flags>`)
 *
 * Exit: 0 every judged button meets the floor and no fine pointer wears
 * a band; 1 a button is red (one line per red naming the page, the width,
 * the button and the measured hit area, a summary either way); 2 a
 * harness fault (no build, a stale build, no Playwright under
 * `web/node_modules`, a false tier or root, a page without a rendered
 * button, a page that never signals hydration, a scroller's edge over a square), every load judged.
 *
 * Playwright resolves from web/node_modules (the docs-mobile-check.mjs
 * import pattern): this check installs nothing. Without `--base` the
 * server is this script's own: the built tree on a free LOOPBACK port
 * under the site's base URL (never the demo's port nor the review's),
 * closed on every exit path — nothing is left listening.
 */
import { existsSync, mkdirSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { dirname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO = resolve(join(dirname(fileURLToPath(import.meta.url)), '..'))
const BUILD = join(REPO, 'docs-site', 'build')
const CONFIG = join(REPO, 'docs-site', 'docusaurus.config.ts')
const API_SIDEBAR = join(REPO, 'docs-site', 'api', 'sidebar.ts')
const LANDING = '/'
const HANDBOOK = '/quick-start/'
const PHONE_HEIGHT = 844 // the height this change's numbers were read at
const FORBIDDEN_PORTS = new Set([8670, 49231]) // the demo's port, the review's: a free port is asked again
const SMALL_ROOT = 14 // px: the second coarse pass's root font size
const DEFAULT_ROOT = 16 // px: the browser default the default-root legs ask for (the manifest names it)
const HYDRATION_SIGNAL_TIMEOUT = 5_000 // ms: the signal's bound — the built runtime fires it well inside a second of load (the record read the last button group at 257 ms); a page that never signals is a harness fault, never a partially-judged list
const STEP = 0.5 // the sweeps' step
const FLOOR_REACH = 22 // px from the centre on every side: 44 through the centre
const SQUARE_POINTS = [['top', 0, -21], ['bottom', 0, 21], ['left', -21, 0], ['right', 21, 0], ['top left', -21, -21], ['top right', 21, -21], ['bottom left', -21, 21], ['bottom right', 21, 21]]

// ── arguments ─────────────────────────────────────────────────────────────
const argv = process.argv.slice(2)
const flag = (name) => argv.includes(`--${name}`)
const opt = (name, dflt) => {
  const i = argv.indexOf(`--${name}`)
  if (i < 0) return dflt
  const v = argv[i + 1]
  if (v === undefined || v.startsWith('--')) usageExit(`--${name} needs a value`)
  return v
}
function usageExit(msg) {
  if (msg) console.error(`docs-hit-check: ${msg}`)
  console.error('usage: docs-hit-check.mjs [--pages /,/quick-start/] [--widths 390,1440] [--base <url>] [--json <file>] [--quiet]')
  process.exit(2)
}
if (flag('help') || flag('h')) usageExit()
const QUIET = flag('quiet')
const WIDE = opt('widths', '390,1440').split(',').map((w) => Number(w.trim()))
if (WIDE.some((w) => !Number.isInteger(w) || w < 320 || w > 3840)) usageExit('--widths: integers from 320 to 3840')
const PAGES = opt('pages', '').split(',').map((p) => p.trim()).filter(Boolean)
const BASE = opt('base', '').replace(/\/$/, '')
const JSON_OUT = opt('json', '')
const say = (line) => {
  if (!QUIET) console.log(line)
}

// ── the build and the site's base URL ─────────────────────────────────────
function baseUrl() {
  const m = readFileSync(CONFIG, 'utf8').match(/^\s*baseUrl:\s*'([^']+)'/m)
  if (!m) usageExit(`cannot read baseUrl from ${relative(REPO, CONFIG)}`)
  return m[1].startsWith('/') ? m[1] : `/${m[1]}`
}

function newest(paths) {
  let newestMs = 0
  const walk = (p) => {
    const st = statSync(p)
    if (st.isDirectory()) for (const name of readdirSync(p)) walk(join(p, name))
    else if (st.mtimeMs > newestMs) newestMs = st.mtimeMs
  }
  for (const p of paths) if (existsSync(p)) walk(p)
  return newestMs
}

let SITE = BASE
let server = null
if (!BASE) {
  const index = join(BUILD, 'index.html')
  if (!existsSync(index)) {
    console.error(`docs-hit-check: no built site at ${relative(REPO, BUILD)} — run \`just docs build\` first`)
    process.exit(2)
  }
  const stale = newest([join(REPO, 'docs-site', 'src'), CONFIG])
  if (stale > statSync(index).mtimeMs) {
    console.error(`docs-hit-check: ${relative(REPO, BUILD)} is older than docs-site/src or docusaurus.config.ts — run \`just docs build\` first (a stale build proves the wrong tree)`)
    process.exit(2)
  }
}

// ── the routes ────────────────────────────────────────────────────────────
/** The first API operation page in BYTE order: a directory of the built
 * `api/` tree with an `index.html`, neither a dated version directory
 * (`2026-11-09`) nor the entry page (the generated sidebar's first doc —
 * a filesystem's own listing order is no order, the listing is sorted). */
function apiOperationRoute() {
  const dir = join(BUILD, 'api')
  if (!existsSync(dir)) return null
  let entry = null
  if (existsSync(API_SIDEBAR)) {
    const m = readFileSync(API_SIDEBAR, 'utf8').match(/type:\s*["']doc["'][\s\S]{0,40}?id:\s*["']([^"']+)["']/)
    if (m) entry = m[1]
  }
  const names = readdirSync(dir)
    .filter((name) => !/^\d{4}-\d{2}-\d{2}$/.test(name) && name !== entry && existsSync(join(dir, name, 'index.html')))
    .sort((a, b) => Buffer.compare(Buffer.from(a, 'utf8'), Buffer.from(b, 'utf8')))
  return names.length ? `/api/${names[0]}/` : null
}

const API_ROUTE = PAGES.length ? null : apiOperationRoute()
const routeSet = () => {
  if (PAGES.length) return PAGES.map((p) => (p.endsWith('/') || p === '/' ? p : `${p}/`))
  return [LANDING, HANDBOOK, API_ROUTE].filter(Boolean)
}
const selectorFor = (route) => (route === LANDING ? '[class*="proofCopy"]' : '.theme-code-block button.clean-btn')
const slug = (route) => (route === '/' ? 'index' : route.replace(/^\/|\/$/g, '').replaceAll('/', '-'))

// ── the static server (loopback; the site's base URL; a free port that is never the demo's nor the review's) ──
const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.xml': 'application/xml; charset=utf-8',
  '.txt': 'text/plain; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.gif': 'image/gif',
  '.webp': 'image/webp',
  '.ico': 'image/x-icon',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.map': 'application/json',
  '.webmanifest': 'application/manifest+json',
}
async function startServer(base) {
  for (let attempt = 0; attempt < 8; attempt++) {
    const s = createServer((req, res) => {
      const url = new URL(req.url, 'http://127.0.0.1')
      let pathname
      try {
        pathname = decodeURIComponent(url.pathname)
      } catch {
        res.writeHead(400).end('bad request')
        return
      }
      if (pathname === base.slice(0, -1)) {
        res.writeHead(301, { Location: base }).end()
        return
      }
      if (!pathname.startsWith(base)) {
        res.writeHead(404).end('not found')
        return
      }
      let file = join(BUILD, pathname.slice(base.length))
      if (!file.startsWith(BUILD)) {
        res.writeHead(403).end('forbidden')
        return
      }
      if (existsSync(file) && statSync(file).isDirectory()) file = join(file, 'index.html')
      if (!existsSync(file) || statSync(file).isDirectory()) {
        // a missing route: the NotFound page with a 404, as the deployed site answers it
        res.writeHead(404, { 'Content-Type': MIME['.html'] })
        res.end(existsSync(join(BUILD, '404.html')) ? readFileSync(join(BUILD, '404.html')) : 'not found')
        return
      }
      res.writeHead(200, { 'Content-Type': MIME[file.slice(file.lastIndexOf('.')).toLowerCase()] ?? 'application/octet-stream' })
      res.end(readFileSync(file))
    })
    const listening = await new Promise((resolveStart, reject) => {
      s.once('error', reject)
      s.listen(0, '127.0.0.1', () => resolveStart(s.address().port))
    }).catch((err) => ({ err }))
    if (typeof listening === 'object') throw listening.err
    if (FORBIDDEN_PORTS.has(listening)) {
      await new Promise((r) => s.close(r))
      continue
    }
    say(`docs-hit-check: serving ${relative(REPO, BUILD)} on 127.0.0.1:${listening} (pid ${process.pid})`)
    return s
  }
  usageExit('no free loopback port outside the reserved ones')
}

// ── in the page ───────────────────────────────────────────────────────────
// The tap witness's listener: every pointer, touch, mouse and click event
// is recorded and STOPPED at document's capture phase, before the page's
// own handlers (React's delegation at the root container) can act: no copy,
// wrap or expand fires, and the page stays as loaded.
const TAP_LISTENER = () => {
  window.__taps = [] // the events' descriptions
  window.__tapEls = [] // the events' targets, kept as elements: the page answers whether one lies inside a button
  const d = (el) => {
    if (!el) return 'nothing'
    let cls = ''
    if (typeof el.className === 'string') cls = el.className.trim().split(/\s+/).filter(Boolean).slice(0, 3).join('.')
    else if (el.className && el.className.baseVal) cls = el.className.baseVal.trim().split(/\s+/)[0]
    return el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') + (cls ? '.' + cls : '')
  }
  for (const type of ['pointerdown', 'touchstart', 'mousedown', 'touchend', 'mouseup', 'click']) {
    document.addEventListener(type, (e) => {
      window.__taps.push(`${type}→${d(e.target)}`)
      window.__tapEls.push({ type, el: e.target })
      e.stopPropagation()
    }, true)
  }
}

const ENV = () => ({
  coarse: matchMedia('(pointer: coarse)').matches,
  fine: matchMedia('(pointer: fine)').matches,
  hoverNone: matchMedia('(hover: none)').matches,
  rootFontSize: getComputedStyle(document.documentElement).fontSize,
  theme: document.documentElement.getAttribute('data-theme'),
  innerWidth: window.innerWidth,
  innerHeight: window.innerHeight,
  scrollWidth: document.documentElement.scrollWidth,
  docHeight: document.documentElement.scrollHeight,
})

const BUTTONS = (sel) => [...document.querySelectorAll(sel)].map((b, i) => ({ index: i, rendered: b.getBoundingClientRect().width > 0 }))

/** The theme's code-block buttons are client-only: they mount after hydration, group
 * by group — possibly in more than one commit — so a list read too early shifts every
 * index after it. THE GATE IS THE RUNTIME'S OWN FACT (fix-test-mechanics-batch-10,
 * item 4): the page's button list is read only once the built runtime's hydration
 * signal has fired (`data-has-hydrated="true"` on the html element) — the list's
 * completeness a fact rather than a timing; a page that never signals is a harness
 * fault (exit 2), never a partially-judged list. The two-read stability loop below
 * stays as the belt (a cheap second guard against a late DOM settle inside the
 * hydrated page — a font, a lazy group) and is never the gate. A page that never
 * signalled returns the SENTINEL (`null`, fix-test-mechanics-batch-11, item 3): the
 * list was NOT read, and both judges return on it before the vacuous-pass fault —
 * one fault per load, the settle's own line naming the leg, the selector and the
 * bound; a page that signalled and holds no rendered button keeps that fault (that
 * list WAS read). */
async function settle(page, sel, load) {
  try {
    await page.waitForSelector('html[data-has-hydrated="true"]', { timeout: HYDRATION_SIGNAL_TIMEOUT })
  } catch {
    fault(`${where(load)}: the page never signalled hydration (no data-has-hydrated="true" on the html element within ${HYDRATION_SIGNAL_TIMEOUT} ms) — the button list is not read on an unhydrated page`)
    return null // the sentinel: the list was NOT read
  }
  let prev = null
  for (let i = 0; i < 24; i++) {
    const now = await page.evaluate(BUTTONS, sel)
    const key = JSON.stringify(now)
    if (key === prev && now.length > 0) return now
    prev = key
    await page.waitForTimeout(250)
  }
  return prev ? JSON.parse(prev) : []
}

/** One rendered button, centred in its scrollers and in the viewport, then
 * measured: its box, the four sweeps read to the first miss, the centred 44
 * square's eight points, `::before`, and the scroll containers whose edge
 * would cut the square. */
const PROBE = ([sel, index]) => {
  const r1 = (n) => Math.round(n * 2) / 2
  const desc = (el) => {
    if (!el) return 'nothing'
    let cls = ''
    if (typeof el.className === 'string') cls = el.className.trim().split(/\s+/).filter(Boolean).slice(0, 3).join('.')
    else if (el.className && el.className.baseVal) cls = el.className.baseVal.trim().split(/\s+/)[0]
    return el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') + (cls ? '.' + cls : '')
  }
  const btn = document.querySelectorAll(sel)[index]
  if (!btn) return { error: `no button #${index} for ${sel}` }
  // (d) NO CLIPPING: every scroll container above the button scrolls it to its middle, then the viewport
  const scrollers = []
  for (let a = btn.parentElement; a && a !== document.body; a = a.parentElement) {
    const s = getComputedStyle(a)
    if ((/(auto|scroll)/.test(s.overflowY) && a.scrollHeight > a.clientHeight + 1) || (/(auto|scroll)/.test(s.overflowX) && a.scrollWidth > a.clientWidth + 1)) scrollers.push(a)
  }
  for (const a of scrollers) {
    const ar = a.getBoundingClientRect()
    const br = btn.getBoundingClientRect()
    a.scrollTop += br.top + br.height / 2 - (ar.top + ar.height / 2)
    a.scrollLeft += br.left + br.width / 2 - (ar.left + ar.width / 2)
  }
  const b0 = btn.getBoundingClientRect()
  window.scrollBy(0, b0.top + b0.height / 2 - window.innerHeight / 2)
  const r = btn.getBoundingClientRect()
  const cx = r.left + r.width / 2
  const cy = r.top + r.height / 2
  const lands = (x, y) => {
    if (x < 0 || y < 0 || x >= window.innerWidth || y >= window.innerHeight) return { ok: false, el: 'the viewport' }
    const el = document.elementFromPoint(x, y)
    return { ok: el === btn || btn.contains(el), el: desc(el) }
  }
  // THE SWEEP JUDGES: the reach is the distance to the FIRST point that misses
  const sweep = (dx, dy) => {
    for (let k = 1; k <= 160; k++) {
      const p = lands(cx + dx * k * 0.5, cy + dy * k * 0.5)
      if (!p.ok) return { firstMiss: r1(k * 0.5), el: p.el }
    }
    return { firstMiss: 80, el: 'the sweep cap' }
  }
  const reach = { up: sweep(0, -1), down: sweep(0, 1), left: sweep(-1, 0), right: sweep(1, 0) }
  const square = {}
  for (const [name, dx, dy] of [['top', 0, -21], ['bottom', 0, 21], ['left', -21, 0], ['right', 21, 0], ['top left', -21, -21], ['top right', 21, -21], ['bottom left', -21, 21], ['bottom right', 21, 21]]) {
    square[name] = lands(cx + dx, cy + dy)
  }
  // the square is 44 around the centre: the centre must sit 23 px or farther inside the viewport and every scroll container's visible box
  const clipFaults = []
  const margins = (outer) => ({ top: cy - outer.top, bottom: outer.bottom - cy, left: cx - outer.left, right: outer.right - cx })
  const vm = margins({ top: 0, left: 0, right: window.innerWidth, bottom: window.innerHeight })
  if (Object.values(vm).some((m) => m < 23)) clipFaults.push(`the viewport (${JSON.stringify(vm)})`)
  for (const a of scrollers) {
    const m = margins(a.getBoundingClientRect())
    if (Object.values(m).some((x) => x < 23)) clipFaults.push(`${desc(a)} (${JSON.stringify(m)})`)
  }
  const bcs = getComputedStyle(btn, '::before')
  return {
    index,
    desc: desc(btn),
    title: btn.getAttribute('title'),
    ariaLabel: btn.getAttribute('aria-label'),
    text: (btn.textContent ?? '').trim().slice(0, 20),
    box: [r1(r.width), r1(r.height)],
    centre: [r1(cx), r1(cy)],
    reach,
    square,
    clipFaults,
    beforeContent: bcs.content,
    opacity: getComputedStyle(btn).opacity,
  }
}

const FINE_PROBE = ([sel, index]) => {
  const r1 = (n) => Math.round(n * 2) / 2
  const btn = document.querySelectorAll(sel)[index]
  if (!btn) return { error: `no button #${index} for ${sel}` }
  const r = btn.getBoundingClientRect()
  return { box: [r1(r.width), r1(r.height)], beforeContent: getComputedStyle(btn, '::before').content }
}

// ── main ──────────────────────────────────────────────────────────────────
const faults = []
const reds = []
const results = []
const fault = (line) => {
  faults.push(line)
  say(`docs-hit-check: harness fault — ${line}`)
}
const name = (row) => `${row.desc}${row.title ? `[title="${row.title}"]` : row.ariaLabel ? `[aria-label="${row.ariaLabel}"]` : ''} #${row.index}`
const where = (load) => `${load.width}px${load.root ? ` root ${load.root}px` : ''} ${load.route}${load.pointer === 'fine' ? ' (fine pointer)' : ''}`

async function judgeCoarse(page, load, sel) {
  const env = await page.evaluate(ENV)
  if (!env.coarse) {
    fault(`${where(load)}: the context reads (pointer: coarse) false — the tier is not the one asked`)
    return { env, rows: [] }
  }
  if (Number.parseFloat(env.rootFontSize) !== (load.root || DEFAULT_ROOT)) {
    fault(`${where(load)}: the root font size reads ${env.rootFontSize}, not the ${(load.root || DEFAULT_ROOT)}px root the leg asks for${load.root ? " — the second browser's setting did not take" : ' — the context\'s default root is not the browser default'}`)
    return { env, rows: [] }
  }
  const all = await settle(page, sel, load)
  if (all === null) return { env, rows: [] } // the sentinel: the settle already faulted, naming the leg — the list was not read
  const rendered = all.filter((b) => b.rendered)
  if (!rendered.length) {
    fault(`${where(load)}: no rendered button for ${sel} — the page has nothing to judge (no vacuous pass)`)
    return { env, rows: [] }
  }
  const rows = []
  for (const b of rendered) {
    const row = await page.evaluate(PROBE, [sel, b.index])
    if (row.error) {
      fault(`${where(load)}: ${row.error}`)
      continue
    }
    if (row.box[0] === 0 || row.box[1] === 0) {
      fault(`${where(load)}: ${sel} #${b.index} had a box at the enumeration and none at the probe — the page changed under the pin`)
      continue
    }
    // THE TAP WITNESSES: the eight points of the centred square, the event's target recorded
    row.taps = []
    for (const [point, dx, dy] of SQUARE_POINTS) {
      await page.evaluate(() => {
        window.__taps = []
        window.__tapEls = []
      })
      await page.touchscreen.tap(row.centre[0] + dx, row.centre[1] + dy)
      await page.waitForTimeout(60)
      // the witness: the pointerdown's target is the button or inside it (a tap's target is often the glyph inside)
      const t = await page.evaluate(([s, i]) => {
        const btn = document.querySelectorAll(s)[i]
        const rec = window.__tapEls.find((x) => x.type === 'pointerdown')
        let target = null
        if (rec && rec.el) {
          let cls = ''
          if (typeof rec.el.className === 'string') cls = rec.el.className.trim().split(/\s+/).filter(Boolean).slice(0, 3).join('.')
          else if (rec.el.className && rec.el.className.baseVal) cls = rec.el.className.baseVal.trim().split(/\s+/)[0]
          target = rec.el.tagName.toLowerCase() + (cls ? '.' + cls : '')
        }
        return { events: window.__taps.slice(), target, inside: !!rec && (rec.el === btn || btn.contains(rec.el)) }
      }, [sel, b.index])
      row.taps.push({ point, target: t.target, events: t.events, ok: t.inside })
    }
    // the verdict
    row.red = []
    const short = ['up', 'down', 'left', 'right'].filter((d) => row.reach[d].firstMiss < FLOOR_REACH)
    // the hit area reported by its last hits (the box, when no band extends it); the judge is the first miss
    const last = (d) => Math.round((row.reach[d].firstMiss - STEP) * 2) / 2
    const w = last('left') + last('right')
    const h = last('up') + last('down')
    row.hit = [w, h]
    if (short.length) {
      const sides = ['up', 'down', 'left', 'right']
      row.red.push(`hit ${w}×${h} (last hits ${sides.map((d) => `${d} ${last(d)}`).join(', ')}; first misses ${sides.map((d) => `${d} ${row.reach[d].firstMiss}`).join(', ')} — under ${FLOOR_REACH} on ${short.join(', ')}) — under the 44 floor: ${short.map((d) => `${d} lands on ${row.reach[d].el}`).join('; ')}`)
    }
    for (const [point] of SQUARE_POINTS) {
      if (!row.square[point].ok) row.red.push(`the square's ${point} lands on ${row.square[point].el}`)
    }
    for (const t of row.taps) {
      if (!t.ok) row.red.push(`a tap on the square's ${t.point} targets ${t.target ?? 'nothing'} — the tap misses`)
    }
    if (row.clipFaults.length) fault(`${where(load)}: ${name(row)}: centred, the 44 square still leaves ${row.clipFaults.join(' and ')} — a scroll container's edge would cut the band (harness fault, never a pass)`)
    for (const line of row.red) {
      reds.push(`${where(load)} ${name(row)}: ${line}`)
      console.log(`${where(load)} ${name(row)}: ${line}`)
    }
    rows.push(row)
  }
  return { env, rows, hidden: all.length - rendered.length }
}

async function judgeFine(page, load, sel, coarseRows) {
  const env = await page.evaluate(ENV)
  if (env.coarse) {
    fault(`${where(load)}: the context reads (pointer: coarse) true — the fine leg is not fine`)
    return { env, rows: [] }
  }
  // the fine legs are all default-root; the same comparison as judgeCoarse's
  // (fix-test-mechanics-batch-10, item 3): every leg asserts the root it asks for
  if (Number.parseFloat(env.rootFontSize) !== (load.root || DEFAULT_ROOT)) {
    fault(`${where(load)}: the root font size reads ${env.rootFontSize}, not the ${(load.root || DEFAULT_ROOT)}px root the leg asks for — the context's default root is not the browser default`)
    return { env, rows: [] }
  }
  const all = await settle(page, sel, load)
  if (all === null) return { env, rows: [] } // the sentinel: the settle already faulted, naming the leg — the list was not read
  const rendered = all.filter((b) => b.rendered)
  if (!rendered.length) {
    fault(`${where(load)}: no rendered button for ${sel} — the page has nothing to judge (no vacuous pass)`)
    return { env, rows: [] }
  }
  const rows = []
  for (const b of rendered) {
    const row = await page.evaluate(FINE_PROBE, [sel, b.index])
    if (row.error) {
      fault(`${where(load)}: ${row.error}`)
      continue
    }
    row.index = b.index
    const coarseRow = coarseRows.find((r) => r.index === b.index)
    row.desc = coarseRow?.desc ?? sel
    row.title = coarseRow?.title ?? null
    row.ariaLabel = coarseRow?.ariaLabel ?? null
    row.red = []
    if (row.beforeContent !== 'none') row.red.push(`wears a band (::before ${row.beforeContent}) — the floor stands on the pointer's media, never on a fine pointer`)
    if (coarseRow && (Math.abs(coarseRow.box[0] - row.box[0]) > 0.05 || Math.abs(coarseRow.box[1] - row.box[1]) > 0.05)) {
      row.red.push(`the box reads ${row.box[0]}×${row.box[1]} here and ${coarseRow.box[0]}×${coarseRow.box[1]} under a coarse pointer — a box grew`)
    }
    for (const line of row.red) {
      reds.push(`${where(load)} ${name(row)}: ${line}`)
      console.log(`${where(load)} ${name(row)}: ${line}`)
    }
    rows.push(row)
  }
  return { env, rows, hidden: all.length - rendered.length }
}

async function loadPage(browser, load) {
  const context = await browser.newContext({
    viewport: { width: load.width, height: PHONE_HEIGHT },
    deviceScaleFactor: 2,
    colorScheme: 'light',
    reducedMotion: 'reduce',
    ...(load.pointer === 'coarse' ? { hasTouch: true, isMobile: load.width < 600 } : {}),
  })
  await context.addInitScript(TAP_LISTENER)
  const page = await context.newPage()
  const url = `${SITE}/${load.route.replace(/^\//, '')}`
  let status = 0
  try {
    const resp = await page.goto(url, { waitUntil: 'load' })
    status = resp?.status() ?? 0
    await page.evaluate(() => document.fonts.ready)
    await page.waitForTimeout(150)
  } catch (err) {
    fault(`${where(load)}: could not be loaded — ${String(err?.message ?? err)}`)
    await context.close()
    return null
  }
  return { context, page, status }
}

async function main() {
  // P4-b (fix-test-mechanics-batch-10, item 4): the static pin beside the
  // behavioural one — a read of THIS script holds the settle's order: the
  // hydration signal's wait precedes the settle's first BUTTONS read. The
  // wait deleted (or moved after the read) reds here on every run, naming
  // the fault: the list's completeness is a fact (the runtime's own signal),
  // never a timing. A re-anchored settle updates this read in the same
  // change — a record of the order, never a ban on rewriting settle.
  //
  // THE NEEDLE IS THE AWAITED STATEMENT AT A LINE'S START
  // (fix-test-mechanics-batch-11, item 3): `search` with the m flag returns
  // the match's index or -1, so the order comparison below is unchanged —
  // and the anchor closes what the call's text alone let through: a wait
  // written WITHOUT its `await` (a floating promise: the read passed and
  // the gate was silently absent — the run then died on the rejection when
  // the page closed), and a COMMENT inside the settle carrying the call's
  // text while the call itself is un-awaited (`//` is not whitespace, so
  // the line does not begin with `await`; the one-token needle passed it).
  // What still refuses, loudly, with the P4-b line: the wait moved after
  // the first read, and a reformat that splits the statement (`await page`
  // then `.waitForSelector` on the next line) — the re-anchor note stands:
  // a rewrite updates the needle in the same change. The plainer pins are
  // refused with their reasons: the script importable behind a main guard
  // would turn the deploy gate into a silent no-op on a wrong guard, and a
  // standing two-commit rig leg is its own change.
  const self = readFileSync(fileURLToPath(import.meta.url), 'utf8')
  {
    const bodyStart = self.indexOf('async function settle(')
    const bodyEnd = self.indexOf('\n}', bodyStart)
    const settleBody = bodyStart >= 0 && bodyEnd > bodyStart ? self.slice(bodyStart, bodyEnd) : ''
    const wait = settleBody.search(/^\s*await page\.waitForSelector\('html\[data-has-hydrated="true"\]'/m)
    const firstRead = settleBody.indexOf('BUTTONS')
    if (!settleBody || wait < 0 || firstRead < 0 || wait > firstRead) {
      console.error('docs-hit-check: the settle no longer waits the hydration signal (data-has-hydrated="true") before its first BUTTONS read — the list\'s completeness is a fact, never a timing (fix-test-mechanics-batch-10, P4-b); restore the wait or update the pin in the same change')
      process.exit(2)
    }
  }
  let chromium
  try {
    ;({ chromium } = await import('../web/node_modules/@playwright/test/index.mjs'))
  } catch {
    console.error('docs-hit-check: Playwright is not installed under web/node_modules — run `just web install`, then `cd web && pnpm exec playwright install chromium`')
    process.exit(2)
  }
  const base = BASE.replace(/\/+$/, '') || null
  if (!base) {
    server = await startServer(baseUrl())
  }
  SITE = base ?? `http://127.0.0.1:${server.address().port}${baseUrl().replace(/\/+$/, '')}`
  const routes = routeSet()
  if (!PAGES.length && !API_ROUTE) fault(`no API operation page under ${relative(REPO, join(BUILD, 'api'))} — the set is incomplete`)
  const codePages = routes.filter((r) => r !== LANDING)
  const t0 = Date.now()
  // the plan: coarse at the default root (all pages, both widths), fine (the same), then the small-root pass (the code-block pages at 390, a second browser)
  const plan = []
  for (const pointer of ['coarse', 'fine']) for (const width of WIDE) for (const route of routes) plan.push({ pointer, width, route, root: 0 })
  say(`docs-hit-check: ${routes.length} pages × ${WIDE.length} widths × 2 pointers + the ${SMALL_ROOT} px pass = ${plan.length + codePages.length} loads against ${SITE}`)
  const browser = await chromium.launch()
  try {
    // sequential: one page at a time (the taps and sweeps are cheap; the order keeps the manifest readable)
    for (const load of plan) {
      const opened = await loadPage(browser, load)
      if (!opened) continue
      const { context, page } = opened
      const sel = selectorFor(load.route)
      const rec = { ...load, status: opened.status, selector: sel }
      if (load.pointer === 'coarse') {
        Object.assign(rec, await judgeCoarse(page, load, sel))
      } else {
        const coarseRec = results.find((r) => r.pointer === 'coarse' && r.width === load.width && r.route === load.route && r.root === 0)
        Object.assign(rec, await judgeFine(page, load, sel, coarseRec?.rows ?? []))
      }
      results.push(rec)
      await context.close()
    }
  } finally {
    await browser.close().catch(() => {})
  }
  // the second coarse pass: a second browser, Blink's own default font size at 14 px
  const second = codePages.filter((r) => PAGES.length === 0 || PAGES.includes(r)).map((route) => ({ pointer: 'coarse', width: WIDE.includes(390) ? 390 : WIDE[0], route, root: SMALL_ROOT }))
  if (second.length) {
    const browser2 = await chromium.launch({ args: [`--blink-settings=defaultFontSize=${SMALL_ROOT}`] })
    try {
      for (const load of second) {
        const opened = await loadPage(browser2, load)
        if (!opened) continue
        const { context, page } = opened
        const sel = selectorFor(load.route)
        const rec = { ...load, status: opened.status, selector: sel }
        Object.assign(rec, await judgeCoarse(page, load, sel))
        results.push(rec)
        await context.close()
      }
    } finally {
      await browser2.close().catch(() => {})
    }
  }
  const secs = ((Date.now() - t0) / 1000).toFixed(1)
  const judged = results.flatMap((r) => r.rows ?? [])
  const coarseJudged = results.filter((r) => r.pointer === 'coarse').flatMap((r) => r.rows ?? [])
  const hidden = results.reduce((n, r) => n + (r.hidden ?? 0), 0)
  const whole = coarseJudged.filter((r) => !r.red.length)
  const manifest = {
    generatedAt: new Date().toISOString(),
    base: SITE,
    widths: WIDE,
    smallRoot: SMALL_ROOT,
    defaultRoot: DEFAULT_ROOT,
    pages: routes,
    loads: plan.length + second.length,
    judged: judged.length,
    reds: reds.length,
    faults: faults.length,
    seconds: Number(secs),
    results,
  }
  if (JSON_OUT) {
    mkdirSync(dirname(resolve(JSON_OUT)), { recursive: true })
    writeFileSync(JSON_OUT, `${JSON.stringify(manifest, null, 2)}\n`)
    say(`docs-hit-check: manifest written to ${JSON_OUT}`)
  }
  if (faults.length) {
    console.log(`docs-hit-check: ${faults.length} harness fault(s), ${reds.length} red(s) — the verdicts are not trustworthy until the harness is mended (${secs} s)`)
    return 2
  }
  if (reds.length) {
    console.log(`docs-hit-check: ${reds.length} red line(s) over ${judged.length} judged buttons (${whole.length} whole) — ${routes.length} pages × ${WIDE.length} widths × 2 pointers + the ${SMALL_ROOT} px pass, ${hidden} hidden buttons counted, not judged (${secs} s)`)
    return 1
  }
  console.log(`docs-hit-check: OK — ${routes.length} pages × ${WIDE.length} widths × 2 pointers + the ${SMALL_ROOT} px pass, ${judged.length} buttons judged, every hit area 44 by 44 under a coarse pointer, none under a fine one; ${hidden} hidden buttons counted, not judged (${secs} s)`)
  return 0
}

for (const sig of ['SIGINT', 'SIGTERM']) {
  process.on(sig, () => {
    if (server) server.close()
    process.exit(sig === 'SIGINT' ? 130 : 143)
  })
}

try {
  const rc = await main()
  if (server) await new Promise((r) => server.close(r))
  process.exit(rc)
} catch (err) {
  console.error(`docs-hit-check: ${err?.stack ?? err}`)
  if (server) server.close()
  process.exit(2)
}
