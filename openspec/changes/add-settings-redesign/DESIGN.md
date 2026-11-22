# add-settings-redesign: the design document

Lane: UX design (opus, the impeccable skill loaded; product register,
DESIGN.md + PRODUCT.md as the references, rule 10). This document
**rules**; it does not survey. Every ruling carries its reason. The
implementer (zai) builds from §6 (the slicing) and the spec delta;
where prose and the spec disagree, the spec wins and this file is
fixed.

Contents: the review-rounds ledger (top) · §0 the owner's
requirements · §1 the research · §2 the audit · §3 the rulings (IA,
page pattern, prefs model) · §4 the migration map · §5 the
design-system coordination (S6b fold) · §6 the slicing · §7 decisions
log · §8 open owner calls.

Evidence: `evidence/before-global-general.png`,
`evidence/before-preferences.png` (the demo at `fbcc8e04`, dark theme,
1440×900, captured 2026-11-22).

---

## Review rounds

**Round 1 (opus spec review of `11218af4`, FIX-FIRST, applied
2026-11-22).** The review confirmed the audit's counts (the 15 empty
pages, the six prefs loaders, the theme never syncing, GitLab's save
model, the granular per-key API) and the direction of every ruling;
ten fix-first items were applied to this document, the spec delta, the
tasks and the proposal in one pass:

1. Project settings move to the space-scoped path
   `/spaces/:spaceId/projects/:project/settings/:topic?` — a flat
   `/projects/*` settings URL would bounce off the space-first
   catch-all (`routes.ts:103`) and the server's 301;
   `/spaces/general/settings` redirects to the organization (no space
   plane); §4.3's redirect targets and the legacy-link scenario now
   carry the space-scoped form (§3.1, §4.3).
2. "Server lacks → push" is limited to a bucket's FIRST sync
   (`syncedAt` unset); afterwards a server-lacking key is a deletion
   and the default returns — a reset (or per-key delete) on one device
   is no longer resurrected by another device's wake-up sync (§3.3
   step 3; unit case + journey added).
3. A non-401 `/me` failure is a distinct **auth unknown** state that
   keeps the last owner's bucket and marks writes pending — a
   signed-in user booting offline never lands in the shared bucket
   (§3.3 step 2; `stores/auth.ts` joins the SETTINGS zone in §5).
4. Legacy keys migrate WITHOUT pending — the account wins every key
   it holds; seeding happens only on first sign-in. The
   `ALLURE_THEME_KEY` mirror (`useTheme.ts:63`) is spared by the
   deletion sweep and documented in the registry (§3.3).
5. The anonymous refusal covers ALL FOUR writes (PUT, reset DELETE,
   per-key DELETE, import); the list and export answer empty; the A8
   citation corrected to `middleware.go:386`/`420` with the actor
   string from `Actor()` at `principal.go:183` (§2 A8, §3.3 server
   deltas).
6. The 4 KiB cap already exists (`maxSettingValue = 4096`,
   `query/settings.go:48,89,708`); R1 keeps and adversarially tests it
   instead of writing new enforcement (§3.3 server deltas).
7. The zone plan reconciled with add-design-system's zone map:
   `useTheme.ts` is S1b/DONE (hand-over), `AppLanding.vue`,
   `DashboardView.vue`, `ThemeToggle.vue`, `nav/NavInfoItem.vue` sit
   inside S6b (named lends), `ResultsTreeSidebar.vue` is SCALE's,
   `TestRunsView.vue` is S5's and SCALE-dirty in the worktree — every
   file one owner, every cross-zone file a named hand-over, and R1
   takes the report/runs files only after add-web-scale commits (§5,
   §6).
8. The read-only promise made true: inherited values read through
   the project-scoped effective endpoints (`defects:read`), never the
   global admin plane's `settings:read`; the door check is a
   `canWriteSettings` getter on the auth store (§3.1).
9. Spec rules added: reset is total (unregistered keys die too;
   step 5 governs sync only), the two-tab bucket discipline (the
   owner pointer is a boot hint; re-read before write, pending merge,
   `storage` event), and the explicit per-key last-write-wins
   conflict rule with offline-beats-newer (§3.3).
10. The GitHub signed-out sliders citation marked unverified (the
    docs URL 404s); the §8.4 default stands on auth=none itself
    (§1.1, §1.2, §8.4).

Also recorded: the review's not-blocking confirmations (the S6b fold
matches add-design-system task 6b, the TorDialog/TorSheet BLOCKED
fallback is stated properly, every old item is mapped in §4, the
page pattern uses the landed tokens, the tasks slice cleanly once
item 7 was fixed).

**Round 2 (re-check of the round-1 fixes, applied 2026-11-22;
documents only).** The re-check verified nine of the ten round-1
fixes hold against the code; the three residuals were all in item 7,
checked against `add-design-system/zones.md`, and are fixed here in
§5, §6 and task 0.4:

1. `compareModePrefs.ts` is **S6**, not "DONE-zone or unzoned": it
   lives at `web/src/components/report/compare/compareModePrefs.ts`,
   inside S6's `report/**` glob. §5's shared-wiring bullet, task 0.4
   and R1's takes list now carry the named S6 hand-over.
2. `App.vue` and `router/routes.ts` are **DONE** (zones.md's DONE
   block lists both); §5 had named them only inside the "(DONE-zone
   or unzoned)" parenthesis. Task 0.4 now names both — R1 takes
   `App.vue`, R2 takes `App.vue` + `routes.ts` (R3 takes both again,
   §6) — plus `TestRunsView.vue` (S5; §5's own last bullet already
   called it a named hand-over), and 0.4 now enumerates EVERY
   cross-zone file §5/§6 touch.
3. The new SETTINGS files are in zone **OUT** today — `OUT` covers
   `stores/**` and `lib/**` (globs) and lists
   `composables/useUserPref.ts` explicitly, so `stores/auth.ts`,
   `stores/historyPrefs.ts`, `stores/dashboards.ts`, `useUserPref.ts`
   are OUT right now and the new `stores/prefs.ts`, `lib/prefs/**`,
   `lib/settingsIndex.ts` would be born inside OUT's globs — so
   "shared wiring no zone holds today" was false. §5's
   `stores/auth.ts` wording now states the OUT→SETTINGS move; the
   `!` exclusions in the `OUT` block joined §5's edit list and task
   0.4 (the zones.md orphan rule: no file silently ownerless); and
   `stores/dashboards.ts` is named OUT→R1 (a lend; it returns to OUT
   when R1 commits).

Also applied, non-blocking: task 0.4 now says its zone check gates on
`scripts/check-design-zones.sh`, delivered by add-design-system's own
task S0.4 (not in the repo at HEAD) — the gate runs once that lands.
And the A8 citation is now precise: `middleware.go:419–422` is the
single-admin mode's separate read-only `Principal{Kind:
KindAnonymous}` (`read:*` scopes behind a `!isWriteMethod` guard),
NOT `adminPrincipal` — it cannot write, so the refusal logic is
unaffected; the live cite is `middleware.go:386`
(`adminPrincipal(KindAnonymous)` on ModeNone) + `principal.go:14,183`
(`KindAnonymous` const; `Actor()`'s default returns the kind string).
Round 1's ledger above keeps its wording as the record of round 1.

---

## 0. The owner's requirements (carried verbatim)

The owner, 2026-11-22: *"I dont like the settings, refactor and
redesign it. Driven by claude ux designer. I also the user settings /
or better preferences should be separated, not? Store user prefs in
localstoeage, syncwd for authentiicted users. Check
screenshots/tutorial from other famous saas, e.g github, gitlab and so
on ..."*

| # | The ask (verbatim) | Where it is answered | Delivered state |
|---|---|---|---|
| R1 | "I dont like the settings, refactor and redesign it. Driven by claude ux designer." | §3.1 IA, §3.2 page pattern, §4 migration, §6 slices R3–R4 | RULED here; built in R3–R4 |
| R2 | "I also the user settings / or better preferences should be separated, not?" | §3.1: yes. Two homes: **Preferences** (`/preferences`, the identity menu, everyone) and **Settings** (`/settings/...`, admin, scoped) | RULED; built in R2 + R3 |
| R3 | "Store user prefs in localstoeage, syncwd for authentiicted users." | §3.3: the prefs contract (local-first store, per-key sync for signed-in users, hydration + conflict rules) | RULED; built in R1 |
| R4 | "Check screenshots/tutorial from other famous saas, e.g github, gitlab and so on ..." | §1: GitHub, GitLab, Linear, Vercel, Sentry (official docs, URLs listed) | DONE (this document) |

---

## 1. The research: what the best SaaS tools do

Method: the official documentation of each product, fetched and read
2026-11-22 (URLs below). Docs describe entry points and structure
reliably and save models only partly; where a claim is not in the docs
it is marked *unverified* and no ruling leans on it alone.

### 1.1 Findings per product

**GitHub** (verified: docs.github.com `managing-personal-account-settings`,
`managing-your-theme-settings`, `managing-accessibility-settings`,
`managing-organization-settings`, `deleting-an-organization-account`,
`managing-the-default-branch-name-for-repositories-in-your-organization`)

* Personal settings open from the avatar: "click your profile
  picture, then click **Settings**", then "In the left sidebar, click
  **Appearance**". Org settings are a **tab on the org page** ("Under
  your organization name, click Settings"). Repo settings are a tab on
  the repo. Three doors, three contexts; personal never mixes with org.
* Org sidebar is grouped under headings (verified: "under 'Code,
  planning, and automation', select Repository").
* Theme: Appearance → "Theme mode": single theme, or sync with system
  with a day theme and a night theme; a "Contrast" switch. It is a
  setting of the personal account. **Signed-out users get a sliders
  icon in the top bar** for the same appearance choices: preferences
  exist for people without an account. (*Unverified — the cited
  managing-your-theme-settings page 404s at review time (round 1,
  item 10); the pattern is kept and nothing rests on it alone — our
  auth=none deployments are their own reason to rule the same way.*)
* Save model: theme/accessibility steps "select or toggle" with no
  save step (instant); org mutations end with an explicit
  "Click **Update**". Destructive actions sit in a **"Danger zone"**
  section with type-the-name confirmation, described as "irreversible".

**GitLab** (verified: docs.gitlab.com `user/profile/`,
`user/profile/preferences/`, `administration/admin_area/`,
`administration/settings/`, `user/project/settings/`,
`user/search/command_palette/`)

* Two personal doors from the avatar: **Edit profile** and
  **Preferences**. Preferences is its own page with sections
  **Appearance** (color mode, navigation theme, layout width, syntax
  highlighting, diff colors), **Behavior** (default views/homepage,
  keyboard shortcuts, diffs), **Editing**, **Localization** (language,
  first day of week, time format). A tabbed layout is new behind a flag
  (`preferences_tabs`, 19.6); without it "the same sections appear on
  one page".
* Admin is a separate area ("In the upper-right corner, select
  **Admin**"), self-managed only, with Admin Mode. Project settings
  need Maintainer/Owner. Instance and project settings use
  **"Expand <section>" + "Save changes" per section**.
* Preferences also end in "Save changes" (an explicit save), except
  the navigation theme.
* No settings search; the command palette (`/`, `>` prefix) finds
  menu items.

**Linear** (verified: linear.app/docs `account-preferences`, `workspaces`)

* One Settings door from the workspace menu; members see their
  account preferences and team settings, "while admins and owners also
  see an 'Administration' section". Personal and admin are **separate
  groups in one rail**, admin hidden from non-admins.
* Preferences: default home view, display names, first day of week,
  font size, pointer cursor, theme (preset/custom, light/dark/system).
* **Both a personal and an admin "default home view"** exist: the
  admin one is the default for new members, the personal one wins.
* Danger zone: workspace deletion under Settings → Workspace, emailed
  code, 48-hour cancel window. Save model and sync: *unverified*.

**Vercel** (verified: vercel.com/docs `accounts`, `project-settings`)

* Three levels: account (avatar → Settings, `vercel.com/account/settings`),
  team (`/teams/<team>/settings`), project (project → **Settings**:
  General, Build and Deployment, Domains, Environment Variables, Git,
  Integrations, Deployment Protection, Functions, members, Webhooks,
  Security, Advanced).
* Account fields each end in "Click **Save**" (explicit, per field
  group). Danger zone "at the bottom" of General: Leave/Delete team,
  delete account with typed confirmation.

**Sentry** (verified: docs.sentry.io `account/user-settings/`,
`organization/`, `organization/getting-started/`)

* "User settings" from the dropdown under the org name, at
  `/settings/account/...`; org settings at
  `/organizations/<org>/settings/...`, project settings nested inside.
* Personal: security (password, sign out everywhere, 2FA),
  notifications per category, emails, close account at the end.
* Admin: auth (SSO/SCIM), members and roles, teams, integrations,
  data storage location.

### 1.2 The patterns that hold across all five

1. **Personal and admin are different places.** Every product gives
   the personal area its own door from the avatar/identity menu and a
   URL namespace (`/settings` vs `/org/settings`, `/account/...` vs
   `/teams/...`). Linear is the one-door exception and still splits the
   rail into "Account" vs "Administration", hiding admin from members.
2. **Admin settings are contextual.** The settings of a thing are
   reached from that thing (org tab, repo tab, project sidebar). The
   scope is the URL path, not a toggle on the page.
3. **A grouped left rail** with headings, items in a stable order.
   Small rails (≤ 15 items) carry no search; search is the command
   palette's job (GitHub, GitLab).
4. **Only settings that exist at that level are listed.** No product
   shows a repo-level "Members" item that says "this lives at org
   level".
5. **Save model splits on blast radius:** personal appearance applies
   on select (GitHub); admin mutations use an explicit Update/Save per
   section (GitHub, GitLab, Vercel). GitLab saves preferences
   explicitly too; it is the one exception among the five.
6. **Danger zone last**, separated, typed confirmation for
   irreversible actions.
7. **Preferences exist without an account** (GitHub's signed-out
   sliders icon — *citation unverified, round 1 item 10; our auth=none
   deployments are sufficient reason on their own*) and the account
   default vs personal override pair is normal (Linear's two default
   home views).

---

## 2. The audit: today's settings

Sources: `web/src/views/SettingsView.vue` (856 lines),
`web/src/components/settings/**` (24 files, 12,662 lines),
`useUserPref.ts`, `useTheme.ts`, `stores/historyPrefs.ts`,
`stores/dashboards.ts`, `internal/server/routes_settings.go`,
`internal/query/settings.go`, the two evidence screenshots.

### 2.1 What exists

One route `/settings` with query state `?scope=global|space|project`,
`?space=`, `?project=`, `?section=`. Above the rail a radio row
(Global / Space / Project) plus a project/space select. The rail has
two groups: the scope caption with **ten topics identical at every
scope** (General, Defects, Links, Labels and properties, Filters,
Requirements, Milestones, Variables, Spaces, Virtual projects) and
**"My account"** (Preferences, Tokens, Sessions, Notifications). An
About footer (product, server version, UI build, API health link)
closes every page.

### 2.2 The problems (ranked)

| # | Problem | Evidence | Severity |
|---|---|---|---|
| A1 | **Personal lives inside admin.** "My account" is a rail group under the scope switcher; opening Preferences leaves the scope row and the project picker live and highlighted (they do nothing there) | `before-preferences.png`: "Project" + "examples-huge" selected above Preferences | high: the owner's R2 |
| A2 | **Half the rail is empty states.** 10 topics × 3 scopes = 30 cells; **15 render a `ScopeEmptyState`** ("Link types are org-wide", "Spaces are managed at the global scope", ...). The topics-never-move rule bought stability at the price of dead ends | `SettingsView.vue:440–620` | high |
| A3 | **The global front door is a raw key/value table.** Global → General opens "Runtime settings": a name/value/write-only form over raw keys (`triage.fingerprint.formula`). The first thing an admin sees is the escape hatch | `before-global-general.png` | high |
| A4 | **Preferences is a debug table.** "My preferences" lists raw JSON (`{"examples-huge":{"tabs":["dsh_8433f…`), "updated by unknown", trash icons clipped off the right edge at 1440px. There is not a single real preference control besides theme | `before-preferences.png`, `UserPlane.vue:106–190` | high |
| A5 | **The API-key "Connection" field sits in Preferences** with a primary-filled Save: a credential slot in a personal-taste page, and the only filled button on the page | `UserPlane.vue` conn card | medium |
| A6 | **Six independent prefs loaders.** `useUserPref`, `historyPrefs`, `dashboards`, `ResultsTreeSidebar`, `AppLanding` and `UserPlane` each `GET /me/prefs` on their own; writes are fire-and-forget; no shared cache, no offline story | grep `me/prefs` | medium |
| A7 | **Two storage dialects.** Server-synced: `nav_collapsed`, `testruns_view`, `grouping_last`, `history_columns`, `dashboards`. Local-only: `testorama.theme`, `tor-projects-view`, `tor.compare-mode.*`, `tor.compare-split`, split widths, `testorama.lastProject`. Key prefixes drift (`tor-`, `tor.`, `testorama.`). Which prefs follow you is accidental, not designed | §2.3 | medium |
| A8 | **auth=none shares one server prefs row across every browser.** The principal is `adminPrincipal(KindAnonymous)` (`middleware.go:386`; `KindAnonymous` at `principal.go:14`), whose audit actor is the literal string `"anonymous"` (`Actor()` at `principal.go:183`), so in auth=none every visitor reads and writes the same `user_prefs` rows (the evidence shows "by unknown") | `00015_project_properties.sql:125`, `routes_settings.go:556` | medium (correctness) |
| A9 | **No save-model law.** Five forms carry a Save button, six carry their own dirty tracking, others write on change; cards (`.card` with border + radius + padding) wrap every section, the Export/import card is dashed | grep `Save` / `dirty` in settings | medium |
| A10 | **Missing surfaces.** APIs without UI: `admin/users`, `admin/groups`, `admin/keys`, `admin/audit`, `admin/orgs`, `me/password`. There is no members/access page and no change-password control | `internal/auth/routes.go` vs `web/src` grep | noted (scope: §4.4) |
| A11 | **About is not a setting.** The version/build footer repeats on every settings page; the sidebar build chip (`NavInfoItem`) already owns that fact | `before-*.png` | low |
| A12 | The scope radio row uses a three-button group the rest of the app does not use; the scope is URL query state, so `/settings` links from a project still need the `?project=` plumbing in `App.vue:224–244` | `App.vue` | low |

### 2.3 The honest state of the owner's "localStorage, synced" ask

**Not met today.** There is no local-first store. Server-synced prefs
(`/me/prefs`, per-principal KV, JSON values, 128 keys/write, key regex
`[a-z][a-z0-9_.-]{0,63}`) work only online and only read on first use;
a failed write is silently dropped (`useUserPref.ts:48`). Local-only
prefs never reach the server. The theme, the most visible preference,
is local-only. The dashboards store is the one place with a local
mirror (`testorama.dash.<p>.prefs`) used as a 401/403 fallback, and it
is the pattern this change generalizes. The server half is adequate:
per-key merge (`PUT` with `values`), per-key delete, `updated_at` per
row, self-only access (`KindSelf`). It lacks a reset-all and it
accepts writes from the shared `anonymous` principal (A8).

---

## 3. The rulings

### 3.1 The IA: two homes, one classification rule

**The rule (classify any setting with it):**

> **If changing it affects only what *I* see or receive, it is a
> Preference** (mine, instant, local-first, synced when signed in).
> **If it changes what *anyone else* sees or what the server does, it
> is a Setting** (admin, scoped, explicit save, audited).

Tie-breakers, in order:

1. My credentials and my sessions are **mine** → the Account group of
   Preferences (GitHub, GitLab, Sentry all file tokens and sessions
   under the personal area).
2. A choice with both an org default and a personal override exists
   **twice**: the default is a Setting, the override a Preference that
   shows the default it overrides (Linear's two default home views;
   ours: report grouping, the default dashboard).
3. Navigation memory is **not a preference** (last viewed board, last
   group mode, open/closed panels within a session). It stays in
   `sessionStorage` and never appears on either page. A preference is a
   deliberate choice meant to outlive the session.

**Home 1: Preferences.** Route `/preferences/:section?`. Door: the
identity chip menu ("Preferences", first item) for every state,
including anonymous and signed-out (GitHub's signed-out sliders
precedent); the top-bar theme toggle stays a shortcut into the same
pref. Not scoped, no project in the URL. Rail:

```text
PREFERENCES               (everyone)
  Appearance              theme, density, reduced motion
  Defaults                start page, list views, report grouping,
                          compare mode, default dashboards
  Notifications           my subscriptions            (signed in)
ACCOUNT                   (signed in only; hidden otherwise)
  Profile & password      display name, change password (me/password)
  Access tokens           MyTokens
  Sessions                MySessions
THIS BROWSER
  Connection & data       the API-key slot, sync status, reset,
                          export/import of my prefs
```

**Home 2: Settings.** Admin, contextual, the scope is the **path**:

```text
/settings/:topic?                                     organization (today "global")
/spaces/:spaceId/settings/:topic?                     a space
/spaces/:spaceId/projects/:project/settings/:topic?   a project
```

Project settings ride the **space-first URL law**: every project
route is `/spaces/{s}/projects/{p}/…` — the flat `/projects/*`
catch-all redirects into the space form (`routes.ts:103`) and the
server 301s flat paths, so a flat project-settings URL would bounce
and never resolve. `/spaces/general/settings` — `general` is the
reserved segment naming ungrouped projects and carries **no space
plane** — redirects (replace) to `/settings/<topic>`; the scope
select lists the Organization and real spaces only, never `general`.

Doors: the sidebar tail "Settings" item (opens the current project's
settings when a project is in context, else the organization; the
`settingsProject` logic in `App.vue` survives as the target picker),
and the project/space headers. The **scope switcher moves into the rail
header** as one select ("Organization", spaces, projects; grouped,
searchable), Vercel's team/project switcher shape. It replaces the
radio row.

**The rail lists only what exists at the scope** (rules out A2),
in one canonical order, so topics still never reorder; they appear or
not. Grouped:

```text
                       org   space  project
  General               .      ●      .      space only: name, icon, member projects
RESULTS
  Report defaults       .      .      ●      grouping tabs, default group by
  Labels & properties   ●      .      ●      org: case version label only
  Filters               .      .      ●
  Metrics               .      .      ●      (split out of General)
TRIAGE
  Defects               ●      ●*     ●      resolution policy
  Detection             ●      ●      ●      add-detector-platform's policy (slot reserved)
  Link types            ●      .      .
TRACEABILITY
  Requirements          ●      .      ●
  Milestones            ●      .      ●
ORGANIZATION
  Spaces                ●      .      .
  Virtual projects      ●      .      .
  Members & access      ●      .      .      reserved: add-members-ui (A10)
ADVANCED
  Variables             ●      .      ●*
  Runtime               ●      .      .      the raw KV table (A3: demoted, last)
  Export & import       ●      ●*     ●
```

`●` ships in R3/R4. `●*` is shown only once its UI is wired to a
server plane that exists for that scope: the space KV
(`/api/v1/admin/spaces/{id}/settings`) exists but no form writes it
today (`ResolutionPolicyForm` knows only global and project), and the
project-vars API exists without a UI. Space → General reuses the space
edit of `SpacesSection` (name, `SpaceIconEditor`, member projects) so a
space always has a real landing. A
reserved slot renders nothing until its change lands; no
"coming soon" rows.

**Inheritance stays visible on the row, not in the rail.** A project
row whose value comes from the space or the organization keeps the
`InheritableSetting` selector (Inherit / Manual) with its source
caption, plus an **"Edit at Organization ↗"** link. This is what the
15 empty states were trying to teach, delivered where the value is.

**Landing:** a scope URL without a topic opens the scope's landing
topic: organization → **Defects** (the policy every admin touches
first; the rail's first org item, Labels & properties, only carries the
version label there), space → **General**, project → **Report defaults**. On compact widths (< 768px) the rail
becomes the landing list and each topic is its own page (master-detail,
the presentation ladder in add-design-system §7.5).

**Who sees the Settings door:** any principal with a settings write
capability somewhere — checked by a `canWriteSettings` getter on the
auth store (R1, `stores/auth.ts`; the `canCreateProjects` shape next
door): true for the global-admin flag, an admin bearer, auth=none's
everyone-admin, a key whose scopes carry `settings:write`,
`project-settings:write` or an unrestricted wildcard, or a project
role carrying the maintainer bundle. Read-only members reach a
project's settings from the project header and see every control
disabled with one caption at the top ("You can view these settings.
Maintainers can change them."), never a 403 wall — which requires
inherited values to read through the **project-scoped effective
endpoints** (the resolution policy via
`GET /api/v1/spaces/{s}/projects/{p}/defects/resolution-policy`,
`defects:read` — a project member holds it), never the global admin
plane's `settings:read` (`auth/routes.go:270`); the admin endpoints
serve the organization scope only.

**About leaves Settings** (A11): the build chip popover (`NavInfoItem`)
gains the server version and API link; the footer is deleted.

### 3.2 The page pattern

**Shell.** Two panes inside the app's content area: the rail
(240px, `--color-bg-canvas` tone, the scope select on top for
Settings, the page title "Preferences" for Preferences) and the topic
pane (`--color-bg-primary`, scrolls itself; the shell never scrolls,
DESIGN.md). Content column max 880px (rows read left to right; a
1080px column made label and control drift apart).

**Rail items** are router links (real hrefs, middle-click works),
group headings in the `.tor-eyebrow` style, the active item wears the
shared nav active treatment (`--color-nav-item-bg-active` +
`-text-active`, weight 600). No side stripe (the ban).

**Topic anatomy** (top to bottom):

1. **Topic header:** h1 at `--tor-text-xl` (24), one sentence of
   description at `--tor-text-sm`, `--color-text-secondary`, max 65ch.
   No restated intros (the current "Scopes stack global → space →
   project..." line goes).
2. **Sections, not cards.** Each section = an h2 (`--tor-text-md`, 600)
   + an optional one-line description, separated from the next by a
   1px `--color-border-subtle` hairline and `--tor-space-8` (32) of
   air. Cards go away (DESIGN.md: cards only when they are the best
   affordance; none of these sections is). The dashed Export/import
   card becomes an ordinary section.
3. **Rows** (`SettingRow`): a two-column grid,
   `grid-template-columns: minmax(200px, 2fr) 3fr; gap: var(--tor-space-6)`,
   row padding `--tor-space-4` block, hairline between rows. Left:
   label (`--tor-text-base`, 500) + help (`--tor-text-sm`, secondary,
   max 42ch) + optional source caption ("Inherited from Organization").
   Right: the control, left-aligned, controls at `--tor-control-h`.
   Below 720px the row stacks (label above control).
4. **Collections** (link types, label kinds, property types, filter
   groups, spaces, variables, requirement sources): a section whose
   body is a full-width table/list under the section header, the
   "Add ..." action in the section header's right slot.
5. **Danger zone** last: heading "Danger zone", each action a row whose
   control is a danger-ghost button; irreversible actions confirm by
   typing the name (GitHub/Vercel), reversible ones confirm inline.

**The save model (ruled):**

| Surface | Model | Why |
|---|---|---|
| Preferences | **Instant apply**, no Save button. A quiet status line in the page header reads "Synced to your account", "Saved in this browser" or "Offline · will sync" (`aria-live=polite`) | Taste choices are cheap and reversible and their effect is visible at once (GitHub appearance). A Save button on a theme radio is friction |
| Settings, scalar rows | **Explicit save per section.** The section's save bar appears only when that section is dirty: "Unsaved changes · Discard · Save" pinned to the bottom of the topic pane while visible; Save is the primary button, disabled while saving, errors inline on the row | Admin changes alter what everyone sees and are audited; batching a section's edits into one audited write matches GitHub/GitLab/Vercel and makes a mistake reviewable before it lands |
| Settings, collections | **Per-item commit:** adding/editing an item is its own small inline form with its own Save; delete confirms inline; reorder commits on drop with an Undo toast | A list edit is one item's lifecycle; a page-level Save over a list hides which row is unsaved |
| Settings, inheritance selector | Switching Inherit ↔ Manual is part of the section's dirty state (saved with the section) | One commit point per section; no mode flip writes behind the user's back |
| Danger zone | Immediate after confirmation | The confirmation is the commit point |

**Dirty-state handling:** a dirty section registers on the layer
stack's dirty contract (add-design-system §7.3); leaving the topic,
switching scope or closing the tab asks once ("Discard unsaved changes
in Report defaults?") with Discard / Keep editing. No private
`onBeforeRouteLeave` and no `window.confirm`. Switching topics within
the rail with a clean section never asks.

**Feedback:** a successful section save shows "Saved" in the save bar
for 1.2s then the bar leaves (opacity + 4px translate, 200ms
ease-out-quart; reduced motion: opacity only). No toast for routine
saves; toasts stay for undo and for failures that leave the pane.

**Search:** none on the page (≤ 16 rail items, research pattern 3).
Every topic and preference registers in a static index
(`web/src/lib/settingsIndex.ts`: id, title, keywords, home, scopes) that
the planned command palette (add-command-palette) consumes. Deep links
to a row use the hash:
`/spaces/s/projects/p/settings/defects#verification`.

**ASCII sketch (Settings, project scope, a dirty section):**

```text
┌ rail ─────────────────────┬ topic pane ───────────────────────────────────────┐
│ [▣ examples-huge      ▾]  │ Defects                                           │
│                           │ When a fixed defect counts as verified.           │
│ RESULTS                   │                                                   │
│   Report defaults         │ Verification ─────────────────────────────────────│
│   Labels & properties     │  Source               ( ) Inherit from Org  (•) Manual
│   Filters                 │  Inherited: 3 passes                              │
│   Metrics                 │  ─────────────────────────────────────────────────│
│ TRIAGE                    │  Passes to verify     [ 5      ]                  │
│ ▌ Defects  (active band)  │  Consecutive green runs before auto-verified.     │
│   Detection               │                                                   │
│ TRACEABILITY              │ ┌───────────────────────────────────────────────┐ │
│   Requirements            │ │ Unsaved changes          [Discard]  [ Save ]  │ │
│   Milestones              │ └───────────────────────────────────────────────┘ │
│ ADVANCED                  │                                                   │
│   Variables               │                                                   │
│   Export & import         │                                                   │
└───────────────────────────┴───────────────────────────────────────────────────┘
```

(The active band is the nav-active fill, drawn as `▌` only for ASCII;
no side stripe ships.)

### 3.3 The prefs model (the contract)

**Store.** One Pinia store `stores/prefs.ts` over one typed registry
`lib/prefs/registry.ts`. Every preference in the app is declared there
and read only through `usePref(key)`; direct `localStorage` /
`/me/prefs` access for a registered key is forbidden (a design-law
gate entry, §6 R1).

**Registry entry:**

```ts
interface PrefDef<T> {
  key: string            // the wire key, settings-key regex, e.g. 'theme'
  sync: 'account' | 'device'
  default: T
  validate: (v: unknown) => v is T   // invalid → default, never throw
  projectMap?: boolean   // value is { [projectId]: T }, LRU-capped
}
```

`sync: 'account'` follows the signed-in user across browsers;
`sync: 'device'` never leaves the browser (screen-shaped choices).

**Local storage layout:** one key per owner bucket,
`localStorage['testorama.prefs.v1:<owner>']` = `{ v: 1, values: {key: value},
pending: {key: true}, syncedAt: number }`, where `<owner>` is
`user:<userId>` for a signed-in user and `local` otherwise. Device
prefs live in `testorama.prefs.v1:device` regardless of identity.
Values are JSON; a bucket over 64 KiB drops `projectMap` entries LRU
first.

**Who syncs.** Only `auth.status === 'user'` (a login session: a
person). `anonymous` (auth=none), `principal` (a key or admin bearer)
and `signed-out` are **local only**. Reasons: in auth=none every
browser is the same principal (A8); a bearer key is a credential, and
syncing per key forks a person's prefs per token.

**Wire format: granular keys, not a blob.** The existing
`GET/PUT /me/prefs` per-key merge is kept. Why: two devices changing
*different* prefs both survive (a blob PUT would clobber the other
device's key); per-key `updated_at` and per-key delete already exist;
the 128-keys-per-write cap is far above the registry's size. The store
batches writes: changes within 400ms coalesce into one
`PUT {values: {...}}`.

**Hydration order (exact):**

1. **Boot, before first paint:** read the `device` bucket and the
   bucket of the last known owner (`testorama.prefs.v1.owner`)
   synchronously; apply theme from it (no flash). Defaults fill gaps.
2. **Auth resolves.** If the probe FAILED for a network reason
   (offline, 5xx — anything but a 401), the state is **auth
   unknown**: keep the last owner's bucket, mark every write pending,
   re-probe; when the probe answers, this step reruns. A signed-in
   user who boots offline never lands in the shared `local` bucket —
   their edits must reach the account (round 1, item 3; today
   `stores/auth.ts:79` collapses every non-401 failure into
   `'anonymous'`, and R1 splits the state). Otherwise, a resolved
   status that is not `user` switches to the `local` bucket (if the
   last owner was a user, the UI re-renders from `local`: a
   signed-out browser never shows the previous account's prefs).
   Done.
3. **Signed in (`user`):** `GET /me/prefs`, then per registered
   `account` key:
   * key **pending** in this user's bucket (written while offline) →
     **local wins**: push it, clear pending.
   * otherwise, server has a value → **server wins**: write it to the
     bucket.
   * server has no value, bucket has one, and the bucket has never
     completed a sync (`syncedAt` unset) → push it (**first sync
     adopts** — how a pre-sign-in choice reaches the account once).
   * server has no value, bucket has one, and the bucket HAS synced
     (`syncedAt` set) → the key was **deleted** (a reset or a per-key
     delete on another device): take the default, drop the bucket
     value, never re-push. Without this, device B's wake-up sync
     resurrects everything device A reset (round 1, item 2).
4. **First sign-in on this browser** (no `user:<id>` bucket yet): the
   server wins for every key it has; for keys the server lacks, the
   `local` bucket's values **seed** the account (so the theme someone
   picked before signing in carries over once, and never overwrites an
   account choice).
5. **Unregistered server keys** are kept on the server untouched
   (forward compatibility with newer UIs); the store neither reads nor
   deletes them.

**Conflict policy:** per-key **last write wins** at the server (the
PUT order), stated plainly: a newer change on another device beats
an older local one, and a **pending offline write beats even a newer
change made on another device** — it is this device's latest intent
and is pushed on reconnect (rule 3, first bullet). No clock
comparison between devices (skew-free). Freshness across devices:
the store re-reads `/me/prefs` on `visibilitychange → visible` when
the last read is older than 60s, and on `tor:keychange`. No SSE
channel.

**Two tabs, one browser.** Cookie mode shares one session, so two
tabs hold one account; only bearer-mode tabs can hold different
accounts (each tab its own key). The boot owner pointer
(`testorama.prefs.v1.owner`) is a **hint for pre-auth paint only** —
each tab re-resolves its own owner when its probe answers and on
`tor:keychange`, so one tab's account switch cannot corrupt another
tab's bucket (the pointer race is bounded by the probe). Same-owner
tabs share one bucket: every write **re-reads the bucket from
localStorage before mutating** (never a stale in-memory copy),
**pending sets merge** rather than overwrite, and the `storage`
event keeps the other tab current.

**Failure:** a failed PUT marks the keys pending, keeps the value
applied, and flips the status line to "Offline · will sync"; the next
online event or visibility read retries. Never a toast for a pref
write.

**Reset:** "Reset preferences" (Preferences → Connection & data)
clears the current bucket whole and, when signed in, calls the new
`DELETE /api/v1/me/prefs` (all keys of the principal), with an inline
confirm. The server reset is **total**: it deletes every key of the
principal, unregistered ones included — a reset must also clear keys
a newer UI left behind. This does not contradict step 5: step 5
governs the store's own hydration and per-key sync (it never touches
unknown keys on its own); a user-confirmed reset is not the store
acting on its own.

**Server deltas (small, R1):**

1. `DELETE /api/v1/me/prefs` (reset all, 204, audited `prefs.reset`).
2. **All four writes** — `PUT /me/prefs`, `DELETE /me/prefs` (reset),
   `DELETE /me/prefs/{key}` and `POST /me/prefs/import` — refuse the
   `anonymous` principal with `403 prefs-need-identity` ("Preferences
   sync needs a signed-in user; this browser keeps them locally.").
   `GET /me/prefs` answers `[]` and `GET /me/prefs/export` answers
   empty for `anonymous`. (In auth=none the principal is
   `adminPrincipal(KindAnonymous)` — `middleware.go:386`,
   `KindAnonymous` at `principal.go:14`; its audit actor is the
   literal string `"anonymous"`, `Actor()` at `principal.go:183`.
   The anonymous principal at `middleware.go:419–422` is a different
   construct — the single-admin mode's optional anonymous READ, a
   bare `Principal{Kind: KindAnonymous}` with `read:*` scopes behind
   a `!isWriteMethod` guard; it cannot write, so the refusal above
   does not touch it.) Existing `anonymous` rows are left in place
   (dev DBs regenerate, rule 5) and become unreachable.
3. Value shape validation for registered keys stays the existing
   `validateSettingValue` (theme vocab etc.); the 4 KiB value cap
   **already exists** — `maxSettingValue = 4096` rejects an
   oversized value with a 400 naming the key (`query/settings.go:48,
   89, 708`). R1 keeps it and adds the adversarial test; it writes no
   new enforcement.

**The registry at landing (initial contents):**

| Key | Sync | Default | Today | Home in Preferences |
|---|---|---|---|---|
| `theme` | account | `system` | local `testorama.theme` + the `ALLURE_THEME_KEY` mirror (`useTheme.ts:63` — apply writes the resolved scheme so the vendored viewer's bootstrap agrees) | Appearance |
| `density` | account | `comfortable` | server-validated, no consumer | Appearance (wired to `--tor-row-height` 34/28 in R2) |
| `motion` | account | `system` | none | Appearance: System / Reduced (forces the reduced-motion tokens) |
| `start_page` | account | `last_project` | local `testorama.lastProject` + AppLanding | Defaults: "Open on": last project / projects overview / a pinned project |
| `testruns_view` | account | `table` | server (useUserPref) | Defaults |
| `projects_view` | account | `cards` | local `tor-projects-view` | Defaults |
| `history_columns` | account | registry default | server (historyPrefs) | Defaults (column picker stays in the table; listed read-only with Reset) |
| `grouping_last` | account | per project | server (ResultsTreeSidebar) | Defaults: "Report tree grouping": Project default / my last choice |
| `compare_mode` | account | `side` | local `tor.compare-mode.*` | Defaults |
| `dashboards` | account | `{}` | server + local mirror | Defaults: per project "My default dashboard" (the stores/dashboards resolution law is unchanged; the store becomes a registry client) |
| `nav_collapsed` | **device** | `false` | server | not listed (set in place) |
| `split.*` | device | per surface | local (useSplitWidth, compare split) | not listed; "Reset layout" in Connection & data |
| `navbadges.visits` | device | `{}` | local per uid | not listed (bookkeeping, not a choice) |

`nav_collapsed` moves from account to device: a laptop and a 27"
monitor want different answers. `testorama.apiKey`/the bearer slot is
**not** a preference (it is a credential slot owned by `api/client.ts`)
and is only *shown* in Connection & data.

**Old keys migrate once:** on first boot of the new build, the store
reads each legacy local key (`testorama.theme`, `tor-projects-view`,
`tor.compare-mode.*`, `testorama.lastProject`, `tor.compare-split`)
into the right bucket **without pending** and deletes the legacy key.
Never pending: a migrated value must not overwrite an account's
choice (rule 4 — the account wins every key it holds); the only path
a migrated value reaches the account is the first-sign-in seeding
(step 4). The deletion sweep **spares `ALLURE_THEME_KEY`**: it is a
live mirror the theme pref rewrites on every apply (so the vendored
Allure viewer's import-time bootstrap agrees with our persisted
choice), not a one-time legacy key; the registry's `theme` entry
documents it. Server keys keep their names; nothing on the wire is
renamed.

---

## 4. The migration map (old → new)

### 4.1 My account → Preferences

| Today (`/settings?section=`) | New home | Change |
|---|---|---|
| `preferences` → Appearance card (theme) | `/preferences/appearance` | + density, motion |
| `preferences` → Connection card (API key) | `/preferences/connection` | demoted; neutral Save (no primary fill) |
| `preferences` → My preferences (raw KV table) | **deleted**; replaced by real controls in Defaults + "Reset preferences" + export/import in Connection & data | the raw JSON table goes (A4) |
| `preferences` → Export/import card | `/preferences/connection` (section) | |
| `tokens` | `/preferences/tokens` (Account group) | MyTokens moves to `components/preferences/` |
| `sessions` | `/preferences/sessions` | MySessions moves |
| `notifications` | `/preferences/notifications` | NotificationsSection moves |
| (none) | `/preferences/profile` | **new**: display name + change password (`me/password`, the API exists) |

### 4.2 Topics → Settings

| Today | New | Change |
|---|---|---|
| Global → General (Runtime KV table + export/import) | Org → **Advanced → Runtime** and **Advanced → Export & import** | demoted from front door (A3) |
| Project → General (ReportDefaultsForm, MetricsSettingsForm, export/import) | Project → **Results → Report defaults**, **Results → Metrics**, **Advanced → Export & import** | split |
| Defects (global/project; space = empty state) | Triage → **Defects** at org, space (when the plane exists), project | space empty state deleted |
| Links (global only) | Org → Triage → **Link types** | 2 empty states deleted |
| Labels and properties | Org: case version label only; project: version label + kind registry + property types | global's empty-state half deleted |
| Filters (project only) | Project → Results → Filters | 2 empty states deleted |
| Requirements | Org + project → Traceability | space empty state deleted |
| Milestones | Org + project → Traceability | space empty state deleted |
| Variables (global only) | Org → Advanced → Variables (+ project when the project-vars UI ships) | 2 empty states deleted |
| Spaces, Virtual projects | Org → Organization | 4 empty states deleted |
| About footer | the build chip popover | deleted from Settings |
| (none) | Triage → **Detection** | reserved slot for add-detector-platform's `detection_policy` (that change renders into it) |
| (none) | Organization → **Members & access** | reserved slot; the UI is a separate change (`add-members-ui`, A10) |
| `/storage` | **stays** a top-level page in the sidebar tail | owner call §8.2 |

### 4.3 URLs (every old link keeps working)

`/settings?…` with a legacy `section` or `scope` redirects (replace,
not push) through one table in the router:

* `section=preferences|tokens|sessions|notifications` → `/preferences/<x>`
  (`preferences` → `/preferences/appearance`).
* `scope=project&project=P&section=S` → the project's space-scoped
  `/spaces/S/projects/P/settings/<S'>` (S = P's own space; the table
  emits the flat `/projects/P/settings/<S'>` and the existing
  space-first resolver — `routes.ts:103`, the server's 301 —
  canonicalizes it, query and hash riding along; no new resolution
  code),
  `scope=space&space=X` → `/spaces/X/settings/<S'>` (`X=general` or
  an unresolvable space → `/settings/<S'>`: no space plane),
  `scope=global` (or `tab=admin`) → `/settings/<S'>`, where `S'` maps
  `general` → `report-defaults` (project) / `runtime` (org),
  `links` → `link-types`, `labels` → `labels`, the rest 1:1.
* A topic that does not exist at the requested scope lands on the
  scope's landing topic (never an empty state).
* The existing `TAB_SECTION` / `SECTION_REMAP` legacy maps fold into
  the same table.

### 4.4 Deliberately out of scope

* The members/users/groups/keys/audit admin UI (A10): its own change,
  `add-members-ui`, with its own spec; this change reserves the rail
  slot only.
* Settings search UI: the command palette change consumes
  `settingsIndex.ts`.
* Per-project variables UI, space-level policies beyond what the
  server already serves.

---

## 5. Design-system coordination: S6b folds in

`add-design-system` zone **S6b** owns `web/src/components/settings/**`
and `web/src/views/SettingsView.vue` (zones.md lines 256–275), and its
task 6b lists settings items. **Those settings items move into this
change**; S6b keeps filters, nav, dashboards, ToolbarMore,
FilterHelpDialog and the other non-settings files. The zone map update
(an edit to `add-design-system/zones.md`, owned by that change's
orchestrator, not done by this lane):

* Remove from `zone S6b`: `web/src/components/settings/**`,
  `web/src/views/SettingsView.vue`.
* Add a new zone `SETTINGS` (this change, for its life):
  `web/src/components/settings/**`, `web/src/components/preferences/**`,
  `web/src/views/SettingsView.vue`, `web/src/views/PreferencesView.vue`,
  `web/src/stores/prefs.ts`, `web/src/stores/auth.ts` (the auth-unknown
  state and the `canWriteSettings` getter need an owner; it is `OUT`
  today — the `stores/**` glob — and moves OUT→SETTINGS by the `!`
  exclusion in the bullet below), `web/src/lib/prefs/**`,
  `web/src/lib/settingsIndex.ts`, `web/src/composables/useUserPref.ts`,
  `web/src/stores/historyPrefs.ts`,
  `web/tests/journey/settings-*.e2e.ts`,
  `web/tests/designLaw/known/SETTINGS.json`,
  `docs-site/docs/guides/projects-settings.md`,
  `docs-site/docs/guides/preferences.md`.
* The SETTINGS paths above sit in zone **`OUT`** today: `OUT` covers
  `web/src/stores/**` and `web/src/lib/**` (globs) and lists
  `composables/useUserPref.ts` explicitly, so `stores/auth.ts`,
  `stores/historyPrefs.ts` and `useUserPref.ts` are `OUT` right now,
  and the new `stores/prefs.ts`, `lib/prefs/**`,
  `lib/settingsIndex.ts` would be born inside `OUT`'s globs. The same
  zones.md edit therefore adds the `!` exclusions to the `OUT` block
  — the OUT→SETTINGS moves the orphan rule requires (no file
  silently ownerless): `!web/src/stores/auth.ts`,
  `!web/src/stores/historyPrefs.ts`, `!web/src/stores/prefs.ts`,
  `!web/src/lib/prefs/**`, `!web/src/lib/settingsIndex.ts`,
  `!web/src/composables/useUserPref.ts`. `stores/dashboards.ts`
  moves **OUT→R1 only** — a lend: R1 makes the store a registry
  client (the resolution law is unchanged), then it returns to `OUT`.
* `useTheme.ts` stays S1b/DONE; it switches to `usePref('theme')` in
  R1 by a one-line hand-over noted in zones.md (it returns to its
  home zone after). `ThemeToggle.vue`, `AppLanding.vue`,
  `DashboardView.vue` and `nav/NavInfoItem.vue` stay S6b (nav chrome,
  landing, dashboards); each is LENT to a named slice by a one-line
  hand-over in zones.md (R1: ThemeToggle, AppLanding, DashboardView
  for the call-site swap; R3: NavInfoItem for the About move) and
  returns when the slice commits.
* `ResultsTreeSidebar.vue` stays `SCALE` (add-web-scale) until that
  change commits; `grouping_last`'s call-site swap rides the first
  SETTINGS slice that opens after it. `TestRunsView.vue` (S5) is
  shared wiring taken one slice at a time, and only once the current
  worktree's SCALE-lane edits to it have committed.
* The S6b settings items, now this change's: MySessions/MyTokens show
  no ids; MyTokens copy; the LinkTypesEditor 660px breakpoint (folds
  into the row grid's 720px stack rule); Import/Mint/Reveal (dirty
  guard) → `TorDialog`; bottom drawers → `TorSheet`. These need
  add-design-system **S2** (`TorDialog`, `TorSheet`, layer stack dirty
  contract). If S2 has not committed when R4 runs, R4 keeps NModal and
  reports those items BLOCKED (with the owner's wording), never drops
  them.
* Shared wiring outside both zones, each with its true bucket today
  (round 2 replaced round 1's "(DONE-zone or unzoned)" blanket):
  `App.vue` and `router/routes.ts` are **DONE** (zones.md's DONE
  block lists both; a DONE file is edited only through the zones.md
  spec update, never silently), `compareModePrefs.ts` is **S6**
  (`web/src/components/report/compare/compareModePrefs.ts` sits
  inside S6's `report/**` glob), `useSplitWidth.ts` is in **no
  bucket at all** (`OUT` lists its composables one by one and omits
  it — an orphan the zones.md edit must place for R1's window), and
  `stores/dashboards.ts` is **OUT** (the OUT→R1 lend above). One
  owner at a time (rule 3); each R-slice below names which it takes
  and hands back — R1 takes `App.vue` (nav_collapsed),
  `compareModePrefs.ts`, `useSplitWidth.ts`, `stores/dashboards.ts`;
  R2 takes `App.vue` (identity menu) and `router/routes.ts`; R3
  takes `router/routes.ts` and `App.vue` (`settingsProject`). Every
  file this change touches inside another change's zone or bucket —
  the S6b lends above, `useTheme.ts` under S1b/DONE,
  `ResultsTreeSidebar.vue` under SCALE, `TestRunsView.vue` under S5,
  `App.vue` + `router/routes.ts` under DONE, `compareModePrefs.ts`
  under S6, `useSplitWidth.ts` unzoned, and the `OUT` moves above —
  is a NAMED hand-over in the zones.md edit (task 0.4); no file has
  two owners (round 1, item 7; round 2).

---

## 6. The implementation slicing (for zai)

Every slice runs THE PIPELINE LAW. Reviews: R1 opus (sync semantics +
a server auth change); R2 sonnet code + **opus UX**; R3 opus code +
**opus UX** (architectural route change); R4 sonnet code + **opus UX**;
R5 sonnet. Screenshot pairs (before = `evidence/`, after = same
viewport, both themes, 1440 and 390 widths) are the visual evidence for
R2–R4.

**R0 spec review.** Opus, fresh context, on this change before R1.

**R1 the prefs core** (zones: SETTINGS lib/store files +
`stores/auth.ts`; takes `App.vue` (nav_collapsed; DONE hand-over),
`compareModePrefs.ts` (S6 hand-over), `useSplitWidth.ts` (unzoned
today; placed by the zones.md edit), `stores/dashboards.ts` (OUT→R1
lend); lent by hand-over: `useTheme.ts` (S1b/DONE), `ThemeToggle.vue`,
`AppLanding.vue`, `DashboardView.vue` (S6b); server:
`routes_settings.go`,
`query/settings.go`, `auth/routes.go`, `openapi.go`,
`api/openapi-v1.json`). `ResultsTreeSidebar.vue` (`grouping_last`,
SCALE) and `TestRunsView.vue` (S5, SCALE-dirty in the worktree) join
the first slice that opens AFTER add-web-scale commits — R1 if it
has committed by then, else R2 (round 1, item 7).
* `lib/prefs/registry.ts`, `stores/prefs.ts`, `usePref`; the buckets,
  hydration, coalesced PUT, pending/offline, visibility refresh, legacy
  key migration.
* Every call site in the registry table moves to `usePref`;
  `useUserPref.ts` and `historyPrefs.ts` become thin re-exports, then
  are deleted when no importer remains.
* Server: `DELETE /me/prefs`, the `anonymous` refusal, the 4 KiB cap;
  OpenAPI regenerated.
* Tests: unit (each hydration rule in §3.3 as its own case: pending
  wins, server wins, first-sync adopt + the first-sync limit — a
  synced bucket takes the default for a server-lacking key and pushes
  nothing (the reset-not-resurrected case), seed on first sign-in,
  signed-out never shows the previous account, auth-unknown keeps the
  account bucket, two-tab bucket merge, unregistered keys untouched,
  coalescing, offline retry); Go IT for the new endpoint and the
  anonymous refusal on all four writes (adversarial: a key principal
  cannot reset another principal's prefs; the 4 KiB cap's existing
  400); a design-law entry banning `localStorage.*` for registered
  keys outside `stores/prefs.ts`.

**R2 Preferences** (zones: `views/PreferencesView.vue`,
`components/preferences/**`; takes `App.vue` identity menu and
`router/routes.ts` — both DONE hand-overs).
* Route `/preferences/:section?`, the rail (§3.1), Appearance, Defaults,
  Notifications, Profile & password (new), Access tokens, Sessions,
  Connection & data; instant apply + the sync status line.
* `git mv` MyTokens, MySessions, NotificationsSection, the theme part
  of UserPlane into `components/preferences/`; UserPlane's raw KV table
  is deleted.
* Identity chip menu: "Preferences" first for every auth state;
  "Settings" only when the principal can write some setting.
* Density wired to the row-height token; motion pref wired to the
  reduced-motion tokens.

**R3 the Settings shell** (zones: `views/SettingsView.vue`,
`components/settings/frame/**`; takes `router/routes.ts` + `App.vue`
`settingsProject` (both DONE hand-overs), `NavInfoItem.vue` for the
About move by hand-over from S6b).
* Path routes for org/space/project, the rail with the scope select,
  scope-filtered topics in canonical order, the compact master-detail,
  the legacy redirect table (§4.3), the About move.
* `SettingsSection`, `SettingRow`, `SettingsSaveBar` (domain-free, built
  to graduate to `components/ui/` at S7), the section dirty registration
  on the layer stack (or a local guard with a BLOCKED note if S2 is
  absent).
* `lib/settingsIndex.ts`.
* `ScopeEmptyState.vue` deleted with its 15 call sites.

**R4 the section migration** (zone: `components/settings/**`).
Section by section onto the row anatomy and the save model: Report
defaults, Metrics, Defects (ResolutionPolicyForm), Labels &
properties, Filters, Link types, Requirements, Milestones, Spaces,
Virtual projects, Variables, Runtime, Export & import. Cards removed.
The S6b settings items (§5). Each section's existing tests stay green
or are rewritten in the same slice.

**R5 docs + journeys.** `docs-site/docs/guides/preferences.md` (new:
the two homes, sync behavior, signed-out behavior, reset),
`projects-settings.md` updated to the new URLs and rail, sidebar entry
in `docs-site/sidebars.ts`; journeys `settings-ia.e2e.ts` (doors,
scope switch, legacy redirects, read-only member),
`settings-prefs-sync.e2e.ts` (two browser contexts, one user: a theme
change in A appears in B after a visibility change; offline pending
wins on reconnect; a reset on A is NOT resurrected by B's wake-up
sync — B takes the defaults; an offline reload keeps the account
bucket and its writes sync on reconnect; two same-user tabs keep
both changes; sign-out shows local prefs); screenshot refresh for
the docs.

---

## 7. Decisions log (with reasons)

1. **Two homes, not one page with two groups.** Four of five products
   separate the doors; Linear's one door still splits the rail and
   hides admin. Our current single page leaks scope chrome into
   personal pages (A1). Separate routes make the separation
   structural.
2. **The name is "Preferences"** (the owner's word), and it contains
   an Account group: one personal door is simpler than GitLab's two
   (Edit profile + Preferences).
3. **Scope in the path, not a radio row.** Every researched product
   puts the context in the URL path and reaches settings from the
   thing. It also removes the `?project=` plumbing (A12).
4. **Rail shows only real topics; this reverses the
   "topics identical at every scope" rule** of the previous settings
   change. That rule produced 15 dead-end cells out of 30. Stability
   is kept by a canonical order (topics appear or not, never move);
   inheritance teaching moves onto the inherited row, where it is
   actionable.
5. **Sections with hairlines, not cards.** DESIGN.md's flat-hairline
   language (add-design-system §5) and the "cards only when best"
   law; settings pages are lists of rows, the canonical non-card
   content.
6. **Instant prefs, explicit admin saves.** Blast radius decides:
   personal and reversible → instant (GitHub appearance); shared and
   audited → explicit per section (GitHub Update, GitLab Save changes,
   Vercel Save). GitLab's explicit-save preferences were considered
   and rejected: a Save button on a theme pick is friction without
   protection.
7. **Granular keys over a blob.** Concurrent edits from two devices to
   different keys must both survive; the existing API already merges
   per key.
8. **Sync only for login sessions.** auth=none shares one principal
   across browsers; bearer keys are credentials, not people.
9. **Local wins only for pending offline writes; otherwise server
   wins.** Matches the brief ("server value wins on login, local wins
   offline") and needs no cross-device clock comparison.
10. **Runtime KV demoted to Advanced, not deleted.** It is the escape
    hatch admins need (env-overridable keys), but never the front door.
11. **About leaves Settings.** The build chip already owns version
    facts; repeating them on every settings page is noise.
12. **No settings search UI.** ≤ 16 items per rail; the palette gets
    the index.

---

## 8. Open owner calls (defaults ship if unanswered)

1. **Org landing topic.** Default: **Defects**. Alternative: a short
   "Overview" page listing the scope's topics with one line each.
2. **Storage placement.** Default: **`/storage` stays a top-level tail
   item** (the owner's earlier "settings and info needs to be on the
   bottom" placement). Alternative: it becomes Settings → Organization
   → Storage & retention and the tail keeps only Settings.
3. **`nav_collapsed` becomes per-device.** Default: **device**.
   Alternative: keep it account-synced.
4. **Signed-out preferences door.** Default: the identity area shows a
   **sliders icon** opening Preferences (Appearance + Defaults only)
   when signed out, GitHub's pattern. Alternative: theme toggle only.
   (The GitHub citation is unverified — round 1, item 10 — but the
   default stands on our own auth=none deployments: anonymous
   visitors get real preferences either way.)
