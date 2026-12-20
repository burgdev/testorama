/**
 * The login door keeps ?next= through the boot-order 401 (openspec
 * fix-login-door-next-lost): the journey — the product's handler LIVE
 * (no mute), in a real browser, on the built product.
 *
 * THE WINDOW. A hard load of a deep link: the router's current route is
 * its START location until the FIRST navigation settles — after the
 * route chunk's import. The shell mounts before that and probes
 * /api/v1/me at once. Here the chunk is HELD (page.route keeps the
 * report view's module unanswered) and the whoami probe answers 401
 * (staged: the journey server is auth=none), so the 401 lands inside
 * the window on every run. The bounce must land on the login door WITH
 * the deep link in ?next=; the cure reverted lands on the bare door.
 *
 * Two doors, one law: with single sign-on OFF (the journey server's
 * own) the bounce is the SPA's login route and the address bar is the
 * evidence; with single sign-on ON (staged configured) the bounce is the
 * guard's full-page pass-through, and the door's document request is the
 * evidence (it is answered with a blank page so the staged world's own
 * loop — configured against an auth=none server — never starts).
 */
import { test, expect } from './helpers'
import type { Page, Route } from '@playwright/test'

/** THE DEEP LINK names a project the server does not know, on purpose:
 *  the server heals a KNOWN project's non-canonical shape with a 301
 *  BEFORE the SPA loads (middleware_orgurl.go serveProjectURL — flat is
 *  canonical on a no-spaces org, so the seeded journey server answers
 *  `/spaces/general/projects/demo/…` with a 301 to `/projects/demo/…`),
 *  and the bar would then hold the healed flat form — whose first
 *  navigation is the flat-URL redirect resolver's chunk, not the report
 *  view's, so the held chunk would not be the one in flight. An unknown
 *  project's deep path is served as-is ("deep links stay id-stable"), so
 *  the bar holds THIS address verbatim on every server, seeded or not,
 *  and the pin reads it literally. */
const DEEP = '/spaces/general/projects/ghost/testruns/RUN-01ABCDEF/report?show=hidden'

/** the door's address, read the way the product reads it after sign-in
 *  (LoginView: `route.query.next`): the pathname is the door's, the
 *  query's next is the deep link, whole. The query's SPELLING is the
 *  writer's — the SPA route's and the full-page door's differ — never
 *  the pin's. */
function doorWith(address: string): { at: string; next: string | null } {
  const u = new URL(address)
  return { at: u.pathname, next: u.searchParams.get('next') }
}

const refused = (message: string) => ({ status: 401, contentType: 'application/json', body: JSON.stringify({ status: 401, error: 'unauthorized', message }) })
const onWhoami = (url: URL) => url.pathname === '/api/v1/me'

/** hold a route view's chunk: the router's first navigation waits on it
 *  (the report view for the deep link, the login view for the door's own
 *  address) */
async function holdTheRouteChunk(page: Page, view: 'TestRunReportView' | 'LoginView' = 'TestRunReportView'): Promise<Route[]> {
  const held: Route[] = []
  await page.route(new RegExp(`/assets/${view}-[^/]+\\.js$`), (route) => {
    held.push(route)
  })
  return held
}

/** the whoami probe answers 401: the credential died between visits */
async function stageTheDeadCredential(page: Page): Promise<void> {
  await page.route((url) => url.pathname === '/api/v1/me', (route) => route.fulfill(refused('login required')))
}

/** the hard load: the document, then the 401 inside the window */
async function hardLoadIntoTheWindow(page: Page, address = DEEP): Promise<void> {
  const whoami = page.waitForResponse((r) => onWhoami(new URL(r.url())) && r.request().method() === 'GET')
  await page.goto(address, { waitUntil: 'commit' })
  const answer = await whoami
  expect(answer.status(), 'the whoami probe answered inside the window').toBe(401)
}

const CALLBACK = '/login?sso=err&reason=no-account'
const NO_ACCOUNT = 'No Testorama account is available for your single sign-on identity. Ask an admin.'

test('the boot-order 401: the deep link rides in ?next= to the door (single sign-on off)', async ({ page, fetchFailures }) => {
  const held = await holdTheRouteChunk(page)
  await stageTheDeadCredential(page)
  await hardLoadIntoTheWindow(page)
  await page.waitForURL((u) => u.pathname === '/login')
  // the chunk is STILL held: the bounce never waited for it. Its request
  // is awaited (the preload helper loads the view's CSS first, so the JS
  // chunk's request can reach the interception a beat after the bare
  // bounce lands) — then it is still held, never answered
  await expect.poll(() => held.length, 'the report view\'s chunk was requested and is still held').toBeGreaterThan(0)
  expect(doorWith(page.url()), 'the landing: the door with the deep link').toEqual({ at: '/login', next: DEEP })
  // the SPA's own door rendered under the address (on this auth=none
  // server the door is the plane-off notice, not the form)
  await expect(page.getByRole('heading', { name: 'Sign in' }), 'the door, under the address').toBeVisible()
  expect(doorWith(page.url()), 'the address bar holds the door with the deep link').toEqual({ at: '/login', next: DEEP })
  for (const route of held) await route.continue().catch(() => undefined)
  await page.unrouteAll({ behavior: 'wait' })
  // the staged 401s (the shell's probe and the login view's own) are the only failures
  const staged = fetchFailures.filter((f) => f.includes('/api/v1/me'))
  expect(staged.length, 'the guard recorded the staged 401').toBeGreaterThan(0)
  for (const entry of staged) expect(entry, 'the record names the 401').toMatch(/^401 GET .*\/api\/v1\/me$/)
  expect(fetchFailures.filter((f) => !f.includes('/api/v1/me')), 'nothing else failed').toEqual([])
  fetchFailures.length = 0
})

test('the boot-order 401: the deep link rides in ?next= through the full-page door (single sign-on on)', async ({ page, fetchFailures }) => {
  const held = await holdTheRouteChunk(page)
  await stageTheDeadCredential(page)
  // single sign-on configured (staged): the door is the guard's full-page pass-through
  await page.route((url) => url.pathname === '/api/v1/auth/oidc/status', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ configured: true, issuer: 'https://sso.example.com' }) }),
  )
  // the door's document: answered blank, so the pass-through is the END of the walk
  // (the staged world would send the door through itself: configured against an auth=none server)
  let doorDocument = ''
  await page.route((url) => url.pathname === '/login', (route) => {
    doorDocument = route.request().url()
    return route.fulfill({ status: 200, contentType: 'text/html', body: '<!doctype html><title>the door</title>' })
  })
  await hardLoadIntoTheWindow(page)
  await expect.poll(() => doorDocument, 'the pass-through reached the door').not.toBe('')
  expect(doorWith(doorDocument), 'the door\'s address: the deep link rides').toEqual({ at: '/login', next: DEEP })
  for (const route of held) await route.continue().catch(() => undefined)
  // the staged 401 is the only failure
  const staged = fetchFailures.filter((f) => f.includes('/api/v1/me'))
  expect(staged.length).toBeGreaterThan(0)
  for (const entry of staged) expect(entry).toMatch(/^401 GET .*\/api\/v1\/me$/)
  expect(fetchFailures.filter((f) => !f.includes('/api/v1/me'))).toEqual([])
  fetchFailures.length = 0
})

test("the boot-order 401 on the door's own address: the callback landing is never bounced — its reason renders", async ({ page, fetchFailures }) => {
  // the login view's chunk is held: the first navigation to the door's own
  // address is still in flight when the 401 answers
  const held = await holdTheRouteChunk(page, 'LoginView')
  await stageTheDeadCredential(page)
  // the callback landing's world (the error-copy journey's login-door
  // cells): the sessions probe refused, single sign-on configured — so the
  // view reads its reason — and the door's document answered blank: the
  // staged world's own loop (configured against an auth=none server)
  // never starts, a bounce shows as the document request alone
  await page.route((url) => url.pathname === '/api/v1/auth/sessions', (route) => route.fulfill(refused('unauthorized')))
  await page.route((url) => url.pathname === '/api/v1/auth/oidc/status', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ configured: true, issuer: 'https://sso.example.com' }) }),
  )
  let doorDocument = ''
  const answerTheDoorBlank = () =>
    page.route((url) => url.pathname === '/login', (route) => {
      doorDocument = route.request().url()
      return route.fulfill({ status: 200, contentType: 'text/html', body: '<!doctype html><title>the door</title>' })
    })
  // the document IS a /login address here: the door's interception is
  // armed once the document has committed, before the shell's probe answers
  const whoami = page.waitForResponse((r) => onWhoami(new URL(r.url())) && r.request().method() === 'GET')
  await page.goto(CALLBACK, { waitUntil: 'commit' })
  await answerTheDoorBlank()
  expect((await whoami).status(), 'the whoami probe answered inside the window').toBe(401)
  await page.waitForLoadState('domcontentloaded')
  // the window: the shell is up (its probe answered) while the view's
  // chunk is still held
  expect(held.length, 'the login view\'s chunk was requested and is still held').toBeGreaterThan(0)
  for (const route of held) await route.continue().catch(() => undefined)
  // the chunk lands: the view renders its reason UNDER the callback
  // landing's address (the sentence is the view's own) and nothing ever
  // reached the door — on the defect the bounce sends the page to the
  // door instead, and the reason never renders
  await expect(page.getByTestId('login-sso-error'), 'the no-account sentence').toHaveText(NO_ACCOUNT)
  expect(doorDocument, 'nothing was sent to the door').toBe('')
  expect(page.url(), 'the address bar keeps the callback landing').toBe(new URL(CALLBACK, page.url()).href)
  // the staged 401s (the shell's whoami probe and the view's own probes:
  // whoami again, the sessions probe) are the only failures
  const staged = fetchFailures.filter((f) => /^401 GET \S+\/api\/v1\/(me|auth\/sessions)$/.test(f))
  expect(staged.length, 'the guard recorded the staged 401s').toBeGreaterThan(0)
  expect(fetchFailures.filter((f) => !staged.includes(f)), 'nothing else failed').toEqual([])
  fetchFailures.length = 0
})
