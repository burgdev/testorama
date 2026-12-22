/**
 * Journey: the in-app docs links resolve against the docs origin
 * (openspec fix-in-app-docs-links-origin, design 6 P6 and design 8;
 * tasks 3.5 and 4.1 to 4.4): the three docs links read on the BUILT app,
 * as the browser resolves them.
 *
 * THE DEFECT: the docs link registry's values are site paths of the docs
 * deployment, which lives on ANOTHER origin than the app; a value bound
 * as an href resolves against the APP's origin, and the app answers its
 * own 404 (the owner's report of Dec 22).
 *
 * THE THREE SURFACES, each staged by the cell itself (design 6):
 *   1. the detection policy form, by a URL walk-in (the
 *      settings-detection-policy.e2e.ts shape): the policy help, anchored
 *      at the guide's own section;
 *   2. a project with no testrun: the cell's own by name when an earlier
 *      run left one (recognized again and reused), else the seed's when it
 *      carries one, else one the cell creates through the public API (no
 *      route removes a project: it stays on the scratch server; the
 *      milestone-picker-keyboard-model.e2e.ts shape): the empty testruns
 *      state's "See the upload guide";
 *   3. the signed-in tokens section, by network fixtures (the
 *      product-follow-ups-batch-3.e2e.ts J5 and prefs-after-capture.mjs
 *      precedent: the /me probe answered kind=user and the tokens read
 *      answered by the route layer): the MCP hint's "agent guide".
 *
 * WHAT IS READ, AND WHEN (A18: the base's cell reds, so a cell that
 * asserts first leaves no picture): TWO PHASES. First every surface, in
 * turn: staged, every clip WRITTEN (the link's own block, then its
 * surface's block, each file's sha256 logged), axe over the surface
 * (logged), the link's `href` PROPERTY (the browser's resolved absolute
 * URL, never the attribute string), its `target`, its `rel` and its
 * words read and logged, and the page's docs paths on the app's own
 * origin read. THEN the assertions, per surface and soft (so the base's
 * one red names all three): the href equals the docs URL, `target` is
 * _blank, `rel` carries noopener noreferrer, the words are unchanged,
 * axe reads zero violations, and no anchor on the page resolves a docs
 * path on the app's own origin.
 *
 * THE EVIDENCE PAIR (design 8; R-RL1: never committed):
 * DOCS_LINKS_PAIRS_DIR=<dir> keeps each clip for one side, the BEFORE
 * (the change's base on main) and the AFTER (the reviewed tip) in two
 * directories, both shot by this one recipe on the same port; the run's
 * log names each clip's sha256, and the pair is pixel-identical where
 * the sha256s are equal. Without the variable the clips go to the test's
 * own output directory alone.
 *
 * ON THE BASE, RED: each link's property reads
 * http://127.0.0.1:<port><site path>, the two links carry neither target
 * nor rel, and the origin walk names them. GREEN under the cure. THE
 * MUTANT M6 (the resolver's base removed) reads the base's answers again.
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Locator, Page } from '@playwright/test'
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

/** the docs deployment's origin and base, by literal (the pin's own words) */
const DOCS = 'https://burgdev.github.io/testorama'
/** the docs site's sections: a URL on the APP's origin under one of these
 *  is a docs path resolved against the wrong origin (the registry's site
 *  paths all live under them; the API reference is its one page route) */
const DOCS_SECTIONS = String.raw`^\/(?:quick-start|concepts|guides|send-results|self-hosting|developers|reference)(?:\/|$)|^\/api\/testorama-api$`
/** the cell's own project: created once, recognized by its name on every
 *  later run and reused (no route removes a project) */
const OWN_NAME = 'zz docs links empty'
const PAIRS = process.env.DOCS_LINKS_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })

const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

/** the docs paths the page resolves on the app's own origin: every anchor's
 *  href PROPERTY, read by the browser */
async function docsPathsOnAppOrigin(page: Page): Promise<string[]> {
  return page.evaluate((pattern) => {
    const sections = new RegExp(pattern)
    return [...document.querySelectorAll('a[href]')]
      .map((a) => (a as HTMLAnchorElement).href)
      .filter((href) => {
        const u = new URL(href)
        return u.origin === location.origin && sections.test(u.pathname)
      })
  }, DOCS_SECTIONS)
}

/** the link as the browser holds it: the resolved property, the attributes */
function readLink(link: Locator): Promise<{ href: string; target: string | null; rel: string | null; words: string }> {
  return link.evaluate((a) => ({
    href: (a as HTMLAnchorElement).href,
    target: a.getAttribute('target'),
    rel: a.getAttribute('rel'),
    words: (a.textContent ?? '').replace(/\s+/g, ' ').trim(),
  }))
}

/** one clip, written to the test's output and, under DOCS_LINKS_PAIRS_DIR,
 *  to the pair's directory too: ONE capture, two copies (the same bytes) */
async function clip(target: Locator, name: string): Promise<void> {
  const out = test.info().outputPath(`${name}.png`)
  const bytes = await target.screenshot({ path: out })
  let kept = ''
  if (PAIRS) {
    kept = join(PAIRS, `${name}.png`)
    writeFileSync(kept, bytes)
  }
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${sha256(bytes)}${kept ? `, kept at ${kept}` : ''}`)
}

/** axe over the surface, the battery's standing shape: zero violations
 *  gated; the incomplete bucket is reported, never gated. The surface is
 *  found by Playwright's selector engine (sections nest: the nearest
 *  ancestor, not every `section:has(...)`), tagged for axe's CSS `include`
 *  and untagged after the scan; the clips are taken before the tag */
async function scan(page: Page, surface: Locator, id: string): Promise<string[]> {
  await surface.evaluate((el, mark) => el.setAttribute('data-docs-links-surface', mark), id)
  try {
    const results = await new AxeBuilder({ page }).include(`[data-docs-links-surface="${id}"]`).analyze()
    const violations = results.violations.map((v) => `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`)
    const incomplete = results.incomplete.map((v) => `${v.id} x${v.nodes.length}`)
    console.log(`axe ${id}: ${results.passes.length} rules passed, ${results.violations.length} violations ${JSON.stringify(violations)}; incomplete (reported, not gated) ${JSON.stringify(incomplete)}`)
    return violations
  } finally {
    await surface.evaluate((el) => el.removeAttribute('data-docs-links-surface')).catch(() => {})
  }
}

/** the project with no testrun: the cell's own by name when an earlier run
 *  left one (recognized again and reused, never picked up as an anonymous
 *  empty project: the same project on every run), else the seed's when it
 *  carries one, else created through the public API (it then stays: no
 *  route removes a project, and the next run recognizes it) */
async function projectWithNoTestrun(request: APIRequestContext): Promise<{ id: string; found: string }> {
  const api = (project: string) => `/api/v1/projects/${encodeURIComponent(project)}`
  const list = (await (await request.get('/api/v1/projects')).json()).data as { id: string; name?: string }[]
  const own = list.find((p) => p.name === OWN_NAME)
  if (own) return { id: own.id, found: 'the cell\'s own project, recognized by its name and reused' }
  for (const p of list) {
    const runs = (await (await request.get(`${api(p.id)}/testruns?limit=1`)).json()) as { page?: { total?: number } }
    if ((runs.page?.total ?? 1) === 0) return { id: p.id, found: 'the seed carries a project with no testrun' }
  }
  const created = await request.post('/api/v1/projects', {
    data: { name: OWN_NAME, description: 'journey-created (docsLinks.e2e.ts): the project with no testrun' },
  })
  expect([200, 201], 'the project with no testrun is created through the public API').toContain(created.status())
  return { id: ((await created.json()) as { data: { id: string } }).data.id, found: 'created through the public API' }
}

/** one surface's facts, read on its page before anything asserts */
async function visit(page: Page, s: Surface, project: string): Promise<void> {
  await s.stage(page, project)
  const link = page.locator(s.link)
  await expect(link, `${s.id}: the link renders`).toBeVisible()

  // 1. every clip first (the base's cell reds below: the picture stays)
  await clip(page.locator(s.block), `${s.id}-link`)
  await clip(page.locator(s.surface), `${s.id}-surface`)

  // 2. axe over the surface, logged before anything asserts
  s.violations = await scan(page, page.locator(s.surface), s.id)

  // 3. the facts, read and logged before anything asserts
  s.facts = await readLink(link)
  s.onAppOrigin = await docsPathsOnAppOrigin(page)
  console.log(`${s.id}: href property ${s.facts.href}; target ${JSON.stringify(s.facts.target)}; rel ${JSON.stringify(s.facts.rel)}; words ${JSON.stringify(s.facts.words)}; theme ${await page.evaluate(() => document.documentElement.dataset.theme ?? '')}; docs paths on the app's own origin ${JSON.stringify(s.onAppOrigin)}`)
}

type Surface = {
  /** the clips' name prefix */
  id: string
  /** the link, unique on its page */
  link: string
  /** the link's own block (the tight clip) */
  block: string
  /** the surface's block (the wide clip; axe's include) */
  surface: string
  /** the docs URL, by literal */
  href: string
  /** the link's words */
  words: string
  stage: (page: Page, project: string) => Promise<void>
  // filled by `visit`, read by the assertions
  facts?: { href: string; target: string | null; rel: string | null; words: string }
  violations?: string[]
  onAppOrigin?: string[]
}

const SURFACES: Surface[] = [
  {
    id: 'policy-help',
    link: '[data-testid="detection-policy-help"]',
    block: '[data-testid="detection-policy-help"]',
    surface: '[data-testid="detection-policy-form"] .card-head',
    href: `${DOCS}/guides/js-detectors/#add-the-detector-to-a-policy`,
    words: 'How policies pick detectors',
    stage: async (page, project) => {
      await page.goto(`/settings?scope=project&section=detection-policy&project=${encodeURIComponent(project)}`)
      await appReady(page)
      await expect(page.getByTestId('detection-policy-form')).toBeVisible()
    },
  },
  {
    id: 'upload-guide',
    link: '[data-testid="testruns-empty-upload"] a',
    block: '[data-testid="testruns-empty-upload"] a',
    surface: '[data-testid="testruns-empty-upload"]',
    href: `${DOCS}/send-results/cli/`,
    words: 'See the upload guide',
    stage: async (page, project) => {
      await page.goto(`/projects/${encodeURIComponent(project)}/testruns`)
      await appReady(page)
      await expect(page).toHaveURL((u) => u.pathname.includes(`/projects/${encodeURIComponent(project)}/`))
      await expect(page.getByTestId('testruns-empty-upload')).toBeVisible()
    },
  },
  {
    id: 'agent-guide',
    link: 'p.mcp-hint a',
    block: 'p.mcp-hint',
    surface: 'xpath=//p[contains(@class,"mcp-hint")]/ancestor::section[1]',
    href: `${DOCS}/developers/mcp/`,
    words: 'agent guide',
    stage: async (page) => {
      // the signed-in session by network fixtures: the /me probe answered
      // kind=user, the tokens read answered by the route layer (the
      // scratch server has no login door); the prefs read too, so the
      // sync line's fetch fails nowhere
      await page.route('**/api/v1/me', (route) =>
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              kind: 'user',
              user: { id: 'usr_docs_links', login: 'docs-links', display_name: 'Docs Links', email: 'docs-links@example.test', is_admin: false, created_at: 1 },
              global_admin: false,
              groups: [],
              projects: [],
            },
          }),
        }),
      )
      await page.route('**/api/v1/me/tokens', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [] }) }))
      await page.route('**/api/v1/me/prefs', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [] }) }))
      await page.goto('/preferences/tokens')
      await appReady(page)
      await expect(page).toHaveURL((u) => u.pathname === '/preferences/tokens')
    },
  },
]

test('the three in-app docs links resolve against the docs origin in a new tab; no docs path on the app\'s own origin', async ({ page, request, clean }) => {
  test.setTimeout(90_000)
  const project = await projectWithNoTestrun(request)
  console.log(`world: the project with no testrun is "${project.id}" (${project.found})`)

  // PHASE 1: every surface staged, clipped, scanned and read, nothing asserted
  for (const s of SURFACES) await visit(page, s, project.id)

  // PHASE 2: the assertions, per surface and soft (the base's one red names all three)
  const stray: string[] = []
  for (const s of SURFACES) {
    const facts = s.facts!
    expect.soft(facts.href, `${s.id}: the href property is the docs URL`).toBe(s.href)
    expect.soft(facts.target, `${s.id}: a new tab`).toBe('_blank')
    expect.soft(facts.rel, `${s.id}: the off-site rel`).toBe('noopener noreferrer')
    expect.soft(facts.words, `${s.id}: the words unchanged`).toContain(s.words)
    expect.soft(s.violations, `${s.id}: axe reads zero violations over the surface`).toEqual([])
    expect.soft(s.onAppOrigin, `${s.id}: no anchor resolves a docs path on the app's own origin`).toEqual([])
    stray.push(...(s.onAppOrigin ?? []).map((href) => `${s.id}: ${href}`))
  }
  expect(stray, 'no anchor on any of the three surfaces resolves a docs path on the app\'s own origin').toEqual([])
  clean('the three surfaces: zero failed fetches')
})
