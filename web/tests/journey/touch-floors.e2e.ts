/**
 * Journey: every control answers a finger over 44 px (openspec
 * fix-touch-floors; design "Acceptance" J1 to J7 and D1, "Evidence").
 *
 * The app's screens outside Settings and Preferences; those are
 * `touch-floors-settings.e2e.ts`. The fixture, the measure, the owed lists
 * and the sweep cell of both are `touchFloors.ts`, which says how a tap is
 * read.
 *
 * THE `@pair` CELLS ARE THE EVIDENCE PAIR (A18, the full form): the J1
 * cells shoot BEFORE they assert (the base's cell reds on the assertions).
 * Under TOR_TF_PAIRS=<dir> every shot is kept there, in both themes, and
 * the side's manifest.json names the side (TOR_TF_SIDE), the commit the
 * server was built at (TOR_TF_COMMIT), each shot's sha256, what axe read
 * on that screen and the sweep's table. Both sides run against ONE
 * database, so the rows are the same rows. Under TOR_TF_DUMP=<file> every
 * reading is appended to the file, one JSON line per view and width.
 */
import { appendFileSync } from 'node:fs'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'
import {
  BASE,
  API,
  HOME,
  RUNS,
  PROJECT,
  BOARD,
  WIDTHS,
  SECOND_MS,
  ALIAS_MS,
  ok,
  seedFixture,
  CONTROLS,
  readControls,
  short,
  told,
  PAIRS,
  DUMP,
  pinClock,
  keep,
  moved,
  pinStamp,
  readInk,
  miniRail,
  settle,
  visit,
  boom,
  signInPlane,
  coarse,
  collapsedRail,
  tapBand,
  sweepCell,
  type World,
  type Lot2,
  type Lot3,
  type Dash,
  type Pin,
  type Size,
  type View,
} from './touchFloors'

/** J3 (R2): the painted boxes read at the base (88258110). `w` is pinned on
 *  the icon-only controls alone: a text control's width is the font's */
const PINS: Pin[] = [
  { view: 'testruns', sel: '.theme-toggle', w: 30, h: 30, width: 820 },
  { view: 'testruns', sel: '.user-chip.anon', w: 32, h: 28, width: 820 },
  { view: 'testruns', sel: '.nav-info-btn', w: 32, h: 32, width: 820 },
  { view: 'testruns', sel: 'a.brand', w: 40, h: 36, width: 820 },
  { view: 'projects', sel: '.tor-btn.primary', h: 28 },
  { view: 'milestones', sel: '.tor-page-header-more', w: 26, h: 26, width: 390 },
  { view: 'board', sel: '.crumb-section.link', h: 27 },
  // fix-touch-floors-rest, lot 1, read at b89e212c: a banded control keeps
  // its paint, one that stands 44 wide keeps its height
  { view: 'board', sel: '.dtab-menu', h: 24, width: 820 },
  { view: 'board', sel: 'button.ctl', h: 28, width: 820 },
  { view: 'board', sel: '[data-testid="dashboard-edit"]', h: 28, width: 820 },
  { view: 'dash-more', sel: '.more-pin', h: 24 },
  { view: 'dash-filters', sel: 'button.chip', h: 28 },
  { view: 'dash-filter-sheet', sel: '[data-testid="filter-apply"]', h: 28 },
  { view: 'dash-manage', sel: '.dashboards .iconbtn', h: 26 },
  { view: 'dash-manage', sel: '.tpl-chip', h: 26 },
  { view: 'dash-manage-new', sel: '.new-pop .ghost', h: 30 },
  { view: 'dash-manage-new', sel: '.new-pop .primary', h: 30 },
  { view: 'dash-manage-delete', sel: '.confirm .danger', h: 24 },
  { view: 'dash-manage-delete', sel: '.confirm .ghost', h: 24 },
  { view: 'dash-zen', sel: '[data-testid="board-bare-fullscreen"]', h: 26 },
  { view: 'dash-focus', sel: '.focus-exit', h: 26 },
  // a phone draws no editor, so no verb
  { view: 'dash-empty', sel: '[data-testid="board-empty-edit"]', h: 21, width: 820 },
  // fix-touch-floors-rest, lot 4, read at 2e9ca8f1 (the editor at 820 and 1024):
  // a banded control keeps its paint; the cross stands 44 wide and keeps its height
  { view: 'dash-edit', sel: '.editbar .ghost', h: 30 },
  { view: 'dash-edit', sel: '.editbar .primary', h: 30 },
  { view: 'dash-edit', sel: '.pal-trigger', h: 30 },
  { view: 'dash-edit', sel: '[data-testid="settings-var-add"]', h: 26 },
  { view: 'dash-edit', sel: '[data-testid="settings-set-default"]', h: 28 },
  { view: 'dash-edit', sel: '[data-testid="settings-delete"]', h: 28 },
  { view: 'dash-edit-filtered', sel: '.rm', h: 22 },
  { view: 'dash-edit-delete', sel: '.confirm .ghost', h: 28 },
  { view: 'dash-edit-delete', sel: '.confirm .primary', h: 28 },
  { view: 'compare', sel: '.crumb-run-link', h: 27, width: 820 },
  { view: 'new-project', sel: '.tor-dlg-x', w: 28, h: 28 },
  { view: 'new-project', sel: '.dialog-actions .tor-btn', h: 28 },
  { view: 'testcase', sel: '[data-testid^="result-defect-links-detach-dfc"]', w: 34, h: 24 },
  { view: 'testcase-asked', sel: '.rdl-confirm .tor-btn', h: 24 },
  { view: 'history', sel: '.row-toggle', h: 20 },
  { view: 'history', sel: '.info-copy', w: 24, h: 24 },
  { view: 'failed-list', sel: '.state .retry', h: 34.5 },
  { view: 'failed-page', sel: '.rstate .retry', h: 33 },
  { view: 'signin', sel: '.login .primary', h: 34 },
  { view: 'signin-off', sel: '.login a.ghost', h: 30 },
  { view: 'toast', sel: '.toast-close', w: 16, h: 25 },
  { view: 'zen', sel: '.tor-zen-pill', h: 32 },
  // lot 2, read at c42c8784; a control that now stands 44 wide pins its height
  // (a pin read on a phone or a tablet is that tier's alone: the wide tier's
  // boxes are lot 5's, below — fix-touch-floors-rest)
  { view: 'report', sel: '.rp-search-tags', h: 24 },
  { view: 'report', sel: '.tree-menu-btn', h: 30, width: 820 },
  { view: 'report', sel: '.tree-rail-btn', h: 24, width: 820 },
  { view: 'report', sel: '.rp-sortbtn', h: 24, width: 820 },
  { view: 'report-defects', sel: '.rp-defects-all', h: 22.5 },
  { view: 'report-hide', sel: '.rp-btn', h: 30 },
  { view: 'report-switcher', sel: '.rs-scope', h: 20 },
  { view: 'report-switcher-filtered', sel: '.rs-mini:not(.rs-scope)', h: 20 },
  { view: 'report-switcher-filtered', sel: '.rs-filter-x', w: 22, h: 22 },
  { view: 'report-switcher-failed', sel: '.rs-mini:not(.rs-scope)', h: 20 },
  { view: 'history', sel: 'button.fchip', h: 24.8, width: 390 },
  { view: 'history', sel: 'button.fchip', h: 24.8, width: 820 },
  { view: 'history', sel: '.hkp-btn', h: 24.8, width: 390 },
  { view: 'history', sel: '.hkp-btn', h: 24.8, width: 820 },
  { view: 'history', sel: '.cmp-btn', w: 24, h: 24 },
  { view: 'history', sel: 'a.row-link', h: 18, width: 390 },
  { view: 'history', sel: 'a.row-link', h: 18, width: 820 },
  { view: 'history-many-defects', sel: '.row-defects-more', h: 18 },
  { view: 'history-many-defects', sel: '.tor-eid-chip', h: 18 },
  { view: 'id-card', sel: '.tor-ec-open', h: 21 },
  { view: 'result', sel: '.shared-toggle', h: 24 },
  { view: 'external', sel: '.ext-open', h: 18 },
  { view: 'compare', sel: '.cv-zen', h: 26 },
  { view: 'compare', sel: '.cv-mode-btn', h: 24 },
  { view: 'compare', sel: '.cfb-chip', h: 24 },
  { view: 'compare', sel: '.rs-trigger', h: 24 },
  { view: 'compare-history', sel: '.cmv-zen', h: 26 },
  { view: 'compare-history', sel: '.msw-btn', h: 28 },
  { view: 'compare-history', sel: '.bt-trigger', h: 28 },
  { view: 'compare-history', sel: '.cmv-viewmode-btn', h: 24 },
  { view: 'compare-history', sel: '.cmv-hist-run', h: 19.5, width: 390 },
  { view: 'compare-history', sel: '.cmv-hist-run', h: 19.5, width: 820 },
  { view: 'compare-history', sel: '.ph-pager-btn', h: 24 },
  // lot 3, read at 561b6a24; a row that stands 44 tall of its own is not
  // pinned, and an icon that now stands 44 wide pins its height (the two
  // verbs and links of the narrow rows are the narrow tiers': the wide
  // table's run link is lot 5's, below)
  { view: 'milestones', sel: '.runlink', h: 16.2, width: 390 },
  { view: 'milestones', sel: '.runlink', h: 16.2, width: 820 },
  { view: 'milestones', sel: '.iconbtn.exp', h: 24, width: 390 },
  { view: 'milestones', sel: '.iconbtn.exp', h: 24, width: 820 },
  { view: 'milestones', sel: '.menu-trigger', h: 24 },
  { view: 'milestones-census', sel: 'button.chip', h: 19 },
  { view: 'milestones-census', sel: '.casename', h: 18 },
  { view: 'milestones-census', sel: '.tor-eid-link', h: 12 },
  { view: 'case-metadata', sel: 'button.action', h: 28 },
  { view: 'case-metadata-edit', sel: 'button.action', h: 28 },
  { view: 'case-metrics', sel: '.ctab-open', h: 17 },
  { view: 'case-mute', sel: 'button.action', h: 32 },
  { view: 'case-activity', sel: '.ghost.more', h: 23, width: 820 },
  { view: 'case-comments', sel: '.reply-btn', h: 22 },
  { view: 'case-comments', sel: '.caction', h: 28 },
  { view: 'case-comments', sel: '.chev', w: 28, h: 28 },
  { view: 'case-comments', sel: '.cact', h: 18 },
  { view: 'case-comments', sel: '.mremove', h: 16 },
  { view: 'case-comments', sel: '.madd-btn', h: 28 },
  { view: 'case-links', sel: '.lt-typebtn', h: 22 },
  { view: 'case-links', sel: '.lt-btn', h: 28 },
  { view: 'case-links', sel: '.lt-iconbtn', h: 26 },
  { view: 'defect-overview', sel: '.ov-signature-link', h: 22.4, width: 390 },
  { view: 'defect-overview', sel: '.ov-signature-link', h: 22.4, width: 820 },
  { view: 'defect-overview', sel: '.ov-issue-link', h: 23.2, width: 390 },
  { view: 'defect-overview', sel: '.ov-issue-link', h: 23.2, width: 820 },
  { view: 'defect-overview', sel: '.info-history-item', h: 24, width: 820 },
  { view: 'defect-testcases', sel: '.dunlink', h: 20 },
  { view: 'defect-testcases', sel: '[data-testid="cases-mute-cases"]', h: 28 },
  { view: 'defect-testcases', sel: '[data-testid="link-case-open"]', h: 28 },
  { view: 'defect-links', sel: '.lks-typebtn', h: 22 },
  { view: 'defect-links', sel: '.lks-iconbtn', h: 26 },
  { view: 'defect-composer', sel: '.c-fmt', h: 25.5 },
  { view: 'defect-composer', sel: 'button.btn', h: 30 },
  { view: 'defect-pattern', sel: '.rxh-toggle', h: 24 },
  { view: 'defect-pattern', sel: '.crc-segbtn', h: 26 },
  { view: 'suggestion', sel: '.s-open', h: 22.4, width: 390 },
  { view: 'suggestion', sel: '.s-open', h: 22.4, width: 820 },
  { view: 'testruns', sel: '.vt-btn', h: 26, width: 820 },
  { view: 'testruns', sel: 'button.csv', h: 32, width: 820 },
  { view: 'testcases', sel: '.quiet-toggle', h: 32, width: 820 },
  { view: 'testcases', sel: '.tor-pane-header-verb', w: 73, h: 28, width: 390 },
  { view: 'labels', sel: '.scopebtn', h: 33 },
  // About's health link: a block of Server since simplify-settings-sections
  { view: 'about', sel: '.about a', h: 21 },
  { view: 'preferences', sel: '.segmented button', h: 32 },
  { view: 'zen-defects', sel: '.bc-crumb', h: 21.5 },
  // the fix round, read at the reviewed tip 926e1f90 (none of these wore a
  // coarse rule before): the lot's single verbs, their boxes unchanged
  { view: 'defect-twins', sel: '.tverb', h: 24 },
  { view: 'defect-twins', sel: '.kcopy', h: 22 },
  { view: 'defect-twins', sel: '.tcheck input', w: 13, h: 13 },
  { view: 'defect-pattern-checked', sel: '.svp-merge', h: 24 },
  { view: 'defect-activity-failed', sel: '.a-more', h: 24.8, width: 390 },
  { view: 'defect-activity-failed', sel: '.a-more', h: 24.8, width: 820 },
  { view: 'defect-notice', sel: '.notice-x', w: 26, h: 18 },
  { view: 'suggestion-confirm', sel: '.strip-link', h: 20.8, width: 390 },
  { view: 'suggestion-confirm', sel: '.strip-link', h: 20.8, width: 820 },
  // fix-touch-floors-rest, lot 3, read at 45b6920d (main's tip, the design's
  // b89e212c for the chips): a banded chip keeps its paint, a control that
  // stands 44 wide pins its height (the block field's grip, the text search's
  // clear); a value's button fills its chip under a finger (22): its paint is
  // D1's to pin, with a mouse
  { view: 'chips-testruns', sel: '.tok.field', h: 24 },
  { view: 'chips-testruns', sel: '.tok.more', h: 24, width: 390 },
  { view: 'chips-edit', sel: '.tok.conn', h: 24 },
  { view: 'chips-dialog', sel: '.tok-grip', h: 20 },
  { view: 'chips-dialog', sel: '.named-btn', h: 24 },
  { view: 'chips-card', sel: '.vstep-back', h: 25 },
  { view: 'chips-card', sel: '.n-base-selection', h: 28 },
  { view: 'chips-picker-step', sel: '.tfp-commit-btn', h: 28 },
  { view: 'chips-save', sel: '.pop-segbtn', h: 24 },
  { view: 'chips-save', sel: '.pop-primary', h: 28 },
  { view: 'chips-groupby', sel: '.tgp-starbtn', h: 26 },
  { view: 'chips-groupby-star', sel: '.tgp-starsave', h: 26 },
  { view: 'runs-nomatch', sel: '.torf-clear', h: 24 },
  // fix-touch-floors-rest, lot 5, read at 229e114d on the wide tier with
  // touch: a banded control keeps its paint; the toggle's paint of 28 in
  // both states of the rail; the wide table's own run link (the narrow
  // rows' is 16.2). A box that is the cure (the tables' rows and heads,
  // a card's trend link, a Needs-attention row) is not pinned
  { view: 'testruns', sel: '.collapse-toggle', w: 28, h: 28, width: 1024 },
  { view: 'testruns', sel: '.collapse-toggle', w: 28, h: 28, width: 1180 },
  { view: 'testruns', sel: '.collapse-toggle', w: 28, h: 28, width: 1440 },
  { view: 'projects', sel: '.vt-btn', h: 26, width: 1024 },
  { view: 'testruns', sel: 'th.sortable button', h: 19.5, width: 1024 },
  { view: 'milestones', sel: '.runlink', h: 18.9, width: 1024 },
  { view: 'milestones', sel: '.runlink', h: 18.9, width: 1180 },
  { view: 'milestones', sel: '.runlink', h: 18.9, width: 1440 },
  { view: 'report', sel: '.tree-rail-btn', h: 24, width: 1024 },
  { view: 'testcases', sel: '.rp-qbtn', h: 26, width: 1024 },
]

let world: World
let two: Lot2
let three: Lot3
let dash: Dash
// DEALT BY CELLS (openspec fix-ci-journey-shards-and-cases-budget): the file
// is too long for one CI shard, so --shard cuts it into chunks, each on a
// server of its own. A cell stands on beforeAll's seed and on its own steps,
// never on a cell before it
test.describe.configure({ mode: 'parallel' })
test.beforeAll(async ({ playwright }) => {
  test.setTimeout(180_000)
  const request = await playwright.request.newContext({ baseURL: BASE })
  ;({ world, two, three, dash } = await seedFixture(request))
  await request.dispose()
})

/** under a finger a view stands at the control openspec fix-touch-rest's lot 3
 *  cured, so the pair's shot shows it; a mouse's view stays as it opens (D1).
 *  ONE box is scrolled, the nearest that scrolls: `scrollIntoView` moves the
 *  clipping boxes round it too, and the shot then shows the page displaced */
const standAt = async (page: Page, control: Locator): Promise<void> => {
  if (!(await page.evaluate(() => matchMedia('(pointer: coarse)').matches))) return
  await control.evaluate((el) => {
    let box = el.parentElement
    while (box && !(/auto|scroll/.test(getComputedStyle(box).overflowY) && box.scrollHeight > box.clientHeight)) box = box.parentElement
    const scroller = box ?? document.scrollingElement!
    const top = box ? box.getBoundingClientRect().top : 0
    const height = box ? box.clientHeight : innerHeight
    const r = el.getBoundingClientRect()
    scroller.scrollTop += r.top - top - (height - r.height) / 2
  })
}

const openCase = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/testcases/${world.caseId}`, page.locator('[data-testid^="result-defect-links-detach-"]'))
}

const openHistory = async (page: Page): Promise<void> => {
  await visit(page, `${RUNS}/${world.run}/report?tab=history#${world.rid}`, page.locator('[data-testid^="history-run-toggle-"]'))
}

const openNewProject = async (page: Page): Promise<void> => {
  await visit(page, '/projects', page.locator('.tor-list-row'))
  await page.getByRole('button', { name: 'New project' }).click()
  await expect(page.getByTestId('project-create-dialog')).toBeVisible()
  // a name, so Create is live
  await page.getByTestId('project-create-dialog').locator('input').first().fill('touch-floors-unmade')
  await settle(page, 300)
}

const openSignIn = async (page: Page): Promise<void> => {
  await signInPlane(page)
  await visit(page, '/login', page.getByRole('button', { name: 'Sign in' }))
  // filled, so Sign in is live
  for (const [i, field] of (await page.locator('.login input').all()).entries()) await field.fill(i ? 'a-password' : 'a-reader')
}

const openRunSort = async (page: Page): Promise<void> => {
  await visit(page, RUNS, page.getByTestId('testrun-sort-trigger'))
  await page.getByTestId('testrun-sort-trigger').click()
  await expect(page.getByTestId('testrun-sort-menu')).toBeVisible()
  await settle(page, 300)
}

const openDefectSort = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/defects`, page.getByTestId('registry-sort'))
  await page.getByTestId('registry-sort').click()
  await expect(page.getByTestId('registry-sort-dir-asc')).toBeVisible()
  await settle(page, 300)
}

const openFailedList = async (page: Page): Promise<void> => {
  await page.route(/\/api\/v1\/projects\/touchfloors\/testruns(\?|$)/, (route) => route.fulfill(boom))
  await visit(page, RUNS, page.getByRole('button', { name: 'Retry' }))
}

const openFailedPage = async (page: Page): Promise<void> => {
  await page.route(new RegExp(`/api/v1/projects/touchfloors/testcases/${world.caseId}/results(\\?|$)`), (route) => route.fulfill(boom))
  await visit(page, `${HOME}/testcases/${world.caseId}`, page.getByTestId('rstate-retry'))
}

/** a detach the server refuses: the toast, with its cross */
const openToast = async (page: Page): Promise<void> => {
  await page.route(/\/results\/[^/]+\/defects\/[^/]+$/, (route) => (route.request().method() === 'DELETE' ? route.fulfill(boom) : route.fallback()))
  await openCase(page)
  await page.locator('[data-testid^="result-defect-links-detach-dfc"]').first().click()
  await page.locator('[data-testid^="result-defect-links-detach-ok-"]').click()
  await expect(page.getByTestId('toast')).toBeVisible()
  await page.waitForTimeout(400)
}

/** the Milestones page with its two rows. The list shows the newest
 *  milestone first, so "Autumn release" is the LAST row and the row over
 *  it carries a "1 run" whose centred band the next row takes (D-1); the
 *  cell proves that order, or it proves nothing */
const openMilestones = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/milestones`, page.getByTestId(`milestone-row-${SECOND_MS}`))
  await expect(page.getByTestId(`milestone-row-${SECOND_MS}`).locator('.runlink'), 'a "1 run" stands in a row that is not the last').toBeVisible()
  await expect(page.locator('[data-testid^="milestone-row-"]').last(), 'the second milestone stands over "Autumn release"').toHaveAttribute('data-testid', 'milestone-row-Autumn release')
}

const VIEWS: View[] = [
  { name: 'projects', open: (p) => visit(p, '/projects', p.locator('.tor-list-row')) },
  { name: 'storage', open: (p) => visit(p, '/storage', p.locator('.tor-list-row')) },
  { name: 'space', open: (p) => visit(p, '/spaces/general', p.locator('.tor-list-row')) },
  { name: 'boards-manage', open: (p) => visit(p, `${HOME}/dashboards/manage`, p.getByText(BOARD)) },
  { name: 'board', open: (p) => visit(p, `${HOME}/dashboards/${world.board}`, p.locator('.crumb-section.link')) },
  { name: 'testruns', open: (p) => visit(p, RUNS, p.locator('.tor-list-row')) },
  { name: 'testcases', open: (p) => visit(p, `${HOME}/testcases`, p.locator('.tor-list-row')) },
  { name: 'defects', open: (p) => visit(p, `${HOME}/defects`, p.getByTestId('registry-sort')) },
  { name: 'milestones', open: openMilestones },
  { name: 'labels', open: (p) => visit(p, '/settings?scope=project&project=demo&section=labels', p.locator('[data-testid^="pk-"]')) },
  // About alone: the rest of Server is fix-touch-floors-settings'
  { name: 'about', open: (p) => visit(p, '/settings?scope=global&section=server', p.locator('.about a')), scope: '.about' },
  { name: 'testcase', open: openCase },
  {
    name: 'testcase-asked',
    open: async (p) => {
      await openCase(p)
      await p.locator('[data-testid^="result-defect-links-detach-dfc"]').first().click()
      await expect(p.locator('[data-testid="result-defect-links-detach-cancel"]')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'history', open: openHistory },
  { name: 'failed-list', open: openFailedList, staged: true },
  { name: 'failed-page', open: openFailedPage, staged: true },
  {
    name: 'signin',
    staged: true,
    open: openSignIn,
  },
  { name: 'signin-off', open: (p) => visit(p, '/login', p.getByText('Continue as anonymous')) },
  { name: 'new-project', open: openNewProject, scope: '[data-testid="project-create-dialog"]' },
  // the one sort control is the narrow tiers' (below 1024 ONE control replaces
  // the table's heads; from 1024 the heads themselves are the controls)
  { name: 'sort-testruns', widths: [390, 820], open: openRunSort, scope: '[data-tor-layer]' },
  { name: 'sort-defects', open: openDefectSort, scope: '[data-tor-layer]' },
  { name: 'toast', open: openToast, scope: '.toast-region', staged: true },
  { name: 'zen', open: (p) => visit(p, `${HOME}/dashboards/${world.board}?zen=1`, p.getByTestId('tor-zen-exit')), scope: '[data-testid="tor-zen-exit"]' },
  {
    name: 'compare',
    open: (p) => visit(p, `${RUNS}/${world.run}/compare?base=${world.prior}`, p.locator('nav[aria-label="Breadcrumb"]')),
  },
  {
    name: 'more-sheet',
    widths: [390],
    scope: '[data-tor-layer]',
    open: async (p) => {
      await visit(p, RUNS, p.getByTestId('bottom-bar'))
      await p.getByTestId('bottom-bar').getByRole('button', { name: /more/i }).click()
      await settle(p, 400)
    },
  },
]

// ── lot 2: the report, the result view, compare ─────────────────────────

const RV = '/spaces/general/projects/runview/testruns'
const TV = '/spaces/general/projects/testview/testruns'

const openReport = async (page: Page): Promise<void> => {
  await visit(page, `${RV}/${two.run}/report/`, page.getByTestId('quick-failures'))
  await expect(page.locator('[data-testid="results-tree-sidebar"] [role="treeitem"]').first()).toBeVisible()
  await settle(page, 300)
}

/** the switcher over a failed runs read: its rows kept, Retry offered over
 *  them (the J2 seam cell reads the first option's top rows here) */
const openSwitcherFailed = async (page: Page): Promise<void> => {
  await page.route(/\/testruns(\?|$)/, (route) => (route.request().resourceType() === 'fetch' ? route.fulfill(boom) : route.fallback()))
  await openReport(page)
  await page.getByTestId('run-switcher').first().click()
  await expect(page.getByTestId('run-switcher-retry')).toBeVisible()
  await settle(page, 400)
}

const openResult = async (page: Page, query = ''): Promise<void> => {
  await visit(page, `${TV}/${two.tvRun}/report/${query}#${two.tvRid}`, page.getByTestId('report-next'))
}

const layer = '[data-tor-layer]'

const openCompareHistory = async (page: Page): Promise<void> => {
  await visit(page, `/spaces/general/projects/testview/compare/history?run=${two.tvRun}&result=${two.tvRid}#${two.tvPriorRid}`, page.getByTestId('cmp-mode-switch'))
}

/** four defects on the failing run's attempts and on the run before it,
 *  staged on the wire (the world keeps its two): three chips and the "+1". On
 *  a phone the chips take a line of their own: the current run's ×2 stands
 *  under them, the prior run's compare square and run link over them */
const openManyDefects = async (page: Page): Promise<void> => {
  const defects = ['A', 'B', 'C', 'D'].map((c) => ({ id: `dfc_01J0000000000000000000000${c}`, state: 'open' }))
  await page.route(/\/api\/v1\/projects\/touchfloors\/testcases\/[^/]+\/results\?/, async (route) => {
    const res = await route.fetch()
    const body = (await res.json()) as { data: { testrun?: { id: string } }[] }
    await route.fulfill({ response: res, json: { ...body, data: body.data.map((h) => (h.testrun?.id === world.run || h.testrun?.id === world.prior ? { ...h, defects } : h)) } })
  })
  await openHistory(page)
  const row = page.getByTestId(`history-run-${world.run}`)
  await expect(row.getByTestId(`history-run-defects-more-${world.run}`)).toHaveText('+1')
  await settle(page, 300)
  if (page.viewportSize()!.width > 640) return
  // the wrap the cell is about is there, or the cell proves nothing
  const chip = (await row.locator('.tor-eid-btn').first().boundingBox())!
  const toggle = (await row.locator('.row-toggle').boundingBox())!
  expect(toggle.y, 'the ×2 stands under the chips').toBeGreaterThanOrEqual(chip.y + chip.height)
  const before = page.getByTestId(`history-run-${world.prior}`)
  const link = (await before.locator('a.row-link').boundingBox())!
  const under = (await before.locator('.tor-eid-btn').first().boundingBox())!
  expect(under.y, 'the prior run\'s chips stand under its link').toBeGreaterThanOrEqual(link.y + link.height)
  // the gap parts lines that are drawn: the empty dims' line takes none
  for (const r of [row, before]) {
    const box = (await r.boundingBox())!
    const meta = (await r.locator('.row-meta').boundingBox())!
    expect(box.y + box.height - (meta.y + meta.height), 'no blank line under the date').toBeLessThanOrEqual(4)
  }
}

const LOT2_VIEWS: View[] = [
  { name: 'report', open: openReport },
  {
    name: 'report-filtered',
    open: async (p) => {
      await openReport(p)
      // the defect filter: the flat list, its own sort trigger and Clear
      await p.getByTestId('quick-defect').click()
      await expect(p.getByTestId('quick-clear')).toBeVisible()
      await settle(p, 400)
    },
  },
  {
    name: 'report-menu',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('report-menu').click()
      await settle(p, 300)
    },
  },
  {
    name: 'report-hide',
    scope: '[data-testid="hide-confirm-dialog"]',
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('report-menu').click()
      await p.getByTestId('menu-hide').click()
      await expect(p.getByTestId('hide-cancel')).toBeVisible()
      await settle(p, 300)
    },
  },
  {
    name: 'report-tags',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('report-tags-btn').click()
      await settle(p, 400)
    },
  },
  {
    name: 'report-switcher',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('run-switcher').first().click()
      await expect(p.locator('.rs-scope')).toBeVisible()
      await settle(p, 400)
    },
  },
  {
    // a typed filter nothing matches: the state line's Clear filter, the
    // field's cross, and Only ref under them
    name: 'report-switcher-filtered',
    scope: layer,
    open: async (p) => {
      await openReport(p)
      await p.getByTestId('run-switcher').first().click()
      await p.getByTestId('run-switcher-filter').fill('nothing-matches-this')
      await expect(p.getByTestId('run-switcher-clear')).toBeVisible()
      await settle(p, 400)
    },
  },
  {
    // the runs list answers 500: the switcher keeps its rows and offers Retry
    name: 'report-switcher-failed',
    scope: layer,
    staged: true,
    open: openSwitcherFailed,
  },
  {
    name: 'report-defects',
    open: (p) => visit(p, `${RV}/${two.run}/report/#tab=defects`, p.getByTestId('run-defects-all')),
  },
  { name: 'result', open: (p) => openResult(p) },
  { name: 'result-retries', open: (p) => visit(p, `${TV}/${two.tvRun}/report?tab=retries#${two.tvRid}`, p.locator('[data-testid^="history-run-"], .rows .row')) },
  {
    name: 'id-card',
    scope: layer,
    open: async (p) => {
      await openHistory(p)
      await p.locator('.rows .tor-eid-btn:visible').first().click()
      await expect(p.locator(layer).getByText('Open in Defects').last()).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'result-history', open: (p) => visit(p, `${TV}/${two.tvRun}/report?tab=history#${two.tvRid}`, p.locator('.cmp-btn')) },
  {
    name: 'result-trace',
    open: (p) => visit(p, `/spaces/general/projects/demo/testruns/${two.traceRun}/report/#${two.traceRid}`, p.getByText(/more lines/)),
  },
  {
    name: 'result-defects',
    open: async (p) => {
      await visit(p, `${RV}/${two.run}/report/?tab=defects#${two.sugRid}`, p.locator('.rdt-sug .rdt-row:visible'))
      await p.locator('.rdt-sug .rdt-row:visible').click()
      await expect(p.getByTestId('result-defects-suggestion-detail')).toBeVisible()
      await settle(p, 300)
      await standAt(p, p.getByTestId('pattern-draft-save'))
    },
  },
  { name: 'external', open: (p) => visit(p, `${TV}/${two.tvRun}/report/external/${two.tvRid}`, p.locator('.ext-open')) },
  { name: 'compare-run', open: (p) => visit(p, `${TV}/${two.tvRun}/compare?base=${two.tvPrior}`, p.locator('.clist-row')) },
  { name: 'compare-history', open: openCompareHistory },
  {
    name: 'compare-base',
    scope: layer,
    open: async (p) => {
      await openCompareHistory(p)
      await p.getByTestId('cmp-base-trigger').click()
      await settle(p, 400)
    },
  },
  {
    name: 'compare-attachments',
    open: async (p) => {
      await openCompareHistory(p)
      await p.locator('.attsec-toggle').click()
      await expect(p.locator('.pair-toggle').first()).toBeVisible()
      await settle(p, 500)
    },
  },
  {
    name: 'compare-defect',
    open: (p) => visit(p, `${HOME}/defects/${two.defect}/compare`, p.getByTestId('cmp-mode-switch')),
  },
  {
    name: 'compare-matrix',
    open: (p) => visit(p, `/spaces/general/projects/testview/compare/matrix?run=${two.tvRun}&result=${two.tvRid}`, p.getByTestId('cmp-mode-switch')),
  },
  { name: 'history-many-defects', open: openManyDefects },
]

VIEWS.push(...LOT2_VIEWS)

// ── lot 3: Milestones, the test case, a defect, the heads, the strips ───

const CASE = (): string => `${HOME}/testcases/${world.caseId}`
const DEFECT = (): string => `${HOME}/defects/${two.defect}`

const openCensus = async (page: Page): Promise<void> => {
  await openMilestones(page)
  await page.getByTestId('milestone-expand-Autumn release').click()
  await expect(page.locator('.census-table a.casename').first()).toBeVisible()
  // the alias chip stands under the filter chips (D-2), or the cell proves nothing
  await expect(page.locator('.census-aliases .chip'), 'the census draws its alias').toHaveText(ALIAS_MS)
  await settle(page, 300)
}

/** a defect page opened on one of its tabs. The tab is ASSERTED: a disabled
 *  tab falls back to Overview in silence, and a sweep of the Overview under
 *  the tab's name measures the wrong verbs (D-4). Below 1024 the tab sits
 *  in the strip or in its More menu */
async function openDefectTab(page: Page, href: string, tab: string, label: string, ready: Locator): Promise<void> {
  await visit(page, `${href}?tab=${tab}`, ready)
  const strip = page.locator(`[data-testid="detail-tab-${tab}"][aria-selected="true"]`)
  // the active tab inside the More menu: the menu's items render when it
  // opens, so the closed menu is read by its trigger, which shows their label
  const more = page.locator('[data-testid="detail-tabs-more"].is-active .tab-label')
  if (await strip.count()) await expect(strip, `${tab} is the tab the page shows`).toHaveCount(1)
  else await expect(more, `${tab} sits in the More menu and is the tab the page shows`).toHaveText(label)
}

/** the defect's Overview: its two issue chips. At 390 they wrap, so the one
 *  stands under the other's band (D-3); the cell proves the wrap */
const openDefectOverview = async (page: Page): Promise<void> => {
  await visit(page, DEFECT(), page.getByTestId('defect-title'))
  await expect(page.locator('.ov-issues .ov-issue-link')).toHaveCount(2)
  if (page.viewportSize()!.width > 640) return
  const tops = await page.locator('.ov-issues .ov-issue-link').evaluateAll((els) => els.map((e) => e.getBoundingClientRect().top))
  expect(tops[1], 'the second issue chip wraps under the first').toBeGreaterThanOrEqual(tops[0]! + 20)
}

/** two members, staged (the server here has no users): their rows carry the
 *  role select and the remove cross */
const stageMembers = async (page: Page): Promise<void> => {
  const member = (userId: string, role: string) => ({ userId, role, displayName: userId, login: userId, addedAt: Date.now() })
  await page.route(/\/testcases\/[^/]+\/members(\?|$)/, (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [member('ada', 'reviewer'), member('lin', 'watcher')] }) }),
  )
}

const openComments = async (page: Page): Promise<void> => {
  await stageMembers(page)
  await visit(page, `${CASE()}?tab=comments`, page.locator('[data-comment]'))
  await expect(page.locator('[data-member]').first()).toBeVisible()
  // a draft, so Comment is live
  await page.getByTestId('comment-composer-input').fill('seen again')
}

/** the defect's quiet line: a change made elsewhere lands while the page is
 *  open. It dwells 6 s, so nothing waits long after it. The shot waits for
 *  the ONE pill and the category the second edit wrote: the state pill
 *  crossfades on each change heard, and a shot in flight reads two pills
 *  and the facts line shoved aside (the UI review's F-7) */
const openDefectChanged = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/defects/${three.other}`, page.getByTestId('defect-title'))
  await page.waitForTimeout(500)
  // there and back: two changes to hear, and the defect stays as it was
  for (const category of ['env', 'product']) {
    const res = await page.request.patch(`${API}/defects/${three.other}`, { data: { category } })
    expect(res.ok(), `edit the defect: ${res.status()}`).toBe(true)
  }
  await expect(page.getByTestId('defect-updated-line')).toBeVisible()
  await expect(page.getByTestId('state-pill')).toHaveCount(1)
  await expect(page.locator('.dhead-info')).toContainText('product')
}

/** the pattern editor open with a draft, so its verbs are live (the lot's
 *  `defect-pattern` view; the server check rides on it) */
const openPatternEditor = async (page: Page): Promise<void> => {
  await openDefectTab(page, DEFECT(), 'signature', 'Signature', page.locator('.pat-toggle'))
  // the disclosure remembers its state in the session: on a page that opened
  // it before, a click would close it
  if ((await page.locator('.pat-toggle').getAttribute('aria-expanded')) !== 'true') await page.locator('.pat-toggle').click()
  await expect(page.getByTestId('pattern-helper-toggle')).toBeVisible()
  await page.getByTestId('pattern-helper-toggle').click()
  // a draft in the message field: an empty one leaves the editor's verbs
  // disabled, which the walk exempts
  await page.getByTestId('pattern-editor').locator('textarea.rxf-ta').first().fill('declined')
  await settle(page, 800)
}

/** the signature tab's twins and claims, staged on the wire (the runview
 *  project's confirmed defect: it has a signature, so the key facts and
 *  their claimed shapes draw; a defect made by hand has none): the detail
 *  answer gains a root-cause group of two defects, and the fingerprint
 *  registry two claims beside the defect's own shape */
const RUNVIEW_DEFECT = (): string => `/spaces/general/projects/runview/defects/${three.runs}`
const stageSignature = async (page: Page): Promise<void> => {
  const twin = (n: number): Record<string, unknown> => ({
    id: `dfc_01J0000000000000000000000T${n}`,
    title: `AssertionError: expected 200 but was 40${n}`,
    state: 'known',
    occurrences: 2,
    caseCount: 1,
  })
  const defect = three.runs
  await page.route(new RegExp(`/defects/${defect}(\\?|$)`), async (route) => {
    // the page's own address ends the same way: the detail read alone is answered
    if (!['fetch', 'xhr'].includes(route.request().resourceType())) return route.fallback()
    const res = await route.fetch()
    const body = (await res.json()) as { data: Record<string, unknown> }
    await route.fulfill({
      response: res,
      json: { ...body, data: { ...body.data, rootCauseGroup: { key: 'staged', defects: [twin(1), twin(2)], defectTotal: 2, openSuggestions: 0, openSuggestionOccurrences: 0 } } },
    })
  })
  await page.route(new RegExp(`/defects/${defect}/fingerprints(\\?|$)`), (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        data: [
          { fingerprint: 'a'.repeat(64), defectId: three.runs, source: 'confirm-into', createdBy: 'anonymous', createdAt: Date.now(), seedResultId: world.rid, sampleMessage: 'AssertionError: expected 402, got 500' },
          { fingerprint: 'b'.repeat(64), defectId: three.runs, source: 'defect-merge', createdBy: 'anonymous', createdAt: Date.now(), sampleMessage: 'AssertionError: the card was declined twice' },
          { fingerprint: 'c'.repeat(64), defectId: three.runs, source: 'confirm-into', createdBy: 'anonymous', createdAt: Date.now(), own: true },
        ],
      }),
    }),
  )
}

const LOT3_VIEWS: View[] = [
  { name: 'milestones-census', open: openCensus },
  {
    name: 'milestones-menu',
    scope: layer,
    open: async (p) => {
      await openMilestones(p)
      await p.getByTestId('milestone-menu-Autumn release').click()
      await expect(p.getByRole('menuitem', { name: 'Rename…' })).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'case-metadata', open: (p) => visit(p, `${CASE()}?tab=metadata`, p.getByTestId('case-description-edit')) },
  {
    name: 'case-metadata-edit',
    open: async (p) => {
      await visit(p, `${CASE()}?tab=metadata`, p.getByTestId('case-description-edit'))
      await p.getByTestId('case-description-edit').click()
      await expect(p.getByTestId('case-description-md-write')).toBeVisible()
      // changed, so Save is live
      await p.getByTestId('case-description-md-input').fill('An expired card is refused; the basket is kept.')
      await settle(p, 300)
    },
  },
  { name: 'case-metrics', open: (p) => visit(p, `${CASE()}?tab=metrics`, p.locator('.ctab-open')) },
  {
    name: 'case-mute',
    open: async (p) => {
      await visit(p, CASE(), p.getByTestId('case-head'))
      await p.getByTestId('case-actions').click()
      await p.getByRole('menuitem', { name: /^Mute/ }).click()
      await expect(p.getByTestId('mute-form')).toBeVisible()
      await p.getByTestId('mute-reason').fill('the sandbox is down')
      await settle(p, 300)
    },
  },
  { name: 'case-activity', open: (p) => visit(p, `${CASE()}?tab=activity`, p.getByTestId('case-activity-tab')) },
  { name: 'case-requirements', open: (p) => visit(p, `${CASE()}?tab=requirements`, p.getByTestId('case-requirements-panel')) },
  { name: 'case-comments', open: openComments },
  {
    name: 'case-comments-reply',
    open: async (p) => {
      await openComments(p)
      await p.locator('[data-testid^="thread-reply-"]').first().click()
      await expect(p.locator('[data-testid^="reply-post-"]')).toBeVisible()
      await p.locator('[data-testid^="reply-editor-"][data-testid$="-input"]').fill('seen')
      await settle(p, 300)
    },
  },
  {
    name: 'case-links',
    open: async (p) => {
      await visit(p, `${CASE()}?tab=links`, p.locator('.lt-row'))
      // a URL, so Link is live
      await p.getByTestId('case-links-url').fill('https://example.com/shop/issues/119')
    },
  },
  { name: 'defect-overview', open: openDefectOverview },
  {
    name: 'defect-more',
    scope: '.dmenu-list',
    open: async (p) => {
      await visit(p, DEFECT(), p.getByTestId('defect-title'))
      await p.getByTestId('defect-more-menu').locator('summary').first().click()
      await settle(p, 300)
    },
  },
  // THE TAB IS THE ONE SWEPT: the runview project's confirmed defect has
  // occurrences, so its Test runs tab is enabled (the touchfloors defect's
  // is not: its page fell back to Overview, and the sweep under this name
  // read the Overview's verbs, D-4). The tab's own verbs are the runs views'
  // own reading; this view measures the page's verbs around them
  {
    name: 'defect-testruns',
    open: (p) => openDefectTab(p, `/spaces/general/projects/runview/defects/${three.runs}`, 'testruns', 'Test runs', p.getByTestId('runs-tab')),
  },
  { name: 'defect-testcases', open: (p) => openDefectTab(p, DEFECT(), 'testcases', 'Test cases', p.locator('.dcase-link')) },
  {
    name: 'defect-link-case',
    open: async (p) => {
      await visit(p, `${DEFECT()}?tab=testcases`, p.getByTestId('link-case-open'))
      await p.getByTestId('link-case-open').click()
      await p.locator('.dlink-search').fill('session')
      await expect(p.locator('.dlink-row').first()).toBeVisible()
      await settle(p, 300)
    },
  },
  {
    name: 'defect-links',
    open: async (p) => {
      await openDefectTab(p, DEFECT(), 'links', 'Links', p.locator('.lks-row'))
      await p.getByTestId('links-url-input').fill('https://example.com/shop/issues/205')
    },
  },
  {
    name: 'defect-composer',
    scope: '[data-testid="issue-composer"]',
    open: async (p) => {
      await visit(p, `${DEFECT()}?tab=links`, p.getByTestId('links-compose'))
      await p.getByTestId('links-compose').click()
      await expect(p.getByTestId('composer-format-markdown')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'defect-signature', open: (p) => openDefectTab(p, DEFECT(), 'signature', 'Signature', p.locator('.pat-toggle')) },
  {
    name: 'defect-pattern',
    open: openPatternEditor,
  },
  // the same editor after "Check on server", its answer staged on the wire:
  // two failures of another defect would also match, so the preview draws
  // its Merge verb (D-5: no seed makes the server say so)
  {
    name: 'defect-pattern-checked',
    open: async (p) => {
      await p.route(new RegExp(`/defects/${two.defect}/pattern/preview$`), (route) =>
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              wouldDetach: { count: 0, sampleRids: [] },
              wouldAbsorb: { count: 0, sampleRids: [] },
              wouldAlsoMatch: { count: 2, defects: 1, sampleRids: [world.rid] },
            },
          }),
        }),
      )
      await openPatternEditor(p)
      await p.getByTestId('pattern-check-server').click()
      await expect(p.getByTestId('pattern-nudge-merge')).toBeVisible()
      await settle(p, 500)
    },
  },
  // the signature tab's own verbs, staged on the wire (no seed makes them):
  // two root-cause twins (the 36 px rows: the checkbox, "Merge here"), a
  // claimed shape (its Remove), and the rows' bar once one twin is picked
  {
    name: 'defect-twins',
    open: async (p) => {
      await stageSignature(p)
      await openDefectTab(p, RUNVIEW_DEFECT(), 'signature', 'Signature', p.getByTestId('signature-fingerprint-claim-remove'))
      await expect(p.locator('.trow')).toHaveCount(2)
      // one twin picked: the rows' bar draws its two verbs
      await p.locator('.trow .tcheck label').first().click()
      await expect(p.getByTestId('root-cause-fast-merge')).toBeVisible()
      await settle(p, 300)
      await standAt(p, p.getByTestId('signature-copy-fingerprint'))
    },
  },
  // the activity feed fails: its line offers Retry (D-5)
  {
    name: 'defect-activity-failed',
    scope: '[data-testid="activity-tab"]',
    staged: true,
    open: async (p) => {
      await p.route(new RegExp(`/defects/${two.defect}/activity\\?`), (route) => route.fulfill(boom))
      await openDefectTab(p, DEFECT(), 'activity', 'Activity', p.getByRole('button', { name: 'Retry' }))
      await settle(p, 300)
    },
  },
  // a tracker's refusal (staged: this server has no tracker): the issue
  // notice and its cross (D-5)
  {
    name: 'defect-notice',
    scope: '[data-testid="issue-create-notice"]',
    staged: true,
    open: async (p) => {
      await p.route(new RegExp(`/projects/touchfloors/trackers$`), (route) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: { trackers: [{ name: 'Staged', enabled: true }] } }) }),
      )
      await p.route(new RegExp(`/defects/${two.defect}/issues/create$`), (route) =>
        route.fulfill({
          status: 409,
          contentType: 'application/json',
          body: JSON.stringify({ error: { code: 'tracker-refused', message: 'The tracker refused the issue.', guidance: 'File it by hand, then link it here.' } }),
        }),
      )
      await visit(p, DEFECT(), p.getByTestId('defect-title'))
      await expect(p.getByRole('menuitem', { name: 'Create in Staged' })).toHaveCount(0)
      await p.getByTestId('defect-more-menu').locator('summary').first().click()
      await p.getByTestId('create-issue-menu').click()
      await p.getByTestId('create-issue-Staged').click()
      await expect(p.getByTestId('issue-create-notice')).toBeVisible()
      await settle(p, 300)
    },
  },
  // a suggestion with two occurrences confirms through the strip, whose
  // quiet link opens the pattern editor (D-5)
  {
    name: 'suggestion-confirm',
    open: async (p) => {
      await visit(p, `/spaces/general/projects/runview/defects?s=${three.confirmable}`, p.getByTestId('defect-view'))
      await p.getByRole('button', { name: 'Confirm', exact: true }).click()
      await expect(p.getByTestId('queue-confirm-strip')).toBeVisible()
      await expect(p.getByTestId('queue-confirm-strip-edit-pattern')).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'defect-activity', open: (p) => openDefectTab(p, DEFECT(), 'activity', 'Activity', p.getByTestId('activity-tab')) },
  { name: 'defect-changed', open: openDefectChanged },
  { name: 'suggestion', open: (p) => visit(p, `/spaces/general/projects/runview/defects?s=${three.suggestion}`, p.getByTestId('defect-view')) },
  {
    name: 'defects-select',
    open: async (p) => {
      await visit(p, `${HOME}/defects`, p.getByTestId('registry-select'))
      await p.getByTestId('registry-select').click()
      await expect(p.locator('.reg-row .checkbox, .reg .checkbox').first()).toBeVisible()
      await settle(p, 300)
    },
  },
  { name: 'preferences', open: (p) => visit(p, '/preferences/appearance', p.getByTestId('pref-theme')) },
  // zen draws the registry's own crumb row (the shell's top bar is hidden)
  { name: 'zen-defects', open: (p) => visit(p, `${HOME}/defects?zen=1`, p.locator('.rl-crumbbar a').first()) },
]

VIEWS.push(...LOT3_VIEWS)

// ── fix-touch-floors-rest, lot 1: the boards, read ──────────────────────
// the board with its sheets, menus and questions open, Manage, the new
// popover, the delete question, the filter bar and its sheets, the bare
// header, zen, focus and the empty board

const BOARDS = (): string => `${HOME}/dashboards`
const openBoard = async (page: Page, query = '', id = world.board): Promise<void> => {
  await visit(page, `${BOARDS()}/${id}${query}`, page.getByTestId('board-header').or(page.getByTestId('tor-zen-exit')))
  // the grid's widgets arrive after the header
  await settle(page, 300)
}
/** the board that declares filters, one condition and a time range applied */
const openFiltered = (page: Page): Promise<void> => openBoard(page, '?filter=verdict%3D%3Dfailed&from=1798000000000', dash.filtered)
const openManage = (page: Page): Promise<void> => visit(page, `${BOARDS()}/manage`, page.locator('.tpl-chip'))
const act = async (page: Page, control: Locator, opens: Locator): Promise<void> => {
  await control.click()
  await expect(opens.first()).toBeVisible()
  await settle(page, 400)
}
const layerOf = (page: Page): Locator => page.locator('[data-tor-layer]')
const menuRows = (page: Page): Locator => page.locator('.n-dropdown-menu .n-dropdown-option')
const MENU = '.n-dropdown-menu'

const DASH_VIEWS: View[] = [
  {
    name: 'dash-more',
    scope: layer,
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId('dashboard-more-trigger'), p.getByTestId('more-search'))
      await p.getByTestId('more-search').fill('e')
      await expect(p.getByTestId('more-search-clear')).toBeVisible()
    },
  },
  {
    name: 'dash-tab-menu',
    widths: [820],
    scope: MENU,
    menu: true,
    trigger: { sel: () => `[data-testid="tab-menu-${world.board}"]`, h: 24 },
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId(`tab-menu-${world.board}`), menuRows(p))
    },
  },
  {
    name: 'dash-refresh-menu',
    widths: [820],
    scope: MENU,
    menu: true,
    trigger: { sel: () => '[data-testid="board-refresh"]', h: 28 },
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId('board-refresh'), menuRows(p))
    },
  },
  {
    name: 'dash-widget-menu',
    scope: MENU,
    menu: true,
    open: async (p) => {
      await openBoard(p)
      await act(p, p.getByTestId('widget-menu-w5'), menuRows(p))
    },
  },
  { name: 'dash-filters', open: openFiltered },
  {
    name: 'dash-filter-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-adhoc-trigger'), p.getByTestId('filter-apply'))
    },
  },
  {
    name: 'dash-time-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-time-trigger'), p.getByTestId('filter-time-24h'))
    },
  },
  {
    name: 'dash-var-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-var-verdict'), layerOf(p).locator('.var-opt'))
    },
  },
  {
    name: 'dash-token-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('filter-var-milestone'), p.getByTestId('filter-var-pop-milestone'))
    },
  },
  {
    name: 'dash-group-sheet',
    scope: layer,
    open: async (p) => {
      await openFiltered(p)
      await act(p, p.getByTestId('board-group-by-add'), p.getByRole('dialog', { name: 'Pick a grouping field' }))
    },
  },
  { name: 'dash-manage', open: openManage },
  {
    name: 'dash-manage-menu',
    scope: MENU,
    menu: true,
    trigger: { sel: () => `[data-testid="row-menu-${world.board}"]`, h: 26 },
    open: async (p) => {
      await openManage(p)
      await act(p, p.getByTestId(`row-menu-${world.board}`), menuRows(p))
    },
  },
  {
    name: 'dash-manage-new',
    scope: layer,
    open: async (p) => {
      await openManage(p)
      await act(p, p.getByTestId('new-dashboard'), p.getByTestId('new-dashboard-popover'))
      await p.getByTestId('new-dashboard-name').fill('Nightly health')
    },
  },
  {
    name: 'dash-manage-delete',
    open: async (p) => {
      await openManage(p)
      await act(p, p.getByTestId(`row-menu-${world.board}`), menuRows(p))
      await act(p, menuRows(p).filter({ hasText: 'Delete' }), p.getByTestId(`confirm-delete-${world.board}`))
    },
  },
  { name: 'dash-zen', open: async (p) => visit(p, `${BOARDS()}/${world.board}?zen=1`, p.getByTestId('board-bare-fullscreen')) },
  { name: 'dash-focus', open: async (p) => openBoard(p, '?focus=w5') },
  { name: 'dash-focus-missing', open: async (p) => openBoard(p, '?focus=nothing') },
  { name: 'dash-empty', open: async (p) => openBoard(p, '', dash.empty) },
  {
    // the unsaved question: a dirty draft left by a tab
    name: 'dash-leave',
    widths: [820],
    scope: '[data-testid="unsaved-confirm"]',
    open: async (p) => {
      await visit(p, `${BOARDS()}/${world.board}/edit`, p.getByTestId('settings-var-add'))
      await p.getByTestId('settings-var-add').click()
      await act(p, p.getByTestId(`tab-${dash.empty}`), p.getByTestId('unsaved-confirm'))
    },
  },
]

VIEWS.push(...DASH_VIEWS)

// ── fix-touch-floors-rest, lot 2: the Test runs tab and the three controls ──
// THE FIXTURE IS STAGED ON THE WIRE (task 2.1): the runview project's
// confirmed defect, its rows widened on the way to the page with a branch,
// properties past the line's cut, retries on the first rows and names and a
// run title too long for one line. The split strip is a REAL hand-off from
// the compare view (two cases, each with clones of its matched run, so the
// crosses take three lines), never markup.

const RUNVIEW_HOME = '/spaces/general/projects/runview'
const LONG_NAME = 'shop.checkout.payments.ExpiredCardRefusalTest.refusesAnExpiredCardAndKeepsTheBasketForTheNextVisitOfTheReader'
const LONG_RUN = 'Nightly release regression of the payments platform, checkout, refunds and the basket'
const STAGED_PROPS = ['app.version', 'browser', 'build.number', 'cluster', 'commit', 'device', 'environment', 'os', 'region', 'suite']
const fakeRid = (kind: 'A' | 'S', n: number): string => `res_01J000000000000000000000${kind}${n}`
const RUNS_FEED = /\/(defects|triage\/queue)\/[^/]+\/occurrences\?/

interface FeedRow {
  resultId: string
  caseId: string
  caseName: string
  caseFullName: string
  runTitle: string
  branch: string
  status: string
  createdAt: number
  retries?: number
  attempts?: { resultId: string; status: string; matched: boolean; durationMs: number; at: number; attemptNo: number }[]
  runProperties?: Record<string, string>
}

async function stageRuns(page: Page, more = false, bare = false): Promise<void> {
  await page.route(RUNS_FEED, async (route) => {
    const res = await route.fetch()
    const body = (await res.json()) as { data: FeedRow[]; links: { next?: string } }
    const cases = [...new Set(body.data.map((o) => o.caseId))]
    body.data.forEach((o, i) => {
      o.caseFullName = o.caseName = `${LONG_NAME}${cases.indexOf(o.caseId) + 1}`
      o.runTitle = LONG_RUN
      o.branch = 'release/2026.12'
      o.runProperties = Object.fromEntries(STAGED_PROPS.map((k, n) => [k, `value-${n}`]))
      if (i < 3) {
        o.retries = 2
        o.attempts = [1, 2, 3].map((n) => ({
          resultId: n === 3 ? o.resultId : fakeRid('A', i * 3 + n),
          status: n === 3 ? o.status : 'broken',
          matched: n > 1,
          durationMs: 300 * n,
          at: o.createdAt + n,
          attemptNo: n,
        }))
      }
    })
    if (bare) Object.assign(body.data[0]!, { branch: '', runProperties: {} })
    if (more) body.links = { next: 'c2' }
    await route.fulfill({ response: res, json: body })
  })
}

async function openRuns(page: Page, query = '', more = false, bare = false): Promise<void> {
  await stageRuns(page, more, bare)
  await visit(page, `${RUNVIEW_HOME}/defects/${three.runs}?tab=testruns${query}`, page.getByTestId('runs-tab').locator('.r-row'))
  // the shot opens on the tab, not on the head above it
  await page.getByTestId('runs-tab').evaluate((el) => el.scrollIntoView({ block: 'start' }))
}

/** the runview project's mute, staged (the seed makes none): driven by the
 *  confirmed defect, on a case that has results */
async function stageMute(page: Page): Promise<string> {
  const rows = await ok<{ data: { caseId: string; caseName: string }[] }>(await page.request.get(`/api/v1/projects/runview/defects/${three.runs}/occurrences?scope=runs`), 'the defect rows')
  const id = 'mut_01J000000000000000000000M1'
  const mute = { id, projectId: 'runview', caseId: rows.data[0]!.caseId, caseName: rows.data[0]!.caseName, reason: 'the sandbox is down', defectId: three.runs, createdBy: 'anonymous', createdAt: Date.now() - 86_400_000 }
  await page.route(/\/api\/v1\/projects\/runview\/mutes(\?|$)/, (route) =>
    route.request().method() === 'GET' ? route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [mute], page: { limit: 10, offset: 0, total: 1 } }) }) : route.fallback(),
  )
  return id
}

/** the queue's suggestion as a fingerprint of medium confidence, so its
 *  head draws the confidence link to the confirmed defect */
async function openConfidence(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/projects\/runview\/triage\/queue(\/[^/?]+)?(\?|$)/, async (route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const res = await route.fetch()
    const body = (await res.json()) as { data: unknown }
    for (const s of [body.data].flat() as { id?: string; kind?: string; confidence?: string; defectId?: string }[]) {
      if (s?.id !== three.suggestion) continue
      s.kind = 'fingerprint'
      s.confidence = 'medium'
      s.defectId = three.runs
    }
    await route.fulfill({ response: res, json: body })
  })
  await visit(page, `${RUNVIEW_HOME}/defects?s=${three.suggestion}`, page.getByTestId('suggestion-confidence'))
  await page.getByTestId('suggestion-confidence').scrollIntoViewIfNeeded()
}

async function openMuteDriven(page: Page): Promise<void> {
  const id = await stageMute(page)
  await visit(page, `${RUNVIEW_HOME}/defects?m=${id}`, page.getByTestId('mute-driver'))
  await page.getByTestId('mute-driver').scrollIntoViewIfNeeded()
}

/** the compare view's "Split selected off…", six matched occurrences pinned */
async function openSplit(page: Page): Promise<void> {
  const real = new Map<string, string>()
  await page.route(/\/defects\/[^/]+\/case-runs\?/, async (route) => {
    const res = await route.fetch()
    const body = (await res.json()) as { data: { matches: number; runs: { rid: string; at: number; match: boolean }[] }[] }
    let n = 0
    for (const group of body.data) {
      const hit = group.runs.find((r) => r.match)!
      for (let k = 0; k < 2; k++) {
        const rid = fakeRid('S', ++n)
        real.set(rid, hit.rid)
        group.runs.push({ ...hit, rid, at: hit.at - n })
      }
      group.matches += 2
    }
    await route.fulfill({ response: res, json: body })
  })
  // a cloned run's document is its original's
  await page.route(/\/results\/res_01J000000000000000000000S\d/, async (route) => {
    const url = route.request().url()
    const fake = /res_01J000000000000000000000S\d/.exec(url)![0]
    await route.fulfill({ response: await route.fetch({ url: url.replace(fake, real.get(fake)!) }) })
  })
  await visit(page, `${RUNVIEW_HOME}/compare/defect?defect=${three.runs}`, page.locator('input[data-testid^="crg-check-"]'))
  const boxes = page.locator('label:has(input[data-testid^="crg-check-"])')
  await expect(boxes).toHaveCount(2)
  for (const box of await boxes.all()) await box.click()
  await page.getByTestId('dcv-bulk-split').click()
  await expect(page.getByTestId('split-pin-strip').locator('li')).toHaveCount(6)
  await settle(page, 800)
  // the hand-off's toast lies over the strip for a while
  await expect(page.getByTestId('toast')).toHaveCount(0, { timeout: 15_000 })
  await page.getByTestId('split-pin-strip').evaluate((el) => el.scrollIntoView({ block: 'center' }))
}

const openAttempts = async (page: Page): Promise<void> => {
  await openRuns(page)
  await page.locator('[data-testid^="runs-retry-"]').first().click()
  await expect(page.locator('[data-testid^="runs-attempts-"] a').first()).toBeVisible()
  await settle(page, 500)
}

const openByName = async (page: Page, bare = false): Promise<void> => {
  await openRuns(page, '', false, bare)
  await page.getByTestId('runs-groupby-tests').click()
  await expect(page.locator('.r-case-name').first()).toBeVisible()
  await settle(page, 300)
}

const openProps = async (page: Page): Promise<void> => {
  await openRuns(page)
  await page.locator('[data-testid^="runs-props-more-"]').first().click()
  await expect(page.locator('[data-testid^="runs-propop-"]')).toBeVisible()
  await settle(page, 300)
}

const RUNS_VIEWS: View[] = [
  { name: 'runs-byrun', open: (p) => openRuns(p) },
  { name: 'runs-attempts', open: openAttempts },
  { name: 'runs-bytest', open: (p) => openByName(p) },
  { name: 'runs-props', bare: '[data-testid^="runs-propop-"]', open: openProps },
  {
    name: 'runs-nomatch',
    open: async (p) => {
      await openRuns(p)
      await p.getByTestId('runs-tab').locator('.cfb input').first().fill('zzzz')
      await expect(p.getByTestId('runs-filter-clear')).toBeVisible()
      await settle(p, 300)
    },
  },
  {
    name: 'runs-failed',
    staged: true,
    open: async (p) => {
      await p.route(RUNS_FEED, (route) => route.fulfill(boom))
      await visit(p, `${RUNVIEW_HOME}/defects/${three.runs}?tab=testruns`, p.getByTestId('runs-tab').getByRole('button', { name: 'Retry' }))
    },
  },
  {
    name: 'runs-more',
    open: async (p) => {
      await openRuns(p, '', true)
      await p.getByTestId('runs-load-more').scrollIntoViewIfNeeded()
    },
  },
  {
    name: 'runs-suggestion',
    open: async (p) => {
      await stageRuns(p)
      await visit(p, `${RUNVIEW_HOME}/defects?s=${three.confirmable}&tab=testruns`, p.getByTestId('runs-tab').locator('.r-row'))
    },
  },
  {
    name: 'runs-mute',
    open: async (p) => {
      const id = await stageMute(p)
      await visit(p, `${RUNVIEW_HOME}/defects?m=${id}&tab=testruns`, p.getByTestId('runs-tab').locator('.r-row'))
    },
  },
  // the strip alone: its crosses are the lot's
  { name: 'split-strip', scope: '[data-testid="split-pin-strip"]', open: openSplit },
  // openspec fix-touch-rest, lot 3 (item 6i): the pattern editor with the strip
  // open, its helper CLOSED: the toggle's band reaches the Replace switch
  {
    name: 'split-editor',
    scope: '[data-testid="pattern-editor"]',
    open: async (p) => {
      await openSplit(p)
      await standAt(p, p.getByTestId('pattern-helper-toggle'))
    },
  },
  // the head alone: the Signature tab under it holds a link inside a sentence
  { name: 'confidence', scope: '.dhead', open: openConfidence },
  { name: 'mute-driven', open: openMuteDriven },
]

// under PAIRS the sweep's manifest carries the runs' contrast: `sweepCell`
// calls the view's hook for the table's `extra` (the helper stays free of
// this lot's page reads)
for (const view of RUNS_VIEWS) view.extra = async (page) => ({ contrast: await page.evaluate(readRunsContrast) })
VIEWS.push(...RUNS_VIEWS)

// ── fix-touch-floors-rest, lot 3: the filter chips ──────────────────────
// THE SCOPE IS THE BAR (`[data-testid="tor-filter"]`): the page round it is
// fix-touch-floors' lot 3's and this change's lot 2's. Three lists carry the
// bar (Test runs, Test cases, Defects), and each reads the fields it knows: the
// server refuses another's, so every list's two conditions are its own, ordered
// as today's bar shows them at rest: one and "+1" at 390, two at 820 (K7).
// THE NAMED FILTER IS STAGED ON THE WIRE: a saved filter has an owner, and the
// server here has no user. THE RAW CHIP is a condition nobody parses, so the
// server refuses it too: its view stages the refusal.

const TF = '[data-testid="tor-filter"]'
const F = (f: string): string => encodeURIComponent(f)
const chipLayer = '[data-tor-layer]'
/** a control's click that opens its panel, and the panel waited for */
const openPanel = async (page: Page, control: Locator, opens: Locator): Promise<void> => {
  await control.click()
  await expect(opens.first()).toBeVisible()
  await settle(page, 400)
}
/** each list's two conditions, as the three lists read them */
const LIST_FILTERS = {
  testruns: 'verdict==failed;branch==main',
  testcases: 'muted==true;current_status==failed',
  defects: 'status==new;category==product',
} as const
type List = keyof typeof LIST_FILTERS

const openList = (list: List, filter: string = LIST_FILTERS[list]) => async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/${list}?filter=${F(filter)}`, page.getByTestId('tor-filter-bar'))
}
const focusFilter = async (page: Page): Promise<void> => {
  await page.getByTestId('filter-input').focus()
  await settle(page, 300)
}
/** Test runs, a filter in the address, the field focused: the editing overlay */
const openEditing = (filter: string) => async (page: Page): Promise<void> => {
  await openList('testruns', filter)(page)
  await focusFilter(page)
}

/** the saved filters, staged: one personal favorite the address names by its id */
async function stageSaved(page: Page): Promise<void> {
  await page.route(/\/filters(\?|$)/, (route) => {
    if (!['fetch', 'xhr'].includes(route.request().resourceType())) return route.fallback()
    return route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        data: [{ id: 'flt_1', projectId: PROJECT, name: 'Nightly failures', filter: 'verdict==failed', favorite: true, scope: 'personal', owner: 'anonymous', createdAt: 1, updatedAt: 1 }],
      }),
    })
  })
}

/** the Group by control's add picker, on a grouping of one level: its gallery
 *  draws the star (the current grouping can be saved) */
const openGroupBy = async (page: Page): Promise<void> => {
  await visit(page, `${RUNS}?group_by=verdict`, page.getByTestId('tor-filter-bar'))
  await expect(page.locator('[data-testid^="group-by-chip-"]'), 'a grouping of one level is applied').toHaveCount(1)
  await openPanel(page, page.getByTestId('group-by-add'), page.getByTestId('group-by-add-popover'))
}

const REST3_VIEWS: View[] = [
  // the bar at rest, on the three lists
  { name: 'chips-testruns', scope: TF, open: openList('testruns') },
  { name: 'chips-testcases', scope: TF, open: openList('testcases') },
  { name: 'chips-defects', scope: TF, open: openList('defects') },
  // the editing overlay: empty, three conditions, a group, an "in" list, a raw chip
  {
    name: 'chips-empty',
    scope: TF,
    open: async (p) => {
      await visit(p, RUNS, p.getByTestId('tor-filter-bar'))
      await focusFilter(p)
    },
  },
  { name: 'chips-edit', scope: TF, open: openEditing('verdict==failed;branch==main,title==nightly') },
  { name: 'chips-group', scope: TF, open: openEditing('verdict==failed;(branch==main,branch==dev)') },
  { name: 'chips-in', scope: TF, open: openEditing('verdict=in=(failed,unstable,no-results)') },
  // the raw chip's cross stays (an unparsed condition has no card): 44 wide
  { name: 'chips-raw', scope: TF, staged: true, open: openEditing('verdict==failed;verdict=foo=bar') },
  // the bar's panels: the condition's card, the picker, its value step, the save form
  {
    name: 'chips-card',
    scope: chipLayer,
    // from the editing overlay, where every condition is drawn (a phone's bar at
    // rest shows one condition and the +N pill)
    open: async (p) => {
      await openEditing('verdict==failed')(p)
      await openPanel(p, p.locator(`${TF} .tok.field`).first(), p.getByTestId('filter-value-step'))
    },
  },
  // NO FIXED CLOCK on the two picker views (the helper's `clock`): the `+` opens
  // by a pointerdown of its own beside the root's capture-phase guard, and
  // Vue drops the second listener of one event while Date.now() stands still
  {
    name: 'chips-picker',
    scope: chipLayer,
    clock: false,
    open: async (p) => {
      await openList('testruns', 'verdict==failed')(p)
      await openPanel(p, p.getByTestId('filter-add'), p.getByTestId('filter-picker'))
    },
  },
  {
    name: 'chips-picker-step',
    scope: chipLayer,
    clock: false,
    open: async (p) => {
      await openList('testruns', 'verdict==failed')(p)
      await openPanel(p, p.getByTestId('filter-add'), p.getByTestId('filter-picker'))
      await openPanel(p, p.locator('.tfp-list .tfp-row').first(), p.getByTestId('filter-value-commit'))
    },
  },
  {
    name: 'chips-save',
    scope: chipLayer,
    open: async (p) => {
      await openList('testruns', 'verdict==failed')(p)
      await openPanel(p, p.getByTestId('filter-save'), p.getByTestId('filter-save-popover'))
      await p.getByTestId('filter-save-name').fill('red')
      await settle(p, 200)
    },
  },
  // the expand dialog: the block layout, its grips drawn for a finger
  {
    name: 'chips-dialog',
    scope: '[data-testid="filter-dialog"]',
    open: async (p) => {
      await openList('testruns', 'verdict==failed;(branch==main,branch==dev)')(p)
      await openPanel(p, p.getByTestId('filter-expand'), p.getByTestId('filter-dialog'))
    },
  },
  // the Group by card, with its star and the star's form
  { name: 'chips-groupby', scope: chipLayer, open: openGroupBy },
  {
    name: 'chips-groupby-star',
    scope: chipLayer,
    open: async (p) => {
      await openGroupBy(p)
      await openPanel(p, p.getByTestId('group-by-add-star'), p.getByTestId('group-by-add-star-name'))
      // a name, so Save is live (the sweep exempts a disabled control)
      await p.getByTestId('group-by-add-star-name').fill('Nightly')
      await settle(p, 200)
    },
  },
  // a named filter in the bar (its cross is not drawn under a finger)
  {
    name: 'chips-named',
    scope: TF,
    open: async (p) => {
      await stageSaved(p)
      await visit(p, `${RUNS}?filter=${F('verdict==failed')}&saved=flt_1`, p.getByTestId('tor-filter-bar'))
      // at 320 the named chip stands behind the +N pill; the sweep reads 390 and 820
      if (p.viewportSize()!.width >= 390) await expect(p.getByTestId('filter-named-token'), 'the named filter is drawn').toBeVisible()
      await settle(p, 300)
    },
  },
]

VIEWS.push(...REST3_VIEWS)

// ── J1 and J2 ───────────────────────────────────────────────────────────

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const view of VIEWS) {
      if (view.widths && !view.widths.includes(size.width)) continue
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`J1 J2 @pair ${view.name} ${theme} ${size.width}`, async ({ page, clean }) => {
          await sweepCell(page, clean, view, theme, size, PINS)
        })
      }
    }

    // F-1 (the UI review of lot 3): the segmented switch on ONE line and
    // inside its row. At 820 "Follow system" wrapped in its 32 px segment
    // and, the clip box let go, painted over the border and past the row
    test(`J1 ${size.width}: the segmented switch stays on one line inside its row`, async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await visit(page, '/preferences/appearance', page.getByTestId('pref-theme'))
      await coarse(page)
      // a label's lines: one client rect per line of its text (the band's
      // ::before reaches below the button and would feed scrollHeight)
      const read = await page.evaluate(() => {
        const lines = (b: HTMLElement): number => {
          const range = document.createRange()
          range.selectNodeContents(b)
          return new Set([...range.getClientRects()].filter((q) => q.width > 1 && q.height > 1).map((q) => Math.round(q.top))).size
        }
        return [...document.querySelectorAll<HTMLElement>('.segmented')].map((s) => {
          const r = s.getBoundingClientRect()
          const row = s.closest('.setting-row')!.getBoundingClientRect()
          return {
            label: s.getAttribute('aria-label') ?? '',
            wraps: [...s.querySelectorAll('button')].filter((b) => lines(b) > 1).length,
            inside: r.left >= row.left - 0.5 && r.right <= row.right + 0.5 && r.top >= row.top - 0.5 && r.bottom <= row.bottom + 0.5,
          }
        })
      })
      expect(read.length).toBeGreaterThan(0)
      expect(
        read.filter((s) => s.wraps || !s.inside).map((s) => `${s.label}: ${s.wraps ? 'a segment wraps' : 'the switch leaves its row'}`),
        'a segment wraps, or the switch leaves its row',
      ).toEqual([])
    })
  })
}

// ── the rail's space button (R6): drawn only with a second space ────────

/** the server holds one space, so the reader's project list is staged: one
 *  more project, in a second space, at the end of the real list */
async function secondSpace(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/projects(\?|$)/, async (route) => {
    if (route.request().method() !== 'GET') return route.fallback()
    const res = await route.fetch()
    const body = (await res.json()) as { data: Record<string, unknown>[] }
    body.data.push({ ...body.data[0], id: 'tf-elsewhere', name: 'tf-elsewhere', spaceId: 'spc_tf_elsewhere', spaceName: 'Elsewhere', spaceIcon: '' })
    await route.fulfill({ response: res, json: body })
  })
}

/** the four corners of the 44 px square round a control's centre, half a
 *  pixel inside: which of them answer the control */
function corners(el: Element): boolean[] {
  const r = el.getBoundingClientRect()
  return [[-1, -1], [1, -1], [-1, 1], [1, 1]].map(([dx, dy]) => {
    const h = document.elementFromPoint(r.left + r.width / 2 + dx! * 21.5, r.top + r.height / 2 + dy! * 21.5)
    return !!h && (h === el || el.contains(h))
  })
}

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}, a second space`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`J1 J2 @pair rail-space ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await secondSpace(page)
        await visit(page, RUNS, page.locator('li[data-testrun]'))
        await coarse(page)
        const button = page.getByTestId('space-switcher-mini')
        if (size.width === 390) {
          // a phone draws no rail: the More sheet carries the spaces
          await expect(button).toBeHidden()
          await page.getByTestId('bottom-bar').getByRole('button', { name: /more/i }).click()
          await expect(page.getByTestId('bottombar-space-switcher')).toBeVisible()
          // the phone's space switching is this selector: it answers the floor
          const selectorHit = await page.getByTestId('bottombar-space-switcher').evaluate((el) => {
            const r = el.getBoundingClientRect()
            const own = (dy: number): boolean => {
              const h = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2 + dy)
              return !!h && (h === el || el.contains(h))
            }
            let up = 0
            let down = 0
            while (up < 40 && own(-up)) up++
            while (down < 40 && own(down)) down++
            return up + down - 1
          })
          expect.soft(selectorHit, 'the More sheet\'s space selector answers the floor').toBeGreaterThanOrEqual(44)
          await settle(page, 400)
          await keep(page, `rail-space-${theme}-${size.width}`)
          clean('the second space on a phone')
          return
        }
        await expect(button).toBeVisible()
        // THE SHOT COMES FIRST, as in the sweep
        const table = await keep(page, `rail-space-${theme}-${size.width}`)
        const at = await button.evaluate(corners)
        const pins = [{ view: 'rail-space', sel: '.space-mini-btn', w: 32, h: 32 }]
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: 'nav.sidenav', owed: [], pins: pins.map((p) => p.sel) })
        table(readings)
        clean('the second space in the rail')
        if (theme === 'dark') return
        const live = readings.filter((r) => !r.exempt)
        expect.soft(at, 'the corners of the 44 px square answer the space button').toEqual([true, true, true, true])
        expect.soft(live.filter(short).map(told), 'J1: every control of the rail').toEqual([])
        expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), 'J2: no neighbour takes a point of a paint').toEqual([])
        expect.soft(moved(readings, pins), 'J3: the painted box is the base\'s').toEqual([])
      })
    }
  })
}

/** a sheet opens clear of its own trigger's band */
const DASH_TRIGGERS: { name: string; widths?: number[]; page: (p: Page) => Promise<void>; trigger: string; opens: (p: Page) => Locator }[] = [
  { name: 'Filter', page: openFiltered, trigger: '[data-testid="filter-adhoc-trigger"]', opens: (p) => p.getByTestId('filter-apply') },
  { name: 'Time range', page: openFiltered, trigger: '[data-testid="filter-time-trigger"]', opens: (p) => p.getByTestId('filter-time-24h') },
  { name: 'a variable', page: openFiltered, trigger: '[data-testid="filter-var-verdict"]', opens: (p) => layerOf(p).locator('.var-opt') },
  { name: 'the token variable', page: openFiltered, trigger: '[data-testid="filter-var-milestone"]', opens: (p) => p.getByTestId('filter-var-pop-milestone') },
  { name: 'the ad-hoc group', page: openBoard, trigger: '[data-testid="board-group-by-add"]', opens: (p) => p.getByRole('dialog', { name: 'Pick a grouping field' }) },
  { name: 'More', widths: [820], page: (p) => openBoard(p), trigger: '[data-testid="dashboard-more-trigger"]', opens: (p) => p.getByTestId('more-search') },
  { name: 'New dashboard', page: openManage, trigger: '[data-testid="new-dashboard"]', opens: (p) => p.getByTestId('new-dashboard-popover') },
]

for (const size of WIDTHS) {
  test.describe(`boards at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    for (const t of DASH_TRIGGERS) {
      if (t.widths && !t.widths.includes(size.width)) continue
      test(`K1 ${size.width}: ${t.name} answers 44 with its sheet open`, async ({ page, clean }) => {
        await t.page(page)
        await coarse(page)
        await act(page, page.locator(t.trigger), t.opens(page))
        const [read] = await page.evaluate(readControls, { sel: CONTROLS, scope: t.trigger, owed: [], pins: [] })
        expect({ tall: read!.hitH >= 44, stolen: read!.stolen }, told(read!)).toEqual({ tall: true, stolen: 0 })
        clean(t.name)
      })
    }

    test(`K1 ${size.width}: the filter row stands 44 and the templates keep their line`, async ({ page, clean }) => {
      await openBoard(page)
      await coarse(page)
      expect((await page.locator('.fbar').boundingBox())!.height, 'the filter row').toBe(44)
      await openManage(page)
      expect((await page.locator('.tpl-row').boundingBox())!.height, 'the templates on one line, as before').toBe(26)
      clean('heights')
    })

    // the sweep reads no radio button (its input takes no pointer)
    test(`K1 ${size.width}: the new popover's two scopes answer 44`, async ({ page, clean }) => {
      await openManage(page)
      await coarse(page)
      await act(page, page.getByTestId('new-dashboard'), page.getByTestId('new-dashboard-popover'))
      const scopes = await page.evaluate(readControls, { sel: '.n-radio-button', scope: '[data-testid="new-dashboard-popover"]', owed: [], pins: [] })
      expect(scopes.map((r) => r.hitH >= 44), scopes.map(told).join(' | ')).toEqual([true, true])
      expect(scopes.map((r) => r.h), 'the painted box is the base\'s').toEqual([34, 34])
      clean('scopes')
    })

    test(`K1 ${size.width}: a tap in Manage dashboards' band opens Manage`, async ({ page, clean }) => {
      await openBoard(page)
      await act(page, page.getByTestId('dashboard-more-trigger'), page.getByTestId('more-manage'))
      await tapBand(page, page.getByTestId('more-manage'))
      await expect(page.getByTestId('dashboards-manage')).toBeVisible()
      clean('manage')
    })

    test(`K1 ${size.width}: a tap in Apply's band applies`, async ({ page, clean }) => {
      await openFiltered(page)
      await act(page, page.getByTestId('filter-adhoc-trigger'), page.getByTestId('filter-apply'))
      await tapBand(page, page.getByTestId('filter-apply'), 'foot')
      await expect(page.getByTestId('filter-apply')).toHaveCount(0)
      clean('applied')
    })

    test(`K2 ${size.width}: a dropdown's row is a control, 44 tall, and a tap at its top edge chooses it`, async ({ page, clean }) => {
      await openManage(page)
      await coarse(page)
      await act(page, page.getByTestId(`row-menu-${world.board}`), menuRows(page))
      const rows = await page.evaluate(readControls, { sel: CONTROLS, scope: MENU, owed: [], pins: [] })
      expect(rows.length, 'every row of the menu is read').toBe(await menuRows(page).count())
      expect(rows.map((r) => r.hitH >= 44), rows.map(told).join(' | ')).toEqual(rows.map(() => true))
      const row = menuRows(page).filter({ hasText: 'Delete' })
      const box = (await row.boundingBox())!
      await page.touchscreen.tap(box.x + box.width / 2, box.y + 1)
      await expect(page.getByTestId(`confirm-delete-${world.board}`)).toBeVisible()
      clean('a row chosen')
    })
  })
}

test.describe('boards at 820, the strip under a finger', () => {
  test.use({ viewport: { width: 820, height: 1180 }, hasTouch: true, isMobile: true })
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
  })

  test('K1 820: a tap in the band of Auto-refresh opens its menu', async ({ page, clean }) => {
    await openBoard(page)
    await tapBand(page, page.getByTestId('board-refresh'))
    await expect(menuRows(page).first()).toBeVisible()
    clean('refresh')
  })

  test('K1 820: a tap in the band of Edit opens the editor', async ({ page, clean }) => {
    await openBoard(page)
    await tapBand(page, page.getByTestId('dashboard-edit'))
    await expect(page.getByTestId('builder-grid')).toBeVisible()
    clean('edit')
  })
})

test.describe('boards at 1024, a finger on the wide strip', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test('K1 1024: the active tab and its menu are whole in the strip', async ({ page, clean, request }) => {
    test.setTimeout(120_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    // boards of this cell's own, deleted after it: enough that the strip
    // overflows, so the prefix has to yield to the active tab and to its
    // 44 wide menu; the widths step past every place the last tab can fall
    const doc = (await ok<{ data: { id: string; doc: Record<string, unknown> }[] }>(await request.get(`${API}/dashboards`), 'boards')).data.find((b) => b.id === dash.empty)!.doc
    const made: string[] = []
    try {
      for (const name of ['Filler', 'Filler of a longer name', 'Filler two', 'Filler of the middle', 'Fill', 'Filler the last']) {
        const created = await ok<{ data?: { id: string }; id?: string }>(await request.post(`${API}/dashboards`, { data: { name, doc: { ...doc, name } } }), `board ${name}`)
        made.push(created.data?.id ?? created.id ?? '')
      }
      await openBoard(page, '', made[made.length - 1]!)
      await coarse(page)
      await expect(page.getByTestId('dashboard-more-trigger'), 'the strip overflows').toContainText(/\d/)
      for (let width = 1024; width <= 1216; width += 8) {
        await page.setViewportSize({ width, height: 768 })
        await settle(page, 200)
        const fit = await page.evaluate(() => {
          const list = document.querySelector('.dtabs-list')!.getBoundingClientRect()
          const menu = document.querySelector('.dtab-menu')!.getBoundingClientRect()
          const tab = document.querySelector('.dtabs-list [aria-selected="true"]')!.getBoundingClientRect()
          return { tab: tab.right <= list.right + 0.5, menu: menu.right <= list.right + 0.5, w: menu.width }
        })
        expect.soft(fit, `at ${width}`).toEqual({ tab: true, menu: true, w: 44 })
      }
    } finally {
      for (const id of made) await request.delete(`${API}/dashboards/${id}`)
    }
    await page.setViewportSize({ width: 1024, height: 768 })
    await openBoard(page, '', dash.empty)
    await coarse(page)
    const [read] = await page.evaluate(readControls, { sel: CONTROLS, scope: '.dtab-menu', owed: [], pins: [] })
    expect({ w: read!.hitW >= 44, h: read!.hitH >= 44 }, told(read!)).toEqual({ w: true, h: true })
    await act(page, page.getByTestId(`tab-menu-${dash.empty}`), menuRows(page))
    for (const h of await menuRows(page).evaluateAll((els) => els.map((e) => e.getBoundingClientRect().height))) expect(h).toBe(44)
    clean('1024')
  })
})

test.describe('boards at 320, a finger on wrapped templates', () => {
  test.use({ viewport: { width: 320, height: 700 }, hasTouch: true, isMobile: true })

  test("K1 320: the templates' lines stand 18 apart and each answers 44", async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openManage(page)
    await coarse(page)
    const lines = await page.locator('.tpl-chip').evaluateAll((els) => {
      const boxes = els.map((e) => e.getBoundingClientRect())
      const tops = [...new Set(boxes.map((b) => b.top))].sort((a, b) => a - b)
      return { count: tops.length, gap: tops.length > 1 ? tops[1]! - tops[0]! - boxes[0]!.height : 0 }
    })
    expect(lines).toEqual({ count: 2, gap: 18 })
    const reads = await page.evaluate(readControls, { sel: CONTROLS, scope: '.tpl-row', owed: [], pins: [] })
    expect(reads.length, 'the templates').toBe(3)
    expect(reads.filter((r) => short(r) || r.stolen).map(told)).toEqual([])
    clean('320')
  })
})

test.describe('boards, a short screen with a finger', () => {
  // a phone held sideways: the tab menu's six rows run past the room under it
  test.use({ viewport: { width: 820, height: 360 }, hasTouch: true, isMobile: true })

  test('K1 820: a menu taller than the screen scrolls, and its last row is reached', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openBoard(page)
    await act(page, page.getByTestId(`tab-menu-${world.board}`), menuRows(page))
    const last = menuRows(page).last()
    await last.scrollIntoViewIfNeeded()
    const read = await page.locator(MENU).evaluate((menu) => {
      const m = menu.getBoundingClientRect()
      const rows = menu.querySelectorAll('.n-dropdown-option')
      const r = rows[rows.length - 1]!.getBoundingClientRect()
      const h = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
      return {
        scrolls: menu.scrollHeight > menu.clientHeight,
        inside: m.top >= 0 && m.bottom <= innerHeight,
        last: r.top >= m.top - 0.5 && r.bottom <= m.bottom + 0.5,
        reached: rows[rows.length - 1]!.contains(h),
        height: r.height,
      }
    })
    expect(read).toEqual({ scrolls: true, inside: true, last: true, reached: true, height: 44 })
    clean('short screen')
  })
})

// D1: with a mouse no band is drawn and no box differs on the lot's views

/** runs in the page: every control and every row, line or panel the lot's
 *  rules size, as boxes; a popover's distance from its trigger, which no box
 *  shows; and every band drawn */
function readDashBoxes(sel: string): { bands: string[]; boxes: string[] } {
  const rows = '.fbar,.tpl-row,.nf,.nf-actions,.tor-list-row,.dtabs,.focus-bar,.time-pop,.var-list li,.adhoc-actions,.more-row,.more-foot,.leave-bar,.bare-head,.n-radio-button,.n-dropdown-menu,.tor-pop'
  // the page and its layers: the shell's rail and bar are not the lot's, and
  // the rail's names count what other cells file
  const seen = (q: string): HTMLElement[] =>
    [...document.querySelectorAll<HTMLElement>(q)].filter((e) => e.checkVisibility() && e.getBoundingClientRect().width > 1 && !e.closest('.sidenav,.topbar,.skip-link'))
  // by test id, accessible name or class: never by text, which holds ages;
  // a board's id differs from world to world
  const name = (e: Element): string =>
    (e.getAttribute('data-testid') ?? e.getAttribute('aria-label') ?? [...e.classList][0] ?? e.tagName.toLowerCase()).replace(/dsh_[0-9a-f]+/g, '#')
  const boxes = seen(`${sel},${rows}`).map((e) => {
    const r = e.getBoundingClientRect()
    return `${name(e)} ${Math.round(r.width)}x${Math.round(r.height)}`
  })
  for (const pop of seen('.tor-pop')) {
    const trigger = document.getElementById(`${pop.id}-t`)
    if (trigger) boxes.push(`gap ${name(trigger)} ${Math.round(pop.getBoundingClientRect().top - trigger.getBoundingClientRect().bottom)}`)
  }
  const bands = seen('*')
    .filter((el) => {
      const b = getComputedStyle(el, '::before')
      return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
    })
    .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`)
  return { bands, boxes }
}

/** the boxes read at the base (b89e212c) with a mouse at 1440 (TOR_TF_DUMP
 *  writes them) */
const BOARD_BOXES_AT_1440: Record<string, string[]> = {
  'dash-board': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18',
  ],
  'dash-more': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'More dashboards 322x249', 'more-search 278x30',
    'more-search-clear 22x22', 'more-row 304x31', 'more-open-# 278x31', 'more-pin-# 24x24', 'more-row 304x31', 'more-open-# 278x31',
    'more-pin-# 24x24', 'more-row 304x31', 'more-open-# 278x31', 'more-pin-# 24x24', 'more-row 304x31', 'more-open-# 278x31', 'more-pin-# 24x24',
    'more-foot 304x37', 'new-dashboard 144x28', 'more-manage 124x21', 'gap dashboard-more-trigger 6',
  ],
  'dash-tab-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'n-dropdown-menu 141x230', 'n-dropdown-option 141x34',
    'n-dropdown-option 141x34', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34',
  ],
  'dash-refresh-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'n-dropdown-menu 140x178', 'n-dropdown-option 140x34',
    'n-dropdown-option 140x34', 'n-dropdown-option 140x34', 'n-dropdown-option 140x34', 'n-dropdown-option 140x34',
  ],
  'dash-widget-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'n-dropdown-menu 143x76', 'n-dropdown-option 143x34',
    'n-dropdown-option 143x34',
  ],
  'dash-filters': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18',
  ],
  'dash-filter-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Add a filter 466x96', 'Move verdict = failed 20x20', 'Edit condition verdict = 68x24',
    'Edit value failed of verdict 33x20', 'Remove value failed from verdict 20x20', 'filter-add 24x24', 'filter-input 24x24', 'filter-save 24x24',
    'filter-expand 24x24', 'adhoc-actions 440x28', 'filter-apply 62x28', 'gap filter-adhoc-trigger 6',
  ],
  'dash-time-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Time range 315x217', 'time-pop 289x191', 'filter-time-24h 289x30', 'filter-time-7d 289x30', 'filter-time-30d 289x30',
    'filter-time-90d 289x30', 'filter-time-all 289x30', 'From date 118x24', 'To date 118x24', 'gap filter-time-trigger 6',
  ],
  'dash-var-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Values for Verdict 266x113', 'li 240x30', 'input 13x13', 'li 240x30', 'input 13x13', 'gap filter-var-verdict 6',
  ],
  'dash-token-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Values for Milestone 813x189', 'li 787x52', 'filter-var-opt-@current 13x13', 'li 787x52', 'filter-var-opt-@previous 13x13',
    'gap filter-var-milestone 6',
  ],
  'dash-group-sheet': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-var-verdict 106x28',
    'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 114x28', 'filter-reset 58x28', 'board-group-by-add 153x24',
    'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24', 'widget-form-w5 34x24', 'widget-menu-w5 24x24',
    'a 66x18', 'a 66x18', 'Pick a grouping field 480x279', 'board-group-by-add-search 478x32', 'board-group-by-add-builtin-by-verdict 462x32',
    'board-group-by-add-nav-run 152x32', 'board-group-by-add-nav-label 152x32', 'board-group-by-add-field- 318x32',
    'board-group-by-add-field-verdict 318x32', 'board-group-by-add-field-lifecycle 318x32', 'board-group-by-add-field-external_ref 318x32',
    'gap board-group-by-add 6',
  ],
  'dash-manage': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34',
    'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26', 'template-trends 85x26',
    'template-quality 87x26',
  ],
  'dash-manage-menu': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34',
    'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26', 'template-trends 85x26',
    'template-quality 87x26', 'n-dropdown-menu 141x85', 'n-dropdown-option 141x34', 'n-dropdown-option 141x34',
  ],
  'dash-manage-new': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34',
    'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26', 'template-trends 85x26',
    'template-quality 87x26', 'New dashboard 326x289', 'nf 300x54', 'new-dashboard-name 300x30', 'nf 300x52', 'n-base-selection 300x28', 'nf 300x58',
    'n-radio-button 81x34', 'n-radio-input 72x30', 'n-radio-button 179x34', 'n-radio-input 170x30', 'nf-actions 300x30', 'ghost 73x30',
    'new-dashboard-create 73x30', 'gap new-dashboard 6',
  ],
  'dash-manage-delete': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'dashboard-more-trigger 71x28', 'new-dashboard 146x28',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33',
    'confirm-delete-yes-# 61x24', 'ghost 52x24', 'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26',
    'dashboard-row-# 1172x34', 'tor-list-row-link 1172x33', 'row-menu-# 26x26', 'tpl-row 1172x26', 'template-last-test-runs 127x26',
    'template-trends 85x26', 'template-quality 87x26',
  ],
  'dash-zen': [
    'dashboard-tabs 1392x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'board-bare-header 1392x40',
    'board-bare-fullscreen 26x26', 'widget-menu-w1 24x24', 'widget-menu-w2 24x24', 'widget-menu-w3 24x24', 'widget-menu-w4 24x24',
    'widget-form-w5 34x24', 'widget-menu-w5 24x24', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18', 'tor-zen-exit 83x32',
  ],
  'dash-focus': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'focus-bar 1172x28', 'focus-exit 121x26', 'a 66x18', 'a 66x18', 'a 66x18', 'a 66x18',
  ],
  'dash-focus-missing': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'focus-exit 121x26',
  ],
  'dash-empty': [
    'dashboard-tabs 1172x36', 'tab-# 130x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'board-refresh 58x28',
    'board-fullscreen 28x28', 'dashboard-more-trigger 71x28', 'dashboard-edit 51x28', 'fbar 1172x32', 'filter-adhoc-trigger 72x28',
    'board-group-by-add 153x24', 'board-empty-edit 78x21',
  ],
  'dash-leave': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'unsaved-confirm 1172x46', 'unsaved-keep 106x28', 'unsaved-discard 73x28', 'unsaved-save 57x28', 'add-widget 117x30', 'builder-settings 171x30',
    'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30', 'fbar 1172x32', 'filter-var- 68x28', 'filter-adhoc-trigger 72x28',
    'filter-time-trigger 104x28', 'board-group-by-add 153x24', 'builder-config-w1 24x24', 'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24',
    'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24', 'builder-config-w3 24x24', 'builder-duplicate-w3 24x24',
    'builder-rm-w3 24x24', 'builder-config-w4 24x24', 'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'builder-config-w5 24x24',
    'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24', 'settings-name 266x28', 'filter-add 24x24', 'filter-input 224x24',
    'settings-group-levels-add 153x24', 'settings-var-key-0 266x28', 'settings-var-label-0 91x28', 'settings-var-default-0 91x28',
    'settings-var-multi-0 13x28', 'settings-var-rm-0 22x22', 'settings-var-add 131x26', 'n-base-selection 266x28', 'n-base-selection 266x28',
    'settings-set-default 152x28', 'settings-delete 85x28',
  ],
}

test.describe('boards, a mouse', () => {
  // the pair shoots both themes; the boxes are the same in both
  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`D1 @pair boards 1440${theme === 'dark' ? ' dark' : ''}: no band is drawn and no box differs`, async ({ page, clean }) => {
      test.setTimeout(240_000)
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      for (const view of [{ name: 'dash-board', open: (p: Page) => openBoard(p) }, ...DASH_VIEWS]) {
        await view.open(page)
        expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
        if (PAIRS) await page.evaluate(pinStamp)
        const table = await keep(page, `d1-${view.name}-${theme}-1440`)
        if (PAIRS) table([], await page.evaluate(readInk, CONTROLS))
        const read = await page.evaluate(readDashBoxes, CONTROLS)
        if (DUMP && theme === 'light') appendFileSync(DUMP, JSON.stringify({ boards: view.name, boxes: read.boxes }) + '\n')
        expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
        expect.soft(read.boxes, `${view.name}: the boxes are the base's`).toEqual(BOARD_BOXES_AT_1440[view.name])
        await page.keyboard.press('Escape')
      }
      clean('D1 boards')
    })
  }
})

// ── J4 to J7 ────────────────────────────────────────────────────────────

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}, the taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`J4 ${size.width}: a control clipped at runtime reads short, and whole again`, async ({ page }) => {
      await visit(page, RUNS, page.getByTestId('testrun-sort-trigger'))
      await coarse(page)
      const read = async (): Promise<number> =>
        (await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="testrun-sort"]', owed: [], pins: [] }))[0]!.hitH
      expect(await read(), 'whole').toBeGreaterThanOrEqual(44)
      const host = page.getByTestId('testrun-sort')
      await host.evaluate((el) => {
        const h = el.firstElementChild!.getBoundingClientRect().height
        el.setAttribute('style', `overflow: hidden; height: ${h}px`)
      })
      expect(await read(), 'clipped').toBeLessThan(44)
      await host.evaluate((el) => el.removeAttribute('style'))
      expect(await read(), 'whole again').toBeGreaterThanOrEqual(44)
    })

    test(`J5 ${size.width}: a tap in Detach's band asks`, async ({ page, clean }) => {
      await openCase(page)
      await tapBand(page, page.locator('[data-testid^="result-defect-links-detach-dfc"]').first())
      await expect(page.getByTestId('result-defect-links-detach-cancel')).toBeVisible()
      clean('detach asks')
    })

    test(`J5 ${size.width}: a tap in the theme switch's band changes the theme`, async ({ page, clean }) => {
      await visit(page, RUNS, page.locator('li[data-testrun]'))
      // on a phone the switch stands in the More sheet
      if (size.width === 390) {
        await page.getByTestId('bottom-bar').getByRole('button', { name: /more/i }).click()
        await settle(page, 400)
      }
      const toggle = page.locator('.theme-toggle:visible')
      const before = await toggle.getAttribute('aria-label')
      await tapBand(page, toggle)
      await expect(toggle).not.toHaveAttribute('aria-label', before!)
      clean('theme changes')
    })

    test(`J5 ${size.width}: a tap in Retry's band asks again`, async ({ page }) => {
      let asked = 0
      await page.route(/\/api\/v1\/projects\/touchfloors\/testruns(\?|$)/, (route) => {
        asked++
        return route.fulfill(boom)
      })
      await visit(page, RUNS, page.getByRole('button', { name: 'Retry' }))
      const before = asked
      await tapBand(page, page.getByRole('button', { name: 'Retry' }))
      await expect.poll(() => asked).toBeGreaterThan(before)
    })

    test(`J5 ${size.width}: a tap in the run toggle's band opens the earlier attempts`, async ({ page, clean }) => {
      await openHistory(page)
      const toggle = page.locator('[data-testid^="history-run-toggle-"]').first()
      await expect(toggle).toHaveAttribute('aria-expanded', 'false')
      await tapBand(page, toggle)
      await expect(toggle).toHaveAttribute('aria-expanded', 'true')
      clean('the run toggle opens')
    })

    test(`J5 ${size.width}: a tap in Sign in's band submits`, async ({ page }) => {
      let sent = 0
      page.on('request', (r) => {
        if (r.method() === 'POST' && r.url().endsWith('/api/v1/auth/login')) sent++
      })
      await openSignIn(page)
      await tapBand(page, page.getByRole('button', { name: 'Sign in' }))
      await expect.poll(() => sent).toBe(1)
    })

    test(`J5 ${size.width}: a tap in Cancel's band closes the dialog`, async ({ page, clean }) => {
      await openNewProject(page)
      // a named draft is dirty: the empty form closes without the ask
      await page.getByTestId('project-create-dialog').locator('input').first().fill('')
      await tapBand(page, page.getByTestId('project-create-dialog').getByRole('button', { name: 'Cancel' }))
      await expect(page.getByTestId('project-create-dialog')).toHaveCount(0)
      clean('the dialog closes')
    })

    // the Defect chip: Failures and Retry walk open tree nodes their filter
    // drops, which the server answers 404 (the base does the same)
    test(`J5 ${size.width}: a tap in the report's Defect filter band filters`, async ({ page, clean }) => {
      await openReport(page)
      await tapBand(page, page.getByTestId('quick-defect'))
      await expect(page.getByTestId('quick-clear')).toBeVisible()
      clean('the filter chip filters')
    })

    test(`J5 ${size.width}: a tap in the hide dialog's Cancel band closes it`, async ({ page, clean }) => {
      await openReport(page)
      await page.getByTestId('report-menu').click()
      await page.getByTestId('menu-hide').click()
      await tapBand(page, page.getByTestId('hide-cancel'))
      await expect(page.getByTestId('hide-confirm-dialog')).toHaveCount(0)
      clean('the hide dialog closes')
    })

    test(`J5 ${size.width}: a tap in the compare square's band compares`, async ({ page, clean }) => {
      await visit(page, `${TV}/${two.tvRun}/report?tab=history#${two.tvRid}`, page.locator('.cmp-btn'))
      await coarse(page)
      await tapBand(page, page.locator('a.cmp-btn:visible').first())
      await expect(page).toHaveURL(/\/compare/)
      clean('the square opens compare')
    })

    test(`J5 ${size.width}: a tap in the full report's band opens it`, async ({ page, clean }) => {
      await visit(page, `${TV}/${two.tvRun}/report/external/${two.tvRid}`, page.locator('.ext-open'))
      await tapBand(page, page.locator('.ext-open'))
      await expect(page).not.toHaveURL(/\/external\//)
      clean('the full report opens')
    })

    test(`J5 ${size.width}: a tap in Side by side's band switches the presentation`, async ({ page, clean }) => {
      await visit(page, `${TV}/${two.tvRun}/compare?base=${two.tvPrior}`, page.locator('.clist-row'))
      const side = page.getByRole('button', { name: 'Side by side' })
      await tapBand(page, side)
      await expect(side).toHaveAttribute('aria-pressed', 'true')
      clean('side by side')
    })

    test(`J5 ${size.width}: a tap in Matrix's band switches the mode`, async ({ page, clean }) => {
      await openCompareHistory(page)
      await tapBand(page, page.getByRole('button', { name: /^Matrix/ }))
      await expect(page).toHaveURL(/\/compare\/matrix/)
      clean('the matrix mode')
    })

    // J2's 25 points are 8 percent apart: a band that takes a 2 px strip of a
    // tall neighbour's paint stands between them. The switcher's Retry band
    // reaches below its line, over the seam, into the first option: the
    // option's top rows are read point by point (R3)
    test(`J2 ${size.width}: the switcher's Retry band takes no point of the first option's paint`, async ({ page }) => {
      await openSwitcherFailed(page)
      await coarse(page)
      const taken = await page.locator('.rs-opt').first().evaluate((el) => {
        const r = el.getBoundingClientRect()
        let n = 0
        for (let y = r.top + 0.5; y < r.top + 4; y += 0.5) {
          for (let x = r.left + 1; x < r.right - 1; x += 2) {
            const h = document.elementFromPoint(x, y)
            if (h && !el.contains(h) && h.closest('.tor-hit')) n++
          }
        }
        return n
      })
      expect(taken, 'points of the first option\'s top rows answer a band').toBe(0)
    })

    test(`J5 ${size.width}: a tap at a run row's foot opens its report`, async ({ page }) => {
      await visit(page, RUNS, page.locator('li[data-testrun]'))
      const row = page.locator('li[data-testrun]').first()
      const box = (await row.boundingBox())!
      const run = await row.getAttribute('data-testrun')
      await page.touchscreen.tap(box.x + box.width - 40, box.y + box.height - 4)
      await expect(page).toHaveURL(new RegExp(`/testruns/${run}/report`))
    })

    // lot 3: a row's chevron, a verb in the body, the head's More under "Show
    // changes", a crumb and a segmented switch
    test(`J5 ${size.width}: a tap in a milestone chevron's band opens its census`, async ({ page, clean }) => {
      await visit(page, `${HOME}/milestones`, page.getByText('Autumn release'))
      // the chevron's band hangs: under its paint, inside its row
      await tapBand(page, page.getByTestId('milestone-expand-Autumn release'), 'foot')
      await expect(page.getByTestId('milestone-census')).toBeVisible()
      clean('the census')
    })

    test(`J5 ${size.width}: a tap in Open signature's band opens the tab`, async ({ page, clean }) => {
      await visit(page, DEFECT(), page.getByTestId('overview-open-signature'))
      await tapBand(page, page.getByTestId('overview-open-signature'))
      await expect(page).toHaveURL(/tab=signature/)
      clean('the signature')
    })

    test(`J5 ${size.width}: More answers at its foot while "Show changes" stands under it`, async ({ page, clean }) => {
      await openDefectChanged(page)
      const more = page.locator('.more-btn')
      const box = (await more.boundingBox())!
      await page.touchscreen.tap(box.x + box.width / 2, box.y + box.height - 2)
      await expect(page.locator('.dmenu-list').first()).toBeVisible()
      clean('the menu')
    })

    test(`J5 ${size.width}: a tap in a zen crumb's band goes up`, async ({ page, clean }) => {
      await visit(page, `${HOME}/defects?zen=1`, page.locator('.rl-crumbbar a'))
      await tapBand(page, page.locator('.rl-crumbbar a.root'))
      await expect(page).toHaveURL(/\/projects(\?|$)/)
      clean('the projects')
    })

    // D-1 (the code review of lot 3): the "1 run" band hangs UPWARD from the
    // link, so the row under it takes none of it; with the rename field open
    // over it (the row's first line grows to the input's 44) nothing
    // pressable stands over the band, and a tap at its top edge opens the runs
    test(`J5 ${size.width}: a tap in a milestone's "1 run" band opens its runs, the rename field open`, async ({ page, clean }) => {
      await openMilestones(page)
      const link = page.getByTestId(`milestone-row-${SECOND_MS}`).locator('.runlink')
      await expect(link, 'the second milestone holds its one run').toHaveText('1 run')
      await page.getByTestId(`milestone-menu-${SECOND_MS}`).click()
      await page.getByRole('menuitem', { name: 'Rename…' }).click()
      await expect(page.getByLabel('Milestone name')).toBeVisible()
      // the row's first line grows to the input's 44: let it settle
      await settle(page, 400)
      await tapBand(page, link, 'top')
      await expect(page).toHaveURL(/\/testruns(\?|$)/)
      clean('the runs')
    })

    if (size.width === 820) {
      test(`J5 ${size.width}: a tap in the Cards view's band switches to cards`, async ({ page, clean }) => {
        await visit(page, RUNS, page.locator('li[data-testrun]'))
        const cards = page.getByRole('button', { name: 'Card view' })
        await tapBand(page, cards)
        await expect(cards).toHaveAttribute('aria-pressed', 'true')
        clean('the cards')
      })
    }

    test(`J6 ${size.width}: the top bar keeps its 48 px and the first run stays high`, async ({ page, clean }) => {
      const bar = async (): Promise<number> => (await page.locator('header.topbar').boundingBox())!.height
      await visit(page, RUNS, page.locator('li[data-testrun]'))
      await coarse(page)
      expect.soft(await bar(), 'the bar on a list').toBe(48)
      expect.soft((await page.locator('li[data-testrun]').first().boundingBox())!.y, 'the first test run').toBeLessThanOrEqual(250)
      if (size.width === 390) {
        await visit(page, `${HOME}/dashboards/${world.board}`, page.locator('.crumb-section.link'))
        expect.soft(await bar(), 'the bar on a board').toBe(48)
      }
      clean('the bar')
    })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`J7 @pair the direction is a menu choice, Test runs ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openRunSort(page)
        await coarse(page)
        await keep(page, `sort-testruns-open-${theme}-${size.width}`)
        await sortByKeys(page, 'testrun-sort-trigger', 'sort-', 'sort-dir-')
        await expect(page).toHaveURL(/order=created(%3A|:)asc/)
        clean('the Test runs sort menu')
      })

      test(`J7 @pair the direction is a menu choice, Defects ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openDefectSort(page)
        await coarse(page)
        await keep(page, `sort-defects-open-${theme}-${size.width}`)
        await sortByKeys(page, 'registry-sort', 'registry-sort-', 'registry-sort-dir-')
        await expect(page.getByTestId('registry-sort')).toHaveAttribute('aria-label', /ascending$/)
        clean('the Defects sort menu')
      })
    }
  })
}

/** J7 on an open menu: the focus on the checked key, the walk from the last
 *  key into the pair and back to the first, then Enter on Ascending */
async function sortByKeys(page: Page, trigger: string, key: string, pair: string): Promise<void> {
  const menu = page.locator('[data-tor-layer] [role="menu"]').last()
  const items = menu.getByRole('menuitemradio')
  const ids = await items.evaluateAll((els) => els.map((e) => e.getAttribute('data-testid') ?? ''))
  const keys = ids.filter((i) => !i.startsWith(pair))
  expect.soft(ids.slice(keys.length), 'the pair, two menu choices').toEqual([`${pair}desc`, `${pair}asc`])
  const checked = await menu.locator(`[role="menuitemradio"][aria-checked="true"]:not([data-testid^="${pair}"])`).getAttribute('data-testid')
  expect(checked, 'a key is checked').toContain(key)
  await expect(page.getByTestId(checked!), 'focus opens on the checked key').toBeFocused()
  const axe = await new AxeBuilder({ page }).include('[data-tor-layer]').analyze()
  expect.soft(axe.violations.map((v) => v.id), 'axe on the open menu').not.toContain('aria-required-children')
  for (let i = keys.indexOf(checked!); i < keys.length - 1; i++) await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(keys[keys.length - 1]!)).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(`${pair}desc`)).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(`${pair}asc`)).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByTestId(keys[0]!)).toBeFocused()
  await page.keyboard.press('ArrowUp')
  await expect(page.getByTestId(`${pair}asc`)).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(menu).toHaveCount(0)
  await expect(page.getByTestId(trigger)).toBeFocused()
}

// ── D1 and the sideways scroll ──────────────────────────────────────────

test.describe('touch floors, the narrow page', () => {
  for (const width of [320, 390]) {
    test(`J6 ${width}: no page scrolls sideways`, async ({ browser }) => {
      test.setTimeout(240_000)
      const context = await browser.newContext({ viewport: { width, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })
      const page = await context.newPage()
      const wide: string[] = []
      // one view for each surface lot 3 moves
      // zen-defects stays LAST: its ?zen=1 outlives the navigation on one page
      const lot3 = ['milestones-census', 'case-metadata', 'case-comments', 'case-links', 'defect-overview', 'defect-testcases', 'defect-links', 'defect-composer', 'defect-pattern', 'defect-twins', 'defect-pattern-checked', 'suggestion-confirm', 'defect-notice', 'suggestion', 'preferences', 'zen-defects']
      for (const view of VIEWS.filter((v) => ['projects', 'testruns', 'board', 'labels', 'testcase', 'history', ...lot3].includes(v.name))) {
        await view.open(page)
        const over = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
        if (over > 0) wide.push(`${view.name}: ${over}px`)
      }
      expect(wide).toEqual([])
      await context.close()
    })
  }
})

// openspec fix-touch-rest, R14: the wide census's chips keep their room. The
// seed draws one line of chips between two lines of text, and a band over text
// takes no tap, so the sweep reads 44 without the room: the filter's box is read
test.describe('the wide census, a finger at 1024', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test("R14 1024: the census's chips keep their band's room", async ({ page, clean }) => {
    await openCensus(page)
    await coarse(page)
    const box = (await page.locator('.census-filter').boundingBox())!
    expect(box.height, "a chip's 19, and 13 over and under it").toBe(45)
    clean('the wide census, its room')
  })
})

// openspec fix-touch-rest, lot 3's fix round: the copy row's 44 px keeps its
// label on the value's line
test.describe('the Signature tab, a finger at 1440', () => {
  test.use({ viewport: { width: 1440, height: 900 }, hasTouch: true, isMobile: true })

  test('P1 1440: Fingerprint stands on the line of its hash', async ({ page, clean }) => {
    await VIEWS.find((v) => v.name === 'defect-twins')!.open(page)
    await coarse(page)
    const row = page.locator('.krow', { has: page.getByTestId('signature-copy-fingerprint') })
    // the top of the first line of text, not of the box round it
    const textTop = (el: Element): number => {
      const range = document.createRange()
      range.selectNodeContents(el)
      return range.getClientRects()[0]!.top
    }
    const label = await row.locator('dt').evaluate(textTop)
    const hash = await row.locator('dd code').evaluate(textTop)
    expect(Math.abs(label - hash), `the label's text at ${label}, the hash's at ${hash}`).toBeLessThanOrEqual(4)
    clean('the Signature tab, its label')
  })
})

// openspec fix-touch-rest, lot 3's fix round: Preview removes the tools, and
// the switch stays under the finger that pressed it
test.describe('the markdown editor, a finger at 1024', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test('P2 1024: Preview stays where it was pressed', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openComments(page)
    await coarse(page)
    const preview = page.getByRole('button', { name: 'Preview', exact: true }).first()
    await preview.scrollIntoViewIfNeeded()
    const before = (await preview.boundingBox())!.y
    await preview.tap()
    await expect(preview).toHaveAttribute('aria-pressed', 'true')
    await settle(page, 300)
    const after = (await preview.boundingBox())!.y
    expect(Math.abs(after - before), `Preview at ${before}, then at ${after}`).toBeLessThanOrEqual(1)
    clean('the markdown editor, its switch')
  })
})

/** D1's figures of openspec fix-touch-rest, lot 3: one a room */
const LOT3_ROOMS: Record<string, { what: string; read: () => number; px: number }> = {
  'history-many-defects': {
    what: 'the height of a History row with chips',
    read: () => document.querySelector('li.row:has(.row-defects):has(.row-toggle)')!.getBoundingClientRect().height,
    px: 28,
  },
  'defect-twins': {
    what: 'the height of a twin\'s row with Copy fingerprint',
    read: () => document.querySelector('[data-testid="signature-copy-fingerprint"]')!.closest('.kcopy-row')!.getBoundingClientRect().height,
    px: 24,
  },
  'milestones-census': {
    what: 'the height of the census\'s chips',
    read: () => document.querySelector('.census-filter')!.getBoundingClientRect().height,
    px: 19,
  },
  'result-defects': {
    what: 'the distance under a draft\'s first line',
    read: () => {
      const box = (id: string) => document.querySelector(`[data-testid="${id}"]`)!.getBoundingClientRect()
      return box('result-defects-dismiss').top - box('pattern-draft-save').bottom
    },
    px: 8,
  },
  'split-editor': {
    what: 'the distance under the Regex helper',
    read: () => {
      const helper = document.querySelector('[data-testid="pattern-helper"]')!
      return helper.nextElementSibling!.getBoundingClientRect().top - helper.getBoundingClientRect().bottom
    },
    px: 8,
  },
}

test.describe('touch floors, a mouse at 1440', () => {
  test('D1 @pair: no band is drawn and no box differs', async ({ page, clean }) => {
    // lots 2 and 3 add their views; under TOR_TF_PAIRS each one's 1440 shot is kept,
    // so the pair shows the wide tier unmoved (a staged failure is not
    // opened here: its 500 would fail the one fetch guard at the end)
    test.setTimeout(420_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await pinClock(page)
    const bands: string[] = []
    const boxes: string[] = []
    const lot2 = LOT2_VIEWS.filter((v) => !v.staged).map((v) => v.name)
    const lot3 = ['milestones-census', 'case-metadata', 'case-metrics', 'case-comments', 'case-links', 'defect-overview', 'defect-links', 'defect-signature', 'suggestion', 'preferences', 'zen-defects', 'defect-twins', 'defect-pattern-checked', 'suggestion-confirm', 'split-editor']
    for (const view of VIEWS.filter((v) => ['projects', 'testruns', 'testcase', 'labels', 'about', 'history', ...lot2, ...lot3].includes(v.name))) {
      await view.open(page)
      if (lot2.includes(view.name) || lot3.includes(view.name)) {
        // two sides are two bundles: the rail's build stamp reads as one text
        if (PAIRS) await page.evaluate(pinStamp)
        await keep(page, `d1-${view.name}-1440`)
      }
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      // openspec fix-touch-rest, lot 2: the room above the compare head's first
      // line is a finger's alone. The row's 44 px minimum hides it from the
      // head's height, so the back link's place under the head's top is read
      if (view.name === 'compare-history') {
        const head = (await page.locator('.cmv-head').boundingBox())!
        const back = (await page.locator('.cmv-pane-head .tor-pane-header-verb').first().boundingBox())!
        expect.soft(back.y - head.y, 'D1: the compare head\'s back link under the head\'s top').toBe(8)
      }
      // openspec fix-touch-rest, lot 3: the rooms of items 6c to 6f and 6i are
      // a finger's alone. The boxes they size, read at 8c919ec6
      const room = LOT3_ROOMS[view.name]
      if (room) expect.soft(await page.evaluate(room.read), `D1: ${room.what}`).toBe(room.px)
      const found = await page.evaluate(() =>
        [...document.querySelectorAll('.tor-hit,.tor-hit-square,.tor-btn,.tor-verb,.tor-copy,.theme-toggle,.user-chip,.brand,.row-toggle')]
          .filter((el) => {
            const b = getComputedStyle(el, '::before')
            return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
          })
          .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`),
      )
      bands.push(...found.map((f) => `${view.name}: ${f}`))
    }
    await visit(page, RUNS, page.locator('.theme-toggle'))
    for (const [sel, w, h] of [['.theme-toggle', 30, 30], ['.user-chip.anon', 32, 28]] as const) {
      const box = (await page.locator(sel).boundingBox())!
      if (box.width !== w || box.height !== h) boxes.push(`${sel}: ${box.width}x${box.height}`)
    }
    expect.soft(bands, 'a 44 px band under a fine pointer').toEqual([])
    expect.soft(boxes, 'a box that moved under a mouse').toEqual([])
    clean('D1')
  })
})

// ── the History row holds its words (openspec
// fix-small-2026-12-28-late-answers-and-rows, item 4) ────────────────
//
// With three chips and the "+1": nothing of a row stands past its right
// edge, and the row's run label (the current run's "this testrun", the
// prior run's link) is drawn on one line, inside its own box.

for (const size of WIDTHS) {
  test.describe(`the History row at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`H @pair history-row ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openManyDefects(page)
        await coarse(page)
        // THE SHOT COMES FIRST: the base's cell reds
        await keep(page, `history-row-${theme}-${size.width}`)
        for (const [who, run] of [['current', world.run], ['prior', world.prior]] as const) {
          const read = await page.getByTestId(`history-run-${run}`).evaluate((row) => {
            const edge = Math.min(row.getBoundingClientRect().right, row.parentElement!.getBoundingClientRect().right)
            const past = [...row.querySelectorAll('*')]
              .map((el) => ({ el, r: el.getBoundingClientRect() }))
              .filter(({ r }) => r.width > 0 && r.right > edge + 0.5)
              .map(({ el, r }) => `${el.tagName.toLowerCase()}.${el.getAttribute('class')} by ${Math.round(r.right - edge)}`)
            const label = row.querySelector('.row-link')!
            const range = document.createRange()
            range.selectNodeContents(label)
            const lines = new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size
            // a label squeezed under its words would draw over its neighbour
            const spill = Math.max(0, Math.round(label.getBoundingClientRect().right - row.querySelector('.row-main')!.getBoundingClientRect().right))
            return { past, lines, spill, label: Math.round(label.getBoundingClientRect().width) }
          })
          console.log(`history row ${size.width} ${who}: ${JSON.stringify(read)}`)
          expect.soft(read.past, `the ${who} run's row: past its right edge`).toEqual([])
          expect.soft(read.lines, `the ${who} run's row: the lines of its run label`).toBe(1)
          expect.soft(read.spill, `the ${who} run's row: its run label past its own box`).toBe(0)
        }
        // a run name longer than the pane wraps beside its status icon,
        // never on a line under the compare square and the icon
        const beside = await page.getByTestId(`history-run-${world.prior}`).evaluate((row) => {
          row.querySelector('.row-link')!.textContent = 'a nightly run with a long name '.repeat(8)
          return row.querySelector('.row-main')!.getBoundingClientRect().left >= row.querySelector('.row-icon')!.getBoundingClientRect().right
        })
        expect.soft(beside, "the prior run's row: a long run name stands beside its icon").toBe(true)
        clean(`the History row ${size.width}`)
      })
    }
  })
}

// ── fix-touch-floors-rest, lot 2: K4, K5 and D1 ─────────────────────────

/** runs in the page: what the runs tab cuts, what stands wider than its
 *  pane, how its heads stick and whether a row holds one line */
function readRunsLayout(): {
  pane: number
  names: number
  cut: string[]
  over: string[]
  thin: string[]
  heads: string[]
  broken: string[]
  clipped: string[]
  flush: string[]
  edges: number[]
  beside: string[]
  adrift: string[]
} {
  const root = document.querySelector<HTMLElement>('[data-testid="runs-tab"]')!
  const pane = root.getBoundingClientRect()
  const tag = (e: Element): string => `${e.tagName.toLowerCase()}.${[...e.classList].join('.')} "${(e.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 24)}"`
  const names = [...root.querySelectorAll<HTMLElement>('.r-case, .r-case-name, .r-title')]
  const cut = names
    .filter((n) => {
      const r = n.getBoundingClientRect()
      const part = n.closest('.tor-list-row-title')!.getBoundingClientRect()
      return r.width < 1 || n.scrollWidth > n.clientWidth + 1 || r.right > part.right + 0.5 || r.bottom > part.bottom + 0.5
    })
    .map((n) => `${tag(n)} ${Math.round(n.clientWidth)}/${n.scrollWidth}`)
  const over = [...root.querySelectorAll<HTMLElement>('.r-tools-line, .tor-list-row-line, .r-propline, .r-attempt')]
    .filter((e) => e.scrollWidth > e.clientWidth + 1 || e.getBoundingClientRect().right > pane.right + 0.5)
    .map((e) => `${tag(e)} ${e.scrollWidth}/${e.clientWidth}`)
  // "whole" is not one letter a line: a wrapped name keeps a column of
  // words, and a run's id is one word on one line
  const lines = (n: Element): number => {
    const range = document.createRange()
    range.selectNodeContents(n)
    return new Set([...range.getClientRects()].filter((q) => q.width > 1).map((q) => Math.round(q.top))).size
  }
  const thin = [
    ...names.filter((n) => n.getBoundingClientRect().width < 96 && lines(n) > 1),
    ...[...root.querySelectorAll('.r-run, .r-runctx')].filter((n) => lines(n) > 1),
  ].map((n) => `${tag(n)} ${Math.round(n.getBoundingClientRect().width)}px on ${lines(n)} lines`)
  const heads = [...root.querySelectorAll('.r-head')].map((h) => getComputedStyle(h).position)
  // one line: the compare cell, the name and the duration overlap in height
  // (a row with no compare verb has an empty cell, 0 tall)
  const broken = [...root.querySelectorAll('.r-row')]
    .filter((row) => {
      const boxes = ['.r-cmpcell', '.r-case', '.r-dur'].map((s) => row.querySelector(s)!.getBoundingClientRect()).filter((b) => b.height > 0)
      return Math.max(...boxes.map((b) => b.top)) >= Math.min(...boxes.map((b) => b.bottom)) || row.getBoundingClientRect().height > 46
    })
    .map(tag)
  // a chip or a run's id past the end of its part, which hides it
  const clipped = [...root.querySelectorAll<HTMLElement>('.r-match, .r-changed, .r-attached, .r-runctx, .r-row .r-branch, .r-row .r-prop')]
    .filter((e) => e.getBoundingClientRect().right > e.closest('.tor-list-row-title, .tor-list-row-meta')!.getBoundingClientRect().right + 0.5)
    .map(tag)
  // a head's properties keep 3px off its hairline, its branch and its title
  const flush: string[] = []
  const beside: string[] = []
  const adrift: string[] = []
  for (const head of root.querySelectorAll<HTMLElement>('.r-head')) {
    const floor = head.getBoundingClientRect().bottom - 1
    const over = [...head.querySelectorAll<HTMLElement>('.r-run, .r-title, .r-branch')].map((e) => e.getBoundingClientRect().bottom)
    for (const prop of head.querySelectorAll<HTMLElement>('.r-prop')) {
      const b = prop.getBoundingClientRect()
      const gap = Math.min(floor - b.bottom, ...over.map((y) => b.top - y))
      if (gap < 2.5) flush.push(`${tag(prop)} ${Math.round(gap * 10) / 10}px`)
    }
    const id = head.querySelector('.r-run')?.getBoundingClientRect()
    if (!id) continue
    const counts = head.querySelector('.tor-list-row-counts')!.getBoundingClientRect()
    const title = head.querySelector('.tor-list-row-title')!.getBoundingClientRect()
    if (counts.top < title.bottom - 0.5) beside.push(`${tag(head)} count at ${Math.round(counts.top)}, the title ends ${Math.round(title.bottom)}`)
    const drift = counts.top + counts.height / 2 - (id.top + id.height / 2)
    if (Math.abs(drift) > 2) adrift.push(`${tag(head)} ${Math.round(drift)}px`)
  }
  // the rows' match chips end at one x
  const edges = [...new Set([...root.querySelectorAll('.r-main .r-match')].map((e) => Math.round(e.getBoundingClientRect().right)))]
  return { pane: Math.round(pane.width), names: names.length, cut, over, thin, heads, broken, clipped, flush, edges, beside, adrift }
}

/** runs in the page: each attempt's duration against its number, by their
 *  vertical centres */
function readAttemptLines(): { read: number; off: string[] } {
  const mid = (e: Element): number => {
    const r = e.getBoundingClientRect()
    return r.top + r.height / 2
  }
  const all = [...document.querySelectorAll('.r-attempt')]
  return {
    read: all.length,
    off: all
      .map((a) => ({ a, d: mid(a.querySelector('.r-dur')!) - mid(a.querySelector('.r-att-no')!) }))
      .filter((x) => Math.abs(x.d) > 2)
      .map((x) => `${x.a.querySelector('.r-att-no')!.textContent}: ${Math.round(x.d)}px`),
  }
}

/** runs in the page: the text contrast of the lot's words, each ground
 *  composited from the page down (the evidence pair's manifest) */
function readRunsContrast(): string[] {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const ctx = canvas.getContext('2d', { willReadFrequently: true })!
  const paint = (color: string): void => {
    ctx.fillStyle = color
    ctx.fillRect(0, 0, 1, 1)
  }
  const lum = (): number => {
    const [r, g, b] = [...ctx.getImageData(0, 0, 1, 1).data].slice(0, 3).map((v) => {
      const c = v / 255
      return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
    })
    return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
  }
  const out = new Set<string>()
  const words = '.r-case, .r-case-name, .r-title, .r-run, .r-msg, .r-summary, .r-groupby-word, .r-quiet, .r-seg-btn, .r-dur, .r-retrycount, .r-prop, .r-props-more, .r-branch, .r-when, .r-count-of, .r-retry, .r-att-no, .next-link, button.m-link, .split-rid, .split-x'
  for (const el of document.querySelectorAll<HTMLElement>(words)) {
    if (!el.checkVisibility() || el.getBoundingClientRect().width < 1) continue
    const chain: Element[] = []
    for (let a: Element | null = el; a; a = a.parentElement) chain.unshift(a)
    ctx.clearRect(0, 0, 1, 1)
    paint('#fff')
    for (const a of chain) paint(getComputedStyle(a).backgroundColor)
    const ground = lum()
    paint(getComputedStyle(el).color)
    const ink = lum()
    const ratio = (Math.max(ink, ground) + 0.05) / (Math.min(ink, ground) + 0.05)
    out.add(`${[...el.classList].filter((c) => c.startsWith('r-') || /link|split/.test(c)).join('.')} ${ratio.toFixed(2)}`)
  }
  return [...out].sort()
}

/** where the pane is 767 px or less (with a finger and with a mouse alike)
 *  and where it is wider; tall windows, so the pair's shot holds the list */
const RUNS_PANES = [
  { width: 320, height: 1600, touch: true, narrow: true },
  { width: 390, height: 1600, touch: true, narrow: true },
  { width: 820, height: 1600, touch: true, narrow: true },
  { width: 1024, height: 1600, touch: true, narrow: true },
  { width: 820, height: 1600, touch: false, narrow: true },
  { width: 1180, height: 1600, touch: false, narrow: true },
  { width: 1366, height: 1600, touch: false, narrow: true },
  { width: 1440, height: 1600, touch: true, narrow: false },
  { width: 1440, height: 1600, touch: false, narrow: false },
] as const

for (const size of RUNS_PANES) {
  const how = size.touch ? 'touch' : 'mouse'
  test.describe(`the Test runs tab at ${size.width} with ${how}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const by of ['run', 'name'] as const) {
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`K4 @pair runs-by${by} ${theme} ${size.width} ${how}`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          if (by === 'run') await openRuns(page)
          else await openByName(page)
          const table = await keep(page, `k4-by${by}-${theme}-${size.width}-${how}`)
          const read = await page.evaluate(readRunsLayout)
          if (PAIRS) table([], { layout: read, contrast: await page.evaluate(readRunsContrast) })
          clean(`K4 ${size.width} ${how}`)
          if (theme === 'dark') return
          expect(read.names, 'the tab draws its names and titles').toBeGreaterThan(0)
          if (size.narrow) {
            expect(read.pane, 'the pane is narrow here').toBeLessThanOrEqual(767)
            expect.soft(read.cut, `K4 ${size.width}: a test name or a run title is cut`).toEqual([])
            expect.soft(read.over, `K4 ${size.width}: a line wider than its pane`).toEqual([])
            expect.soft(read.clipped, `K4 ${size.width}: a chip or a run's id cut at its part's end`).toEqual([])
            expect.soft(read.flush, `K4 ${size.width}: a property on the hairline, the branch or the title`).toEqual([])
            if (read.pane >= 480) expect.soft(read.edges.length, `K4 ${size.width}: the match chips in two columns, at ${read.edges.join(', ')}`).toBeLessThanOrEqual(1)
            if (read.pane <= 300) {
              // a head's title may be 93 px here, so no `thin`: the count stands
              // under it, and the retry count, moved to its own line, answers whole
              expect.soft(read.beside, `K4 ${size.width}: a count beside its title`).toEqual([])
              const counts = (await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="runs-tab"]', owed: [], pins: [] })).filter((r) => r.name.startsWith('button.r-retrycount'))
              expect(counts.length, 'the retry counts are read').toBeGreaterThan(0)
              expect.soft(counts.filter((r) => short(r) || r.stolen).map(told), `J1 J2 ${size.width}: a retry count`).toEqual([])
            } else {
              if (read.pane <= 360) expect.soft(read.adrift, `K4 ${size.width}: a head's count off its id's line`).toEqual([])
              expect.soft(read.thin, `K4 ${size.width}: a name squeezed to letters, or an id broken`).toEqual([])
            }
            expect.soft(read.heads.filter((p) => p === 'sticky'), `K4 ${size.width}: a sticky head in a narrow pane`).toEqual([])
          } else {
            expect(read.pane, 'the pane is wide here').toBeGreaterThan(767)
            expect.soft(read.broken, `K4 ${size.width}: a row not on one line`).toEqual([])
            expect.soft([...new Set(read.heads)], `K4 ${size.width}: the head sticks`).toEqual(['sticky'])
          }
        })
      }
    }
  })
}

for (const size of RUNS_PANES.filter((s) => (s.width === 390 && s.touch) || (s.width === 820 && s.touch) || s.width === 1366)) {
  const how = size.touch ? 'touch' : 'mouse'
  test.describe(`the runs tab's attempts at ${size.width} with ${how}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`K4 @pair runs-attempts ${theme} ${size.width} ${how}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await openAttempts(page)
        // 390 and 820 are shot by the view's own J1 J2 cell
        const table = size.touch ? null : await keep(page, `k4-attempts-${theme}-${size.width}-${how}`)
        const read = await page.evaluate(readAttemptLines)
        if (table && PAIRS) table([], { attempts: read, contrast: await page.evaluate(readRunsContrast) })
        clean(`K4 attempts ${size.width} ${how}`)
        if (theme === 'dark') return
        expect(read.read, 'the attempts are drawn').toBeGreaterThan(0)
        expect.soft(read.off, `K4 ${size.width}: an attempt's duration off its line`).toEqual([])
      })
    }
  })
}

test.describe('the runs tab on a phone, what one view alone draws', () => {
  test.use({ viewport: { width: 390, height: 1600 }, hasTouch: true, isMobile: true })

  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`K4 @pair runs-bare ${theme} 390 touch`, async ({ page, clean }) => {
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      await openByName(page, true)
      const table = await keep(page, `k4-bare-${theme}-390-touch`)
      const read = await page.getByTestId('runs-tab').locator('.r-row').evaluateAll((rows) =>
        rows.map((row) => {
          const meta = row.querySelector('.tor-list-row-meta')
          return { chips: meta?.querySelectorAll('span').length ?? 0, boxes: meta?.getClientRects().length ?? 0 }
        }),
      )
      if (PAIRS) table([], { meta: read })
      clean('K4 bare 390')
      if (theme === 'dark') return
      expect(read.filter((r) => !r.chips).length, 'one staged row has neither a branch nor a property').toBe(1)
      expect.soft(read.filter((r) => !r.chips && r.boxes), 'an empty last line under a row').toEqual([])
    })
  }

  // the runs' own properties: none of these heads has a "+N", whose band
  // would give the line its air (the `defect-testruns` view's shots hold it)
  test('K4 @pair runs-plain light 390 touch', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await visit(page, `${RUNVIEW_HOME}/defects/${three.runs}?tab=testruns`, page.getByTestId('runs-tab').locator('.r-row'))
    const plain = page.locator('.r-head .r-propline:not(:has(.r-props-more)) .r-prop')
    expect(await plain.count(), 'a head with properties and no "+N"').toBeGreaterThan(0)
    const read = await page.evaluate(readRunsLayout)
    clean('K4 plain 390')
    expect(read.flush, 'a property on the hairline, the branch or the title').toEqual([])
  })

  test('K4 @pair runs-strip light 390 touch', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openSplit(page)
    const tops = await page.getByTestId('split-pin-strip').locator('li').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().top)))
    clean('K4 strip 390')
    expect([...new Set(tops)].length, `six chips, two to a line: their tops ${tops.join(', ')}`).toBe(3)
  })
})

for (const size of WIDTHS) {
  test.describe(`touch floors at ${size.width}, the runs tab's taps`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    test(`K5 ${size.width}: a tap in the band opens its own row, and "+N" the properties`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await openRuns(page)
      await coarse(page)
      const carets = page.locator('[data-testid^="runs-expand-"]:not([data-testid="runs-expand-all"])')
      const opened = () => carets.evaluateAll((els) => els.filter((e) => e.getAttribute('aria-expanded') === 'true').map((e) => e.getAttribute('data-testid')))
      expect(await opened()).toEqual([])
      const caret = carets.nth(1)
      await tapBand(page, caret)
      await expect.poll(opened, { message: 'the caret opens its own row' }).toEqual([await caret.getAttribute('data-testid')])
      await caret.click()
      await expect.poll(opened).toEqual([])
      const count = page.locator('[data-testid^="runs-retry-"]').nth(2)
      const rid = (await count.getAttribute('data-testid'))!.slice('runs-retry-'.length)
      await tapBand(page, count)
      await expect.poll(opened, { message: 'the retry count opens its own row' }).toEqual([`runs-expand-${rid}`])
      const more = page.locator('[data-testid^="runs-props-more-"]').first()
      await tapBand(page, more)
      await expect(page.locator('[data-testid^="runs-propop-"]'), '"+N" opens the properties').toBeVisible()
      clean(`K5 ${size.width}`)
    })
  })
}

/** runs in the page: the boxes of the lot's controls and lines (a text
 *  control's width is the font's, so the height alone), and any band */
function readRunsBoxes(): { boxes: string[]; bands: string[] } {
  const sel = '.r-tools, .r-seg, .r-seg-btn, .r-quiet, .r-head, .r-gtoggle, .r-run, .r-props-more, .r-row, .r-cmpcell, .r-expand, .r-main, .r-retrycount, .r-attempt, .split-rows, .split-rows li, .split-x, .next-link, button.m-link'
  const boxes = new Set<string>()
  const bands = new Set<string>()
  for (const el of document.querySelectorAll<HTMLElement>(sel)) {
    if (!el.checkVisibility()) continue
    const r = el.getBoundingClientRect()
    const cls = [...el.classList].filter((c) => /^(r-|split|next|m-link)/.test(c) && c !== 'r-fill')[0] ?? el.tagName.toLowerCase()
    const fixed = el.matches('.r-cmpcell, .r-expand, .r-gtoggle, .split-x')
    boxes.add(`${cls} ${fixed ? `${Math.round(r.width)}x` : ''}${Math.round(r.height * 2) / 2}`)
    const b = getComputedStyle(el, '::before')
    if (b.content !== 'none' && b.position === 'absolute' && b.height === '44px') bands.add(cls)
  }
  return { boxes: [...boxes].sort(), bands: [...bands].sort() }
}

/** read at b89e212c: a change of one is a box a mouse sees move */
const RUNS_BOXES_AT_1440: Record<string, string[]> = {
  'runs-byrun': ['r-cmpcell 24x0', 'r-cmpcell 24x24', 'r-expand 26x0', 'r-expand 26x21', 'r-gtoggle 26x36', 'r-head 61', 'r-main 36', 'r-props-more 18', 'r-quiet 23.5', 'r-retrycount 18', 'r-row 37', 'r-run 36', 'r-seg 32', 'r-seg-btn 30', 'r-tools 108'],
  'runs-attempts': ['r-attempt 28', 'r-cmpcell 24x0', 'r-cmpcell 24x24', 'r-expand 26x0', 'r-expand 26x21', 'r-gtoggle 26x36', 'r-head 61', 'r-main 36', 'r-props-more 18', 'r-quiet 23.5', 'r-retrycount 18', 'r-row 37', 'r-run 36', 'r-seg 32', 'r-seg-btn 30', 'r-tools 108'],
  'runs-bytest': ['r-cmpcell 24x0', 'r-cmpcell 24x24', 'r-expand 26x0', 'r-expand 26x21', 'r-gtoggle 26x36', 'r-head 37', 'r-main 36', 'r-quiet 23.5', 'r-retrycount 18', 'r-row 37', 'r-seg 32', 'r-seg-btn 30', 'r-tools 108'],
  'split-strip': ['li 25', 'split-rows 58', 'split-x 16x16'],
  'confidence': ['next-link 21'],
  'mute-driven': ['m-link 20.5'],
}

test.describe('the runs tab, a mouse at 1440', () => {
  test('D1 @pair runs 1440: no band is drawn and no box differs', async ({ page, clean }) => {
    test.setTimeout(180_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await pinClock(page)
    const read: Record<string, string[]> = {}
    const bands: string[] = []
    for (const view of RUNS_VIEWS.filter((v) => ['runs-byrun', 'runs-attempts', 'runs-bytest', 'split-strip', 'confidence', 'mute-driven'].includes(v.name))) {
      await page.unrouteAll({ behavior: 'wait' })
      await view.open(page)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const table = await keep(page, `d1-${view.name}-1440`)
      if (PAIRS) table([], { contrast: await page.evaluate(readRunsContrast) })
      const found = await page.evaluate(readRunsBoxes)
      read[view.name] = found.boxes
      bands.push(...found.bands.map((b) => `${view.name}: ${b}`))
    }
    if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1: read }) + '\n')
    expect.soft(bands, 'a 44 px band under a fine pointer').toEqual([])
    expect.soft(read, 'a box that moved under a mouse').toEqual(RUNS_BOXES_AT_1440)
    clean('D1 runs')
  })
})

// ── fix-touch-floors-rest, lot 3: K6 to K9 and D1 ───────────────────────

/** runs in the page: the bar's chips at rest, in their order: a condition's
 *  name, its value, a connector, the +N pill, a named filter, a group, a raw
 *  chip (a chip's width is the font's and its crosses' absence moves it: not read) */
function readChips(): string[] {
  // every chip of the lane, a condition's parts each (they stand in one wrapper)
  return [...document.querySelectorAll<HTMLElement>('[data-testid="tor-filter-bar"] .torf-tokens .tok')]
    .filter((e) => e.checkVisibility() && e.getBoundingClientRect().width > 1)
    .map((e) => {
      const c = e.classList
      if (c.contains('field')) return 'name'
      if (c.contains('value')) return 'value'
      if (c.contains('more')) return (e.textContent ?? '').trim()
      // the next-connector pill (how the next condition attaches) stands while editing alone
      if (c.contains('conn')) return c.contains('next') ? 'next' : (e.textContent ?? '').trim()
      if (c.contains('named')) return 'named'
      if (c.contains('grpcompact')) return 'group'
      if (c.contains('raw')) return 'raw'
      return [...c].join('.')
    })
}

/** what the bar shows at rest for a filter of two conditions, read at the
 *  base (45b6920d) on each list: one and "+1" at 390, two at 820 */
const REST_AT_REST: Record<number, Record<List, string[]>> = {
  390: { testruns: ['name', 'value', '+1'], testcases: ['name', 'value', '+1'], defects: ['name', 'value', '+1'] },
  820: {
    testruns: ['name', 'value', 'and', 'name', 'value'],
    testcases: ['name', 'value', 'and', 'name', 'value'],
    defects: ['name', 'value', 'and', 'name', 'value'],
  },
}

/** the crosses and grips drawn in the bar (the block layout's panel is a
 *  dialog of its own: the bar's rules leave its grips drawn) */
function readBarCrosses(scope: string): string[] {
  return [...document.querySelectorAll<HTMLElement>(`${scope} .tok-xbtn, ${scope} .tok.named .tok-x, ${scope} .tok-grip`)]
    .filter((e) => e.checkVisibility())
    .map((e) => `${e.tagName.toLowerCase()}.${[...e.classList].join('.')}`)
}

for (const size of WIDTHS) {
  test.describe(`the filter chips at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    for (const list of Object.keys(LIST_FILTERS) as List[]) {
      test(`K7 ${size.width}: the bar at rest on ${list} shows what it showed at the base, and its chips answer 44`, async ({ page, clean }) => {
        await openList(list)(page)
        await coarse(page)
        expect(await page.evaluate(readChips), `${list} ${size.width}: the bar at rest`).toEqual(REST_AT_REST[size.width]![list])
        const read = await page.evaluate(readControls, { sel: CONTROLS, scope: `${TF} .torf-tokens`, owed: [], pins: [] })
        expect(read.length, 'the chips are read').toBeGreaterThan(1)
        expect(read.filter((r) => short(r) || r.stolen).map(told), `J1 J2 ${size.width}: the chips at rest on ${list}`).toEqual([])
        clean(`K7 ${list}`)
      })
    }

    test(`K6 ${size.width}: no cross and no grip is drawn in the bar; the card's Remove condition takes the condition out, the list reads again and focus lands on the input`, async ({ page, clean }) => {
      await openList('testruns')(page)
      await coarse(page)
      expect(await page.evaluate(readBarCrosses, TF), 'at rest: a cross or a grip is drawn in the bar').toEqual([])
      await focusFilter(page)
      expect(await page.evaluate(readBarCrosses, TF), 'while editing: a cross or a grip is drawn in the bar').toEqual([])
      // a finger taps the name, 1 px inside its band's edge
      await tapBand(page, page.locator(`${TF} .tok.field`).first())
      await expect(page.getByTestId('filter-value-step')).toBeVisible()
      const remove = page.getByTestId('filter-cond-remove')
      await expect(remove, 'the card draws Remove condition under a finger').toBeVisible()
      // the list reads again with the condition gone
      const reads: string[] = []
      page.on('response', (r) => {
        if (r.request().resourceType() === 'fetch' && /\/testruns\?/.test(r.url())) reads.push(new URL(r.url()).searchParams.get('filter') ?? '')
      })
      await tapBand(page, remove, 'foot')
      await expect(page.getByTestId('filter-value-step')).toHaveCount(0)
      await expect.poll(() => reads.some((f) => f === 'branch==main'), 'the list reads again without the condition').toBe(true)
      await expect(page).toHaveURL(/filter=branch(==|%3D%3D)main(&|$)/)
      await expect(page.getByTestId('filter-input'), 'focus lands on the filter\'s input').toBeFocused()
      expect(await page.evaluate(readChips), 'the bar reads the one condition left, and its next connector').toEqual(['name', 'value', 'next'])
      clean('K6')
    })

    test(`K9 ${size.width}: the empty field reads 32; three conditions stand 134 at most without scrolling, the first line where it stood and the list unmoved`, async ({ page, clean }) => {
      await pinClock(page)
      const bar = page.getByTestId('tor-filter-bar')
      const height = async (): Promise<number> => (await bar.boundingBox())!.height
      /** the top of the first element that follows the field and lies under it */
      const under = (): Promise<number | null> =>
        page.evaluate(() => {
          const root = document.querySelector<HTMLElement>('[data-testid="tor-filter"]')!
          const floor = root.getBoundingClientRect().bottom - 0.5
          const el = [...document.querySelectorAll<HTMLElement>('body *')].find((e) => {
            if (root.contains(e) || !(root.compareDocumentPosition(e) & Node.DOCUMENT_POSITION_FOLLOWING)) return false
            const r = e.getBoundingClientRect()
            return r.height > 0 && r.width > 0 && r.top >= floor
          })
          return el ? Math.round(el.getBoundingClientRect().top * 10) / 10 : null
        })
      await visit(page, RUNS, page.getByTestId('tor-filter-bar'))
      await coarse(page)
      const emptyRest = await height()
      await focusFilter(page)
      const emptyFocused = await height()
      expect({ rest: emptyRest, focused: emptyFocused }, 'the empty field, at rest and focused').toEqual({ rest: 32, focused: 32 })
      // the empty field clips nothing, so its input row must lie inside the
      // border by itself (it painted the top edge out). Soft: the shots follow
      const rowInset = await bar.evaluate((el) => el.querySelector('.inputrow')!.getBoundingClientRect().top - el.getBoundingClientRect().top)
      expect.soft(rowInset, 'the input row leaves the top border drawn').toBeGreaterThanOrEqual(1)
      await openList('testruns', 'verdict==failed;branch==main,title==nightly')(page)
      expect(await page.evaluate(readChips), 'three conditions in the address: the bar at rest shows what fits, the rest as +N').toEqual(
        size.width === 390 ? ['name', 'value', '+2'] : ['name', 'value', 'and', 'name', 'value', '+1'],
      )
      const rest = await height()
      const firstRest = (await page.locator(`${TF} .tok.field`).first().boundingBox())!
      const listRest = await under()
      const restShot = await keep(page, `k9-three-rest-light-${size.width}`)
      await focusFilter(page)
      const table = await keep(page, `k9-three-focused-light-${size.width}`)
      const read = await bar.evaluate((el) => ({
        h: el.getBoundingClientRect().height,
        scrolls: el.scrollHeight > el.clientHeight + 1,
        lines: new Set([...el.querySelectorAll('.tok.field')].map((e) => Math.round(e.getBoundingClientRect().top))).size,
        tops: [...new Set([...el.querySelectorAll('.tok.field')].map((e) => Math.round(e.getBoundingClientRect().top * 10) / 10))],
      }))
      const listEdit = await under()
      restShot([])
      table([])
      // a field with conditions: 46 at one line, 44 more a line (the chips 20
      // apart; the + and the input take a line of their own where they do not
      // fit beside the last condition), 134 at three
      expect({ rest, focused: Math.round(read.h * 10) / 10 >= 46 && read.h <= 134, lines: (read.h - 46) / 44 }, 'the field with three conditions: 46, a line of 44 more, 134 at three').toEqual({
        rest: 32,
        focused: true,
        lines: Math.round((read.h - 46) / 44),
      })
      expect(read.lines, 'the conditions take a line of their own at least').toBeGreaterThanOrEqual(1)
      expect(read.scrolls, 'the field does not scroll').toBe(false)
      expect(read.tops.map((t) => Math.round((t - read.tops[0]!) / 44)), 'each line stands 44 under the one before: 20 between the chips').toEqual(read.tops.map((_, i) => i))
      expect(Math.abs(read.tops[0]! - firstRest.y), 'the first line stands where it stood').toBeLessThanOrEqual(1)
      expect(listEdit, 'the list under the bar has not moved').toBe(listRest)
      const hits = await page.evaluate(readControls, { sel: CONTROLS, scope: `${TF} .torf-tokens`, owed: [], pins: [] })
      expect(hits.filter((r) => short(r) || r.stolen).map(told), 'each condition answers 44').toEqual([])
      clean('K9')
    })

    // the board's Filter sheet gives a phone's field less room than a list's:
    // the grip takes 44 of it, and one condition must still read as one
    if (size.width === 390) {
      test(`K9 ${size.width}: the board's Filter sheet holds a condition's name and value on one line`, async ({ page, clean }) => {
        await openFiltered(page)
        await coarse(page)
        await act(page, page.getByTestId('filter-adhoc-trigger'), page.getByTestId('filter-apply'))
        const middle = async (part: string): Promise<number> => {
          const box = (await page.locator(`.adhoc-pop .tok.${part}`).boundingBox())!
          return box.y + box.height / 2
        }
        expect(Math.abs((await middle('value')) - (await middle('field'))), 'the value stands on its name\'s line').toBeLessThanOrEqual(1)
        clean('K9 sheet')
      })

      test(`K9 ${size.width}: a field with a group stands taller, its input row over none of the group's conditions`, async ({ page, clean }) => {
        await openEditing('verdict==failed;(branch==main,branch==dev)')(page)
        await coarse(page)
        const read = await page.getByTestId('tor-filter-bar').evaluate((el) => {
          const row = el.querySelector('.inputrow')!.getBoundingClientRect()
          const parts = [...el.querySelectorAll<HTMLElement>('.tok.grp .tok.field, .tok.grp .tok.value')]
          const covered = parts.filter((p) => {
            const r = p.getBoundingClientRect()
            return r.bottom > row.top + 0.5 && r.top < row.bottom
          })
          return { parts: parts.length, covered: covered.length, within: el.getBoundingClientRect().height <= 298 }
        })
        expect(read, 'the two conditions of the group, their names and values, stand clear of the input row').toEqual({ parts: 4, covered: 0, within: true })
        clean('K9 group')
      })
    }

    // 44 wide is K1's to read; here the glyph, which a wider box must not move:
    // the compare bar draws its `/` hint just left of it
    test(`K1 ${size.width}: the text search's clear keeps its glyph off the / hint`, async ({ page, clean }) => {
      await RUNS_VIEWS.find((v) => v.name === 'runs-nomatch')!.open(page)
      await coarse(page)
      const glyph = (await page.getByTestId('compare-filter-clear').locator('svg').boundingBox())!
      const hint = (await page.getByTestId('runs-tab').locator('.cfb-slash').boundingBox())!
      expect(glyph.x + glyph.width / 2, 'the glyph\'s centre stands right of the hint\'s box').toBeGreaterThan(hint.x + hint.width)
      clean('K1 clear')
    })
  })
}

test.describe('the filter dialog at 390, a finger', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })

  test('K8 390: a finger drags the first condition behind the second, and the order in the address changes', async ({ page, clean }) => {
    test.setTimeout(60_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openList('testruns')(page)
    await openPanel(page, page.getByTestId('filter-expand'), page.getByTestId('filter-dialog'))
    await coarse(page)
    const bar = page.getByTestId('filter-dialog').locator('[data-testid="tor-filter-bar"]')
    const order = (): Promise<string[]> => bar.locator('.tok-grip').evaluateAll((els) => els.map((e) => e.getAttribute('data-rsql') ?? ''))
    expect(await order(), 'the dialog shows the filter in its order').toEqual(['verdict==failed', 'branch==main'])
    const grip = bar.locator('.tok-grip').first()
    const [read] = await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="filter-dialog"] .tok-grip', owed: [], pins: [] })
    expect({ w: read!.hitW >= 44, h: read!.hitH >= 44, ink: await grip.evaluate((e) => getComputedStyle(e).opacity) }, told(read!)).toEqual({ w: true, h: true, ink: '1' })
    // the pointer events the page hears from the finger
    await page.evaluate(() => {
      const w = window as unknown as { __finger: string[] }
      w.__finger = []
      for (const t of ['pointerdown', 'pointermove', 'pointercancel', 'pointerup']) window.addEventListener(t, (e) => w.__finger.push(`${t}:${(e as PointerEvent).pointerType}`), true)
    })
    const finger = (): Promise<string[]> => page.evaluate(() => (window as unknown as { __finger: string[] }).__finger)
    const cdp = await page.context().newCDPSession(page)
    const touch = async (type: 'touchStart' | 'touchMove' | 'touchEnd', x: number, y: number): Promise<void> => {
      await cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y }] })
    }
    const g = (await grip.boundingBox())!
    const from = { x: g.x + g.width / 2, y: g.y + g.height / 2 }
    await touch('touchStart', from.x, from.y)
    await settle(page, 200)
    const zone = bar.locator('[data-drop="0:1|after"]')
    await expect(zone, 'the drag draws its drop zones').toHaveCount(1)
    const z = (await zone.boundingBox())!
    const to = { x: z.x + z.width / 2, y: z.y + z.height / 2 }
    for (let n = 1; n <= 12; n++) await touch('touchMove', from.x + ((to.x - from.x) * n) / 12, from.y + ((to.y - from.y) * n) / 12)
    await expect(zone, 'the drop zone lights under the finger').toHaveClass(/\bon\b/)
    await touch('touchEnd', 0, 0)
    const heard = await finger()
    expect(heard.filter((e) => e === 'pointermove:touch').length, 'the moves reach the page').toBeGreaterThanOrEqual(12)
    expect(heard, 'the browser does not cancel the gesture').not.toContain('pointercancel:touch')
    await expect.poll(order, 'the order in the dialog changes').toEqual(['branch==main', 'verdict==failed'])
    await page.getByTestId('filter-dialog-apply').click()
    await expect(page).toHaveURL(/filter=branch(==|%3D%3D)main(;|%3B)verdict(==|%3D%3D)failed(&|$)/)
    clean('K8')
  })
})

test.describe('the filter chips at 1440, a mouse', () => {
  test.use({ viewport: { width: 1440, height: 900 } })

  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`K6 @pair 1440${theme === 'dark' ? ' dark' : ''}: the crosses are drawn and the card shows no Remove condition`, async ({ page, clean }) => {
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      await openList('testruns')(page)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const rest = await keep(page, `k6-mouse-bar-${theme}-1440`)
      expect(await page.locator(`${TF} .tok.value .tok-xbtn`).count(), 'a cross in each value chip').toBe(2)
      rest(await page.evaluate(readControls, { sel: CONTROLS, scope: TF, owed: [], pins: [] }))
      await page.locator(`${TF} .tok.field`).first().click()
      await expect(page.getByTestId('filter-value-step')).toBeVisible()
      const card = await keep(page, `k6-mouse-card-${theme}-1440`)
      card(await page.evaluate(readControls, { sel: CONTROLS, scope: chipLayer, owed: [], pins: [] }))
      await expect(page.getByTestId('filter-cond-remove'), 'with a mouse the card shows no such verb').toBeHidden()
      await expect(page.getByRole('button', { name: /Back to the field list/ }), 'the card keeps its verbs').toBeVisible()
      clean('K6 mouse')
    })
  }
})

/** runs in the page: the boxes of the lot's controls and lines (a text
 *  control's width is the font's, so the height alone; an icon-only control's
 *  width too), and any band drawn */
function readChipBoxes(): { boxes: string[]; bands: string[] } {
  const sel = '.torf, .torf-bar, .torf-tokens, .torf-tokens > *, .tok-term > *, .tok > *, .inputrow, .torf-input, .torf-actions, .torf-action, .torf-clear, .torf-lane, .torf-lane > *, .vstep, .vstep > *, .vstep-list > li > *, .tfp-commit, .tfp-commit-btn, .tgp-star, .tgp-star > *, .tor-pop, .pop-row, .pop-segbtn, .pop-check, .pop-primary, .named-btn, .tor-dlg-foot'
  const boxes = new Set<string>()
  const bands = new Set<string>()
  for (const el of document.querySelectorAll<HTMLElement>(sel)) {
    if (!el.checkVisibility() || el.getBoundingClientRect().width < 2) continue
    const r = el.getBoundingClientRect()
    const state = /^(tor-hit|tor-ring-inset|tor-ring-framed|active|on|editing|focused|block|haserror|sel|unknown|dragging|inline|cond|save|named|primary|danger|add|more|conn|next|and|or|emptyword|selected|has-foot|picked)$/
    const name = `${el.tagName.toLowerCase()}.${[...el.classList].filter((c) => !state.test(c)).join('.')}`
    const icon = el.matches('.tok-grip, .tok-xbtn, .tok.named .tok-x, .torf-clear, .tok.add, .torf-action')
    boxes.add(`${name} ${icon ? `${Math.round(r.width)}x` : ''}${Math.round(r.height * 2) / 2}`)
    const b = getComputedStyle(el, '::before')
    if (b.content !== 'none' && b.position === 'absolute' && b.height === '44px') bands.add(name)
  }
  return { boxes: [...boxes].sort(), bands: [...bands].sort() }
}

/** read at 45b6920d with a mouse at 1440 (TOR_TF_DUMP writes them; the chip
 *  of a value, the grip, the crosses and the actions carry their width: they
 *  are what the lot stands 44 wide under a finger): a change of one is a box a
 *  mouse sees move */
const CHIP_BOXES_AT_1440: Record<string, string[]> = {
  'chips-testruns': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24", "div.inputrow 24",
    "div.torf 32", "div.torf-bar 32", "div.torf-tokens 24", "input.torf-input 24", "span.tok-op 18", "span.tok-text.fieldkey 19.5",
    "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-testcases': [
    "button.tok 24", "button.tok-editbtn 18", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24", "div.inputrow 24",
    "div.torf-bar 32", "div.torf-tokens 24", "div.torf.torfilter 32", "input.torf-input 24", "span.tok-op 16.5", "span.tok-text.fieldkey 18",
    "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-defects': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24", "div.inputrow 24",
    "div.torf-bar 32", "div.torf-tokens 24", "div.torf.rl-filter 32", "input.torf-input 24", "span.tok-op 18", "span.tok-text.fieldkey 19.5",
    "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-empty': [
    "div.inputrow 28", "div.torf 32", "div.torf-bar 32", "input.torf-input 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-edit': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 20x20", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24",
    "div.inputrow 28", "div.torf 32", "div.torf-bar 60", "input.torf-input 24", "span.tok-op 18", "span.tok-text.fieldkey 19.5",
    "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-group': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 14x20", "button.tok-grip 20x20", "button.tok-xbtn 14x20", "button.tok-xbtn 20x20",
    "button.tok-xbtn.grp-act 14x20", "button.tok.field 24", "button.torf-action 24x24", "div.inputrow 28", "div.torf 32", "div.torf-bar 88",
    "input.torf-input 24", "span.grp-bracket.tor-mono 21", "span.tok-op 18", "span.tok-text.fieldkey 19.5", "span.tok.grp 104", "span.tok.value 24",
    "span.torf-actions 24", "span.torf-lane 98", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-in': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 20x20", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24",
    "div.inputrow 28", "div.torf 32", "div.torf-bar 60", "input.torf-input 24", "span.tok-op 18", "span.tok-text.fieldkey 19.5",
    "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-card': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 20x20", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24",
    "div.inputrow 28", "div.tor-pop 231.5", "div.torf 32", "div.torf-bar 32", "div.vstep 205.5", "div.vstep-head 25",
    "div.vstep-op 28", "input.torf-input 24", "input.vstep-search 28", "label.vstep-check 31", "label.vstep-novalue 30", "p.vstep-note 19.5",
    "span.tok-op 18", "span.tok-text.fieldkey 19.5", "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14", "ul.vstep-list 31",
  ],
  'chips-picker': [
    "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 20x20", "button.tok-xbtn 20x20", "button.tok.field 24", "button.torf-action 24x24",
    "div.inputrow 28", "div.tor-pop 486", "div.torf 32", "div.torf-bar 32", "input.torf-input 24", "span.tok-op 18",
    "span.tok-text.fieldkey 19.5", "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-picker-step': [
    "button.tfp-commit-btn 28", "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 20x20", "button.tok-xbtn 20x20", "button.tok.field 24",
    "button.torf-action 24x24", "div.inputrow 28", "div.tfp-commit 37", "div.tor-pop 404.5", "div.torf 32", "div.torf-bar 32",
    "div.vstep 333.5", "div.vstep-head 25", "div.vstep-op 28", "input.torf-input 24", "input.vstep-search 28", "label.vstep-check 31",
    "label.vstep-novalue 30", "p.vstep-note 19.5", "span.tok-op 18", "span.tok-text.fieldkey 19.5", "span.tok.value 24", "span.torf-actions 24",
    "svg.lucide.lucide-plus-icon.lucide-plus 14", "ul.vstep-list 159",
  ],
  'chips-save': [
    "button.pop-primary 28", "button.pop-segbtn 24", "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 20x20", "button.tok-xbtn 20x20",
    "button.tok.field 24", "button.torf-action 24x24", "div.inputrow 28", "div.pop-row 24", "div.pop-row 28", "div.tor-pop 242",
    "div.torf 32", "div.torf-bar 32", "input.torf-input 24", "label.pop-check 21", "span.tok-op 18", "span.tok-text.fieldkey 19.5",
    "span.tok.value 24", "span.torf-actions 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-dialog': [
    "button.named-btn 24", "button.tok 24", "button.tok-editbtn 19.5", "button.tok-grip 14x20", "button.tok-grip 20x20", "button.tok-xbtn 14x20",
    "button.tok-xbtn 20x20", "button.tok-xbtn.grp-act 14x20", "button.tok.field 24", "button.torf-action 24x24", "div.inputrow 24", "div.inputrow 28",
    "div.torf 112", "div.torf 32", "div.torf-bar 112", "div.torf-bar 88", "footer.tor-dlg-foot 41", "input.torf-input 24",
    "span.grp-bracket.tor-mono 21", "span.tok-op 18", "span.tok-text.fieldkey 19.5", "span.tok.grp 104", "span.tok.value 24", "span.torf-actions 24",
    "span.torf-lane 98", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-groupby': [
    "button.tgp-starbtn 26", "div.inputrow 24", "div.tgp-star 33", "div.tor-pop 376", "div.torf 32", "div.torf-bar 32",
    "input.torf-input 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-groupby-star': [
    "button.tgp-starsave 26", "div.inputrow 24", "div.tgp-star 33", "div.tor-pop 376", "div.torf 32", "div.torf-bar 32",
    "input.tgp-starname 26", "input.torf-input 24", "svg.lucide.lucide-plus-icon.lucide-plus 14",
  ],
  'chips-named': [
    "button.tok 24", "button.torf-action 24x24", "div.inputrow 24", "div.torf 32", "div.torf-bar 32", "div.torf-tokens 24",
    "input.torf-input 24", "span.named-name 19.5", "span.tok-x 20x20", "span.torf-actions 24", "svg.lucide.lucide-bookmark-icon.lucide-bookmark 12", "svg.lucide.lucide-plus-icon.lucide-plus 14",
    "svg.lucide.lucide-user-icon.lucide-user 12",
  ],
}

test.describe('the filter chips, a mouse at 1440', () => {
  test('D1 @pair chips 1440: no band is drawn and no box differs', async ({ page, clean }) => {
    test.setTimeout(240_000)
    // no fixed clock: two of the views open by the `+` (the helper's `clock`)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    const read: Record<string, string[]> = {}
    const bands: string[] = []
    // the raw chip's refusal is staged (no list reads it): not opened here
    for (const view of REST3_VIEWS.filter((v) => v.name !== 'chips-raw')) {
      await page.unrouteAll({ behavior: 'wait' })
      await view.open(page)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const table = await keep(page, `d1-${view.name}-1440`)
      if (PAIRS) table([], await page.evaluate(readInk, CONTROLS))
      const found = await page.evaluate(readChipBoxes)
      read[view.name] = found.boxes
      bands.push(...found.bands.map((b) => `${view.name}: ${b}`))
      await page.keyboard.press('Escape')
      await settle(page, 200)
    }
    if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1chips: read }) + '\n')
    expect.soft(bands, 'a 44 px band under a fine pointer').toEqual([])
    expect.soft(read, 'a box that moved under a mouse').toEqual(CHIP_BOXES_AT_1440)
    clean('D1 chips')
  })
})

test.describe('touch floors, the filter chips on a narrow page', () => {
  for (const width of [320, 390]) {
    test(`J6 ${width}: the chips' pages do not scroll sideways`, async ({ browser }) => {
      test.setTimeout(240_000)
      const context = await browser.newContext({ viewport: { width, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })
      const page = await context.newPage()
      const wide: string[] = []
      for (const view of REST3_VIEWS) {
        await view.open(page)
        const over = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
        if (over > 0) wide.push(`${view.name}: ${over}px`)
        await page.keyboard.press('Escape')
      }
      expect(wide).toEqual([])
      await context.close()
    })
  }
})


// ── fix-touch-floors-rest, lot 4: the board's editor ────────────────────
// a board cannot be edited at 640 and below, so the editor is read at 820
// and at 1024, where its panel stands beside the grid. Under a finger a
// tile's bar draws ONE verb (R4), the builder's bar and the two panels
// wear the band, and the panels' selects stand their rows 44 (Naive's
// option rows carry no role: the sweep reads them by class, in a cell)

const EDIT_SIZES = [
  { width: 820, height: 1180 },
  { width: 1024, height: 768 },
] as const

const openEdit = async (page: Page, id = world.board): Promise<void> => {
  await visit(page, `${BOARDS()}/${id}/edit`, page.getByTestId('builder-grid').getByRole('group').first())
  // the previews arrive after the grid
  await settle(page, 600)
}
/** a tile selected by its keyboard road: the config panel, in either form */
const openConfig = async (page: Page): Promise<void> => {
  await openEdit(page, dash.filtered)
  await page.getByTestId('grid-item-w1').press('Enter')
  await expect(page.getByTestId('widget-config')).toBeVisible()
  await settle(page, 600)
}
const SELECT_MENU = '.n-base-select-menu'
const selectRows = (page: Page): Locator => page.locator(`${SELECT_MENU} .n-base-select-option`)

const EDIT_VIEWS: View[] = [
  { name: 'dash-edit', open: (p) => openEdit(p) },
  // quick-filter rows with their crosses, a pinned condition, the variables
  { name: 'dash-edit-filtered', open: (p) => openEdit(p, dash.filtered) },
  { name: 'dash-edit-config', open: openConfig },
  {
    name: 'dash-edit-palette',
    scope: layer,
    open: async (p) => {
      await openEdit(p)
      await act(p, p.getByTestId('add-widget'), p.getByTestId('widget-palette'))
    },
  },
  {
    name: 'dash-edit-menu',
    scope: MENU,
    menu: true,
    trigger: { sel: () => '[data-testid="builder-actions-w1"]', h: 44 },
    open: async (p) => {
      await openEdit(p)
      await act(p, p.getByTestId('builder-actions-w1'), menuRows(p))
    },
  },
  {
    // the config panel's Source select, its menu open (its rows are read by
    // class in the cell "the panels' select rows stand 44")
    name: 'dash-edit-select',
    scope: SELECT_MENU,
    menu: true,
    open: async (p) => {
      await openConfig(p)
      await act(p, p.getByTestId('config-source'), selectRows(p))
    },
  },
  {
    name: 'dash-edit-delete',
    open: async (p) => {
      await openEdit(p)
      await act(p, p.getByTestId('settings-delete'), p.getByTestId('settings-delete-go'))
    },
  },
]

for (const size of EDIT_SIZES) {
  test.describe(`touch floors at ${size.width}, the editor`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const view of EDIT_VIEWS) {
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`J1 J2 @pair ${view.name} ${theme} ${size.width}`, async ({ page, clean }) => {
          await sweepCell(page, clean, view, theme, size, PINS)
        })
      }
    }
  })
}

/** a finger drags from a point by (dx, dy) in twelve moves */
async function fingerDrag(page: Page, from: { x: number; y: number }, dx: number, dy: number): Promise<void> {
  const cdp = await page.context().newCDPSession(page)
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [from] })
  for (let i = 1; i <= 12; i++) {
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [{ x: from.x + (dx * i) / 12, y: from.y + (dy * i) / 12 }] })
  }
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] })
  await cdp.detach()
}

const VERBS = ['Configure', 'Duplicate', 'Remove']

/** runs in the page: per tile, the bar's height and what its verbs draw */
function readBars(): { id: string; title: string; bar: number; drawn: string[]; box: string; right: number }[] {
  return [...document.querySelectorAll<HTMLElement>('[data-testid^="grid-item-"]')].map((tile) => {
    const bar = tile.querySelector<HTMLElement>('.edit-bar')!
    const drawn = [...bar.querySelectorAll<HTMLElement>('button')].filter((b) => b.checkVisibility())
    const r = drawn[0]?.getBoundingClientRect()
    return {
      id: tile.dataset.testid!.replace('grid-item-', ''),
      title: bar.querySelector('.edit-title')?.textContent?.trim() ?? '',
      bar: Math.round(bar.getBoundingClientRect().height),
      drawn: drawn.map((b) => b.getAttribute('aria-label') ?? ''),
      box: r ? `${Math.round(r.width)}x${Math.round(r.height)}` : '',
      right: r ? Math.round(bar.getBoundingClientRect().right - r.right) : -1,
    }
  })
}

/** runs in the page: the builder's bar, its lines and the room between them */
function readBarLines(): { lines: number; gaps: number[]; bar: number } {
  const bar = document.querySelector<HTMLElement>('[data-testid="builder-editbar"]')!
  const boxes = [...bar.querySelectorAll<HTMLElement>('button')].map((b) => b.getBoundingClientRect())
  const tops = [...new Set(boxes.map((b) => Math.round(b.top)))].sort((a, b) => a - b)
  const gaps = tops.slice(1).map((top, i) => top - Math.round(boxes.find((b) => Math.round(b.top) === tops[i])!.bottom))
  return { lines: tops.length, gaps, bar: Math.round(bar.getBoundingClientRect().height) }
}

/** runs in the page: the quick filters' key and label, where they stand */
function readQuickRow(): { key: DOMRect; label: DOMRect; multi: DOMRect; cross: DOMRect } | null {
  const key = document.querySelector<HTMLInputElement>('[data-testid="settings-var-key-0"]')
  const row = key?.closest<HTMLElement>('.var-row')
  if (!key || !row) return null
  const box = (sel: string): DOMRect => row.querySelector(sel)!.getBoundingClientRect()
  const pick = (r: DOMRect) => ({ top: r.top, bottom: r.bottom, left: r.left, right: r.right, width: r.width, height: r.height } as DOMRect)
  return { key: pick(box('[data-testid="settings-var-key-0"]')), label: pick(box('[data-testid="settings-var-label-0"]')), multi: pick(box('.multi')), cross: pick(box('.rm')) }
}

for (const size of EDIT_SIZES) {
  test.describe(`the editor's tiles at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K10 ${size.width}: each tile's bar shows one verb with its title in the name`, async ({ page, clean }) => {
      await openEdit(page)
      await coarse(page)
      const bars = await page.evaluate(readBars)
      expect(bars.length, 'the tiles').toBeGreaterThan(3)
      expect(bars.map((b) => ({ id: b.id, bar: b.bar, drawn: b.drawn, box: b.box, right: b.right }))).toEqual(
        bars.map((b) => ({ id: b.id, bar: 44, drawn: [`Actions for ${b.title}`], box: '44x44', right: 6 })),
      )
      // the three are in the markup and not in the accessibility tree
      for (const verb of VERBS) {
        await expect(page.getByTestId('grid-item-w1').getByRole('button', { name: new RegExp(`^${verb} `) })).toHaveCount(0)
        await expect(page.getByTestId('grid-item-w1').locator(`button[title="${verb}"]`)).toHaveCount(1)
      }
      clean('one verb')
    })

    test(`K10 ${size.width}: the menu's three rows do what the three verbs do`, async ({ page, clean }) => {
      await openEdit(page)
      await coarse(page)
      const tiles = page.locator('[data-testid^="grid-item-"]')
      const count = await tiles.count()
      const title = (await page.getByTestId('grid-item-w2').locator('.edit-title').textContent())!.trim()
      const row = (id: string): Locator => page.locator('.n-dropdown-option-body').and(page.getByTestId(id))
      const open = async (): Promise<void> => {
        await page.getByTestId('builder-actions-w2').tap()
        await expect(menuRows(page)).toHaveText(VERBS)
      }
      await open()
      // the verb's tap opens its menu and selects no tile
      await expect(page.getByTestId('widget-config')).toHaveCount(0)
      await row('builder-config-w2').tap()
      await expect(page.getByTestId('config-title')).toBeVisible()
      await expect(page.getByTestId('grid-item-w2')).toHaveAttribute('aria-current', 'true')
      await open()
      await row('builder-duplicate-w2').tap()
      await expect(tiles).toHaveCount(count + 1)
      await expect(page.locator('.edit-title').filter({ hasText: `${title} copy` })).toHaveCount(1)
      await open()
      await row('builder-rm-w2').tap()
      await expect(tiles).toHaveCount(count)
      await expect(page.getByTestId('grid-item-w2')).toHaveCount(0)
      await expect(page.getByText(`Removed ${title}.`)).toBeVisible()
      clean('the menu')
    })

    test(`K10 ${size.width}: a drag that starts on the bar beside the verb moves the tile`, async ({ page, clean }) => {
      await openEdit(page)
      await coarse(page)
      // the lowest tile has free rows under it
      const id = await page.evaluate(() =>
        [...document.querySelectorAll<HTMLElement>('[data-testid^="grid-item-"]')]
          .sort((a, b) => b.getBoundingClientRect().bottom - a.getBoundingClientRect().bottom)[0]!.dataset.testid!,
      )
      const tile = page.getByTestId(id)
      const before = await tile.getAttribute('aria-label')
      await tile.locator('.edit-bar').evaluate((el) => el.scrollIntoView({ block: 'center' }))
      const bar = (await tile.locator('.edit-bar').boundingBox())!
      await fingerDrag(page, { x: bar.x + 16, y: bar.y + bar.height / 2 }, 0, 156)
      await expect(tile).not.toHaveAttribute('aria-label', before!)
      await expect(page.getByTestId('builder-dirty')).toBeVisible()
      clean('dragged')
    })
  })
}

// with a mouse the three verbs stand as before, and the one is not drawn
for (const size of [{ width: 820, height: 1180 }, { width: 1440, height: 900 }]) {
  test.describe(`the editor's tiles at ${size.width}, a mouse`, () => {
    test.use({ viewport: size })

    test(`K10 ${size.width}: three verbs with a mouse, and not the one`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await openEdit(page)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const bars = await page.evaluate(readBars)
      expect(bars.map((b) => ({ id: b.id, bar: b.bar, verbs: b.drawn.map((n) => n.split(' ')[0]), box: b.box }))).toEqual(
        bars.map((b) => ({ id: b.id, bar: 32, verbs: VERBS, box: '24x24' })),
      )
      // the one verb is in the markup and not in the accessibility tree
      await expect(page.getByTestId('builder-actions-w1')).toBeHidden()
      await expect(page.getByTestId('grid-item-w1').getByRole('button', { name: /^Actions for/ })).toHaveCount(0)
      clean('a mouse')
    })
  })
}

for (const size of EDIT_SIZES) {
  test.describe(`the editor at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`K1 ${size.width}: the builder's bar keeps its verbs' paint and stands its lines 14 apart`, async ({ page, clean }) => {
      await openEdit(page)
      await coarse(page)
      const read = await page.evaluate(readBarLines)
      expect(read.lines, 'the bar wraps at this width').toBeGreaterThanOrEqual(2)
      expect(read.gaps.every((g) => g >= 14), `the lines stand ${read.gaps.join(', ')} apart`).toBe(true)
      for (const id of ['builder-preview', 'builder-settings', 'builder-save', 'add-widget']) {
        expect(Math.round((await page.getByTestId(id).boundingBox())!.height), `${id} keeps its paint`).toBe(30)
      }
      clean('the bar')
    })

    test(`K1 ${size.width}: the panels' select rows stand 44, and a tap at a row's top edge chooses it`, async ({ page, clean }) => {
      test.setTimeout(120_000)
      await openEdit(page)
      await coarse(page)
      // the settings panel's time range
      await act(page, page.getByTestId('settings-time'), selectRows(page))
      const settings = await page.evaluate(readControls, { sel: '.n-base-select-option', scope: '.tor-dashset-menu', owed: [], pins: [] })
      expect(settings.length, 'every row of the menu is read').toBe(await selectRows(page).count())
      expect(settings.map((r) => r.hitH >= 44), settings.map(told).join(' | ')).toEqual(settings.map(() => true))
      const row = selectRows(page).filter({ hasText: 'Last 24 hours' })
      const box = (await row.boundingBox())!
      await page.touchscreen.tap(box.x + box.width / 2, box.y + 1)
      await expect(page.getByTestId('settings-time')).toContainText('Last 24 hours')
      // the menu closes on its choice (its rows stay in the DOM, hidden)
      await expect(page.locator(SELECT_MENU).first()).toBeHidden()
      // the config panel's Source: its rows stand 44 too (two of its three
      // options are disabled for a KPI tile, so the choosing tap is the
      // settings panel's above)
      await page.getByTestId('grid-item-w1').press('Enter')
      await expect(page.getByTestId('widget-config')).toBeVisible()
      await settle(page, 400)
      await act(page, page.getByTestId('config-source'), selectRows(page))
      const config = await page.evaluate(readControls, { sel: '.n-base-select-option', scope: '.tor-dashcfg-menu', owed: [], pins: [] })
      expect(config.length, 'every row of the menu is read').toBe(3)
      expect(config.map((r) => r.hitH >= 44), config.map(told).join(' | ')).toEqual([true, true, true])
      clean('the selects')
    })

    test(`K1 ${size.width}: a tap in the band of Dashboard settings, Add widget and Delete does what a tap at the centre does`, async ({ page, clean }) => {
      await openConfig(page)
      await tapBand(page, page.getByTestId('builder-settings'), 'foot')
      await expect(page.getByTestId('widget-config')).toHaveCount(0)
      await expect(page.getByTestId('dashboard-settings')).toBeVisible()
      await tapBand(page, page.getByTestId('add-widget'))
      await expect(page.getByTestId('widget-palette')).toBeVisible()
      await page.keyboard.press('Escape')
      await expect(page.getByTestId('widget-palette')).toBeHidden()
      await tapBand(page, page.getByTestId('settings-delete'))
      await expect(page.getByTestId('settings-delete-confirm')).toBeVisible()
      clean('the bands')
    })

    test(`K1 ${size.width}: a tap in the band of Add quick filter and of a quick filter's cross`, async ({ page, clean }) => {
      await openEdit(page, dash.filtered)
      await coarse(page)
      await tapBand(page, page.getByTestId('settings-var-rm-0'))
      await expect(page.getByTestId('settings-var-rm-1')).toHaveCount(0)
      await expect(page.getByTestId('settings-var-rm-0')).toBeVisible()
      await tapBand(page, page.getByTestId('settings-var-add'))
      await expect(page.getByTestId('settings-var-key-1')).toBeVisible()
      clean('the quick filters')
    })

    test(`K1 ${size.width}: a tap in the band of Save saves and leaves the editor`, async ({ page, clean }) => {
      await openEdit(page)
      await tapBand(page, page.getByTestId('builder-save'))
      await expect(page.getByTestId('builder-grid')).toHaveCount(0)
      await expect(page.getByTestId('board-header')).toBeVisible()
      clean('saved')
    })

    test(`K1 ${size.width}: Add widget answers 44 with its palette open`, async ({ page, clean }) => {
      await openEdit(page)
      await coarse(page)
      await act(page, page.getByTestId('add-widget'), page.getByTestId('widget-palette'))
      const [read] = await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="add-widget"]', owed: [], pins: [] })
      expect({ tall: read!.hitH >= 44, stolen: read!.stolen }, told(read!)).toEqual({ tall: true, stolen: 0 })
      clean('the palette')
    })

    test(`K1 ${size.width}: the quick filters' key stands whole, on its own line where the panel is narrow`, async ({ page, clean }) => {
      await openEdit(page, dash.filtered)
      await coarse(page)
      const row = (await page.evaluate(readQuickRow))!
      expect(row.key.width, 'the key input is whole').toBeGreaterThanOrEqual(200)
      // no control of the row lies over another's paint
      const paints = [row.key, row.label, row.multi, row.cross]
      for (const [i, a] of paints.entries())
        for (const b of paints.slice(i + 1)) expect(a.left >= b.right - 0.5 || b.left >= a.right - 0.5 || a.top >= b.bottom - 0.5 || b.top >= a.bottom - 0.5, 'two controls overlap').toBe(true)
      if (size.width === 1024) {
        expect(row.key.bottom, 'the key stands over its label in the 300 px panel').toBeLessThanOrEqual(row.label.top)
        expect(row.cross.width, 'the cross stands 44 wide').toBe(44)
        const [first, second] = await page.locator('.var-row').evaluateAll((els) => els.map((e) => ({ top: e.getBoundingClientRect().top, bottom: e.getBoundingClientRect().bottom })))
        expect(second!.top - first!.bottom, 'two filters read as two').toBeGreaterThan(row.label.top - row.key.bottom)
        const next = (await page.getByTestId('settings-var-key-1').boundingBox())!
        expect(next.y - row.label.bottom, 'the next filter stands further off than the key from its label').toBeGreaterThan(row.label.top - row.key.bottom)
      }
      clean('the quick filters\' row')
    })
  })
}

// openspec fix-reader-visible-defects, C15: from 1024 up the panel is 300 px
// and a quick filter's key takes a line of its own for every pointer; below
// it the panel is stacked and the row is one line, as it was

/** runs in the page: every quick filter's row, its width and its controls' boxes */
function readQuickRows() {
  return [...document.querySelectorAll<HTMLElement>('.var-row')].map((row) => {
    const box = (sel: string) => {
      const r = row.querySelector(sel)!.getBoundingClientRect()
      return { top: r.top, bottom: r.bottom, left: r.left, right: r.right, width: Math.round(r.width * 10) / 10 }
    }
    return {
      width: Math.round(row.getBoundingClientRect().width * 10) / 10,
      key: box('[data-testid^="settings-var-key-"]'),
      label: box('[data-testid^="settings-var-label-"]'),
      def: box('[data-testid^="settings-var-default-"]'),
      multi: box('.multi'),
      cross: box('.rm'),
      hint: row.querySelector('.var-key-hint') ? box('.var-key-hint') : null,
    }
  })
}

for (const width of [1023, 1024, 1280, 1440]) {
  test.describe(`the quick filters at ${width}, a mouse`, () => {
    test.use({ viewport: { width, height: 900 } })

    test(`C15 ${width}: ${width < 1024 ? 'the stacked panel keeps the row on one line' : "the key takes its row's whole width"}`, async ({ page, clean }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await openEdit(page, dash.filtered)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const rows = await page.evaluate(readQuickRows)
      expect(rows.map((r) => !!r.hint), 'two filters, the second with the milestone hint').toEqual([false, true])
      for (const [i, row] of rows.entries()) {
        const controls = { key: row.key, label: row.label, default: row.def, multi: row.multi, cross: row.cross, ...(row.hint ? { hint: row.hint } : {}) }
        const boxes = Object.entries(controls)
        const over: string[] = []
        for (const [j, [a, x]] of boxes.entries())
          for (const [b, y] of boxes.slice(j + 1))
            if (!(x.left >= y.right - 0.5 || y.left >= x.right - 0.5 || x.top >= y.bottom - 0.5 || y.top >= x.bottom - 0.5)) over.push(`${a} over ${b}`)
        expect.soft(over, `filter ${i + 1}: no control lies over another`).toEqual([])
        if (width < 1024) continue
        expect.soft(row.key.width, `filter ${i + 1}: the key is as wide as its row`).toBe(row.width)
        const under = (row.hint ?? row.key).bottom
        expect.soft([row.label, row.def, row.multi, row.cross].map((b) => b.top >= under - 0.5), `filter ${i + 1}: the label, the default, multi and the cross stand under the key`).toEqual([true, true, true, true])
      }
      const [first, second] = [rows[0]!, rows[1]!]
      if (width < 1024) {
        // the row keeps its form: one line, its fixed columns as they were
        const middle = (b: { top: number; bottom: number }): number => Math.round((b.top + b.bottom) / 2)
        expect([first.label, first.def, first.multi, first.cross].map(middle), 'one line').toEqual([1, 2, 3, 4].map(() => middle(first.key)))
        expect(rows.map((r) => [r.key.width, r.label.width, r.def.width]), 'the widths it had').toEqual([[642, 80, 90], [642, 80, 90]])
      } else {
        expect(second.key.top - first.label.bottom, 'the next filter stands further off than the key from its label').toBeGreaterThan(first.label.top - first.key.bottom)
      }
      clean('the quick filters\' row, a mouse')
    })
  })
}

// the evidence pair's shots of the quick filters (openspec
// fix-reader-visible-defects, A18): the block of both, the second with the
// milestone hint, under each pointer and in both themes
for (const width of PAIRS ? [1023, 1024, 1280, 1440] : []) {
  for (const pointer of ['mouse', 'touch'] as const) {
    test.describe(`the quick filters' shots at ${width}, ${pointer}`, () => {
      test.use({ viewport: { width, height: 1200 }, hasTouch: pointer === 'touch', isMobile: pointer === 'touch' })

      for (const theme of ['light', 'dark'] as const) {
        test(`C15 @pair quick filters ${theme} ${pointer} ${width}`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await openEdit(page, dash.filtered)
          const block = page.locator('.f').filter({ has: page.locator('.var-row') })
          await block.scrollIntoViewIfNeeded()
          await page.evaluate(pinStamp)
          const write = await keep(page, `lot4-quick-filters-${width}-${pointer}-${theme}`, undefined, block)
          write([], await page.evaluate(readQuickRows))
          clean(`C15 @pair ${theme} ${pointer} ${width}`)
        })
      }
    })
  }
}

// openspec fix-touch-rest, C10 (R10): an empty default's placeholder is whole
// in its field, under both pointers, stacked and in the 300 px panel

/** runs in the page: each default field's placeholder, its width in the
 *  field's own font and the field's content room */
function readDefaultFields(): { placeholder: string; name: string; needs: number; room: number }[] {
  const g = document.createElement('canvas').getContext('2d')!
  return [...document.querySelectorAll<HTMLInputElement>('[data-testid^="settings-var-default-"]')].map((field) => {
    const s = getComputedStyle(field)
    g.font = `${s.fontWeight} ${s.fontSize} ${s.fontFamily}`
    return {
      placeholder: field.placeholder,
      name: field.getAttribute('aria-label') ?? '',
      needs: Math.ceil(g.measureText(field.placeholder).width),
      room: Math.floor(field.clientWidth - parseFloat(s.paddingLeft) - parseFloat(s.paddingRight)),
    }
  })
}

for (const width of [820, 1024, 1440]) {
  for (const pointer of ['mouse', 'touch'] as const) {
    test.describe(`an empty default at ${width}, ${pointer}`, () => {
      test.use({ viewport: { width, height: 1200 }, hasTouch: pointer === 'touch', isMobile: pointer === 'touch' })

      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`C10 @pair default ${theme} ${pointer} ${width}`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await openEdit(page, dash.filtered)
          const block = page.locator('.f').filter({ has: page.locator('.var-row') })
          await block.scrollIntoViewIfNeeded()
          await page.evaluate(pinStamp)
          const write = await keep(page, `touch-rest-default-${width}-${pointer}-${theme}`, undefined, block)
          const fields = await page.evaluate(readDefaultFields)
          write([], fields)
          expect(fields.map((f) => [f.placeholder, f.name]), 'the placeholder reads "Default", the name stands').toEqual([
            ['Default', 'Quick filter 1 default'],
            ['Default', 'Quick filter 2 default'],
          ])
          expect(fields.filter((f) => f.needs > f.room), 'the placeholder fits its field').toEqual([])
          clean(`C10 ${theme} ${pointer} ${width}`)
        })
      }
    })
  }
}

// D1: with a mouse no band is drawn and no box differs on the editor's views

/** the editor's own lines, panels and menus beside every control: the tile's
 *  title, grip and top handle (which stop short of the verb under a finger
 *  alone), the select menus' rows */
const EDIT_ROWS = '.editbar,.edit-bar,.edit-title,.grip,.panel,.ignore-row,.var-row,.confirm,.vgl-item,.fbar,.palette-list,.tor-rz-t,.n-base-select-menu,.n-base-select-option'

/** the boxes read at the base (2e9ca8f1) with a mouse at 1440 (TOR_TF_DUMP
 *  writes them); the quick filters' rows and their three fields are read again
 *  with the key on its own line (openspec fix-reader-visible-defects, R13),
 *  here and in the boards' dash-leave */
const EDIT_BOXES_AT_1440: Record<string, string[]> = {
  'dash-edit': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'builder-editbar 1172x48', 'add-widget 117x30', 'builder-settings 171x30', 'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30',
    'fbar 1172x32', 'filter-adhoc-trigger 72x28', 'board-group-by-add 153x24', 'grid-item-w1 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w1 24x24', 'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24', 'tor-rz-e 187x6', 'grid-item-w2 199x196',
    'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24',
    'tor-rz-e 187x6', 'grid-item-w3 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w3 24x24',
    'builder-duplicate-w3 24x24', 'builder-rm-w3 24x24', 'tor-rz-e 187x6', 'grid-item-w4 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w4 24x24', 'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'tor-rz-e 187x6', 'grid-item-w5 832x352',
    'edit-bar 832x32', 'grip 16x16', 'edit-title 716x20', 'builder-config-w5 24x24', 'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24',
    'tor-rz-e 820x6', 'panel 300x760', 'settings-name 266x28', 'filter-add 24x24', 'filter-input 224x24', 'settings-group-levels-add 153x24',
    'settings-var-add 131x26', 'n-base-selection 266x28', 'n-base-selection 266x28', 'settings-set-default 152x28', 'settings-delete 85x28',
  ],
  'dash-edit-filtered': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'builder-editbar 1172x48', 'add-widget 117x30', 'builder-settings 171x30', 'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30',
    'fbar 1172x32', 'filter-var-verdict 106x28', 'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 104x28',
    'board-group-by-add 153x24', 'grid-item-w1 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w1 24x24',
    'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24', 'tor-rz-e 187x6', 'grid-item-w2 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24', 'tor-rz-e 187x6', 'grid-item-w3 199x196',
    'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w3 24x24', 'builder-duplicate-w3 24x24', 'builder-rm-w3 24x24',
    'tor-rz-e 187x6', 'grid-item-w4 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w4 24x24',
    'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'tor-rz-e 187x6', 'grid-item-w5 832x352', 'edit-bar 832x32', 'grip 16x16',
    'edit-title 716x20', 'builder-config-w5 24x24', 'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24', 'tor-rz-e 820x6', 'panel 300x760',
    'settings-name 266x28', 'Move verdict ≠ unstable 20x20', 'Edit condition verdict ≠ 68x24', 'Edit value unstable of verdict 51x20',
    'Remove value unstable from verdict 20x20', 'filter-add 24x24', 'filter-input 24x24', 'filter-save 24x24', 'filter-expand 24x24',
    'settings-group-levels-add 153x24', 'var-row 266x70', 'settings-var-key-0 266x28', 'settings-var-label-0 91x28', 'settings-var-default-0 91x28',
    'settings-var-multi-0 13x28', 'settings-var-rm-0 22x22', 'var-row 266x144', 'settings-var-key-1 266x28', 'settings-var-label-1 91x28',
    'settings-var-default-1 91x28', 'settings-var-multi-1 13x28', 'settings-var-rm-1 22x22', 'settings-var-add 131x26', 'n-base-selection 266x28',
    'n-base-selection 266x28', 'settings-set-default 152x28', 'settings-delete 85x28',
  ],
  'dash-edit-config': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'builder-editbar 1172x48', 'add-widget 117x30', 'builder-settings 171x30', 'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30',
    'fbar 1172x32', 'filter-var-verdict 106x28', 'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 104x28',
    'board-group-by-add 153x24', 'grid-item-w1 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w1 24x24',
    'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24', 'tor-rz-e 187x6', 'grid-item-w2 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24', 'tor-rz-e 187x6', 'grid-item-w3 199x196',
    'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w3 24x24', 'builder-duplicate-w3 24x24', 'builder-rm-w3 24x24',
    'tor-rz-e 187x6', 'grid-item-w4 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w4 24x24',
    'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'tor-rz-e 187x6', 'grid-item-w5 832x352', 'edit-bar 832x32', 'grip 16x16',
    'edit-title 716x20', 'builder-config-w5 24x24', 'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24', 'tor-rz-e 820x6', 'panel 300x760',
    'config-title 266x28', 'filter-add 24x24', 'filter-input 224x24', 'n-base-selection 266x28', 'n-base-selection 266x28', 'config-limit 266x28',
    'n-base-selection 266x28', 'n-base-selection 266x28', 'ignore-row 266x34', 'config-runlabel-date 13x28', 'n-base-selection 266x28',
    'ignore-row 266x34', 'config-ignore-vars 13x28', 'ignore-row 266x34', 'config-ignore-adhoc 13x28', 'ignore-row 266x34',
    'config-ignore-time 13x28',
  ],
  'dash-edit-palette': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'builder-editbar 1172x48', 'add-widget 117x30', 'builder-settings 171x30', 'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30',
    'fbar 1172x32', 'filter-adhoc-trigger 72x28', 'board-group-by-add 153x24', 'grid-item-w1 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w1 24x24', 'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24', 'tor-rz-e 187x6', 'grid-item-w2 199x196',
    'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24',
    'tor-rz-e 187x6', 'grid-item-w3 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w3 24x24',
    'builder-duplicate-w3 24x24', 'builder-rm-w3 24x24', 'tor-rz-e 187x6', 'grid-item-w4 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w4 24x24', 'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'tor-rz-e 187x6', 'grid-item-w5 832x352',
    'edit-bar 832x32', 'grip 16x16', 'edit-title 716x20', 'builder-config-w5 24x24', 'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24',
    'tor-rz-e 820x6', 'panel 300x760', 'settings-name 266x28', 'filter-add 24x24', 'filter-input 224x24', 'settings-group-levels-add 153x24',
    'settings-var-add 131x26', 'n-base-selection 266x28', 'n-base-selection 266x28', 'settings-set-default 152x28', 'settings-delete 85x28',
    'Add a widget 326x389', 'widget-palette 300x363', 'palette-verdict-trend 292x58', 'palette-counts-bar 292x58', 'palette-verdict-pie 292x58',
    'palette-metric-line 292x58', 'palette-quality-stack 292x58', 'palette-kpi 292x58', 'gap add-widget 6',
  ],
  'dash-edit-select': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 132x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'builder-editbar 1172x48', 'add-widget 117x30', 'builder-settings 171x30', 'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30',
    'fbar 1172x32', 'filter-var-verdict 106x28', 'filter-var-milestone 122x28', 'filter-adhoc-trigger 72x28', 'filter-time-trigger 104x28',
    'board-group-by-add 153x24', 'grid-item-w1 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w1 24x24',
    'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24', 'tor-rz-e 187x6', 'grid-item-w2 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24', 'tor-rz-e 187x6', 'grid-item-w3 199x196',
    'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w3 24x24', 'builder-duplicate-w3 24x24', 'builder-rm-w3 24x24',
    'tor-rz-e 187x6', 'grid-item-w4 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w4 24x24',
    'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'tor-rz-e 187x6', 'grid-item-w5 832x352', 'edit-bar 832x32', 'grip 16x16',
    'edit-title 716x20', 'builder-config-w5 24x24', 'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24', 'tor-rz-e 820x6', 'panel 300x760',
    'config-title 266x28', 'filter-add 24x24', 'filter-input 224x24', 'n-base-selection 266x28', 'n-base-selection 266x28', 'config-limit 266x28',
    'n-base-selection 266x28', 'n-base-selection 266x28', 'ignore-row 266x34', 'config-runlabel-date 13x28', 'n-base-selection 266x28',
    'ignore-row 266x34', 'config-ignore-vars 13x28', 'ignore-row 266x34', 'config-ignore-adhoc 13x28', 'ignore-row 266x34',
    'config-ignore-time 13x28', 'n-base-select-menu 266x110', 'n-base-select-option 266x34', 'n-base-select-option 266x34',
    'n-base-select-option 266x34',
  ],
  'dash-edit-delete': [
    'dashboard-tabs 1172x36', 'tab-# 129x34', 'tab-# 218x34', 'tab-# 129x34', 'tab-# 81x34', 'tab-menu-# 24x24', 'dashboard-more-trigger 71x28',
    'builder-editbar 1172x48', 'add-widget 117x30', 'builder-settings 171x30', 'builder-preview 110x30', 'ghost 73x30', 'builder-save 61x30',
    'fbar 1172x32', 'filter-adhoc-trigger 72x28', 'board-group-by-add 153x24', 'grid-item-w1 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w1 24x24', 'builder-duplicate-w1 24x24', 'builder-rm-w1 24x24', 'tor-rz-e 187x6', 'grid-item-w2 199x196',
    'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w2 24x24', 'builder-duplicate-w2 24x24', 'builder-rm-w2 24x24',
    'tor-rz-e 187x6', 'grid-item-w3 199x196', 'edit-bar 199x32', 'grip 16x16', 'edit-title 83x20', 'builder-config-w3 24x24',
    'builder-duplicate-w3 24x24', 'builder-rm-w3 24x24', 'tor-rz-e 187x6', 'grid-item-w4 199x196', 'edit-bar 199x32', 'grip 16x16',
    'edit-title 83x20', 'builder-config-w4 24x24', 'builder-duplicate-w4 24x24', 'builder-rm-w4 24x24', 'tor-rz-e 187x6', 'grid-item-w5 832x352',
    'edit-bar 832x32', 'grip 16x16', 'edit-title 716x20', 'builder-config-w5 24x24', 'builder-duplicate-w5 24x24', 'builder-rm-w5 24x24',
    'tor-rz-e 820x6', 'panel 300x760', 'settings-name 266x28', 'filter-add 24x24', 'filter-input 224x24', 'settings-group-levels-add 153x24',
    'settings-var-add 131x26', 'n-base-selection 266x28', 'n-base-selection 266x28', 'settings-set-default 152x28', 'settings-delete-confirm 266x89',
    'settings-delete-cancel 56x28', 'settings-delete-go 116x28',
  ],
}

test.describe('the editor, a mouse', () => {
  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`D1 @pair editor 1440${theme === 'dark' ? ' dark' : ''}: no band is drawn and no box differs`, async ({ page, clean }) => {
      test.setTimeout(240_000)
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      // the tile's one verb and its menu stand under a finger alone
      for (const view of EDIT_VIEWS.filter((v) => v.name !== 'dash-edit-menu')) {
        await view.open(page)
        expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
        if (PAIRS) await page.evaluate(pinStamp)
        const table = await keep(page, `d1-${view.name}-${theme}-1440`)
        if (PAIRS) table([], await page.evaluate(readInk, CONTROLS))
        const read = await page.evaluate(readDashBoxes, `${CONTROLS},${EDIT_ROWS}`)
        if (DUMP && theme === 'light') appendFileSync(DUMP, JSON.stringify({ boards: view.name, boxes: read.boxes }) + '\n')
        expect.soft(read.bands, `${view.name}: a 44 px band under a fine pointer`).toEqual([])
        expect.soft(read.boxes, `${view.name}: the boxes are the base's`).toEqual(EDIT_BOXES_AT_1440[view.name])
        await page.keyboard.press('Escape')
      }
      // the one verb is in the markup under a mouse and heard by nobody
      await openEdit(page)
      await expect(page.getByTestId('builder-actions-w1')).toBeHidden()
      await expect(page.getByTestId('grid-item-w1').getByRole('button', { name: /^Actions for/ })).toHaveCount(0)
      clean('D1 editor')
    })
  }
})


// ── fix-touch-floors-rest, lot 5: the wide tier, 1024 and up ──────────────
// THE SHELL AND THE LISTS under a finger on a wide screen (design, lot 5's
// table): the rail's collapse toggle (expanded: the house square on its
// paint of 28; collapsed: road A, the owner's ruling of 2026-12-30: the
// paint 3 px further right, its target x 50 to 94 and y 4 to 48, the
// topbar's trail 14 px further right, no glyph of the rail moving); the wide
// tables' rows (45) and sorting heads (46); the Projects cards' view icons
// and trend links; the Test cases bar's room from 1024 up; the case page's
// Needs-attention rows; the Milestones table's run links; the report tree's
// level verbs; the compare bar's chips. K1 reads EVERY wide page with the
// rail expanded and with it collapsed; nothing stands on the owed list (K3).

/** the wide tier's screens (design "How it was measured"): a tablet held
 *  sideways, a tablet upright, a touch laptop */
const WIDE: Size[] = [
  { width: 1024, height: 768 },
  { width: 1180, height: 820 },
  { width: 1440, height: 900 },
]
const WIDE_WIDTHS = WIDE.map((s) => s.width)

const openProjectList = async (page: Page): Promise<void> => {
  await visit(page, '/projects', page.getByTestId('projects-view-list'))
  await page.getByTestId('projects-view-list').click()
  await expect(page.locator('tr.prow').first()).toBeVisible()
  await settle(page, 300)
}
const openDefectsTable = async (page: Page): Promise<void> => {
  await visit(page, `${HOME}/defects`, page.locator('button.ov-table'))
  await page.locator('button.ov-table').click()
  await expect(page.getByTestId('registry-table')).toBeVisible()
  await settle(page, 400)
}

const LOT5_VIEWS: View[] = [
  // Projects as a list: the table, each row a TorListRow as="tr"
  { name: 'projects-list', widths: WIDE_WIDTHS, open: openProjectList },
  { name: 'testruns-grouped', widths: WIDE_WIDTHS, open: (p) => visit(p, `${RUNS}?group=branch`, p.locator('table tbody tr').first()) },
  // the Defects registry in its table form ("Show the table"): its rows
  // stand 45 from this lot; its heads, checkboxes and verbs are lot 6's
  { name: 'defects-table', widths: WIDE_WIDTHS, open: openDefectsTable },
]
VIEWS.push(...LOT5_VIEWS)

/** a defect page's quiet "updated" line dwells 6 s and moves what lies
 *  under it: with it "Change state" reads 43, without it the detail tabs do
 *  (both lot 6's), and it comes on some loads and not on others: the wide
 *  tier reads a defect page once the line is gone (lot 6's own cells wait
 *  it out the same way) */
const quietLineGone = async (page: Page): Promise<void> => {
  const line = page.getByTestId('defect-updated-line')
  const shown = await line.waitFor({ state: 'visible', timeout: 4_000 }).then(
    () => true,
    () => false,
  )
  if (shown) await expect(line, 'the quiet line dwells and goes').toHaveCount(0, { timeout: 12_000 })
}
/** the view as the wide tier opens it; `defect-changed` is the line's own */
const stilled = (view: View): View =>
  view.name === 'defect-changed'
    ? view
    : {
        ...view,
        open: async (page) => {
          await view.open(page)
          if (await page.getByTestId('defect-view').count()) await quietLineGone(page)
        },
      }

for (const size of WIDE) {
  test.describe(`touch floors at ${size.width}, a finger on a wide screen`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })
    // a page heavy under a finger (the pattern editor) reads longer than a phone's
    test.setTimeout(90_000)

    // K1 and K2 on every wide page, the rail expanded and collapsed
    for (const rail of ['expanded', 'mini'] as const) {
      for (const view of VIEWS) {
        if (view.widths && !view.widths.includes(size.width)) continue
        for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
          test(`J1 J2 @pair ${rail === 'mini' ? 'mini ' : ''}${view.name} ${theme} ${size.width}`, async ({ page, clean }) => {
            await sweepCell(page, clean, stilled(rail === 'mini' ? { ...view, rail } : view), theme, size, PINS)
            // the pages inside the shell show the mini rail; the sign-in plane and the
            // standalone report have no rail at all
            if (rail === 'mini' && (await page.locator('nav.sidenav').count())) await expect(page.locator('nav.sidenav'), 'the rail is the mini one').toHaveClass(/\bmini\b/)
          })
        }
      }
    }
  })
}

/** runs in the page: the toggle's target, walked from its paint's centre
 *  (the floor's own measure), as the box a tap answers in (its edges
 *  inclusive); and its paint */
function readToggle(): { box: number[]; paint: number[] } {
  const el = document.querySelector<HTMLElement>('[data-testid="nav-collapse-toggle"]')!
  const r = el.getBoundingClientRect()
  const cx = Math.round(r.left + r.width / 2)
  const cy = Math.round(r.top + r.height / 2)
  const own = (x: number, y: number): boolean => {
    const h = document.elementFromPoint(x, y)
    return !!h && (h === el || el.contains(h))
  }
  const walk = (dx: number, dy: number): number => {
    let n = 0
    while (n < 60 && own(cx + dx * (n + 1), cy + dy * (n + 1))) n++
    return n
  }
  const l = walk(-1, 0)
  const rt = walk(1, 0)
  const u = walk(0, -1)
  const d = walk(0, 1)
  return { box: [cx - l, cy - u, cx + rt, cy + d], paint: [Math.round(r.left), Math.round(r.top), Math.round(r.right - 1), Math.round(r.bottom - 1)] }
}

const navOf = (page: Page): Locator => page.locator('nav.sidenav')
const isMini = async (page: Page): Promise<boolean> => ((await navOf(page).getAttribute('class')) ?? '').split(/\s+/).includes('mini')
/** a tap 1 px inside one edge of a box ([-1,0] left, [1,0] right, [0,-1]
 *  top, [0,1] bottom), on the box's middle line */
const edgePoint = (box: number[], edge: readonly [number, number]): [number, number] => {
  const [x0, y0, x1, y1] = box as [number, number, number, number]
  return [edge[0] < 0 ? x0 + 1 : edge[0] > 0 ? x1 - 1 : Math.round((x0 + x1) / 2), edge[1] < 0 ? y0 + 1 : edge[1] > 0 ? y1 - 1 : Math.round((y0 + y1) / 2)]
}
const EDGES = [[-1, 0], [1, 0], [0, -1], [0, 1]] as const

for (const size of WIDE) {
  test.describe(`the rail's toggle at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    // K5: a tap 1 px inside each edge of the toggle's target, outside its
    // paint, flips the rail; the target is 44 by 44 in both states. A tap
    // at the paint's centre restores the state between the taps
    test(`K5 ${size.width}: a tap 1 px inside each edge of the toggle's square flips the rail`, async ({ page, clean }) => {
      test.setTimeout(90_000)
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await visit(page, RUNS, page.locator('table tbody tr'))
      await coarse(page)
      expect(await isMini(page), 'the rail starts expanded').toBe(false)
      const read = () => page.evaluate(readToggle)
      const tapCentre = async (): Promise<void> => {
        const [x0, y0, x1, y1] = (await read()).box as [number, number, number, number]
        await page.touchscreen.tap(Math.round((x0 + x1) / 2), Math.round((y0 + y1) / 2))
      }
      const ensure = async (mini: boolean): Promise<void> => {
        if ((await isMini(page)) !== mini) await tapCentre()
        await expect.poll(() => isMini(page), `the rail is ${mini ? 'the mini one' : 'expanded'}`).toBe(mini)
        // the rail's flip is instant under reduced motion; this page polls,
        // so no network idle is waited for
        await page.waitForTimeout(250)
      }
      type Read = Awaited<ReturnType<typeof readToggle>>
      const square = (t: Read, name: string, from: number[], paint: number[]): void => {
        const [x0, y0, x1, y1] = t.box as [number, number, number, number]
        expect({ from: [x0, y0], w: x1 - x0 + 1, h: y1 - y0 + 1 }, `${name}: the target`).toEqual({ from, w: 44, h: 44 })
        expect(t.paint, `${name}: the paint`).toEqual(paint)
      }
      // the expanded toggle: the square centred on its paint of 28, which
      // straddles the rail's divider (219, the rail's 220 less its border):
      // the paint 205 to 232 and 16 to 43, the square 197 to 240 and 8 to 51
      square(await read(), 'the expanded toggle', [197, 8], [205, 16, 232, 43])
      for (const edge of EDGES) {
        await ensure(false)
        const t = await read()
        const [x, y] = edgePoint(t.box, edge)
        expect(x < t.paint[0]! || x > t.paint[2]! || y < t.paint[1]! || y > t.paint[3]!, `the point ${x},${y} lies outside the paint ${t.paint.join(',')}`).toBe(true)
        await page.touchscreen.tap(x, y)
        await expect.poll(() => isMini(page), `a tap at ${edge.join(',')} collapses the rail`).toBe(true)
      }
      // the mini toggle (road A): the paint 3 px right of a fine pointer's,
      // the target from x 50 to 94 and y 4 to 48
      square(await read(), 'the mini toggle', [50, 4], [50, 16, 77, 43])
      // the mini target's LEFT edge is the paint's own (road A hangs right):
      // the square's proof is its other three edges
      for (const edge of EDGES.filter((e) => e[0] !== -1)) {
        await ensure(true)
        const t = await read()
        const [x, y] = edgePoint(t.box, edge)
        expect(x < t.paint[0]! || x > t.paint[2]! || y < t.paint[1]! || y > t.paint[3]!, `the point ${x},${y} lies outside the paint ${t.paint.join(',')}`).toBe(true)
        await page.touchscreen.tap(x, y)
        await expect.poll(() => isMini(page), `a tap at ${edge.join(',')} expands the rail`).toBe(false)
      }
      // and its left edge: 1 px inside the target is the paint's first column
      await ensure(true)
      const left = edgePoint((await read()).box, [-1, 0])
      await page.touchscreen.tap(left[0], left[1])
      await expect.poll(() => isMini(page), 'a tap 1 px inside the left edge expands the rail').toBe(false)
      clean(`K5 ${size.width}`)
    })
  })
}

/** runs in the page: the pitch of a wide table: its body rows' heights
 *  (the window's spacer rows left out: one cell spanning the columns), its
 *  sorting heads' heights, and where each head's words stand in their cell */
function readTablePitch(sel: string): { rows: number[]; heads: number[]; words: number[] } {
  const table = document.querySelector<HTMLElement>(sel)!
  const h = (e: Element): number => Math.round(e.getBoundingClientRect().height * 2) / 2
  const rows = [...table.querySelectorAll<HTMLElement>('tbody tr')].filter((r) => r.querySelectorAll('td,th').length > 1 && r.getBoundingClientRect().height > 0)
  // the middle of each head's first words, from its cell's top
  const words = [...table.querySelectorAll<HTMLElement>('thead th')].flatMap((th) => {
    const walk = document.createTreeWalker(th, NodeFilter.SHOW_TEXT)
    let node = walk.nextNode()
    while (node && !node.textContent?.trim()) node = walk.nextNode()
    if (!node) return []
    const range = document.createRange()
    range.selectNodeContents(node)
    const q = range.getBoundingClientRect()
    return [(q.top + q.bottom) / 2 - th.getBoundingClientRect().top]
  })
  return { rows: rows.map(h), heads: [...table.querySelectorAll<HTMLElement>('thead th.sortable')].map(h), words }
}

/** the wide tables K11 reads: the body rows (45 from this lot); the
 *  sorting heads (46) are Test runs' alone here (the Defects table's heads
 *  are lot 6's) */
const K11_TABLES = [
  { view: 'testruns', sel: '[data-testid="testrun-table"]', heads: true },
  { view: 'testruns-grouped', sel: 'table', heads: false },
  { view: 'projects-list', sel: 'table', heads: false },
  { view: 'storage', sel: 'table', heads: false },
  { view: 'defects-table', sel: '[data-testid="registry-table"]', heads: false },
] as const

for (const size of WIDE) {
  test.describe(`the wide tables at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`K11 @pair tables ${theme} ${size.width}`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        for (const t of K11_TABLES) {
          const view = VIEWS.find((v) => v.name === t.view)!
          await view.open(page)
          await coarse(page)
          // THE SHOT COMES FIRST
          const table = await keep(page, `k11-${t.view}-${theme}-${size.width}`)
          const read = await page.evaluate(readTablePitch, t.sel)
          if (PAIRS) table([], { pitch: read })
          clean(`K11 ${t.view}`)
          if (theme === 'dark') continue
          expect(read.rows.length, `${t.view}: the table draws body rows`).toBeGreaterThan(0)
          expect.soft(read.rows.filter((h) => h < 45).map((h) => `a row ${h} tall`), `K11 ${size.width} ${t.view}: a body row under 45`).toEqual([])
          if (t.heads) {
            expect(read.heads.length, `${t.view}: the table draws sorting heads`).toBeGreaterThan(0)
            expect.soft(read.heads.filter((h) => h < 45.5).map((h) => `a head ${h} tall`), `K11 ${size.width} ${t.view}: a sorting head under 46`).toEqual([])
            // the heads that sort and the plain ones keep one line of words
            expect(read.words.length, `${t.view}: the heads have words`).toBeGreaterThan(read.heads.length)
            expect.soft(Math.max(...read.words) - Math.min(...read.words), `K11 ${size.width} ${t.view}: the heads' words off one line: ${read.words.join(', ')}`).toBeLessThanOrEqual(1)
          }
        }
      })
    }
  })
}

// fix-touch-floors-rest, lot 5: the compare bar's middle, the card's curve in
// its link, and the rows the lot reaches past the views its tables name

/** runs in the page: the compare bar's field and its chips (all their
 *  lines, as one block): whether the two share a line, and how far their
 *  middles stand apart */
function readCompareBar(): { shared: boolean; off: number } {
  const field = document.querySelector('.cfb-field')!.getBoundingClientRect()
  const chips = [...document.querySelectorAll('.cfb-chip')].map((c) => c.getBoundingClientRect())
  const top = Math.min(...chips.map((c) => c.top))
  const bottom = Math.max(...chips.map((c) => c.bottom))
  return { shared: top < field.bottom && bottom > field.top, off: Math.abs((top + bottom) / 2 - (field.top + field.bottom) / 2) }
}

for (const size of WIDE) {
  test.describe(`the compare bar at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const rail of ['expanded', 'mini'] as const) {
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`J1 @pair bar ${rail} ${theme} ${size.width}: the compare bar's field and chips share a middle`, async ({ page, clean }) => {
          test.setTimeout(90_000)
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          if (rail === 'mini') await collapsedRail(page)
          const read: Record<string, ReturnType<typeof readCompareBar>> = {}
          for (const name of ['compare', 'compare-run', 'compare-history']) {
            await VIEWS.find((v) => v.name === name)!.open(page)
            await coarse(page)
            await expect(page.locator('.cfb-chip').first()).toBeVisible()
            const table = await keep(page, `bar-${rail}-${name}-${theme}-${size.width}`)
            read[name] = await page.evaluate(readCompareBar)
            if (PAIRS) table([], { bar: read[name] })
          }
          clean(`J1 bar ${size.width}`)
          const shared = Object.entries(read).filter(([, r]) => r.shared)
          expect(shared.length, 'a view where the field and the chips share a line').toBeGreaterThan(0)
          expect.soft(shared.filter(([, r]) => r.off > 0.5).map(([name, r]) => `${name}: ${r.off} px off`), `J1 ${size.width} ${rail}: the chips off the field's middle`).toEqual([])
        })
      }
    }
  })
}

/** runs in the page: each card's trend link: its height, how far the
 *  curve's middle stands from its own, and the width the curve leaves */
function readTrendLinks(): { h: number; off: number; narrower: number }[] {
  return [...document.querySelectorAll<HTMLElement>('.pc-trend-link')].map((link) => {
    const a = link.getBoundingClientRect()
    const s = link.querySelector('.pc-trend')!.getBoundingClientRect()
    return { h: a.height, off: Math.abs((s.top + s.bottom) / 2 - (a.top + a.bottom) / 2), narrower: a.width - s.width }
  })
}

// the rows the lot's two rules reach past the views its tables name: the
// Milestones census (a TorListRow as="tr", at every tier) and the narrow
// tiers' Overview sheet (CaseOverview's Needs-attention rows)
const REACHED = [
  { name: 'census', sel: '.census-table tbody tr', floor: 45, widths: [390, 820, 1024], open: openCensus },
  {
    name: 'overview-sheet',
    sel: '.attn-row',
    floor: 44,
    widths: [390, 820],
    open: async (page: Page): Promise<void> => {
      await visit(page, `${HOME}/testcases`, page.locator('.tor-list-row'))
      await page.getByTestId('cases-overview-btn').click()
      await expect(page.locator('.attn-row').first()).toBeVisible()
      await settle(page, 400)
    },
  },
]

for (const size of [...WIDTHS, ...WIDE]) {
  test.describe(`what lot 5 moves at ${size.width}, a finger`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      // the cards, and their curves, are the wide tier's (below it the Projects
      // page is the list)
      if (WIDE_WIDTHS.includes(size.width)) {
        test(`J1 @pair curve ${theme} ${size.width}: the Projects card's curve stands in the middle of its link`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await visit(page, '/projects', page.locator('.pc-trend-link'))
          await coarse(page)
          const table = await keep(page, `curve-projects-${theme}-${size.width}`)
          const read = await page.evaluate(readTrendLinks)
          if (PAIRS) table([], { links: read })
          clean(`J1 curve ${size.width}`)
          expect(read.length, 'the cards draw their curves').toBeGreaterThan(0)
          expect.soft(read.filter((l) => l.off > 0.5 || l.h !== 44 || Math.abs(l.narrower) > 0.5), `J1 ${size.width}: a curve off its link's middle, a link not 44 tall, or a curve narrower than its link`).toEqual([])
        })
      }

      for (const reached of REACHED.filter((r) => r.widths.includes(size.width))) {
        test(`J1 @pair reached ${reached.name} ${theme} ${size.width}`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await reached.open(page)
          await coarse(page)
          await page.locator(reached.sel).first().evaluate((el) => el.scrollIntoView({ block: 'center' }))
          await settle(page, 300)
          const table = await keep(page, `reached-${reached.name}-${theme}-${size.width}`)
          const heights = await page.locator(reached.sel).evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().height * 2) / 2))
          if (PAIRS) table([], { heights })
          clean(`J1 reached ${reached.name} ${size.width}`)
          expect(heights.length, `${reached.name}: rows are drawn`).toBeGreaterThan(0)
          expect.soft(heights.filter((h) => h < reached.floor), `J1 ${size.width} ${reached.name}: a row under ${reached.floor}`).toEqual([])
        })
      }
    }
  })
}

// openspec fix-ci-red-shards-2: a History row's run title may wrap, and where
// it breaks follows the width of the date beside it. The last line is made
// short here, the shape that answered one line of the title
test.describe('a wrapped run title, a finger at 1024', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test('K2 1024: a History title that wraps to a short last line answers 44', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await visit(page, `${TV}/${two.tvRun}/report?tab=history#${two.tvRid}`, page.locator('.cmp-btn'))
    await coarse(page)
    const link = page.locator('.rows a.row-link').first()
    await link.evaluate((a) => (a.innerHTML = 'Journey test<br>view, the<br>run'))
    expect((await link.boundingBox())!.height, 'the title stands on three lines').toBeGreaterThan(44)
    const [read] = await page.evaluate(readControls, { sel: '.rows a.row-link', scope: null, owed: [], pins: [] })
    expect(read!.hitH, told(read!)).toBeGreaterThanOrEqual(44)
  })
})

// K2, lot 5's reading: a link is exempt by its row only where a tap on the
// row opens the same page AND the row stands 44 or more. The wide Test runs
// table: each row's own click opens the report its link opens; a row made
// 40 tall at runtime leaves its link a reading under the floor (a row whose
// content stands taller than 40 keeps its link exempt: the law reads the
// row, not the style)
test.describe('the measure on a table row, a finger at 1024', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test('K2 1024: a table row\'s link is exempt by its row only while the row stands 44 or more', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await visit(page, RUNS, page.locator('[data-testid="testrun-table"] tbody tr a.ref').first())
    await coarse(page)
    const SEL = 'tr[data-testrun] a.ref'
    /** the rows' heights by their run's ref (the sweep names a link by its words) */
    const rowHeights = (): Promise<Record<string, number>> =>
      page.evaluate(() => {
        const table = document.querySelector('[data-testid="testrun-table"]')!
        return Object.fromEntries([...table.querySelectorAll('tbody tr[data-testrun]')].map((tr) => [tr.querySelector('a.ref')!.textContent!.trim(), Math.round(tr.getBoundingClientRect().height)]))
      })
    /** each run link with its own row's height and the sweep's verdict on it */
    const read = async (): Promise<{ link: string; row: number; exempt: boolean; short: boolean }[]> => {
      const heights = await rowHeights()
      const readings = await page.evaluate(readControls, { sel: SEL, scope: '[data-testid="testrun-table"]', owed: [], pins: [] })
      return readings.map((r) => {
        const link = /^a\.tor-mono\.ref "(.*)"$/.exec(r.name)![1]!
        return { link, row: heights[link]!, exempt: r.exempt === 'its row opens the same page', short: r.hitH < 44 }
      })
    }
    const rows = page.locator('[data-testid="testrun-table"] tbody tr[data-testrun]')
    const tall = await read()
    expect(tall.length, 'the table draws its run links').toBeGreaterThan(2)
    expect.soft(tall.filter((r) => r.row < 45).map((r) => `${r.link}: a row ${r.row} tall`), 'the rows under a finger').toEqual([])
    expect.soft(tall.filter((r) => !r.exempt).map((r) => `${r.link} (${r.row})`), 'a link of a row 45 tall is exempt by it').toEqual([])
    // every row 40 tall at runtime: a link is exempt exactly while its row
    // still stands 44 or more, and reads under the floor otherwise
    await rows.evaluateAll((els) => els.forEach((r) => r.setAttribute('style', 'height: 40px')))
    const low = await read()
    expect(low.filter((r) => r.row < 44).length, 'rows fell to 40').toBeGreaterThan(0)
    expect.soft(
      low.filter((r) => r.exempt !== r.row >= 44 || (r.row < 44 && !r.short)).map((r) => `${r.link}: row ${r.row}, exempt ${r.exempt}, short ${r.short}`),
      'exempt exactly while the row stands 44 or more, and short otherwise',
    ).toEqual([])
    await rows.evaluateAll((els) => els.forEach((r) => r.removeAttribute('style')))
    const again = await read()
    expect.soft(again.filter((r) => r.row < 45 || !r.exempt).map((r) => `${r.link}: row ${r.row}, exempt ${r.exempt}`), 'whole again').toEqual([])
  })
})

/** runs in the page: under a mouse, the sizes of what the lot's rules size
 *  (the shell's toggle and bar, the tables' heads and rows, the cards' icons
 *  and links, the Test cases bar, the case page's rows, the Milestones links,
 *  the tree's rail, the compare bar), the shell's two edges, and every band
 *  drawn. THE SIZES ARE THE DATA'S NOT: each selector lists its DISTINCT
 *  sizes (no row counts, no ids), by height, and by width too only where the
 *  width is the control's own (WIDE_FIXED): a column, a card or an age is as
 *  wide as the world's words */
function readWideBoxes(arg: { parts: string[]; fixed: string[] }): { bands: string[]; boxes: string[] } {
  const seen = (q: string): HTMLElement[] => [...document.querySelectorAll<HTMLElement>(q)].filter((e) => e.checkVisibility() && e.getBoundingClientRect().width > 1)
  const half = (n: number): number => Math.round(n * 2) / 2
  const boxes = arg.parts.flatMap((part) => {
    const sizes = seen(part).map((e) => {
      const r = e.getBoundingClientRect()
      return arg.fixed.includes(part) ? `${Math.round(r.width)}x${half(r.height)}` : `${half(r.height)}`
    })
    return sizes.length ? [`${part} ${[...new Set(sizes)].sort().join(' ')}`] : []
  })
  // the shell's two edges under a mouse: the toggle's paint, the trail's start
  const toggle = document.querySelector('.collapse-toggle')!.getBoundingClientRect()
  const crumb = document.querySelector('nav.crumbs')!.getBoundingClientRect()
  const bar = getComputedStyle(document.querySelector('.topbar')!)
  boxes.push(`shell toggle x ${Math.round(toggle.left)} y ${Math.round(toggle.top)}, crumb x ${Math.round(crumb.left)}, bar padding-left ${bar.paddingLeft}`)
  const bands = seen('*')
    .filter((el) => {
      const b = getComputedStyle(el, '::before')
      return b.content !== 'none' && b.position === 'absolute' && b.height === '44px'
    })
    .map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')}`)
  return { bands, boxes }
}

/** what the lot's rules size, and which of those have a width of their own */
const WIDE_PARTS = ['.collapse-toggle', '.brand', '.topbar', 'nav.crumbs', '.viewtoggle', '.vt-btn', '.pc-trend-link', '.tor-list-row-tr', 'th.sortable', 'th.sortable button', '.attn-row', '.runlink', '.tree-rail', '.tree-rail-btn', '.cfb', '.cfb-chips', '.cfb-chip', '.quick-scroll', '.rp-qbtn', '.controls', '.tor-filter-bar-search', '.tor-filter-bar-quick']
const WIDE_FIXED = ['.collapse-toggle', '.viewtoggle', '.vt-btn']

/** the lot's views under a mouse at 1440 (D1): the wide pages whose controls
 *  the lot's rules size, the rail expanded, then collapsed */
const D1_WIDE = ['testruns', 'projects', 'projects-list', 'storage', 'milestones', 'testcases', 'testcase', 'report', 'compare', 'defects'] as const

/** read at 229e114d with a mouse at 1440 (TOR_TF_DUMP writes them) */
const WIDE_BOXES_AT_1440: Record<string, string[]> = {
  testruns: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.viewtoggle 71x28',
    '.vt-btn 34x26 35x26',
    '.tor-list-row-tr 34 35',
    'th.sortable 36.5',
    'th.sortable button 19.5',
    '.tor-filter-bar-search 32',
    '.tor-filter-bar-quick 24',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  projects: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 27',
    '.viewtoggle 71x28',
    '.vt-btn 34x26 35x26',
    '.pc-trend-link 32',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  'projects-list': [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 27',
    '.viewtoggle 71x28',
    '.vt-btn 34x26 35x26',
    '.tor-list-row-tr 42 43',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  storage: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 27',
    '.tor-list-row-tr 35.5 36',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  milestones: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.tor-list-row-tr 54',
    '.runlink 19',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  testcases: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.attn-row 36',
    '.quick-scroll 26',
    '.rp-qbtn 26',
    '.controls 145',
    '.tor-filter-bar-search 32',
    '.tor-filter-bar-quick 54',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  testcase: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  report: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.attn-row 44',
    '.tree-rail 24',
    '.tree-rail-btn 24',
    '.rp-qbtn 26',
    '.tor-filter-bar-search 32',
    '.tor-filter-bar-quick 56',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  compare: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.cfb 40',
    '.cfb-chips 24',
    '.cfb-chip 24',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  defects: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.tor-filter-bar-search 32',
    '.tor-filter-bar-quick 32',
    'shell toggle x 205 y 16, crumb x 244, bar padding-left 24px',
  ],
  mini: [
    '.collapse-toggle 28x28',
    '.brand 36',
    '.topbar 48',
    'nav.crumbs 28',
    '.viewtoggle 71x28',
    '.vt-btn 34x26 35x26',
    '.tor-list-row-tr 34 35',
    'th.sortable 36.5',
    'th.sortable button 19.5',
    '.tor-filter-bar-search 32',
    '.tor-filter-bar-quick 24',
    'shell toggle x 47 y 16, crumb x 80, bar padding-left 24px',
  ],
}

test.describe('the wide tier, a mouse at 1440', () => {
  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`D1 @pair wide 1440${theme === 'dark' ? ' dark' : ''}: no band is drawn and no box differs`, async ({ page, clean }) => {
      test.setTimeout(300_000)
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      const read: Record<string, string[]> = {}
      const bands: string[] = []
      for (const name of D1_WIDE) {
        const view = VIEWS.find((v) => v.name === name)!
        await page.unrouteAll({ behavior: 'wait' })
        await view.open(page)
        expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
        if (PAIRS) await page.evaluate(pinStamp)
        const table = await keep(page, `d1-wide-${name}-${theme}-1440`)
        if (PAIRS) table([], await page.evaluate(readInk, CONTROLS))
        const found = await page.evaluate(readWideBoxes, { parts: WIDE_PARTS, fixed: WIDE_FIXED })
        read[name] = found.boxes
        bands.push(...found.bands.map((b) => `${name}: ${b}`))
      }
      // the mini rail under a mouse: the toggle's paint at 47, the trail at 80 (today's)
      await visit(page, RUNS, page.locator('table tbody tr'))
      await page.getByTestId('nav-collapse-toggle').click()
      await expect(page.locator('nav.sidenav')).toHaveClass(/\bmini\b/)
      await settle(page, 200)
      const table = PAIRS ? await keep(page, `d1-wide-mini-${theme}-1440`) : null
      const mini = await page.evaluate(readWideBoxes, { parts: WIDE_PARTS, fixed: WIDE_FIXED })
      if (table && PAIRS) table([], await page.evaluate(readInk, CONTROLS))
      read.mini = mini.boxes
      bands.push(...mini.bands.map((b) => `mini: ${b}`))
      if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1wide: read }) + '\n')
      expect.soft(bands, 'a 44 px band under a fine pointer').toEqual([])
      expect.soft(read, 'a box that moved under a mouse').toEqual(WIDE_BOXES_AT_1440)
      clean('D1 wide')
    })
  }
})


// ── fix-touch-floors-rest, lot 6: wide touch screens, the defects ───────
// K1 and K3 (the owed list), K5, K12 and D1 at 1024, 1180 and 1440 with
// touch, the rail expanded and collapsed (design: "Lot 6, the defects, from
// 1024 up", R10, K12; the delta "The wide defect pages answer a finger").
// The floor stands on the pointer's media alone (R11): a laptop with a touch
// screen answers `fine` and keeps today's forms, so D1 reads the same pages
// with a mouse.

/** the wide tier's sizes, the design's own */
const WIDE_SIZES = [
  { width: 1024, height: 768 },
  { width: 1180, height: 820 },
  { width: 1440, height: 900 },
] as const

/** the rail set by its own toggle. `nav_collapsed` is a DEVICE pref, so a
 *  fresh context starts expanded and one tap writes it for the context's
 *  life: the lot reads each of its pages with the rail expanded and collapsed
 *  (K1), and a cell that walks both states on one page sets it each time */
const setRail = async (page: Page, collapsed: boolean): Promise<void> => {
  const toggle = page.getByTestId('nav-collapse-toggle')
  await expect(toggle, 'the wide tier draws the rail toggle').toBeVisible()
  if ((await toggle.getAttribute('aria-expanded')) === (collapsed ? 'false' : 'true')) return
  await toggle.click()
  await expect(toggle, collapsed ? 'the rail is collapsed' : 'the rail is expanded').toHaveAttribute('aria-expanded', collapsed ? 'false' : 'true')
  await settle(page, 500)
}

const RUNVIEW = '/spaces/general/projects/runview'

/** the Defects list beside its Overview (nothing selected) */
const openDefectsPage = async (page: Page, mini: boolean): Promise<void> => {
  await visit(page, `${RUNVIEW}/defects`, page.getByTestId('registry-sort'))
  await setRail(page, mini)
  await expect(page.getByTestId('ov-show-table'), 'nothing is selected: the Overview stands beside the list').toBeVisible()
}

/** a mute staged on the wire: the seeded worlds hold none, and the table's
 *  mute row is the one row without a checkbox (a mute has no bulk verb), so
 *  the one whose title's band needs the cells' room under a finger. The
 *  feed is read once per load; the id is a staged placeholder */
const STAGED_MUTE = 'mut_01J0000000000000000000000STG'
async function stageMuteRow(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/projects\/runview\/mutes(\?|$)/, (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        data: [{ id: STAGED_MUTE, projectId: 'runview', caseId: 'staged-receipt', caseName: 'stages the receipt', reason: 'the sandbox is down', createdBy: 'anonymous', createdAt: 1798704000000 - 3_600_000 }],
        page: { limit: 10, total: 1 },
      }),
    }),
  )
}

/** the list in its table form (the Overview's verb is the way in), a mute
 *  staged among its rows */
const openTablePage = async (page: Page, mini: boolean): Promise<void> => {
  await stageMuteRow(page)
  await openDefectsPage(page, mini)
  await page.getByTestId('ov-show-table').click()
  await expect(page.getByTestId('registry-table')).toBeVisible()
  await expect(page.getByTestId('mute-row-demute'), 'the staged mute stands in the table').toBeVisible()
  await settle(page)
}

/** one defect of the runview project, its list beside it: the confirmed
 *  defect with occurrences, so its facts line carries the "2×" link the
 *  rename pencil stands over in the mini rail */
const openDefectPage = async (page: Page, mini: boolean, query = ''): Promise<void> => {
  await visit(page, `${RUNVIEW_DEFECT()}${query}`, page.getByTestId('defect-title'))
  await quietLineGone(page)
  await setRail(page, mini)
  await expect(page.getByTestId('registry-sort'), 'the list stands beside the detail').toBeVisible()
}

/** the compare picker, opened as a reader opens it (Shift+C) */
const openPickerPage = async (page: Page, mini: boolean): Promise<void> => {
  await openDefectPage(page, mini)
  await page.keyboard.press('Shift+C')
  await expect(page.getByTestId('defect-compare-picker')).toBeVisible()
  await settle(page, 500)
}

/** the Change-state popover open (the lot's one menu of its own) */
const openStatePage = async (page: Page, mini: boolean): Promise<void> => {
  await openDefectPage(page, mini)
  await page.getByTestId('change-state-menu').locator('summary').click()
  await expect(page.locator('[data-testid="change-state-menu"][open]'), 'the Change-state menu is open').toHaveCount(1)
  await settle(page, 300)
}

/** the report's right bar: lot 2's report, read whole at the wide tier */
const openReportPage = async (page: Page, mini: boolean): Promise<void> => {
  await openReport(page)
  await setRail(page, mini)
}

/** Test cases with a case picked in its right pane (the bar's verbs are dead
 *  with none): detail-chrome.css draws its right bar */
const openCasesPage = async (page: Page, mini: boolean): Promise<void> => {
  await visit(page, `${HOME}/testcases?case=${world.caseId}`, page.locator('.rp-rightbar .rp-iconbtn:not([disabled])').first())
  await setRail(page, mini)
  expect(await page.locator('.rp-rightbar .rp-iconbtn:not([disabled])').count(), 'the right bar draws its live icons').toBeGreaterThanOrEqual(3)
}


/** one page, both states of the rail: `-mini` is the same page with the rail collapsed */
const bothRails = (name: string, open: (page: Page, mini: boolean) => Promise<void>, extra: Partial<Omit<View, 'name' | 'open'>> = {}): View[] => [
  { name, open: (p) => open(p, false), ...extra },
  { name: miniRail(name), open: (p) => open(p, true), ...extra },
]

const WIDE_VIEWS: View[] = [
  ...bothRails('w-defects', openDefectsPage),
  ...bothRails('w-defects-table', openTablePage),
  ...bothRails('w-defect', openDefectPage),
  ...bothRails('w-defect-picker', openPickerPage),
  ...bothRails('w-defect-cases', (p, mini) => openDefectPage(p, mini, '?tab=testcases')),
  // the Change-state popover alone: what lies under it is the page's own views
  ...bothRails('w-defect-state', openStatePage, { scope: '[data-testid="change-state-menu"]' }),
  ...bothRails('w-report', openReportPage),
  // Test cases' right bar alone: the page's other controls are lots 3's and 5's
  ...bothRails('w-testcases', openCasesPage, { scope: '.rp-rightbar' }),
]

/** J3 (R2): the painted boxes read at the base (`45b6920d`, the design's
 *  tables): a banded control keeps its paint; one that stands 44 wide by its
 *  box keeps its height. A text control's width is the font's */
type Box = [sel: string, h: number, w?: number]
const pinsOf = (view: string, boxes: Box[]): Pin[] => boxes.map(([sel, h, w]) => ({ view, sel, h, w }))
/** the list's head, at both forms of the list */
const LIST_BOXES: Box[] = [['.rl-iconbtn', 32], ['.rl-refresh', 32], ['.tor-pane-header-verb', 28]]
/** the defect page's chrome, on every tab */
const HEAD_BOXES: Box[] = [
  ['.crumb-back', 23],
  ['.menu-btn', 44],
  ['.compare-caret', 44],
  ['.compare-link', 44],
  ['.rp-iconbtn', 30],
  ['.dtitle-rename', 26],
  ['.info-link', 19],
  ...LIST_BOXES,
  ['.more-btn', 44],
]
/** the Overview's provenance links: the run link is a 44px box already */
const OVERVIEW_BOXES: Box[] = [...HEAD_BOXES, ['.ov-link.ov-mono', 44]]
const TABLE_BOXES: Box[] = [...LIST_BOXES, ['.th-sort', 19.5], ['.dopen', 18.9], ['.verb', 24]]
const PICKER_BOXES: Box[] = [...OVERVIEW_BOXES, ['.cpick-x', 24], ['.cpick-dot', 22], ['.cpick .btn', 28], ['.cpick-all', 21]]
const LOT6_PINS: Pin[] = [
  ...pinsOf('w-defects', [...LIST_BOXES, ['.ov-table', 24]]),
  ...pinsOf(miniRail('w-defects'), [...LIST_BOXES, ['.ov-table', 24]]),
  ...pinsOf('w-defects-table', TABLE_BOXES),
  ...pinsOf(miniRail('w-defects-table'), TABLE_BOXES),
  ...pinsOf('w-defect', OVERVIEW_BOXES),
  ...pinsOf(miniRail('w-defect'), OVERVIEW_BOXES),
  ...pinsOf('w-defect-cases', HEAD_BOXES),
  ...pinsOf(miniRail('w-defect-cases'), HEAD_BOXES),
  ...pinsOf('w-defect-picker', PICKER_BOXES),
  ...pinsOf(miniRail('w-defect-picker'), PICKER_BOXES),
  ...pinsOf('w-defect-state', [['.menu-btn', 44], ['.state-item', 52.8]]),
  ...pinsOf(miniRail('w-defect-state'), [['.menu-btn', 44], ['.state-item', 52.8]]),
  ...pinsOf('w-report', [['.rp-iconbtn', 30]]),
  ...pinsOf(miniRail('w-report'), [['.rp-iconbtn', 30]]),
  ...pinsOf('w-testcases', [['.rp-iconbtn', 30]]),
  ...pinsOf(miniRail('w-testcases'), [['.rp-iconbtn', 30]]),
]

for (const size of WIDE_SIZES) {
  test.describe(`touch floors at ${size.width}, a finger on the wide tier`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const view of WIDE_VIEWS) {
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`K1 K3 @pair ${view.name} ${theme} ${size.width}`, async ({ page, clean }) => {
          await sweepCell(page, clean, view, theme, size, LOT6_PINS)
        })
      }
    }
  })
}

/** runs in the page: the Defects head's top row (its verbs against each other
 *  and the live dot), the keyboard help drawn or not, and in the table the
 *  Status words' line against the title's */
function readDefectsHead(): { verbs: number; overlap: string[]; help: number; rows: number; off: string[] } {
  const box = (e: Element): DOMRect => e.getBoundingClientRect()
  const name = (e: Element): string => `${e.tagName.toLowerCase()}.${[...e.classList].slice(0, 3).join('.')} "${(e.getAttribute('aria-label') ?? e.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 20)}"`
  const top = document.querySelector('.tor-pane-header-top')
  const parts = top
    ? [
        ...top.querySelectorAll(':scope > .tor-pane-header-nav > *, :scope > .tor-live-dot, :scope > .tor-pane-header-actions > *'),
      ].filter((e) => e.getBoundingClientRect().width > 0)
    : []
  const overlap: string[] = []
  for (const [i, a] of parts.entries()) {
    for (const b of parts.slice(i + 1)) {
      const x = box(a)
      const y = box(b)
      if (x.left < y.right - 0.5 && y.left < x.right - 0.5 && x.top < y.bottom - 0.5 && y.top < x.bottom - 0.5) overlap.push(`${name(a)} lies over ${name(b)}`)
    }
  }
  const help = [...document.querySelectorAll('[data-testid="registry-help"]')].filter((e) => e.checkVisibility()).length
  const table = document.querySelector('[data-testid="registry-table"]')
  const rows = table?.querySelectorAll('tbody tr').length ?? 0
  const mid = (e: Element | null): number => {
    if (!e) return NaN
    const r = e.getBoundingClientRect()
    return r.top + r.height / 2
  }
  const off = table
    ? [...table.querySelectorAll('tbody tr')]
        .map((tr) => ({ tr, d: mid(tr.querySelector('.dstate-in')) - mid(tr.querySelector('.dname')) }))
        .filter((x) => Math.abs(x.d) > 2)
        .map((x) => `row "${(x.tr.querySelector('.dname')?.textContent ?? '').slice(0, 24)}": the Status words ${Math.round(x.d)}px off the title's line`)
    : []
  return { verbs: parts.length, overlap, help, rows, off }
}

/** runs in the page: the text contrast of the lot's words and the dots' tones
 *  on their grounds, each ground composited from the page down (the pair's
 *  manifest; the dots' colour is their ring's, a shape pairing it) */
function readDefectContrast(): string[] {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const ctx = canvas.getContext('2d', { willReadFrequently: true })!
  const paint = (color: string): void => {
    ctx.fillStyle = color
    ctx.fillRect(0, 0, 1, 1)
  }
  const lum = (): number => {
    const [r, g, b] = [...ctx.getImageData(0, 0, 1, 1).data].slice(0, 3).map((v) => {
      const c = v / 255
      return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
    })
    return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
  }
  const out = new Set<string>()
  const words = '.th-sort, .dname, .verb, .reg .cat, .reg .tor-nums, .crumb-back, .menu-btn, .compare-link, .dtitle-main, .info-link, .ov-table, .ov-case, .ov-link.ov-mono, .ov-meta, .cpick-title, .cpick-hint, .cpick-field > span, .cpick-dot, .cpick .btn, .cpick-all, .tor-pane-header-verb, .rp-pager-pos'
  for (const el of document.querySelectorAll<HTMLElement>(words)) {
    if (!el.checkVisibility() || el.getBoundingClientRect().width < 1) continue
    const chain: Element[] = []
    for (let a: Element | null = el; a; a = a.parentElement) chain.unshift(a)
    ctx.clearRect(0, 0, 1, 1)
    paint('#fff')
    for (const a of chain) paint(getComputedStyle(a).backgroundColor)
    const ground = lum()
    paint(getComputedStyle(el).color)
    const ink = lum()
    const ratio = (Math.max(ink, ground) + 0.05) / (Math.min(ink, ground) + 0.05)
    const cls = [...el.classList].filter((c) => !/^(tone-|active$|tor-nums$|num$)/.test(c))
    out.add(`${el.tagName.toLowerCase()}${cls.length ? '.' + cls.join('.') : ''} ${ratio.toFixed(2)}`)
  }
  return [...out].sort()
}

for (const size of WIDE_SIZES) {
  test.describe(`the Defects head and table at ${size.width} with touch`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const mini of [false, true]) {
      const tag = mini ? 'w-defects-mini' : 'w-defects'
      test(`K12 @pair ${tag} ${size.width}: the head's verbs clear each other and the live dot, no keyboard help is drawn and ? opens it, the Status words stand level`, async ({ page, clean }) => {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        await pinClock(page)
        await openDefectsPage(page, mini)
        await coarse(page)
        const table = await keep(page, `k12-head${mini ? '-mini' : ''}-${size.width}`)
        const head = await page.evaluate(readDefectsHead)
        // `?` still opens the help for a reader with a keyboard (R10)
        await page.keyboard.press('?')
        const sheet = page.locator('[data-testid="keyboard-help"]')
        const opened = await sheet.waitFor({ state: 'visible', timeout: 3_000 }).then(
          () => true,
          () => false,
        )
        if (opened) {
          await page.keyboard.press('Escape')
          await expect(sheet).toBeHidden()
        }
        await openTablePage(page, mini)
        const tableShot = await keep(page, `k12-table${mini ? '-mini' : ''}-${size.width}`)
        const read = await page.evaluate(readDefectsHead)
        if (PAIRS) {
          table([], { head, contrast: await page.evaluate(readDefectContrast) })
          tableShot([], { table: read, contrast: await page.evaluate(readDefectContrast) })
        }
        clean(`K12 ${size.width}`)
        expect(head.verbs, 'the head draws its verbs').toBeGreaterThan(1)
        expect.soft(head.overlap, `K12 ${size.width}: a verb of the head lies over another or the live dot`).toEqual([])
        expect(head.help, `K12 ${size.width}: the keyboard help is drawn under a finger`).toBe(0)
        expect(opened, `K12 ${size.width}: ? opens the keyboard help`).toBe(true)
        expect(read.rows, 'the table draws its rows').toBeGreaterThan(0)
        expect.soft(read.off, `K12 ${size.width}: a Status cell off its title's line`).toEqual([])
      })
    }
  })
}

/** the quiet line's own condition: it shows a change for 6 s, and while it
 *  shows its link's band reached the last row of Change state. The page is
 *  read INSIDE the condition, before the line is waited out elsewhere */
test.describe('the defect page while the quiet line shows, at 1024 with touch', () => {
  test.use({ viewport: WIDE_SIZES[0], hasTouch: true, isMobile: true })

  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`K1 @pair w-defect-line ${theme} 1024: Change state answers 44 while the updated line's link wears its band`, async ({ page, clean }) => {
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      await visit(page, RUNVIEW_DEFECT(), page.getByTestId('defect-title'))
      await coarse(page)
      const line = page.locator('.dv-updated')
      await expect(line, 'the quiet line shows on load').toBeVisible({ timeout: 5_000 })
      const table = await keep(page, `w-defect-line-${theme}-1024`)
      const read = (await page.evaluate(readControls, { sel: CONTROLS, scope: '.dactions', owed: [], pins: [] })).filter((r) => r.name.startsWith('summary'))
      if (PAIRS) table(read, { contrast: await page.evaluate(readDefectContrast) })
      await expect(line, 'the line still shows while the row is read').toBeVisible()
      clean('K1 line 1024')
      if (theme === 'dark') return
      expect(read.length, 'the action row draws Change state').toBeGreaterThan(0)
      expect.soft(read.filter((r) => short(r)).map(told), 'K1 1024: Change state under the floor while the updated line shows').toEqual([])
    })
  }
})

for (const size of [WIDE_SIZES[0], WIDE_SIZES[2]]) {
  test.describe(`the defect page's tabs at ${size.width} with touch`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const mini of [false, true]) {
      for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
        test(`K1 @pair ${mini ? 'w-defect-mini' : 'w-defect'} tabs ${theme} ${size.width}: the strip lets its tabs answer 44, the quiet line gone`, async ({ page, clean }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await pinClock(page)
          await openDefectPage(page, mini)
          await coarse(page)
          await quietLineGone(page)
          const table = await keep(page, `k1-tabs${mini ? '-mini' : ''}-${theme}-${size.width}`)
          const tabs = (await page.evaluate(readControls, { sel: CONTROLS, scope: '.dtabs-row', owed: [], pins: [] })).filter((r) => r.name.startsWith('button.tab'))
          if (PAIRS) table(tabs, { contrast: await page.evaluate(readDefectContrast) })
          clean(`K1 tabs ${size.width}`)
          if (theme === 'dark') return
          expect(tabs.length, 'the strip draws its tabs').toBeGreaterThan(3)
          expect.soft(tabs.filter((r) => short(r)).map(told), `K1 ${size.width}: a tab under the floor, the quiet line gone`).toEqual([])
        })
      }
    }
  })
}

/** ten runs on the wire: the picker draws up to ten dots and the seeded
 *  defect has three, on one line. The feed keeps its own runs as the newest
 *  (the default pair and the vs verb read them) and is padded with older ones */
async function stageTenRuns(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/projects\/runview\/defects\/[^/]+\/timeline(\?|$)/, async (route) => {
    const res = await route.fetch()
    const body = (await res.json()) as { data: { at: number }[] }
    const oldest = Math.min(...body.data.map((t) => t.at))
    const staged = Array.from({ length: 10 - body.data.length }, (_, i) => ({
      testrunId: `run_01J0000000000000000000STG${i}`,
      runTitle: `staged run ${i + 1}`,
      branch: 'main',
      at: oldest - (i + 1) * 3_600_000,
      occurrences: i % 3 === 0 ? 1 : 0,
      evidence: i % 3 === 1,
    }))
    await route.fulfill({ response: res, json: { ...body, data: [...body.data, ...staged] } })
  })
}

/** runs in the page: the picker's dots, the lines they stand on and the room
 *  between one line's boxes and the next's */
function readDotLines(): { dots: number; lines: number; between: number[] } {
  const boxes = [...document.querySelectorAll('.cpick-dot')].map((e) => e.getBoundingClientRect())
  const tops = [...new Set(boxes.map((r) => Math.round(r.top)))].sort((a, b) => a - b)
  return { dots: boxes.length, lines: tops.length, between: tops.slice(1).map((t, i) => Math.round(t - tops[i]! - boxes[0]!.height)) }
}

/** J1 and J2 over one region of the screen */
async function expectFloors(page: Page, scope: string, tag: string): Promise<void> {
  const readings = await page.evaluate(readControls, { sel: CONTROLS, scope, owed: [], pins: [] })
  const live = readings.filter((r) => !r.exempt)
  expect(live.length, `${tag}: ${scope} draws controls`).toBeGreaterThan(0)
  expect.soft(live.filter((r) => short(r)).map(told), `J1 ${tag}: under the floor`).toEqual([])
  expect.soft(live.filter((r) => r.stolen).map((r) => `${r.name}: ${r.stolen} of 25 points answer ${r.by}`), `J2 ${tag}: a neighbour takes a point of the paint`).toEqual([])
}

/** THE PICKER WITH TEN RUNS: 440 px of dots do not fit the 1024 pane, so they
 *  wrap, 22 px between the lines. Below 1024 there is no way to the picker:
 *  the defect's sheet is a modal layer, under which Shift+C yields, and it
 *  draws no caret */
test.describe('the compare picker with ten runs at 1024 with touch', () => {
  test.use({ viewport: WIDE_SIZES[0], hasTouch: true, isMobile: true })

  for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
    test(`K1 @pair w-defect-picker-wrap ${theme} 1024: ten dots wrap 22 px between lines, every control answers 44`, async ({ page, clean }) => {
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await pinClock(page)
      await stageTenRuns(page)
      await openPickerPage(page, false)
      await coarse(page)
      const table = await keep(page, `w-defect-picker-wrap-${theme}-1024`)
      const lines = await page.evaluate(readDotLines)
      const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '.cpick', owed: [], pins: [] })
      if (PAIRS) table(readings, { lines, contrast: await page.evaluate(readDefectContrast) })
      clean('picker wrap 1024')
      if (theme === 'dark') return
      expect(lines.dots, 'the picker draws ten dots').toBe(10)
      expect.soft(lines.lines, 'K1 1024: the ten dots stand on two lines or more').toBeGreaterThanOrEqual(2)
      expect.soft(lines.between.filter((g) => g !== 22), 'K1 1024: the room between two lines of dots is 22 px').toEqual([])
      await expectFloors(page, '.cpick', 'picker 1024')
    })
  }
})

/** BELOW 1024 the lot's pointer-gated rules reach the defect's sheet too: the
 *  sheet's head and tabs, its Provenance, and the list (which the lot's
 *  wide-only rules do not reach) */
for (const size of WIDTHS) {
  test.describe(`the defect sheet at ${size.width} with touch`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`K1 @pair w-defect-sheet ${theme} ${size.width}: the sheet's tabs answer 44`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await visit(page, RUNVIEW_DEFECT(), page.getByTestId('defect-title'))
        await quietLineGone(page)
        await coarse(page)
        const table = await keep(page, `w-defect-sheet-${theme}-${size.width}`)
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '.dtabs-row', owed: [], pins: [] })
        if (PAIRS) table(readings, { contrast: await page.evaluate(readDefectContrast) })
        clean(`sheet ${size.width}`)
        if (theme === 'dark') return
        const tabs = readings.filter((r) => r.name.startsWith('button.tab'))
        expect(tabs.length, 'the strip draws its tabs (three and More at 390)').toBeGreaterThan(2)
        expect.soft(tabs.filter((r) => r.hitH < 44).map(told), `K1 ${size.width}: a tab under the floor`).toEqual([])
      })

      test(`K1 @pair w-defects-narrow ${theme} ${size.width}: the list at the narrow tier, for the eye`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await visit(page, `${RUNVIEW}/defects`, page.getByTestId('registry-sort'))
        await coarse(page)
        const table = await keep(page, `w-defects-narrow-${theme}-${size.width}`)
        if (PAIRS) table([], { contrast: await page.evaluate(readDefectContrast) })
        clean(`list ${size.width}`)
      })
    }
  })
}

for (const size of [...WIDTHS, WIDE_SIZES[0]]) {
  test.describe(`the defect's Provenance at ${size.width} with touch`, () => {
    test.use({ viewport: size, hasTouch: true, isMobile: true })

    for (const theme of PAIRS ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`K1 @pair w-defect-prov ${theme} ${size.width}: Provenance's links answer 44`, async ({ page, clean }) => {
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
        await pinClock(page)
        await visit(page, RUNVIEW_DEFECT(), page.getByTestId('defect-title'))
        await quietLineGone(page)
        const section = page.getByTestId('overview-provenance')
        await expect(section.locator('.ov-case').first(), 'Provenance names its test').toBeVisible()
        await section.evaluate((el) => el.scrollIntoView({ block: 'center' }))
        await settle(page, 300)
        await coarse(page)
        const table = await keep(page, `w-defect-prov-${theme}-${size.width}`)
        const readings = await page.evaluate(readControls, { sel: CONTROLS, scope: '[data-testid="overview-provenance"]', owed: [], pins: [] })
        if (PAIRS) table(readings, { contrast: await page.evaluate(readDefectContrast) })
        clean(`provenance ${size.width}`)
        if (theme === 'dark') return
        await expectFloors(page, '[data-testid="overview-provenance"]', `provenance ${size.width}`)
      })
    }
  })
}

test.describe('the Defects table at 1024, the taps in the bands', () => {
  test.use({ viewport: { width: 1024, height: 768 }, hasTouch: true, isMobile: true })

  test('K5 1024: a tap in the band selects a row by its checkbox, opens it by its title and sorts by a head', async ({ page, clean }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openTablePage(page, false)
    await coarse(page)
    const table = page.getByTestId('registry-table')
    const input = table.locator('tbody input.checkbox').first()
    // 1 px inside the left edge of a 44-wide target, level with the box: the
    // label's box is the target (20 wide today, 44 under the lot), the 13px
    // box its paint
    const p = await input.evaluate((el) => {
      const i = el.getBoundingClientRect()
      return { x: Math.round(i.left + i.width / 2) - 21, y: Math.round(i.top + i.height / 2), left: i.left, right: i.right }
    })
    expect(p.x >= p.left && p.x <= p.right, 'the point lies outside the checkbox\'s paint').toBe(false)
    await page.touchscreen.tap(p.x, p.y)
    await expect(input, 'a tap 1 px inside the 44-wide target selects the row').toBeChecked()
    const title = table.locator('tbody .dopen').nth(1)
    await tapBand(page, title)
    await expect(page.getByTestId('defect-title'), 'the title\'s band opens its row').toBeVisible()
    await expect(page.locator('[data-testid="registry-table"]'), 'a selection leaves the table for the split').toHaveCount(0)
    // back to the table; the sort head's band is the head cell's room
    await openTablePage(page, false)
    // the head the table sorts by now: its band flips the direction
    const th = table.locator('th[aria-sort]').first()
    expect(await th.count(), 'the table sorts by one of its heads').toBe(1)
    const before = await th.getAttribute('aria-sort')
    await tapBand(page, th.locator('button.th-sort'))
    await expect(th).not.toHaveAttribute('aria-sort', before!)
    clean('K5 1024')
  })
})

/** runs in the page: the boxes of the lot's controls and lines (a text
 *  control's width is the font's, so the height alone), and any band,
 *  the right bar's own pseudo included */
function readDefectBoxes(): { boxes: string[]; bands: string[] } {
  const sel = '.rp-rightbar, .rp-iconbtn, .rl-iconbtn, .rl-refresh, .tor-pane-header-verb, .tor-pane-header-top, .ov-table, .reg thead tr, .reg tbody tr, .reg th, .reg td > label, .th-sort, .dopen, .verb, .dstate-in, .crumb-back, .dhead-toprow, .dtitle-row, .dtitle-rename, .dhead-info, .info-link, .dactions, .menu-btn, .compare-link, .compare-caret, .ov-case, .ov-link.ov-mono, .cpick, .cpick-head, .cpick-x, .cpick-dots, .cpick-dot, .cpick-verbs, .cpick-verbs .btn, .cpick-all'
  const boxes = new Set<string>()
  const bands = new Set<string>()
  for (const el of document.querySelectorAll<HTMLElement>(sel)) {
    if (!el.checkVisibility()) continue
    const r = el.getBoundingClientRect()
    const cls = [...el.classList].filter((c) => !/^(num|on|active)$/.test(c))[0] ?? el.tagName.toLowerCase()
    const fixed = el.matches('.rp-iconbtn, .rl-iconbtn, .rl-refresh, .dtitle-rename, .compare-caret, .cpick-x, .cpick-dot')
    boxes.add(`${cls} ${fixed ? `${Math.round(r.width)}x` : ''}${Math.round(r.height * 2) / 2}`)
    const b = getComputedStyle(el, '::before')
    if (b.content !== 'none' && b.position === 'absolute' && b.height === '44px') bands.add(cls)
  }
  // the lot's classes on any wearer: a band under a fine pointer is a finding
  for (const el of document.querySelectorAll<HTMLElement>('.rp-iconbtn, .rl-iconbtn, .ov-table, .th-sort, .dopen, .verb, .crumb-back, .menu-btn, .compare-caret, .ov-case, .cpick-x, .cpick-dot, .cpick .btn, .cpick-all, .dtitle-rename, .info-link')) {
    const b = getComputedStyle(el, '::before')
    if (b.content !== 'none' && b.position === 'absolute' && b.height === '44px') bands.add(`${[...el.classList][0] ?? el.tagName.toLowerCase()}`)
  }
  return { boxes: [...boxes].sort(), bands: [...bands].sort() }
}

/** read at `45b6920d` with a mouse at 1440: a change of one is a box a mouse
 *  sees move */
const DEFECT_BOXES_AT_1440: Record<string, string[]> = {
  'w-defects': ["dopen 51", "dopen 52", "ov-table 24", "rl-iconbtn 32x32", "rl-refresh 32x32", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defects-mini': ["dopen 51", "dopen 52", "ov-table 24", "rl-iconbtn 32x32", "rl-refresh 32x32", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defects-table': ["dopen 19", "dstate-in 12", "rl-iconbtn 32x32", "rl-refresh 32x32", "th 35", "th-sort 19.5", "tor-hit 19", "tor-list-row 34", "tor-list-row 37", "tor-pane-header-top 44", "tor-pane-header-verb 28", "tr 35", "verb 24"],
  'w-defects-table-mini': ["dopen 19", "dstate-in 12", "rl-iconbtn 32x32", "rl-refresh 32x32", "th 35", "th-sort 19.5", "tor-hit 19", "tor-list-row 34", "tor-list-row 37", "tor-pane-header-top 44", "tor-pane-header-verb 28", "tr 35", "verb 24"],
  'w-defect': ["btn 25x28", "btn 28", "crumb-back 23", "dactions 28", "dhead-toprow 21", "dopen 51", "dopen 52", "dtitle-rename 26x26", "dtitle-row 26", "info-link 19", "ov-link 18", "ov-link 21", "rl-iconbtn 32x32", "rl-refresh 32x32", "rp-iconbtn 30x30", "rp-rightbar 40", "tor-meta 22", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defect-mini': ["btn 25x28", "btn 28", "crumb-back 23", "dactions 28", "dhead-toprow 21", "dopen 51", "dopen 52", "dtitle-rename 26x26", "dtitle-row 26", "info-link 19", "ov-link 18", "ov-link 21", "rl-iconbtn 32x32", "rl-refresh 32x32", "rp-iconbtn 30x30", "rp-rightbar 40", "tor-meta 22", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defect-picker': ["btn 25x28", "btn 28", "cpick 205", "cpick-all 21", "cpick-dot 22x22", "cpick-dots 22", "cpick-head 25", "cpick-verbs 28", "cpick-x 24x24", "crumb-back 23", "dactions 28", "dhead-toprow 21", "dopen 51", "dopen 52", "dtitle-rename 26x26", "dtitle-row 26", "info-link 19", "ov-link 18", "ov-link 21", "rl-iconbtn 32x32", "rl-refresh 32x32", "rp-iconbtn 30x30", "rp-rightbar 40", "tor-meta 22", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defect-picker-mini': ["btn 25x28", "btn 28", "cpick 205", "cpick-all 21", "cpick-dot 22x22", "cpick-dots 22", "cpick-head 25", "cpick-verbs 28", "cpick-x 24x24", "crumb-back 23", "dactions 28", "dhead-toprow 21", "dopen 51", "dopen 52", "dtitle-rename 26x26", "dtitle-row 26", "info-link 19", "ov-link 18", "ov-link 21", "rl-iconbtn 32x32", "rl-refresh 32x32", "rp-iconbtn 30x30", "rp-rightbar 40", "tor-meta 22", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defect-cases': ["btn 25x28", "btn 28", "crumb-back 23", "dactions 28", "dhead-toprow 21", "dopen 51", "dopen 52", "dtitle-rename 26x26", "dtitle-row 26", "info-link 19", "rl-iconbtn 32x32", "rl-refresh 32x32", "rp-iconbtn 30x30", "rp-rightbar 40", "tor-meta 22", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-defect-cases-mini': ["btn 25x28", "btn 28", "crumb-back 23", "dactions 28", "dhead-toprow 21", "dopen 51", "dopen 52", "dtitle-rename 26x26", "dtitle-row 26", "info-link 19", "rl-iconbtn 32x32", "rl-refresh 32x32", "rp-iconbtn 30x30", "rp-rightbar 40", "tor-meta 22", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-report': ["rp-iconbtn 30x30", "rp-rightbar 40", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-report-mini': ["rp-iconbtn 30x30", "rp-rightbar 40", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-testcases': ["rp-iconbtn 30x30", "rp-rightbar 40", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
  'w-testcases-mini': ["rp-iconbtn 30x30", "rp-rightbar 40", "tor-pane-header-top 44", "tor-pane-header-verb 28"],
}

test.describe('the wide defect pages, a mouse at 1440', () => {
  test('D1 @pair wide 1440: no band is drawn and no box differs', async ({ page, clean }) => {
    test.setTimeout(300_000)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await pinClock(page)
    const read: Record<string, string[]> = {}
    const bands: string[] = []
    const views = WIDE_VIEWS.filter((v) => !v.scope || v.name.startsWith('w-testcases'))
    for (const view of views) {
      await page.unrouteAll({ behavior: 'wait' })
      await view.open(page)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the pointer is fine').toBe(true)
      const table = await keep(page, `d1-${view.name}-1440`)
      const found = await page.evaluate(readDefectBoxes)
      read[view.name] = found.boxes
      bands.push(...found.bands.map((b) => `${view.name}: ${b}`))
      if (PAIRS) table([], { contrast: await page.evaluate(readDefectContrast) })
    }
    if (DUMP) appendFileSync(DUMP, JSON.stringify({ d1wide: read }) + '\n')
    expect.soft(bands, 'a 44 px band under a fine pointer').toEqual([])
    expect.soft(read, 'a box that moved under a mouse').toEqual(DEFECT_BOXES_AT_1440)
    clean('D1 wide')
  })
})
