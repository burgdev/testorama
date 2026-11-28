/**
 * Journeys: hiding a run (openspec add-test-strategy, layer 1).
 *
 * The law: hide is DESTRUCTIVE-ADJACENT, so it ALWAYS carries a
 * confirmation — never a single mis-click into a hidden run. The
 * journey pins the whole flow on a DEDICATED seeded target
 * (journey-hide#1 — hiding a demo-seed run would change what every
 * other journey sees): 3-dot menu → confirmation modal → hidden state
 * visible in the list → unhide restores it.
 */
import { test, expect, appReady } from './helpers'

/** setup (not journey): the gate must start from the same state every
 * run — if a previously FAILED run left the target hidden, unhide it
 * through the public API. Setup may use the wire (the seeder does too);
 * the JOURNEY below only touches the UI. */
async function setTargetHidden(hidden: boolean): Promise<void> {
  const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const list = (await (await fetch(`${base}/api/v1/projects/demo/testruns?show=hidden&limit=100`)).json()) as {
    data?: Array<{ id: string; externalRef?: string; hidden?: boolean }>
  }
  const target = (list.data ?? []).find((r) => r.externalRef === 'journey-hide#1')
  if (!target) return
  if (target.hidden !== hidden) {
    await fetch(`${base}/api/v1/projects/demo/testruns/${target.id}/${hidden ? 'hide' : 'unhide'}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ reason: 'journey setup' }),
    })
  }
}

test.beforeEach(async ({ page }) => {
  await setTargetHidden(false)
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await expect(page.locator('a.ref', { hasText: 'journey-hide#1' })).toBeVisible()
})

test.afterEach(async () => {
  // leave the shared seed state honest even when a leg fails mid-way
  await setTargetHidden(false)
})

test('hide via 3-dot: confirmation, hidden from the list, unhide restores', async ({ page, clean }) => {
  // open the dedicated target's report
  await page.locator('a.ref', { hasText: 'journey-hide#1' }).click()
  await expect(page.getByTestId('testrun-report')).toBeVisible()

  // the 3-dot menu offers Hide run, and hiding ALWAYS confirms first.
  // The confirmation is the report's TorDialog (`views/TestRunReportView.vue`:
  // `<TorDialog data-testid="hide-confirm-dialog" :title="Hide this test
  // run?">`); the primitive passes that testid to its panel
  // (`components/ui/TorDialog.vue`, panelTestid): a `role="dialog"`
  // named by its title. The old `.rp-confirm` / `rp-hide-title` selectors
  // belonged to the hand-rolled modal the primitive replaced.
  await page.getByTestId('report-menu').click()
  await page.getByRole('menuitem', { name: /Hide run/ }).click()
  const dialog = page.getByTestId('hide-confirm-dialog')
  await expect(dialog).toBeVisible()
  await expect(dialog).toHaveAccessibleName('Hide this test run?')
  clean('hide confirmation modal opens')

  // cancel first: the run must still be there
  await page.getByTestId('hide-cancel').click()
  await expect(dialog).toHaveCount(0)

  // now confirm the hide — the view REPLACES to the test-runs list
  // (never the hidden run's own detail — maintainer-gated 404)
  await page.getByTestId('report-menu').click()
  await page.getByRole('menuitem', { name: /Hide run/ }).click()
  await expect(dialog).toBeVisible()
  await page.getByTestId('hide-confirm').click()
  await expect(page).toHaveURL(/\/projects\/demo\/testruns$/)
  clean('run hidden with confirmation')

  // the default runs list no longer shows it
  await expect(page.locator('a.ref', { hasText: 'journey-hide#1' })).toHaveCount(0)

  // the show-hidden toggle brings it back
  await page.getByTestId('show-hidden').click()
  await expect(page.locator('a.ref', { hasText: 'journey-hide#1' })).toBeVisible()
  clean('hidden run behind the toggle')

  // BLOCKED (ledgered, openspec add-deletion-hiding server plane): the
  // in-report UNHIDE journey — opening a hidden run's report 404s the
  // tree, the report-links and the search-index even with ?show=hidden
  // (the results LIST honors the flag; RunVisible/TreeOpts do not), so
  // the zero-failed-fetches law cannot hold on that leg yet. The UI
  // forwarding is already in place (showParams + the sidebar prop); the
  // journey lands when the server plane grows the maintainer bypass.
})
