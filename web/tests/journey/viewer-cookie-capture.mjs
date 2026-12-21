/**
 * viewer-cookie-capture.mjs — THE EVIDENCE PAIR's capture half (openspec
 * fix-report-viewer-session-cookie, design §8 + the UI review's D-1: the
 * change owes its committed capture recipe; A18's pair, ONE recipe both
 * sides, never a file under the logs alone).
 *
 * Usage (from web/, the shared node_modules — never an install):
 *   TOR_CAPTURE_SIDE=after  TOR_JOURNEY_BASE=http://127.0.0.1:9261 \
 *     OUT_DIR=... FACTS_FILE=... node tests/journey/viewer-cookie-capture.mjs
 *   TOR_CAPTURE_SIDE=before TOR_JOURNEY_BASE=http://127.0.0.1:9263 \
 *     OUT_DIR=... FACTS_FILE=... node tests/journey/viewer-cookie-capture.mjs
 *
 * THE AFTER (the tip, the refusing-mount world): the loop cell's own
 * staged world (viewerCookieLoop.e2e.ts's fixture, verbatim shape) — a
 * live /api/v1/me, the SSO claim answering {}, every report mount fetch
 * answering the viewer's 401 refusal shape with its correlation id —
 * landed through the provider's return (/login?sso=ok). Four shots (390
 * and 1440, light and dark) + axe on each read + the guard's door count.
 *
 * THE BEFORE (the change's base on main, the owner's loop, REAL): a real
 * password login through the SPA's own form, a real goto of the report
 * view, the base's REAL mount 401 (the P0's server-side bug), the shell's
 * real bounce, the door's real 302 into the loopback IdP stub, the real
 * return — full-page door passes until the per-IP login limiter answers
 * 429, where the reader settles (the raw JSON the owner saw). ONE honest
 * staging point, named in the O-2 ruling: the SSO claim
 * (POST /api/v1/auth/oidc/session) is fulfilled {} — exactly as the
 * loop cell stages it and exactly the cookie mode the base's own
 * LoginView documents; without it the base's claim exports the Bearer
 * and the loop self-heals after two bounces. Every other leg is real.
 *
 * The run ids come from the world the recipe stated (world.json); the
 * shots and the facts land in the lane's logs dir (OUT_DIR / FACTS_FILE,
 * both recipe-supplied); the sha256s and the axe reads ride the recipe's
 * log and the committed manifest.
 */
import { chromium } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { mkdirSync, writeFileSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

const side = process.env.TOR_CAPTURE_SIDE ?? 'after'
const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:9261'
const outDir = process.env.OUT_DIR ?? join(process.cwd(), '..', '_work', 'shots', 'viewer-cookie')
const factsFile = process.env.FACTS_FILE ?? join(outDir, `${side}-facts.json`)
const worldFile = process.env.WORLD ?? join(process.cwd(), '..', '.journey-viewer', 'world.json')
mkdirSync(outDir, { recursive: true })

const PASSWORD_USER = { login: 'cookie.browser', password: 'correct-horse-1' }
const CORR = 'c0ffee123456'
const REFUSAL = (id) => ({
  status: 401,
  contentType: 'application/json',
  body: JSON.stringify({
    status: 401, error: 'unauthorized', message: 'missing API key',
    guidance: 'send Authorization: Bearer tor_… or X-Testorama-Key: tor_…',
    correlation_id: id,
  }),
})
const ME = { data: { kind: 'user', user: { id: 'usr_1', login: 'alice', display_name: 'Alice' } } }

const world = JSON.parse(readFileSync(worldFile, 'utf8'))
const run = world.run
const REPORT = `/spaces/general/projects/demo/testruns/${run}/report`

function json200(body) { return { status: 200, contentType: 'application/json', body: JSON.stringify(body) } }

/** full URL: a standalone script resolves no baseURL */
const url = (p) => `${base}${p}`

/** the loop cell's own staging (verbatim shape): the refusing-mount
 *  world the AFTER shoots. */
async function stageTheRefusingServer(page) {
  const runEnvelope = {
    data: {
      id: run, externalRef: 'cookie-journey', title: 'Cookie journey run', status: 'finished',
      createdAt: 0,
      counters: { total: 2, passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, retries: 1 },
    },
  }
  await page.route((u) => u.pathname.startsWith('/api/v1/'), (r) => r.fulfill(json200({ data: [] })))
  await page.route((u) => u.pathname === '/api/v1/me', (r) => r.fulfill(json200(ME)))
  await page.route((u) => u.pathname.startsWith('/api/v1/auth/oidc/session'), (r) => r.fulfill(json200({})))
  await page.route((u) => u.pathname.startsWith('/api/v1/auth/oidc/status'), (r) => r.fulfill(json200({ configured: true, issuer: 'https://sso.example.com' })))
  await page.route((u) => u.pathname === `/api/v1/projects/demo/testruns/${run}`, (r) => r.fulfill(json200(runEnvelope)))
  await page.route((u) => u.pathname === `/api/v1/projects/demo/testruns/${run}/report`, (r) => r.fulfill(json200({ data: { mode: 'embedded', available: true } })))
  await page.route((u) => u.pathname === '/api/v1/events', (r) => r.fulfill({ status: 403, contentType: 'application/json', body: '{"status":403}' }))
  await page.route((u) => u.pathname.startsWith(`/testruns/${run}/report`), (r) => r.fulfill(REFUSAL(CORR)))
}

/** the door watch: every /login document request (a full-page pass) */
function doorWatch(page) {
  const asked = []
  page.on('request', (r) => {
    if (r.isNavigationRequest() && r.url().includes('/login')) asked.push(r.url())
  })
  return asked
}

/** the world's own facts (the BEFORE's realest legs): /me and the
 *  mount, read through the browser's own cookie jar */
async function worldFacts(page) {
  const me = await page.request.get(url('/api/v1/me'))
  const mount = await page.request.get(url(`/testruns/${run}/report/awesome/`))
  return { meStatus: me.status(), mountStatus: mount.status() }
}

async function afterSide(browser) {
  const facts = { side: 'after', shots: [], axe: {}, guard: {} }
  for (const [w, h, label] of [[390, 844, '390'], [1440, 900, '1440']]) {
    for (const scheme of ['light', 'dark']) {
      const ctx = await browser.newContext({ viewport: { width: w, height: h } })
      const page = await ctx.newPage()
      await stageTheRefusingServer(page)
      const asked = doorWatch(page)
      await page.emulateMedia({ colorScheme: scheme })
      await page.goto(url(`/login?sso=ok&next=${encodeURIComponent(REPORT)}`), { waitUntil: 'domcontentloaded' })
      const state = page.getByTestId('rp-refused-session')
      await state.waitFor({ state: 'visible', timeout: 15_000 })
      await page.waitForTimeout(600) // the guard's settle
      const shot = `${label}-${scheme}.png`
      await page.screenshot({ path: join(outDir, shot) })
      facts.shots.push(shot)
      const axe = await new AxeBuilder({ page }).include('[data-testid="rp-refused-session"]').analyze()
      facts.axe[`${label}-${scheme}`] = axe.violations.map((v) => ({ id: v.id, impact: v.impact, nodes: v.nodes.length }))
      facts.guard[`doorRequestsAfterLanding-${label}-${scheme}`] = asked.length
      facts.guard[`urlHoldsReport-${label}-${scheme}`] = page.url().includes(`/testruns/${run}/report`)
      await ctx.close()
    }
  }
  return facts
}

/** the BEFORE's one drive: a real login, a real goto, the real loop to
 *  the 429 settle; returns the settle facts (or throws on no settle). */
async function driveTheLoop(ctx, scheme) {
  const page = await ctx.newPage()
  await page.emulateMedia({ colorScheme: scheme })
  // THE O-2 STAGING POINT (the only one, named): the claim answers {} —
  // the cookie mode the base documents; without it the claim exports
  // the Bearer and the loop self-heals after two bounces.
  await page.route((u) => u.pathname.startsWith('/api/v1/auth/oidc/session'), (r) => r.fulfill(json200({})))
  const asked = doorWatch(page)
  await page.goto(url('/login?local=1'))
  await page.getByLabel('Login').fill(PASSWORD_USER.login)
  await page.getByLabel('Password').fill(PASSWORD_USER.password)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.waitForTimeout(1200) // the shell boots; the cookie is live
  const worldAtLogin = await worldFacts(page)
  await page.goto(url(REPORT), { waitUntil: 'domcontentloaded' })
  // the owner's loop: bounces until the per-IP login limiter 429s and
  // the page settles on the raw JSON (the callback's own answer)
  const settled = await page
    .waitForFunction(
      () => document.body && document.body.innerText.includes('rate-limited'),
      { timeout: 90_000, polling: 500 },
    )
    .then(() => true)
    .catch(() => false)
  const settleBody = settled ? (await page.textContent('body')).trim() : null
  return {
    doorPasses: asked.length,
    settled,
    settledUrl: page.url(),
    settleBody,
    world: worldAtLogin,
  }
}

async function beforeSide(browser) {
  const facts = { side: 'before', shots: [], loops: {} }
  for (const [w, h, label] of [[1440, 900, '1440'], [390, 844, '390']]) {
    for (const scheme of ['light', 'dark']) {
      const ctx = await browser.newContext({ viewport: { width: w, height: h } })
      const loop = await driveTheLoop(ctx, scheme)
      const shot = `${label}-${scheme}.png`
      await ctx.pages()[0].screenshot({ path: join(outDir, shot) })
      facts.shots.push(shot)
      facts.loops[`${label}-${scheme}`] = loop
      await ctx.close()
    }
  }
  return facts
}

async function main() {
  const browser = await chromium.launch()
  const facts = side === 'before' ? await beforeSide(browser) : await afterSide(browser)
  facts.capturedAt = new Date().toISOString()
  facts.base = base
  facts.run = run
  facts.commit = process.env.CAPTURE_COMMIT ?? 'unknown'
  writeFileSync(factsFile, JSON.stringify(facts, null, 2))
  console.log(`viewer-cookie-capture (${side}): facts → ${factsFile}; shots: ${facts.shots.join(', ')}`)
  if (side === 'before' && Object.values(facts.loops).some((l) => !l.settled)) {
    console.error('BEFORE: the loop never settled on the 429 — the pair is not honest')
    process.exitCode = 1
  }
  if (side === 'after' && Object.values(facts.guard).some((v) => typeof v === 'number' && v > 1)) {
    console.error('AFTER: a second door pass fired after the landing — the guard failed')
    process.exitCode = 1
  }
  await browser.close()
}

main().catch((err) => { console.error(err); process.exit(1) })
