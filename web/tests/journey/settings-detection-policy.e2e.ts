/**
 * Journey: the detection policy editor (openspec add-policy-picker, task
 * 17; design.md §4) on the REAL scratch server, the builtin loop the spec
 * names:
 *
 *   the deep link with focus=case_top says the row is on Inherit and focuses
 *   its Manual control → Manual, the tick
 *   and a matching type save → a reload shows the project as the source
 *   (the effective read answers `project` for both fields) → Stop
 *   overriding returns every row to Inherit (the stored layer is gone).
 *
 * The JS-row states (the kill switch, a draft-only detector, a
 * stored-but-forbidden entry) stay in the component specs
 * (web/tests/detectionPolicyActiveTypes.spec.ts) and the server ITs: the
 * journey server runs with the runtime off, so no detector can be created
 * there. The scratch server is auth=none: the anonymous principal
 * maintains every project, so the editor is writable here.
 */
import { test, expect, appReady } from './helpers'

const URL = '/settings?scope=project&section=detection-policy&focus=case_top'

/** the effective read as the browser sees it (same-origin, the cookie ride) */
async function effective(page: import('@playwright/test').Page): Promise<{ stored?: unknown; fields: Record<string, { effective: unknown; source: string; inherited: unknown }> }> {
  const projects = await page.request.get('/api/v1/projects')
  const list = (await projects.json()).data as Array<{ id: string }>
  const project = list[0]!.id
  const res = await page.request.get(`/api/v1/projects/${encodeURIComponent(project)}/detection-policy`)
  expect(res.status(), 'the effective read answers 200 (project-settings:read)').toBe(200)
  return (await res.json()).data
}

test('detection policy: the focused row, the tick and the matching type, the project as the source, stop overriding', async ({ page, clean }) => {
  // 1. the deep link (design §10 item 1): the Active types row is on Inherit, so no
  //    checklist is mounted; the form says so honestly and moves focus to the
  //    row's Manual control. The URL is not rewritten, the row never flips.
  await page.goto(URL)
  await appReady(page)
  await expect(page).toHaveURL(/focus=case_top/)
  await expect(page.getByTestId('detection-policy-form')).toBeVisible()
  await expect(page.getByTestId('detection-policy-focus-inherit')).toContainText('case_top is not ticked. This project inherits its active types. Set this row to Manual to tick it.')
  await expect(page.getByTestId('manual-mode-fingerprint_policy.enabled')).toBeFocused()
  await expect(page.getByTestId('detection-policy-tick-case_top')).toHaveCount(0)

  // 2. every row starts on Inherit with the inherited preview (the server's walk)
  await expect(page.getByTestId('manual-mode-fingerprint_policy.enabled')).toHaveAttribute('aria-checked', 'false')
  await expect(page.getByTestId('inherit-eff-fingerprint_policy.enabled')).toContainText('top, bottom')

  // 3. the tick: Active types to Manual (seeded from the effective list), tick case_top
  //    (the Manual switch also brings the checklist's own arrival on the focused row)
  await page.getByTestId('manual-mode-fingerprint_policy.enabled').click()
  await expect(page.getByTestId('detection-policy-tick-top')).toBeChecked()
  await expect(page.getByTestId('detection-policy-tick-bottom')).toBeChecked()
  await page.getByTestId('detection-policy-tick-case_top').check()

  // 4. the matching type: Matching type to Manual, choose case_top (the
  //    same-layer law is satisfied: the window is ticked)
  await page.getByTestId('manual-mode-fingerprint_policy.primary').click()
  await expect(page.getByTestId('detection-policy-issues')).toContainText('Choose a matching type')
  await page.getByTestId('detection-policy-primary').click()
  await page.locator('.n-base-select-option').filter({ hasText: 'case_top' }).first().click()
  await expect(page.getByTestId('detection-policy-issues')).toHaveCount(0)
  await expect(page.getByTestId('detection-policy-sentence')).toContainText('Failures match by the failing line, scoped to the testcase (case_top).')

  // 5. the save: the PUT, the toast, the read reloaded
  await page.getByTestId('detection-policy-save').click()
  await expect(page.getByText('Detection policy saved for this project')).toBeVisible()
  await expect(page.getByTestId('detection-policy-tick-case_top')).toBeChecked()

  // 6. the project is the source of both fields (the server's answer, read through the browser)
  const after = await effective(page)
  expect(after.fields.enabled!.source).toBe('project')
  expect(after.fields.enabled!.effective).toEqual(['top', 'bottom', 'case_top'])
  expect(after.fields.primary!.source).toBe('project')
  expect(after.fields.primary!.effective).toBe('case_top')
  clean('the tick and the matching type saved; the project is the source')

  // 7. a reload shows the stored state (both rows Manual, nothing dirty)
  await page.reload()
  await appReady(page)
  await expect(page.getByTestId('manual-mode-fingerprint_policy.enabled')).toHaveAttribute('aria-checked', 'true')
  await expect(page.getByTestId('manual-mode-fingerprint_policy.primary')).toHaveAttribute('aria-checked', 'true')
  await expect(page.getByTestId('detection-policy-unsaved')).toHaveCount(0)

  // 8. both rows to Inherit: nothing left to save, Stop overriding is the DELETE
  await page.getByTestId('inherit-mode-fingerprint_policy.primary').click()
  await page.getByTestId('inherit-mode-fingerprint_policy.enabled').click()
  await expect(page.getByTestId('detection-policy-save')).toBeDisabled()
  await page.getByTestId('detection-policy-stop').click()
  await expect(page.getByText('This project inherits the detection policy again')).toBeVisible()
  for (const f of ['enabled', 'primary', 'fallback', 'suggest']) {
    await expect(page.getByTestId(`inherit-mode-fingerprint_policy.${f}`)).toHaveAttribute('aria-checked', 'true')
  }
  const cleared = await effective(page)
  expect(cleared.stored, 'the stored layer is gone').toBeUndefined()
  expect(cleared.fields.primary!.effective).toBe('')
  clean('stop overriding returned every row to Inherit')
})
