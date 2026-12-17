/**
 * The Awesome mount's brand binding (openspec update-vendored-allure-report
 * — the pin P5, design §7): the standalone `/testruns/{id}/report/awesome/`
 * mount has no wrapper and depends on `internal/reports/assets/brand.css`
 * alone. Since 3.34.1 the viewer injects its own styles at run time,
 * appended to <head> AFTER that file, with the same selectors it used to
 * meet at equal specificity — so the mirror wins by SPECIFICITY, and this
 * cell reads the computed values a reader sees, in both themes, on the
 * viewer's root, on a failed status chip and on the tree status bar:
 *
 *   • `--font-family` resolves to the app's type stack (IBM Plex Sans
 *     first — never the package's PTRootUIWebVF);
 *   • `--color-bg-canvas` and `--color-intent-primary-bg` equal the APP's
 *     values for the theme (read from web/src/styles/brand.css at test time
 *     — the sync law);
 *   • a failed status chip paints the TINTED pair
 *     (`--color-status-failed-bg-subtle` under `--color-status-failed-text`);
 *   • the tree status bar's computed font-size is 12px.
 *
 * With the mirror's selectors back at the package's own specificity (the
 * mutant M6) the package's indigo, font, solid chips and 11 px bar win and
 * every read reds. THE FIXTURE: journey-brand#1 in its own DEDICATED
 * project, made by the cell itself (idempotent by ref — the trace cell's
 * precedent): one failed and one passed result under one suite, so the
 * mount carries a failed chip and a tree status bar; nothing of it touches
 * the clean seed the visual baselines are taken on.
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Page } from '@playwright/test'
import { test, expect, collectFetchFailures } from './helpers'

const REF = 'journey-brand#1'
const PROJECT = 'journey-brand'

/** the repo root (this file lives in web/tests/journey) */
const ROOT = join(import.meta.dirname, '..', '..', '..')
const appBrand = readFileSync(join(ROOT, 'web', 'src', 'styles', 'brand.css'), 'utf8')
const mirrorBrand = readFileSync(join(ROOT, 'internal', 'reports', 'assets', 'brand.css'), 'utf8')

/** the declarations of a stylesheet's rule(s) whose selector list has the member */
function blockDecls(css: string, memberRe: RegExp): Record<string, string> {
  const text = css.replace(/\/\*[\s\S]*?\*\//g, '')
  const out: Record<string, string> = {}
  for (const m of text.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const members = m[1]!.split(',').map((s) => s.replace(/\s+/g, ' ').trim())
    if (!members.some((s) => memberRe.test(s))) continue
    for (const d of m[2]!.split(';')) {
      const i = d.indexOf(':')
      if (i > 0) out[d.slice(0, i).trim()] = d.slice(i + 1).replace(/\s+/g, ' ').trim()
    }
  }
  return out
}

/** the app's binding for one theme: a var() resolved one step through the ramp */
function appValue(theme: 'light' | 'dark', prop: string): string {
  const ramp = blockDecls(appBrand, /^:root$/)
  const block = blockDecls(appBrand, theme === 'dark' ? /^:root\[data-theme=['"]?dark['"]?\]$/ : /^:root:not\(\[data-theme=['"]?dark['"]?\]\)$/)
  const raw = block[prop] ?? ramp[prop]
  expect(raw, `the app's brand.css binds ${prop} (${theme})`).toBeTruthy()
  const v = /^var\((--[\w-]+)\)$/.exec(raw!)?.[1]
  return v ? ramp[v]! : raw!
}

/** the mount's type stack, first family (the mirror's mount-specific block) */
const mountFirstFamily = /--font-family:\s*"([^"]+)"/.exec(mirrorBrand)?.[1]

/** the fixture's run id, resolved by its external_ref through the list's filter */
async function brandRunId(page: Page): Promise<string | undefined> {
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=5&filter=${encodeURIComponent(`external_ref=='${REF}'`)}`)
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  return body.data?.find((r) => r.externalRef === REF)?.id
}

/** make the fixture once (idempotent by ref): one failed and one passed
 *  result under one suite, then the explicit finish */
async function ensureBrandFixture(page: Page): Promise<string> {
  const existing = await brandRunId(page)
  if (existing) return existing
  const base = `/api/v1/projects/${PROJECT}/testruns`
  const created = await page.request.post(base, { data: { external_ref: REF, title: 'Journey brand binding' } })
  expect(created.ok(), `${REF}: the fixture run creates in project ${PROJECT}`).toBe(true)
  const createdJson = (await created.json()) as { data?: { id: string }; id?: string }
  const run = createdJson.data?.id ?? createdJson.id
  const now = Date.now()
  const mk = (name: string, status: 'failed' | 'passed', i: number) => ({
    uuid: `journey-brand-${i}-${now}`,
    historyId: `journey-brand-${i}-${now}`,
    name,
    fullName: `com.journey.brand.BindingTest.${name}`,
    status,
    stage: 'finished',
    start: now + i * 100,
    stop: now + i * 100 + 400,
    labels: [{ name: 'suite', value: 'Journey / Brand' }],
    ...(status === 'failed' ? { statusDetails: { message: 'AssertionError: the journey brand fixture fails on purpose' } } : {}),
  })
  for (const [i, status] of (['failed', 'passed'] as const).entries()) {
    const res = mk(`paintsTheBinding_${status}`, status, i)
    const uploaded = await page.request.post(`${base}/${run}/results`, {
      multipart: { result: { name: `journey-brand-${i}-result.json`, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(res)) } },
    })
    expect(uploaded.ok(), `${REF}: result ${i} uploads`).toBe(true)
  }
  const finished = await page.request.post(`${base}/${run}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), `${REF}: the run finishes`).toBe(true)
  const id = await brandRunId(page)
  expect(id, `${REF}: the fixture run resolves by its ref after its making`).toBeTruthy()
  return id!
}

/** resolve colours on the page through a probe element (hex, oklch or a
 *  var() alike — the computed rgb is the comparable form) */
async function resolveColors(page: Page, css: string[]): Promise<string[]> {
  return page.evaluate((values) => {
    return values.map((v) => {
      const el = document.createElement('div')
      el.style.cssText = `position:absolute;visibility:hidden;background-color:${v}`
      document.body.appendChild(el)
      const out = getComputedStyle(el).backgroundColor
      el.remove()
      return out
    })
  }, css)
}

type MountRead = {
  theme: string
  /** the resolved --font-family on the root, and a tree title's computed font */
  rootFont: string
  titleFont: string
  canvas: string
  primary: string
  chipBg: string
  chipColor: string
  tintBg: string
  tintText: string
  barFontSize: string
}

/** the computed reads on the mount: the root's font and slots (as the
 *  cascade resolved them), the failed chip's paint, the tinted pair the
 *  chip should wear, and the tree status bar's size */
async function readMount(page: Page): Promise<MountRead> {
  const raw = await page.evaluate(() => {
    const doc = document.documentElement
    const chip = document.querySelector("[class*='styles_counter__'][class*='styles_status-failed__']")
    const bar = document.querySelector("[class*='styles_tree-status-bar__']")
    const title = document.querySelector('[data-testid=tree-leaf-title], [data-testid=tree-section-title]')
    return {
      theme: doc.getAttribute('data-theme') ?? '',
      rootFont: getComputedStyle(doc).getPropertyValue('--font-family').trim(),
      titleFont: title ? getComputedStyle(title).fontFamily : '',
      canvas: getComputedStyle(doc).getPropertyValue('--color-bg-canvas').trim(),
      primary: getComputedStyle(doc).getPropertyValue('--color-intent-primary-bg').trim(),
      chipBg: chip ? getComputedStyle(chip).backgroundColor : '',
      chipColor: chip ? getComputedStyle(chip).color : '',
      tintBgDecl: getComputedStyle(doc).getPropertyValue('--color-status-failed-bg-subtle').trim(),
      tintTextDecl: getComputedStyle(doc).getPropertyValue('--color-status-failed-text').trim(),
      barFontSize: bar ? getComputedStyle(bar).fontSize : '',
    }
  })
  const [tintBg, tintText] = await resolveColors(page, [raw.tintBgDecl, raw.tintTextDecl])
  const { tintBgDecl: _b, tintTextDecl: _t, ...rest } = raw
  void _b
  void _t
  return { ...rest, tintBg, tintText }
}

for (const theme of ['light', 'dark'] as const) {
  test(`the Awesome mount wears the app's brand — ${theme}`, async ({ page, clean }) => {
    const run = await ensureBrandFixture(page)
    await page.emulateMedia({ colorScheme: theme })
    await page.goto(`/testruns/${run}/report/awesome/`)
    await expect(page.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(), 'the Awesome viewer boots').toBeVisible({ timeout: 15_000 })
    // expand until the leaves render (the trace cell's rounds: an arrow
    // clicked before the tree hydrates toggles nothing)
    const leaf = page.locator('[data-testid="tree-leaf"]')
    for (let round = 0; round < 5 && (await leaf.count()) === 0; round++) {
      for (const arrow of await page.locator('[data-testid="tree-arrow"]').all()) {
        await arrow.click({ timeout: 1_000 }).catch(() => undefined)
      }
      await page.waitForTimeout(300)
    }
    await expect(leaf.first(), 'the tree expands').toBeVisible()
    await clean('the brand-binding mount boots with every fetch answered')

    const read = await readMount(page)
    expect(read.theme, `the mount's theme follows prefers-color-scheme (${theme})`).toBe(theme)

    // the type stack: the app's, never the package's face
    expect(mountFirstFamily, 'the mirror declares the mount type stack').toBeTruthy()
    expect(read.rootFont.startsWith(`"${mountFirstFamily}"`), `--font-family resolves to the app's type stack, got ${read.rootFont}`).toBe(true)
    expect(read.rootFont.includes('PTRootUI'), "the package's PTRootUIWebVF never wins").toBe(false)
    // and a tree title is PAINTED in it (the computed font of a rendered row)
    expect(read.titleFont.startsWith(`"${mountFirstFamily}"`), `a tree title renders in the app's type stack, got ${read.titleFont}`).toBe(true)

    // the canvas and the primary intent: the APP's values for the theme
    const [mountCanvas, mountPrimary] = await resolveColors(page, [read.canvas, read.primary])
    const [appCanvas, appPrimary] = await resolveColors(page, [appValue(theme, '--color-bg-canvas'), appValue(theme, '--color-intent-primary-bg')])
    expect(mountCanvas, `--color-bg-canvas is the app's for ${theme}`).toBe(appCanvas)
    expect(mountPrimary, `--color-intent-primary-bg is the app's for ${theme}`).toBe(appPrimary)

    // the failed chip: the TINTED pair
    expect(read.chipBg, 'a failed status chip paints --color-status-failed-bg-subtle').toBe(read.tintBg)
    expect(read.chipColor, 'a failed status chip prints --color-status-failed-text').toBe(read.tintText)

    // the tree status bar: the content floor
    expect(read.barFontSize, "the tree status bar's font-size is the content floor").toBe('12px')
  })
}

/** THE STATE ISOLATION (design §13, allure3#1318): the viewer scopes its
 *  stored state per report on a shared origin — two testruns' mounts open
 *  side by side in ONE context keep their own tree state. The click-through
 *  of the re-vendor reads it here (task 4.3's "two testruns' mounts side by
 *  side"): expand a group on the first mount, work the second, and read the
 *  first unchanged — and the other way round. The two runs are the seed's
 *  first two with results, resolved by the list — never a fixture of ours. */
test('two Awesome mounts side by side keep their own tree state', async ({ page, context, clean }) => {
  // the seed's newest testruns whose mount answers a report (a run with
  // no results — the compare counterparts — answers 404 by design)
  const res = await page.request.get(`/api/v1/projects/demo/testruns?limit=12`)
  const listed = ((await res.json()) as { data?: { id: string }[] }).data?.map((r) => r.id) ?? []
  const runs: string[] = []
  for (const id of listed) {
    const probe = await page.request.get(`/testruns/${id}/report/awesome/`)
    if (probe.ok() && (probe.headers()['content-type'] ?? '').startsWith('text/html')) runs.push(id)
    if (runs.length === 2) break
  }
  expect(runs.length, 'the seed carries at least two testruns with a report').toBe(2)
  const [first, second] = runs as [string, string]

  const open = async (run: string): Promise<Page> => {
    const p = await context.newPage()
    const failures = collectFetchFailures(p)
    await p.goto(`/testruns/${run}/report/awesome/`)
    await expect(p.locator('[data-testid="tree-arrow"], [data-testid="tree-leaf"]').first(), 'the mount boots').toBeVisible({ timeout: 15_000 })
    await p.waitForTimeout(500)
    expect(failures, 'the second mount boots with every fetch answered').toEqual([])
    return p
  }
  const a = await open(first)
  const b = await open(second)
  // a tab is worked only in front (a background tab's clicks are not a
  // reader's), and expanded by rounds until leaves render (nested groups)
  const leavesOf = (p: Page) => p.locator('[data-testid="tree-leaf"]')
  // expand by rounds while no leaf renders (a group already expanded — a
  // single-suite tree opens itself — is left alone: its arrow would collapse it)
  const expandUntilLeaves = async (p: Page): Promise<void> => {
    await p.bringToFront()
    for (let round = 0; round < 5 && (await leavesOf(p).count()) === 0; round++) {
      for (const arrow of await p.locator('[data-testid="tree-arrow"]').all()) {
        await arrow.click({ timeout: 1_000 }).catch(() => undefined)
      }
      await p.waitForTimeout(300)
    }
  }
  await expandUntilLeaves(a)
  await expect(leavesOf(a).first(), 'the first mount shows its leaves').toBeVisible()
  const leavesA = await leavesOf(a).count()

  // work the second mount into the OPPOSITE tree state — collapsed — by
  // its own arrow (a result page would navigate the standalone layout away
  // from the tree: the tree's state is the law's subject)
  await b.bringToFront()
  await expandUntilLeaves(b)
  await b.locator('[data-testid="tree-arrow"]').first().click()
  await b.waitForTimeout(300)
  expect(await leavesOf(b).count(), 'the second mount is worked into the collapsed state').toBe(0)

  // each mount keeps its own state: the first still shows its leaves after
  // the second was worked, and the second stays collapsed when the first
  // comes to front (the viewer scopes its stored state per report —
  // allure3#1318 — on this one shared origin)
  await a.bringToFront()
  await a.waitForTimeout(300)
  expect(await leavesOf(a).count(), 'the first mount keeps the leaves it showed').toBe(leavesA)
  await b.bringToFront()
  await b.waitForTimeout(300)
  expect(await leavesOf(b).count(), 'the second mount keeps the state it was worked into').toBe(0)
  expect(await leavesOf(a).count(), 'the first mount is unchanged after the second came to front').toBe(leavesA)
  await clean('two mounts side by side')
  await a.close()
  await b.close()
})
