/**
 * TorGroupByPicker's row law and placement (improve-dashboards-2 R6.2,
 * R6.3; design 10's PINS 20 and 21): a row says a thing once — the
 * name, then the key in mono ONLY for a registry field (a property path
 * a viewer may type: `env.os`), then the kind; a built-in's key column
 * goes ("Verdict", never "verdict verdict"). The picker opens under its
 * trigger (`bottom-start`), never over the sidebar.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const TorGroupByPicker = (await import('@/components/filter/TorGroupByPicker.vue')).default
const src = (p: string): string => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string) => {
    if (String(url).includes('label-kinds')) {
      return { data: [{ kind: 'env', displayName: 'Env', type: 'text', status: 'confirmed', hidden: false }] }
    }
    if (String(url).includes('property-keys')) {
      return {
        data: [
          { key: 'os', type: 'text', status: 'confirmed', enumSuggested: false, valuesSeen: 3, valuesMatching: 3, distinctValues: 2, firstSeenAt: 1, updatedAt: 1, updatedBy: 'u', hidden: false },
          { key: 'build.id', type: 'text', status: 'confirmed', enumSuggested: false, valuesSeen: 3, valuesMatching: 3, distinctValues: 2, firstSeenAt: 1, updatedAt: 1, updatedBy: 'u', hidden: false },
        ],
      }
    }
    return { data: [] }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountPicker(modelValue = '') {
  const w = mount(TorGroupByPicker, {
    attachTo: document.body,
    props: { modelValue, project: 'demo', context: 'testruns', testid: 'gbp' },
  })
  await flushPromises()
  return w
}

type PickerWrapper = Awaited<ReturnType<typeof mountPicker>>

async function open(w: PickerWrapper) {
  await w.find('[data-testid="gbp"]').trigger('click')
  await flushPromises()
}

/** the picker shows one group at rest; a registry group's rows render
 *  through its nav row (the two-pane body's group nav). The popover
 *  body teleports to document.body: query globally, click natively. */
async function showGroup(_w: PickerWrapper, key: string) {
  document.querySelector<HTMLButtonElement>(`[data-testid="gbp-nav-${key}"]`)!.click()
  await flushPromises()
}

describe('pin 20 — a row prints its name, its key only for a registry field, its kind (R6.2)', () => {
  it('a built-in row prints no key column: the sentence-case name, then the kind ("Verdict", never "verdict verdict")', async () => {
    const w = await mountPicker()
    await open(w)
    const verdict = document.querySelector<HTMLElement>('[data-testid="gbp-field-verdict"]')!
    expect(verdict).toBeTruthy()
    expect(verdict.querySelector('.tgp-name')?.textContent?.trim()).toBe('Verdict')
    expect(verdict.querySelector('.tgp-key')).toBeNull()
    expect(verdict.querySelector('.tgp-type')?.textContent?.trim()).toBe('enum')
    w.unmount()
  })

  it('a registry row prints its key in mono (a property path a viewer may type), after the name; the dotted prefix rides dimmed', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'build')
    const buildId = document.querySelector<HTMLElement>('[data-testid="gbp-field-build.id"]')!
    expect(buildId).toBeTruthy()
    expect(buildId.querySelector('.tgp-name')?.textContent?.trim()).toBe('id')
    const key = buildId.querySelector('.tgp-key')!
    expect(key).toBeTruthy()
    expect(key.classList.contains('tor-mono')).toBe(true)
    expect(key.textContent?.trim()).toBe('build.id')
    expect(key.querySelector('.tgp-prefix')?.textContent?.trim()).toBe('build.')
    w.unmount()
  })

  it('a bare registry key (an env property) prints its mono key with no prefix span', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'env')
    const os = document.querySelector<HTMLElement>('[data-testid="gbp-field-os"]')!
    expect(os).toBeTruthy()
    expect(os.querySelector('.tgp-name')?.textContent?.trim()).toBe('os')
    expect(os.querySelector('.tgp-key')?.textContent?.trim()).toBe('os')
    expect(os.querySelector('.tgp-prefix')).toBeNull()
    w.unmount()
  })

  it('the row reads name, then key, then kind — one of each, in that order', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'build')
    const buildId = document.querySelector<HTMLElement>('[data-testid="gbp-field-build.id"]')!
    const order = [...buildId.querySelectorAll('.tgp-name, .tgp-key, .tgp-type')].map((el) => el.className.split(' ')[0])
    expect(order).toEqual(['tgp-name', 'tgp-key', 'tgp-type'])
    w.unmount()
  })
})

describe('pin 21 — the picker opens under its trigger (R6.3: placement bottom-start)', () => {
  it('the popover placement is bottom-start, and the old bottom-end is gone', () => {
    const s = src('src/components/filter/TorGroupByPicker.vue')
    expect(s).toContain('placement="bottom-start"')
    expect(s).not.toContain('placement="bottom-end"')
  })
})
