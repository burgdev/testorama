/**
 * xss.e2e.ts — the XSS-payload battery journey (openspec
 * add-security-gates task 8.6, web-hardening spec "Ingested content is
 * untrusted"): a fixture run (seed-journey.sh journey-xss#1/#2) whose
 * every ingestible text field carries a LIVE payload — script tags,
 * event-handler attributes, javascript: URLs, SVG-with-script, HTML and
 * Markdown injection — plus script-carrying HTML/SVG attachments.
 *
 * THE assertion is absence: walking the testrun report, the results
 * tree, the case detail, the compare view and the attachment previews,
 * NO dialog ever fires and NO console marker (tor-xss-*) ever appears —
 * payloads render as literal text. The fixture's payloads call
 * console.warn('tor-xss-…') / alert('tor-xss-…') when they execute;
 * execution anywhere fails this journey.
 */
import { test, expect, appReady, expandGroup } from './helpers'
import type { APIRequestContext, Page } from '@playwright/test'

const PROJECT = 'demo'

/** the per-test marker sink: any executed payload lands here */
let markers: string[] = []

function armMarkerGuards(page: Page) {
  markers = []
  page.on('dialog', (d) => {
    markers.push(`dialog:${d.message()}`)
    void d.dismiss().catch(() => {})
  })
  page.on('console', (msg) => {
    const text = msg.text()
    if (text.includes('tor-xss')) markers.push(`console:${text.slice(0, 120)}`)
  })
  page.on('pageerror', (err) => {
    const text = String(err)
    if (text.includes('tor-xss')) markers.push(`pageerror:${text.slice(0, 120)}`)
  })
}

/** the closing assertion of every journey below */
function assertNoPayloadExecuted(where: string) {
  expect(
    markers,
    `${where}: a payload EXECUTED (dialog/console marker fired) — ingested content must render as text`,
  ).toEqual([])
}

/** open the fixture run's report and select the payload-named result */
async function openPayloadResult(page: Page, runId: string) {
  await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
  await appReady(page)
  await expect(page.getByTestId('testrun-report')).toBeVisible()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()
  await expandGroup(page, "<svg onload=console.warn('tor-xss-suite')>")
  const leaf = page.locator('[data-testid^="tree-node-"]').filter({ hasText: 'onerror=console.warn' })
  await expect(leaf.first()).toBeVisible()
  await leaf.first().click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
}

/** the seeded XSS runs' ids (created once per suite by seed-journey.sh) */
async function xssRunIds(request: APIRequestContext): Promise<{ a: string; b: string }> {
  const res = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=100`)
  expect(res.status()).toBe(200)
  // the list envelope is a BARE data array (no items wrapper)
  const body = (await res.json()) as { data?: Array<{ id: string; externalRef?: string }> }
  const items = body.data ?? []
  const pick = (ref: string) => {
    const hit = items.find((i) => i.externalRef === ref)
    expect(hit, `the seeded ${ref} run must exist (seed-journey.sh)`).toBeTruthy()
    return hit!.id
  }
  return { a: pick('journey-xss#1'), b: pick('journey-xss#2') }
}

test.beforeEach(({ page }) => {
  // the guards arm BEFORE any navigation: a payload firing during load
  // fails the test that was loading it
  armMarkerGuards(page)
})

test('report + results tree: payload names, labels and trace render as text', async ({ page, request }) => {
  const ids = await xssRunIds(request)
  await openPayloadResult(page, ids.a)

  // the payload SUITE label is a tree group node (text, never markup)
  const suiteNode = page.locator('[data-testid^="tree-node-"]').filter({
    hasText: "svg onload=console.warn('tor-xss-suite')",
  })
  await expect(suiteNode.first()).toBeVisible()

  // the detail pane shows the payload fields as literal text: the
  // message block (statusDetails), the parameter value and the trace
  // sample (the description field is not part of the allure2 result
  // wire shape — name/fullName/labels/params/steps/message/trace cover
  // the ingestible surface)
  const detail = page.getByTestId('composed-result-detail')
  await expect(detail.getByText('tor-xss-message').first()).toBeVisible()
  await expect(detail.getByText('tor-xss-paramval').first()).toBeVisible()
  await expect(detail.getByText('tor-xss-step').first()).toBeVisible()

  assertNoPayloadExecuted('report + results tree')
})

test('attachment views: script-carrying HTML and SVG never execute', async ({ page, request }) => {
  const ids = await xssRunIds(request)
  await openPayloadResult(page, ids.a)

  // SVG attachment: classified image → <img> context (scripts in SVG
  // documents never execute under <img>); the payload NAME renders as
  // the chip text
  const svgChip = page.getByTestId('att-chip-image').filter({ hasText: 'tor-xss-attname' })
  await expect(svgChip.first()).toBeVisible()
  await svgChip.first().click()
  await expect(page.getByTestId('att-preview-image').first()).toBeVisible()

  // HTML attachment: the sandboxed iframe — the PAGE renders, scripts
  // stay inert, the app's top window is unreachable from the frame
  const htmlChip = page.getByTestId('att-chip-html')
  await expect(htmlChip.first()).toBeVisible()
  await htmlChip.first().click()
  await expect(page.getByTestId('att-preview-html').first()).toBeVisible()
  await expect(page.locator('iframe.att-html-frame').first()).toHaveAttribute('sandbox', '')
  const frame = page.frameLocator('iframe.att-html-frame').first()
  await expect(frame.locator('#tor-xss-marker')).toBeVisible({ timeout: 10_000 })
  const appSide = await page.evaluate(() => ({
    top: (window as unknown as Record<string, unknown>).__torXssPwned ?? null,
  }))
  expect(appSide.top, 'the html payload reached window.top').toBeNull()

  assertNoPayloadExecuted('attachment views')
})

test('case detail: the payload fullName renders as text', async ({ page, request }) => {
  const res = await request.get(`/api/v1/projects/${PROJECT}/testcases?limit=200`)
  expect(res.status()).toBe(200)
  const body = (await res.json()) as { data?: Array<{ id: string; fullName?: string }> }
  const hit = (body.data ?? []).find((c) => (c.fullName ?? '').includes('tor-xss-fullname'))
  expect(hit, 'the payload case must exist after the fixture ingest').toBeTruthy()
  await page.goto(`/projects/${PROJECT}/testcases/${hit!.id}`)
  await appReady(page)
  await expect(page.getByText('tor-xss-fullname').first()).toBeVisible()

  assertNoPayloadExecuted('case detail')
})

test('compare: payload-named results in both panes, still text', async ({ page, request }) => {
  const ids = await xssRunIds(request)
  // the run-pairing compare page (cross-run): payload names in the panes
  await page.goto(`/projects/${PROJECT}/testruns/${ids.a}/compare`)
  await appReady(page)
  await expect(page.getByText('onerror=console.warn').first()).toBeVisible({ timeout: 15_000 })

  assertNoPayloadExecuted('compare view')
})
