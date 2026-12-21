/**
 * THE OWNER'S END-TO-END CELL (openspec fix-report-viewer-session-cookie,
 * the P0 report's own ask; design §6 "the journey cell"): log in by
 * password; log in by OIDC through the loopback IdP fixture; then open
 * a run's report, its data paths and an attachment with ONLY the
 * __Host-session cookie: 200 on every mount, the iframe assets
 * included.
 *
 * The world: the HAND-RUN recipe (web/tests/journey/viewer-cookie-recipe.sh)
 * — the seeded journey recipe refuses this clone (its install guard
 * refuses the shared symlinked node_modules, and its server is
 * auth=none with no issuer) — boots the tree's own server on 9221 in
 * auth=keys mode with the loopback IdP stub (idp-stub.mjs, 9222) as
 * the configured issuer, seeds the project, the viewer users and one
 * finished run with a retry and a PNG attachment, and writes the
 * world's facts (the run id, the attachment hash, a result id) to
 * .journey-viewer/world.json, which this cell reads (the storedZip
 * precedent: the recipe states its world).
 *
 * The loop's shape, pinned END TO END: the password lane lands the
 * httpOnly cookie through the SPA's real form; the OIDC lane walks the
 * REAL round trip (/login → the server's 302 into the stub's authorize
 * → the auto-authenticated user → the callback → the cookie →
 * /login?sso=ok → the claim); both lanes then open the SERVER mount
 * (the vendored viewer's document), a synthesized data path and the
 * attachment by hash with the cookie alone — 200 every time. With the
 * viewer's cookie lane removed (the owner's 401), every mount leg
 * answers 401 and the cell reds.
 */
import { test, expect, appReady } from './helpers'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Page } from '@playwright/test'

const PASSWORD_USER = { login: 'cookie.browser', password: 'correct-horse-1' }

/** the world the recipe stated: the run, the attachment hash, a result */
function world(): { run: string; hash: string; result: string } {
  const facts = JSON.parse(
    readFileSync(join(process.cwd(), '..', '.journey-viewer', 'world.json'), 'utf8'),
  ) as { run: string; hash: string; result: string }
  expect(facts.run, 'the recipe must have seeded the world (viewer-cookie-recipe.sh serve)').toBeTruthy()
  return facts
}

/** log in through the SPA's real password form (the local hatch: the
 *  plain door would redirect into OIDC — the password lane needs the
 *  form) */
async function passwordLogin(page: Page): Promise<void> {
  await page.goto('/login?local=1')
  await page.getByLabel('Login').fill(PASSWORD_USER.login)
  await page.getByLabel('Password').fill(PASSWORD_USER.password)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await appReady(page)
}

/** THE OIDC ROUND TRIP: the door (a plain /login visit) 302s into the
 *  stub's authorize, the stub auto-authenticates the mapped user
 *  (alice@example.com), the callback sets the httpOnly cookie, the
 *  landing (?sso=ok) claims the session and the shell renders. */
async function oidcLogin(page: Page): Promise<void> {
  await page.goto('/login')
  // the full-page chain: the server's door → the stub → the callback →
  // the landing → the SPA. The shell's nav is the proof the session
  // lives (the sidenav at wide, the bottom bar at compact).
  await appReady(page)
  await expect(page).not.toHaveURL(/\/login/, { timeout: 15_000 })
}

/** the mounts the owner named, each opened with ONLY the cookie (the
 *  context's httpOnly credential; no header token exists to ride) */
function mountLegs(run: string, hash: string, result: string) {
  return [
    { name: 'the report document', path: `/testruns/${run}/report/awesome/` },
    { name: 'the report root (the redirect onto the trailing-slash mount)', path: `/testruns/${run}/report` },
    { name: 'a synthesized data path', path: `/testruns/${run}/report/awesome/widgets/statistic.json` },
    { name: 'the search index (the SPA viewer\'s own fetch shape)', path: `/testruns/${run}/report/awesome/widgets/default/search-index.json` },
    { name: 'the attachment by hash (the iframe asset)', path: `/testruns/${run}/report/awesome/data/attachments/${hash}` },
    { name: 'the per-result report mount (its shell)', path: `/testruns/${run}/results/${result}/report/` },
  ]
}

/** the world's own known answers, filtered and NAMED (the
 *  loginDoorNext precedent): the login door's PRE-LOGIN probes 401 on
 *  an auth=keys server (whoami x2, the sessions probe, the projects
 *  list — the anonymous door's honest answers), and this seeded
 *  world's session principals get the events lane's 403 (the /api/v1
 *  events topic admission for a session principal — pre-existing
 *  policy, untouched by this change; the seeded demo server runs
 *  auth=none so the shared journeys never see it). NOTHING under
 *  /testruns/ may fail: the mounts are the pin. */
function cleanWithTheDoorsOwnAnswers(page: import('@playwright/test').Page, fetchFailures: string[], where: string) {
  void page
  const known = fetchFailures.filter((f) =>
    /^401 GET \S+\/api\/v1\/(me|auth\/sessions|projects)$/.test(f) ||
    /^403 GET \S+\/api\/v1\/events\?topics=/.test(f))
  void known
  for (const entry of fetchFailures) {
    expect(entry, `${where}: only the world's known answers may fail — never a mount`).toMatch(
      /^401 GET \S+\/api\/v1\/(me|auth\/sessions|projects)$|^403 GET \S+\/api\/v1\/events\?topics=/)
  }
  expect(fetchFailures.filter((f) => f.includes('/testruns/')), `${where}: zero failed mount fetches`).toEqual([])
}

test('password login → every mount answers 200 with only the cookie', async ({ page, fetchFailures }) => {
  await passwordLogin(page)
  const { run, hash, result } = world()
  for (const leg of mountLegs(run, hash, result)) {
    const resp = await page.request.get(leg.path)
    expect(resp.status(), `${leg.name}: the cookie alone must read the mount (the P0's red: 401)`).toBe(200)
  }
  // the SPA's own report view renders from the mount's data (the
  // composed viewer's fetches: the search index + the run detail ride
  // the cookie)
  await page.goto(`/spaces/general/projects/demo/testruns/${run}/report`)
  await expect(page.getByTestId('testrun-report')).toBeVisible({ timeout: 15_000 })
  cleanWithTheDoorsOwnAnswers(page, fetchFailures, 'the password lane, the mounts and the report view')
})

test('OIDC login through the loopback IdP → every mount answers 200 with only the cookie', async ({ page, fetchFailures }) => {
  await oidcLogin(page)
  const { run, hash, result } = world()
  for (const leg of mountLegs(run, hash, result)) {
    const resp = await page.request.get(leg.path)
    expect(resp.status(), `${leg.name}: the cookie alone must read the mount`).toBe(200)
  }
  // the vendored viewer's document itself opens in the browser (its own
  // bundle — the iframe assets — loads under the same cookie)
  await page.goto(`/testruns/${run}/report/awesome/`)
  await expect(page.locator('body')).toBeVisible()
  cleanWithTheDoorsOwnAnswers(page, fetchFailures, 'the OIDC lane, the mounts and the vendored document')
})
