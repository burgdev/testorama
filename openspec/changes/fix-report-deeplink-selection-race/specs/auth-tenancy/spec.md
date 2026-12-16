# auth-tenancy Specification (delta)

## MODIFIED Requirements

### Requirement: Spaces in every project URL
The web UI SHALL carry a space segment in EVERY project-scoped SPA URL —
`/spaces/{space}/projects/{project}/…` — including the default space
(the reserved `general` segment names ungrouped projects). Flat
project paths (`/projects/{p}/…`) SHALL redirect TO their space-scoped
form (resolving the project's own space from the visibility-scoped
projects listing; unknown projects degrade to `general` — the server's
URL grammar heals or misses honestly), never away from it. The rest of
the path, the query and the hash SHALL ride the redirect verbatim. The
segment grammar SHALL mirror the server's URL law: space id or slug
interchangeably, `general` reserved; the SPA treats the segment as
opaque and reuses the current URL's segment for same-project
navigation. API calls SHALL NOT change (the space is URL routing
only); the server's 301 project-URL redirect stays. The reversed redirect SHALL answer every
change of the route that lands on the flat URL while its resolver is
still the matched view — the query and the hash read at that moment — so
a navigation that supersedes a pending redirect (a same-document fragment
link, a back or forward onto the flat URL) is followed by its own
redirect, never left on a spent one; a route change that leaves the flat
URL is not the resolver's to answer.

#### Scenario: A grouped project's URL
- **WHEN** a project belongs to space `sp1` and any project page opens
- **THEN** the URL is `/spaces/sp1/projects/{p}/…` and every internal
  link onto that project carries the same space segment

#### Scenario: The default space is in the URL
- **WHEN** a project belongs to no space
- **THEN** its URLs use the reserved `general` segment
  (`/spaces/general/projects/{p}/…`) like any other space

#### Scenario: The reversed redirect
- **WHEN** a flat project URL is visited (`/projects/{p}/testruns`,
  an old bookmark or history entry)
- **THEN** the SPA redirects to `/spaces/{space}/projects/{p}/testruns`
  with `{space}` the project's own space, the query and hash preserved

#### Scenario: A navigation supersedes the reversed redirect
- **WHEN** a flat project URL has mounted its resolver, the resolver's
  redirect is still resolving, and a navigation lands on that same flat
  URL carrying a hash or query change
- **THEN** the resolver issues its redirect again for the new route: the
  space-scoped URL carries that hash and query, and the destination view
  mounts with them; a navigation that leaves the flat URL instead lands
  on its own record, unanswered by the resolver

#### Scenario: Space-scoped URLs resolve directly
- **WHEN** a space-scoped URL is visited or reloaded
- **THEN** it resolves its route directly (no redirect strips the space
  segment) and the server's canonical 301 heals stale shapes first
