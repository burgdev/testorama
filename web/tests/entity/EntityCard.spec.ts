/**
 * EntityCard's law tests (add-design-system S3, DESIGN.md §3.5): the
 * frame's anatomy (header glyph + short-id chip + Copy id, body slot,
 * the "Open in <place>" footer), the three OWNED states (the loading
 * skeleton, the §3.5 failed copy with NO open link, the
 * --tor-card-w width law), the internal-route vs external-href footer
 * and the safe-URL gate, and §3.7's defect testid aliases.
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router/routes'
import EntityCard from '@/components/entity/EntityCard.vue'
import { ensureShellOutlets } from '@/components/ui/layers'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const copyMock = vi.fn(async (_text: string, _anchor: Element | null) => true)
vi.mock('@/lib/clipboard', () => ({ copyText: (...a: unknown[]) => copyMock(...(a as [string, Element | null])) }))

const DEFECT_ID = 'dfc_01M6VZA2NM02VB4BP69DFC39A'

beforeEach(async () => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  copyMock.mockClear()
  copyMock.mockResolvedValue(true)
})
afterEach(() => {
  document.body.innerHTML = ''
})

function mountCard(props: Record<string, unknown>, body = 'card body') {
  return mount(
    {
      components: { EntityCard },
      template: `<EntityCard v-bind="props"><p class="body">{{ body }}</p></EntityCard>`,
      data: () => ({ props, body }),
    },
    { attachTo: document.getElementById('app')!, global: { plugins: [router] } },
  )
}

const router = createRouter({ history: createMemoryHistory(), routes })
beforeAll(async () => {
  await router.push('/')
  await router.isReady()
})

describe('EntityCard — the anatomy', () => {
  it('header: the kind glyph, the short id chip (full id in title) and Copy id', async () => {
    const w = mountCard({ kind: 'defect', id: DEFECT_ID })
    const chip = w.get('[data-testid="entity-id-defect-dfc_01M6VZA2NM02VB4BP69DFC39A"]')
    expect(chip.text()).toContain('DFC-9DFC39A')
    expect(chip.attributes('title')).toBe(DEFECT_ID)
    expect(w.find('.tor-ec-glyph').exists()).toBe(true)
    await w.findAll('button').find((b) => b.attributes('aria-label') === 'Copy defect id')!.trigger('click')
    await vi.waitFor(() => expect(copyMock).toHaveBeenCalledWith(DEFECT_ID, expect.any(HTMLElement)))
  })

  it('body slot renders inside the frame; the footer links the internal route', () => {
    const w = mountCard({
      kind: 'defect',
      id: DEFECT_ID,
      openIn: 'Defects',
      route: { name: 'defect-detail', params: { spaceId: 'general', project: 'demo', defectId: DEFECT_ID } },
    })
    expect(w.get('.body').text()).toBe('card body')
    const open = w.get('[data-testid="entity-card-open"]')
    expect(open.text()).toBe('Open in Defects')
    expect(open.attributes('href')).toContain(DEFECT_ID)
  })

  it('an external href renders a plain anchor (new tab, noopener)', () => {
    const w = mountCard({
      kind: 'link',
      id: 'lnk_01M6VZA2NM02VB4BP69LNK83D',
      openIn: 'issues.example.com',
      href: 'https://issues.example.com/PROJ-1',
    })
    const open = w.get('[data-testid="entity-card-open"]')
    expect(open.attributes('href')).toBe('https://issues.example.com/PROJ-1')
    expect(open.attributes('target')).toBe('_blank')
    expect(open.attributes('rel')).toContain('noopener')
  })

  it('a foreign-scheme href renders NO footer link (the safe-URL gate)', () => {
    const w = mountCard({
      kind: 'link',
      id: 'lnk_01M6VZA2NM02VB4BP69LNK83D',
      openIn: 'bad',
      href: 'javascript:alert(1)',
    })
    expect(w.find('[data-testid="entity-card-open"]').exists()).toBe(false)
  })
})

describe('EntityCard — the three OWNED states (§3.5)', () => {
  it('loading: the shimmer skeleton, aria-busy, no body, no footer', () => {
    const w = mountCard({ kind: 'defect', id: DEFECT_ID, loading: true, openIn: 'Defects', route: { name: 'defects' } })
    const skel = w.get('[data-testid="entity-card-loading"]')
    expect(skel.attributes('aria-busy')).toBe('true')
    expect(skel.findAll('.tor-shimmer').length).toBeGreaterThan(0)
    expect(w.find('.body').exists()).toBe(false)
    expect(w.find('[data-testid="entity-card-open"]').exists()).toBe(false)
  })

  it('failed: the §3.5 copy + the short id + Copy id, and NO Open link (the target would 404); the wire-pair STATE rides the failed line when known', async () => {
    const w = mountCard({ kind: 'defect', id: DEFECT_ID, error: true, state: 'known', openIn: 'Defects', route: { name: 'defects' } })
    const fail = w.get('[data-testid="entity-card-error"]')
    expect(fail.text()).toContain('Defect unavailable (pruned or hidden)')
    expect(fail.text()).toContain('known') // DefectTooltip's "· <state>" pairing, restored
    expect(fail.attributes('role')).toBe('alert')
    // the short id still shows (the header chip) and copies
    expect(w.text()).toContain('DFC-9DFC39A')
    expect(w.find('[data-testid="entity-card-open"]').exists()).toBe(false)
    expect(w.text()).not.toContain('dfc_01M6') // the FULL id never renders visibly
    // without a state the sentence stands alone (the separator never dangles)
    const bare = mountCard({ kind: 'run', id: 'run_01M6VZA2NM02VB4BP69STV7QT7', error: true })
    expect(bare.get('[data-testid="entity-card-error"]').text()).toBe('Test run unavailable (pruned or hidden)')
  })
})

describe('EntityCard — §3.7 defect aliases (S7 deletes them)', () => {
  it('every kind roots at entity-card (S7: the defect alias is gone)', () => {
    const d = mountCard({ kind: 'defect', id: DEFECT_ID })
    expect(d.find('[data-testid="entity-card"]').exists()).toBe(true)
    const r = mountCard({ kind: 'run', id: 'run_01M6VZA2NM02VB4BP69STV7QT7' })
    expect(r.find('[data-testid="entity-card"]').exists()).toBe(true)
    // the §3.7 alias is GONE: no kind renders the old defect-tooltip root
    expect(d.find('[data-testid="defect-tooltip"]').exists()).toBe(false)
  })
})

describe('EntityCard — the width law', () => {
  it('the --tor-card-w token clamps the frame (source pin)', () => {
    const src = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'entity', 'EntityCard.vue'), 'utf8')
    expect(src).toContain('max-width: min(var(--tor-card-w), calc(100vw - 16px))')
  })
})
