/**
 * The styleguide sections in the visual suite (add-design-system S2,
 * task 2.13; §8.4's second source): every `/_styleguide` section in
 * BOTH themes, at desktop and at 390px — deterministic by
 * construction (pure fixtures, the theme carried by the ?sg-theme=
 * query, no API, no store), so no clock or seed dependency rides
 * along.
 *
 * The screenshot TARGET is the styleguide element itself (not the
 * page): the route renders inside the live shell whose nav badges and
 * connection pill follow SSE — element-scoped shots stay deterministic
 * while the shell stays real (the real tokens, the real Naive
 * provider).
 */
import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import { BASE } from './helpers'

/** the S2 sections + S3's card section (S-N/S-L append theirs —
 *  the glob is the registry; this list is the deterministic
 *  enumeration of TODAY's) + the anatomy's six (add-ui-page-anatomy,
 *  task 1.1: their twenty-four baselines are the first of new files) */
const SECTIONS = [
  { id: 'TorCopyButton', testid: 'sg-section-tor-copy-button' },
  { id: 'TorDetailHeader', testid: 'sg-section-tor-detail-header' },
  { id: 'TorEntityId', testid: 'sg-section-tor-entity-id' },
  { id: 'TorEntityIdCard', testid: 'sg-section-tor-entity-id-card' },
  { id: 'TorFilterBar', testid: 'sg-section-tor-filter-bar' },
  { id: 'TorListRow', testid: 'sg-section-tor-list-row' },
  { id: 'TorLoadMore', testid: 'sg-section-tor-load-more' },
  { id: 'TorMetaLine', testid: 'sg-section-tor-meta-line' },
  { id: 'Motion', testid: 'sg-section-motion' },
  { id: 'TorPageHeader', testid: 'sg-section-tor-page-header' },
  { id: 'TorPaneHeader', testid: 'sg-section-tor-pane-header' },
  { id: 'TorPopover', testid: 'sg-section-tor-popover' },
  { id: 'TorSection', testid: 'sg-section-tor-section' },
] as const

type Theme = 'light' | 'dark'

async function prepare(page: Page, section: string, theme: Theme, frame390: boolean): Promise<void> {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  const query = new URLSearchParams({ s: section, 'sg-theme': theme })
  if (frame390) query.set('sg-frame', '390')
  await page.goto(`${BASE}/_styleguide?${query.toString()}`)
  await page.getByTestId('styleguide').waitFor({ state: 'visible', timeout: 15_000 })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(350)
}

test.describe.serial('the styleguide sections', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const frame390 of [false, true]) {
      test(`every section (${theme}, ${frame390 ? '390px' : 'desktop'})`, async ({ page }) => {
        if (frame390) await page.setViewportSize({ width: 390, height: 844 })
        // one baseline per section × theme × frame: the rail + toggles
        // are part of the view's anatomy and stay in every shot
        for (const section of SECTIONS) {
          await prepare(page, section.id, theme, frame390)
          const target = page.getByTestId(section.testid)
          await target.waitFor({ state: 'visible', timeout: 10_000 })
          await expect(target).toHaveScreenshot(`styleguide-${section.id}-${theme}-${frame390 ? '390' : 'desktop'}.png`, {
            maxDiffPixelRatio: 0.001,
            animations: 'disabled',
            caret: 'hide',
          })
        }
      })
    }
  }
})
