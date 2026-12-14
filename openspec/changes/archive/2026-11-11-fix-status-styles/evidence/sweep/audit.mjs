/**
 * The fix-status-styles contrast/a11y sweep (per the dispatch brief):
 * a Playwright audit over the surfaces the filled status grammar
 * touched, light + dark, 1440 + 375 (the 375 pass pins the summary
 * strip at its narrowest), asserting lowContrast:[] on EVERY
 * route/variant. The white-on-fill pairs are measured on the COMPOSITE
 * (opaque capsule fill vs the on-fill ink), which is exactly what the
 * generic fg-vs-effective-bg probe below computes.
 *
 * Server: the SCRATCH journey server (just _journey-serve, port 8891)
 * via TOR_JOURNEY_BASE — NEVER the shared 8670 demo. Modeled on the
 * redo-docs sweep (archived), pointed at the status-grammar surfaces.
 *
 * Usage: TOR_JOURNEY_BASE=http://127.0.0.1:8891 node audit.mjs [routes]
 * Writes sweep.json next to this file; exits non-zero on any
 * lowContrast hit or failed fetch (the gates). The sub-12px census is
 * INFORMATIONAL: RECORDED USER RULING 2 (reportTypeFloor.spec.ts)
 * classifies glyphs/carets and tertiary row annotations (the tree's
 * order numerals) as AUXILIARY at 11px — only reading text must be
 * >= 12, which the app-wide --tor-text-min token carries.
 */
import { createRequire } from 'node:module'
import fs from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

// resolve web/package.json upward from this file (the change dir sits
// five levels under the repo root; cwd is irrelevant)
const here = dirname(fileURLToPath(import.meta.url))
const pkg = join(here, '..', '..', '..', '..', '..', 'web', 'package.json')
const require = createRequire(pkg)
const { chromium } = require('@playwright/test')

const B = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
if (B.includes(':8670')) throw new Error('NEVER point the sweep at the shared 8670 demo — use the scratch journey server (just _journey-serve)')

// resolve the failure-rich seeded run (ci-nightly#1) + its first case
const list = (await (await fetch(`${B}/api/v1/projects/demo/testruns?limit=100&show=hidden`)).json()).data ?? []
const run = list.find((r) => r.externalRef === 'ci-nightly#1') ?? list[0]
if (!run) throw new Error('no seeded run found — seed first (just _journey-serve)')

const ROUTES = {
  report: `/projects/demo/testruns/${run.id}/report`,
  runs: '/projects/demo/testruns',
  dashboards: '/projects/demo/dashboards',
}
const only = process.argv[2] ? process.argv[2].split(',') : Object.keys(ROUTES)

/** the audit probe (same math as the archived sweep: WCAG relative
 * luminance, effective opaque background walk, AA 4.5 normal / 3.0
 * large, 12px floor, labeled-control check) */
const auditFn = () => {
  const lum = (c) => {
    // three notations walk in: rgb()/rgba()/hex (0-255 ints),
    // color(srgb r g b [/ a]) (FLOAT 0-1 — some color-mix results), and
    // oklab(l a b [/ a]) (color-mix in oklab stays oklab) — the last
    // converts to linear sRGB (Björn Ottosson's matrices) so the
    // measurement reads what actually renders, never a mis-parsed int
    const chan = (v) => {
      v /= 255
      return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
    }
    let rgb = null
    let a = 1
    let t = c.trim()
    const srgb = t.match(/^color\(srgb ([\d.]+) ([\d.]+) ([\d.]+)(?:\s*\/\s*([\d.]+))?\)$/)
    const oklab = t.match(/^oklab\(([\d.%]+) ([\d.-]+) ([\d.-]+)(?:\s*\/\s*([\d.]+))?\)$/)
    const legacy = t.match(/^rgba?\(([\d.]+),?\s*([\d.]+),?\s*([\d.]+)(?:,\s*\/\s*([\d.]+))?\)$/)
    if (srgb) {
      rgb = [+srgb[1], +srgb[2], +srgb[3]].map((v) => Math.min(1, Math.max(0, v)))
      if (srgb[4] !== undefined) a = +srgb[4]
    } else if (oklab) {
      const L = oklab[1].endsWith('%') ? parseFloat(oklab[1]) / 100 : +oklab[1]
      const A = +oklab[2]
      const B = +oklab[3]
      if (oklab[4] !== undefined) a = +oklab[4]
      const l_ = L + 0.3963377774 * A + 0.2158037573 * B
      const m_ = L - 0.1055613458 * A - 0.0638541728 * B
      const s_ = L - 0.0894841775 * A - 1.291485548 * B
      const [Ll, Mm, Ss] = [l_, m_, s_].map((v) => v ** 3)
      const lin = [
        4.0767416621 * Ll - 3.3077115913 * Mm + 0.2309699292 * Ss,
        -1.2684380046 * Ll + 2.6097574011 * Mm - 0.3413193965 * Ss,
        -0.0041960863 * Ll - 0.7034186147 * Mm + 1.707614701 * Ss,
      ].map((v) => Math.min(1, Math.max(0, v)))
      // linear → sRGB gamma, then reuse the 0-255 path below
      rgb = lin.map((v) => (v <= 0.0031308 ? 12.92 * v : 1.055 * v ** (1 / 2.4) - 0.055) * 255)
      const [r, g, b] = rgb.map(chan)
      return { L: 0.2126 * r + 0.7152 * g + 0.0722 * b, a }
    } else if (legacy) {
      rgb = [+legacy[1], +legacy[2], +legacy[3]]
      if (legacy[4] !== undefined) a = +legacy[4]
    } else {
      const m = t.match(/[\d.]+/g)
      if (!m) return null
      rgb = [+m[0], +m[1], +m[2]]
      if (m[3] !== undefined) a = +m[3]
    }
    const [r, g, b] = rgb.map(chan)
    return { L: 0.2126 * r + 0.7152 * g + 0.0722 * b, a }
  }
  const bgOf = (e) => {
    while (e) {
      const c = getComputedStyle(e).backgroundColor
      const l = lum(c)
      if (l && l.a > 0.9) return l.L
      e = e.parentElement
    }
    return 1
  }
  const r = { url: location.pathname }
  const small = {}
  const lowc = []
  document.querySelectorAll('body *').forEach((e) => {
    if (!e.offsetParent && getComputedStyle(e).position !== 'fixed') return
    const t = [...e.childNodes]
      .filter((n) => n.nodeType === 3)
      .map((n) => n.textContent.trim())
      .join('')
      .trim()
    if (!t) return
    const cs = getComputedStyle(e)
    if (cs.visibility === 'hidden' || +cs.opacity === 0) return
    const fs = parseFloat(cs.fontSize)
    if (fs < 12) {
      ;(small[fs] ||= []).push(t.slice(0, 22))
    }
    const fg = lum(cs.color)
    if (!fg) return
    const bL = bgOf(e)
    const fL = fg.L
    const cr = (Math.max(fL, bL) + 0.05) / (Math.min(fL, bL) + 0.05)
    const large = fs >= 24 || (fs >= 18.66 && +cs.fontWeight >= 700)
    if (cr < (large ? 3 : 4.5) && fg.a > 0.9 && !e.closest('[aria-hidden=true],[disabled],.n-button--disabled'))
      lowc.push(`${cr.toFixed(2)} ${fs}px "${t.slice(0, 30)}" ${cs.color} on ${bL.toFixed(3)}`)
  })
  r.small = Object.fromEntries(
    Object.entries(small).map(([k, v]) => [k + 'px', v.length + ': ' + [...new Set(v)].slice(0, 8).join(' | ')]),
  )
  r.lowContrast = [...new Set(lowc)].slice(0, 16)
  r.lowContrastCount = lowc.length
  // the capsule census: every .pill/.rp-badge/status-label capsule
  // measured fg-vs-own-bg (the white-on-fill law, direct)
  r.capsules = [...document.querySelectorAll('.pill, .rp-badge, .tor-status-chip')]
    .filter((e) => e.offsetParent)
    .map((e) => {
      const cs = getComputedStyle(e)
      const fg = lum(cs.color)
      const bg = lum(cs.backgroundColor)
      const cr = fg && bg && bg.a > 0.9 ? (Math.max(fg.L, bg.L) + 0.05) / (Math.min(fg.L, bg.L) + 0.05) : null
      return `${e.className.toString().split(' ').slice(0, 2).join('.')}=${cr ? cr.toFixed(2) : 'n/a'}`
    })
    .slice(0, 24)
  r.capsuleMin = r.capsules.length
    ? Math.min(...r.capsules.map((c) => parseFloat(c.split('=')[1])).filter((v) => !Number.isNaN(v)))
    : null
  return r
}

const browser = await chromium.launch()
const out = {}
const variants = (process.env.V || 'light1440,dark1440,light375').split(',')
let failed = false
for (const v of variants) {
  const dark = v.startsWith('dark')
  const w = +v.replace(/\D/g, '')
  const ctx = await browser.newContext({
    viewport: { width: w, height: w < 500 ? 812 : 900 },
    colorScheme: dark ? 'dark' : 'light',
    deviceScaleFactor: 1,
  })
  const page = await ctx.newPage()
  const errs = []
  page.on('pageerror', (e) => errs.push(e.message.slice(0, 120)))
  page.on('console', (m) => {
    if (m.type() === 'error') errs.push(m.text().slice(0, 120))
  })
  for (const k of only) {
    errs.length = 0
    try {
      await page.goto(B + ROUTES[k], { waitUntil: 'networkidle', timeout: 20000 })
    } catch (e) {
      errs.push('goto ' + e.message.slice(0, 80))
    }
    // theme via the storage keys BOTH viewers read (parity-capture's
    // mechanism); our useTheme mirrors testorama.theme
    await page.evaluate((t) => {
      localStorage.setItem('theme', t)
      localStorage.setItem('testorama.theme', t)
    }, dark ? 'dark' : 'light')
    await page.reload({ waitUntil: 'networkidle' })
    // the tree fetches async after boot — wait for real rows (or bail
    // at 8s) so the order numerals/discs/status bars are measured, not
    // the boot skeleton
    await page.waitForSelector('.trow', { timeout: 8000 }).catch(() => {})
    await page.waitForTimeout(600)
    const a = await page.evaluate(auditFn)
    a.pageErrors = errs.slice(0, 4)
    a.zeroFailedFetches = errs.length === 0
    out[`${k}-${v}`] = a
    if (a.lowContrastCount > 0 || !a.zeroFailedFetches) failed = true
    console.log(
      `${k}-${v}: lowContrast=${a.lowContrastCount} small=${Object.keys(a.small).length} capsules=${a.capsules.length} min=${a.capsuleMin} fetchErrs=${errs.length}`,
    )
  }
  await ctx.close()
}
await browser.close()
fs.writeFileSync(join(here, 'sweep.json'), JSON.stringify(out, null, 2))
console.log(`sweep: wrote ${join(here, 'sweep.json')}`)
process.exit(failed ? 1 : 0)
