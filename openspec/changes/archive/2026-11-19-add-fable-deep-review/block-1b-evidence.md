# Block 1b evidence digest — Secondary surfaces: cases, milestones, dashboards, compare, space, settings, storage

Orchestrator lane (the GATHERER; advisor protocol), read-only over
web/src + internal (storage/spaces server cites) + the sweep evidence.
Fable judges THIS document; every claim cites file:line (HEAD-of-lane
accurate). Verbatim excerpts are the load-bearing code. ONE file
written: this digest (+ the sweep extension, the one allowed edit).

Block 0's law in force (round 2, owner-decoded): compact ≤640 /
narrow 641–1023 / wide ≥1024 (`web/src/lib/viewport.ts:5-9`); the
owner's rulings D1 BOTTOM BAR (not drawer), D2 rail line 1023, D3
scrolling tables, D4 Edit HIDDEN at compact, D5 filter builder reaches
mobile, D6 SOFTENED — "mobile can show less": primary content visible,
secondary reachable or honestly reduced, never a broken layout
(block-0-strategy.md §8). Block 1b grades on that.

---

## 0. THE SWEEP EVIDENCE INDEX (manifest → captures per surface)

`.review/screens/manifest.json` — **164 captures + 1 explicit skip**,
by `scripts/screenshot-sweep.mjs` against the seeded demo (port 8670).
Grid: 31 routes × {light, dark} × {desktop 1440×900, mobile 390×844}
plus 10 state captures. **scrollGate: 164/164 PASS — zero failures, zero
errors** (`document.documentElement.scrollWidth ≤ viewport` on every
route at both tiers; manifest.json). The sweep was EXTENDED this
round (the one allowed product-adjacent edit) with the 1b gap list:
`space-id`, `settings-spaces`, `settings-tokens`,
`dashboards-manage`, `case-metrics`, `compare-history`,
`compare-matrix`, `compare-defect`, `board-widget` (sweep.mjs ROUTES)
+ the `case-notfound` / `board-notfound` states (STATES).

Block 1b's surfaces (route → view → capture stems, all under
`.review/screens/`, `-populated-{theme}-{vp}.png`):

| Surface | Route | View | Captures |
|---|---|---|---|
| Space landing (slug) | `/spaces/:spaceId` | SpaceView.vue | `space-*` (4) — ⚠ renders EMPTY, §3 P1 |
| Space landing (id) | same | SpaceView.vue | `space-id-*` (4) — populated (2 members) |
| Dashboards shell+board | `…/dashboards[/id]` | DashboardsShell/DashboardBoardView | `dashboards-*` (4), `landing-*` (4) |
| Board edit | `…/dashboards/:id/edit` | DashboardBoardView | `board-edit-*` (4) — mobile = view (D4), §5 |
| Boards manage | `…/dashboards/manage` | DashboardsManage.vue | `dashboards-manage-*` (4, new) |
| Single widget embed | `…/dashboards/:id/widgets/:wid` | BoardWidgetView.vue (meta.bare) | `board-widget-*` (4, new) |
| Test cases | `…/testcases` | CasesView.vue | `testcases-*` (4) |
| Case detail | `…/testcases/:caseId` | CaseDetailView.vue | `case-detail-*` (4) |
| Case metrics | `…/testcases/:caseId/metrics` | CaseMetricsView.vue | `case-metrics-*` (4, new) |
| Milestones | `…/milestones` | MilestonesView.vue | `milestones-*` (4) — demo has 0 milestones (honest empty) |
| Compare entry | `…/compare` | CompareEntryView.vue | `compare-entry-*` (4) |
| Compare run-pairing | `…/testruns/:id/compare` | TestRunCompareView.vue | `compare-*` (4) |
| Compare history mode | `…/compare/history` | CompareModeView.vue | `compare-history-*` (4, new) |
| Compare matrix mode | `…/compare/matrix` | CompareModeView.vue | `compare-matrix-*` (4, new) |
| Compare defect mode | `…/compare/defect` | CompareModeView.vue | `compare-defect-*` (4, new) |
| Settings | `/settings` | SettingsView.vue | `settings-*` (4) + `settings-spaces-*`, `settings-tokens-*` (8, new) |
| Storage | `/storage` | StorageView.vue | `storage-*` (4) |
| States (1b-owned) | — | — | `case-notfound-*`, `board-notfound-*` (8, new); `dashboard-empty-*` (4, B1A round) |

NOT swept (the honest gap list): the settings sections beyond
spaces/tokens/general (variables, virtual-projects, requirements,
milestones-sources, notifications, sessions — URL-reachable via
`?section=`, not captured); the board `?focus=`/`&tv=1`/`?nav=0`
variants beyond the bare widget; compare `?mode=dual`; the Unassigned
runs tab; the export/import dialog open; the board-widget error
states; cases empty/error (code-cited only, §4); storage outage.

---

## 1. THE SURFACE MAP (every secondary route: what / who / states)

### 1.1 The spaces family

**`/spaces/:spaceId` — SpaceView.vue (routes.ts:91-94).** The space
landing: member projects + aggregate health, "the space-scoped
counterpart of the projects overview, composed from the projects
listing (spaceId/spaceName) + newest-run fetches" (SpaceView.vue:5-10).
Members = `projects.items.filter((p) => (p.spaceId ?? '') ===
spaceScope.value)` (SpaceView.vue:49) where spaceScope maps the
reserved `general` segment to `''` (:47) — **the segment is compared
VERBATIM to the projects' space IDs; no slug resolution** (§3 P1).
Aggregate = summed counters over members' newest runs + a per-verdict
project rollup "a project without runs counts as no-runs, never as
passing" (:66-84). States: ErrorState when the listing fails
(`Projects unavailable: …`, :176-180); EmptyState "No projects in
this space / Either this space has no member projects yet, or the
space id is unknown…" (:182-186 — the copy covers the slug bug's
symptom honestly, which is why it hid); loading skeleton. Who:
everyone (the visibility-scoped listing); B0-17's hidden columns are
GONE — pass rate and run count render on every member row now
(space-id-populated-light-desktop.png shows `93% · 2 runs` /
`— · 20 runs`). Block 0 law satisfied on the id form.

**Settings → Spaces (global scope)** — SpacesSection.vue: "admin CRUD
for single-level project containers plus project membership. Single
level by design… Deletes are safe by construction server-side: the
space's projects become ungrouped, nothing else changes" (:5-10).
Who: admin plane (`GET/POST/PUT/DELETE /api/v1/admin/spaces`, :36,58,
78,84). States: loading, loadError (`Spaces did not load` — "an
outage never reads as 'no spaces'", :38-42), "No spaces yet: create
one to group projects." (:217-220). Destructive delete = the house T2
inline confirm (ConsequenceStrip; §3 P3). Member chips carry an
ungroup `×` per project (instant, no confirm — reversible by
re-assign; the strip copy states the consequence for the space
delete, `removeCopy` :125-128).

**Virtual projects (global scope)** — VirtualProjectsSection.vue:
"the admin plane for virtual projects, with the SPACE-FIRST member
picker… a cross-space virtual project cannot even be assembled in
this UI (the server-side one-space validation mirrors the same law on
every write)" (:5-14). Who: admin.

### 1.2 The dashboards family

**DashboardsShell `…/dashboards` (routes.ts:145-160)** — "the ONE
parent under the whole dashboards IA. The tab strip stays MOUNTED
across board switches (no remount flash); the board area swaps in a
nested <router-view> with a 120ms opacity crossfade" (DashboardsShell
.vue:3-8). Children: `''` (landing → default board resolve, template-
picker empty), `manage`, `:id/edit` (IS A ROUTE — shareable, Back
exits, the leave guard owns unsaved drafts), `:id`. Session
last-viewed mirror in sessionStorage, NO cross-session mirror
(:23-30 — user ruling "Go to default view").

**DashboardBoardView** — view + edit in one component; `?nav=0` bare
(slim BoardBareHeader), `&tv=1` TV scale, `?focus=<wid>` one widget
full-area, `?refresh=` cadence (doc :1-22). **D4 IMPLEMENTED**: "the
drag/resize builder does not exist at ≤640, so an /edit URL on a
phone lands on the view the same way; the More sheet's 'Edit needs a
wider screen' note is the honest signpost" (:76-80; the watch
router.replaces board-edit → board at compact :81-90 — verified in
the board-edit mobile capture, §5). Editing a project board you
cannot maintain FORKS it ("Edit a copy" POSTs a personal copy, :58-60).
States: "Loading dashboard…", "Dashboard not found. → Back to
dashboards" (:486-496), the teaching EMPTY board ("This board is
empty / Widgets you add in edit mode appear here." + the Edit verb
hidden at compact, :503-518 — `board-empty` testid).

**DashboardsManage `…/dashboards/manage`** — "the full dashboards
list… Project boards (shared, maintainer-curated) + personal (the
caller's own), the New-dashboard popover, set-default, and the
scope-moving row actions… delete is an INLINE confirm row (never
window.confirm — the impeccable law)" (:4-12). Who: `canMaintain`
gates project-board actions (:41); everyone sees + manages their own.
Row actions ride an NDropdown kebab; delete escalates to the inline
`confirm-delete-*` row (DashboardsManage.vue:115,130,225-241).

**BoardWidgetView `…/widgets/:wid` (routes.ts:165-170, meta.bare)** —
"one widget edge-to-edge — the same-origin embed surface… the session
cookie authenticates, every visibility/standing-filter boundary
applies as the viewer — no new auth" (routes.ts:157-163). Inherits
the board's filter grammar, `?title=0`, `?theme=`. States: "Dashboard
not found." / "Widget not found." plain-text paragraphs
(BoardWidgetView.vue:105-112 — honest but unstyled; the bare surface
has no shell states).

**DashboardTabs** — the section chrome: underline list at wide, 34px
strip at narrow, **24px CHIP strip at compact** (:78-83); overflow
tabs collapse into a searchable More popover "sections Pinned/
Project/Personal, a pin" (:17, :173) — the mobile captures show
`More 2` doing exactly that.

### 1.3 The cases family

**CasesView `…/testcases` (routes.ts:171-175, filterable) —** "the
stable case registry — list with current status, runs, flaky% +
muted badges, RSQL filter; click opens the case detail" (CasesView
.vue:2-5). URL: `?filter= &order= &saved= &show=hidden` — edits
REPLACE (:126-135 the coalesced quick-patch writer), quick favorite
chips share Test runs' pattern (:85-89). `muted only` / `show hidden`
collapse behind the compact ⋯ More (:46-70 — the check glyph carries
state); the table scrolls with edge fades + the CASE identity column
pinned (:42-44, Block 0 D3). Who: everyone reads; `?show=hidden` is
"the maintainer's hidden-cases view (server role-gated)" (:72-73).
States: RefreshStaleNote keeps a loaded table on a failed refresh,
ErrorState only when nothing loaded, EmptyState "No cases match this
filter → Clear the filter" vs "No cases yet → Upload results and the
stable cases appear here." (:313-341) — 1a's exact grammar.

**CaseDetailView `…/testcases/:caseId`** — identity header (status,
flaky%, muted, mute/unmute), the cross-testrun history timeline, the
run strip (:1-9). The mutes fetch degrades ALONE ("a mutes outage
must never blank the case view", :60-63). Error object captured so
ResourceState derives its mode — "a 404 reads 'Test case not found'
with the way back (retrying a missing case is pointless)" (:46-49).
Collab panels (members/comments/changelog) ride canCollabWrite /
canModerateCollab (:27-28). `case-notfound-*` captures the 404.

**CaseMetricsView `…/testcases/:caseId/metrics`** — "the deep-linkable
metrics page… the shareable URL (…?dims=…&from=30d) and the tier-2
iframe target (?embed=1 renders without the breadcrumb chrome)"
(CaseMetricsView.vue:1-7). The case name is fetched best-effort
("name is decoration; the panel still renders", :39-42). The demo
case has no metrics → the honest "No metrics extracted" empty state
(capture; MetricHistoryPanel.vue:338).

### 1.4 Milestones

**MilestonesView `…/milestones` (routes.ts:199-207)** — "the list
(name, status, verdict, the readiness census, dates) + the Unassigned
bucket + create/rename/merge + release/archive transitions +
Re-derive with its dry-run preview" (:2-8). `?tab=unassigned` opens
the bucket; the tab badge loads INDEPENDENTLY ("a failed list load
must never take the live Unassigned surface down", :92-101). Error
copy distinguishes "The milestones API is not mounted on this server
yet" (404) from a plain load failure (:102-106). The table scrolls
with fades (MilestonesTable.vue:29-36, :395). Demo state: 0
milestones, 19 unassigned runs — the capture pair doubles as the
empty-state evidence ("No milestones yet: they appear automatically
once a run carries a source-rule property (key `milestone`), or
create the first above." MilestonesView.vue:314-319).

### 1.5 The compare family (four routes, one shell)

**CompareEntryView `…/compare`** — the legacy front door, "pure URL
mapping, no fetches": cross-run `?left&right&leftRun=A&rightRun=B`
links → history mode; same-run `?run=` → matrix; everything else
falls to CompareResultsView (:5-20). `replace`, never a history
entry (:24-26).

**CompareModeView `…/compare/:mode` (routes.ts:309-313, uncapped)** —
THE unified host: history (the test's own attempts), matrix (the
parameter table), defect (the defect's occurrences) (:4-18). The M1
grammar: "Base is PINNED (?base= pushes — Back restores the old
base), Target is the rail selection (#rid replace-written). Swap
trades them everywhere. Mode switching KEEPS the anchor result…
unavailable modes stay visible, disabled, with their reason. Diff |
Side by side rides ?mode=dual" (:19-26). §3 P7 verifies the #rid
replace law LIVE. DualReport STACKS below wide: `stacked = compact
|| narrow` (DualReport.vue:68-70) — Block 0 §2.4's "dual → stacked"
row, implemented.

**TestRunCompareView `…/testruns/:id/compare` (routes.ts:249-258,
uncapped)** — the run-pairing page: "both run selectors ARE the
item-6 RunSwitcher… the swap button, and THE filter row — the delta
strip (S1: Changed = the four transitions' union, pressed by
default)" (:6-12). URL law: "?base= explicit…; #caseId is the
selection semantic (replaceState, never history spam — the report
view's law)" (:18-21). NAMES: "C3's ComparePair carries caseId/
stableKey but no display name — the page joins names
opportunistically… rows past the list page fall back to the stable
key. The durable fix is the field on the pairing wire (reported to
the C3 owner)" (:23-30).

### 1.6 Settings (`/settings`, routes.ts:364) — the admin plane's front door

**SettingsView** — "a SCOPE selector (Global / a Space / a Project,
all in the URL) and ONE topic list that stays identical at every
scope… 'My account' splits out: it is yours alone" (:3-11). URL:
`?scope=global|space|project + ?space=/?project= + ?section=`; legacy
`?tab=` + retired keys redirect on mount, synchronously FIRST
("a ?tab= link must never wait on the API", :175-190). Topic list
(SettingsView.vue:77-89): general · defects · labels · filters ·
requirements · milestones · variables · spaces · virtual-projects;
My account (:91-99): preferences · tokens · sessions · notifications.
**Placeholders are gone** — "every nav entry is a live surface;
topics without a surface at the current scope render the ONE
consistent empty state (ScopeEmptyState), which teaches where the
surface lives and can switch you there" (:12-15). Nine ScopeEmptyState
branches in the template each carry title + body + a switch-me
action (e.g. spaces at non-global: "Creating, renaming, and
assigning projects to spaces is an admin task on the global plane. →
Manage spaces at the global scope"). The scope switcher is a WAI-ARIA
radiogroup with roving arrows/Home/End (:278-296). Section clicks
PUSH ("Back walks the sections you visited instead of exiting
Settings", :246-248). The about footer carries server version + the
UI BUILD STAMP "compare against the server version above — a stale UI
stamp means the binary embeds an old dist" (:648-662).

The section components (roles + destructive surfaces):
- **GlobalSettingsSection** — "server-wide settings, applied without a
  restart… Secret-typed values are stored write-only — shown as
  configured, never echoed back" (:4-8). Admin.
- **ExportImportCard** (global + project general) — "Import is a
  two-step, never-implicit flow: 1. POST {doc, apply:false} →
  ImportPreviewDialog renders the diff 2. the explicit Apply button
  POSTs {doc, apply:true}" (:8-14). No un-previewed write exists.
- **MyTokens** — "List (never key material — prefix hint, scopes…),
  mint dialog…; the server caps at YOUR effective scopes and refuses
  excess naming the scope — that refusal is shown verbatim), the
  one-time tor_… reveal, revoke with confirm. The MCP endpoint row
  (add-mcp-oidc): the hosted /mcp URL… copyable" (:4-14). auth=none
  honesty: "the server answers 503 login-unavailable in none mode…
  renders as the quiet guidance state" (:16-19).
- **MySessions** — "this account's login sessions… with revoke —
  'sign out everywhere' is row-by-row honesty, no bulk magic. The
  CURRENT session is marked and never revoked here" (:4-9); 503
  guidance state under auth=none (:11-12).
- **NotificationsSection** — "own subscriptions (the self plane —
  the principal IS the resource) + the channel-plugin registry. Each
  rule: which event, to which channel, optionally filtered by
  project + a predicate, digest-batched, quiet-hours-gated. The
  admin plane (/notifications) is the M3-members surface — not here"
  (:4-10).
- **Registries** — LabelKindRegistry + PropertyTypeRegistry (labels
  section, project scope), FilterGroupsEditor (filters, project),
  Requirements/GlobalRequirementsSources, MilestoneSourcesCard,
  TemplateVarsEditor (variables, global-only: "{var.*} template
  variables are set once for the whole server"), InheritableSetting
  (the global→space→project seam: "Inheritable rows state their
  source and effective value", SettingsView.vue:17-19).

### 1.7 Storage (`/storage`, routes.ts:367)

**StorageView** — "One pane, three bands: the org totals strip (the
UNION of distinct blob hashes, whole-DB bytes with the probe method,
pinned bytes), the retention + sweep band (the effective ladder,
overrides, the next-sweep estimate), and the per-project table with
trend sparklines from usage_snapshots" (:4-9). Label laws render as
COPY, not tooltips: "per-project bytes are NOT additive (the org
total is the union), and per-project DB bytes are row-proportional
estimates" (:11-13 — the capture shows the footnote verbatim). The
freshness law: "every figure is the rollup's as-of state, never a
live aggregation — the stamp says how old, the refresh verb
recomputes now" (:118-121 doc / asOfLabel :97-104); refresh failure
"keeps the rendered figures and surfaces inline (the page never
blanks for a failed refresh)" (:126-127). Who: "Storage analytics
are on the admin plane — use an admin key, or ask for a key with the
usage:read grant" (the 403/401 branch, :58-66). The table scrolls
with fades + a sticky PROJECT column (:33-35 — §2.4's storage row,
implemented).

---

## 2. THE SWEEP EXTENSION + THE GATES

`scripts/screenshot-sweep.mjs` ROUTES grew by nine 1b routes + two
notfound STATES (sweep.mjs, the "Block 1b" block). Everything re-ran:
**164 captures, 0 errors, 0 scrollGate failures** — including the
mobile 390 tier for every secondary surface. The round-1 failure
classes are closed: settings/storage use the real routes (B0-09
fixed), testruns mobile is 390-pass (was 910), the compare modes and
case-metrics/board-widget surfaces now exist as evidence. Note for
grading: the sweep's `space` capture uses the SLUG form
(`/spaces/testing`) because that is what every in-app link produces
after the server heals project URLs to their canonical slug form
(§3 P1) — the `space-id` capture was added as the control.

---

## 3. THE PROBE LIST (7 probes — evidence, not fixes)

**P1 — the space landing's two URL forms (B0-18). VERDICT: REAL BUG
(must). PROBE-FINDING.** The server heals space-scoped project URLs
to the SLUG form: `curl /spaces/spc_…7A/projects/demo/testruns` →
301 → `/spaces/testing/projects/demo/testruns` (verified live). So
the slug IS the canonical post-reload segment, and spaceNav.ts
codifies it: "a REAL space answers by its id or slug interchangeably
(the SPA writes the id… the server heals either form to the canonical
slug on reload, so a post-F5 URL may carry a slug and every consumer
below treats the segment as OPAQUE)" (spaceNav.ts:9-15). But
SpaceView compares the segment to the projects' space IDs with no
slug resolution: `members = projects.items.filter((p) => (p.spaceId
?? '') === spaceScope.value)` (SpaceView.vue:49) — the listing
carries `spaceId` (spc_…), never the slug (internal/query/service.go
:1844-1848: `COALESCE(p.space_id, ''), COALESCE(sp.name, '')`).
Captures: `space-populated-light-desktop.png` = "No projects in this
space" (slug form); `space-id-populated-light-desktop.png` = both
members + aggregates (id form). The DB confirms membership
(.demo/testorama.db: demo + avantgarde-system-integration-test both
carry space_id spc_01M75QMADNA1YBSNF79JGBZN7A). Every post-reload
visit to a space URL the server canonicalized shows an empty space.
Fix direction (NOT applied): resolve the segment by id OR slug
against the listing (match spaceId OR spaceName===segment under the
known-slug law), or list spaces from the admin plane with fallback.

**P2 — settings persistence across reload. VERDICT: HOLDS (clean).**
Live probe at project scope: arm Manual on the InheritableSetting
selector → pick the manual verification mode → Save (PUT
/api/v1/projects/demo/settings) → RELOAD → the manual radio stays
checked (persisted); "Reset to inherit" (DELETE) returns the plane to
inherit — the server state verified clean after (global `set:false`,
project settings `[]`). Autosave is NOT the pattern: every form has
an explicit Save; the radios arm a DRAFT (`@click="mode = m.value"`,
ResolutionPolicyForm.vue:264) and dirty tracking gates the button
(:107-114). (Probe honesty note: the first attempt clicked the scope
SWITCHER radio — `settings-scope-space`, DOM order put it second —
and "verified" URL persistence, not value persistence; the corrected
run is the evidence above.)

**P3 — destructive-action guards. VERDICT: GUARDED (clean).** Live:
settings→spaces row Delete → the ConsequenceStrip renders the exact
consequence: **"'Testing' is deleted. Its 2 projects are only
ungrouped; nothing else changes. [Delete] [Cancel]"** (removeCopy,
SpacesSection.vue:125-128; capture `probe-spaces-delete-confirm-
light-desktop.png`); Cancel restores the row trigger AND focus (the
fix-round MUST 3 focus law, :109-117). dashboards→manage kebab →
Delete → the inline `confirm-delete-*` row "Delete? [Delete] [Keep]"
(DashboardsManage.vue:225-241; capture `probe-board-delete-confirm-
light-desktop.png`); Keep cancels. No window.confirm anywhere in the
zone (grep = 0). Tokens/sessions revoke + import-apply carry the same
strip/dialog grammar (MyTokens.vue doc :6-8; ExportImportCard.vue
:8-14). Nothing was deleted (both probes cancelled).

**P4 — the usage view's numbers vs the demo's real data. VERDICT:
HONEST (clean).** The capture vs `GET /api/v1/admin/usage?scope=org`:
org blobs 221.2 MiB = 231,905,170 B ✓; database 206.5 MiB ✓
(page_count*page_size method rendered as copy); rows 8,616 ✓ with
"64,901 live attachment refs" ✓; per-project — avantgarde 221.1 MiB
(231,860,237 ✓, tooltip carries the raw bytes) / demo 7.6 KiB
(7,733 ✓) / examples-c 310 B ✓; retention ladder 7d large / 30d
attachments / 14d raw-passed / 180d raw-failed / 30d grace / 365d
run rows ✓ (API `retention` object); quota "no quota configured" ✓;
next-sweep "~in 14 h (daily at 02:00 local, estimate)" present; the
"as of 11:05 AM" stamp ≠ capture time = the rollup's as_of, exactly
the freshness law (StorageView.vue:118-121). The NOT-additive
footnote renders above the rows.

**P5 — role-gated surfaces under a lesser role. VERDICT: UNTESTABLE
in the demo (evidence is code-cited).** auth=none short-circuits to
the anonymous admin principal: `curl -H "Authorization: Bearer
tor_garbage" /api/v1/admin/usage` → **200** (the header is ignored in
none mode; MyTokens.vue:16-19 documents the same for token minting —
"a minted token would be inert"). So no lesser role exists to probe
against the live demo. Code-cited gates for a real-auth deployment:
StorageView's 403/401 branch with the "usage:read grant" guidance
(:58-66); SpacesSection/VirtualProjectsSection/GlobalSettingsSection
ride /api/v1/admin/*; `?show=hidden` "the server role-gates the view"
(CasesView.vue:72-73); canMaintain gates board mutations and forks
(DashboardBoardView.vue:58-60, DashboardsManage.vue:41); MyTokens'
server-side scope cap. Block 4 owns the adversarial half.

**P6 — the API-explorer/docs + tracker-config question. VERDICT: no
API-explorer surface exists in the SPA (grep swagger/openapi/explorer
over web/src = the types file only).** The API docs surface is the
OpenAPI file itself (api/openapi-v1.json, drift-tested both ways:
internal/server/openapi_test.go + routes_mux_drift_test.go:30-31) +
the docs site (docs/, Block 6). "Tracker config" in the SPA =
NotificationsSection's channel registry (notifications rules, §1.6);
requirements/milestone SOURCE rules live in their own sections; the
server-side tracker/vcs wiring is Block 3's zone. MyTokens' MCP
endpoint row is the only client-facing API-surface config (the /mcp
URL + docs link, MyTokens.vue:10-14).

**P7 — the compare target-step history law. VERDICT: HOLDS (clean).**
Live, history mode, clicking rail row NAMES (never the Set-as-base
button): `history.length` 2 → 2 → 2 across two target steps — the
hash moved (`#res_01M7BC5JQ…` → `#res_01M70YEA…`), entries did NOT
grow: replace-on-step, "never history spam" (TestRunCompareView.vue
:18-21 law; CompareModeView.vue:22-25 grammar). Control: clicking
"Set as base" DOES push (+1 entry) — by design ("?base= pushes —
Back restores it"). Probe lesson recorded: vue-router replace
rewrites history.state, so marker-based probes are invalid here;
length deltas are the sound instrument.

---

## 4. THE EMPTY / ERROR / LOADING MATRIX (the B1A-05 lesson: name the uncovered)

State family (shared, one implementation each): EmptyState /
ErrorState / ResourceState / RefreshStaleNote / LoadingSkeleton /
ScopeEmptyState (settings' own). CAPTURED states in bold.

| Surface | first-use / empty | error / not-found | loading |
|---|---|---|---|
| Space landing | **captured** (`space-*` — the slug-bug empty) + the populated control (`space-id-*`) | ErrorState "Projects unavailable" (code, :176-180) | skeleton (code) |
| Dashboards shell/landing | **`dashboard-empty-*`** (template picker) | rides the board/landing states | — |
| Board view | **`board-empty`** teaching state (capture exists via board-notfound? no — code-cited :503-518) | **`board-notfound-*`** ("Dashboard not found. → Back") | "Loading dashboard…" text (:486) |
| Boards manage | `.empty` block (code, :169-175) | per-action toasts ("Not deleted: …", :94) | store loading |
| Board widget (bare) | — | "Dashboard not found." / "Widget not found." plain paragraphs (code, :105-112 — no Retry/Back; the bare surface) | — |
| Cases | code-cited: filter-empty vs fresh-empty with verbs (:326-341) — NOT captured | RefreshStaleNote-keeps-data (:313-319) + ErrorState (:320-325) — NOT captured | skeleton (:318) |
| Case detail | EmptyState for no-history (code) | **`case-notfound-*`** (ResourceState 404 + Back) | skeleton (:275) |
| Case metrics | **captured** (`case-metrics-*` = "No metrics extracted") | panel ErrorState (code, MetricHistoryPanel) | panel skeleton |
| Milestones | **captured** (`milestones-*` = 0-milestone honest empty under the header row) | 404-not-mounted vs load-fail copy (:102-106) — NOT captured | skeleton |
| Unassigned lane | `.empty` (code, UnassignedRunsLane.vue:82) | independent badge-null tolerance (:92-101) | — |
| Compare entry/modes | `cmp-selection-empty` (code, CompareModeView.vue:1670) — NOT captured | docsError / moreError plumb the panes (:1564,:1601) — NOT captured | — |
| Settings | **captured** (`settings-*` general, `settings-spaces-*`, `settings-tokens-*`); ScopeEmptyState ×9 branches code-cited (template :440-600) | spaces loadError "an outage never reads as 'no spaces'" (:38-42); tokens 503 guidance — NOT captured | loading texts |
| Storage | org-with-no-projects shape (the table renders empty) — NOT captured | **403 branch code-cited** (:58-66); refresh failure inline (:126-127) — NOT captured | **skeleton rendered in every capture** (loading=true is brief; the capture shows the loaded page) |

UNCOVERED (the B1A-05-style honest list): cases empty/error, storage
outage/403, compare selection-empty, board-empty (the teaching
state), the tokens/sessions 503 states, every settings-section error
state beyond spaces. All are code-cited above; a states round (the
STATES fixture pattern — route-intercept with the documented envelope
shape) can capture them on demand.

---

## 5. THE MOBILE LEGS (the worst 3 secondary surfaces at 390, against Block 0's law as softened by D6)

Context first: the mobile refactor LANDED. Every 1b surface passes
the scrollWidth gate at 390 (§2); the shell is the owner-ruled BOTTOM
BAR (six items; BottomBar.vue), the report/defects sheet works
(1a's), dashboards stack full-width with 2-up KPI tiles and a "More
2" tab overflow (landing-mobile: "Pass rate 92.6%" unclipped, titles
readable — B0-03/B0-04 closed), board Edit is hidden at compact per
D4 with the More-sheet signpost (DashboardBoardView.vue:76-90 — the
board-edit mobile capture shows the view, correctly), compare dual
STACKS below wide (DualReport.vue:68-70). The worst three remaining:

1. **Compare (run-pairing) at 390 — the properties diff truncates its
   VALUES.** `compare-populated-light-mobile.png`: the page stacks
   correctly (Diff default, not Side-by-side — the right call), rows
   are two-line readable, the ‹1/4› walk works; but the Properties
   diff renders BASE and CURRENT values as side-by-side chips cut to
   "587363–Mai…" / "588752–Mai…". The diff values ARE the surface's
   primary content — under D6 ("primary content visible") this is a
   violation-grade should: stack the two values vertically (or
   label-prefixed full-width) at compact. Secondary: the zero-count
   transition chips wrap to ~3 rows ("Newly failing 0 / Fixed 0 /
   Added 0…") before any content — honest but loud.
2. **The bottom bar's first label truncates mid-word — on EVERY
   surface.** Six tabs at 390 with `.bar-tab { flex: 1 1 0; min-width:
   0 }` + `.bar-label { overflow: hidden; text-overflow: ellipsis }`
   (BottomBar.vue:239-247, :293-298) give the PRIMARY nav item
   "Dashboards" ~56px → "Dashboar…" on every mobile capture
   (settings-spaces, milestones, dashboards, compare, case-metrics).
   nav.ts:65-76 ships six labels. The aria-label carries the full
   meaning (BottomBar.vue:10) and D1's bottom bar itself is sound,
   but a mid-word ellipsis on the first tab is a legibility miss the
   Block 0 label law ("never truncate below a readable minimum")
   already names (B0-04's law, same class). Should: five tabs max
   (Milestones → More) or a short label ("Boards").
3. **Milestones' header row at 390 previews a table with no affordance
   — in the empty state.** `milestones-populated-light-mobile.png`:
   the 6-column header runs flush to the right edge ("Open defects"
   cut at the boundary) with NO visible fade, above the "No
   milestones yet" empty paragraph. The table HAS the fade machinery
   (MilestonesTable.vue:29-36, [data-scroll] :395) but an empty body
   gives the scroller nothing to overflow visibly, so the header
   overhangs silently — the B0-12 pattern half-honored in the one
   state the demo actually renders. Nice-to-should: hide the header
   row when `!milestones.length` (the empty paragraph is the state),
   or force the fade measurement with an empty body.

Non-findings verified clean at 390: settings (stack + topic list;
SettingsView.vue:800-812), storage (fade + sticky PROJECT column),
case-metrics (clean empty), dashboards-manage, compare modes, the
bare widget, both notfound states.

---

## 6. CROSS-BLOCK LEDGER (prior IDs against this block's evidence)

- **B0-18 (space landing "No projects")**: REAL, must — upgraded from
  "seed or view?" to a view bug with the server-heals-to-slug law as
  the trigger (§3 P1). B0's guess ("the seed assigns no space
  members") is disproven (DB has both members).
- **B0-12 (milestones 7-col clip)**: largely closed by R5 (scroll +
  fades + pinned identity), remainder = the empty-state header
  overhang (§5.3).
- **B0-11 (compare no narrow rule)**: closed — DualReport stacks
  below wide; the modes capture clean at 390; new residual = the
  properties-diff value truncation (§5.1).
- **B0-14 / D4 (builder on phone)**: closed as ruled — edit hidden,
  More-sheet signpost (verified in code + capture).
- **B0-17 (space landing hidden columns)**: closed — rate + runs on
  every member row at both tiers.
- **B0-03/04 (KPI tiles, board tabs at 390)**: closed (landing
  capture: 2-up tiles, full titles, unclipped values; More-overflow
  tabs). New residue: the bottom-bar label truncation (§5.2).
- **B1A consistency**: CasesView carries 1a's exact grammar (topbar
  TorFilter, replace-not-push, quick saved chips, ⋯ collapse,
  stale-keeps-data, empty-state verbs) — no divergence found.
  Divergences that remain deliberate: settings uses PUSH for section
  walks (its own law, cited), the bare widget routes have no
  ErrorState chrome (own viewport), storage/settings are global-plane
  (no project params).
- **B4 note (cross-ref)**: the demo's auth=none means every
  admin-plane surface in this digest is reachable anonymously —
  correct for a demo, but the 1b role-gating claims (§3 P5) are
  code-cited only until a real-auth deployment exercises them.

---

## 7. OPEN QUESTIONS — probe hardest (zai pre-review)

1. **P1's blast radius**: does any OTHER consumer treat the space
   segment as opaque-but-resolvable where SpaceView doesn't? (The
   project routes work — the server resolves slugs server-side for
   project paths; only the SPACE LANDING resolves client-side.)
   Check `ProjectSpaceRedirect` + the projects overview's space
   grouping before writing the fix lane.
2. **The bottom bar's six labels**: product call — five tabs +
   More, short labels, or icon-only first tab? (§5.2; D1's own
   ruling created the constraint.)
3. **Compare properties-diff at compact**: is stacking the values
   acceptable parity-wise (the awesome report has no compare
   surface — this is Testorama-own, so DESIGN.md is the only
   oracle)? (§5.1)
4. **The board-widget bare route's plain-text error states**: is
   "Dashboard not found." as a bare <p> honest-enough for an EMBED
   surface, or does it need the EmptyState grammar? (§1.2, §4)
5. **Settings' nine ScopeEmptyState branches**: all carry an action
   EXCEPT the two "lands with the space-inheritance API" ones
   (space-general, space-requirements) — deferral honesty or a gap?
   (SettingsView.vue template, the `body="…lands with the
   space-inheritance API"` copies.)
6. **The uncovered states list (§4)**: does fable judge them from
   the code cites, or order a STATES round first (the B1A-05
   precedent says captures)?

---

*Sources: web/src/{views/{SpaceView,SettingsView,StorageView,
CasesView,CaseDetailView,CaseMetricsView,MilestonesView,
DashboardsShell,DashboardsManage,DashboardBoardView,CompareEntryView,
CompareModeView,TestRunCompareView}.vue, components/settings/*.vue,
components/dashboards/{DashboardTabs,BoardWidgetView}.vue,
components/report/compare/DualReport.vue, components/milestones/
{MilestonesTable,UnassignedRunsLane}.vue, components/nav/BottomBar.vue,
lib/{spaceNav.ts,nav.ts,viewport.ts}, router/routes.ts},
internal/query/service.go:1842-1880, internal/orgs/projecturl.go,
api surface (live: /api/v1/projects, /api/v1/admin/spaces,
/api/v1/admin/usage, /api/v1/projects/demo/settings),
.demo/testorama.db (membership rows), .review/screens/manifest.json
(164 captures) + the probe captures (probe-spaces-delete-confirm-,
probe-board-delete-confirm-), scripts/screenshot-sweep.mjs (the 1b
extension), .review/probe-*.mjs (the live probes).*

---

## Judgment (advisor round 1 — opus as the owner's standing fallback; fable limit-bound)

Read: review-plan.md + this digest. Captures I opened because I didn't trust
the claims: `compare-populated-light-mobile`, `milestones-populated-light-{mobile,desktop}`.
Code I opened to check one new finding: MilestonesView.vue:164-175, the four
files that use `class="primary small"`, and BottomBar.vue:233-254.
P1 (space slug) is CLOSED by 52dd202 (review GREEN) and is not re-judged here.
That also answers open question 1 (blast radius): it was the landed lane's job.

Product bar: would the owner ship this to a team tomorrow? Mostly yes.
These surfaces are honest, guarded (P3), persistent (P2), numerically
true (P4), and history-clean (P7). That is a stronger base than 1a had
at the same point. One surface looks unfinished, and that blocks the verdict.

### Findings

**B1B-01 | must | Milestones (+ ReDerivePanel, MilestonesTable, PropertyTypeRegistry) | NEW: the gatherer missed this.**
Evidence: in `milestones-populated-light-{desktop,mobile}.png`, "Re-derive"
and "New milestone" render as browser-default buttons (black 1px border,
white fill, system font). "show archived" is a native checkbox. Cause:
MilestonesView.vue:164-167 uses `<button class="primary small">`, and
nothing styles `.primary`/`.small`. No global rule exists in web/src/styles
or App.vue (grep). None of the four users' scoped `<style>` blocks defines
it either. The same class appears in PropertyTypeRegistry.vue,
ReDerivePanel.vue and MilestonesTable.vue (row actions), so the fault
spreads past the header.
Why must: this is the primary verb of a surface that is a top-level tab in
both the sidebar and the bottom bar. It is the first thing a team sees on
Milestones. The browser defaults also replace the token hover, focus and
active states, which breaks user law 9 ("interactions must work correctly").
Fix: replace the four call sites with the house button (the component or
class the Defects/Settings verbs use; the impeccable skill + DESIGN.md tokens).
Style the checkbox like the house toggle/check. Capture before and after,
light and dark, at both tiers.
FABLE-DECIDED: graded must, not should. An unstyled primary button reads as
an unfinished product, which fails the ship-tomorrow bar on its own.
Cross-block: hand Block 2 a gate idea. Lint for `<button class="…">` whose
classes resolve to no rule. Today the token lint cannot see a class that
has no rule at all.

**B1B-02 | should | Compare run-pairing, properties diff at compact | §5.1, confirmed in the capture.**
`compare-populated-light-mobile.png`: BASE "587363-Mai…" and CURRENT
"588752-Mai…" are clipped inside side-by-side chips. Touch has no hover, so
the full value cannot be reached at all. That breaks D6 ("secondary
reachable or honestly reduced"), and this is the panel's primary content,
not secondary.
Fix: at compact, show each changed property as one row with two full-width
lines, `BASE  <value>` / `CURRENT  <value>`, wrapping with `overflow-wrap:
anywhere`. Keep side-by-side at narrow and wide.
Open question 3 answer, FABLE-DECIDED: stacking is fine for parity. The
awesome report has no compare surface, so DESIGN.md is the only oracle,
and DESIGN.md has no rule against stacked label-prefixed values.
Not graded must: the diff tells you *which* property changed and how many
("1 CHANGED"). Only the value is clipped.

**B1B-03 | should | BottomBar (every surface at 390) | §5.2, confirmed. ROUTES TO BLOCK 0.**
"Dashboar…" shows in every mobile capture. BottomBar.vue:248 already uses
`padding: 6px 2px` and :254 uses `--tor-text-min`, so there is no slack
left to tune. At 360 (the common Android width), "Milestones" and
"Test cases" will truncate too.
FABLE-DECIDED (open question 2): keep D1's bottom bar and the full section
names; vocabulary does not fork, so no "Boards". At compact, the bar
carries **five** items: Dashboards · Test runs · Test cases · Defects ·
More. Milestones moves into the More sheet, keeping its active-state
indicator when the current route is milestones.
Rationale: this block is literally the *secondary* surfaces. Milestones is
the least-used of the six and is the one with 0 rows in the demo. The D6
law ("secondary reachable") permits this exactly.
Gate: a 360 capture with no ellipsis in any bar label. This is a Block 0
amendment because it changes D1's item count. Block 0 owns the edit to
block-0-strategy.md.

**B1B-04 | should | Milestones populated state is UNEVIDENCED | new; the evidence gap behind §5.3.**
The demo has 0 milestones, so the surface's real state has never been
captured at either tier: the table with a pinned identity column, fades,
verdict and readiness cells. B0-12 is therefore closed on code cites only.
That is the B1A-05 precedent (captures, not cites).
Fix: the seed (`just demo`) carries two milestones, one open and one
released, assigned from the existing runs. Capture `milestones-*` at both
tiers and both themes.

**B1B-05 | nice | Milestones empty-state header overhang at 390 | §5.3, confirmed in the capture.**
The 6-column header runs flush to the edge ("Open defects" is cut) over an
empty body. Fix: do not render the `<thead>` when `!visible.length`; the
empty paragraph is the state. Ride the B1B-01 lane (same file family).

**B1B-06 | nice | Compare transition chips at compact | §5.1 secondary.**
Nine filter chips wrap to three rows before any content. Six of them are
disabled zero-count chips (rows 1-3 in the capture). Fix: at compact, hide
zero-count transition chips. Changed and All always stay visible.
Unchanged stays visible when it is non-zero. The counts stay honest
because "Changed 4" is the union. Ride the B1B-02 lane.

**B1B-07 | nice | Settings space-scope empty states (open question 5).**
Two branches (SettingsView.vue:422-426 general, :515-519 sources) carry no
action. Three bodies (those two plus :461) speak roadmap jargon: "…lands
with the space-inheritance API". The deferral is honest; the copy is not
user language. Fix: give both an action (general → `{scope:'global',
section:'general'}`; sources → `{scope:'global', section:'requirements'}`).
Rewrite the bodies to state today's truth without the API name, for
example "Spaces don't have their own general settings yet. Projects
inherit from the global settings."

**B1B-08 | nice | BoardWidgetView bare error states (open question 4).**
For an embed, a bare `<p>` is acceptable in substance: there is no
navigation to offer inside an iframe. It should still be token-styled and
centered (muted text, `--tor-text-sm`), with no Retry/Back.
FABLE-DECIDED: no EmptyState chrome on the bare route. The surface's own
viewport law (§6) holds.

### The empty/error matrix (open question 6), FABLE-DECIDED

Judge from code except where a real user lands first. Order **one small
STATES round** (route-intercept fixtures, the B1A-05 pattern) for exactly
these five states:
1. **cases fresh-empty + filter-empty**: what a first-run team sees on a
   top-level tab.
2. **storage 403/401 guidance**: under real auth, every non-admin who taps
   Storage in the sidebar lands here.
3. **compare `cmp-selection-empty`**: the first thing you see on a cold
   compare deep link.
4. **board-empty teaching state** (`board-empty`): what a user sees after
   their first "New dashboard".
5. **milestones populated**: via the seed, B1B-04.

Noise, judged from code (shared ErrorState/ScopeEmptyState with one
implementation each; the cites suffice):
- the tokens/sessions 503 states (auth=none only)
- the settings section errors beyond spaces
- the unassigned-lane empty state
- the boards-manage empty state (new users see the template picker first)
- the board-widget errors (B1B-08)
- the milestones 404-not-mounted error (an operator state)

### Cross-block routing

| ID | Stays / routes | Why |
|---|---|---|
| B1B-01 | stays 1b (the fix); gate idea → Block 2 | surface defect; the lint is design-system |
| B1B-02, -05, -06, -07, -08 | stay 1b | Testorama-own surfaces in zone |
| B1B-03 | **→ Block 0** | changes D1's shell item count |
| B1B-04 | stays 1b (seed + capture) | evidence for B0-12's closure |
| P5 role gating | → Block 4 (already logged §6) | needs a real-auth deployment |

The worst three secondary surfaces at 390 against the Block 0 laws, ranked:
1. Milestones (B1B-01 + B1B-05; the unstyled verbs show at 390 as well)
2. Compare run-pairing (B1B-02 + B1B-06)
3. The bottom bar as it shows on every secondary surface (B1B-03)

Everything else in §5's clean list I accept as stated.

**VERDICT: NOT-HAPPY (round 1) — must open: B1B-01 (Milestones' primary
verbs + three sibling components render browser-default unstyled buttons).
Shoulds B1B-02, -03 (→ Block 0), -04 to land or be explicitly deferred
in round 2. Nices -05…-08 may ride the same lanes.**

---

## Round 2 (advisor — opus as the owner's standing fallback; fable limit-bound)

Read: the Judgment above, `git show --stat` for 52dd202 + b47ab40,
then the diffs for `lib/spaceNav.ts`, `SpaceView.vue`, `App.vue`
(currentSpace), `styles/base.css` (the button law),
`tests/buttonLaw.spec.ts`, `CompareSection.vue` (the compact stack).
Spot-checks: `internal/orgs/slug.go` + `internal/auth/spaces.go` (the
slug grammar and its uniqueness), a JS/Go lowercase comparison in node,
a scan of every `.vue` that uses `class="… primary|ghost …"` without
`tor-btn` and without a scoped rule, the callers of `CompareSection`,
the live `/api/v1/projects/demo/milestones`, and
`.review/screens/milestones-populated-state-populated-light-mobile.png`.

### Closure of the round-1 items

| ID | State | Evidence |
|---|---|---|
| P1 (slug) | CLOSED | `resolveSpaceScope` resolves id → slug → else returns the segment (the honest-unknown path is kept); `SpaceView.spaceScope` and `App.currentSpace` both go through it; there are three spec files. |
| B1B-01 (must) | CLOSED for the four named sites; one sibling missed (B1BR2-02) | `.tor-btn.primary/.ghost/.small` in base.css with hover/active/disabled/focus-visible on tokens; the four call sites now carry `tor-btn`; the Milestones capture at 390 shows house-styled "Re-derive" / "New milestone". The review fix (opt-in, no bare floor) is pinned by the "no bare `.primary {`" regex test. |
| B1B-02 | CLOSED | the ≤640 grid stacks with `::before content: attr(data-side-label)` and `overflow-wrap: anywhere` on the chip; every new rule sits inside `@media (max-width: 640px)`. |
| B1B-03 | OPEN, routed to Block 0 (as ruled) | the capture still shows "Dashboar…" in the bottom bar. Correctly not fixed here; it stays on Block 0's ledger. |
| B1B-04 | CLOSED | the demo seed carries "Release 1.3" (released) + "Sprint 43" (open); `milestones-populated-state-*` captures exist at both tiers and in both themes. |
| B1B-05…08 | landed in b47ab40 per tasks.md (nices; not re-judged) | |

### Round-2 questions

**Slug edge: İ.** Confirmed real, and non-blocking. JS
`"İ".toLowerCase()` gives `"i̇"` (i + U+0307), so the client slug is
`i-…`. Go's `unicode.ToLower(U+0130)` gives a plain `i`, so the server
slug is `i…`. A space named "İzmir QA" therefore heals to `izmir-qa`
on the server, the client derives `i-zmir-qa`, the segment matches
nothing and is returned as-is, and the landing shows the zero-member
empty state for a space that has members. The same class covers any
character where the two `ToLower` tables differ (rare: U+0130 is the
practical one).

**Collision semantics.** Sound. Space slugs are unique per org (the
partial unique index in 00001, and `auth/spaces.go` derives the slug
at create and at rename through the same `Slugify`), so "first slug
match wins" cannot pick the wrong space inside one org. A renamed
space's old slug 301s server-side (`slug_history`) before the SPA ever
sees it. The order (id first, slug second) is right because ids are
`spc_`-prefixed, and `Slugify` folds `_` to `-`, so an id and a slug
can never be equal strings. One honest limit: a space with **zero visible projects**
cannot resolve its slug from the projects listing. That is harmless
today, because zero members is the correct render either way.

**B1BR2-01 | nice | `web/src/lib/spaceNav.ts` (`spaceSlugOf`) | the İ / ToLower divergence above.**
Fix (pick one, cheapest first): (a) the projects listing already
joins the space, so have it carry `spaceSlug` (the server's own value)
and let `resolveSpaceScope` compare against that, then delete the
mirrored grammar. This kills the divergence class instead of patching
one rune. (b) If the listing must not grow, fold `U+0307` out after
`toLowerCase()` and pin İ in `spaceRouting.spec.ts`.
FABLE-DECIDED: (a). A mirrored grammar is a drift seam by
construction, and the server already knows the answer.

**Button law: can a new surface silently regress? Yes. Proven by an
existing instance.**

**B1BR2-02 | should | `web/src/components/milestones/UnassignedRunsLane.vue:142-150` | the "Load more (N left)" button is `class="ghost small more"`: no `tor-btn` and no scoped `.ghost`/`.small` rule (the sheet defines only `.more { align-self }`), so it renders as a browser default. It is the same fault as B1B-01, in the same Milestones family, and the round-1 sweep and the fix both missed it.**
It is invisible in the demo only because the lane fetches `limit: 50`
and the demo has 24 unassigned runs. Any real team crosses 50 within
days. Fix: add `tor-btn` (one token). Not graded must: it is a
secondary pagination verb, not the surface's first-seen primary
action, which was the basis of the B1B-01 must grade.

**B1BR2-03 | should | `web/tests/buttonLaw.spec.ts` | the law is pinned per file, not per pattern.**
The `CALL_SITES` test only re-checks the four named files. Nothing
fails when a fifth file writes `class="primary"` with no rule
anywhere, and B1BR2-02 shows that this already happened. The round-1
gate idea ("lint `<button class>` whose classes resolve to no rule")
was handed to Block 2 and did not land in f15f658. Fix (cheap
version, no CSS resolver needed): a vitest that walks `web/src/**/*.vue`.
For each template use of `\b(primary|ghost|small)\b` on a `<button>`,
it requires either `tor-btn` in the same class list or a `.primary` /
`.ghost` / `.small` selector in that file's own `<style>`. Today this
catches exactly UnassignedRunsLane.
FABLE-DECIDED: the gate lives in buttonLaw.spec.ts (1b owns the law),
not in token-lint.

**B1BR2-04 | nice | `web/tests/buttonLaw.spec.ts` ("scoped sheets … do NOT opt in") | the leak test is partly vacuous.**
It lists `src/components/case/CaseCommentsPanel.vue`, but the file
lives at `src/components/cases/CaseCommentsPanel.vue`. The
`try { … } catch { continue }` swallows the miss, so the very surface
the review fix was written for (the comments panel's link-style
`.ghost`) is not actually pinned. Fix: correct the path and make a
missing file a failure, not a `continue`.

**B1BR2-05 | nice | `web/src/styles/base.css` (the floor) vs DESIGN.md:157/:169 + Block 2's B2-15 | the floor hard-codes `height: 28px` / `24px`. DESIGN.md's control law is `--tor-control-h` 32, and B2-15 asked this spec to carry 32.**
FABLE-DECIDED: keep 28. It is the measured consensus of the ~30
existing verbs, and DESIGN.md already blesses a 28 target inside a 32
row (`--tor-filter-quick-h`). Changing it to 32 would re-lay-out
every settings row for no user gain. Make it law instead of a
literal: add a `--tor-button-h: 28px` / `--tor-button-h-sm: 24px`
token pair, give DESIGN.md one sentence ("action buttons 28, compact
24; inputs and filters 32"), and have the floor read the tokens. That
also closes B2-15's open ask honestly instead of silently.

**Compare stack: wide-layout byte-stability.** Holds. Every new CSS
rule is inside `@media (max-width: 640px)`. The only change outside
the media query is the `data-side-label` attribute on `.prop-val`. It
does not render at wide (the `::before` that reads it is
media-scoped), but it does change DOM snapshots. `compareCompact.spec.ts:129`
pins "the wide law is unchanged", and `:207` pins the full chip strip
at wide.

**B1BR2-06 | nice | `web/src/views/CompareResultsView.vue:500-516` | the three `CompareSection` mounts pass no `side-labels`, so at compact the stacked rows read `LEFT` / `RIGHT` (the component default). Only `PairDiffPane` passes `['Base', 'Current']`.**
Not wrong, because that view's wide headers also say Left/Right. But
the round-1 ruling worded the stack as "BASE / CURRENT", and the
view's own comment (:528) speaks base/current. Fix: pass
`:side-labels="['Base', 'Current']"` on the three mounts so both
compare surfaces speak one pair.

### New holes opened by the fixes
- B1BR2-04 (the vacuous leak test) and B1BR2-01 (the mirrored slug
  grammar is itself a new drift seam) are the fixes' own seams.
- No regression found at wide in compare. No stray bare floor
  selector in base.css (the regex test holds).

VERDICT: HAPPY (round 2). The round-1 must B1B-01 is closed at every
site the judgment named, and P1 is closed. Carried shoulds:
B1BR2-02 (one more unstyled Milestones verb: add `tor-btn`) and
B1BR2-03 (the per-pattern gate, so the next one fails CI). Ride them
on one small lane with B1BR2-04. B1B-03 stays open on Block 0's
ledger.
