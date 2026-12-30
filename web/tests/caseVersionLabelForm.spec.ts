/**
 * CaseVersionLabelForm's autosave spec (add-ui-page-anatomy task 4.F,
 * design 10; the opus UI review of round 1, items 3 and 5). The
 * component's other cases (the qualified-key editor on both planes, the
 * client-side shape law) live in caseDescription.spec.ts, A2's file with
 * its four `cvl` lines; this file is F's.
 *
 * Item 3 (P1): the Manual switch is a change, so it persists on the
 * switch in EVERY case. A project with no stored row and no global key
 * used to show Manual and write nothing (the seeded '' equalled the
 * absent stored ''), so a reload flipped the row back to Inherit: the
 * "flips back if left unsaved" grammar design 10 retires. The switch
 * now writes the seeded value directly (as ResolutionPolicyForm's does).
 * One exception (openspec fix-version-label-scope-view): a global value
 * the reader could not read seeds nothing, so Manual writes nothing
 * until a value is picked (the lot 2 cells below keep that guard).
 *
 * Item 5 (P2): an invalid key paints its field with the house
 * invalid-border rule (`[aria-invalid='true']` → the danger border).
 * Since the anatomy's closeout (add-ui-page-anatomy task 5) that rule
 * is the design system's ONCE, in base.css (THE INVALID FIELD), and the
 * form carries no copy: invalidFieldLaw.spec.ts pins the rule and the
 * absence of every copy; this file pins that this form sets the mark
 * (above) and reaches for no rule of its own.
 *
 * The sonnet code review of round 1 (fix round 2):
 *   Item 1 (P1): the GLOBAL scope's Off button wrote nothing (`qualified
 *   = ''` with no commit; the key input then disabled, so no change could
 *   commit it either): a reload brought the old key back. It writes at
 *   once now, pinned with the re-mount reading Off.
 *   Item 2 (P1): a write held behind one in flight composes its body when
 *   it RUNS, so a key failing the shape law typed meanwhile was written.
 *   The write re-checks the gate inside the callback. Pinned with the
 *   sequence: one write in flight, a valid key held, `bad!` committed.
 *
 * AT THE PROJECT SCOPE THE FORM READS THE EFFECTIVE ANSWER (openspec
 * effective-version-label, lot 2; cells U1 to U8, the last describe): the
 * project's effective-settings read carries `caseVersionLabel`, the label
 * in force with its source (`project`, `global` or `default`), so a
 * maintainer reads the value the server applies. The instance's settings
 * read is asked there under an override alone (the chain's global row),
 * so where the project inherits no request goes to it (U1). The cells at
 * the project scope keep what they assert about writes and answer the new
 * wire; the two of option B that asserted the refusal at the project scope
 * are U1 and U5 now. A read is keyed to its ask: a former project's late
 * answer or failure moves nothing (U8).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { useToastStore } from '@/stores/toast'
import { drainToasts } from './helpers/stableFact'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/client')>()
  return {
    ...actual,
    api: (...a: unknown[]) => apiMock(...a),
    apiBlob: vi.fn(),
    storedKey: () => '',
  }
})

import { ApiError } from '@/api/client'
import CaseVersionLabelForm from '@/components/settings/CaseVersionLabelForm.vue'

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
    // a rejected promise, as the client answers: a synchronous throw would skip the caller's .catch
    if ((r.status ?? 200) >= 400) return Promise.reject(new ApiError(r.status!, 'refused', 'rejected by the server'))
    return Promise.resolve(r.resp)
  })
}

let pinia: Pinia
beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  routes.length = 0
  apiMock.mockReset()
  installApiRouter()
})
afterEach(() => {
  routes.length = 0
  drainToasts(pinia)
})

const KEY = 'cases.version_label'
const put = (value: string) => ['/api/v1/projects/p1/settings', expect.objectContaining({ method: 'PUT', body: { values: { [KEY]: value } } })] as const

/** the project's effective-settings read, as the server answers it (openspec
 *  effective-version-label, F1): the label rides beside the list */
const EFFECTIVE_P1 = /\/projects\/p1\/settings\/effective$/
const effRead = (value: string | null, source: 'project' | 'global' | 'default', re = EFFECTIVE_P1) =>
  routeApi(re, { data: [], caseVersionLabel: { value, source } })

describe('CaseVersionLabelForm: the Manual switch persists on the switch (design 10)', () => {
  it('project scope, no project row, no global key: picking Manual PUTs cases.version_label at once (the Off value); a re-mount reads the mode still Manual', async () => {
    effRead('', 'default') // no row on either plane: off
    const w = mount(CaseVersionLabelForm, { props: { scope: 'project', project: 'p1' } })
    await flushPromises()
    expect(w.find('[data-testid="inherit-mode-cases.version_label"]').attributes('aria-checked')).toBe('true')
    // the write's answer, then the read after it finds the row the switch wrote
    routeApi(/\/projects\/p1\/settings$/, { data: null }, 200, 'PUT')
    effRead('', 'project')
    await w.find('[data-testid="manual-mode-cases.version_label"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(...put(''))
    expect(w.find('[data-testid="manual-mode-cases.version_label"]').attributes('aria-checked')).toBe('true')
    expect(apiMock).not.toHaveBeenCalledWith('/api/v1/projects/p1/settings/cases.version_label', expect.objectContaining({ method: 'DELETE' }))
    // a re-mount (the reload's grammar): the stored row answers, so the
    // row is still Manual, never flipped back to Inherit
    w.unmount()
    const again = mount(CaseVersionLabelForm, { props: { scope: 'project', project: 'p1' } })
    await flushPromises()
    expect(again.find('[data-testid="manual-mode-cases.version_label"]').attributes('aria-checked')).toBe('true')
    expect(again.find('[data-testid="inherit-mode-cases.version_label"]').attributes('aria-checked')).toBe('false')
  })

  it('project scope, a global key set: picking Manual PUTs the global key (the seeded effective value), as before', async () => {
    effRead('label:version', 'global')
    const w = mount(CaseVersionLabelForm, { props: { scope: 'project', project: 'p1' } })
    await flushPromises()
    routeApi(/\/projects\/p1\/settings$/, { data: null }, 200, 'PUT')
    effRead('label:version', 'project')
    await w.find('[data-testid="manual-mode-cases.version_label"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(...put('label:version'))
    expect((w.find('[data-testid="cvl-key"]').element as HTMLInputElement).value).toBe('version')
  })

  it('project scope, a stored row: the Manual switch has nothing to send (the row is already Manual) and writes nothing', async () => {
    effRead('property:v', 'project')
    routeApi(/^\/api\/v1\/settings$/, { data: [] }) // asked under an override alone: the chain's global row
    const w = mount(CaseVersionLabelForm, { props: { scope: 'project', project: 'p1' } })
    await flushPromises()
    expect(w.find('[data-testid="manual-mode-cases.version_label"]').attributes('aria-checked')).toBe('true')
    await w.find('[data-testid="manual-mode-cases.version_label"]').trigger('click')
    await flushPromises()
    expect(apiMock).not.toHaveBeenCalledWith('/api/v1/projects/p1/settings', expect.objectContaining({ method: 'PUT' }))
  })
})

describe('CaseVersionLabelForm: the global scope\'s Off writes at once (the code review, item 1)', () => {
  it('global scope, a stored key: clicking Off PUTs the JSON-encoded empty string once; a re-mount reads Off', async () => {
    routeApi(/^\/api\/v1\/settings$/, { data: [{ name: KEY, value: '"label:a"' }] })
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    expect((w.find('[data-testid="cvl-key"]').element as HTMLInputElement).value).toBe('a')
    // the write's answer
    routeApi(/^\/api\/v1\/settings$/, { data: null }, 200, 'PUT')
    await w.find('[data-testid="cvl-qual-off"]').trigger('click')
    await flushPromises()
    const puts = apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method === 'PUT')
    expect(puts, 'the global Off PUTs at once').toHaveLength(1)
    expect(puts[0]).toEqual(['/api/v1/settings', { method: 'PUT', body: { name: KEY, value: '""', secret: false } }])
    // the editor reads Off: the key input is Off's (disabled)
    expect(w.find('[data-testid="cvl-qual-off"]').attributes('aria-checked')).toBe('true')
    expect((w.find('[data-testid="cvl-key"]').element as HTMLInputElement).disabled).toBe(true)
    // a re-mount (the reload's grammar) reads the row the click wrote: still Off
    routeApi(/^\/api\/v1\/settings$/, { data: [{ name: KEY, value: '""' }] })
    w.unmount()
    const again = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    expect(again.find('[data-testid="cvl-qual-off"]').attributes('aria-checked')).toBe('true')
    expect((again.find('[data-testid="cvl-key"]').element as HTMLInputElement).value).toBe('')
    again.unmount()
  })
})

describe('CaseVersionLabelForm: a client-invalid key is never written, held or not (the code review, item 2)', () => {
  it('global scope: a valid key held behind a write in flight, then `bad!` committed: the PUTs never carry `bad!`; the error at the field, the text kept', async () => {
    const stored = [{ name: KEY, value: '"label:a"' }]
    const pending: Array<() => void> = []
    const values: string[] = []
    // the round trip the test holds: each PUT resolves when released
    apiMock.mockImplementation((path: string, opts?: { method?: string; body?: { value?: string } }) => {
      if (path === '/api/v1/settings' && opts?.method === 'PUT') {
        values.push(opts.body!.value!)
        return new Promise((resolve) => pending.push(() => resolve({ data: null })))
      }
      if (path === '/api/v1/settings') return Promise.resolve({ data: stored })
      throw new Error(`unexpected api call: ${path}`)
    })
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    const key = () => w.find('[data-testid="cvl-key"]')
    const type = async (v: string) => {
      ;(key().element as HTMLInputElement).value = v
      await key().trigger('input')
    }
    // `b` commits: PUT 1 in flight
    await type('b')
    await key().trigger('change')
    await flushPromises()
    expect(values).toEqual(['"label:b"'])
    // `c` commits: held behind PUT 1
    await type('c')
    await key().trigger('change')
    await flushPromises()
    expect(values).toHaveLength(1)
    // `bad!` commits: the gate refuses it, nothing is enqueued
    await type('bad!')
    await key().trigger('change')
    await flushPromises()
    expect(values).toHaveLength(1)
    expect(key().attributes('aria-invalid')).toBe('true')
    expect(w.find('.key-err').text()).toContain('1-128 chars')
    // PUT 1 lands; the held write runs: it composes from the live state, so
    // without the gate inside the callback it would carry `bad!`
    pending.shift()?.()
    await flushPromises()
    expect(values, 'the invalid key never reaches the wire').not.toContain('"label:bad!"')
    // the field keeps the user's text; the last saved value stands
    expect((key().element as HTMLInputElement).value).toBe('bad!')
    expect(w.find('[data-testid="cvl-qual-off"]').attributes('aria-checked')).toBe('false')
    w.unmount()
  })
})

describe('CaseVersionLabelForm: the global editor\'s effective note never names a value that was not written (fix round 2, found in the item 2 pair)', () => {
  it('global scope: while the key fails the shape law, or after a refused write, the note names the stored value; a saved change moves it', async () => {
    const stored = [{ name: KEY, value: '"label:a"' }]
    let refuse = false
    apiMock.mockImplementation((path: string, opts?: { method?: string; body?: { value?: string } }) => {
      if (path === '/api/v1/settings' && opts?.method === 'PUT') {
        if (refuse) return Promise.reject(new Error('rejected by the server'))
        stored[0] = { name: KEY, value: opts.body!.value! }
        return Promise.resolve({ data: null })
      }
      if (path === '/api/v1/settings') return Promise.resolve({ data: stored })
      throw new Error(`unexpected api call: ${path}`)
    })
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    const key = w.find('[data-testid="cvl-key"]')
    const note = () => w.find('.eff-note').text()
    expect(note()).toContain('label:a')
    // an invalid key: never written, so never announced as effective
    await key.setValue('bad!')
    await flushPromises()
    expect(key.attributes('aria-invalid')).toBe('true')
    expect(note(), 'the note names the stored value while the key is invalid').toContain('label:a')
    expect(note()).not.toContain('bad!')
    // a valid key whose write the server refuses: still not what the server holds
    refuse = true
    await key.setValue('c')
    await flushPromises()
    expect(w.find('[data-testid="cvl-save-error"]').exists()).toBe(true)
    expect(note(), 'the note names the stored value after a refusal').toContain('label:a')
    expect(note()).not.toContain('label:c')
    // the write lands: the note moves with it
    refuse = false
    await key.setValue('c2')
    await flushPromises()
    expect(note()).toContain('label:c2')
    w.unmount()
  })
})

describe('CaseVersionLabelForm: an invalid key paints its field (item 5)', () => {
  it('the key input carries the mark and no copy of the border rule: the house rule paints it (base.css, THE INVALID FIELD)', () => {
    const css = readFileSync(join(import.meta.dirname, '../src/components/settings/CaseVersionLabelForm.vue'), 'utf8')
    // the form sets aria-invalid on the key (the wire test above reads it) and reaches for no rule of its own
    expect(css).toMatch(/:aria-invalid=/)
    expect(css).not.toMatch(/\[aria-invalid[^\]]*\]\s*\{/)
  })
})

describe('CaseVersionLabelForm: the global tab, a value the reader cannot read (fix-version-label-scope-view; the global scope keeps the instance read)', () => {
  const UNSEEN = 'not visible to this role'
  const writes = () => apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method !== undefined)

  it('the global tab, refused: no qualifier reads as chosen and the note names the phrase, never off', async () => {
    routeApi(/^\/api\/v1\/settings$/, null, 403)
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    expect(w.findAll('.qual.on')).toHaveLength(0)
    expect(w.find('[data-testid="cvl-qual-off"]').attributes('aria-checked')).toBe('false')
    expect(w.find('.eff-note').text()).toContain(UNSEEN)
    expect(w.find('.eff-note').text()).not.toContain('off')
    w.unmount()
  })

  // openspec fix-small-2026-12-28-late-answers-and-rows, item 5
  it.each([
    [403, `Off was not saved: the global value is ${UNSEEN}.`],
    [500, 'Off was not saved: the global value could not be read.'],
  ])('the global tab, unread (%i): Off says why, and saves nothing', async (status, why) => {
    routeApi(/^\/api\/v1\/settings$/, null, status)
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    const note = () => w.find('[data-testid="cvl-off-refused"]')
    expect(note().exists(), 'nothing is said before the click').toBe(false)
    await w.find('[data-testid="cvl-qual-off"]').trigger('click')
    await flushPromises()
    expect(note().text()).toBe(why)
    expect(note().attributes('role')).toBe('alert')
    expect(writes()).toEqual([])
    // picking a qualifier takes the message away
    await w.find('[data-testid="cvl-qual-label"]').trigger('click')
    expect(note().exists()).toBe(false)
    w.unmount()
  })
})

// ── openspec effective-version-label, lot 2: cells U1 to U8 ───────────────
// At the project scope the form reads the label in force and its source from
// `caseVersionLabel` of the project's effective-settings read; the instance's
// settings read is asked there under an override alone. The wire is answered
// in the server's shape (F1): `value` is the parsed key, "" for off, or null
// where the instance row that applies is flagged secret; `source` is
// `project`, `global` or `default`.

describe('CaseVersionLabelForm at the project scope reads the effective answer (openspec effective-version-label)', () => {
  const UNSEEN = 'not visible to this role'
  const UNREAD = 'could not be read'
  const NOTHING_YET = 'Nothing is saved until you pick a value.'
  const INSTANCE = /^\/api\/v1\/settings$/
  const mountProject = async (project = 'p1') => {
    const w = mount(CaseVersionLabelForm, { props: { scope: 'project', project } })
    await flushPromises()
    return w
  }
  const eff = (w: ReturnType<typeof mount>) => w.find('[data-testid="inherit-eff-cases.version_label"]').text()
  const seg = (w: ReturnType<typeof mount>, which: 'inherit' | 'manual') => w.find(`[data-testid="${which}-mode-cases.version_label"]`)
  const checked = (w: ReturnType<typeof mount>, which: 'inherit' | 'manual') => seg(w, which).attributes('aria-checked')
  const writes = () => apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method !== undefined)
  const instanceReads = () => apiMock.mock.calls.filter(([p]) => p === '/api/v1/settings')
  const toasts = () => useToastStore().toasts
  async function manual(w: ReturnType<typeof mount>) {
    await w.find('[data-testid="manual-mode-cases.version_label"]').trigger('click')
    await flushPromises()
  }
  const PUT = () => routeApi(/\/projects\/p1\/settings$/, { data: null }, 200, 'PUT')

  it('U1: a maintainer (the instance read refused, the answer label:version from global) reads "label:version from global" under "Inherit from global", and no request goes to the instance read', async () => {
    routeApi(INSTANCE, null, 403) // what a project role gets from the instance plane
    effRead('label:version', 'global')
    const w = await mountProject()
    expect(eff(w)).toContain('label:version')
    expect(eff(w)).toContain('from global')
    expect(eff(w)).not.toContain(UNSEEN)
    expect(eff(w)).not.toContain('the built-in default')
    expect(checked(w, 'inherit')).toBe('true')
    expect(seg(w, 'inherit').text()).toContain('Inherit from global')
    expect(instanceReads(), 'where the project inherits, the instance read is never asked').toEqual([])
    w.unmount()
  })

  it('U2: that reader\'s Manual writes label:version once: the known value seeds the switch (the guard stays for an unknown one)', async () => {
    routeApi(INSTANCE, null, 403)
    effRead('label:version', 'global')
    PUT()
    const w = await mountProject()
    expect(instanceReads(), 'where the project inherits, the instance read is never asked').toEqual([])
    effRead('label:version', 'project') // the read after the write
    await manual(w)
    expect(writes()).toEqual([[...put('label:version')]])
    expect(w.text()).not.toContain(NOTHING_YET)
    expect(checked(w, 'manual')).toBe('true')
    // the write made the row the project's own: the read after it asks the instance read once, for the chain (W2)
    expect(instanceReads()).toHaveLength(1)
    w.unmount()
  })

  it.each([
    ['default', 'the built-in default', 'Inherit', false],
    ['global', 'off · revisions untagged', 'Inherit from global', true],
  ] as const)('U3: "" from %s reads "%s" under "%s"', async (source, preview, label, fromGlobal) => {
    effRead('', source)
    const w = await mountProject()
    expect(eff(w)).toContain(preview)
    if (fromGlobal) expect(eff(w)).toContain('from global')
    else expect(eff(w)).not.toContain('from ')
    expect(checked(w, 'inherit')).toBe('true')
    expect(seg(w, 'inherit').text()).toContain(label)
    expect(writes(), 'a read writes nothing').toEqual([])
    expect(instanceReads()).toEqual([])
    w.unmount()
  })

  /** the answers that leave the value unknown (W4): a `null`, a refused or failed read, an answer without the field */
  const UNKNOWN = [
    { what: 'null from global', stage: () => effRead(null, 'global'), phrase: UNSEEN, toast: false },
    { what: '403', stage: () => routeApi(EFFECTIVE_P1, null, 403), phrase: UNSEEN, toast: true },
    { what: '500', stage: () => routeApi(EFFECTIVE_P1, null, 500), phrase: UNREAD, toast: true },
    { what: '200 without the field', stage: () => routeApi(EFFECTIVE_P1, { data: [] }), phrase: UNREAD, toast: false },
  ]

  it.each(UNKNOWN)('U4 U5: the effective read answers $what: the phrase $phrase in the global layer, Manual writes nothing, the toast for the two failures', async ({ stage, phrase, toast }) => {
    stage()
    const w = await mountProject()
    expect(eff(w)).toContain(phrase)
    expect(eff(w)).toContain('from global')
    expect(eff(w)).not.toContain('the built-in default')
    expect(checked(w, 'inherit')).toBe('true')
    expect(seg(w, 'inherit').text()).toContain('Inherit from global')
    // a value that is not stated is unknown, never unset: nothing is written until one is picked
    await manual(w)
    expect(writes(), 'the switch writes nothing').toEqual([])
    expect(checked(w, 'manual')).toBe('true')
    expect(eff(w)).toContain(phrase)
    expect(w.text()).toContain(NOTHING_YET)
    expect(w.findAll('.qual.on'), 'no qualifier reads as chosen').toHaveLength(0)
    expect(w.find('[data-testid="cvl-qual-off"]').attributes('aria-checked')).toBe('false')
    if (toast) {
      expect(toasts().map((t) => [t.kind, t.text]), 'the toast a failed project read speaks').toEqual([['error', 'The version label setting did not load: rejected by the server']])
    } else {
      expect(toasts(), 'no failure, no toast').toEqual([])
    }
    w.unmount()
  })

  it.each(UNKNOWN)('U4 U5: the effective read answers $what: a qualifier with an empty key writes nothing', async ({ stage }) => {
    stage()
    PUT()
    const w = await mountProject()
    await manual(w)
    await w.find('[data-testid="cvl-qual-label"]').trigger('click')
    await w.find('[data-testid="cvl-key"]').trigger('change')
    await flushPromises()
    expect(writes(), 'a qualifier with an empty key writes nothing').toEqual([])
    w.unmount()
  })

  it.each(UNKNOWN)('U4 U5: the effective read answers $what: a picked key is written', async ({ stage }) => {
    stage()
    PUT()
    const w = await mountProject()
    effRead('label:version', 'project') // the read after the write
    await manual(w)
    await w.find('[data-testid="cvl-qual-label"]').trigger('click')
    await w.find('[data-testid="cvl-key"]').setValue('version')
    await flushPromises()
    expect(writes()).toEqual([[...put('label:version')]])
    w.unmount()
  })

  it.each(UNKNOWN)('U4 U5: the effective read answers $what: a click on Off writes the empty override the reader picked', async ({ stage }) => {
    stage()
    PUT()
    const w = await mountProject()
    effRead('', 'project') // the read after the write
    await manual(w)
    await w.find('[data-testid="cvl-qual-off"]').trigger('click')
    await flushPromises()
    expect(writes()).toEqual([[...put('')]])
    w.unmount()
  })

  it.each([
    { who: 'an instance admin', instance: { data: [{ name: KEY, value: '"label:theirs"' }] }, status: 200, globalRow: 'label:theirs' },
    { who: 'a maintainer', instance: null, status: 403, globalRow: UNSEEN },
  ] as const)('U6: the project stores property:v, read by $who: Manual, the preview names this project, the chain\'s global row reads $globalRow; Inherit deletes the row and the preview names the global value', async ({ who, instance, status, globalRow }) => {
    effRead('property:v', 'project')
    routeApi(INSTANCE, instance, status)
    const w = await mountProject()
    expect(checked(w, 'manual')).toBe('true')
    expect(eff(w)).toContain('property:v')
    expect(eff(w)).toContain('from this project')
    expect((w.find('[data-testid="cvl-key"]').element as HTMLInputElement).value).toBe('v')
    expect(instanceReads(), 'the instance read is asked under an override, for the chain').toHaveLength(1)
    // the chain: the global row holds the instance's value, or the phrase
    await w.find('[data-testid="inherit-chain-cases.version_label"]').trigger('click')
    const rows = w.findAll('[data-testid="inherit-chainlist-cases.version_label"] li')
    const global = rows.find((r) => r.find('.chain-name').text() === 'global')
    expect(global, 'the chain lists the global layer').toBeTruthy()
    expect(global!.find('.chain-val').text()).toBe(globalRow)
    expect(who).toBeTruthy()
    // Inherit deletes the project's row; the read after it answers the inherited value
    routeApi(/\/projects\/p1\/settings\/cases\.version_label$/, { data: null }, 200, 'DELETE')
    effRead('label:theirs', 'global')
    await seg(w, 'inherit').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/projects/p1/settings/cases.version_label', expect.objectContaining({ method: 'DELETE' }))
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain('label:theirs')
    expect(eff(w)).toContain('from global')
    expect(w.text()).not.toContain('property:v')
    w.unmount()
  })

  it('U7: "" from project (the project\'s own Off): Manual is chosen, Off is checked, the preview reads "off · revisions untagged" from this project, and no write is sent', async () => {
    effRead('', 'project')
    routeApi(INSTANCE, null, 403)
    const w = await mountProject()
    expect(checked(w, 'manual')).toBe('true')
    expect(w.find('[data-testid="cvl-qual-off"]').attributes('aria-checked')).toBe('true')
    // Off alone is checked: the editor's radiogroup says so by aria, never by a class
    expect(w.findAll('.qual-row [role="radio"][aria-checked="true"]').map((q) => q.attributes('data-qual'))).toEqual(['off'])
    expect(eff(w)).toContain('off · revisions untagged')
    expect(eff(w)).toContain('from this project')
    expect((w.find('[data-testid="cvl-key"]').element as HTMLInputElement).value).toBe('')
    expect(w.text()).not.toContain(NOTHING_YET)
    expect(writes(), 'a read writes nothing').toEqual([])
    w.unmount()
  })

  /** the effective reads held per ask, in call order: the cell answers each when it will */
  function holdEffectiveReads() {
    const asks: Array<{ project: string; resolve: (v: unknown) => void; reject: (e: unknown) => void }> = []
    apiMock.mockImplementation((path: string) => {
      const m = /^\/api\/v1\/projects\/([^/]+)\/settings\/effective$/.exec(path)
      if (!m) throw new Error(`unexpected api call: ${path}`)
      return new Promise((resolve, reject) => asks.push({ project: m[1]!, resolve, reject }))
    })
    return asks
  }
  const answer = (value: string | null, source: 'project' | 'global' | 'default') => ({ data: [], caseVersionLabel: { value, source } })
  const refuse = () => new ApiError(500, 'internal', 'rejected by the server')

  it('U8: from a project storing property:old to one storing no value, the first read answering after the second\'s: the second\'s answer stands and the late answer moves nothing', async () => {
    const asks = holdEffectiveReads()
    const w = await mountProject('p1')
    expect(asks.map((a) => a.project)).toEqual(['p1'])
    await w.setProps({ project: 'p2' })
    await flushPromises()
    expect(asks.map((a) => a.project)).toEqual(['p1', 'p2'])
    asks[1]!.resolve(answer('label:version', 'global'))
    await flushPromises()
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain('label:version')
    expect(eff(w)).toContain('from global')
    // the first project's answer lands late: nothing moves
    asks[0]!.resolve(answer('property:old', 'project'))
    await flushPromises()
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain('label:version')
    expect(w.text()).not.toContain('property:old')
    w.unmount()
  })

  it('U8: the same switch, the first read failing after the second\'s: each late event moves nothing, and no toast speaks', async () => {
    const asks = holdEffectiveReads()
    const w = await mountProject('p1')
    await w.setProps({ project: 'p2' })
    await flushPromises()
    asks[1]!.resolve(answer('label:version', 'global'))
    await flushPromises()
    asks[0]!.reject(refuse())
    await flushPromises()
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain('label:version')
    expect(eff(w)).not.toContain(UNREAD)
    expect(toasts(), 'a former project\'s late failure speaks nothing').toEqual([])
    w.unmount()
  })

  it('U8: away and back: only the last ask\'s answer lands', async () => {
    const asks = holdEffectiveReads()
    const w = await mountProject('p1')
    await w.setProps({ project: 'p2' })
    await flushPromises()
    await w.setProps({ project: 'p1' })
    await flushPromises()
    expect(asks.map((a) => a.project)).toEqual(['p1', 'p2', 'p1'])
    asks[2]!.resolve(answer('label:version', 'global'))
    await flushPromises()
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain('label:version')
    // the first ask for this project, and the other project's: both late, both refused
    asks[0]!.resolve(answer('property:old', 'project'))
    asks[1]!.resolve(answer('property:theirs', 'project'))
    await flushPromises()
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain('label:version')
    expect(w.text()).not.toContain('property:old')
    expect(w.text()).not.toContain('property:theirs')
    w.unmount()
  })

  it('U8: a failure for a newly chosen project clears the former project\'s values', async () => {
    const asks = holdEffectiveReads()
    const w = await mountProject('p1')
    asks[0]!.resolve(answer('property:old', 'project'))
    await flushPromises()
    expect(checked(w, 'manual')).toBe('true')
    expect(eff(w)).toContain('property:old')
    await w.setProps({ project: 'p2' })
    await flushPromises()
    asks[1]!.reject(refuse())
    await flushPromises()
    expect(checked(w, 'manual')).toBe('false')
    expect(checked(w, 'inherit')).toBe('true')
    expect(eff(w)).toContain(UNREAD)
    expect(eff(w)).toContain('from global')
    expect(w.text()).not.toContain('property:old')
    expect(toasts()).toHaveLength(1)
    expect(w.find('[data-testid="case-version-label-form"]').text()).not.toContain('Loading')
    w.unmount()
  })

  it('U8: the switch remounts the form: the former one speaks nothing when its read fails late', async () => {
    const asks = holdEffectiveReads()
    const former = await mountProject('p1')
    former.unmount()
    const w = await mountProject('p2')
    asks[1]!.resolve(answer('label:version', 'global'))
    await flushPromises()
    asks[0]!.reject(refuse())
    await flushPromises()
    expect(toasts()).toEqual([])
    expect(eff(w)).toContain('label:version')
    w.unmount()
  })

  /** U9: a Manual with nothing stored yet (the write in flight, or refused): the inherited answer is still the one in force */
  const IN_FORCE = [
    { value: 'label:version', source: 'global', shown: ['label:version', 'from global'] },
    { value: '', source: 'default', shown: ['the built-in default'] },
  ] as const
  const UNSTORED = [
    { what: 'held', resp: new Promise(() => {}), status: 200 },
    { what: 'refused 403', resp: null, status: 403 },
  ]

  it.each(IN_FORCE.flatMap((a) => UNSTORED.map((u) => ({ ...a, ...u }))))('U9: $value from $source, Manual with the PUT $what: the preview still names the answer in force', async ({ value, source, shown, resp, status }) => {
    effRead(value, source)
    routeApi(/\/projects\/p1\/settings$/, resp, status, 'PUT')
    const w = await mountProject()
    await manual(w)
    expect(writes()).toEqual([[...put(value)]])
    expect(checked(w, 'manual')).toBe('true')
    for (const text of shown) expect(eff(w)).toContain(text)
    expect(eff(w)).not.toContain('not set')
    expect(eff(w)).not.toContain('from this project')
    expect(w.find('[data-testid="cvl-save-error"]').exists()).toBe(status === 403)
    w.unmount()
  })
})
