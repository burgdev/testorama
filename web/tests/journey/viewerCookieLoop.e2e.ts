/**
 * THE LOOP'S OWN CELL (openspec fix-report-viewer-session-cookie,
 * design §6): a server that REFUSES the mount while /api/v1/me answers
 * 200 — the session is valid, the page's report fetch answers 401 —
 * and the reader sees the refused-session state, NOT a second
 * automatic redirect through the login door.
 *
 * THE FIXTURE (the design's shape): the page loads arrive through the
 * provider's return — /login?sso=ok — with the server's halves staged
 * exactly where a refusing server would break: the SSO session claim
 * answers (the cookie the provider landed), /api/v1/me answers 200
 * (the session the server says is live), and EVERY report mount fetch
 * answers the viewer's own 401 refusal shape (with its correlation
 * id). That is the server bug the owner's loop was: the mount
 * refusing a live session. The guard must turn it into a STATE, never
 * a second full-page pass.
 *
 * THE PIN: after the landing and the router's return to the report,
 * the state renders (the exact copy, the 401's own correlation id, the
 * two actions), the address bar never leaves the report address, and
 * no document request for /login ever fires (the second automatic
 * redirect — the loop — would be exactly that). With the guard removed,
 * the shell bounces and the pass-through fires: the cell reds.
 *
 * WITHOUT THE WORLD (the seeded journey gate) the cell SKIPS, naming the
 * world and the recipe (viewerCookieWorld.ts); it runs under `just
 * journey-viewer-cookie` (ci.yaml's tier-3 tail, every push to main).
 */
import { test, expect } from './helpers'
import { viewerCookieWorld } from './viewerCookieWorld'
import type { Route } from '@playwright/test'

const CORR = 'c0ffee123456'
const REFUSAL = (id: string) => ({
  status: 401,
  contentType: 'application/json',
  body: JSON.stringify({
    status: 401, error: 'unauthorized', message: 'missing API key',
    guidance: 'send Authorization: Bearer tor_… or X-Testorama-Key: tor_…',
    correlation_id: id,
  }),
})
const ME = { data: { kind: 'user', user: { id: 'usr_1', login: 'alice', display_name: 'Alice' } } }

/** stage the refusing server (the design's fixture: the mount refuses
 *  while /api/v1/me answers 200): the session's whole /api/v1 tree
 *  works (whoami, the projects list, the run detail, the report
 *  status), the SSO claim answers (the provider's cookie landed), and
 *  EVERY report mount fetch — the SPA viewer's own data path among
 *  them — answers the viewer's 401 refusal shape with its correlation
 *  id. The events SSE answers the world's session 403 (not a 401: it
 *  must not itself bounce the shell). Playwright's most-recently-
 *  registered route wins, so the generic /api/v1 shape registers
 *  FIRST, the specific answers after it. */
async function stageTheRefusingServer(page: import('@playwright/test').Page, run: string): Promise<Route[]> {
  const refused: Route[] = []
  const json200 = (body: unknown) => ({
    status: 200, contentType: 'application/json', body: JSON.stringify(body),
  })
  const runEnvelope = {
    data: {
      id: run, externalRef: 'cookie-journey', title: 'Cookie journey run', status: 'finished',
      createdAt: 0,
      counters: { total: 2, passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, retries: 1 },
    },
  }
  // the generic /api/v1 shape (empty lists): FIRST, so the specifics win
  await page.route((url) => url.pathname.startsWith('/api/v1/'), (route) =>
    route.fulfill(json200({ data: [] })))
  // the session's live answers
  await page.route((url) => url.pathname === '/api/v1/me', (route) =>
    route.fulfill(json200(ME)))
  await page.route((url) => url.pathname.startsWith('/api/v1/auth/oidc/session'), (route) =>
    route.fulfill(json200({})))
  await page.route((url) => url.pathname.startsWith('/api/v1/auth/oidc/status'), (route) =>
    route.fulfill(json200({ configured: true, issuer: 'https://sso.example.com' })))
  await page.route((url) => url.pathname === `/api/v1/projects/demo/testruns/${run}`, (route) =>
    route.fulfill(json200(runEnvelope)))
  await page.route((url) => url.pathname === `/api/v1/projects/demo/testruns/${run}/report`, (route) =>
    route.fulfill(json200({ data: { mode: 'embedded', available: true } })))
  // the events lane's session answer: 403, not a 401 (no bounce of its own)
  await page.route((url) => url.pathname === '/api/v1/events', (route) =>
    route.fulfill({ status: 403, contentType: 'application/json', body: '{"status":403}' }))
  // THE REFUSAL: every report mount fetch (the SPA viewer's data path
  // included) answers the viewer's 401 shape with the correlation id
  await page.route((url) => url.pathname.startsWith(`/testruns/${run}/report`), (route) => {
    refused.push(route)
    return route.fulfill(REFUSAL(CORR))
  })
  return refused
}

test('the refusing mount: the state, not a second redirect', async ({ page, fetchFailures }) => {
  const { run } = viewerCookieWorld()
  const report = `/spaces/general/projects/demo/testruns/${run}/report`
  await stageTheRefusingServer(page, run)

  // THE LANDING: the provider's return, with the report in ?next= (the
  // honest shape of the loop's own cycle — the pre-return document's
  // bounce carried it here). The door's own document request (a second
  // automatic pass would fire it) is armed AFTER the landing's document
  // has committed, so the landing itself loads the real SPA (the armed
  // interception answers any later full-page pass with a blank page —
  // the staged world's pass-through would otherwise loop through the
  // real door).
  let askedForTheDoor = ''
  const armTheDoorWatch = () =>
    page.route((url) => url.pathname === '/login' && url.searchParams.get('next') === report, (route) => {
      askedForTheDoor = route.request().url()
      return route.fulfill({ status: 200, contentType: 'text/html', body: '<!doctype html><title>the door</title>' })
    })
  const landed = page.waitForLoadState('domcontentloaded')
  await page.goto(`/login?sso=ok&next=${encodeURIComponent(report)}`)
  await landed
  await armTheDoorWatch()
  // the claim + the whoami + the return to the report; the mount
  // fetches answer the staged 401s (the server that refuses)
  await page.waitForURL((u) => u.pathname.startsWith('/spaces/'), { timeout: 15_000 })

  // THE STATE: the exact copy, the 401's OWN correlation id, two actions
  const state = page.getByTestId('rp-refused-session')
  await expect(state, 'the refused-session state renders').toBeVisible({ timeout: 15_000 })
  await expect(state).toContainText('Signed in, but this page refused your session')
  await expect(state).toContainText('This looks like a server fault. Retry re-checks your session once; sign out and back in if it persists. Quote the correlation id when reporting this.')
  await expect(state).toContainText(`Correlation id ${CORR}`)
  await expect(state).not.toContainText('API key')
  await expect(page.getByTestId('rp-refused-signout'), 'the Sign out action').toBeVisible()

  // NO SECOND REDIRECT: the address bar holds the report address and
  // the door's document was never requested (the guard removed, the
  // shell would bounce and the pass-through would fire it)
  await page.waitForTimeout(1500)
  expect(askedForTheDoor, 'no second automatic pass through the login door — the loop cannot form').toBe('')
  expect(page.url()).toContain(`/testruns/${run}/report`)

  // RETRY: the probe runs once, the page's failed loads re-run, and a
  // further 401 with a live session RE-SHOWS the state (never a
  // redirect)
  await page.getByTestId('rp-refused-session').getByRole('button', { name: 'Retry' }).click()
  await expect(state, 'a further 401 with a live session re-shows the state').toBeVisible({ timeout: 15_000 })
  expect(askedForTheDoor, 'Retry never redirects').toBe('')
  expect(page.url()).toContain(`/testruns/${run}/report`)

  // the staged 401s are the only failures (the mount refusals the
  // fixture IS); nothing else failed
  const staged = fetchFailures.filter((f) => f.includes(`/testruns/${run}/report`))
  expect(staged.length, 'the guard recorded the staged mount refusals').toBeGreaterThan(0)
  for (const entry of staged) expect(entry).toMatch(/^401 GET .*\/testruns\//)
  // the staged events 403 (the world's session answer, no bounce of its
  // own) is the only other answer: nothing else failed
  expect(
    fetchFailures.filter((f) => !staged.includes(f) && !/^403 GET \S+\/api\/v1\/events\?topics=/.test(f)),
    'nothing but the staged refusals and the events answer failed',
  ).toEqual([])
})
