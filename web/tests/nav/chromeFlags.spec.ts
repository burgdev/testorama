/**
 * chromeFlags' law tests (add-design-system S-N, DESIGN.md §7.4): the
 * per-route chrome table (every decided row), the query-preservation
 * contract (`withFlags`), the zen-capable set, and L20's single-writer
 * rule (the flag literals live only here).
 */
import { describe, expect, it } from 'vitest'
import {
  CHROME_FLAGS,
  COMPARE_ROUTES,
  ZEN_ROUTES,
  chromeOf,
  dropDeepLinkFlags,
  dropZenFlags,
  flagValue,
  isSafeQueryKey,
  navColumnOff,
  withFlags,
} from '@/lib/chromeFlags'

describe('chromeOf — the §7.4 per-route table', () => {
  it('report ?nav=0 is EMBED, unchanged (the external contract)', () => {
    expect(chromeOf({ name: 'testrun-report', query: { nav: '0' } })).toEqual({ embed: true, zen: false })
  })

  it('any route ?embed=1 is EMBED (the metrics iframe contract)', () => {
    expect(chromeOf({ name: 'testruns', query: { embed: '1' } })).toEqual({ embed: true, zen: false })
    expect(chromeOf({ name: 'defects', query: { embed: '1' } })).toEqual({ embed: true, zen: false })
  })

  it('route meta.bare is EMBED (the pre-existing bare routes)', () => {
    expect(chromeOf({ name: 'login', query: {}, meta: { bare: true } })).toEqual({ embed: true, zen: false })
  })

  it('board ?nav=0 is ZEN (the read-only alias of ?zen=1), not embed', () => {
    expect(chromeOf({ name: 'board', query: { nav: '0' } })).toEqual({ embed: false, zen: true })
    expect(chromeOf({ name: 'board', query: { nav: '0', tv: '1' } })).toEqual({ embed: false, zen: true })
  })

  it('defect-detail ?nav=0 is ZEN (the alias), full=1 keeps its own meaning', () => {
    expect(chromeOf({ name: 'defect-detail', query: { nav: '0', full: '1' } })).toEqual({ embed: false, zen: true })
  })

  it('?zen=1 is zen exactly on ZEN_ROUTES surfaces', () => {
    for (const name of ZEN_ROUTES) {
      expect(chromeOf({ name, query: { zen: '1' } }).zen, `${name} is zen-capable`).toBe(true)
    }
    // settings and lists of lists do not get zen (§7.6)
    expect(chromeOf({ name: 'settings', query: { zen: '1' } }).zen).toBe(false)
    expect(chromeOf({ name: 'testruns', query: { zen: '1' } }).zen).toBe(false)
  })

  it('zen inside embed is a NO-OP (embed already has no chrome)', () => {
    expect(chromeOf({ name: 'testrun-report', query: { nav: '0', zen: '1' } })).toEqual({ embed: true, zen: false })
    expect(chromeOf({ name: 'board', query: { embed: '1', nav: '0' } })).toEqual({ embed: true, zen: false })
  })

  it('compare ?nav=0 is the FOURTH meaning (the nav column) — neither embed nor zen', () => {
    for (const name of COMPARE_ROUTES) {
      expect(chromeOf({ name, query: { nav: '0' } }), `${name} nav=0 is the navcol alias`).toEqual({
        embed: false,
        zen: false,
      })
    }
  })

  it('navColumnOff reads ?navcol=0 and the compare nav=0 alias', () => {
    expect(navColumnOff({ name: 'report-compare', query: { navcol: '0' } })).toBe(true)
    expect(navColumnOff({ name: 'report-compare', query: { nav: '0' } })).toBe(true)
    expect(navColumnOff({ name: 'report-compare', query: {} })).toBe(false)
    expect(navColumnOff({ name: 'board', query: { nav: '0' } })).toBe(false) // a board's nav=0 is ZEN
  })

  it('the default shell: nothing off', () => {
    expect(chromeOf({ name: 'defects', query: {} })).toEqual({ embed: false, zen: false })
  })
})

describe('CHROME_FLAGS + withFlags — query preservation is a contract', () => {
  it('the session flags are the §7.4 set', () => {
    expect([...CHROME_FLAGS]).toEqual(['zen', 'tv', 'fs', 'embed', 'nav', 'navcol', 'show'])
  })

  it('a same-route write keeps every flag and applies the patch (undefined removes)', () => {
    const from = { name: 'board', query: { zen: '1', tv: '1', filter: 'env==prod', tab: 'a' } }
    expect(withFlags(from, { filter: 'env==staging', tab: undefined })).toEqual({
      zen: '1',
      tv: '1',
      filter: 'env==staging',
    })
  })

  it('a CROSS-route write drops fs always', () => {
    const from = { name: 'testrun-report', query: { fs: 'trace:rid1', zen: '1', show: 'hidden' } }
    expect(withFlags(from, { q: 'x' }, { name: 'defects' })).toEqual({ zen: '1', show: 'hidden', q: 'x' })
  })

  it('a cross-route write keeps zen only onto a ZEN_ROUTES target, and drops the surface-bound nav/tv', () => {
    const from = { name: 'board', query: { nav: '0', tv: '1', zen: '1', fs: 'trace:r' } }
    // onto the defects surface (zen-capable): zen survives, nav/tv/fs drop
    expect(withFlags(from, {}, { name: 'defects' })).toEqual({ zen: '1' })
    // onto settings (not zen-capable): zen drops too
    expect(withFlags(from, {}, { name: 'settings' })).toEqual({})
  })

  it('a same-name write never drops flags even with a target given', () => {
    const from = { name: 'defects', query: { zen: '1', fs: 'trace:r' } }
    expect(withFlags(from, { s: 'id1' }, { name: 'defects' })).toEqual({ zen: '1', fs: 'trace:r', s: 'id1' })
  })

  it('array-valued query entries take their first string (vue-router grammar)', () => {
    expect(withFlags({ name: 'defects', query: { q: ['a', 'b'], zen: '1' } }, {})).toEqual({ q: 'a', zen: '1' })
  })

  it('flagValue: the on literal, undefined for off (L20 lives in one file)', () => {
    expect(flagValue(true)).toBe('1')
    expect(flagValue(false)).toBeUndefined()
  })
})

describe('the base-entry + zen-exit queries', () => {
  it('dropDeepLinkFlags drops zen, its nav alias and fs — keeps the surface state', () => {
    expect(dropDeepLinkFlags({ zen: '1', tv: '1', fs: 'trace:r1', full: '1', q: 'x' })).toEqual({
      tv: '1',
      full: '1',
      q: 'x',
    })
  })

  it('dropZenFlags drops zen and ONLY the alias nav — tv/full stay (§7.6)', () => {
    expect(dropZenFlags({ name: 'board', query: { nav: '0', tv: '1', zen: '1', q: 'x' } })).toEqual({
      tv: '1',
      q: 'x',
    })
    // a plain ?zen=1 exit keeps nav absent (nothing to drop)
    expect(dropZenFlags({ name: 'defects', query: { zen: '1', q: 'x' } })).toEqual({ q: 'x' })
    // the report's nav=0 is EMBED, never dropped by a zen exit (zen is a
    // no-op there — but the helper must not eat the embed flag)
    expect(dropZenFlags({ name: 'testrun-report', query: { nav: '0' } })).toEqual({ nav: '0' })
  })
})

describe('fix-codeql-spa-sweep M1 — isSafeQueryKey & withFlags prototype-key guard', () => {
  it('isSafeQueryKey rejects __proto__, constructor, prototype and admits normal keys', () => {
    expect(isSafeQueryKey('__proto__')).toBe(false)
    expect(isSafeQueryKey('constructor')).toBe(false)
    expect(isSafeQueryKey('prototype')).toBe(false)
    expect(isSafeQueryKey('zen')).toBe(true)
    expect(isSafeQueryKey('filter')).toBe(true)
    expect(isSafeQueryKey('v.label.env')).toBe(true)
    // promise is strictly bounded to the three prototype-chain keys
    expect(isSafeQueryKey('toString')).toBe(true)
  })

  it('withFlags drops __proto__, constructor, prototype from from.query and patch while preserving legitimate params', () => {
    const hostileQuery = JSON.parse(
      '{"__proto__":{"polluted":"yes"},"constructor":"x","prototype":"y","zen":"1","filter":"verdict==failed"}',
    ) as Record<string, unknown>
    const hostilePatch = JSON.parse(
      '{"__proto__":"evil","constructor":"c","prototype":"p","show":"hidden"}',
    ) as Record<string, string | undefined>

    const outFrom = withFlags({ name: 'board', query: hostileQuery })
    expect(outFrom).toEqual({ zen: '1', filter: 'verdict==failed' })
    expect(Object.hasOwn(outFrom, '__proto__')).toBe(false)
    expect(Object.hasOwn(outFrom, 'constructor')).toBe(false)
    expect(Object.hasOwn(outFrom, 'prototype')).toBe(false)
    expect(Object.getPrototypeOf(outFrom)).toBe(Object.prototype)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()

    const outPatch = withFlags({ name: 'board', query: { zen: '1' } }, hostilePatch)
    expect(outPatch).toEqual({ zen: '1', show: 'hidden' })
    expect(Object.hasOwn(outPatch, '__proto__')).toBe(false)
    expect(Object.hasOwn(outPatch, 'constructor')).toBe(false)
    expect(Object.hasOwn(outPatch, 'prototype')).toBe(false)
    expect(Object.getPrototypeOf(outPatch)).toBe(Object.prototype)

    const hostileArr = JSON.parse('{"__proto__":["a","b"],"tv":"1"}') as Record<string, unknown>
    const outArr = withFlags({ name: 'board', query: hostileArr })
    expect(outArr).toEqual({ tv: '1' })
    expect(Object.hasOwn(outArr, '__proto__')).toBe(false)
    expect(Object.getPrototypeOf(outArr)).toBe(Object.prototype)
  })
})
