/**
 * RequirementsConfigForm (add-ui-page-anatomy task 4.F, design 10: the
 * owner's "Autosave"): the per-project requirements extraction config is
 * a STANDING setting, so every change persists at once and the form has
 * no pending state: no Save button, no dirty or unsaved note, no Discard.
 *
 *   a text field commits on change (blur or Enter: the native `change`
 *   event), never per keystroke;
 *   a value that fails the client's check (an unparseable key pattern)
 *   is never written: the error shows at the field and the last saved
 *   value stands;
 *   a write the server refuses shows its error and the field keeps the
 *   user's text;
 *   a standing setting's write is silent on success.
 *
 * `rq-save` is pinned by no spec today, so this spec is the red-first
 * record of the conversion: it fails on the tree before the edit (the
 * Save button and the Discard are there, nothing writes on commit).
 *
 * The sonnet code review of round 1, item 2 (fix round 2): a write held
 * behind one in flight composes its body when it RUNS, so an invalid
 * pattern typed and blurred meanwhile (its own commit refused, nothing
 * enqueued) was carried by the held write. The write re-checks the
 * client's gate inside the callback; pinned with the held round trip.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const RequirementsConfigForm = (await import('@/components/settings/RequirementsConfigForm.vue')).default

const CONFIG = { label_name: 'requirement', link_type: 'issue', key_pattern: 'REQ-\\d+', url_template: 'https://tracker.example/req/{g0}' }
const URL = '/api/v1/projects/demo/requirements/config'

type Put = [string, { method: 'PUT'; body: { label_name: string; link_type: string; key_pattern: string; url_template: string } }]
function puts(): Put[] {
  return apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method === 'PUT') as Put[]
}
let pinia: Pinia
const mountedWrappers: VueWrapper[] = []
function mountForm(): VueWrapper {
  const w = mount(RequirementsConfigForm, { props: { project: 'demo' }, attachTo: document.body, global: { plugins: [pinia] } })
  mountedWrappers.push(w)
  return w
}
const toasts = (w: VueWrapper): string[] => toastsOf(w).map((t) => t.text)

/** a text field's commit: the user's text, then the native change (blur or Enter).
 *  @vue/test-utils' setValue fires input AND change (the v-model.lazy idiom), so it IS the commit */
async function commit(w: ReturnType<typeof mount>, testid: string, value: string): Promise<void> {
  await w.find(`[data-testid="${testid}"]`).setValue(value)
  await flushPromises()
}
/** a keystroke alone: the value, then the input event, no change */
async function type(w: ReturnType<typeof mount>, testid: string, value: string): Promise<void> {
  const field = w.find(`[data-testid="${testid}"]`)
  ;(field.element as HTMLInputElement).value = value
  await field.trigger('input')
  await flushPromises()
}

/** a PUT the test HOLDS: the promise resolves when released (the round
 *  trip's grammar: a change made while a write is in flight is held) */
function heldPuts(): { bodies: Array<{ key_pattern: string }>; release: () => void } {
  const pending: Array<() => void> = []
  const bodies: Array<{ key_pattern: string }> = []
  apiMock.mockImplementation((path: string, init?: { method?: string; body?: { key_pattern: string } }) => {
    if (path === URL && init?.method === 'PUT') {
      bodies.push(init.body!)
      return new Promise((resolve) => pending.push(() => resolve({ data: init.body })))
    }
    if (path === URL) return Promise.resolve({ data: CONFIG })
    return Promise.resolve({})
  })
  return { bodies, release: () => pending.shift()?.() }
}

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => {
    if (path === URL && init?.method === 'PUT') return Promise.resolve({ data: init.body })
    if (path === URL) return Promise.resolve({ data: CONFIG })
    return Promise.resolve({})
  })
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  document.body.innerHTML = ''
})

describe('RequirementsConfigForm autosaves (no pending state)', () => {
  it('a committed change PUTs the /requirements config; no rq-save, no Discard, nothing unsaved', async () => {
    const w = mountForm()
    await flushPromises()
    expect((w.find('[data-testid="rq-label"]').element as HTMLInputElement).value).toBe('requirement')
    // the pending-state grammar is gone
    expect(w.find('[data-testid="rq-save"]').exists()).toBe(false)
    expect(w.find('[data-testid="rq-discard"]').exists()).toBe(false)
    expect(w.text()).not.toMatch(/\bSave\b/)
    expect(w.text()).not.toContain('Discard')
    expect(w.text()).not.toContain('unsaved')

    await commit(w, 'rq-label', 'story')
    expect(puts()).toHaveLength(1)
    expect(puts()[0]).toEqual([URL, { method: 'PUT', body: { label_name: 'story', link_type: 'issue', key_pattern: 'REQ-\\d+', url_template: 'https://tracker.example/req/{g0}' } }])
    // silent on success (the per-write toast went with the Save button)
    expect(toasts(w)).toEqual([])
    w.unmount()
  })

  it('typing alone never writes: the field commits on change only', async () => {
    const w = mountForm()
    await flushPromises()
    await type(w, 'rq-label', 'st')
    expect(puts()).toHaveLength(0)
    expect((w.find('[data-testid="rq-label"]').element as HTMLInputElement).value).toBe('st')
    w.unmount()
  })

  it('an invalid pattern is never written: the error at the field, the last saved value standing; the fixed pattern writes', async () => {
    const w = mountForm()
    await flushPromises()
    await commit(w, 'rq-pattern', 'REQ-(\\d+')
    expect(puts()).toHaveLength(0)
    expect(w.find('[data-testid="rq-pattern"]').attributes('aria-invalid')).toBe('true')
    expect(w.find('small.bad').text()).toContain('Invalid regex')
    // another field committed while the pattern is invalid writes nothing either (the gate)
    await commit(w, 'rq-label', 'story')
    expect(puts()).toHaveLength(0)
    // the user's text stays in the field
    expect((w.find('[data-testid="rq-pattern"]').element as HTMLInputElement).value).toBe('REQ-(\\d+')
    // fixed: the whole form writes, the error is gone
    await commit(w, 'rq-pattern', 'REQ-(\\d+)')
    expect(puts()).toHaveLength(1)
    expect(puts()[0]![1].body).toEqual({ label_name: 'story', link_type: 'issue', key_pattern: 'REQ-(\\d+)', url_template: 'https://tracker.example/req/{g0}' })
    expect(w.find('[data-testid="rq-pattern"]').attributes('aria-invalid')).toBe('false')
    expect(w.find('small.bad').exists()).toBe(false)
    w.unmount()
  })

  it('an invalid pattern committed while a valid change is held behind a write in flight never reaches the wire (the code review, item 2)', async () => {
    const { bodies, release } = heldPuts()
    const w = mountForm()
    await flushPromises()
    // the label commits: PUT 1 in flight
    await commit(w, 'rq-label', 'story')
    expect(bodies.map((b) => b.key_pattern)).toEqual(['REQ-\\d+'])
    // a valid pattern commits: held behind PUT 1
    await commit(w, 'rq-pattern', 'ABC-\\d+')
    expect(bodies).toHaveLength(1)
    // an invalid pattern is typed and blurred: its commit is refused, nothing is enqueued
    await commit(w, 'rq-pattern', '(')
    expect(bodies).toHaveLength(1)
    expect(w.find('[data-testid="rq-pattern"]').attributes('aria-invalid')).toBe('true')
    expect(w.find('small.bad').text()).toContain('Invalid regex')
    // PUT 1 lands; the held write runs. It composes its body from the live
    // state, so without the gate inside the callback it carries `(`
    release()
    await flushPromises()
    expect(bodies.map((b) => b.key_pattern), 'the invalid pattern never reaches the wire').not.toContain('(')
    // the field keeps the user's text; the last saved value stands
    expect((w.find('[data-testid="rq-pattern"]').element as HTMLInputElement).value).toBe('(')
    expect(w.find('[data-testid="rq-pattern"]').attributes('aria-invalid')).toBe('true')
    // the held write wrote nothing at all: nothing but PUT 1 reached the wire
    expect(puts(), 'nothing but PUT 1 reached the wire').toHaveLength(1)
    // fixed: the commit writes
    apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => (path === URL ? Promise.resolve({ data: init?.method === 'PUT' ? init.body : CONFIG }) : Promise.resolve({})))
    await commit(w, 'rq-pattern', 'ABC-\\d+')
    expect(puts()).toHaveLength(2)
    expect(puts()[1]![1].body.key_pattern).toBe('ABC-\\d+')
    expect(w.find('small.bad').exists()).toBe(false)
    w.unmount()
  })

  it('a refused write shows its error and the field keeps the user\u2019s text', async () => {
    apiMock.mockImplementation((path: string, init?: { method?: string }) => {
      if (path === URL && init?.method === 'PUT') return Promise.reject(Object.assign(new Error('key_pattern must have at most one capture group'), { guidance: 'use a pattern with group 1 only' }))
      if (path === URL) return Promise.resolve({ data: CONFIG })
      return Promise.resolve({})
    })
    const w = mountForm()
    await flushPromises()
    await commit(w, 'rq-pattern', 'REQ-(\\d+)(\\w+)')
    const err = w.find('[data-testid="rq-save-error"]')
    expect(err.exists()).toBe(true)
    expect(err.attributes('role')).toBe('alert')
    expect(err.text()).toContain('key_pattern must have at most one capture group')
    expect(err.text()).toContain('Use a pattern with group 1 only.')
    // the field keeps the user's text; the next commit writes again and clears the error
    expect((w.find('[data-testid="rq-pattern"]').element as HTMLInputElement).value).toBe('REQ-(\\d+)(\\w+)')
    apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => (path === URL ? Promise.resolve({ data: init?.method === 'PUT' ? init.body : CONFIG }) : Promise.resolve({})))
    await commit(w, 'rq-pattern', 'REQ-([A-Z]+-\\d+)')
    expect(puts()).toHaveLength(2)
    expect(w.find('[data-testid="rq-save-error"]').exists()).toBe(false)
    expect(toasts(w)).toEqual([])
    w.unmount()
  })
})
