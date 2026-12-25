#!/usr/bin/env node
/**
 * docs-mobile-check.mjs — the docs mobile check (openspec
 * fix-docs-mobile-overflow): the BUILT docs site at phone widths — the
 * document never scrolls sideways.
 *
 * Serves `docs-site/build` on a free loopback port (a plain static server:
 * the site's base URL, `index.html` per directory, a missing path answered
 * with `404.html` and a 404, the way GitHub Pages answers it) and loads its
 * pages with Chromium at the phone widths 412, 390, 360 and 320 (device
 * scale 2, mobile, no touch, light, reduced motion). A page FITS when, after
 * `load` and `document.fonts.ready`, `document.documentElement.scrollWidth
 * === window.innerWidth === the viewport's width` — the SCREEN's width, the
 * one the context sets, never read back from the page: a phone's layout
 * viewport GROWS to a page's overflow (today-before: 520 at a 412px screen),
 * so `innerWidth` alone reads "fits" on the very page that pans. A page PANS
 * otherwise, and the check names the element at the END of the overflow
 * chain (fixed-position followers of the wider layout viewport and boxes
 * parked off-canvas by design skipped) with three of its ancestors.
 *
 * The set: every `index.html` the build writes is a route (the standalone
 * `/api-reference/` included — it deploys); one probe of a path that does
 * not exist stands for the missing-route page; under `api/`, per version,
 * the entry page, every tag page and the first operation page of every
 * sidebar category (the generated operation pages share one template) —
 * `--all` sweeps every API page.
 *
 * Usage:
 *   node scripts/docs-mobile-check.mjs [--all] [--pages /,/guides/]
 *     [--widths 412,390,360,320] [--base <url>] [--json <file>]
 *     [--shots <dir> [--themes light,dark]] [--quiet]
 *     [--strip-rule <selectorText>]   (the mutant harness's lever: every
 *     stylesheet rule whose selector equals the text is deleted at load
 *     before the judgement — the simulated theme upgrade of the belt's
 *     mutant; repeatable)
 *   (through the recipe: `just docs mobile-check <flags>`)
 *
 * With `--shots`, each load leaves the page's two shots (the viewport and the
 * full page) and, for every code block (`pre`) that scrolls sideways at that
 * width, CLIPS of the block across its whole scrolled width: one per visible
 * width from the left edge, the last at the scrolled end, so every column of
 * every line is in some clip (`<route>-<theme>-<width>-pre<n>-<k>.png`: the
 * page's n-th block, its k-th clip). The `--json` manifest lists each with its
 * sha256. The clips are taken after the page's shots and after the fit
 * judgement, and change neither.
 *
 * Exit: 0 every load fits; 1 a page pans (every load is judged, one line per
 * pan, a summary either way); 2 no build to check, a stale build, or no
 * Playwright under `web/node_modules` (the remedy printed).
 *
 * Playwright resolves from web/node_modules (the docs-screenshots.mjs
 * import pattern): this check installs nothing. Without `--base` the
 * server is this script's own: it is closed on every exit path (success,
 * failure, a signal) — nothing is left listening.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { dirname, extname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO = resolve(join(dirname(fileURLToPath(import.meta.url)), '..'))
const BUILD = join(REPO, 'docs-site', 'build')
const CONFIG = join(REPO, 'docs-site', 'docusaurus.config.ts')
const MISSING_ROUTE = '/__docs-mobile-check__-no-such-page/'
const PHONE_HEIGHT = 844 // a phone's portrait viewport (the viewport captures)
const FULL_HEIGHT_CAP = 8000 // CSS px: a plain viewport capture of the whole page (the stable recipe)
const CONCURRENCY = 4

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
  if (msg) console.error(`docs-mobile-check: ${msg}`)
  console.error('usage: docs-mobile-check.mjs [--all] [--pages /,/guides/] [--widths 412,390,360,320] [--base <url>] [--json <file>] [--shots <dir> [--themes light,dark]] [--quiet] [--strip-rule <selectorText>]')
  process.exit(2)
}
if (flag('help') || flag('h')) usageExit()
const QUIET = flag('quiet')
const ALL = flag('all')
const WIDE = opt('widths', '412,390,360,320').split(',').map((w) => Number(w.trim()))
if (WIDE.some((w) => !Number.isInteger(w) || w < 320 || w > 3840)) usageExit('--widths: integers from 320 to 3840')
const THEMES = opt('themes', 'light').split(',').map((t) => t.trim())
if (THEMES.some((t) => t !== 'light' && t !== 'dark')) usageExit('--themes: light, dark')
const PAGES = opt('pages', '').split(',').map((p) => p.trim()).filter(Boolean)
const BASE = opt('base', '').replace(/\/$/, '')
const JSON_OUT = opt('json', '')
const SHOTS = opt('shots', '')
if (SHOTS) mkdirSync(SHOTS, { recursive: true })
const STRIP = []
for (let i = 0; i < argv.length; i++) if (argv[i] === '--strip-rule') {
  const v = argv[i + 1]
  if (v === undefined || v.startsWith('--')) usageExit('--strip-rule needs a selector text')
  STRIP.push(v)
}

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
    console.error(`docs-mobile-check: no built site at ${relative(REPO, BUILD)} — run \`just docs build\` first`)
    process.exit(2)
  }
  const stale = newest([join(REPO, 'docs-site', 'src'), CONFIG])
  if (stale > statSync(index).mtimeMs) {
    console.error(`docs-mobile-check: ${relative(REPO, BUILD)} is older than docs-site/src or docusaurus.config.ts — run \`just docs build\` first (a stale build proves the wrong tree)`)
    process.exit(2)
  }
}

// ── the routes ────────────────────────────────────────────────────────────
function walkRoutes(dir, out) {
  for (const name of readdirSync(dir)) {
    const f = join(dir, name)
    if (statSync(f).isDirectory()) walkRoutes(f, out)
    else if (name === 'index.html') out.push(f)
  }
  return out
}
const slug = (route) => (route === '/' ? 'index' : route.replace(/^\/|\/$/g, '').replaceAll('/', '-'))

/** The generated sidebar (a JS object literal with bare keys, double-quoted
 * strings and trailing commas) read as data: the categories and their
 * first operation's doc id, per API version. */
function readSidebar(file) {
  if (!existsSync(file)) return []
  let t = readFileSync(file, 'utf8')
  t = t.replace(/^import .*$/m, '').replace(/const sidebar: SidebarsConfig = /, '').replace(/export default .*$/m, '')
  t = t.replace(/([{,]\s*)([A-Za-z_$][\w$]*)\s*:/g, '$1"$2":').replace(/,(\s*[}\]])/g, '$1')
  t = t.slice(0, t.lastIndexOf('}') + 1)
  const sidebars = JSON.parse(t)
  const items = Object.values(sidebars).flat()
  const version = relative(join(REPO, 'docs-site', 'api'), dirname(file)) // '' for the rolling edge, or '2026-11-09'
  return { version, items }
}

function apiSample() {
  const apiDir = join(REPO, 'docs-site', 'api')
  const routes = []
  const prefix = (id) => `/api/${id.replace(/^\/+/, '')}/`
  const exists = (route) => existsSync(join(BUILD, route, 'index.html'))
  for (const sidebarsFile of [join(apiDir, 'sidebar.ts'), ...readdirSync(apiDir).filter((n) => /^\d{4}-\d{2}-\d{2}$/.test(n)).sort().map((n) => join(apiDir, n, 'sidebar.ts'))]) {
    const parsed = readSidebar(sidebarsFile)
    if (!parsed) continue
    for (const it of parsed.items) {
      if (it.type === 'doc') {
        if (exists(prefix(it.id))) routes.push(prefix(it.id))
      } else if (it.type === 'category') {
        if (it.link && it.link.id && exists(prefix(it.link.id))) routes.push(prefix(it.link.id))
        const first = (it.items ?? []).find((x) => x.type === 'doc')
        if (first && exists(prefix(first.id))) routes.push(prefix(first.id))
      }
    }
  }
  return routes
}

function routesAll() {
  const all = walkRoutes(BUILD, [])
    .map((f) => {
      const r = `/${relative(BUILD, dirname(f)).replace(/\\/g, '/').replace(/^\.$/, '')}/`
      return r.replace(/\/{2,}/g, '/')
    })
    .sort()
  return all
}

function routeSet() {
  if (PAGES.length) return PAGES.map((p) => (p.endsWith('/') || p === '/' ? p : `${p}/`))
  const all = routesAll()
  const nonApi = all.filter((r) => !r.startsWith('/api/'))
  const api = ALL ? all.filter((r) => r.startsWith('/api/')) : apiSample().filter((r) => all.includes(r))
  return [...nonApi, ...api, MISSING_ROUTE]
}

// ── the static server (loopback; the site's base URL; 404 as GitHub Pages answers it) ──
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
function startServer(base) {
  const server = createServer((req, res) => {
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
    const rel = pathname.slice(base.length)
    let file = join(BUILD, rel)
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
    res.writeHead(200, { 'Content-Type': MIME[extname(file).toLowerCase()] ?? 'application/octet-stream' })
    res.end(readFileSync(file))
  })
  return new Promise((resolveStart, reject) => {
    server.once('error', reject)
    server.listen(0, '127.0.0.1', () => resolveStart(server))
  })
}

// the mutant harness's lever: delete every stylesheet rule whose selector
// equals the given text (whitespace-normalized) — the simulated theme upgrade
function stripRules(selectors) {
  const want = new Set(selectors.map((s) => s.replace(/\s+/g, '')))
  const removed = []
  for (const sh of document.styleSheets) {
    let rules
    try {
      rules = sh.cssRules
    } catch {
      continue
    }
    for (let i = rules.length - 1; i >= 0; i--) {
      const r = rules[i]
      if (r.selectorText && want.has(r.selectorText.replace(/\s+/g, ''))) {
        removed.push(r.cssText.slice(0, 80))
        sh.deleteRule(i)
      }
    }
  }
  return removed
}

// ── the measurement (evaluated in the page) ───────────────────────────────
function measure() {
  const vw = window.__deviceWidth
  const doc = document.documentElement
  const cs = (el) => getComputedStyle(el)
  const r1 = (n) => Math.round(n * 10) / 10
  const desc = (el) => {
    const cls = typeof el.className === 'string' ? el.className.trim().split(/\s+/).filter(Boolean).slice(0, 3).join('.') : ''
    return `${el.tagName.toLowerCase()}${el.id ? '#' + el.id : ''}${cls ? '.' + cls : ''}`
  }
  const parked = (el, r) => cs(el).position === 'fixed' || (r.left >= vw - 0.5 && cs(el).position === 'absolute')
  // does this child carry the overflow past the screen? its box, or its content (a block container that fits while its scrollWidth runs on)
  const carries = (el) => {
    const r = el.getBoundingClientRect()
    if (r.width === 0 && r.height === 0) return 0
    if (parked(el, r)) return 0
    const s = cs(el)
    const boxOver = r.right - vw
    const contentOver = s.display !== 'inline' && s.overflowX === 'visible' && el.scrollWidth > el.clientWidth + 1 ? el.scrollWidth - el.clientWidth : 0
    return Math.max(boxOver, contentOver)
  }
  const overshoots = (el) => el.getBoundingClientRect().right > vw + 0.5 || (cs(el).display !== 'inline' && cs(el).overflowX === 'visible' && el.scrollWidth > el.clientWidth + 1)
  const past = [...document.querySelectorAll('body *')].filter((el) => {
    const r = el.getBoundingClientRect()
    return r.width > 0 && r.height > 0 && r.right > vw + 0.5 && !parked(el, r)
  }).length
  // the walk: from html, descend into the child that carries the most, until none does
  let cur = doc
  for (let depth = 0; depth < 200; depth++) {
    let best = null
    let bestOver = 0
    for (const child of cur.children) {
      const over = carries(child)
      if (over > bestOver) {
        best = child
        bestOver = over
      }
    }
    if (!best) break
    cur = best
  }
  const named = cur === doc ? null : cur
  const ancestors = []
  for (let a = named?.parentElement; a && a !== doc && ancestors.length < 3; a = a.parentElement) {
    const s = cs(a)
    ancestors.push(`${desc(a)}[display=${s.display} overflow-x=${s.overflowX} min-width=${s.minWidth} white-space=${s.whiteSpace}]`)
  }
  const namedRecord = named
    ? (() => {
        const r = named.getBoundingClientRect()
        const s = cs(named)
        const contentRight = s.display !== 'inline' && named.scrollWidth > named.clientWidth + 1 ? r.left + named.scrollWidth : r.right
        return {
          el: desc(named),
          right: r1(Math.max(r.right, contentRight)),
          over: r1(Math.max(r.right, contentRight) - vw),
          boxWidth: r1(r.width),
          scrollWidth: named.scrollWidth,
          clientWidth: named.clientWidth,
          whiteSpace: s.whiteSpace,
          display: s.display,
          text: (named.textContent ?? '').trim().replace(/\s+/g, ' ').slice(0, 60),
          ancestors,
        }
      })()
    : null
  return {
    innerWidth: window.innerWidth,
    clientWidth: doc.clientWidth,
    scrollWidth: doc.scrollWidth,
    deviceWidth: vw,
    fits: doc.scrollWidth === vw && window.innerWidth === vw,
    elementsPastViewport: past,
    named: namedRecord,
    docHeight: doc.scrollHeight,
    theme: doc.getAttribute('data-theme'),
  }
}

// ── the clips of the sideways-scrolled code blocks (--shots) ──────────────
// What may cover a block in a clip is hidden first: the fixed and sticky
// layers (the navbar, wherever a block is scrolled to) and any positioned box
// over a block (its copy button). The page's own shots are already taken.
function unobstructBlocks() {
  const pres = [...document.querySelectorAll('pre')]
  const rects = pres.map((p) => p.getBoundingClientRect())
  const over = (a) => rects.some((b) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top)
  const hide = []
  for (const el of document.querySelectorAll('body *')) {
    if (pres.some((p) => p.contains(el) || el.contains(p))) continue
    const position = getComputedStyle(el).position
    if (position === 'fixed' || position === 'sticky' || (position === 'absolute' && over(el.getBoundingClientRect()))) hide.push(el)
  }
  for (const el of hide) el.style.setProperty('visibility', 'hidden', 'important')
}

async function clipScrolledBlocks(page, name) {
  await page.evaluate(unobstructBlocks)
  const clips = []
  const blocks = await page.$$('pre')
  for (const [i, pre] of blocks.entries()) {
    const box = await pre.evaluate((el) => ({ scroll: el.scrollWidth, client: el.clientWidth, overflowX: getComputedStyle(el).overflowX }))
    if (!(box.client > 0 && box.scroll > box.client + 1 && (box.overflowX === 'auto' || box.overflowX === 'scroll'))) continue
    const end = box.scroll - box.client
    const stops = []
    for (let x = 0; x < end; x += box.client) stops.push(x)
    stops.push(end)
    for (const [k, x] of stops.entries()) {
      await pre.evaluate((el, left) => {
        el.style.scrollBehavior = 'auto'
        el.scrollLeft = left
      }, x)
      const png = await pre.screenshot({ animations: 'disabled' })
      const file = `${name}-pre${i + 1}-${k + 1}.png`
      writeFileSync(join(SHOTS, file), png)
      clips.push({ file, sha256: createHash('sha256').update(png).digest('hex'), bytes: png.length, block: i + 1, scrollLeft: x })
    }
    await pre.evaluate((el) => {
      el.scrollLeft = 0
    })
  }
  return clips
}

// ── main ──────────────────────────────────────────────────────────────────
async function main() {
  let chromium
  try {
    ;({ chromium } = await import('../web/node_modules/@playwright/test/index.mjs'))
  } catch {
    console.error('docs-mobile-check: Playwright is not installed under web/node_modules — run `just web install`, then `cd web && pnpm exec playwright install chromium`')
    process.exit(2)
  }
  let base = BASE.replace(/\/+$/, '')
  if (!base) {
    server = await startServer(baseUrl())
    base = `http://127.0.0.1:${server.address().port}${baseUrl().replace(/\/+$/, '')}`
  }
  const routes = routeSet()
  const loads = []
  for (const theme of THEMES) for (const width of WIDE) for (const route of routes) loads.push({ theme, width, route })
  say(`docs-mobile-check: ${routes.length} routes × ${WIDE.length} widths × ${THEMES.length} theme(s) = ${loads.length} loads against ${base}`)
  const t0 = Date.now()
  const browser = await chromium.launch()
  const results = []
  try {
    let next = 0
    const worker = async () => {
      for (;;) {
        const i = next++
        if (i >= loads.length) return
        const { theme, width, route } = loads[i]
        const context = await browser.newContext({
          viewport: { width, height: PHONE_HEIGHT },
          deviceScaleFactor: 2,
          isMobile: width < 600,
          hasTouch: false,
          colorScheme: theme,
          reducedMotion: 'reduce',
        })
        const page = await context.newPage()
        const url = `${base}/${route.replace(/^\//, '')}`
        let m
        let m_stripped
        try {
          await page.addInitScript((w) => {
            window.__deviceWidth = w
          }, width)
          const resp = await page.goto(url, { waitUntil: 'load' })
          if (STRIP.length) m_stripped = await page.evaluate(stripRules, STRIP)
          await page.evaluate(() => document.fonts.ready)
          await page.waitForTimeout(150)
          m = await page.evaluate(measure)
          m.status = resp?.status() ?? 0
          if (STRIP.length) m.stripped = m_stripped
        } catch (err) {
          m = { error: String(err?.message ?? err), fits: false, innerWidth: null, scrollWidth: null, deviceWidth: width, named: null }
        }
        const rec = { route, theme, width, url, ...m }
        if (SHOTS) {
          const name = `${slug(route)}-${theme}-${width}`
          await page.evaluate(() => window.scrollTo(0, 0))
          await page.waitForTimeout(100)
          const vp = await page.screenshot({ path: join(SHOTS, `${name}-viewport.png`) })
          // the stable full-page recipe: lazy figures loaded by scrolling through, then the viewport set to the document's height
          await page.evaluate(async () => {
            for (let y = 0; y < document.documentElement.scrollHeight; y += 600) {
              window.scrollTo(0, y)
              await new Promise((r) => setTimeout(r, 40))
            }
            window.scrollTo(0, 0)
          })
          const full = Math.min(await page.evaluate(() => document.documentElement.scrollHeight), FULL_HEIGHT_CAP)
          await page.setViewportSize({ width, height: full })
          // every image decoded, then settled: three consecutive captures of the same state agree
          // (a lazy figure still decoding, or the sticky navbar and TOC under a tall viewport, differ between captures)
          await page.evaluate(() => Promise.race([
            Promise.all([...document.images].map((i) => (i.complete ? i.decode().catch(() => {}) : new Promise((r) => { i.onload = i.onerror = () => r() })))),
            new Promise((r) => setTimeout(r, 2000)), // a lazy figure below the capped viewport never loads: the wait is bounded
          ]))
          await page.waitForTimeout(700)
          // the TOC's active-link highlight (desktop widths) is IntersectionObserver-driven and settles in one of two
          // states: it is removed before the capture so two captures of one page compare (the pair's full-page leg)
          await page.evaluate(() => document.querySelectorAll('.table-of-contents__link--active').forEach((a) => a.classList.remove('table-of-contents__link--active')))
          const sha = (b) => createHash('sha256').update(b).digest('hex')
          const hashes = []
          let fp
          let tries = 0
          for (; tries < 8; tries++) {
            await page.waitForTimeout(150)
            fp = await page.screenshot()
            hashes.push(sha(fp))
            if (hashes.length >= 3 && hashes.at(-1) === hashes.at(-2) && hashes.at(-2) === hashes.at(-3)) break
          }
          writeFileSync(join(SHOTS, `${name}-full.png`), fp)
          await page.setViewportSize({ width, height: PHONE_HEIGHT })
          rec.shots = {
            viewport: { file: `${name}-viewport.png`, sha256: sha(vp), bytes: vp.length },
            full: { file: `${name}-full.png`, sha256: sha(fp), bytes: fp.length, cssHeight: full, settledAfter: tries },
            clips: await clipScrolledBlocks(page, name),
          }
        }
        await context.close()
        results.push(rec)
        if (!QUIET && !rec.fits) reportPan(rec)
      }
    }
    await Promise.all(Array.from({ length: Math.min(CONCURRENCY, loads.length) }, worker))
  } finally {
    await browser.close().catch(() => {})
  }
  const secs = ((Date.now() - t0) / 1000).toFixed(1)
  const errors = results.filter((r) => r.error)
  const pans = results.filter((r) => !r.fits && !r.error)
  if (QUIET) for (const r of [...pans, ...errors]) reportPan(r)
  const manifest = {
    generatedAt: new Date().toISOString(),
    base,
    widths: WIDE,
    themes: THEMES,
    stripRules: STRIP,
    routes: routes.length,
    loads: results.length,
    pans: pans.length,
    errors: errors.length,
    seconds: Number(secs),
    results,
  }
  if (JSON_OUT) {
    mkdirSync(dirname(resolve(JSON_OUT)), { recursive: true })
    writeFileSync(JSON_OUT, `${JSON.stringify(manifest, null, 2)}\n`)
    say(`docs-mobile-check: manifest written to ${JSON_OUT}`)
  }
  if (pans.length || errors.length) {
    console.log(`docs-mobile-check: ${pans.length} of ${results.length} loads pan horizontally, ${errors.length} could not be loaded (${secs} s)`)
    return 1
  }
  console.log(`docs-mobile-check: OK — ${results.length} loads fit (${secs} s)`)
  return 0
}

function reportPan(r) {
  if (r.error) {
    console.log(`${r.width}px ${r.route}: could not be loaded — ${r.error}`)
    return
  }
  const n = r.named
  const named = n ? `element at the end of the overflow chain: ${n.el} (${n.display === 'inline' ? 'right' : 'content right'} ${n.right}, +${n.over}; white-space ${n.whiteSpace})` : 'no element found past the viewport (a transform or a fixed layer?)'
  console.log(`${r.width}px ${r.route}: the document is wider than the screen — scrollWidth ${r.scrollWidth}, window.innerWidth ${r.innerWidth}, the screen ${r.deviceWidth}; ${named}`)
  if (n) for (const a of n.ancestors) console.log(`    ^ ${a}`)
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
  console.error(`docs-mobile-check: ${err?.stack ?? err}`)
  if (server) server.close()
  process.exit(2)
}
