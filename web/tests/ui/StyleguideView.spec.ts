/**
 * StyleguideView's law tests (add-design-system S2, the opus review's
 * fix round): the `?sg-theme=` deep link is a TRANSIENT, UNSAVED
 * preview — it may never write the account preference (useTheme().set
 * persists; a shared link or a visual-suite account run must not
 * mutate the reader's saved theme), it restores the app's scheme on
 * leave, the toggle writers leave no bare query keys, and the robots
 * meta is RESTORED to its prior content (not blindly `index`).
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'
import StyleguideView from '@/views/StyleguideView.vue'

let router: Router

beforeEach(() => {
  localStorage.clear()
  router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/_styleguide', component: StyleguideView }],
  })
  setActivePinia(createPinia())
})

afterEach(() => {
  document.querySelectorAll('meta[name="robots"]').forEach((m) => m.remove())
  document.documentElement.removeAttribute('data-theme')
  localStorage.clear()
})

async function mountSg(): Promise<ReturnType<typeof mount>> {
  await router.isReady()
  const host = mount(
    { components: { StyleguideView }, template: '<StyleguideView />' },
    { global: { plugins: [router] } },
  )
  await nextTick()
  return host
}

describe('StyleguideView — ?sg-theme= is a transient preview, never a saved pref', () => {
  it('applies the deep-linked scheme WITHOUT writing the account pref or the mirror key', async () => {
    const setSpy = vi.spyOn(Storage.prototype, 'setItem')
    await router.push('/_styleguide?sg-theme=dark')
    const host = await mountSg()
    expect(document.documentElement.getAttribute('data-theme')).toBe('dark')
    // NEVER persisted: no allure mirror write, no prefs bucket write
    expect(setSpy).not.toHaveBeenCalledWith('theme', expect.anything())
    const bucket = localStorage.getItem('testorama.prefs.v1:local')
    expect(bucket?.includes('"theme"')).toBeFalsy()
    // restore on leave: the app's own scheme stands again
    host.unmount()
    expect(document.documentElement.getAttribute('data-theme')).toBe('light')
    setSpy.mockRestore()
  })

  it('the in-page theme toggle flips the preview without saving either', async () => {
    const setSpy = vi.spyOn(Storage.prototype, 'setItem')
    await router.push('/_styleguide')
    const host = await mountSg()
    await host.get('[data-testid="sg-theme-toggle"]').trigger('click') // → dark
    // the writer is a router.replace — let the navigation land
    await new Promise((r) => setTimeout(r, 20))
    await nextTick()
    expect(document.documentElement.getAttribute('data-theme')).toBe('dark')
    expect(setSpy).not.toHaveBeenCalledWith('theme', expect.anything())
    host.unmount()
    expect(document.documentElement.getAttribute('data-theme')).toBe('light')
    setSpy.mockRestore()
  })
})

describe('StyleguideView — query writers + the robots meta', () => {
  it('toggling a flag off leaves NO bare query key behind', async () => {
    await router.push('/_styleguide?sg-scale=1')
    const host = await mountSg()
    await host.get('[data-testid="sg-scale-toggle"]').trigger('click') // off
    // the writer is a router.replace — let the navigation land
    await new Promise((r) => setTimeout(r, 20))
    await nextTick()
    expect('sg-scale' in router.currentRoute.value.query).toBe(false)
    host.unmount()
  })

  it('the robots meta is set to noindex while mounted and RESTORED to its prior content on leave', async () => {
    const meta = document.createElement('meta')
    meta.name = 'robots'
    meta.content = 'noindex, nofollow'
    document.head.append(meta)
    await router.push('/_styleguide')
    const host = await mountSg()
    expect(meta.content).toBe('noindex')
    host.unmount()
    expect(meta.content).toBe('noindex, nofollow') // RED before the fix: blindly 'index'
  })

  it('a robots meta it had to CREATE is removed on leave (not left at index)', async () => {
    await router.push('/_styleguide')
    const host = await mountSg()
    expect(document.querySelector('meta[name="robots"]')?.getAttribute('content')).toBe('noindex')
    host.unmount()
    expect(document.querySelector('meta[name="robots"]')).toBeNull()
  })

  it('P19 (fix-product-follow-ups-batch-3, item 6): .sg-rail-btn:hover sits inside @media (hover: hover) while base .sg-rail-btn sits outside', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'views', 'StyleguideView.vue'), 'utf8')
    const css = [...raw.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
      .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
      .join('\n')
    const hoverBlocks: string[] = []
    let outside = ''
    let i = 0
    while (i < css.length) {
      const m = /@media\s*\(hover:\s*hover\)\s*\{/g
      m.lastIndex = i
      const hit = m.exec(css)
      if (!hit) {
        outside += css.slice(i)
        break
      }
      outside += css.slice(i, hit.index)
      let depth = 1
      let j = hit.index + hit[0].length
      while (j < css.length && depth > 0) {
        if (css[j] === '{') depth++
        else if (css[j] === '}') depth--
        j++
      }
      hoverBlocks.push(css.slice(hit.index + hit[0].length, j - 1))
      i = j
    }
    const inside = hoverBlocks.join('\n')
    expect(inside, '.sg-rail-btn:hover sits inside @media (hover: hover)').toMatch(/\.sg-rail-btn:hover\s*\{/)
    expect(outside, 'no bare .sg-rail-btn:hover outside @media (hover: hover)').not.toMatch(/\.sg-rail-btn:hover/)
    expect(outside, 'base .sg-rail-btn rule stays outside @media (hover: hover)').toMatch(/\.sg-rail-btn\s*\{/)
    expect(inside, 'base .sg-rail-btn rule must not sit inside @media (hover: hover)').not.toMatch(/\.sg-rail-btn\s*\{/)
  })
})
