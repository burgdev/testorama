/**
 * fix-listbox-hosts-kind (design 5, pins 2 and 4): the milestone picker
 * (the report head) and the attach picker (a failed result's Defects tab)
 * mount the popover engine's `dialog` kind over their one list. Both
 * themes at 390 with touch. In each panel: axe over `.tor-pop` at every
 * impact level, gated at ZERO violations apart from two rules,
 * `nested-interactive` and `color-contrast`, which are REPORTED in the
 * record (rule, impact, nodes), never swallowed and never gated (design 6
 * (a) and (b): found on the way, not this change's); the shape read in the
 * record (role, name, trigger attribute, the listboxes under the panel) and
 * a Tab from the trigger landing on the panel's field.
 *
 * THE SCAN is a sibling of ds-runs-narrow.e2e.ts's `scanPanel` (that file
 * is another lane's zone: read and mirrored, never imported). The cells'
 * world is their own: a testrun with three results (one failed) and a
 * defect whose title is unique to the stamp (the searched word is the
 * cell's own creation, never the seed's).
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const PANEL = '.tor-pop'
const STAMP = Date.now().toString(36)
const WORD = `lhkword${STAMP}`
const REPORTED_RULES = ['nested-interactive', 'color-contrast']
const STRUCTURAL = ['aria-required-children', 'aria-required-parent', 'aria-allowed-role']

type CellTheme = 'light' | 'dark'
type AxeViolation = Awaited<ReturnType<AxeBuilder['analyze']>>['violations'][number]

const world: { run: string } = { run: '' }

test.beforeAll(async ({ request }) => {
  const c = await request.post(`/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: `lhk-${STAMP}`, title: 'Listbox hosts: the testrun' } })
  expect([200, 201]).toContain(c.status())
  const body = (await c.json()) as { data?: { id: string } | null; id?: string }
  world.run = (body.data?.id ?? body.id)!
  expect(world.run).toBeTruthy()
  const start = Date.now() - 60_000
  const r = await request.post(`/api/v1/projects/${PROJECT}/testruns/${world.run}/results`, {
    data: [
      { uuid: `lhk${STAMP}-ok`, name: 'checkout', status: 'passed', stage: 'finished', start, stop: start + 900 },
      { uuid: `lhk${STAMP}-bad`, name: 'api/login', status: 'failed', stage: 'finished', start: start + 2000, stop: start + 3300 },
    ],
  })
  expect(r.status()).toBe(200)
  const d = await request.post(`/api/v1/projects/${PROJECT}/defects`, { data: { title: `${WORD} defect`, category: 'test', note: 'journey-created (listbox-hosts-kind)' } })
  expect(d.ok(), 'the cell creates its own defect').toBe(true)
  console.log(`world: run ${world.run}, search word ${WORD}`)
})

/** the scan over the open panel at every impact level: the two reported
 *  rules come back in `reported`, anything else (the structural three
 *  included) in `gated` */
async function scanPanel(page: Page, theme: CellTheme, cell: string) {
  await expect(page.locator('html'), `${cell}: the theme before the scan`).toHaveAttribute('data-theme', theme)
  const results = await new AxeBuilder({ page }).include(PANEL).analyze()
  const line = (v: AxeViolation): string => `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`
  const reported = results.violations.filter((v) => REPORTED_RULES.includes(v.id)).map(line)
  const gated = results.violations.filter((v) => !REPORTED_RULES.includes(v.id)).map(line)
  const ran = new Set<string>()
  for (const bucket of [results.passes, results.violations, results.incomplete, results.inapplicable]) for (const v of bucket) ran.add(v.id)
  const structuralRan = STRUCTURAL.filter((id) => ran.has(id))
  console.log(`axe(scan) ${cell}: ${ran.size} rules ran (structural that ran: ${structuralRan.join(',')}); gated ${JSON.stringify(gated)}; REPORTED (not gated) ${JSON.stringify(reported)}`)
  expect.soft(gated, `${cell}: zero violations apart from the two reported rules`).toEqual([])
  expect.soft(structuralRan, `${cell}: the three structural rules ran`).toEqual(expect.arrayContaining(['aria-required-children']))
}

async function panelShape(page: Page, triggerTestid: string) {
  return page.locator(PANEL).evaluate((panel, tid) => ({
    panelRole: panel.getAttribute('role'),
    panelName: panel.getAttribute('aria-label'),
    listboxes: [...panel.querySelectorAll('[role="listbox"]')].map((l) => `${l.tagName.toLowerCase()}.${l.className} "${l.getAttribute('aria-label')}"`),
    triggerHaspopup: document.querySelector(`[data-testid="${tid}"]`)?.getAttribute('aria-haspopup'),
  }), triggerTestid)
}

/** a Tab on the trigger of the open panel lands on the panel's field */
async function expectTabEntersField(page: Page, triggerTestid: string, fieldTestid: string, cell: string) {
  await page.getByTestId(triggerTestid).first().focus()
  await page.keyboard.press('Tab')
  const landed = await page.evaluate(() => (document.activeElement as HTMLElement | null)?.getAttribute('data-testid') ?? document.activeElement?.tagName)
  console.log(`tab ${cell}: from the trigger landed on ${landed}; panel open ${await page.locator(PANEL).isVisible()}`)
  expect.soft(landed, `${cell}: a Tab from the trigger lands on the panel's field`).toBe(fieldTestid)
  await expect.soft(page.locator(PANEL), `${cell}: the panel stays open`).toBeVisible()
}

for (const theme of ['light', 'dark'] as const) {
  test.describe(`the ${theme} theme at 390 with touch`, () => {
    test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, colorScheme: theme, reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: theme })
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
    })

    test('the milestone picker: a dialog over ONE named listbox of presentational items', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const cell = `${theme} 390 touch: the milestone picker`
      await page.goto(`/projects/${PROJECT}/testruns/${world.run}/report`)
      await appReady(page)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      await page.getByTestId('milestone-trigger').first().click()
      await expect(page.locator(PANEL)).toBeVisible()
      // the lazy list's first answer: an option appears (never a fixed count)
      await expect(page.locator(`${PANEL} [role="option"]`).first(), `${cell}: the list's first answer`).toBeVisible()
      await page.waitForTimeout(400)
      const shape = await panelShape(page, 'milestone-trigger')
      console.log(`shape ${cell}: ${JSON.stringify(shape)}`)
      expect.soft(shape.panelRole, `${cell}: the panel is a dialog`).toBe('dialog')
      expect.soft(shape.panelName).toBe('Milestone')
      expect.soft(shape.triggerHaspopup).toBe('dialog')
      expect.soft(shape.listboxes, `${cell}: ONE listbox under the panel, the options' list`).toEqual(['ul.mst-list "Milestones"'])
      const shot = test.info().outputPath(`milestone-${theme}-390.png`)
      await page.screenshot({ path: shot })
      console.log(`shot ${cell}: ${shot}`)
      await scanPanel(page, theme, cell)
      await expectTabEntersField(page, 'milestone-trigger', 'milestone-search', cell)
      await clean(`${cell}: zero failed fetches`)
    })

    test('the attach picker: a dialog over its field, then ONE listbox once a search answers', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const cell = `${theme} 390 touch: the attach picker`
      await page.goto(`/projects/${PROJECT}/testruns/${world.run}/report`)
      await appReady(page)
      await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
      await page.locator('[data-testid="tree-node-api/login"]').first().click()
      await page.getByTestId('detail-tab-defects').click()
      const trigger = page.getByTestId('result-defect-links-attach').first()
      await expect(trigger, `${cell}: the attach verb`).toBeVisible()
      await trigger.click()
      await expect(page.locator(PANEL)).toBeVisible()
      await page.waitForTimeout(400)
      let shape = await panelShape(page, 'result-defect-links-attach')
      console.log(`shape ${cell} at open: ${JSON.stringify(shape)}`)
      expect.soft(shape.panelRole, `${cell}: the panel is a dialog`).toBe('dialog')
      expect.soft(shape.panelName).toBe('Defects to attach')
      expect.soft(shape.triggerHaspopup).toBe('dialog')
      expect.soft(shape.listboxes, `${cell}: at open the panel holds no listbox yet`).toEqual([])
      await scanPanel(page, theme, `${cell}: at open`)
      await page.getByTestId('result-defect-links-picker-input').fill(WORD)
      await expect(page.locator(`${PANEL} [role="option"]`).first(), `${cell}: the search answers`).toBeVisible()
      await page.waitForTimeout(300)
      shape = await panelShape(page, 'result-defect-links-attach')
      console.log(`shape ${cell} with a candidate: ${JSON.stringify(shape)}`)
      expect.soft(shape.listboxes, `${cell}: ONE listbox once the search answers`).toHaveLength(1)
      const shot = test.info().outputPath(`attach-${theme}-390.png`)
      await page.screenshot({ path: shot })
      console.log(`shot ${cell}: ${shot}`)
      await scanPanel(page, theme, `${cell}: with a candidate`)
      await page.getByTestId('result-defect-links-picker-input').fill('')
      await expectTabEntersField(page, 'result-defect-links-attach', 'result-defect-links-picker-input', cell)
      await clean(`${cell}: zero failed fetches`)
    })
  })
}
