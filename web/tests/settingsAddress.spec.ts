/**
 * The address rule of Settings (openspec simplify-settings-sections, U1:
 * R6, R7, N2 to N5): one table. An address names a scope and a section; the
 * section wins, the scope follows it, and the answer says whether the
 * address has to be put right and as what.
 */
import { describe, expect, it } from 'vitest'
import { resolveSettingsAddress, type SettingsSection } from '@/lib/settingsAddress'

/** R1: the list, each entry with its scopes */
const SECTIONS: SettingsSection[] = [
  { key: 'general', label: 'General', scopes: ['project'] },
  { key: 'spaces', label: 'Spaces', scopes: ['global'] },
  { key: 'virtual-projects', label: 'Virtual projects', scopes: ['global'] },
  { key: 'reports', label: 'Reports', scopes: ['project'] },
  { key: 'filters', label: 'Filter groups', scopes: ['project'] },
  { key: 'labels', label: 'Labels and properties', scopes: ['global', 'project'] },
  { key: 'defects', label: 'Defect verification', scopes: ['global', 'project'] },
  { key: 'detection-policy', label: 'Detection policy', scopes: ['project'] },
  { key: 'detectors', label: 'JS detectors', scopes: ['project'] },
  { key: 'requirements', label: 'Requirement sources', scopes: ['global', 'project'] },
  { key: 'milestones', label: 'Milestone sources', scopes: ['global', 'project'] },
  { key: 'links', label: 'Link types', scopes: ['global'] },
  { key: 'variables', label: 'Template variables', scopes: ['global'] },
  { key: 'server', label: 'Server', scopes: ['global'] },
]

type Query = Record<string, string>

const resolve = (query: Query) => resolveSettingsAddress(query, SECTIONS)

/** the page an address opens, as `scope/section`, or `preferences/<page>` */
function opens(query: Query): string {
  const r = resolve(query)
  return 'preferences' in r ? `preferences/${r.preferences}` : `${r.scope}/${r.section}`
}

/** the query the address is put right to; null: it stands */
function replaced(query: Query): Query | null {
  const r = resolve(query)
  return 'preferences' in r ? null : r.replace
}

/** the 36 addresses of before: 12 sections at three scopes; what each opens */
const OLD: Array<[section: string, atProject: string, atGlobal: string]> = [
  ['general', 'project/general', 'global/server'],
  ['links', 'project/general', 'global/links'],
  ['defects', 'project/defects', 'global/defects'],
  ['labels', 'project/labels', 'global/labels'],
  ['requirements', 'project/requirements', 'global/requirements'],
  ['milestones', 'project/milestones', 'global/milestones'],
  ['detectors', 'project/detectors', 'project/detectors'],
  ['detection-policy', 'project/detection-policy', 'project/detection-policy'],
  ['filters', 'project/filters', 'project/filters'],
  ['variables', 'global/variables', 'global/variables'],
  ['spaces', 'global/spaces', 'global/spaces'],
  ['virtual-projects', 'global/virtual-projects', 'global/virtual-projects'],
]

/** the address of a page, the project kept */
const addressOf = (page: string): Query => {
  const [scope, section] = page.split('/')
  return { scope: scope!, section: section!, project: 'demo' }
}

describe('the 36 old addresses', () => {
  for (const [section, atProject, atGlobal] of OLD) {
    for (const [scope, page] of [
      ['project', atProject],
      ['global', atGlobal],
      ['space', 'global/spaces'],
    ] as const) {
      it(`${section} at ${scope} opens ${page}`, () => {
        const query: Query = { scope, section, project: 'demo', ...(scope === 'space' ? { space: 'sp1' } : {}) }
        expect(opens(query)).toBe(page)
        const stands = page === `${scope}/${section}`
        expect(replaced(query)).toEqual(stands ? null : addressOf(page))
      })
    }
  }
})

describe('an address without a section, or with an unknown one (N2)', () => {
  it.each<[Query, string, Query | null]>([
    [{}, 'project/general', null],
    [{ project: 'demo' }, 'project/general', null],
    [{ scope: 'project' }, 'project/general', null],
    [{ scope: 'global' }, 'global/spaces', null],
    [{ scope: 'space' }, 'global/spaces', { scope: 'global', section: 'spaces' }],
    [{ section: 'nope' }, 'project/general', { section: 'general' }],
    [{ scope: 'global', section: 'nope' }, 'global/spaces', { scope: 'global', section: 'spaces' }],
    [{ scope: 'nope', section: 'labels' }, 'project/labels', { section: 'labels' }],
    [{ scope: 'space', space: 'sp1', section: 'nope' }, 'global/spaces', { scope: 'global', section: 'spaces' }],
  ])('%o opens %s', (query, page, right) => {
    expect(opens(query)).toBe(page)
    expect(replaced(query)).toEqual(right)
  })

  it('a section of the list without a scope opens at the scope that has it', () => {
    expect(replaced({ section: 'server' })).toEqual({ scope: 'global', section: 'server' })
    expect(replaced({ scope: 'global', section: 'reports' })).toEqual({ scope: 'project', section: 'reports' })
    expect(replaced({ section: 'variables', project: 'demo' })).toEqual({ scope: 'global', section: 'variables', project: 'demo' })
    expect(replaced({ section: 'links' })).toEqual({ section: 'general' })
  })
})

describe('the older redirects follow the list (N3)', () => {
  it.each<[Query, string]>([
    [{ tab: 'admin' }, 'global/server'],
    [{ tab: 'admin', section: 'runtime' }, 'global/server'],
    [{ tab: 'admin', scope: 'project' }, 'global/server'],
    [{ tab: 'admin', scope: 'space', space: 'sp1' }, 'global/spaces'],
    [{ tab: 'admin', section: 'nope' }, 'global/server'],
    [{ tab: 'admin', section: 'general' }, 'global/server'],
    [{ tab: 'admin', section: 'labels' }, 'global/labels'],
    [{ tab: 'project' }, 'project/general'],
    [{ tab: 'project', section: 'labels' }, 'project/labels'],
    [{ section: 'runtime' }, 'global/server'],
    [{ scope: 'project', section: 'runtime' }, 'global/server'],
    [{ scope: 'global', section: 'runtime' }, 'global/server'],
    [{ scope: 'space', section: 'runtime' }, 'global/spaces'],
    [{ section: 'integrations' }, 'global/variables'],
    [{ scope: 'global', section: 'integrations' }, 'global/variables'],
    [{ scope: 'space', section: 'integrations' }, 'global/spaces'],
    [{ section: 'members' }, 'project/general'],
    [{ scope: 'global', section: 'gates' }, 'global/server'],
    [{ scope: 'project', section: 'danger' }, 'project/general'],
    [{ scope: 'space', section: 'danger' }, 'global/spaces'],
    [{ tab: 'user' }, 'preferences/appearance'],
    [{ section: 'preferences' }, 'preferences/appearance'],
    [{ scope: 'global', section: 'tokens' }, 'preferences/tokens'],
    [{ scope: 'space', section: 'sessions' }, 'preferences/sessions'],
    [{ section: 'notifications' }, 'preferences/notifications'],
  ])('%o opens %s', (query, page) => {
    expect(opens(query)).toBe(page)
  })

  it('tab leaves the address, with and without a section', () => {
    expect(replaced({ tab: 'admin' })).toEqual({ scope: 'global', section: 'server' })
    expect(replaced({ tab: 'admin', section: 'labels' })).toEqual({ scope: 'global', section: 'labels' })
    expect(replaced({ tab: 'project', section: 'labels' })).toEqual({ section: 'labels' })
  })

  it('keeps the other keys and drops the prototype chain', () => {
    const query = { tab: 'admin', show: 'hidden', ...(JSON.parse('{"constructor":"x","prototype":"y"}') as Query) }
    const right = replaced(query)!
    expect(right).toEqual({ scope: 'global', section: 'server', show: 'hidden' })
    expect(Object.hasOwn(right, 'constructor')).toBe(false)
    expect(Object.hasOwn(right, 'prototype')).toBe(false)
  })
})

describe('the detection policy focus (N5)', () => {
  it('a well-formed focus survives the move to Project', () => {
    expect(replaced({ scope: 'global', section: 'detection-policy', focus: 'js:p.x', project: 'demo' })).toEqual({
      scope: 'project',
      section: 'detection-policy',
      focus: 'js:p.x',
      project: 'demo',
    })
  })

  it('a well-formed focus at Project leaves the address alone', () => {
    expect(replaced({ section: 'detection-policy', focus: 'case_top' })).toBeNull()
  })

  it('a malformed focus is dropped, on the move and without one', () => {
    expect(replaced({ section: 'detection-policy', focus: 'DET-2S4RW67' })).toEqual({ section: 'detection-policy' })
    expect(replaced({ scope: 'global', section: 'detection-policy', focus: 'DET-2S4RW67' })).toEqual({
      scope: 'project',
      section: 'detection-policy',
    })
  })

  it('another section keeps its focus as it came', () => {
    expect(replaced({ section: 'detectors', focus: 'nonsense' })).toBeNull()
  })
})

it('an address put right stands', () => {
  const queries: Query[] = [
    ...OLD.flatMap(([section]) => ['project', 'global', 'space'].map((scope) => ({ scope, section, project: 'demo' }))),
    { tab: 'admin' },
    { tab: 'project' },
    { section: 'runtime' },
    { section: 'nope' },
    { scope: 'space' },
  ]
  for (const query of queries) {
    const right = replaced(query)
    if (right) expect(replaced(right), JSON.stringify(query)).toBeNull()
  }
})
