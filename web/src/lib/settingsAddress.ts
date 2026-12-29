/**
 * The address rule of Settings (openspec simplify-settings-sections, R6,
 * R7, N2 to N5): what a `/settings` address opens, and what it has to be put
 * right to. Pure: the list of sections is SettingsView's and comes in.
 *
 * THE SECTION WINS over its scope: a section the named scope does not have
 * opens at the scope that has it. `space`, a scope of before, opens Global,
 * Spaces whatever its section says; `tab=admin` names Global whatever
 * `scope` says; the personal sections left for Preferences. The project
 * stays in the address at either scope.
 */
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { isWellFormedType } from '@/components/settings/detectionPolicy'

export type SettingsScope = 'project' | 'global'

export interface SettingsSection {
  key: string
  label: string
  /** the scopes that can change it */
  scopes: readonly SettingsScope[]
}

export type SettingsAddress =
  | {
      /** the Preferences page a personal section moved to */
      preferences: string
    }
  | {
      scope: SettingsScope
      section: string
      /** the query the address is put right to; null: it stands */
      replace: Record<string, string> | null
    }

/** retired section keys → their Preferences home */
const PERSONAL: Record<string, string> = {
  preferences: 'appearance',
  tokens: 'tokens',
  sessions: 'sessions',
  notifications: 'notifications',
}

/** retired section keys → what they stand for (`links` and `general` moved
 *  by scope: below) */
const ALIAS: Record<string, string> = {
  runtime: 'server',
  integrations: 'variables',
  members: 'general',
  gates: 'general',
  danger: 'general',
}

const text = (v: unknown): string => (typeof v === 'string' ? v : '')

export function resolveSettingsAddress(
  query: Record<string, unknown>,
  sections: readonly SettingsSection[],
): SettingsAddress {
  const tab = text(query.tab)
  const rawScope = text(query.scope)
  const rawSection = text(query.section)

  const personal = PERSONAL[rawSection]
  if (personal) return { preferences: personal }

  const space = tab !== 'admin' && rawScope === 'space'
  const named: SettingsScope = tab === 'admin' || rawScope === 'global' ? 'global' : 'project'

  let key = ALIAS[rawSection] ?? rawSection
  // the old General and Links, by the scope that was named: the runtime
  // settings are Server's, the project's repository is General's
  if (key === 'general' && named === 'global') key = 'server'
  if (key === 'links' && named === 'project') key = 'general'
  let section = sections.find((s) => s.key === key)

  // the tab of before speaks only where the address names no section
  if (!section && tab === 'user') return { preferences: 'appearance' }
  if (!section && tab === 'admin') section = sections.find((s) => s.key === 'server')
  if (!section && tab === 'project') section = sections.find((s) => s.key === 'general')
  if (space) section = sections.find((s) => s.key === 'spaces')

  let scope: SettingsScope = named
  if (section && !section.scopes.includes(named)) scope = section.scopes[0]!
  section ??= sections.find((s) => s.scopes.includes(scope))!

  const focus = text(query.focus)
  // a focus names a row of the detection policy; a malformed one is junk
  const junkFocus = section.key === 'detection-policy' && focus !== '' && !isWellFormedType(focus)

  // what the address says, where it says anything, against what opens
  const scopeStands = rawScope === '' ? scope === 'project' : rawScope === scope
  const sectionStands = rawSection === '' || rawSection === section.key
  if (!tab && !space && scopeStands && sectionStands && !junkFocus && query.space === undefined) {
    return { scope, section: section.key, replace: null }
  }

  const next = new Map<string, string>()
  for (const [k, v] of Object.entries(query)) {
    if (v === undefined || v === null || v === '' || !isSafeQueryKey(k)) continue
    if (['tab', 'scope', 'section', 'space'].includes(k) || (junkFocus && k === 'focus')) continue
    next.set(k, String(v))
  }
  // a scope is written where the address has to say it: at Global, and where
  // it named another
  if (scope === 'global') next.set('scope', 'global')
  else if (['project', 'global', 'space'].includes(rawScope)) next.set('scope', 'project')
  if (rawSection || tab || space) next.set('section', section.key)
  return { scope, section: section.key, replace: Object.fromEntries(next) }
}
