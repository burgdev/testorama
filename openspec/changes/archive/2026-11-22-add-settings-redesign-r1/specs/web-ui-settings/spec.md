# web-ui-settings Specification (delta: add-settings-redesign)

## MODIFIED Requirements

### Requirement: Four settings planes with stated-source resolution
The platform SHALL store settings on four planes — global (admin
runtime settings + template vars), space (a per-space KV covering the
space's member projects; single-level project containers, `add-spaces`),
project (a per-project KV plus the surfaces the requirements change
started: extraction config, metrics settings, label registry, filter
groups, project vars) and user (per-principal preferences server-side)
— and every effective-settings read SHALL resolve overlapping keys in
the order user > project > space > global > built-in default, stating
each value's source. The seam SHALL treat the planes as a LIST
(extensible by design). The space plane SHALL fill only member
projects; an ungrouped project resolves user > project > global >
built-in. The space KV surface SHALL be admin-bundled (`spaces:read` /
`spaces:write`). The user plane SHALL refuse every write — `PUT`,
delete-all, per-key delete and import — from the shared `anonymous`
principal (auth=none), answer its list and export empty, and SHALL
cap each value at 4 KiB.

#### Scenario: Resolution order
- **WHEN** a principal carries a theme pref, the project sets density, the project's space sets `default_project`, and a global `ui.theme` settings row exists
- **THEN** the effective read answers theme from `user`, density from `project`, `default_project` from `space`, and a theme-less principal answers `global` — never silently merged

#### Scenario: Ungrouped skips the space plane
- **WHEN** a project belongs to no space and the same key exists on the global plane
- **THEN** the effective read answers `global` for that key (the space plane contributes nothing)

#### Scenario: User prefs are self-service
- **WHEN** any authenticated principal reads or writes /api/v1/me/prefs
- **THEN** only its own row is reachable (no scope widens or narrows it) and unauthenticated calls refuse with 401

#### Scenario: The anonymous principal keeps no server prefs
- **WHEN** a browser on an auth=none server sends `PUT /api/v1/me/prefs`, `DELETE /api/v1/me/prefs`, `DELETE /api/v1/me/prefs/{key}` or `POST /api/v1/me/prefs/import`
- **THEN** the server answers 403 `prefs-need-identity` for each, writes nothing, and `GET /api/v1/me/prefs` and `GET /api/v1/me/prefs/export` answer empty

#### Scenario: Oversized value
- **WHEN** a `PUT /api/v1/me/prefs` carries a value larger than 4 KiB
- **THEN** the write refuses with 400 naming the key and nothing is written

## ADDED Requirements

### Requirement: Preferences and Settings are separate homes
The web UI SHALL keep personal preferences and administrative settings
in two separate homes. **Preferences** (`/preferences/:section?`) SHALL
hold everything that affects only what the current person sees or
receives (appearance, defaults, notification subscriptions) plus the
person's account surfaces (profile and password, access tokens,
sessions) and this browser's connection and data; it SHALL be reachable
from the identity menu in every auth state and SHALL carry no scope.
**Settings** SHALL hold everything that changes what others see or what
the server does, addressed by scope in the URL path:
`/settings/:topic?` (organization), `/spaces/:spaceId/settings/:topic?`
and `/spaces/:spaceId/projects/:project/settings/:topic?` (a project —
the space is always in the project URL, the app's space-first law).
The Account group SHALL be
hidden unless the person is signed in; the Settings door SHALL be shown
only to principals with a settings write capability somewhere.

#### Scenario: Preferences carry no scope chrome
- **WHEN** a signed-in user opens Preferences from the identity menu
- **THEN** the page shows the Preferences rail with no scope selector and no project picker, and the URL carries no project or scope

#### Scenario: Anonymous visitor
- **WHEN** a browser on an auth=none server opens `/preferences`
- **THEN** Appearance, Defaults and Connection & data render, the Account group is absent, and the sync status reads "Saved in this browser"

#### Scenario: Legacy links redirect
- **WHEN** a reader follows `/settings?scope=project&project=P&section=defects` or `/settings?section=tokens`
- **THEN** the router replaces the location with the project's space-scoped URL `/spaces/S/projects/P/settings/defects` (S being P's own space, resolved by the app's space-first redirect law) or `/preferences/tokens` respectively, without a history entry for the old URL

#### Scenario: The ungrouped segment has no space settings
- **WHEN** a reader opens `/spaces/general/settings` or follows a legacy `?space=general` link (the reserved segment naming ungrouped projects)
- **THEN** the router replaces the location with the organization settings at the same topic, and the scope selector never lists "general" among the spaces

### Requirement: The settings rail lists only real topics in a canonical order
The Settings rail SHALL list, under group headings (Results, Triage,
Traceability, Organization, Advanced, plus General for spaces), only the
topics that have a surface at the current scope, in one canonical order
shared by every scope, and SHALL carry a scope selector in its header.
A topic without a surface at the scope SHALL NOT render an empty-state
page. A value inherited from an outer scope SHALL state its source on
its row and link to the scope that owns it.

#### Scenario: Link types at a project
- **WHEN** an admin opens the project's settings at `/spaces/S/projects/P/settings`
- **THEN** the rail does not list Link types, and `/spaces/S/projects/P/settings/link-types` lands on the project's landing topic

#### Scenario: Inherited policy
- **WHEN** a project inherits its verification policy from the organization
- **THEN** the Defects topic shows the inherited value with "Inherited from Organization" and an "Edit at Organization" link to `/settings/defects`

#### Scenario: Read-only member
- **WHEN** a principal without settings write opens a project's settings from the project header
- **THEN** every control renders disabled under one caption stating who can change them, inherited values are read through the project-scoped effective endpoints (defects:read), and no request answers 403 on view

### Requirement: The settings save model
Preferences SHALL apply instantly with no save button and SHALL show a
sync status line ("Synced to your account", "Saved in this browser" or
"Offline · will sync") announced politely to assistive technology.
Admin scalar settings SHALL save explicitly per section through a save
bar that appears only while that section is dirty (Discard / Save).
Collection items (link types, label kinds, filter groups, spaces,
variables, sources) SHALL commit per item. A dirty section SHALL ask
once before the reader leaves the topic, switches scope or closes the
page, through the layer stack's dirty contract, never through
`window.confirm`.

#### Scenario: Theme pick
- **WHEN** a person picks Dark in Preferences → Appearance
- **THEN** the theme changes at once, no save control exists, and the status line updates

#### Scenario: Leaving a dirty section
- **WHEN** an admin edits the verification passes and clicks another rail topic without saving
- **THEN** one ask offers Discard or Keep editing, and choosing Keep editing leaves the URL and the edit untouched

### Requirement: Local-first preferences synced for signed-in users
Every preference SHALL be declared in one typed registry with a sync
class (`account` or `device`) and read through one store. The store
SHALL keep values in localStorage per owner bucket
(`testorama.prefs.v1:user:<id>`, `testorama.prefs.v1:local`,
`testorama.prefs.v1:device`) so preferences work without an account,
and SHALL sync `account` preferences per key through
`/api/v1/me/prefs` only for login-session users. On sign-in the server
value SHALL win for every key it holds, except keys written on this
browser while offline for the same user, which SHALL be pushed and
win. Keys the server lacks SHALL be seeded from the browser only
until the bucket's first completed sync; afterwards a key the server
lacks is a deletion and the preference SHALL fall back to its default
without being re-pushed. Conflicts resolve per key by last write wins
at the server, and a pending offline write beats a newer change made
on another device. When the auth probe fails for a network reason
(not 401), the browser SHALL keep the last owner's bucket with writes
pending (auth unknown), never the shared bucket, until the probe
resolves. Tabs of one browser sharing an account SHALL re-read the
bucket before writing and merge pending sets. A signed-out browser
SHALL never display the previous account's preferences. Server keys
unknown to the registry SHALL be left untouched by hydration and
per-key sync. `DELETE /api/v1/me/prefs` SHALL reset ALL of the
caller's preference keys, unknown-to-this-registry keys included.

#### Scenario: Two devices, two keys
- **WHEN** a user changes the theme on device A and the runs view on device B
- **THEN** after each device's next sync both changes hold on both devices (per-key merge, no blob overwrite)

#### Scenario: Offline edit wins on reconnect
- **WHEN** a signed-in user changes density while the server is unreachable and the server later answers
- **THEN** the pending density is pushed and kept, and the status line returns to "Synced to your account"

#### Scenario: Reset is not resurrected by another device
- **WHEN** a user resets preferences on device A and device B — signed in, its bucket synced long before — comes online within its visibility refresh
- **THEN** device B adopts the default for every key the server now lacks, pushes nothing back, and a per-key delete behaves the same

#### Scenario: Offline boot keeps the account bucket
- **WHEN** a signed-in user reloads while the server is unreachable and the /me probe fails with a network error (not 401)
- **THEN** the browser keeps the account's bucket under auth-unknown, writes made meanwhile stay pending and sync when the connection returns, and the shared bucket is never used

#### Scenario: Two tabs, one account
- **WHEN** two tabs of one cookie-mode browser hold the same signed-in account and each changes a different preference
- **THEN** both changes survive: each write re-reads the shared bucket and merges pending, and the storage event keeps the other tab current

#### Scenario: First sign-in seeds, never overwrites
- **WHEN** a person picked Light while signed out and then signs in to an account whose server prefs hold `theme: dark` and no `density`
- **THEN** the theme becomes dark and the local density value is written to the account

#### Scenario: Bearer keys stay local
- **WHEN** the browser is authenticated with an API key rather than a login session
- **THEN** preferences read and write the `local` bucket only and no `/me/prefs` write is sent

#### Scenario: Reset
- **WHEN** a signed-in user confirms Reset preferences
- **THEN** the store clears the user's bucket, `DELETE /api/v1/me/prefs` answers 204, an audit entry `prefs.reset` is recorded, every preference shows its default, and keys unknown to this UI's registry are deleted server-side too (a reset is total)
