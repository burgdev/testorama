# Proposal: add-spaces-first-class (spaces in every URL, the space selector)

## Why (owner ruling, verbatim)

> "spaces should be fixed in the url and each projects needs to belong
> to a space. Above dashboards (on the left menu) I want to select my
> space (if more than one). Per default there is one default space (not
> needed to show this selector, but still in the url)."
>
> "Spaces are first class citicen. The idea is that different
> departements can use spaces inside a org, each space has its own
> projects. They are usually not over different spaces (altaugh we
> could do that i nfuture with virtual spaces)."
>
> "A user can belong to differen spaces .."

## What changes

### 1. Space-scoped URLs everywhere (the SPA routing law)

Every SPA route moves from `/projects/:project/...` to
`/spaces/:space/projects/:project/...`. The space segment is ALWAYS
present — including the default space. The server already 301s
project-scoped paths to space-scoped ones; the SPA now matches them
directly (the c21ece6 redirect route is REVERSED: project-scoped URLs
redirect to space-scoped, not away from it).

- Route definitions: all project-scoped routes gain the `spaces/:spaceId/`
  prefix
- Internal navigation: every `<router-link>` and `router.push` that
  targets a project page includes the space (derived from the current
  route's spaceId or the project's space)
- The space selector switching spaces navigates to the new space's
  projects overview

### 2. The space selector (nav rail)

- Sits ABOVE Dashboards in the left nav rail
- Shows when the user belongs to more than one space (a dropdown or
  a segmented control)
- When only one space: no selector, but the space is still in the URL
- Switching spaces navigates to the new space's landing/projects

### 3. The default space

- The existing default space (orgs tenancy slice) is always present
- New projects are assigned to the currently selected space (or the
  default if none selected)
- The default space appears in URLs like any other: `/spaces/general/projects/...`

### 4. What does NOT change

- API calls: the API already works by project ID directly — the space
  segment is URL routing only
- Virtual projects: space-bound by existing law (virtual_project_defs.space_id)
- Cross-space projects: not now (the owner's future "virtual spaces")
- Orgs tenancy: the org boundary stays; spaces are WITHIN an org

## Impact

web/src/router/routes.ts (every route), the nav rail (App.vue or the
shell), all views that link to project pages, the API client (no change
— project IDs are direct). The server's 301 redirect stays (it's the
correct server-side behavior). This is a routing-layer restructuring
plus the selector UI.

## Prerequisite

The space-scoped redirect route (c21ece6) must be replaced — it currently
strips the space segment, which is the opposite of this ruling.

## Verification protocol (owner law: "tested and verified visually properly")

### Found during baseline verification (2026-11-12 22:30)

The c21ece6 sync redirect had an array-stringification bug — Vue Router
4 repeatable params (`:pathMatch(.*)*`) are arrays; the template literal
joined them with commas (`demo,testruns,run_...,report` became one
project name). Visual verification via chrome-devtools caught it live:
"no such project: demo,testruns,run_...,report". The lane's resolver
component (ProjectSpaceRedirect.vue) replaces it — no sync redirect,
an API-resolved space.

### The checklist (every surface, after the lane lands)

1. TESTS: pnpm vue-tsc -b && pnpm vitest run (full suite, zero skips)
2. URL LAW: /spaces/{s}/projects/{p}... renders; /projects/{p}/...
   redirects to space-scoped (resolver); F5 on report?tab=history#res_...
   preserves tab + selection
3. SPACE SELECTOR: visible above Dashboards when >1 space; hidden when
   1; switching navigates to the new space's projects
4. REPORT: tree + detail; new test selection lands on Summary; History
   loads its results; no comma bug anywhere
5. COMPARE: all three modes (history/matrix/defect) render from
   space-scoped URLs; matrix badge + disabled state; ?tab= URL law
6. DEMO: rebuilt binary + fresh dist; every surface screenshotted and
   reviewed before the change archives
