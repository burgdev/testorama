/**
 * ds-nav-zen (add-design-system S-N, task N.8): the no-remount proof
 * (§7.6, the round-3/4 rulings) on the styleguide harness AND on the
 * two real surfaces S-N's commit changes — the board (?nav=0, the zen
 * alias) and the defect detail (?nav=0&full=1).
 *
 * The harness carries `data-tor-mount` counters (the S-N-owned
 * pattern); the REAL surfaces are proven without touching a phase-E
 * file: `page.evaluate` identity marks (expando properties) on the
 * surface root and <main> — a remount would build fresh nodes without
 * them. Every toggle (the exit pill, `f`, Esc, Back, a pushed
 * ?zen=1 re-entry) must keep the same nodes.
 */
import { test, expect, appReady } from './helpers'

type Page = import('@playwright/test').Page

/** set identity marks on a page's surface root + <main>; returns a
 *  probe that asserts the SAME nodes still carry them */
async function mark(page: Page, rootSel: string) {
  await page.evaluate(
    ([sel]) => {
      const root = document.querySelector(sel as string)
      const main = document.querySelector('main#main')
      if (root) (root as unknown as Record<string, string>).__torZenMark = 'root'
      if (main) (main as unknown as Record<string, string>).__torZenMark = 'main'
    },
    [rootSel],
  )
  return async () => {
    const marks = await page.evaluate(
      ([sel]) => {
        const root = document.querySelector(sel as string) as unknown as Record<string, string> | null
        const main = document.querySelector('main#main') as unknown as Record<string, string> | null
        return { root: root?.__torZenMark ?? null, main: main?.__torZenMark ?? null }
      },
      [rootSel],
    )
    expect(marks.root, 'the surface root kept its identity mark (no remount)').toBe('root')
    expect(marks.main, '<main> kept its identity mark (no remount)').toBe('main')
  }
}

test('the harness: the mount counter never moves across every zen toggle', async ({ page, clean }) => {
  await page.goto('/_styleguide?s=TorZenPill')
  const section = page.getByTestId('sg-section-tor-zen-pill')
  await expect(section).toBeVisible()
  const mount = await section.getAttribute('data-tor-mount')
  const total = await section.getAttribute('data-tor-mount-total')
  expect(mount).toBeTruthy()

  // enter via the section button, exit via the pill
  await page.getByTestId('sg-zen-toggle').click()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.locator('.shell [data-testid="tor-zen-exit"]').click()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // enter via f, exit via Esc
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // enter via f, exit via Back (the URL flag leaves)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // re-enter through a pushed ?zen=1 URL (the in-app push: f again —
  // the URL spelling is identical)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  await page.keyboard.press('Escape')

  // the counter and its total never moved — the section never remounted
  await expect(section).toHaveAttribute('data-tor-mount', mount!)
  await expect(section).toHaveAttribute('data-tor-mount-total', total!)
  clean('harness mount counter')
})

test('a real board at ?nav=0: the full shell in zen, the alias kept, no remount', async ({ page, clean }) => {
  // the journey seed ships NO boards (the dashboards journey creates
  // its own) — make this test's own from the first template, and
  // leave no trace (the shared-server discipline)
  const tplRes = await page.request.get('/api/v1/projects/demo/dashboards/templates')
  expect(tplRes.ok()).toBe(true)
  const tpl = ((await tplRes.json()) as { data?: Array<{ name?: string; doc?: unknown }> }).data?.[0]
  expect(tpl?.doc).toBeTruthy()
  const createRes = await page.request.post('/api/v1/projects/demo/dashboards', {
    data: { name: 'ds-nav-zen board', doc: tpl!.doc },
  })
  expect(createRes.ok()).toBe(true)
  const board = ((await createRes.json()) as { data?: { id?: string } }).data
  const boardId = board?.id
  expect(boardId).toBeTruthy()

  await page.goto(`/projects/demo/dashboards/${boardId}?nav=0`)

  // the alias landed in the FULL shell in zen — the exact render this
  // slice changed (§7.4: the phase C→E gap; the board's own bare
  // reader keeps its slim header until S6b)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page.locator('.shell [data-testid="tor-zen-exit"]')).toBeVisible()
  await expect(page).toHaveURL(/nav=0/) // the alias is read in place, never rewritten
  // the shell is in zen mode here (nav.sidenav / bottom-bar are hidden, so
  // appReady(page) cannot match); wait for the dashboard grid itself before
  // stamping its identity mark (fix-test-mechanics-batch-2 item 3b)
  await expect(page.locator('[data-testid="dashboard-grid"]')).toBeVisible()
  const assertMarks = await mark(page, '[data-testid="dashboard-grid"]')

  // the pill exits: the chrome returns, the alias drops, tv would stay
  await page.locator('.shell [data-testid="tor-zen-exit"]').click()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).not.toHaveURL(/nav=0/)

  // f re-enters through the ?zen=1 spelling (a pushed URL)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)

  // Esc exits; Back + the marks: the surface NEVER remounted
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await assertMarks()
  // leave no trace on the shared journey server
  await page.request.delete(`/api/v1/projects/demo/dashboards/${boardId}`)
  clean('real board alias zen')
})

test('a real defect at ?nav=0&full=1: zen with full=1 keeping its own meaning, no remount', async ({ page, clean }) => {
  // THE JOURNEY'S OWN DEFECT (the fix round): the review found
  // earlier runs had SILENTLY FIXED the shared seed defect — a zen
  // test must never mutate shared state. A defect created here in
  // its initial 'new' state also makes `f` provably inert (only
  // known→fixed is a machine edge), which is exactly what the f-gate
  // step below asserts. It is closed as not-a-defect at the end —
  // 'invalid' drops out of the open list — so the shared server keeps
  // no visible trace.
  const createRes = await page.request.post('/api/v1/projects/demo/defects', {
    data: { title: 'ds-nav-zen f-gate probe', category: 'test', note: 'journey-created; closed as invalid at the end' },
  })
  expect(createRes.ok()).toBe(true)
  const created = ((await createRes.json()) as { data?: { id?: string; state?: string } }).data
  const defectId = created?.id
  expect(defectId).toBeTruthy()
  expect(created?.state).toBe('new')
  const defectState = async (): Promise<string | undefined> => {
    const one = await page.request.get(`/api/v1/projects/demo/defects/${defectId}`)
    const body = (await one.json()) as { data?: { defect?: { state?: string }; state?: string } }
    return body.data?.defect?.state ?? body.data?.state // the detail nests, the create answers flat
  }

  await page.goto(`/projects/demo/defects/${defectId}?nav=0&full=1`)
  await appReady(page)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page.locator('.shell [data-testid="tor-zen-exit"]')).toBeVisible()
  await expect(page).toHaveURL(/nav=0&full=1/) // the alias read in place

  const assertMarks = await mark(page, '[data-testid="defect-right"]')
  // the exit: Back — the alias's chrome-off part drops, full=1 STAYS
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).not.toHaveURL(/nav=0/)
  await expect(page).toHaveURL(/full=1/) // §7.6: the surface's own key survives

  // THE INTERIM ROUTE GATE (§7.6's corrected f-claim, the fix round):
  // on the defects surface the registry's global f is GATED OFF — f
  // is the surface's own letter (mark-fixed on the detail), and this
  // defect's 'new' state blocks that move, so the press is provably
  // inert: no zen entry, and the defect state is UNCHANGED (the
  // review's blocker was one f press = zen AND mark-fixed)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).not.toHaveURL(/zen=1/)
  expect(await defectState()).toBe('new') // nothing was mutated

  // re-entry through the FORWARD entry (the browser's own history —
  // the alias URL again): both spellings alive side by side, and the
  // surface still has not remounted
  await page.goForward()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/nav=0&full=1/)

  // Esc, THE S4 WORLD (this step's interim-world wording retired with
  // the defects zone's registry adoption — the file header and §7.6's
  // fix round both name S4 as the slice that re-rules here): the
  // surface's own RATIFIED Esc ladder (DETAIL V2 F2: an open thing →
  // full width → the detail) outranks the global zen exit, one rung
  // per press. Press 1 drops the in-place full width — zen stays
  // exactly as it was (ONE action, never a double-fire)
  await page.keyboard.press('Escape')
  await expect(page).not.toHaveURL(/full=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // press 2 closes the detail (Back semantics — the overview state);
  // the alias's chrome-off part survives on the registry URL
  await page.keyboard.press('Escape')
  await expect(page.locator('[data-testid="defect-view"]')).toBeHidden()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // press 3: no rung left — the press reaches the registry's zen exit
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).not.toHaveURL(/nav=0/)
  await assertMarks()

  // leave no visible trace: close the probe defect (invalid drops it
  // from the open list)
  const closeRes = await page.request.post(`/api/v1/projects/demo/defects/${defectId}/transition`, {
    data: { to: 'invalid', note: 'journey probe cleanup' },
  })
  expect(closeRes.ok()).toBe(true)
  clean('real defect alias zen')
})
