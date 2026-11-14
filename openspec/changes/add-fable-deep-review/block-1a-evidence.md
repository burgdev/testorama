# Block 1a evidence digest — Core journey: upload → testrun → report → triage

Orchestrator lane, read-only over web/src + internal (the upload lane's
CLI/server cites) + the sweep evidence. Fable judges THIS document;
every claim cites file:line (HEAD-of-lane accurate). Verbatim excerpts
are the load-bearing code itself. ONE file written: this digest.

---

## 0. THE SWEEP EVIDENCE INDEX (manifest → captures per surface)

`.review/screens/manifest.json` — 88 captures + 1 explicit skip, by
`scripts/screenshot-sweep.mjs` against the seeded demo (`just demo`,
port 8670). Grid: 22 routes × {light, dark} × {desktop 1440×900,
mobile 390×844}; `state` is **populated ONLY** (see §7.1). Theme rides
`localStorage.theme` (sweep.mjs:100-104). Re-runs overwrite the same
names (comparability). Pinned demo entities (sweep.mjs:40-50): RUN =
run_01M70YN72Q0T1RJ3DYVJ37NDA4 (round-1 report run), RUN_FLAKY =
run_01M7BC5EA5186YE4G85EGZR07G (seeded strike → true retry chain),
RES_FXBOB = res_01M70YN98ACSCXP2QNXD3YY7KS (12-run history), DEFECT =
d7b63e79350b0bad3c920822d97fdda4 (firefox × bob), CASE_FXBOB =
c10499baeed3df944335aae6e.

Block 1a's surfaces (route → view file → capture names, all under
`.review/screens/`):

| Surface | View | Captures (`-populated-{theme}-{vp}.png`) |
|---|---|---|
| Landing `/` | AppLanding.vue → redirects (§1.0) | `landing-*` (4) — all scrollGate pass |
| Login `/login` | LoginView.vue | `login-*` (4) — pass |
| Testruns list | TestRunsView.vue + TestRunTable.vue | `testruns-*` (4); `ag-testruns-*` (4, the 758-result avantgarde project) — desktop pass; **testruns MOBILE scrollWidth 910 = FAIL** (both themes), ag-testruns mobile passes (§7.3) |
| Filter overlay (testruns, picker open) | TorFilter.vue two-pane picker | `filter-overlay-*` (4; clicks `filter-input`→`filter-add`) — desktop pass; **MOBILE 910 = FAIL** (§7.3) |
| Report, no selection (overview pane) | TestRunReportView.vue + RunOverviewView.vue | `report-summary-*` (4) — pass (R3 landed: mobile now 390) |
| Report, selection open (summary tab) | ComposedResultDetail.vue | `report-detail-*` (4) — **desktop 1469 = FAIL** (29px overflow, both themes; §7.3) |
| Report, detail tab History | ComposedResultDetail (History tab) | `report-history-*` (clicks `detail-tab-history`) — desktop 1469 FAIL; **mobile capture ERRORED** (TimeoutError waiting `detail-tab-history`, both themes; §7.2) |
| Report, detail tab Retries | ComposedResultDetail (Retries tab) | `report-retries-*` (clicks `detail-tab-retries`, on RUN_FLAKY) — same pattern as history |
| Big real-world report | same, avantgarde project | `ag-report-*` (4) — pass |
| Defects registry | DefectsView.vue + RegistryLane.vue | `defects-*` (4) — all pass (the one two-pane surface with a real narrow rule, DefectsView.vue:1352) |
| Defect detail | DefectsView.vue + DefectView.vue | `defect-detail-*` (4) — pass |
| Compare (context: report→compare handoff) | CompareEntry/CompareModeView (1b's zone) | `compare-entry-*`, `compare-*` — pass |

Adjacent-but-1b captures that exist: `space`, `dashboards`,
`testcases`, `case-detail`, `milestones`, `storage`, `settings`,
`board-edit`. NOT swept at all: BareAttachmentView, ReportExternalView,
any empty/error/first-run state, the report's Infos/Failures/Defects/
Attachments pane tabs, the defect detail's six tabs, KeyboardHelp,
MergeDefects, the sheet postures below 1024 (§3 states are code-cited
only). Explicit skip in the manifest: nav-drawer ("no drawer exists
today — Block 0 R2 (B0-02)").

The mobile report-posture law in force (Block 0 R3, landed):
`web/src/lib/viewport.ts:5-9` — compact ≤640 / narrow 641-1023 /
wide ≥1024; below wide the report's right pane leaves the grid and the
`#res_` selection pushes the DETAIL SHEET (TestRunReportView.vue:606-
618); defects adopt the same sheet at compact (DefectsView.vue:122-130).

---

## 1. THE JOURNEY FLOW

### 1.0 Landing → a project

`/` mounts AppLanding.vue, a resolver (routes.ts:76-82 — "a redirect
record cannot fetch"): user pref `default_project` → localStorage
`testorama.lastProject` → first known project → no projects → the
projects overview "which owns the empty / first-run state"
(AppLanding.vue:41-77; stale ids fall through against the
visibility-scoped list, :46-50). Renders "Opening…" only
(AppLanding.vue:81-83). Capture: `landing-*` (the dashboards of the
resolved project — the sweep's seeded state).

Login is a bare route (routes.ts:370, `meta.bare` — own centered
panel, no shell). LoginView.vue:5-31: POST /auth/login; when the
server has an OIDC issuer, /login is the SSO FRONT DOOR (full loads
302 into the flow; the view renders only the callback landing
`?sso=ok|err`, the local-form hatch `?local=1`, and no-SSO servers).
Honest failures, never an oracle: 401 → server guidance; 429 → the
per-IP cap with Retry-After; 503 login-unavailable → "auth=none: how
to turn it on" (LoginView.vue:25-31). NOTE for cross-reference: block
4's open must B4-01 sits exactly here (the limiter evaluates every
guess before deciding 401-vs-429).

### 1.1 Upload — the CLI/API path + the lease handshake

Two clients, one implementation: `cmd/testo-client/main.go:1-16` is
the THIN CI client ("run/watch/upload … ~4-6 MB binary … the SAME
package the fat testorama binary registers"); dispatch at :66-70. The
fat lane is `internal/commands/upload.go:43` (`Upload`). Upload doc
(upload.go:1-8):

```go
// Command upload is the batch lane: zip a results directory, POST it once
// (auto-resolve by X-Testrun-Ref, auto-finish server-side — spec 02), print
// the counters, exit. Exit codes for CI: 0 ok, 1 upload/finish failure
// after retries, 2 usage/server-unreachable.
```

Flags worth judging (upload.go:44-140): `--project` REQUIRED ("upload refuses the git/cwd name guess", :47-49), `--testrun-ref` ("required for --results-dir; omitted on URL sources the server derives or assigns UP-<8hex>"), `--tus-threshold` (resumable tus above it), `--report-url` (link mode — "Testorama never generates reports itself, spec 06"), `--milestone`/`--version` as properties riding the upload, URL-source flags (--import-format, caps, --allow-private-hosts "can NEVER lift the server's SSRF guard", :107-111).

Wire path: resolveTestRun first, then the batch POST carries
`X-Testrun-Ref` + `X-Testrun-Executor` headers (upload.go:467-468 —
"zip POSTs carry no form fields, so X-Testrun-Executor … lands on the
testRun at arrival in ANY batch"). Server side, TWO entry points
(internal/server/server.go:609-616):

- `POST /api/v1/projects/{project}/uploads` → handleProjectUpload —
  "the canonical default path (spec 02): batch upload that
  auto-resolves the testRun by external_ref and auto-finishes it
  unless ?live=1" (handlers.go:19-42).
- `POST …/testruns/{testRun}/uploads` → handleTestRunUpload — "serves
  live transports (explicit testRun id)" (handlers.go:44-67). Both
  decode the same multipart and call `svc.IngestBatch` with
  `Lease: leaseHeader(r)` — `X-Testrun-Lease: 1` "says this batch
  opens-or-refreshes the resolved run's lease in its own transaction"
  (handlers.go:120-124).

The lease handshake (openspec add-upload-lease). CLI side
(internal/commands/lease.go:1-13):

```go
// Upload lease — the CLI side of the uploader handshake (openspec
// add-upload-lease). The lanes resolve their run first (resolveTestRun),
// then begin the lease; while the session runs, a side keeper refreshes
// it so arbitrarily long quiet phases (remote fetch, zip build, pauses
// between batches longer than every server timeout) keep the run
// honestly "uploading"; the lane's explicit finish closes the session
// and the lease goes with it (a finished run is not live, so nothing
// needs to be "released" — Close just stops the keeper).
//
// DEGRADATION LAW: the handshake is additive. A server without the
// endpoint (older deployment, 404), a run the finisher already lapsed
// (409), or any transient failure of the BEGIN itself answers a nil
// lease and the lane runs exactly as before (implicit finish on the
// last batch) — the handshake never fails an otherwise-successful
// upload.
```

Keeper cadence = grace/3 clamped [1s, 60s] (lease.go:41-56); `TESTORAMA_UPLOAD_LEASE_HEARTBEAT` overrides, `TESTORAMA_UPLOAD_LEASE=0` is the operator escape hatch (:59-70). Server side, ONE endpoint — "the first POST opens a live testRun's upload lease, every POST refreshes it — begin and heartbeat are the same call, so clients hold no state machine. The response carries the server's grace window (ms)" (routes_live.go:287-310); refusals: 404 unknown/foreign run, 409 not-live.

What the uploader sees next (the journey's hand-off to the list): the
SSE event `testrun.upload_started` flips the row's badge in place —
TestRunsView.vue:487-497 (`onUploadStarted`: row in view + live →
`uploading = true` + flash; else debounced refetch), and the table's
grammar renders it (TestRunTable.vue:361-370): "UPLOADING
(add-upload-lease): the live grammar's word for a warm-leased run —
the pulsing dot + 'uploading', replacing both the bare live guess and
the ended? flag". The stale-`ended?` flag survives only for "genuinely
inconsistent rows (live, no warm lease, stale ended_at)" —
`lifecycleInconsistent`, LIVE_STALE_MS = 1h (TestRunTable.vue:112-120).

### 1.2 The testruns list

Route `…/testruns`, `meta: { filterable: true, filterContext:
'testruns' }` (routes.ts:186-191) — "the topbar filter (TorFilter)
shows itself exactly there; the component never infers context from
the route name" (routes.ts:52-55). URL state, all shareable:
`?filter= &order= &group_by= &top= &saved= &show=hidden
&latest_per_group=1` (TestRunsView.vue:47-70). Edits REPLACE, never
push (TestRunsView.vue:71-80):

```ts
// replace (not push) is deliberate: filter edits are refinements of the
// same view — the back button must not replay every keystroke; the
// testruns<->detail transition stays a push, so back still works there.
```

Data: `fetchTestruns` (TestRunsView.vue:166-230) — limit 50; seq-guarded (`loadSeq`); project-ownership guard ("project A's runs never sit under project B's URL", :210-215). Grouping v2: single-key group_by renders collapsible headers (value + count + aggregate CounterBar + pass rate); a group's rows are one fetch away with the COMPOSED filter "(active);kind==value — the parens keep the active filter's top-level OR chains intact" (groupFilter :283-287); every expand refetches ("a cached set may be arbitrarily old", :364-378); never-loaded groups render NOTHING — "the header count is the truth" (visibleGroupRows :385-392).

Live: the view rides the shared SSE connection as a `project.<id>` consumer (liveConsumer :550-566): `testrun.progress` patches counters in place (patchProgress :460-481, with the LIVE-PATCH FLASH pulse), `testrun.finished` flips lifecycle then settles from ONE single-testrun fetch debounced 800ms (onFinished/settleRow :502-541), arrivals + grouping go through a 1.5s debounced refetch ("non-matching testruns simply don't appear; no client-side guessing"). The Auto pill is default ON and pauses "when the tab hides or the topbar filter builder has focus (row churn under the cursor is worse than a stale counter)" (liveActive :434; pill :674). Transport law (stores/live.ts:4-10): "fetch-based SSE reading, NOT native EventSource — API keys travel as Authorization headers … auto-reconnect with Last-Event-ID resume, and a polling fallback after repeated failures".

Toolbar = three clusters with thin dividers "[live/refresh |
saved/grouping | export]" (template :660-780): Auto pill, refresh,
Show hidden (role-gated server-side), quick saved-filter chips,
Group-by select (builtins branch/lifecycle/verdict/build_name +
label kinds + property keys), Latest per group, CSV export (carries
filter + grouping + the flag). At compact the secondary actions
collapse behind ⋯ More (toolbarMore :602-640; "Auto + refresh (the
live heartbeat, §2.5's always-visible law) and the grouping select
stay inline").

The table (TestRunTable.vue): semantic `<table>`, sortable headers
with aria-sort, roving ArrowUp/Down + Enter/Space (onRowKeydown :79-
97), columns Verdict | TestRun | Triage | Started | Duration |
Counters | Pass. The Triage column's law (:218-222): "the column never
showed lifecycle — 'finished' is the resting state and only the
EXCEPTIONS render (live badge, hidden/finish flags, new-fails/flaky/
slow stability tags). The honest name for that family is triage".
Identity renders ONCE (ref as title, human title as second line only
when distinct, tooltip the full pair). Stability tags are glyph+label
"never hue-only" (:19-22). At narrow/compact the table SCROLLS with
edge fades + pins the identity columns (verdict+testrun at narrow,
testrun alone at compact — D6) (:158-171). Row click pushes
`testrun-report` (TestRunsView.vue:902-905; the RouterLink in cells
carries `?show=hidden` for hidden rows).

Captures: `testruns-*`, `ag-testruns-*`, `filter-overlay-*`.

### 1.3 The report

Route `…/testruns/:testrunId/report`, `meta.uncapped` (routes.ts:231-247): "the two-pane Allure-grade surface. Selecting a testrun opens it DIRECTLY … URL law: …/report/#<result-hash> — the hash is the view's own selection semantic (open = push / step = replace, the measured awesome law)". The bare run URL redirects onto it (routes.ts:207-222); legacy deep mounts redirect with hash preserved (routes.ts:260-282).
Anatomy (doc, TestRunReportView.vue:5-50): LEFT = the ONLY header
(crumbs + RunSwitcher when bare; title block with StatusChip,
lifecycle, hidden tag, finish reason, MilestoneCombobox, build link),
then the run-summary TABS, then a STICKY filter cluster, then the
tree. RIGHT = full-height details with prev/next + n/total top right;
NOTHING selected → the OVERVIEW dashboard ("Allure parity: the
AWESOME report opens on its overview"). Chrome: the app shell stays on
by default; `?nav=0` renders bare; with the shell on the view's own
theme toggle is suppressed.

Data flow (fetch → state → render; plain refs + seq guards): `fetchRun` (detail envelope incl. optional `globals`; the runContext store is id-keyed for the shell's trail, :182-230) → `fetchResults` (the flat set, FLAT_PAGE = 500 with the honest "browsing the first N of M" note, :331-448) → `fetchSearchIndex` (labels for tag tokens — "the SAME data the vendored viewer's own search consumes", :473-500) → the tree fetches its own lazy levels (ResultsTreeSidebar). The NO-FLICKER LAW (:361-399): "unchanged data never rewrites reactive state — identity-stable writes mean no computed re-runs, no list rebuild" (key-order-insensitive `stableJson`). Live true-up (:1628-1692): `result.ingested` / `testrun.progress` for THIS run trigger a debounced refresh; the tree's `refresh()` is a MERGE, never a rebuild ("existing nodes patch IN PLACE behind stable row keys … the open/collapsed set lives in the treeState STORE scoped per run+grouper, so no fetch lifecycle can reset what the user has open" — ResultsTreeSidebar.vue:37-43).

The SELECTION/HASH LAW (§2 details the grammar) — TestRunReportView
.vue:514-595: `hashRid()` reads the ROUTE hash (not window.hashchange
— "router.push/replace({hash}) never fires the window hashchange
event"), `resolveRid` = local hit → one-row `id==` fetch → honest
missing state. The back law (:565-577):

```ts
/** OPEN vs STEP — the back law (owner report 2026-11-09: "On a test
 *  detail the < back button does not work"; oracle: the vendored awesome
 *  dist): opening a test (tree row, search hit, failure-group
 *  drill-down) PUSHES — browser Back from a detail deselects and
 *  returns to the overview inside the report, never out of it. Rapid
 *  stepping (prev/next + arrows) REPLACES the selection entry so a
 *  walk never piles history entries — Back after ten arrows lands on
 *  the overview, not on selection nine. Dismissal ((< back), Overview,
 *  the close X) replaces too: it is a dismissal, not a navigation.
 *  Both keep the QUERY: vue-router re-derives query from the given
 *  location alone ({hash} drops ?nav=0/?show=hidden …). */
```

Below wide the pane is gone and the selection pushes the DETAIL SHEET:
"the sheet is open exactly when a result is selected" (sheetOpen
:618); the same payload renders in both postures via
ReportDetailBody.vue ("owned ONCE so the two postures render
byte-identical bodies", ReportDetailBody.vue:1-16; testids are
load-bearing: report-overview-pane / report-select-missing).

Captures: `report-summary-*` (overview pane), `report-detail-*`
(selection, Summary tab), `report-history-*` / `report-retries-*`
(detail tabs), `ag-report-*` (758 results).

### 1.4 Triage — defects registry → detail → the defect view

Route `…/defects` + `…/defects/:defectId`, both UNCAPPED (routes.ts:
320-347, "FX-3: the registry adopts the report's frame"). Opening a
defect PUSHES ("Back closes the detail"); switching defects inside
REPLACES (useDefectsRoute.ts:5-14). The shell (DefectsView.vue:11-38):
"U1 ONE REGISTRY: the Defects/Queue/Mutes lanes and the open/closed
pill are gone — the status chip row (run-view grammar) filters ONE
merged list (defects + suggestions + mutes)". ONE deferred-action
engine ("optimistic + 6 s hold + true Undo … a second T1 action
anywhere flushes the first"), one keyboard map, kind-aware bulk
actions, one batched timeline fetch feeding every row's sparkline AND
the overview's plot (:19-33).

Data: `load()` = SIX parallel fetches (queue limit 25, open 30,
closed 60, mutes 10, + two limit-1 count fetches for whole-set
badges) — "NO per-feed swallow: any of the sources failing surfaces
as the load error (ErrorState + Retry), never as an empty list"
(DefectsView.vue:354-405). Chips are WHOLE-SET counts that never
narrow ("the counts do not change when another chip, the search,
Category or Override activates", :250-268). Rows = chips → search →
quick (Category/Override) → sort (:232-248). Search: defects narrow
server-side (?q=); queue/mutes filter client-side over their loaded
pages — "the search never hides a defect the server matched" (:218-
226). RegistryLane owns the lane UI: search (TorFilter text mode),
quick row, status chips ("Total IS the empty set … badges are
WHOLE-SET numbers … disables only at whole-set zero", RegistryLane
.vue:929-932), sort menu, bulk bar, two-line rows (status glyph +
line-2 kind token + sparkline), list|table toggle ("the default is
the split with the OVERVIEW (owner ruling) — the full-width sortable
table is the explicit alternative, never the landing", DefectsView
.vue:145-158).

The right pane is the ONE DefectView for every kind "defect |
suggestion | mute … kinds differ only in the primary verb, the
stepper's lit step, and which tabs are disabled (each with its
one-sentence reason)" (DefectView.vue:5-19). Tabs: Overview · Test
runs · Test cases · Issues · Signature · Activity — "the selected tab
PERSISTS across selection and kind changes … Activity is ALWAYS
enabled (ruling Q8: an honest empty state … never a disabled tab)"
(:20-24). Widths: pane / `?full=1` in-place / `?nav=0&full=1`
standalone share the component; at compact the DetailSheet owns it
("the sheet IS the full size", DefectView.vue:96-99).

Captures: `defects-*` (registry + overview), `defect-detail-*`.

---

## 2. THE REPORT ANATOMY (the surfaces' grammar)

### 2.1 The two tab strips + the detail tabs — THREE grammars

1. LEFT pane tabs (run summary) — `PANE_TABS`: Summary / Infos /
   Failures / Defects / Attachments, icons + Counter islands, "the
   choice is session-scoped per project" via sessionStorage
   (TestRunReportView.vue:1124-1173). WAI-ARIA full pattern: roving
   tabindex + ←/→/Home/End, "selection follows focus (automatic
   activation … for short strips)" (:1177-1210). At compact the panel
   FOLDS under the strip, collapsed by default "so the tree (the
   report's core) takes the pane's height" (:1153-1172).
2. DETAIL tabs (per test) — ComposedResultDetail `TABS`: Summary /
   History / Matrix / Retries / Metrics / Attachments
   (ComposedResultDetail.vue:208-216). The tab rides `?tab=` in the
   URL — read on every landing; writes REPLACE ("a tab switch is not
   a history entry"); Summary = the ABSENT param "clean report URLs"
   (:223-258). EMPTY-TAB HONESTY (:295-309): "a tab without content
   is dimmed, non-clickable (native disabled = keyboard-skip) and
   aria-disabled … a tab that EMPTIES while active falls back to
   Summary — a disabled tab can never stay selected" (:320-324). The
   BADGE/LIST AGREEMENT LAW (:262-293): History's badge counts the
   COLLAPSED set — "ONE entry per testrun … the prior runs + THIS
   run's own entry"; Matrix's badge counts the table's ROWS ("the
   owner's 2-combination case reads 2, the table renders 2"); counts
   read UNKNOWN while a selection's doc swaps "a transient zero must
   not heal it away mid-swap".
3. DEFECT detail tabs — Overview/Test runs/Test cases/Issues/
   Signature/Activity on `?tab=` replace-writes; v1 tab names migrate
   on read (useDefectsRoute.ts:57-76).

### 2.2 The filter cluster + the parity surfaces

The STICKY cluster above the tree ("awesome pins its search+filters
above its tree; ours does exactly that", TestRunReportView.vue:2619-
2621): TorFilter IS the search bar — context `run-results`,
placeholder "Search tests: words, env:staging tags, message:timeout"
(:2629-2639). The typed grammar (searchGrammar :752-782): free words →
`name~=`, `key:value` → `label.<kind>==`, `message:` terms (quoted
phrases span whitespace) → `message~=` server-side full-text — "the
wire filter carries it because the flat page caps at 500 rows while a
real run carries 802 results — only the server sees the full set".
Quick filters: Retry / Flaky toggles + the TRANSITION menu
(:2771+; TRANSITIONS :700) + the multi-STATUS row.

- **Status counts** — a SET, not a sliding thumb: "Failed AND Broken
  compose. The state is a Set … Total IS the empty set (the last
  untoggle falls back to it)" (TestRunReportView.vue:653-673); the
  wire constraint: "ONE status per result, so the members OR — in= —
  never the ';' AND join (two statuses ANDed match zero rows)"
  (:675-683). Render: "label + FILLED count badge per status (awesome
  parity)" (:4209-4213).
- **The tag menu** — the tags button beside the bar
  (`report-tags-btn` :2662): "click to add: or type key:value in the
  bar", each tag with its count; the MESSAGE LANE below it ("the run's
  top failure messages with counts … click adds a quoted message:
  chip. Full-text, word-prefix, server-side", :2697-2718); honest
  empties: "no tags in this run" / "no tags or failure messages in
  this run".
- **Transitions** — vs the previous run, via a transition map keyed by
  caseId; selecting a transition forces FLAT mode ("the tree API
  cannot express them", :1051-1060).

Flat mode: "one row per CASE: the LAST attempt (start-time rule) with
the full-ID subtitle + the retry icon/count badge (awesome's
tree-leaf-retries anatomy)" (doc :38-41); picked Flat in the dropdown
stays mounted so "switching back is one click" (:1051-1060).

### 2.3 The tree

ResultsTreeSidebar.vue:7-76 — server-side grouping ("the LANDED
server-side results-tree API (internal/query/tree.go — one lazy level
per ?node=, per-node counts + verdict mix; grouping stays server-side,
decision D7)"); hierarchy dropdown = the settings-derived list
("GET /results/groupings — the project's grouping_options setting,
default Suites only … no hard-coded tab array lives here"); FLAT is
"pinned FIRST and always offered … it is the report's flat list MODE,
not a grouping tab"; levels cap at 200 children with a "showing N of
M" indicator + load-more ("never silent truncation"); expansion is
lazy; "user-opened expansion SURVIVES filter changes AND live refresh
waves"; initial-expansion law: `first-failure` when the run has
failures else `level-1` (TestRunReportView.vue:2952-2956). Parity law:
"Awesome's tree builder SKIPS absent/unknown parent levels — never a
synthesized 'Unknown' node … the SERVER enforces the same law"
(ResultsTreeSidebar.vue:44-50). Row component: TreeNodeRow; status
icons via TreeItemIcon + SvgIcon islands (reuse law, doc :51-53).

### 2.4 The split + the RunSwitcher

SplitDivider shared component; the view owns the WIDTH MODEL: "a
LOWER min on BOTH panes (240 left / 280 detail) and a LEFT max of
560px … ←/→ move ±32px; the width persists per-user in localStorage"
(TestRunReportView.vue:243-260); double-click resets AND "FORGETS the
stored pick — persisting the numeric default pinned one viewport's
number forever" (:296-307). RunSwitcher = "quick switching between
runs of the same ref (the history-adjacent navigation) with status +
labels + a quick filter, keyboard-complete" (doc :42-45); same-run
history pushes ride the hash law ("history dots, same-run history
rows … this watcher is the one source of truth", :592-595).

---

## 3. FIRST-RUN / EMPTY / ERROR STATES (code-cited — the sweep has NO captures for these, §7.1)

The shared state family: EmptyState ("centered muted copy over the
mono logo mark at ~8% opacity — illustration-free, branded", with a
verb slot), ErrorState (message + guidance + Retry, role=alert),
RefreshStaleNote ("a failed live/background/poll refresh KEEPS the
loaded data … never a data-emptying error state … rides ABOVE the
stale but still-shown data"), ResourceState ("the ONE missing-
resource / failed-load state … 404 → '<Kind> not found' + Back link,
NO Retry: retrying a 404 is pointless; other errors keep Retry AND
the Back link" — it replaces the page and carries the h1).

| Step | first-use / empty | failure |
|---|---|---|
| Landing | no projects → the projects overview "owns the first-run state" (AppLanding.vue:71-77) | prefs/localStorage unreadable fall through silently (:52-62) |
| Login | 503 login-unavailable = "auth=none … the message says how to turn it on" (LoginView.vue:28-31) | 401 + server guidance; 429 + Retry-After; ?sso=err&reason=… "an honest message per reason" |
| Upload | 404/409 on lease BEGIN → leaseless lane, honest note (lease.go:97-120) | retries w/ backoff, exit 1; usage exit 2 (upload.go:5-8) |
| Testruns | EmptyState: filter? "No testruns match this filter" + Clear-the-filter verb : "No testruns yet" + "Upload results for this project and testruns appear here." (TestRunsView.vue:805-825) | nothing loaded → ErrorState w/ guidance; something loaded → RefreshStaleNote keeps it (:785-800); groups: "could not load this group's runs" + Retry only when nothing cached (:908-920) |
| Report | boot error → ResourceState kind="Test run" + "Back to test runs" (TestRunReportView.vue:2012-2021); link mode → the link card "Testorama does not proxy or embed third-party reports" (:2023-2047) | refresh failure → ONE stale strip ("this report" vs "the results") above the loaded report, "never a tree-emptying error" (:451-466, :2283-2286); "No counters yet." (:2437-2440); "No properties recorded on this testrun." (:2468-2472); Failures/Defects/Attachments empties DISTINGUISH hasFailures ("No failures in this run: nothing to group/triage" vs "No … served/linked") (:2537-2630); flat empty "No results match: clear a filter or the search." (:2969-2975); deep link to a dead #rid → report-select-missing (ReportDetailBody) |
| Defects | registry empty names the composition honestly: "Nothing here yet: defects appear when a suggestion is confirmed, mutes when cases are muted." (RegistryLane.vue:662-670); a filtered-empty composition renders the honest empty, not Total | load error = ErrorState + Retry, "an outage never reads as an empty registry (ux-overhaul #6 — the four feeds used to .catch to empty envelopes, so a dead server showed 'Nothing here yet')" (DefectsView.vue:131-135, :354-405) |

---

## 4. THE TRIAGE FLOW (registry → detail → verb)

Row open follows the kind: defect → `openDefect` (push), queue/mute →
`openSideRow('s'|'m')` (DefectsView.vue:420-427). The PRIMARY VERB on
the row: "a T0 queue row (one occurrence, no merge) fires straight
from the row; a tiered one opens its detail WITH the strip armed (the
consequence is stated before the verb fires); a mute demutes
immediately (optimistic)" (:429-448). Confirm-suggestion creates the
defect and lands the merge-tier jump: "Defect '<title>' created. N
failures attached." + attachedResultId marks the Test runs tab row
(:683-723, :1088-1092).

**The pattern editor** (PatternEditor.vue:1-16): "the ALWAYS-ON
pattern editor on the Pattern tab — there is no hidden Edit step, the
fields are the editor. Full-width mono fields (RegexField: in-house
syntax highlighting, bracket matching, RE2 wavy underlines) … two
preview layers — a LIVE browser preview (debounced, client JS over the
defect's own occurrences) and the EXACT server check (POST
pattern/preview: wouldDetach / wouldAbsorb / wouldAlsoMatch); and a
save that runs the server check FIRST, states its consequences from
the server's counts, then shows the result strip in place — the strip
is stamped for the exact draft it checked, and ANY edit after it
disarms the strip (the copy never describes a different draft)". In
the detail it lives behind the Signature tab's DISCLOSURE, "closed by
default (Q4, the owner's scroll complaint outranks ratified A8
'always-on')"; auto-opens on `e`, a Broaden-pattern prefill, a compare
split handoff, or the merge picker (SignatureTab.vue:29-36, :328-350).

**Merge** — two surfaces: (a) merge-two (MergeDefects.vue:1-12): "the
S0 atomic endpoint (POST /defects/{id}/merge) does not exist yet, so
the ordered client composition runs … (1) the TARGET's pattern
broadens to claim the source's shape, (2) the SOURCE's pattern voids
(occurrences re-match, fingerprint unclaims, no resurrection), (3)
optional retire. The strip carries the §1.3 #16 copy with the counts
computed; the non-atomic warning stays while S0 is pending, and a
step-2 failure toasts the exact state left behind (finding 8)". The
strip is honest about the wildcard case: "No single pattern can cover
both shapes … '<src>' only stops matching, and its occurrences
re-enter triage" (MergeDefects.vue:81-90). (b) registry bulk merge
(≥10 rows escalates T1→T2 confirm): attach + case-link composition,
"occurrences carried, the pattern keeps them attached"
(DefectsView.vue:574-635).

**Split** — the compare rail pins occurrences for split
(`split-pin-strip`, SignatureTab.vue:830); the handoff is consumed by
the defect's Signature tab: "a compare split handoff OPENS the
disclosure (the pins are addressed to the editor behind it)"
(SignatureTab.vue:307-322); pins lead the editor's preview corpus "so
the triager sees exactly what would detach — a pinned occurrence can
sit outside the recent window" (PatternEditor.vue:33-40); a pin's row
removal shrinks the feed live (:354-357).

**The defect compare** (S4) redirects into the unified shell:
`…/defects/:id/compare` → compare-mode?defect= (routes.ts:348-363).

---

## 5. CONSISTENCY — the shared patterns vs the divergences

SHARED (one implementation each):
- **Filter**: TorFilter everywhere — "THE one filter component, every
  surface. The context prop selects which field groups apply — the
  component NEVER infers context from the route" (TorFilter.vue:1-7).
  Mounts: the topbar on filterable routes (testruns), the report's
  search bar (context run-results + rawGrammar), the defects lane
  (text mode). The picker overlay capture: `filter-overlay-*`.
- **State family** (§3) + the blocker-#2 stale-keeps-data law on all
  three data surfaces (testruns :785-800, report :451-466 + :2283,
  defects :131-135).
- **URL posture**: refinements replace, openings push — testruns
  (patchQuery :71-80), report (back law :565-577), defects
  (useDefectsRoute.ts:5-14). Selection-in-URL everywhere (hash /
  :defectId / ?tab=).
- **Split divider + width model**: report (240-560, localStorage) and
  defects ("the report's law", DefectsView.vue:946-1033) share
  SplitDivider; same default clamp(340, 30%, 460).
- **Tabs**: same anatomy (icon + Counter island badge, ARIA roving,
  scroll fades at overflow — composables/useScrollFades shared).
- **Tables**: scroll-with-fades + sticky identity columns at narrow
  (Block 0 D3), stability tags glyph+label.
- **Live grammar**: one SSE store, topic-scoped consumers, Auto/pause
  law; "uploading" badge word shared by list + report header.

DIVERGENCES (deliberate, cited in code):
- The testruns filter lives in the TOPBAR; the report's lives IN-BAR
  ("the filter itself lives in the topbar (direction doc §3): the one
  TorFilter surface" — TestRunsView.vue:776-779 vs the report's
  cluster); defects' search is text-mode in-lane.
- Tab persistence differs: report PANE tab = sessionStorage per
  project (view state); detail tabs + defect tabs = `?tab=` URL query.
- The report is uncapped + owns its header (left-pane-only header
  law); testruns is a normal shell page with its own h1 toolbar.
- Empty-state copy laws differ by intent: testruns' empty sells the
  next step ("Upload results…"); defects' names the mechanism
  ("defects appear when a suggestion is confirmed").

---

## 6. PRIOR CHANGES' CLOSURE (archived, this zone — one line each)

- 2026-10-31-add-triage-defects — the defects registry + signature
  engine (the triage plane Block 1a inherits).
- 2026-11-01-add-ui-complete — the live testruns table on the shared
  SSE stream (patch-in-place grammar).
- 2026-11-02-add-ui-nav / add-ui-refactor — the URL anatomy + nav
  shell the journey rides.
- 2026-11-02-add-thin-client — testo-client run/watch/upload (§1.1).
- 2026-11-05-add-report-redesign — the two-panel report + the #hash
  URL law (§1.3, §2).
- 2026-11-05-add-report-refinements — chrome/?nav=0, Flat selectable,
  multi-status set (§2.2).
- 2026-11-06-add-report-v3 — pane tabs, live ordering, flat-by-case
  view, RunSwitcher, ?tab= on detail tabs (M7).
- add-report-ux-refinements — overview-as-right-pane default; run
  order = start+seq (the demo #20 sort bug).
- 2026-11-10-fix-report-back-navigation — the push/replace back law
  (owner report 2026-11-09).
- 2026-11-05/10-add-ux-overhaul — blocker #2 (stale-keeps-data),
  lifecycle exceptions-first, one pass-rate definition.
- 2026-11-11-fix-one-shell — ResourceState (C2), crumbs from the
  loaded detail (M4), pane-tab scroll fades (M5).
- 2026-11-11-fix-honest-verdicts — the Triage column's honest name.
- 2026-11-13-fix-filter-unification + fix-filter-round-2 — TorFilter
  everywhere; the ?saved= combine law (TestRunsView.vue:100-128).
- 2026-11-06-add-query-builder-v2 — grouping v2 collapsible groups +
  latest-per-group (§1.2).
- 2026-11-09-add-analytics-foundations — stability tags, Failures tab,
  MilestoneCombobox, LastRunsStrip over the detail.
- 2026-11-11-add-upload-lease — the lease handshake + uploading badge
  (§1.1); 2026-11-14-fix-upload-dedup — per-run sha256 dedup (block 3
  §3.3).
- 2026-11-12-add-message-search — the message: lane + the failures
  census feeding the tag menu (§2.2).
- 2026-11-10-add-defect-view-refactoring — U1 one registry + U2 the
  one DefectView (§1.4, §4).
- add-defect-pattern-ui — PatternEditor A8/A9 (§4).
- 2026-11-10-add-defect-issues — the Issues tab + IssueComposer.
- 2026-11-12-fix-compare-unified — the unified compare shell; the
  defect compare redirect + Back flag-carry (§4).
- 2026-11-11-fix-live-tree-merge — tree refresh = merge, treeState
  store (§2.3).
- 2026-11-05-add-grouping-settings — settings-derived hierarchy tabs.
- 2026-11-11-add-sso-onboarding (+ add-mcp-oidc) — the login door's
  SSO front-door law (§1.0).
- 2026-11-12-add-spaces-first-class — the space-scoped URL grammar
  every route here lives under.
- 2026-11-12-fix-ui-polish / 2026-11-06-add-review-hygiene — polish +
  the space landing (1b surfaces, adjacent).

---

## 7. OPEN QUESTIONS — probe hardest (zai pre-review)

1. **THE EVIDENCE GAP: no empty/error captures exist.** The manifest's
   states = {populated} only (89 entries; sweep.mjs has no empty/error
   fixtures) — yet Block 1a's card explicitly includes "first-run /
   empty / error states". §3 is code-cited only; fable cannot
   screenshot-verify a single one of them (the "No testruns yet"
   verb-copy, the report's ResourceState, the defects outage-vs-empty
   split). Decide: judge §3 from the excerpts, or order an empty+error
   sweep round before verdict.
2. **Mobile report detail-tab captures time out.** All four
   `report-history`/`report-retries` MOBILE entries carry
   `TimeoutError … waiting for [data-testid="detail-tab-history"]:
   not([disabled])` (10 s, both themes) while `report-detail` mobile
   — same #res_ hash, no click — lands fine. The tabs live inside
   DetailSheet → ReportDetailBody → ComposedResultDetail
   (TestRunReportView.vue:3145-3212), so they should mount with the
   sheet. First-mobile-paint payload (the doc fetch + sheet mount) or
   a genuinely unreachable strip at 390? Probe:
   `report-detail-populated-light-mobile.png` (the selection IS open
   there) against the errored captures' URLs.
3. **Desktop report overflows its gate width.** `report-detail`/
   `report-history`/`report-retries` DESKTOP all measure scrollWidth
   1469 at viewport 1440 (both themes; scrollGate fail) — 29 px of
   horizontal overflow on the flagship surface, and only when a
   result is selected (report-summary passes). The split math
   (240 min + track + 280 detail min) fits 1440 easily; suspect the
   detail body's min-content (the error block / metadata grid /
   steps table) refusing to shrink. What element owns the 1469?
4. **The report's Defects tab rows link to the registry, not the
   defect.** `:to="{ name: 'defects', params: projectParams(project) }"`
   with the defect's title as label (TestRunReportView.vue:2568-2576)
   — the row knows `d.id` but drops it; a triager with 12 linked
   defects lands on the registry and must re-find the one they saw.
   The defect-detail route exists (routes.ts:342). Deliberate
   registry-first posture or an oversight? Product call.
5. **Two journey-copy nits worth an owner ear.** (a) The testruns
   subtitle renders "N test runs matching" with no object when a
   filter is on (TestRunsView.vue:644-651 — the `<template v-if=
   "filter">matching</template>` trails mid-sentence; the filter
   itself lives in the topbar, so the sentence never says matching
   WHAT). (b) historyCount = distinct prior runs + 1 assumes the
   current attempt is always absent server-side ("is_latest per run,
   the current run excluded server-side", ComposedResultDetail.vue:
   262-266) — if any server shape ever includes the viewed run in
   `history`, the badge double-counts it; a one-line probe test
   settles it.

---

*Sources: web/src/{views/{AppLanding,LoginView,TestRunsView,
TestRunReportView,DefectsView,BareAttachmentView}.vue, components/
{TestRunTable,EmptyState,ErrorState,RefreshStaleNote,ResourceState,
DetailSheet}.vue, components/report/{ResultsTreeSidebar,
ComposedResultDetail,ReportDetailBody,RunOverviewView}.vue,
components/defects/{RegistryLane,DefectView,PatternEditor,
MergeDefects,tabs/SignatureTab}.vue, components/filter/TorFilter.vue,
composables/useDefectsRoute.ts, stores/live.ts, router/routes.ts,
lib/viewport.ts}, cmd/testo-client/main.go, internal/commands/
{upload.go,lease.go}, internal/server/{server.go,handlers.go,
routes_live.go}, .review/screens/manifest.json, scripts/
screenshot-sweep.mjs, openspec/changes/archive/ (§6).*
