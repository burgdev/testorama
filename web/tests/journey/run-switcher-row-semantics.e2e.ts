/**
 * fix-run-switcher-row-semantics (U2, U3; design 4, pins 4 and 6): the run
 * switcher's open panel under axe at EVERY impact level, both themes at 390
 * with touch, and every option's accessible name as Chromium computes it:
 * the row's own words, space-joined (the row's FLEX layout is the join:
 * adjacent inline spans would glue).
 *
 * Cells (the shell's trail switcher, by testid): on a journey-created
 * testrun, LIVE at its creation (its row is the active one at open and
 * carries the live word), at open, with a quick filter that matches nothing
 * and with the scope toggled (every run of the project listed: every option
 * read, the active one's included); and on a testrun carrying a label chip
 * (created here with run properties; the cell's stated precondition, read
 * as a stable fact off the detail wire before the panel opens). In each
 * state: the scan over `.tor-pop`, gated on aria-required-children,
 * label-content-name-mismatch, aria-allowed-role, nested-interactive and
 * color-contrast; the names by the role query (exact) and from Chromium's
 * own tree (CDP), the expected name built from the row's OWN parts, never
 * hand-typed. The active row's quiet words' computed colour is read against
 * the secondary text token in each theme (U1's evidence, design 7).
 *
 * THE SCAN is a sibling of ds-runs-narrow.e2e.ts's `scanPanel` (that file
 * is another lane's zone while that lane runs: read and mirrored, never
 * imported).
 *
 * A testrun's identity is (project, external_ref): the create is idempotent
 * per ref, so the switcher's scoped lineage ("Only ref X") lists the current
 * row alone, as the UI review's page did (nRows 1); the toggled scope
 * ("All runs") is the many-row read.
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Page } from '@playwright/test'

const PROJECT = 'demo'
const PANEL = '.tor-pop'
const OPTIONS = `${PANEL} [role="option"]`
/** the rules the pins gate, at every impact level; any OTHER rule's finding
 *  over the panel is reported in the record, never swallowed */
const AXE_GATED = ['aria-required-children', 'label-content-name-mismatch', 'aria-allowed-role', 'nested-interactive', 'color-contrast']
const AXE_IMPACTS = ['minor', 'moderate', 'serious', 'critical']
/** U1: the tier the active row's quiet words read (never the muted tier on
 *  the hover fill) */
const SECONDARY = '--color-text-secondary'
const QUIET_WORDS = ['.rs-when', '.rs-mark-base', '.rs-mark-hidden']
const NO_MATCH = 'zzz-no-testrun-carries-this-word'

type CellTheme = 'light' | 'dark'
type AxeResult = Awaited<ReturnType<AxeBuilder['analyze']>>
type AxeViolation = AxeResult['violations'][number]
type RunDetail = { id: string; lifecycle: string; verdict?: string; counters?: { total: number }; properties?: Record<string, string> }

// ── the cells' world: two testruns, created once ──────────────────────────

const world: { live: string; chip: string } = { live: '', chip: '' }
const STAMP = Date.now().toString(36)

async function createTestrun(request: APIRequestContext, ref: string, title: string): Promise<string> {
  const r = await request.post(`/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: ref, title } })
  expect([200, 201], `create ${ref}: ${r.status()}`).toContain(r.status())
  const body = (await r.json()) as { data?: { id: string } | null; id?: string }
  const id = body.data?.id ?? body.id
  expect(id, `create ${ref}: the answer carries an id`).toBeTruthy()
  return id!
}

/** three results (two passed, one failed): the demo seed's own wire (the
 *  JSON array body), STAMP-scoped by name, historyId and statusDetails so
 *  no earlier journey's defect or mute on demo's api/login collides */
async function postResults(request: APIRequestContext, id: string, tag: string): Promise<void> {
  const start = Date.now() - 60_000
  const prefix = `rsw-sem-${STAMP}-${tag}`
  const results = [
    {
      uuid: `${prefix}-checkout`,
      historyId: `${prefix}-checkout`,
      name: `${prefix}/checkout`,
      status: 'passed',
      stage: 'finished',
      start,
      stop: start + 900,
    },
    {
      uuid: `${prefix}-login`,
      historyId: `${prefix}-login`,
      name: `${prefix}/login`,
      status: 'failed',
      stage: 'finished',
      statusDetails: {
        message: `rsw-sem failure ${STAMP} ${tag}`,
        trace: `Error: rsw-sem failure ${STAMP} ${tag}\n    at rswSem (${prefix}.spec.ts:1:1)`,
      },
      start: start + 2000,
      stop: start + 3300,
    },
    {
      uuid: `${prefix}-smoke`,
      historyId: `${prefix}-smoke`,
      name: `${prefix}/smoke`,
      status: 'passed',
      stage: 'finished',
      start: start + 4000,
      stop: start + 7000,
    },
  ]
  const r = await request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, { data: results })
  expect(r.status(), `the results of ${tag}`).toBe(200)
}

/** the run's properties: the Allure environment.properties part (the
 *  history seed's own wire): the row's label chips */
async function postProperties(request: APIRequestContext, id: string, properties: Record<string, string>): Promise<void> {
  const text = `${Object.entries(properties).map(([k, v]) => `${k}=${v}`).join('\n')}\n`
  const r = await request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, {
    multipart: { file: { name: 'environment.properties', mimeType: 'text/plain', buffer: Buffer.from(text) } },
  })
  expect(r.status(), 'the run properties').toBe(200)
}

async function detail(request: APIRequestContext, id: string): Promise<RunDetail> {
  const r = await request.get(`/api/v1/projects/${PROJECT}/testruns/${id}`)
  expect(r.status(), `the detail of ${id}`).toBe(200)
  const body = (await r.json()) as { data?: RunDetail }
  return body.data!
}

test.beforeAll(async ({ request }) => {
  // LIVE: a journey-created testrun is live at its creation (the server's
  // own tests pin it); its results never finish it
  world.live = await createTestrun(request, `rsw-sem-live-${STAMP}`, 'Row semantics: the live testrun')
  await postResults(request, world.live, 'rswlive')
  // CHIP: finished, carrying run properties (the row prints them as chips)
  world.chip = await createTestrun(request, `rsw-sem-chip-${STAMP}`, 'Row semantics: the chip testrun')
  await postResults(request, world.chip, 'rswchip')
  await postProperties(request, world.chip, { branch: 'main', 'env.browser': 'chromium' })
  const finished = await request.post(`/api/v1/projects/${PROJECT}/testruns/${world.chip}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.status(), 'the chip testrun finishes').toBe(200)
  console.log(`world: live ${world.live}, chip ${world.chip} (project ${PROJECT}, stamp ${STAMP})`)
})

// ── the reads ─────────────────────────────────────────────────────────────

/** the panel's scan: axe over `.tor-pop`, NO impact filtered; the impacts
 *  the scan actually covered come back with it (axe blanks `impact` on
 *  passing and inapplicable results, so each rule that ran is read its own
 *  metadata). color-contrast's INCOMPLETE nodes: a MEASURED ratio under the
 *  needed one reds the cell, a node axe could not measure comes back
 *  `unverified` for the record (never swallowed) */
async function scanPanel(page: Page, theme: CellTheme, cell: string) {
  await expect(page.locator('html'), `${cell}: the theme before the scan`).toHaveAttribute('data-theme', theme)
  const results = await new AxeBuilder({ page }).include(PANEL).analyze()
  const line = (v: AxeViolation): string => `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`
  const ran = new Set<string>()
  for (const bucket of [results.passes, results.violations, results.incomplete, results.inapplicable]) {
    for (const v of bucket) ran.add(v.id)
  }
  const meta = await page.evaluate(
    () => ((window as unknown as { axe?: { _audit?: { rules: { id: string; impact?: string | null }[] } } }).axe?._audit?.rules ?? []).map((r) => ({ id: r.id, impact: r.impact ?? null })),
  )
  const impacts = new Set<string>()
  for (const m of meta) if (ran.has(m.id) && m.impact) impacts.add(m.impact)
  const gated = results.violations.filter((v) => AXE_GATED.includes(v.id)).map(line)
  const other = results.violations.filter((v) => !AXE_GATED.includes(v.id)).map(line)
  const unverified: string[] = []
  let measuredOk = 0
  for (const v of results.incomplete.filter((x) => AXE_GATED.includes(x.id))) {
    for (const n of v.nodes) {
      const d = n.any?.[0]?.data as { contrastRatio?: number | string; expectedContrastRatio?: number | string } | undefined
      const ratio = Number(d?.contrastRatio)
      const need = Number(String(d?.expectedContrastRatio).replace(/:1$/, ''))
      if (Number.isFinite(ratio) && ratio > 0 && Number.isFinite(need)) {
        if (ratio < need) {
          gated.push(`measured ${ratio} under ${need} color-contrast (axe incomplete: "${n.any?.[0]?.message ?? ''}") on ${n.target.join(' ')}`)
        } else {
          measuredOk++
        }
      } else {
        unverified.push(`${v.id} on ${n.target.join(' ')}: ${n.any?.[0]?.message ?? ''}`)
      }
    }
  }
  console.log(`axe(scan) ${cell}: ${ran.size} rules ran, impacts ${[...impacts].join(',')} (toolOptions ${JSON.stringify(results.toolOptions)}); gated ${JSON.stringify(gated)}; other ${JSON.stringify(other)}; color-contrast incomplete nodes measured at or above their ratio ${measuredOk}`)
  for (const u of unverified) console.log(`axe(unverified) ${cell}: ${u}`)
  return { gated, other, unverified, impacts: [...impacts], ran: ran.size }
}

/** [pin 4] the five rules read zero over the panel, the scan at every impact level */
async function expectPanelClean(page: Page, theme: CellTheme, cell: string) {
  const scan = await scanPanel(page, theme, cell)
  expect.soft(scan.impacts, `${cell}: the scan covers every impact level (no impact filtered)`).toEqual(expect.arrayContaining(AXE_IMPACTS))
  expect.soft(scan.gated, `${cell}: aria-required-children, label-content-name-mismatch, aria-allowed-role, nested-interactive and color-contrast read zero over the panel`).toEqual([])
  return scan
}

/** the row's OWN parts as the row lays them out: every flex item of each
 *  of its two lines (a flex item is what the engine's name space-joins), its
 *  visible text; the counters stand as their img's own name (their figures'
 *  status names are not visible text) */
async function rowParts(page: Page): Promise<string[][]> {
  return page.locator(OPTIONS).evaluateAll((opts) =>
    opts.map((o) =>
      ([...o.children] as HTMLElement[]).flatMap((line) =>
        ([...line.children] as HTMLElement[]).map((el) => {
          if (el.getAttribute('role') === 'img') return el.getAttribute('aria-label') ?? ''
          return (el.innerText ?? '').replace(/\s+/g, ' ').trim()
        }),
      ),
    ),
  )
}

/** Chromium's own accessible names for the list's options (the engine's
 *  tree through CDP: the list's partial tree, relatives included, for its
 *  subtree; the search row and the footer hold no option, so the options
 *  in it are the list's own) */
async function engineOptionNames(page: Page): Promise<string[]> {
  const cdp = await page.context().newCDPSession(page)
  type AxNode = { role?: { value: string }; name?: { value: string } }
  try {
    await cdp.send('DOM.enable')
    const { root } = (await cdp.send('DOM.getDocument', { depth: 0 })) as { root: { nodeId: number } }
    const { nodeId } = (await cdp.send('DOM.querySelector', { nodeId: root.nodeId, selector: '.rs-list' })) as { nodeId: number }
    if (!nodeId) return []
    const { nodes } = (await cdp.send('Accessibility.getPartialAXTree', { nodeId, fetchRelatives: true })) as { nodes: AxNode[] }
    return nodes.filter((n) => n.role?.value === 'option').map((n) => n.name?.value ?? '')
  } finally {
    await cdp.detach()
  }
}

/** the panel's shape, for the record and the pin: the panel's role and
 *  name, the listboxes under it, the options' naming attributes */
async function panelShape(page: Page) {
  return page.locator(PANEL).evaluate((panel) => ({
    panelRole: panel.getAttribute('role'),
    panelName: panel.getAttribute('aria-label'),
    listboxes: [...panel.querySelectorAll('[role="listbox"]')].map((l) => `${l.tagName.toLowerCase()}.${l.className} "${l.getAttribute('aria-label')}"`),
    triggerHaspopup: document.querySelector('[data-testid="run-switcher"]')?.getAttribute('aria-haspopup'),
    options: [...panel.querySelectorAll('[role="option"]')].map((o) => ({
      id: o.id,
      active: o.getAttribute('aria-selected') === 'true',
      named: o.hasAttribute('aria-label') || o.hasAttribute('aria-labelledby'),
    })),
  }))
}

/** [pin 6] every option is named by its row: found by the role query under
 *  its row's words (exact), named so in Chromium's own tree, the active
 *  one's included; no naming attribute anywhere. The expected name is
 *  BUILT from the row's parts, never typed. A read that races a live row's
 *  re-render (its relative time moving between the two reads) waits for
 *  the stable fact — the parts read twice alike — through an
 *  auto-retrying poll (fix-test-mechanics-batch item 2: the two fixed
 *  300 ms sleeps the loop paced itself with are gone; the clock now
 *  bounds the fact only, never masking an unsettled read)
 */
async function waitForStableRowParts(page: Page, cell: string): Promise<void> {
  await expect
    .poll(
      async () => {
        const a = await rowParts(page)
        const b = await rowParts(page)
        return JSON.stringify(a) === JSON.stringify(b)
      },
      {
        timeout: 8_000,
        message: `${cell}: the rows' parts settle (two consecutive reads equal — a live row's re-render raced the read)`,
      },
    )
    .toBe(true)
}

async function expectOptionsNamedByTheirRows(page: Page, cell: string): Promise<void> {
  const panel = page.locator(PANEL)
  const count = await page.locator(OPTIONS).count()
  expect(count, `${cell}: the options render`).toBeGreaterThan(0)
  const named = await page.locator(OPTIONS).evaluateAll((opts) => opts.filter((o) => o.hasAttribute('aria-label') || o.hasAttribute('aria-labelledby')).map((o) => o.id))
  console.log(`names ${cell}: options carrying a naming attribute ${JSON.stringify(named)}`)
  const norm = (s: string) => s.replace(/\s+/g, ' ').trim()
  let last: { expected: string[]; engine: string[]; found: string[] } | null = null
  for (let attempt = 0; attempt < 6; attempt++) {
    // the stable fact first (the old head read twice and SLEPT 300 ms on
    // a mismatch; the retry paced itself with another) — the poll owns
    // the settle, the attempt reads once
    await waitForStableRowParts(page, cell)
    const before = await rowParts(page)
    const expected = before.map((parts) => norm(parts.filter(Boolean).join(' ')))
    const engine = (await engineOptionNames(page)).map(norm)
    const found: string[] = []
    for (const name of new Set(expected)) {
      const wanted = expected.filter((n) => n === name).length
      if ((await panel.getByRole('option', { name, exact: true }).count()) !== wanted) found.push(name)
    }
    last = { expected, engine, found }
    const engineOk = JSON.stringify([...engine].sort()) === JSON.stringify([...expected].sort())
    console.log(`names ${cell} (attempt ${attempt + 1}): ${expected.length} options; role query misses ${JSON.stringify(found)}; engine tree ${engineOk ? 'agrees' : `reads ${JSON.stringify(engine)}`}`)
    for (const [i, name] of expected.entries()) console.log(`name ${cell} [${i}]: ${name}`)
    if (found.length === 0 && engineOk) {
      // the active option's name is one of them, by the role query too
      const active = await page.locator(OPTIONS).evaluateAll((opts) => opts.findIndex((o) => o.getAttribute('aria-selected') === 'true'))
      expect.soft(active, `${cell}: one option is the active one`).toBeGreaterThanOrEqual(0)
      if (active >= 0) expect.soft(await panel.getByRole('option', { name: expected[active]!, exact: true, selected: true }).count(), `${cell}: the active option is found by its row's words`).toBe(1)
      expect.soft(named, `${cell}: no option carries aria-label or aria-labelledby (an option is named by its content alone)`).toEqual([])
      return
    }
    // a miss retries: the next attempt's poll owns the settle (the old
    // 300 ms sleep between attempts is gone)
  }
  const l = last!
  expect.soft(l.found, `${cell}: every option is found by the role query under its row's words, space-joined (expected ${JSON.stringify(l.expected)}; Chromium's tree reads ${JSON.stringify(l.engine)})`).toEqual([])
  expect.soft([...l.engine].sort(), `${cell}: Chromium's own names are the rows' words, space-joined (expected ${JSON.stringify(l.expected)})`).toEqual([...l.expected].sort())
  expect.soft(named, `${cell}: no option carries aria-label or aria-labelledby (an option is named by its content alone)`).toEqual([])
}

/** U1's evidence (design 7), pinned per theme: each of the active row's
 *  quiet words that the row shows reads the secondary text token, resolved
 *  on that very element (a probe span inside it, removed at once) */
async function expectActiveRowQuietWords(page: Page, cell: string) {
  const reads = await page.evaluate(
    ({ words, token }) =>
      words.map((sel) => {
        const el = document.querySelector<HTMLElement>(`.rs-opt.active ${sel}`)
        if (!el) return { sel, present: false as const }
        const probe = document.createElement('span')
        probe.style.color = `var(${token})`
        el.appendChild(probe)
        const tokenColor = getComputedStyle(probe).color
        probe.remove()
        const row = el.closest<HTMLElement>('.rs-opt')!
        return { sel, present: true as const, text: (el.textContent ?? '').trim(), color: getComputedStyle(el).color, tokenColor, rowBg: getComputedStyle(row).backgroundColor }
      }),
    { words: QUIET_WORDS, token: SECONDARY },
  )
  for (const r of reads) {
    if (!r.present) {
      console.log(`colour ${cell}: ${r.sel} is not on the active row`)
      continue
    }
    console.log(`colour ${cell}: .rs-opt.active ${r.sel} "${r.text}" color ${r.color} (the ${SECONDARY} token resolves to ${r.tokenColor}; the row fills ${r.rowBg})`)
    expect.soft(r.color, `${cell}: the active row's ${r.sel} reads ${SECONDARY}`).toBe(r.tokenColor)
  }
  return reads
}

// ── the cells ─────────────────────────────────────────────────────────────

async function openSwitcher(page: Page, current: string, cell: string) {
  const trigger = page.getByTestId('run-switcher').first()
  await expect(trigger, `${cell}: the trail's switcher`).toBeVisible()
  await trigger.click()
  await expect(page.locator(PANEL)).toBeVisible()
  await expect(page.locator(`${OPTIONS}[aria-selected="true"]`), `${cell}: the open parks the cursor on a row`).toHaveCount(1)
  await expect(page.locator(`${OPTIONS}[aria-selected="true"]`), `${cell}: ...the current testrun's row`).toHaveAttribute('data-testid', `run-switcher-opt-${current}`)
  // the entrance's own fact (the old fixed 400 ms): the trigger's
  // expanded state, TorPopover's wiring — auto-retrying, the clock
  // bounding the fact only, then any finite popover animations settled
  // before scanPanel reads computed colors
  await expect(trigger, `${cell}: the entrance settles (the trigger is expanded)`).toHaveAttribute('aria-expanded', 'true')
  await page.locator(PANEL).evaluate(async (el) => {
    const finite = el
      .getAnimations({ subtree: true })
      .filter((a) => a.effect?.getComputedTiming().iterations !== Infinity)
    await Promise.allSettled(finite.map((a) => a.finished))
  })
}

for (const theme of ['light', 'dark'] as const) {
  test.describe(`the ${theme} theme at 390 with touch`, () => {
    // the H1 recipe (ds-defects-floors.e2e.ts): the emulated scheme, the
    // app's own theme key, `data-theme` asserted in every scan
    test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, colorScheme: theme, reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: theme })
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
    })

    test(`U2 + U3: the live testrun's panel scans clean at open, under a filter that matches nothing and with the scope toggled; every option is named by its row`, async ({ page, clean }) => {
      test.setTimeout(150_000)
      const cell = `${theme} 390 touch: the live testrun`
      await page.goto(`/projects/${PROJECT}/testruns/${world.live}/report`)
      await appReady(page)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      // the stated precondition, read as a stable fact: the testrun is live
      // and failed (never flipped to unstable by a foreign defect in demo)
      const d = await detail(page.request, world.live)
      expect(d.lifecycle, `${cell}: the testrun is live`).toBe('live')
      expect(d.verdict, `${cell}: the testrun verdict is failed`).toBe('failed')
      expect(d.counters?.total, `${cell}: its three results landed`).toBe(3)
      await openSwitcher(page, world.live, cell)
      await expect(page.locator(`${OPTIONS}[aria-selected="true"] .rs-live`), `${cell}: the active row carries the live word`).toHaveCount(1)

      const shape = await panelShape(page)
      console.log(`shape ${cell}: ${JSON.stringify(shape)}`)
      await expectActiveRowQuietWords(page, `${cell}: at open`)
      const shot = test.info().outputPath(`live-${theme}-390.png`)
      await page.screenshot({ path: shot })
      console.log(`shot ${cell}: ${shot}`)

      console.log(`state ${cell}: at open (the scoped lineage)`)
      await expectOptionsNamedByTheirRows(page, `${cell}: at open`)
      await expectPanelClean(page, theme, `${cell}: at open`)
// the panel is a named dialog holding ONE listbox, the one the
      // filter's aria-controls names. The pins are SOFT on purpose: a red
      // cell still walks every state and records each read (the before, on
      // a tree without the fix)
      expect.soft(shape.panelRole, `${cell}: the panel is a dialog`).toBe('dialog')
      expect.soft(shape.panelName, `${cell}: the panel keeps its name`).toBeTruthy()
      expect.soft(shape.listboxes, `${cell}: exactly one listbox under the panel, the inner list`).toEqual(['ul.rs-list "Test runs of this project"'])
      expect.soft(shape.triggerHaspopup, `${cell}: the trigger's aria-haspopup`).toBe('dialog')

      console.log(`state ${cell}: a quick filter that matches nothing`)
      await page.getByTestId('run-switcher-filter').fill(NO_MATCH)
      await expect(page.getByText('No runs match'), `${cell}: the no-match state`).toBeVisible()
      await expect(page.locator(OPTIONS), `${cell}: no option is listed`).toHaveCount(0)
      await expectPanelClean(page, theme, `${cell}: the filter matches nothing`)
      await page.getByTestId('run-switcher-clear').click()
      await expect(page.locator(OPTIONS), `${cell}: the clear filter lists the rows again`).toHaveCount(1)

      console.log(`state ${cell}: the scope toggled (every run of the project)`)
      const scope = page.getByTestId('run-switcher-scope')
      await expect(scope, `${cell}: the lineage scope is on`).toHaveAttribute('aria-pressed', 'true')
      await scope.click()
      await expect(scope, `${cell}: the scope is off`).toHaveAttribute('aria-pressed', 'false')
      await expect(page.locator(OPTIONS).nth(1), `${cell}: the whole project lists (the demo seed's testruns among them)`).toBeVisible()
      // the rows' count settles after the re-query (the old fixed
      // 300 ms): two consecutive reads equal, auto-retrying
      await expect
        .poll(
          async () => {
            const a = await page.locator(OPTIONS).count()
            const b = await page.locator(OPTIONS).count()
            return a === b ? a : -1
          },
          { timeout: 8_000, message: `${cell}: the rows' count settles after the scope toggle (two consecutive reads equal)` },
        )
        .toBeGreaterThan(0)
      await expectOptionsNamedByTheirRows(page, `${cell}: all runs`)
      await expectPanelClean(page, theme, `${cell}: all runs`)
      clean(`${cell}: zero failed fetches`)
    })

    test(`U2 + U3: the chip testrun's panel (the active row carrying a label chip) scans clean; every option is named by its row`, async ({ page, clean }) => {
      test.setTimeout(150_000)
      const cell = `${theme} 390 touch: the chip testrun`
      await page.goto(`/projects/${PROJECT}/testruns/${world.chip}/report`)
      await appReady(page)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      // the stated precondition, read as a stable fact: the detail wire
      // carries the run's properties and failed verdict
      const d = await detail(page.request, world.chip)
      expect(d.lifecycle, `${cell}: the testrun is finished`).toBe('finished')
      expect(d.verdict, `${cell}: the testrun verdict is failed`).toBe('failed')
      expect(d.properties?.branch, `${cell}: the testrun carries a property`).toBe('main')
      await openSwitcher(page, world.chip, cell)
      await expect(page.locator(`${OPTIONS}[aria-selected="true"] [data-testid="run-switcher-label-branch"]`), `${cell}: the active row carries the label chip`).toHaveText('branch:main')
      console.log(`shape ${cell}: ${JSON.stringify(await panelShape(page))}`)
      await expectActiveRowQuietWords(page, cell)
      const shot = test.info().outputPath(`chip-${theme}-390.png`)
      await page.screenshot({ path: shot })
      console.log(`shot ${cell}: ${shot}`)
      await expectOptionsNamedByTheirRows(page, cell)
      await expectPanelClean(page, theme, cell)
      clean(`${cell}: zero failed fetches`)
    })
  })
}
