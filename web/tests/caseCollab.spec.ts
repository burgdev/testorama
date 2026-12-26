/**
 * Component tests for the case-collaboration UI slice (openspec
 * add-case-collaboration, tasks 2.1/2.2):
 * - CaseMembersPanel: owner row + assign-me (write-gated), role writes
 *   ride PUT with the 409 guidance surfaced verbatim;
 * - CaseCommentsPanel: thread order (oldest first), the honest deleted
 *   placeholder, composer gating, author-only edit affordances,
 *   attachment chips incl. the missing flag;
 * - CaseChangelogPanel: newest-first audit rows with human labels and
 *   before→after snapshot pairs;
 * - CasesView: the owner column + the one-click assign-me (stopPropagation:
 *   the row stays the primary target);
 * - CaseDetailView: the Comments/Activity tabs mount the panels (?tab=
 *   deep link);
 * - live SSE: a case.member.* frame for THIS case refetches the members
 *   panel (the real store's fan-out, not a mock).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount as mountRaw, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { Component } from 'vue'
import { drainToasts, toastsOf, waitForFact } from './helpers/stableFact'

const apiMock = vi.fn()
const apiBlobMock = vi.mocked(apiBlob)
// the client's ApiError class stays real: CaseDescriptionCard's immediate
// watch runs `err instanceof ApiError` in its catch (openspec
// fix-web-red-set, design 3: error 4), so the mocked functions ride on
// top of the original module
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api/client')>()),
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))

import CaseMembersPanel from '@/components/cases/CaseMembersPanel.vue'
import CaseCommentsPanel from '@/components/cases/CaseCommentsPanel.vue'
import { apiBlob } from '@/api/client'
import CaseChangelogPanel from '@/components/cases/CaseChangelogPanel.vue'
import CaseDetailView from '@/views/CaseDetailView.vue'

const { routeState, replaceMock } = vi.hoisted(() => ({
  routeState: {
    params: { project: 'p1', caseId: 'c1' } as Record<string, string>,
    query: {} as Record<string, string>,
  },
  replaceMock: vi.fn(),
}))
// RouterLink: the mock's stub for the ui/ primitives that render a link
// (TorDetailHeader's back link, add-ui-page-anatomy task 3.A2); the
// mounts that need its `to` stub it again by name
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: replaceMock, push: vi.fn() }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))
import type { CaseItem, CaseMemberItem, ChangelogEntry, CommentItem } from '@/api/types'

const now = Date.now()

function member(userId: string, role: string, over: Partial<CaseMemberItem> = {}): CaseMemberItem {
  return {
    caseId: 'c1',
    userId,
    role: role as CaseMemberItem['role'],
    displayName: userId === 'u-1' ? 'Alice Dev' : userId,
    login: userId === 'u-1' ? 'alice' : userId,
    addedAt: now - 1000,
    addedBy: 'anonymous',
    ...over,
  }
}

function comment(id: string, body: string, over: Partial<CommentItem> = {}): CommentItem {
  return {
    id,
    caseId: 'c1',
    author: 'user:u-1',
    authorName: 'Alice Dev',
    body,
    createdAt: now - 10_000,
    edited: false,
    deleted: false,
    attachments: [],
    ...over,
  }
}

function envelope<T>(data: T[], total = data.length): { data: T[]; page: { total: number } } {
  return { data, page: { total } }
}

type Route = { re: RegExp; resp: unknown; status?: number; method?: string }
const routes: Route[] = []
function routeApi(re: RegExp, resp: unknown, status = 200, method?: string) {
  routes.push({ re, resp, status, method })
}
function installApiRouter() {
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    const r = [...routes].reverse().find((x) => x.re.test(path) && (x.method ?? 'GET') === method)
    if (!r) throw new Error(`unexpected api call: ${method} ${path}`)
    if ((r.status ?? 200) >= 400) {
      const err = new Error('the case already has an owner') as Error & { guidance?: string }
      err.guidance = "change the existing owner's role first"
      throw err
    }
    return Promise.resolve(r.resp)
  })
}

let consoleWarn: ReturnType<typeof vi.spyOn> | null = null

/** the Pinia each test activates: the one the header's mount installs, so
 *  the mount's own instance is the one its stores are read back through */
let pinia: ReturnType<typeof createPinia>
const mountedWrappers: VueWrapper[] = []
const mount = ((comp: Parameters<typeof mountRaw>[0], opts?: Parameters<typeof mountRaw>[1]) => {
  const existing = opts?.global?.plugins ?? []
  const plugins = existing.includes(pinia) ? existing : [...existing, pinia]
  const w = mountRaw(comp, { ...opts, global: { ...opts?.global, plugins } })
  mountedWrappers.push(w)
  return w
}) as typeof mountRaw

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  apiMock.mockReset()
  installApiRouter()
  routes.length = 0
  routeState.query = {}
  routeState.params = { project: 'p1', caseId: 'c1' }
  replaceMock.mockClear()
  consoleWarn = vi.spyOn(console, 'warn').mockImplementation(() => {})
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  consoleWarn?.mockRestore()
})

// CaseMembersPanel mounts a live consumer; the store's transport would
// spin in jsdom, so the first consumer registers a dead fetcher.
import { useLiveStore } from '@/stores/live'

function armLive() {
  const live = useLiveStore(pinia)
  live.subscribe({ topics: [] }, {
    fetcher: () =>
      new Promise<Response>(() => {
        /* never resolves: no transport in tests */
      }),
  })()
  return live
}

describe('CaseMembersPanel', () => {
  it('renders the owner row and gates assign-me on write standing', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([member('u-1', 'owner'), member('u-2', 'reviewer')]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: false, myUserId: 'u-2' },
    })
    await flushPromises()
    expect(w.text()).toContain('Alice Dev')
    expect(w.find('[data-testid="assign-me"]').exists()).toBe(false) // viewer: no write
    expect(w.text()).toContain('reviewer') // static role label, no select
  })

  it('offers and performs the one-click self-assign', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([member('u-2', 'reviewer')]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, myUserId: 'u-2' },
    })
    await flushPromises()
    const btn = w.find('[data-testid="assign-me"]')
    expect(btn.exists()).toBe(true)
    routeApi(/\/members\/u-2$/, { data: member('u-2', 'owner') }, 201, 'PUT')
    routeApi(/\/testcases\/c1\/members$/, envelope([member('u-2', 'owner')]))
    await btn.trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c1/members/u-2',
      expect.objectContaining({ method: 'PUT', body: { role: 'owner' } }),
    )
    expect(toastsOf(w).at(-1)?.text).toContain('owner')
    expect(w.emitted('changed')).toBeTruthy()
  })

  it('encodes the user id in the member path (sonnet review fix)', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, myUserId: 'u 1/x' },
    })
    await flushPromises()
    routeApi(/\/members\/u%201%2Fx$/, { data: member('u 1/x', 'owner') }, 201, 'PUT')
    await w.find('[data-testid="assign-me"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c1/members/u%201%2Fx',
      expect.objectContaining({ method: 'PUT', body: { role: 'owner' } }),
    )
  })

  it('hides assign-me when I already own the case (no silent re-own)', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([member('u-1', 'owner')]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, myUserId: 'u-1' },
    })
    await flushPromises()
    expect(w.find('[data-testid="assign-me"]').exists()).toBe(false)
  })

  it('names the add-member field User id, and asks for one in the same words', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, myUserId: 'u-2' },
    })
    await flushPromises()
    const field = w.find('[data-testid="member-add-form"] input[type="text"]')
    expect(field.attributes('placeholder')).toBe('User id')
    expect(field.attributes('aria-label')).toBe('User id')
    await w.find('[data-testid="member-add-form"]').trigger('submit')
    await flushPromises()
    expect(toastsOf(w).map((t) => t.text)).toEqual(['Enter a user id'])
  })

  it('surfaces the 409 guidance verbatim on an owner race', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, myUserId: 'u-2' },
    })
    await flushPromises()
    routeApi(/\/members\/u-2$/, null, 409, 'PUT')
    await w.find('[data-testid="assign-me"]').trigger('click')
    await flushPromises()
    const toast = toastsOf(w).at(-1)
    expect(toast?.text).toContain('the case already has an owner')
    // ux-overhaul F1: failText composes the sentence (guidance
    // capitalized as its own sentence)
    expect(toast?.text).toContain("Change the existing owner's role first")
  })
})

describe('CaseCommentsPanel', () => {
  it('renders the thread oldest-first with markdown bodies and the deleted placeholder', async () => {
    armLive()
    const cOld = comment('k1', 'first **note**', { createdAt: now - 50_000 })
    const cNew = comment('k2', 'second note', { createdAt: now - 1000 })
    const cGone = comment('k3', '', {
      createdAt: now - 2000,
      deleted: true,
      deletedAt: now - 500,
      deletedBy: 'anonymous',
    })
    // server answers newest-first (order=desc); the panel reverses
    routeApi(/\/comments/, envelope([cGone, cNew, cOld]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: false, canModerate: false, myActor: '' },
    })
    await flushPromises()
    const rows = w.findAll('.crow')
    expect(rows).toHaveLength(3)
    expect(rows[0].attributes('data-comment')).toBe('k1') // oldest first
    expect(rows[2].attributes('data-comment')).toBe('k3')
    expect(rows[2].text()).toContain('deleted')
    expect(rows[2].find('[data-testid="tor-markdown"]').exists()).toBe(false)
    expect(w.text()).toContain('3')
    // read-only: no composer
    expect(w.find('[data-testid="comment-composer"]').exists()).toBe(false)
  })

  it('gates edit to the author and delete to author-or-maintainer', async () => {
    armLive()
    const mine = comment('k1', 'mine', { author: 'user:u-1' })
    const theirs = comment('k2', 'theirs', { author: 'user:u-9', authorName: 'Bob' })
    routeApi(/\/comments/, envelope([theirs, mine]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, canModerate: false, myActor: 'user:u-1' },
    })
    await flushPromises()
    const rows = w.findAll('.crow')
    expect(rows[0].findAll('.cact')).toHaveLength(2) // mine: edit + delete
    expect(rows[1].findAll('.cact')).toHaveLength(0) // theirs: no edit, no moderation
  })

  it('lets a maintainer delete (not edit) another author’s comment', async () => {
    armLive()
    const theirs = comment('k2', 'theirs', { author: 'user:u-9' })
    routeApi(/\/comments/, envelope([theirs]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, canModerate: true, myActor: 'user:u-1' },
    })
    await flushPromises()
    const acts = w.findAll('.crow')[0]!.findAll('.cact')
    expect(acts).toHaveLength(1) // delete only
    expect(acts[0]!.attributes('title')).toBe('delete')
  })

  it('posts a comment from the markdown composer (write/preview editor)', async () => {
    armLive()
    routeApi(/\/comments/, envelope([]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, canModerate: false, myActor: 'user:u-1' },
    })
    await flushPromises()
    const posted = comment('k9', 'see this')
    routeApi(/\/comments$/, { data: posted }, 201, 'POST')
    routeApi(/\/comments$/, envelope([posted]))
    await w.find('[data-testid="comment-composer-input"]').setValue('see this')
    await w.find('[data-testid="comment-post"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c1/comments',
      expect.objectContaining({
        method: 'POST',
        body: expect.objectContaining({ body: 'see this', attachments: [] }),
      }),
    )
    expect(w.find('[data-comment="k9"]').exists()).toBe(true)
    expect(w.find('[data-comment="k9"] [data-testid="tor-markdown"]').exists()).toBe(true)
  })

  it('names the composer\'s controls in sentence case: Comment, Posting… while the post is out, Attach (0/5)', async () => {
    armLive()
    routeApi(/\/comments/, envelope([]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, canModerate: false, myActor: 'user:u-1' },
    })
    await flushPromises()
    const post = w.find('[data-testid="comment-post"]')
    expect(post.text()).toBe('Comment')
    const attach = w.find('[data-testid="comment-composer-attach"]')
    expect(attach.text()).toBe('Attach (0/5)')
    expect(attach.attributes('title')).toBe('Attach up to 5 files, 4 MiB each')

    // hold the POST open: the busy word is read while the request is out
    let land!: (v: unknown) => void
    routeApi(/\/comments$/, new Promise((resolve) => (land = resolve)), 201, 'POST')
    await w.find('[data-testid="comment-composer-input"]').setValue('see this')
    await post.trigger('click')
    await flushPromises()
    expect(post.text()).toBe('Posting…')
    land({ data: comment('k9', 'see this') })
    await flushPromises()
    expect(post.text()).toBe('Comment')
  })

  it('marks attachments missing honestly (never fabricated bytes)', async () => {
    armLive()
    const c = comment('k1', 'shot', {
      attachments: [
        { name: 'gone.png', mime: 'image/png', size: 10, hash: 'a'.repeat(64), missing: true },
      ],
    })
    routeApi(/\/comments/, envelope([c]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: false, canModerate: false, myActor: '' },
    })
    await flushPromises()
    const chip = w.find('.catt')
    expect(chip.text()).toContain('gone.png')
    expect(chip.text()).toContain('missing')
    // chips are inert (the byte lane is TorMarkdown's; nothing opens here)
    expect(chip.element.querySelector('button, a')).toBeNull()
  })

  // sonnet review fix (SECURITY): an SVG attachment must NEVER reach
  // window.open — a script-bearing SVG opened top-level as a blob runs in
  // the app origin without the served attachment CSP. The AttachmentChip
  // law: images (svg included) render in the <img> context, where SVG
  // scripts never execute.
  it('renders an SVG attachment inline via <img>, never window.open', async () => {
    armLive()
    const openSpy = vi.spyOn(window, 'open').mockImplementation(() => null)
    const createUrl = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:mock-svg')
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    apiBlobMock.mockResolvedValue(new Blob(['<svg/>'], { type: 'image/svg+xml' }))
    // the body references the attachment: the renderer inlines it
    const c = comment('k1', 'look ![evil](attachment:evil.svg)', {
      attachments: [
        { name: 'evil.svg', mime: 'image/svg+xml', size: 20, hash: 'b'.repeat(64) },
      ],
    })
    routeApi(/\/comments/, envelope([c]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: false, canModerate: false, myActor: '' },
    })
    await flushPromises()
    expect(openSpy).not.toHaveBeenCalled()
    const img = w.find('img[data-att="evil.svg"]')
    expect(img.exists()).toBe(true)
    expect(img.attributes('src')).toBe('blob:mock-svg')
    expect(img.attributes('alt')).toBe('evil')
    openSpy.mockRestore()
    createUrl.mockRestore()
    vi.spyOn(URL, 'revokeObjectURL').mockRestore()
    apiBlobMock.mockReset()
  })

  it('downloads non-image attachments via an anchor, never window.open', async () => {
    armLive()
    const openSpy = vi.spyOn(window, 'open').mockImplementation(() => null)
    const createUrl = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:mock-log')
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    const anchorClick = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    apiBlobMock.mockResolvedValue(new Blob(['trace'], { type: 'text/plain' }))
    // the body references the log: the renderer hands it to the chip
    const c = comment('k1', 'see ![trace](attachment:trace.log)', {
      attachments: [
        { name: 'trace.log', mime: 'text/plain', size: 30, hash: 'c'.repeat(64) },
      ],
    })
    routeApi(/\/comments/, envelope([c]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: false, canModerate: false, myActor: '' },
    })
    await flushPromises()
    expect(openSpy).not.toHaveBeenCalled()
    const chip = w.find('.tor-md-att-download')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toContain('trace.log')
    await chip.trigger('click')
    expect(anchorClick).toHaveBeenCalledTimes(1)
    openSpy.mockRestore()
    createUrl.mockRestore()
    anchorClick.mockRestore()
    apiBlobMock.mockReset()
  })

  // sonnet review fix (NIT): the open edit box + busy row reset with the
  // case — a dangling edit must not leak onto the next case's rows.
  it('resets editing state when the case changes', async () => {
    armLive()
    const mine = comment('k1', 'mine', { author: 'user:u-1' })
    routeApi(/\/testcases\/c1\/comments$/, envelope([mine]))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, canModerate: false, myActor: 'user:u-1' },
    })
    await flushPromises()
    await w.find('.cact').trigger('click') // pencil: open the edit box
    expect(w.find('[data-testid="comment-edit-input"]').exists()).toBe(true)
    routeApi(/\/testcases\/c2\/comments$/, envelope([mine]))
    // setProps' Partial<> typing cannot see SFC prop names (the analyzer's
    // .vue resolution gap) — pass the record through the widened shape
    await (w as unknown as { setProps: (p: Record<string, unknown>) => Promise<void> }).setProps({ caseId: 'c2' })
    await flushPromises()
    expect(w.find('[data-testid="comment-edit-input"]').exists()).toBe(false)
  })
})

describe('CaseChangelogPanel', () => {
  it('renders audit rows newest-first with labels and before→after pairs', async () => {
    armLive()
    const rows: ChangelogEntry[] = [
      {
        id: 'e2',
        actor: 'user:u-2',
        action: 'case.comment.edit',
        before: { body: 'v1' },
        after: { body: 'v2' },
        createdAt: now - 100,
      },
      { id: 'e1', actor: 'anonymous', action: 'testcase.hide', before: { hidden: false }, after: { hidden: true }, createdAt: now - 200 },
    ]
    routeApi(/\/changelog/, envelope(rows))
    const w = mount(CaseChangelogPanel, { props: { project: 'p1', caseId: 'c1' } })
    await flushPromises()
    const entries = w.findAll('.lrow')
    expect(entries[0]!.text()).toContain('comment edited')
    expect(entries[0]!.text()).toContain('v1')
    expect(entries[0]!.text()).toContain('v2')
    expect(entries[1]!.text()).toContain('case hidden') // slice 3.3: field edits land too
    expect(w.text()).toContain('u-2')
  })
})

describe('the case detail header owns responsibility (task 2.2 after fix-case-view)', () => {
  function caseItem(id: string, name: string, over: Partial<CaseItem> = {}): CaseItem {
    return {
      id,
      stableKey: 'sk-' + id,
      keyKind: 'full-name-hash',
      firstSeen: now - 9999,
      runs: 3,
      flaky: false,
      muted: false,
      name,
      ...over,
    } as CaseItem
  }

  function mountDetail(item: CaseItem) {
    routeApi(/\/testcases$/, envelope([item]))
    routeApi(/\/results/, envelope([]))
    routeApi(/\/mutes/, envelope([]))
    // the runs tab's description block (add-case-descriptions-versions)
    routeApi(/\/testcases\/c1\/description$/, {
      data: {
        caseId: 'c1', description: '', pinned: false, revisionCount: 0,
      },
    })
    return mount(CaseDetailView, {
      global: { plugins: [pinia], stubs: { RouterLink: { template: '<a><slot /></a>' }, routerLink: { template: '<a><slot /></a>' } } },
    })
  }

  it('shows the owner badge; owner-less offers the header assign-me only to writers', async () => {
    armLive()
    const w = mountDetail(caseItem('c1', 'owned', { ownerId: 'u-1', ownerName: 'Alice Dev' }))
    await flushPromises()
    // the owner is a FACT on the header's meta line (add-ui-page-anatomy
    // task 3.A2: TorDetailHeader + TorMetaLine), no badge chip any more
    expect(w.find('[data-testid="tor-meta"]').text()).toContain('owner Alice Dev')
    expect(w.find('[data-testid="assign-quick"]').exists()).toBe(false) // owned: no re-own
    w.unmount()
    const w2 = mountDetail(caseItem('c2', 'free'))
    await flushPromises()
    // signed-out: no write standing, no assign verb
    expect(w2.find('[data-testid="assign-quick"]').exists()).toBe(false)
  })

  it('performs the one-click assign-me from the header', async () => {
    armLive()
    routeState.params = { project: 'p1', caseId: 'c2' }
    const auth = (await import('@/stores/auth')).useAuthStore()
    auth.profile = {
      user: { id: 'u-7', login: 'zoe', display_name: 'Zoe QA', email: 'z@x', is_admin: false, created_at: 1 },
      projects: [{ project: 'p1', roles: ['editor'], scopes: ['comments:write'], bypasses_standing_filters: true }],
    }
    auth.status = 'user'
    const w = mountDetail(caseItem('c2', 'free'))
    await flushPromises()
    const btn = w.find('[data-testid="assign-quick"]')
    expect(btn.exists()).toBe(true)
    routeApi(/\/members\/u-7$/, { data: member('u-7', 'owner') }, 201, 'PUT')
    await btn.trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c2/members/u-7',
      expect.objectContaining({ method: 'PUT', body: { role: 'owner' } }),
    )
    expect(w.find('[data-testid="tor-meta"]').text()).toContain('owner Zoe QA')
    // the stable-fact wait (openspec fix-web-red-set, design 2): the toast
    // is read through the mount's own Pinia after the PUT resolved, never
    // at an instant behind one flush
    await waitForFact('the toast store carries "You now own"', () => {
      expect(toastsOf(w).map((t) => t.text)).toEqual(expect.arrayContaining([expect.stringContaining('You now own')]))
    })
  })
})

describe('CaseDetailView collaboration tabs (task 2.1)', () => {
  it('Test runs leads with results; the description card stands on Metadata, second (improve-test-view-results-first P11)', async () => {
    const open = async (tab?: string) => {
      armLive()
      routeState.query = tab ? { tab } : {}
      routeApi(/\/testcases$/, envelope([{
        id: 'c1', stableKey: 'sk', keyKind: 'full-name-hash', firstSeen: now,
        runs: 1, flaky: false, muted: false, name: 'Case one',
      } as CaseItem]))
      routeApi(/\/results/, envelope([]))
      routeApi(/\/mutes/, envelope([]))
      routeApi(/\/testcases\/c1\/description$/, { data: { caseId: 'c1', description: 'What it covers.', pinned: false, revisionCount: 1 } })
      const w = mount(CaseDetailView, {
        global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, routerLink: { template: '<a><slot /></a>' } } },
      })
      await flushPromises()
      return w
    }
    const landing = await open()
    expect(landing.findAll('[role="tab"]').map((t) => t.attributes('data-testid'))).toEqual([
      'case-tab-runs', 'case-tab-metadata', 'case-tab-metrics', 'case-tab-comments',
      'case-tab-activity', 'case-tab-links', 'case-tab-requirements',
    ])
    expect(landing.find('[data-testid="case-tab-metadata"]').text()).toBe('Metadata')
    expect(landing.find('[data-testid="case-tab-runs"]').attributes('aria-selected')).toBe('true')
    expect(landing.find('[data-testid="case-description-card"]').exists()).toBe(false)
    const meta = await open('metadata')
    expect(meta.find('[data-testid="case-tab-metadata"]').attributes('aria-selected')).toBe('true')
    expect(meta.find('[data-testid="case-description-card"]').exists()).toBe(true)
    expect(meta.find('[data-testid="case-history"]').exists()).toBe(false)
  })

  it('deep-links ?tab=comments to the collaboration surface', async () => {
    armLive()
    routeState.query = { tab: 'comments' }
    routeApi(/\/testcases$/, envelope([{
      id: 'c1',
      stableKey: 'sk',
      keyKind: 'full-name-hash',
      firstSeen: now,
      runs: 1,
      flaky: false,
      muted: false,
      name: 'Case one',
      ownerName: 'Alice Dev',
    } as CaseItem]))
    routeApi(/\/results/, envelope([]))
    routeApi(/\/mutes/, envelope([]))
    routeApi(/\/testcases\/c1\/members$/, envelope([member('u-1', 'owner')]))
    routeApi(/\/comments/, envelope([comment('k1', 'hello')]))
    const w = mount(CaseDetailView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, routerLink: { template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    expect(w.find('[data-testid="case-collab"]').exists()).toBe(true)
    expect(w.find('[data-testid="case-members"]').exists()).toBe(true)
    expect(w.find('[data-testid="case-comments"]').exists()).toBe(true)
    expect(w.find('[data-testid="case-tab-comments"]').attributes('aria-selected')).toBe('true')
    // the owner fact rides the header's meta line (the list parity surface)
    expect(w.find('[data-testid="tor-meta"]').text()).toContain('owner Alice Dev')
  })

  it('deep-links ?tab=activity to the changelog view', async () => {
    armLive()
    routeState.query = { tab: 'activity' }
    routeApi(/\/testcases$/, envelope([{
      id: 'c1',
      stableKey: 'sk',
      keyKind: 'full-name-hash',
      firstSeen: now,
      runs: 1,
      flaky: false,
      muted: false,
      name: 'Case one',
    } as CaseItem]))
    routeApi(/\/results/, envelope([]))
    routeApi(/\/mutes/, envelope([]))
    routeApi(/\/changelog/, envelope([{ id: 'e1', actor: 'anonymous', action: 'case.comment.create', after: { commentId: 'k1' }, createdAt: now }]))
    const w = mount(CaseDetailView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, routerLink: { template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    expect(w.find('[data-testid="case-activity-tab"]').exists()).toBe(true)
    expect(w.text()).toContain('comment added')
  })
})

describe('live SSE append', () => {
  it('refetches the members panel when this case’s membership moves', async () => {
    const live = armLive()
    routeApi(/\/testcases\/c1\/members$/, envelope([]))
    const w = mount(CaseMembersPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, myUserId: 'u-2' },
    })
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(1)
    routeApi(/\/testcases\/c1\/members$/, envelope([member('u-2', 'owner')]))
    // a frame for THIS case on the project topic (the wire shape carries
    // data.project — the consumer's topic match depends on it)
    live._apply({ id: '1', event: 'case.member.added', data: { caseId: 'c1', project: 'p1' } })
    await new Promise((r) => setTimeout(r, 320)) // settle the 250ms debounce
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(2)
    expect(w.text()).toContain('u-2') // the refetched owner row rendered
  })
})

// satisfy the Component import used by typed mounts (kept minimal)
export type { Component }
