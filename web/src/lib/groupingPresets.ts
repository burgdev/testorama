/**
 * groupingPresets (fix-dashboards-grouping): the TorFilter
 * saved-favorites precedent applied to the grouping dimension picker —
 * the store CRUD (named, one-click, deep-linkable presets; personal =
 * the viewer's favorites, project = maintainer-published templates)
 * and the BUILT-IN template gallery derived from the project's live
 * registries ("by verdict", "by environment", "by platform + branch").
 *
 * Applying a preset writes the surface's URL state (?group_by=) — the
 * HOST owns the URL; the picker gallery only emits the value. An
 * applied preset is therefore deep-linkable exactly like a filter
 * favorite.
 */
import { api } from '@/api/client'
import type { GroupingPreset, GroupingPresetInput } from '@/api/types'
import type { FieldRegistries } from '@/lib/filterContexts'

export type { GroupingPreset, GroupingPresetInput }

const base = (project: string): string =>
  `/api/v1/projects/${encodeURIComponent(project)}/grouping-presets`

/** the presets a viewer sees, optionally narrowed to one surface */
export async function fetchGroupingPresets(
  project: string,
  context?: 'testruns' | 'dashboard',
): Promise<GroupingPreset[]> {
  const q = context ? `?context=${context}` : ''
  const env = await api<{ data: GroupingPreset[] | null }>(`${base(project)}${q}`)
  return env.data ?? []
}

/** save a named grouping (scope omitted = personal favorite) */
export async function saveGroupingPreset(
  project: string,
  input: GroupingPresetInput,
): Promise<GroupingPreset> {
  const env = await api<{ data: GroupingPreset }>(base(project), {
    method: 'POST',
    body: {
      name: input.name,
      context: input.context,
      groupBy: input.groupBy,
      scope: input.scope ?? 'personal',
      favorite: input.favorite ?? true,
      position: input.position ?? 0,
    },
  })
  return env.data
}

/** patch a preset (rename, re-group, star, re-position, re-scope) */
export async function updateGroupingPreset(
  project: string,
  id: string,
  patch: Partial<Pick<GroupingPreset, 'name' | 'groupBy' | 'scope' | 'favorite' | 'position'>>,
): Promise<GroupingPreset> {
  const env = await api<{ data: GroupingPreset }>(`${base(project)}/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: patch,
  })
  return env.data
}

/** the one-click star toggle (favorites lead the gallery) */
export async function setGroupingPresetFavorite(
  project: string,
  id: string,
  favorite: boolean,
): Promise<GroupingPreset> {
  return updateGroupingPreset(project, id, { favorite })
}

/** remove a preset */
export async function deleteGroupingPreset(project: string, id: string): Promise<void> {
  await api(`${base(project)}/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/** one built-in gallery row: a common grouping derived from the
 *  registries (never invented — every key exists in the picker's own
 *  vocabulary) */
export interface GroupingTemplate {
  name: string
  groupBy: string
  builtin: true
}

/** the built-in template gallery (fix-dashboards-grouping): derived
 *  from the project's LIVE registries so a project without env
 *  properties offers no env template — the honest form, the same law
 *  as the picker vocabulary itself (settings-defined only). */
export function builtinGroupingTemplates(registries: FieldRegistries): GroupingTemplate[] {
  const out: GroupingTemplate[] = [{ name: 'by verdict', groupBy: 'verdict', builtin: true }]
  // environment: the first env-group property (env.* — bare keys are
  // the env group by the picker's classification law)
  const envKey = registries.propertyKeys.find((k) => k.key.startsWith('env.'))?.key
  if (envKey) out.push({ name: 'by environment', groupBy: envKey, builtin: true })
  // platform + branch: the composite board when both dimensions exist
  // (a property key first, else a registry label kind — explicit parens:
  // ?? binds tighter than ?: and the first draft silently mis-picked)
  const platform = registries.propertyKeys.find((k) => k.key === 'platform' || k.key === 'env.platform')?.key
    ?? (registries.labelKinds.some((k) => k.kind === 'platform') ? 'label.platform' : undefined)
  const branch = registries.propertyKeys.find((k) => k.key === 'branch' || k.key === 'env.branch')?.key
    ?? (registries.labelKinds.some((k) => k.kind === 'branch') ? 'label.branch' : undefined)
  if (platform && branch) {
    out.push({ name: 'by platform + branch', groupBy: `${platform},${branch}`, builtin: true })
  }
  return out
}
