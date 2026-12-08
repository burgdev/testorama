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

// ── fix-group-by-picker-a11y (design 3 / 4's P4): the listbox's options ARE
// the row buttons ──────────────────────────────────────────────────────────
// The DOM after open, by testid and role: an option is its row's own
// `button` (`role="option"`, its row id for the keyboard walk's scroll,
// `aria-selected`, the inset ring, no focusable child); the `li` round it, a
// section head and the no-match note's `li` carry `role="presentation"` (a
// list item takes no role of its own: a `listitem` or a `group` inside a
// listbox reds axe's aria-required-children, aria-allowed-role and
// nested-interactive). The journey (`ds-runs-narrow.e2e.ts`) reads the same
// shape with axe itself, on a real layout; this pin reads it without a server.

/** the popover body teleports to document.body: query globally */
function must<T extends Element>(sel: string, what = sel): T {
  const el = document.querySelector<T>(sel)
  expect(el, `${what} renders (${sel})`).toBeTruthy()
  return el!
}
function all<T extends Element>(sel: string): T[] {
  return [...document.querySelectorAll<T>(sel)]
}

describe('P4 (fix-group-by-picker-a11y): one listbox whose options are the row buttons', () => {
  it('the list keeps its id and its name: `#tgp-list`, the combobox\'s aria-controls, named "Grouping fields"', async () => {
    const w = await mountPicker()
    await open(w)
    const list = must<HTMLUListElement>('[data-testid="gbp-list"]')
    expect(list.tagName).toBe('UL')
    expect(list.id, 'the id the combobox controls').toBe('tgp-list')
    expect(list.getAttribute('role')).toBe('listbox')
    expect(list.getAttribute('aria-label')).toBe('Grouping fields')
    const search = must<HTMLInputElement>('[data-testid="gbp-search"]')
    expect(search.getAttribute('role')).toBe('combobox')
    expect(search.getAttribute('aria-controls')).toBe('tgp-list')
    w.unmount()
  })

  it('every `-field-` testid sits on a BUTTON[role="option"] carrying aria-selected, its row id and the inset ring, inside an li[role="presentation"]', async () => {
    const w = await mountPicker()
    await open(w)
    await showGroup(w, 'build') // a registry group: its row prints a key
    const rows = all<HTMLElement>('#tgp-list [data-testid^="gbp-field-"]')
    // DOM order is the keyboard walk's: the none row first, then the section's rows
    expect(rows.map((r) => r.dataset.testid)).toEqual(['gbp-field-', 'gbp-field-build.id'])
    for (const [i, row] of rows.entries()) {
      const at = row.dataset.testid
      expect(row.tagName, `${at}: an option is its row's own button`).toBe('BUTTON')
      expect(row.getAttribute('role'), `${at}: the role sits on the button`).toBe('option')
      expect(row.id, `${at}: the row id the keyboard walk scrolls to`).toBe(`gbp-row-${i}`)
      expect(row.getAttribute('aria-selected'), `${at}: aria-selected on the option (the none row is the cursor at open)`).toBe(i === 0 ? 'true' : 'false')
      expect((row as HTMLButtonElement).disabled, `${at}: enabled`).toBe(false)
      expect(row.tabIndex, `${at}: a Tab stop (focusable)`).toBe(0)
      expect(row.classList.contains('tor-ring-inset'), `${at}: the inset ring (L14)`).toBe(true)
      const li = row.parentElement!
      expect(li.tagName, `${at}: the row sits in a list item`).toBe('LI')
      expect(li.getAttribute('role'), `${at}: its list item is presentational`).toBe('presentation')
      expect(li.id, `${at}: the list item carries no row id`).toBe('')
      expect(li.hasAttribute('aria-selected'), `${at}: the list item carries no aria-selected`).toBe(false)
      expect(
        row.querySelector('button, a[href], input, select, textarea, iframe, [tabindex], [role="button"], [role="link"]'),
        `${at}: an option holds no focusable child (it is named by its own content)`,
      ).toBeNull()
    }
    // NAMED BY ITS CONTENT, space-joined in DOM order: the button carries
    // no aria-label and no aria-labelledby, and its parts read in order
    // (the name, then the note: the none row; the name, then the key, then
    // the kind: a registry row). The join itself is the accessible name's
    // (jsdom computes none: the DOM's textContent runs the spans together);
    // Chromium's is the journey's read (P1)
    const parts = (row: HTMLElement): string[] => [...row.children].filter((el) => el.tagName === 'SPAN').map((el) => el.textContent?.trim() ?? '')
    expect(rows.some((r) => r.hasAttribute('aria-label') || r.hasAttribute('aria-labelledby')), 'an option is named by its content alone').toBe(false)
    expect(parts(rows[0]!).join(' ')).toBe('No grouping One flat list, no groups')
    expect(parts(rows[1]!).join(' ')).toBe('id build.id text')
    w.unmount()
  })

  it('no list item under the listbox carries a role of its own: the section head is presentational and names no group', async () => {
    const w = await mountPicker()
    await open(w)
    const lis = all<HTMLLIElement>('#tgp-list li')
    expect(lis.length, 'the none row, the head and the section\'s rows').toBeGreaterThan(2)
    for (const li of lis) {
      expect(li.getAttribute('role'), `an li under the listbox takes no role of its own (${li.className || 'row'})`).toBe('presentation')
    }
    const head = must<HTMLLIElement>('#tgp-list li.tgp-sec', 'the section head')
    expect(head.getAttribute('role'), 'the head is presentational').toBe('presentation')
    expect(head.hasAttribute('aria-labelledby'), 'the head\'s group is gone (it wrapped the head alone and named no option)').toBe(false)
    expect(head.getAttribute('role') === 'group', 'no li[role=group]: aria-allowed-role').toBe(false)
    expect(must<HTMLElement>('#tgp-list .tgp-sechead', 'the head\'s text').textContent?.trim().length, 'the head keeps its text').toBeGreaterThan(0)
    w.unmount()
  })

  it('no option wraps a button and no list item is an option or a group: the roles sit on the buttons alone', async () => {
    const w = await mountPicker()
    await open(w)
    const options = all('#tgp-list [role="option"]')
    expect(options.length).toBeGreaterThan(0)
    expect(all('#tgp-list [role="option"] button').length, 'no [role=option] contains a button (nested-interactive)').toBe(0)
    expect(all('#tgp-list li[role="option"], #tgp-list li[role="group"]').length, 'no list item is an option or a group').toBe(0)
    for (const o of options) expect(o.tagName, 'every option is a button (focusable by itself)').toBe('BUTTON')
    expect(options.length, 'one option per `-field-` testid').toBe(all('#tgp-list [data-testid^="gbp-field-"]').length)
    w.unmount()
  })

  it('a search that matches nothing renders "No matching field." as no option: its note inside an li[role="presentation"]', async () => {
    const w = await mountPicker()
    await open(w)
    const search = must<HTMLInputElement>('[data-testid="gbp-search"]')
    search.value = 'zzzz-no-such-field'
    search.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
    const note = must<HTMLElement>('#tgp-list .tgp-note', 'the no-match note')
    expect(note.textContent?.trim()).toBe('No matching field.')
    const li = note.parentElement!
    expect(li.tagName).toBe('LI')
    expect(li.getAttribute('role'), "the note's list item is presentational (a bare li is a listitem in a listbox: aria-required-children)").toBe('presentation')
    expect(note.closest('[role="option"]'), 'the note is no option').toBeNull()
    expect(all<HTMLElement>('#tgp-list [data-testid^="gbp-field-"]').map((r) => r.dataset.testid), 'the none row alone remains').toEqual(['gbp-field-'])
    w.unmount()
  })
})
