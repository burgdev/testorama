/**
 * ds-defects-zen (add-design-system S4, task 4): the defects surface's
 * own zen + keys + live-layer journey — the real-surface proofs that
 * live in THIS zone (§7.6: "the data-tor-mount counters on the real
 * roots stay with the zone lanes that own them"):
 *
 *  1. NO REMOUNT: the defects root carries `data-tor-mount` (the S-N
 *     counter pattern, planted by DefectsView) — every zen toggle (the
 *     registry's Zen button, `f`, Esc, Back, a pushed ?zen=1) must keep
 *     the counter and the node identity marks.
 *  2. THE ALIAS: a defect-detail `?nav=0&full=1` URL (people's
 *     bookmarks) opens the full shell in zen, read in place; the NEW
 *     writer spells `?zen=1&full=1` (the standalone button).
 *  3. THE F-RE-RULING: `f` on an open DEFECT is MARK-FIXED (the
 *     registry binding wins); on the bare registry (no subject) `f`
 *     toggles ZEN — one key, one action, never a double-fire.
 *  4. FLAGS SURVIVE THE SURFACE'S OWN WRITERS (§7.4's contract): zen
 *     stays on across `j` (the cursor), the search and the detail tab
 *     steps — every writer goes through withFlags.
 *  5. THE KEYMAP OWNS THE KEYBOARD through the registry: `?` opens the
 *     generated sheet (a TorDialog whose rows are the registered
 *     bindings), Esc closes it.
 */
import { test, expect, appReady } from './helpers'

type Page = import('@playwright/test').Page

/** identity marks on the defects root + <main> — a remount builds
 *  fresh nodes without them */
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
    expect(marks.root, 'the defects root kept its identity mark (no remount)').toBe('root')
    expect(marks.main, '<main> kept its identity mark (no remount)').toBe('main')
  }
}

test('zen on the registry: the button, f, Esc, Back — the root never remounts, the flags survive the surface writers', async ({ page, clean }) => {
  await page.goto('/projects/demo/defects')
  await appReady(page)
  const root = page.getByTestId('defect-list')
  await expect(root).toBeVisible()

  // the S-N counter pattern on the real root: a remount re-runs
  // onMounted and would bump it
  const mount = await root.getAttribute('data-tor-mount')
  expect(mount, 'the defects root carries the mount counter').toBeTruthy()
  const assertMarks = await mark(page, '[data-testid="defect-list"]')

  // THE ZEN BUTTON (§7.6's enter rule — the registry head's toggle)
  await page.getByTestId('registry-zen').click()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)

  // FLAGS SURVIVE THE SURFACE'S OWN WRITERS (§7.4): `j` moves the
  // cursor (a selection-adjacent press, no URL write), the ONE bar
  // writes ?filter= (a bare word commits as its own title~= chip:
  // openspec add-ui-page-anatomy task 2.B, R-U3; the text-mode
  // ?q= bar is retired), and both keep zen in the URL: every query
  // writer starts from withFlags
  await page.keyboard.press('j')
  await expect(page.locator('[data-testid="registry-list"] li.cursor')).toHaveCount(1)
  await expect(page).toHaveURL(/zen=1/)
  const bar = page.getByTestId('filter-input')
  await bar.fill('a')
  await bar.press('Enter')
  await expect(page).toHaveURL(/zen=1/)
  await expect(page).toHaveURL(/filter=title/)
  // the chip goes again: Backspace on the empty input focuses the last
  // token (locator.press focuses the input first), and the second press
  // goes to the FOCUSED chip (page.keyboard: the input stays blurred),
  // which removes it; then leave the field: the registry's field
  // suppression is live (a typed f is TEXT, not a command: §8.3)
  await bar.press('Backspace')
  await page.keyboard.press('Backspace')
  await expect(page).not.toHaveURL(/filter=/)
  await bar.blur()

  // `f` exits zen on the BARE registry (no subject open: the surface
  // binding is inert, the global f answers)
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // f re-enters; Esc exits (no layer above); Back leaves the flag
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // the counter never moved: the surface survived every toggle
  await expect(root).toHaveAttribute('data-tor-mount', mount!)
  await assertMarks()
  clean('registry zen + flag survival')
})

test('the defect detail: the nav=0&full=1 alias is zen, the NEW writer spells zen=1&full=1, and f marks fixed — never a double-fire', async ({ page, clean }) => {
  // THE JOURNEY'S OWN DEFECT (the ds-nav-zen discipline: never mutate
  // the shared seed). Created in 'known' so `f` (mark-fixed) is a LIVE
  // machine edge, then closed as invalid at the end — the shared
  // server keeps no visible trace.
  const createRes = await page.request.post('/api/v1/projects/demo/defects', {
    data: { title: 'ds-defects-zen f probe', category: 'test', note: 'journey-created; closed as invalid at the end' },
  })
  expect(createRes.ok()).toBe(true)
  const created = ((await createRes.json()) as { data?: { id?: string; state?: string } }).data
  const defectId = created?.id
  expect(defectId).toBeTruthy()
  const defectState = async (): Promise<string | undefined> => {
    const one = await page.request.get(`/api/v1/projects/demo/defects/${defectId}`)
    const body = (await one.json()) as { data?: { defect?: { state?: string }; state?: string } }
    return body.data?.defect?.state ?? body.data?.state
  }
  // the seed answers 'new'; step it to 'known' (acknowledge) so f is
  // a legal move
  if ((await defectState()) === 'new') {
    const ack = await page.request.post(`/api/v1/projects/demo/defects/${defectId}/transition`, {
      data: { to: 'known' },
    })
    expect(ack.ok()).toBe(true)
  }
  expect(await defectState()).toBe('known')

  // 1. THE ALIAS: ?nav=0&full=1 (the bookmark spelling) is zen in the
  //    full shell, read in place — never rewritten
  await page.goto(`/projects/demo/defects/${defectId}?nav=0&full=1`)
  await appReady(page)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page.locator('.shell [data-testid="tor-zen-exit"]')).toBeVisible()
  await expect(page).toHaveURL(/nav=0&full=1/)
  // the in-place full width: the alias keeps its own meaning (§7.4) —
  // the detail spans the content area, the registry lane is gone
  await expect(page.getByTestId('defect-view')).toBeVisible()
  await expect(page.getByTestId('registry-list')).toBeHidden()

  // 2. THE F-RE-RULING: `f` on the open DEFECT is MARK-FIXED — the
  //    surface binding wins over the global zen binding, and ONE press
  //    is ONE action: the state moves, zen never turns on
  await page.keyboard.press('f')
  // f is a T1 verb: optimistic in the UI, the wire send rides the 6s
  // hold — poll the SERVER truth. THE NO-DOUBLE-FIRE PROOF: zen was
  // ALREADY on (the alias) and the press leaves it EXACTLY as it was
  // — the surface binding consumed f for mark-fixed alone
  await expect
    .poll(async () => defectState(), { timeout: 15_000 })
    .toBe('fixed')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/) // unchanged by the press
  await expect(page).toHaveURL(/nav=0&full=1/) // the alias untouched

  // put it back to known for the writer step
  await page.request.post(`/api/v1/projects/demo/defects/${defectId}/transition`, { data: { to: 'known' } })

  // 2b. THE ZEN-OFF CASE (the review's should-fix): the same `f` with
  //     zen OFF — ONE press, ONE action: the state moves AND the URL
  //     never gains zen=1 (the surface binding consumed the key for
  //     mark-fixed alone; the global zen binding never saw it)
  await page.goto(`/projects/demo/defects/${defectId}`)
  await appReady(page)
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await page.keyboard.press('f')
  await expect
    .poll(async () => defectState(), { timeout: 15_000 })
    .toBe('fixed')
  await expect(page).not.toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)

  // back to known for the writer step
  await page.request.post(`/api/v1/projects/demo/defects/${defectId}/transition`, { data: { to: 'known' } })

  // 3. THE NEW WRITER: the standalone button pushes ?zen=1&full=1
  //    (§7.4's spelling; the alias stays readable forever)
  await page.goto(`/projects/demo/defects/${defectId}`)
  await appReady(page)
  await page.getByTestId('defect-standalone').click()
  await expect(page).toHaveURL(/zen=1/)
  await expect(page).toHaveURL(/full=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // 4. `?` opens the GENERATED sheet (a TorDialog, body-level): the
  //    rows are the registered bindings' own labels; Esc closes it
  //    through the stack; the sheet's own `?` closes it too
  await page.keyboard.press('?')
  const sheet = page.locator('[data-testid="keyboard-help"]')
  await expect(sheet).toBeVisible()
  await expect(sheet).toContainText('mark fixed')
  await expect(sheet).toContainText('move to the next row')
  // the sheet's TRUTH LAW (the fix round): a defect is open, so the
  // surface `f` owns the key — the global grammar's `Zen` entry is
  // hidden (listing it would be a lie), and shifted letters spell
  // Shift+X (never a bare capital beside its lowercase sibling)
  await expect(sheet).not.toContainText('Zen')
  await expect(sheet).toContainText('Shift+F')
  await expect(sheet).toContainText('Shift+C')
  await page.keyboard.press('Escape')
  await expect(sheet).toBeHidden()

  // leave no trace: close as invalid (drops out of the open lists)
  await page.request.post(`/api/v1/projects/demo/defects/${defectId}/transition`, { data: { to: 'invalid' } })
  clean('defect-detail alias/writer/f')
})
