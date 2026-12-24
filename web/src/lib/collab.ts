/**
 * collab.ts (add-case-collaboration slice 2.x): pure principal helpers
 * for the case-collaboration surfaces. The server decides everything
 * (scopes, author-only edits, exactly-one owner); these mirrors only
 * keep the UI from offering actions the server would refuse — the
 * server's word is final on every click.
 *
 * Actor strings mirror internal/auth Principal.Actor(): "user:<id>",
 * "key:<id>", "admin", "anonymous" — the SAME string the comment rows
 * carry in `author`, so "may I edit this" is an equality check.
 */
import type { MeProfile } from '@/api/types'

/** the caller's actor string ('' when unknown; comment rows compare by
 *  equality against this) */
export function myActor(profile: MeProfile | null): string {
  if (!profile) return ''
  if (profile.user) return `user:${profile.user.id}`
  if ((profile.kind === 'user' || profile.kind === 'key') && profile.id) {
    return `${profile.kind}:${profile.id}`
  }
  if (profile.kind) return profile.kind
  return ''
}

/** comments:write for this project (the editor bundle; admins and the
 *  auth=none anonymous-admin inherit) — gates the composer, member
 *  writes and assign-me */
export function canCollabWrite(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const inProject = profile.projects?.find((p) => p.project === project)
  const scopes = [...(inProject?.scopes ?? []), ...(profile.scopes ?? [])]
  return scopes.includes('comments:write') || scopes.includes('*') || scopes.includes('*:*')
}

/** the maintainer gate (dashboards design 2.5, mirrors the server's
 *  SharedWrite = GrantsIn(project, project-settings:write)): can the
 *  caller create/publish PROJECT dashboards? Admins inherit; a scoped
 *  principal needs the scope ON THIS PROJECT. Accepts both MeProject
 *  rows and flat bare-id project summaries. ONE home (review fix:
 *  was triplicated in the two dashboard views). */
export function canMaintainProject(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const me = profile.projects?.find((x) => x.project === project)
  if (me) return me.scopes.includes('project-settings:write')
  const scopes = profile.scopes ?? []
  if (scopes.includes('project-settings:write')) {
    // flat-summary principals list their projects as bare ids; session
    // rows carry the full MeProject — accept both shapes
    const scoped = (profile.projects ?? []) as unknown as (string | { project: string })[]
    return scoped.length === 0 || scoped.some((x) => (typeof x === 'string' ? x === project : x.project === project))
  }
  if (scopes.includes('*') || scopes.includes('*:*')) {
    // a wildcard principal maintains only when UNSCOPED (all projects)
    const scoped = (profile.projects ?? []) as unknown as (string | { project: string })[]
    return scoped.length === 0
  }
  return false
}

/** the maintainer+ marker (comment moderation of other authors' rows):
 *  project-settings:write in this project, or the admin kinds */
export function canModerateCollab(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const inProject = profile.projects?.find((p) => p.project === project)
  const scopes = [...(inProject?.scopes ?? []), ...(profile.scopes ?? [])]
  return scopes.includes('project-settings:write') || scopes.includes('*') || scopes.includes('*:*')
}

/** the triage plane (add-custom-patterns §7, the customs verbs'
 *  gate — mirrors the server's defects:write): can this reader
 *  author/retire custom patterns and result-defect links? Admins and
 *  the auth=none anonymous-admin inherit; a scoped principal needs
 *  defects:write ON THIS PROJECT (or a wildcard). ONE home (the UX
 *  re-review's P1-7: the registry section's verbs and the result
 *  links' verbs gate through the SAME predicate, never a fork). */
export function canTriageDefects(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const inProject = profile.projects?.find((p) => p.project === project)
  const scopes = [...(inProject?.scopes ?? []), ...(profile.scopes ?? [])]
  return scopes.includes('defects:write') || scopes.includes('*') || scopes.includes('*:*')
}

/** the run-lifecycle write gate (add-pin-to-cli-and-ui, mirrors the
 *  server's testruns:write on the pin/unpin routes — the same lane as
 *  run close): can this reader keep a run forever? Admins and the
 *  auth=none anonymous-admin inherit; a scoped principal needs the
 *  scope ON THIS PROJECT (a project row's scopes or a flat principal's
 *  scope set naming the project); a wildcard carries it only when
 *  UNSCOPED (canMaintainProject's law — a scoped wildcard key holds
 *  exactly its projects). Hidden, never disabled: a reader without it
 *  never gets it from the server, so the UI does not offer it — the
 *  server's 403 stays the final word on every click. */
export function canPinRun(profile: MeProfile | null, project: string): boolean {
  if (!profile) return false
  if (profile.global_admin || profile.user?.is_admin) return true
  if (profile.kind === 'admin' || profile.kind === 'anonymous') return true
  const me = profile.projects?.find((x) => x.project === project)
  if (me) return me.scopes.includes('testruns:write')
  const scopes = profile.scopes ?? []
  const scoped = (profile.projects ?? []) as unknown as (string | { project: string })[]
  if (scopes.includes('testruns:write')) {
    // flat-summary principals list their projects as bare ids; session
    // rows carry the full MeProject — accept both shapes
    return scoped.length === 0 || scoped.some((x) => (typeof x === 'string' ? x === project : x.project === project))
  }
  if (scopes.includes('*') || scopes.includes('*:*')) {
    // a wildcard principal pins only when UNSCOPED (all projects)
    return scoped.length === 0
  }
  return false
}

/** the user id behind the principal ('' for actor kinds without one —
 *  assign-me needs a real user row to reference) */
export function myUserId(profile: MeProfile | null): string {
  return profile?.user?.id ?? ''
}
