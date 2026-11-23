/**
 * ds-shell-zen (add-design-system S6b, task 6b): the dashboards shell
 * zone's own zen journey — the real-surface proofs that live in THIS
 * zone (§7.6: "the data-tor-mount counters on the real roots stay
 * with the zone lanes that own them, where the alias URLs and the
 * real writers live"):
 *
 *  1. THE ALIAS, WITH TV: a board `?nav=0&tv=1` URL (the wall-screen
 *     bookmark spelling) opens the FULL shell in zen, read in place —
 *     never rewritten, no embed swap, no remount — and the TV scale
 *     rides it (tv is the surface's own state).
 *  2. NO REMOUNT: the board root carries `data-tor-mount` (the S-N
 *     counter pattern, planted by DashboardBoardView) — every zen
 *     toggle (the exit pill, `f`, Esc, a pushed `?zen=1`) and every
 *     surface writer (the refresh cadence, the focus rung) must keep
 *     the counter and the node identity marks.
 *  3. FLAGS SURVIVE THE SURFACE'S OWN WRITERS (§7.4's contract): zen
 *     and tv stay on across the refresh-cadence write and the
 *     focus-in-place push — every writer starts from the live query.
 *  4. THE EXIT: the pill drops the alias's chrome-off part (nav=0)
 *     and KEEPS tv (§7.6's exit rule); a tab step is a real
 *     navigation — the tab's own href is its writer, zen does not
 *     ride it (the writer's choice, §7.4), and re-entering through
 *     the FULLSCREEN control spells `?zen=1` (S6b's writer rewrite).
 */
import { test, expect, appReady } from './helpers'

type Page = import('@playwright/test').Page

/** identity marks on the board root + <main> — a remount builds fresh
 *  nodes without them */
async function mark(page: Page, rootSel: string) {
  await page.evaluate(
    ([sel]) => {
      const root = document.querySelector(sel as string)
      const main = document.querySelector('main#main')
      if (root) (root as unknown as Record<string, string>).__torMark = 'root'
      if (main) (main as unknown as Record<string, string>).__torMark = 'main'
    },
    [rootSel],
  )
  return async () => {
    const marks = await page.evaluate(
      ([sel]) => {
        const root = document.querySelector(sel as string) as unknown as Record<string, string> | null
        const main = document.querySelector('main#main') as unknown as Record<string, string> | null
        return { root: root?.__torMark ?? null, main: main?.__torMark ?? null }
      },
      [rootSel],
    )
    expect(marks.root, 'the board root kept its identity mark (no remount)').toBe('root')
    expect(marks.main, '<main> kept its identity mark (no remount)').toBe('main')
  }
}

test('a real board at ?nav=0&tv=1: the alias in the full shell, the TV scale riding it, no remount through every toggle', async ({ page, clean }) => {
  // this test's own board from the first template (the journey seed
  // ships none), deleted at the end — the shared-server discipline
  const tplRes = await page.request.get('/api/v1/projects/demo/dashboards/templates')
  expect(tplRes.ok()).toBe(true)
  const tpl = ((await tplRes.json()) as { data?: Array<{ name?: string; doc?: unknown }> }).data?.[0]
  expect(tpl?.doc).toBeTruthy()
  const createRes = await page.request.post('/api/v1/projects/demo/dashboards', {
    data: { name: 'ds-shell-zen board', doc: tpl!.doc },
  })
  expect(createRes.ok()).toBe(true)
  const board = ((await createRes.json()) as { data?: { id?: string } }).data
  const boardId = board?.id
  expect(boardId).toBeTruthy()

  // THE WALL-SCREEN SPELLING: the alias + the TV scale
  await page.goto(`/projects/demo/dashboards/${boardId}?nav=0&tv=1`)
  await appReady(page)

  // the alias landed in the FULL shell in zen — read in place, never
  // rewritten (§7.4: what the address bar shows stays the alias)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page.locator('.shell [data-testid="tor-zen-exit"]')).toBeVisible()
  await expect(page).toHaveURL(/nav=0/)
  await expect(page).toHaveURL(/tv=1/)

  // the board root: the S-N counter pattern + the TV scale token
  const root = page.getByTestId('board-surface')
  await expect(root).toBeVisible()
  const mount = await root.getAttribute('data-tor-mount')
  expect(mount, 'the board root carries the mount counter').toBeTruthy()
  await expect(root).toHaveClass(/tv/)
  const assertMarks = await mark(page, '[data-testid="board-surface"]')

  // FLAGS SURVIVE THE SURFACE'S OWN WRITERS: the refresh cadence
  // (?refresh=) replaces the query starting from the live one — zen's
  // alias and tv both stay
  await page.getByTestId('board-refresh').click()
  await page.locator('.n-dropdown-option', { hasText: /30 seconds/ }).first().locator('.n-dropdown-option-body').click()
  await expect(page).toHaveURL(/refresh=/)
  await expect(page).toHaveURL(/nav=0/)
  await expect(page).toHaveURL(/tv=1/)
  await assertMarks()

  // THE EXIT: the pill drops only the chrome-off part — tv stays
  // (§7.6's exit rule: tv/full are the surface's own facts)
  await page.locator('.shell [data-testid="tor-zen-exit"]').click()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).not.toHaveURL(/nav=0/)
  await expect(page).toHaveURL(/tv=1/)
  await assertMarks()

  // f re-enters through the ?zen=1 spelling (a pushed URL), tv rides
  // along (zen never carries width IN, but tv is already its own flag)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  await expect(page).toHaveURL(/tv=1/)

  // Esc exits; the marks: the surface NEVER remounted through any of it
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await assertMarks()
  expect(await root.getAttribute('data-tor-mount')).toBe(mount)

  // leave no trace on the shared journey server
  await page.request.delete(`/api/v1/projects/demo/dashboards/${boardId}`)
  clean('board alias tv zen')
})

test('the fullscreen control is the S6b writer: ?zen=1 through the flag builder, the focus rung keeps the flags', async ({ page, clean }) => {
  const tplRes = await page.request.get('/api/v1/projects/demo/dashboards/templates')
  const tpl = ((await tplRes.json()) as { data?: Array<{ name?: string; doc?: unknown }> }).data?.[0]
  expect(tpl?.doc).toBeTruthy()
  const createRes = await page.request.post('/api/v1/projects/demo/dashboards', {
    data: { name: 'ds-shell-zen writer board', doc: tpl!.doc },
  })
  const boardId = (((await createRes.json()) as { data?: { id?: string } }).data)?.id
  expect(boardId).toBeTruthy()

  await page.goto(`/projects/demo/dashboards/${boardId}`)
  await appReady(page)

  // THE WRITER REWRITE (S6b): the ⛶ control spells zen, never nav=0
  // (L20's one chrome-off spelling; the alias stays readable forever)
  await page.getByTestId('board-fullscreen').click()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  await expect(page).not.toHaveURL(/nav=/)

  // the focus rung pushes ?focus= on top of zen — the flags survive
  // the push (§7.4: every writer starts from the live query)
  const widget = page.locator('[data-testid^="widget-menu-"]').first()
  await widget.click()
  // the menu option body is Naive's own click target
  await page.locator('.n-dropdown-option', { hasText: 'View larger' }).first().locator('.n-dropdown-option-body').click()
  await expect(page).toHaveURL(/focus=/)
  await expect(page).toHaveURL(/zen=1/)

  // Esc walks the ladder: focus first (the narrower escape), zen stays
  await page.keyboard.press('Escape')
  await expect(page).not.toHaveURL(/focus=/)
  await expect(page).toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // leave no trace on the shared journey server
  await page.request.delete(`/api/v1/projects/demo/dashboards/${boardId}`)
  clean('board writer zen')
})
