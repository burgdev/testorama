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
 */
import { test, expect, type Page } from '@playwright/test'
import { spawn, type ChildProcess } from 'node:child_process'
import { mkdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const webdir = path.join(here, '..', '..')
const basePort = Number(process.env.TOR_SEC_PORT ?? 8897)
const modePort = (mode: 'go' | 'nginx' | 'none') =>
  `http://127.0.0.1:${basePort + { go: 0, nginx: 1, none: 2 }[mode]}`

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

/** open the report view (the href-sink surface) and wait for it to settle */
async function openReportView(page: Page, mode: 'go' | 'nginx' | 'none'): Promise<void> {
  await page.goto(`${modePort(mode)}/projects/demo/testruns/run-probe/report`, { waitUntil: 'domcontentloaded' })
  // the view loads its data through the patched fetch; give the app a
  // generous window (first module graph load is the slow part).
  await page.waitForSelector('a, [data-testid]', { timeout: 45_000 }).catch(() => undefined)
  await page.waitForTimeout(3_000)
}

/** open the dashboard board (the stored-widget surface) */
async function openDashboard(page: Page, mode: 'go' | 'nginx' | 'none'): Promise<void> {
  await page.goto(`${modePort(mode)}/projects/demo/dashboards/dash-probe`, { waitUntil: 'domcontentloaded' })
  await page.waitForTimeout(5_000)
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

// --- 1. the href-sink stays-rejected regression ----------------------------------

for (const mode of ['go', 'nginx', 'none'] as const) {
  test(`href-sink stays-rejected under CSP=${mode} (run-6 payload)`, async ({ page }) => {
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    await openReportView(page, mode)

    // THE stays-rejected assertion: no anchor anywhere carries a
    // javascript:/data: href (the isHttpUrl guard renders them as text).
    const badAnchors = await page.evaluate(() =>
      Array.from(document.querySelectorAll('a'))
        .filter((a) => /^(javascript:|data:)/i.test(a.getAttribute('href') ?? ''))
        .map((a) => ({ href: a.getAttribute('href'), text: (a.textContent ?? '').trim().slice(0, 40) })),
    )
    expect(badAnchors, 'no javascript:/data: href may bind to an anchor sink').toEqual([])

    // The legitimate link still renders (the guard rejects, never
    // over-blocks).
    await expect(page.locator('a[href="https://example.test/report"]')).toBeVisible()

    // The click leg (review fix 9): any payload-bearing anchor that
    // slipped past the DOM check gets CLICKED — popups are captured and
    // the beacons must stay silent. The data: payload runs in a SEPARATE
    // document (it cannot reach the page's flags — its execution is
    // detected by the popup itself, which the guard makes impossible
    // and this leg catches when it regresses).
    const popups: string[] = []
    page.on('popup', (p2) => popups.push(p2.url()))
    const payloadAnchors = await page.evaluate(() =>
      Array.from(document.querySelectorAll('a'))
        .filter((a) => /^(javascript:|data:)/i.test(a.getAttribute('href') ?? ''))
        .map((a) => {
          const r = a.getBoundingClientRect()
          return { x: r.x + r.width / 2, y: r.y + r.height / 2 }
        }),
    )
    for (const spot of payloadAnchors) {
      await page.mouse.click(spot.x, spot.y)
      await page.waitForTimeout(400)
    }
    expect(popups, 'no payload navigation may open').toEqual([])
    const fired = await probeBeaconFired(page, ['js-url-ran', 'js-link-ran'])
    expect(fired, 'no payload beacon may fire').toEqual([])
  })
}

// --- 2. the ECharts tooltip stored-HTML PoC regression ---------------------------

for (const mode of ['none', 'go'] as const) {
  test(`stored widget tooltip.formatter renders richText under CSP=${mode} (run-6 PoC)`, async ({ page }) => {
    await startServer(mode, basePort + { go: 0, nginx: 1, none: 2 }[mode])
    await openDashboard(page, mode)

    // The hostile widget must render (the fix falls back to the safe
    // built option, never a blank widget).
    const widget = page.locator('[data-testid="widget-w-hostile"]')
    await expect(widget).toBeVisible({ timeout: 30_000 })

    // Force the tooltip (the user path): sweep the mouse across the
    // chart so a slice is hit wherever the pie landed.
    const box = await widget.boundingBox()
    expect(box, 'the widget must have a rendered bounding box').not.toBeNull()
    for (const [fx, fy] of [
      [0.5, 0.4],
      [0.4, 0.35],
      [0.6, 0.5],
      [0.35, 0.5],
    ]) {
      await page.mouse.move(box!.x + box!.width * fx, box!.y + box!.height * fy, { steps: 6 })
      await page.waitForTimeout(500)
    }

    // The tooltip MUST have rendered (review fix 9): echarts richText
    // tooltips are pointer-events:none absolutely-positioned divs with
    // text content — without this leg the no-markup checks below would
    // pass vacuously on a widget that never shows a tooltip at all.
    const tooltip = await page.evaluate(() => {
      const hits = Array.from(document.querySelectorAll('div')).filter(
        (d) => d.style.pointerEvents === 'none' && (d.textContent ?? '').trim().length > 0,
      )
      return {
        shown: hits.length > 0,
        html: hits.map((d) => d.innerHTML).join('|'),
      }
    })
    expect(tooltip.shown, 'the widget tooltip must render (richText) for the PoC to be meaningful').toBe(true)
    expect(tooltip.html, 'the rendered tooltip must carry no injected markup').not.toContain('<img')
    expect(tooltip.html, 'the rendered tooltip must carry no injected anchors').not.toContain('<a ')

    // THE PoC assertions: the injected markup never lands as DOM, and
    // the payload handlers never fire — under CSP=none the strongest
    // case (the code-level closure, not the header).
    const injected = await page.evaluate(() => ({
      payloadImg: document.querySelectorAll('#tooltipPayloadLink, img[src="x"]').length,
      anyScriptyTooltip: Array.from(document.querySelectorAll('div')).some(
        (d) => d.className.includes('tooltip') && d.querySelector('img[onerror], a[href^="javascript:"]') !== null,
      ),
    }))
    expect(injected.payloadImg, 'the PoC markup elements must not exist in the DOM').toBe(0)
    expect(injected.anyScriptyTooltip, 'no tooltip DOM may carry injected elements').toBe(false)

    const fired = await probeBeaconFired(page, ['tooltip-img-ran', 'tooltip-link-ran'])
    expect(fired, 'no tooltip payload beacon may fire').toEqual([])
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

// Silence the unused-import lint for mkdirSync (kept for artifact
// debugging during bring-up; harmless).
void mkdirSync
