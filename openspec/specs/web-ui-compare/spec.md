# web-ui-compare Specification

## Purpose

The compare surface: side-by-side result comparison and the unified cross-run compare shell with its history, matrix and defect modes.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `compare` — 10 requirements — the unified compare shell and its modes
- `result-compare` — 2 requirements — side-by-side result comparison and its entry points
## Requirements
### Requirement: The compare page
GET /api/v1/projects/{p}/testruns/{run}/compare?base= SHALL return
paired rows {caseId, stableKey, base?, current?, transition, changed}
(transitions: newly-failing/fixed/still-failing/content-changed/
unchanged/added/removed), pairing 1:1 on the FINAL attempt by caseId
(null case_id → stableKey fallback; same-key siblings dedupe to the
final attempt), cursor-paged, default base = the previous finished run
under the history policy — resolved branch-first in SQL and paged
until the candidates are exhausted (a wall of ≥64 newer foreign-branch
priors must not hide an older same-branch prior). Envelope semantics:
page.total counts PAIRS under the current view (retries/matrix
siblings are one pair, never raw rows); delta counts every class over
the WHOLE pairing, never just the page; base.policy appears ONLY when
the base was default-resolved — its absence means the base was
explicit; links.next pins the resolved base as ?base= so a run landing
mid-walk cannot drift the pairing or strand the cursor. Cross-project
base 404s; hidden runs/results excluded unless ?show=hidden by a
maintainer; base==current refuses. A base purged by retention answers
404 with code run-purged (the pinned state name: purged — never a
generic miss that reads as never-existed; add-storage-analytics-
retention A4).

The page's UI laws (add-compare-structure): ONE filter row — the
delta strip IS the filter ("Changed" = the union of the four
transitions, pressed by default when it counts at least one pair; when
it counts none, "All" is the default, so the page never opens on an
empty list beside an open pair; each class a chip; "All" the reset;
the default is set once per pairing, when its first answer lands, and
no chip is pressed before; a later refresh of the same pairing never
moves the press, and a chip the reader pressed survives a change of
base);
the change list carries NO tabs of its own (Added/Removed used to be
both a strip button and a tab). The strip chips carry whole-pairing
counts from the delta (never the loaded page) and no summary hint.
The app-shell breadcrumb HIDES on this route (route meta hideCrumbs
or the route name — one richer breadcrumb, the page's own).

#### Scenario: the shell breadcrumb hides

- **WHEN** the compare route renders
- **THEN** the app-shell topbar breadcrumb is hidden (route meta
  hideCrumbs or the route-name fallback) and the page's own richer
  breadcrumb stands alone; no other route loses its crumb

#### Scenario: the single filter row

- **WHEN** the compare page opens
- **THEN** the delta strip is the one filter: "Changed" (the four
  transitions' union) is pressed by default when it counts a pair, each transition class is
  a chip carrying its whole-pairing count, and "All" resets to every
  pair; the change list renders grouped rows only (no tab strip), and
  a class chip pressed again returns to the pairing's default

#### Scenario: nothing changed between the runs

- **WHEN** a pairing counts 0 changed, 1 added and 3 removed pairs and
  the page opens without a #caseId
- **THEN** "All" is pressed, the list shows the 4 pairs and the open
  pair's row is among them; a default fixed to "Changed" reds the cell

#### Scenario: the deep-link landing

- **WHEN** a #caseId deep link names a pair outside the active filter
- **THEN** the strip switches to All when the pair sits outside the
  Changed union (to Changed when it sits inside), the pair's group
  expands, and the row lands selected with the pager bound

#### Scenario: the #stableKey alias

- **WHEN** the #hash carries a case's stable key instead of its
  caseId (a hand-written or copied link)
- **THEN** the page resolves the pair through the stableKey alias and
  NORMALIZES the URL to the canonical pairKey (caseId) through the
  router's own replace channel

#### Scenario: the stale-link miss

- **WHEN** a deep link names a case that is not in this pairing (all
  pages walked or no more pages)
- **THEN** the miss states it honestly (a cap-hit with pages
  remaining offers "load more pages") AND offers a "Show all pairs"
  action that switches the strip to All and lands the pairing's first
  pair — never a dead end

#### Scenario: the dual modes

- **WHEN** /projects/:p/testruns/:run/compare?base=X opens
- **THEN** Diff mode (default) shows the change list + the selected
  pair's content diff; ?mode=dual shows the SAME change list beside
  the two DETAIL columns (no embedded test lists, no chain toggle —
  the shared compact pair header carries the pager in both modes,
  Base/Current tabs below 1280px); the old /projects/:p/compare?left&right redirects in — CROSS-RUN links (?leftRun=A&rightRun=B, A≠B) land as current=leftRun (the viewed run — the link generator's left), base=rightRun, #caseId (one id=={rid} document lookup on the LEFT side; a failed lookup falls back to the direct view), while SAME-RUN pairs (?run= — the matrix tab's parameter siblings, the results-list two-row pick) keep the direct-compare view: base==current is refused server-side, so the run-pairing page cannot host them. The direct view STAYS (retirement would orphan same-run compares) but composes the SHARED surfaces (CompareSection, the one AttachmentsSection) — never a third chrome.

#### Scenario: the purged base

- **WHEN** ?base= names a run whose row retention purged (a run-purge tombstone exists)
- **THEN** the API answers 404 code run-purged with guidance (pick another base or pin runs long-term), and a never-existed id keeps the generic miss

### Requirement: Attachment comparison by kind
Attachment comparison SHALL reuse the per-kind comparison renderers with the <!-- synthesized in sync-openspec-specs: normative lead + scenario — no archived delta wording carries SHALL or a scenario -->
mode persisting per kind.

Images: Allure's ImageDiff reused (side-by-side default via wrapper,
unified/side-by-side, chars/words/lines); other kinds side-by-side via
the per-kind renderers; the mode persists per kind.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Per-kind comparison with persistent mode
- **WHEN** a compare renders attachments of one kind and the user switches the comparison mode
- **THEN** the kind's renderer pair applies the mode and the choice persists for that kind on the next compare

### Requirement: The compare section anatomy (C2 — the item-1 restyle)
The compare section grammar below SHALL hold on every compare surface. <!-- synthesized in sync-openspec-specs: normative lead — the archived body carries no SHALL/MUST on its first line -->
Every diffed section (Properties/Steps/Error) on EVERY compare surface
(the compare page's pair pane AND the direct-compare view) shares ONE
section grammar: a real disclosure header (chevron + title + count
chip + the changed-only filter), differing sections open per default,
identical sections collapse to the one-line state (check +
"identical") that EXPANDS to render both sides (body-first — never a
dead static line), sections empty on both sides render not at all
(non-empty-only), and the sides' display names ride the caller
(Base/Current on the page, Left/Right on the direct view) into the
column headers and one-sided flags. Attachment comparison is the ONE
shared AttachmentsSection on BOTH surfaces (a collapsed disclosure
over C1's AttachmentCompare — pairing by name#seq, per-kind surfaces)
— the direct view's own static header (and its green identical check)
is gone (one surface, never a fork).

STEP PAIRING (add-compare-structure 3): children pair by exact name
(duplicates in document order, name#occurrence) and then a
volatile-name fallback over the leftovers — same parent,
order-preserving, names that differ only in volatile hex (4+ chars)
or number runs (the demo's `sess-10c6` → `sess-1edf`). A volatile
pair renders ONE "renamed" row carrying an inline name diff (both
full names, the moved token highlighted), never a removed+added
pair; children under a renamed parent still pair by name (a parent's
name is not part of its children's keys). Genuinely different names
never fuzzy-pair; names with nothing stable left (an all-hex word)
stay two one-sided rows.

STEP PARAMETERS (add-compare-structure 4 — the decided truth gap):
the server's content digest counts step parameters, so the section
diff does too — a paired step whose parameters differ (compared
order-sensitively over the full arrays, matching the digest) carries
a "params differ" marker on its row and counts as changed; the
marker expands to a per-parameter panel (name, both sides' values).
Same-vs-different matches the server's verdict: a "content changed"
pair can no longer render with every section identical.

CHANGED HUE (add-compare-structure 5): every "changed" mark on the
compare surfaces (section/stage/attachment chips, one-sided and
status-changed tints, +/− gutter glyphs, renamed tokens) reads the
--tor-diff-* golden-amber token set (DESIGN.md) — never a status
hue. The identical-attachments group label reads its count honestly:
"1 identical attachment", "N identical attachments".

#### Scenario: the identical section expands

- **WHEN** a pair's Properties (or Steps/Error) content is present and
  identical on both sides
- **THEN** the section renders collapsed to one line reading
  "identical" with a working disclosure that expands to show both
  sides' values

#### Scenario: the volatile rename renders one row

- **WHEN** the two sides hold one step each under the same parent and
  the names differ only in a volatile hex/number run
- **THEN** ONE renamed row renders with both full names and the moved
  token highlighted; its children still pair by name beneath it; a
  hex-only letter run with no digit (a plain word like "added" or
  "faded") NEVER masks — volatile runs require at least one digit

#### Scenario: the diff token separates changed from broken

- **WHEN** any compare surface marks a row, chip, gutter glyph or
  rail token as CHANGED (content differs between the sides)
- **THEN** it uses the --tor-diff-* amber token (light #8a5a06 / dark
  #facc15, WCAG AA on both themes), never the broken status hue —
  a changed result is not a broken result

#### Scenario: the params-only change is visible

- **WHEN** a paired step's parameters differ while its name and status
  do not
- **THEN** the row carries the "params differ" marker (expands to the
  per-parameter values), the steps section counts it as changed, and
  a pair the API calls content-changed shows at least one loud mark;
  the client compares parsed-parameter order-sensitively (consistent
  with the server's raw-json digest for same-producer payloads —
  raw-key-order or whitespace drift can flag server-changed while
  the client shows equal, and the server digest also carries step
  timings/statuses that the client diff does not render)

#### Scenario: one attachment-compare surface

- **WHEN** either compare surface renders attachments
- **THEN** the shared AttachmentsSection renders the paired rows
  (identical / content-differs / one-sided flags) collapsed by
  default — the same disclosure on the page and the direct view,
  never a second divergent list

### Requirement: Legacy compare URLs

`/projects/:p/compare?left&right&leftRun&rightRun` (cross-run, A≠B) SHALL
routes into HISTORY mode (anchor+base = left, target = right, no
probe fetch — the case resolves from the anchor's document);
same-run pairs (?run=, or leftRun==rightRun) route into MATRIX mode.
One-sided, empty and ?case= links keep the direct CompareResultsView
as the honest fallback. `/defects/:id/compare` redirects into defect
mode (query + hash preserved, defect id → ?defect=); the standalone
DefectCompareView is retired — its behavior lives in the shell's
defect mode.

#### Scenario: the legacy front door

- **WHEN** a legacy cross-run link opens
- **THEN** the shell's history mode renders with the anchor's own
  attempt list, base = the anchor, target = the linked historical
  attempt

### Requirement: The unified compare shell

ONE shell SHALL render the three compare modes (history, matrix, defect)
at `/projects/:p/compare/:mode` (the mode is a PATH segment: it
changes the entity). Row 1 is a `TorPaneHeader` level 1 (openspec
add-ui-page-anatomy, D10): the back slot ("‹ Run report", a
`RouterLink` whose text is "‹ " followed by the label `Run report`: the
ruling's left-pointing chevron, never "← back to origin"), the h1 "Compare" (never "Compare ·
<mode>"), the Mode switch as tabs in the header, the spacer, and in
the actions slot the pinned-base trigger · Swap · Diff | Side by side
(`?mode=dual`, kept). Row 2: the mode's filter row (the
`CompareFilterBar`, kept as it is: it filters pairs by transition, not
a `TorFilter` grammar). The body is the resizable split: left the
mode's rail, right PairHeader over
PairDiffPane (Diff) or DualReport (Side by side).

THE GRAMMAR: Base is PINNED (row 1 trigger; `?base=` PUSHes; Back
restores the old base); Target is the RAIL selection (`#rid`,
replace-written). Every rail row offers "Set as base". Swap trades
the two in every mode. The shell's keyboard: j/k and ↑/↓ step the
rail, b sets the base on the focused row, d/s switch the
presentation, `/` focuses the filter. The split bounds law applies
(240/560 rail, 280 right).

#### Scenario: the one grammar

- **WHEN** a mode renders
- **THEN** the base trigger names the pinned base, rail rows are
  targets on click (#rid replace), "Set as base" pushes a new ?base=
  (Back restores the old), and Swap trades base and target

#### Scenario: the back link

- **WHEN** the shell renders
- **THEN** the deterministic back lands on the run report (the
  anchor result re-selected via #rid, the originating ?tab= kept);
  defect mode backs to the defect's Test cases tab

#### Scenario: the header reads Compare in every mode

- **WHEN** history, matrix and defect mode render side by side
- **THEN** each header's h1 reads "Compare" at the level-1 rule, the
  mode is the selected tab (its count badge after the label), the back
  link leads the header, and the base trigger, Swap and the
  presentation switch sit in the actions slot on one row at 1440

### Requirement: History mode is case-scoped
The history rail SHALL is THE TEST'S OWN attempts (one row per run: run
identity, date, status, the HistoryKeyPicker's label chips) — never
the whole-run case list. Base defaults to the attempt the user came
from. The run-scope pairing stays reachable as the toolbar link
"Compare whole runs" (the existing testrun-compare page, outside the
mode switch). Filters: status chips (multi), "Differs from base"
(status or message vs the base), branch/env run-property facets, the
history token grammar over the loaded attempts.

HISTORY ROW GEOMETRY AND COMPACT WRAP (openspec
fix-product-follow-ups-batch-3, item 7, closing UI review P2-2 and P2-3
on `CompareModeView`): `.cmv-setbase` ("Set as base") SHALL stay on one
line (`white-space: nowrap`) inside a `.cmv-hist-lead` wide enough to
fit it without wrapping (`78px`), keeping desktop history rows uniform
in height; `.cmv-hist-dims` SHALL render only when dimension chips are
present so empty rows lose no trailing gap; `.cmv-hist-main` SHALL clip
its own overflow; and at the compact tier (`@media (max-width: 640px)`)
`.cmv-hist-row` SHALL wrap `.cmv-hist-meta` (and `.cmv-hist-dims` when
present) onto a second line aligned flush under `.cmv-hist-main`
(`padding-left: calc(78px + 16px + 24px)`, matching `.cmv-hist-lead`,
the two 8px gaps, and the 24px `.cmv-hist-status`), so the base row's
`"this attempt"` mark never overlaps the duration and the run link stays
readable with non-zero width.

#### Scenario: the rail and the link

- **WHEN** history mode opens from a result
- **THEN** the rail lists that test's attempts across runs, the base
  mark rides the anchor attempt, and "Compare whole runs" links to
  /testruns/{run}/compare

#### Scenario: History rows stay single-line on Set as base and never overlap at 390

- **WHEN** history mode renders at 1440 and at 390 in both themes
- **THEN** `"Set as base"` renders on 1 line at both widths (before this
  change it wrapped to 2 lines, `38px` tall, bloating non-base rows to
  `47px` against the base row's `34px`), and at 390 on the base row the
  `"this attempt"` mark has `0 px` overlap with `.cmv-hist-meta`
  (before this change: `14 px` overlap), `.cmv-hist-run` has non-zero
  readable width (before this change: `0 px` clipped), `.cmv-hist-meta`
  aligns flush under `.cmv-hist-main`, and the page does not overflow
  `390 px`; dropping `white-space: nowrap` or narrowing `.cmv-hist-lead`
  back to `70px` restores the 2-line wrap and reds the pin, and dropping
  the `@media (max-width: 640px)` wrap restores the `14 px` overlap and
  zero-width run clip and reds the 390 journey cell

### Requirement: Matrix mode is a parameter table
The matrix rail SHALL is a compact TABLE: columns = ONLY the parameters
that VARY across the variants (constants collapse into one muted
"Shared:" caption); cells differing from the base read the
--tor-diff-* tokens (the table previews the parameter diff), and ON THE
TARGET ROW (the accent fill) a differing cell's VALUE reads
`--color-text-primary` over the mark's own wash and radius
(fix-contrast-sites-3: the mark's ink read 4.40:1 in the light theme
over the rail and 4.42:1 over the base menu, its wash stacked on the
accent fill; the primary tier reads 12.40:1 and 12.46:1 light, 8.24:1
and 7.51:1 dark); the
current variant is INCLUDED and carries the base mark (glyph + text);
column headers sort. Labels ride the HistoryKeyPicker columns. The
base-picker popover is the same table.

DATA: the listing is fetched ONCE with the opt-in parameters field
(`GET /testruns/{run}/results?fields=parameters` — the backend field
this change adds; `parameters: [{name, value}]` per item, absent for
others, byte-identical envelopes without the opt-in). Group-by (when
≥2 params vary): any varying param, the grouped column moves to the
group header (status capsules, worst-first) with a "Compare with
base" quick action; `?group=` persists (replace). Filters: status
chips, one facet dropdown per VARYING param, "Differs from base",
text over values.

The report's Matrix tab renders the SAME table component (the
current variant included and marked base, the CompareButton leading)
so the tab is matrix mode's preview.

#### Scenario: the table

- **WHEN** a matrix test with 3 variants (2 varying params, 1 shared)
  opens in matrix mode
- **THEN** the rail shows 2 param columns + the Shared caption, the
  current variant's row carries the base mark, and a differing cell
  reads the diff tokens

#### Scenario: A differing value on the target row

- **WHEN** the matrix rail renders with a target, or the base menu opens
  on the matrix mode, at 1440 or at 390, in either theme
- **THEN** a differing cell on the target row keeps its wash and radius
  and its value reads `--color-text-primary` (at least 4.5:1 on the
  wash over the accent fill: about 12.40:1 light over the rail, 12.46:1
  over the base menu, 8.24:1 and 7.51:1 dark, where the mark's ink read
  4.40:1 and 4.42:1 in the light theme), the differing cells of every
  other row keep the mark's ink, and axe's color-contrast fires on no
  word of the target row; with the step-up dropped the journey's target
  cell reds in the light theme (axe naming the differing value at about
  4.37:1 over the rail) and the contrast gate's two sites fail

#### Scenario: the wire field

- **WHEN** the results list is requested without ?fields=parameters
- **THEN** the envelope is byte-identical to before; WITH the opt-in
  each item carries its parameter pairs (nil for none — never an
  empty array)

### Requirement: Defect mode in the shell
The defect rail SHALL is the existing CaseRunGroups (case × run), the
endpoint's base resolution stays authoritative (the Oldest default
entry clears ?base=), and the bulk tiers (Compare selected · Split
selected off… · Mute selected cases… · Link cases) ride the rail's
checkbox selection exactly as before. PairHeader's line 2 carries
BOTH test names (base muted, target primary) + the defect
fingerprint. The diff body reads Error FIRST (message → trace →
steps); Side by side renders through DualReport.
The walk SHALL be keyed by the base of the address: "Set as base" in
defect mode SHALL ask a new walk for the new base; the rows read under
the former base SHALL go, a page of the former walk still out SHALL never
land, and until the new walk answers the rail SHALL show its loading
state and the base trigger SHALL name no base it has not read (never
"oldest" over an explicit `?base=`).
A base read by an earlier walk and not on the new walk's loaded pages
SHALL still compare: its document is asked under its own test run, and its
status, test name and test run are the ones read. In defect mode Swap SHALL
be disabled while the target is no occurrence of the defect, and SHALL say
why.
The bounded auto-walk's page budget SHALL be each walk's own: a new
base's walk asks its pages fresh, unspent by the walks before it.

#### Scenario: defect entry

- **WHEN** a defect compare opens (or the legacy
  /defects/:id/compare URL redirects in)
- **THEN** CaseRunGroups renders the occurrences, the resolved base
  is marked, a landing without a hash auto-picks the oldest MATCH as
  the target (never an empty pane), and the bulk bar appears on
  checkbox selection

#### Scenario: Set as base while a page is out

- **WHEN** the defect rail shows its first page, the next page is still
  being read, and the reader picks "Set as base" on another row
- **THEN** the rail shows its loading state with no row of the former
  base, the late page lands nowhere, and the new walk's rows and resolved
  base stand when it answers; the walk left unkeyed by the base reds the
  cell

#### Scenario: a base picked from a later page

- **WHEN** the reader loads the walk's next page, sets a row of it as base,
  and the new walk answers without that row
- **THEN** the pair stands, the base document is asked under the row's test
  run and the trigger names that test run; the rows of earlier walks
  forgotten reds the cell

#### Scenario: Swap over a run that is no occurrence

- **WHEN** the target is a run that does not match the defect
- **THEN** Swap is disabled and says "Only an occurrence of the defect can be
  the base"; the `match` clause dropped reds the cell

#### Scenario: the auto-walk budget is each walk's own

- **WHEN** every page of the walk answers a next link and the matches
  stay more than the loaded rows, so the first walk spends its whole
  page budget, and the reader sets a new base
- **THEN** the new walk asks as many pages by itself as the first; the
  reset of `autoWalks` in `resetWalk` dropped reds the cell

### Requirement: The mode switch
A segmented control History SHALL · Matrix · Defect (count badges; matrix
carries the variant count, history the attempt count). Unavailable
modes stay VISIBLE, disabled, with their reason as the tooltip ("No
parameter variants", "Not linked to a defect"). Switching KEEPS the
anchor result and picks a sensible default target (the previous
attempt / the first differing variant / the oldest match); no
auto-switching — the entry point decides the initial mode. The Defect
segment carries the anchor result's defect (?defect=; several defects
→ a small menu).

#### Scenario: switching keeps the anchor

- **WHEN** the user switches matrix → history
- **THEN** run/result stay in the URL, the base returns to the anchor
  default, and the rail is the test's attempts

### Requirement: The pair line is the mode's what-differs
PairHeader's line 2 SHALL is mode-specific: history renders
`RUN-AAA · #24 · date → RUN-BBB · #25 · date` plus every CHANGED run
property as a diff chip; matrix renders only the CHANGED params as
chips (`browser chrome → firefox`) with "+N identical" as a muted
disclosure, and the diff body LEADS with the Parameters delta
(3-column key/base/target, changed rows marked with the amber data
mark) plus a "Same run · RUN-XXXX" caption (run/env/timing are
identical by construction); defect renders both names + the
fingerprint. Sections identical on both sides collapse (the C2 law).

#### Scenario: the matrix pair line

- **WHEN** the target differs from the base in one of three params
- **THEN** line 2 carries exactly one diff chip plus "+2 identical",
  and the diff body's Parameters lead marks the changed row

### Requirement: Side-by-side result comparison

The UI MUST provide a compare view for any two results, rendering both
documents side by side with per-section diffs: status/duration header,
properties and parameters (changed values flagged), all three stage
groups aligned by step name with added/removed/status-changed steps
marked, error and trace side by side with identical-text detection,
attachments present on only one side flagged, and a metrics delta when
both sides carry the same series.

#### Scenario: Flaky investigation

- **WHEN** a user compares the latest failed result with the last
  passed result of the same case
- **THEN** differing steps, parameters, and errors are visually marked;
  identical sections are detected as identical

#### Scenario: Matrix comparison

- **WHEN** two param-sibling results of one run are compared
- **THEN** the differing parameters are highlighted and step-status
  differences are marked inline

### Requirement: Compare entry points

Compare MUST be reachable by: a "Compare with" picker on the detail
pane (history runs and param siblings offered; default pair latest vs
last-passed), and a deep-linkable compare route taking two result ids.
A two-row selection in a results list SHOULD offer a Compare action.

#### Scenario: Deep link

- **WHEN** /projects/{p}/compare?left=A&right=B is opened
- **THEN** the compare view renders for those two results directly

### Requirement: A quiet word on the compare modes' filled rows reads the secondary text tier

A quiet word of the compare modes SHALL read `--color-text-secondary`
on a row whose fill arrives at rest through a state class bound in
`:class`, and on the same rows under the pointer (`:hover`: a hover
part of each step-up rule, the master's ruling beside the law, whose
grammar reads at-rest fills alone), and `--color-text-muted` on a
plain row:
the muted-on-fill law (design-system's L21) applied where its landed
scanner cannot see. The plain rule SHALL keep the muted token, the
step-up SHALL name the token and never a literal, and the words SHALL
be these:

- the history rail's target row (`CompareModeView.vue`,
  `.cmv-hist-row.target`): the base mark (`.cmv-basemark`), the "this
  attempt" mark (`.cmv-hist-current`), the meta line's duration
  (`.cmv-hist-meta`; its date already reads secondary) and the
  run-property chips (`.cmv-dimchip`; a label chip already reads
  secondary);
- the base menu's chosen row (`.cmv-baseopt.on`): the row's meta
  (`.cmv-baseopt-meta`), whether a plain span (the default row, a
  run's row) or the `TorMetaLine` host of the history rows (the
  step-up's specificity wins over both the view's plain rule and the
  primitive's own secondary one);
- the parameter table's target row (`ParamVariantTable.vue`,
  `.pvt-row.target`): the variant labels (`.pvt-label`), in the matrix
  rail and in the base menu alike; and the row's "Set as base" verb
  (`.pvt-setbase`: a muted word under the row's at-rest fill whenever
  it shows, under the pointer and the row's keyboard focus), through
  TWO rules (fix-contrast-sites-3, the master's ruling: the
  muted-on-fill law's at-rest case, which the scanner misses through
  the verb's own `background: none`) — `.pvt-row.target .pvt-setbase`
  reading `--color-text-secondary` (6.98:1 light and 6.96:1 dark over
  the rail, 7.02:1 and 6.29:1 over the base menu, where the muted tier
  read 5.20:1 and 5.60:1, 5.22:1 and 5.07:1), then
  `.pvt-row.target .pvt-setbase:hover` reading `--color-text-primary`
  (the verb's own hover kept: 11.17:1 light and 6.36:1 dark over the
  rail; one rule alone would dim it to 5.51:1 and 4.10:1 there);
- the parameter table's base row (`ParamVariantTable.vue`,
  `.pvt-row.base`): the same variant labels, in the matrix rail, in
  the base menu and in the report's Matrix tab alike. THE BASE ROW'S
  TINT (the ruling this change carries, closing the sites change's
  deferral): the row's fill is the selected tint `--tor-row-selected`,
  a non-activation emphasis band OUTSIDE the muted-on-fill law's fill
  family (the design-system's token list keeps the accent, control,
  nav and status fills; the tint stays a token of its own, retired for
  activations, its values as ruled — teal-600 at 20 percent light, the
  neutral raised-over-text dark mix); the base row qualifies by this
  requirement's own letter (the fill arrives at rest through the
  `base` key bound in `:class`), and the sites list was cut short by
  the carried mis-measure. Measured with the contrast gate's math on
  each site's own composite, each word's secondary tier SHALL measure
  at least 4.5:1 in BOTH themes (the accent fill reads 5.07:1 and up
  under the muted tier and 6.29:1 and up under the secondary one; the
  selected tint reads 4.46:1 light over the rail's raised surface,
  4.48:1 light over the base menu's overlay and 4.28:1 light over the
  report pane's primary surface under the muted tier — UNDER AA in the
  light theme, the carried measure corrected — and 4.54:1 dark by the
  gate's sRGB blend (4.85:1 as the browser paints the oklab mix);
  under the secondary tier it reads 5.99:1, 6.02:1 and 5.75:1 light
  and 5.64:1 dark by the blend (6.04:1 painted): there the step is the
  law's licence, as the grouping picker's picked row was).

The base mark never renders on a target row (the target is never the
base: the compare page's own grammar), and its step-up's at-rest part
is the scanner's shape with no pixel to move (its hover part moves one:
the base row's mark reads secondary under the pointer); the other five
words change colour on their filled row. Measured with the contrast
gate's math on each site's own composite, each word's secondary tier
SHALL measure at least 4.5:1
in BOTH themes (the accent fill reads 5.07:1 and up under the muted
tier and 6.29:1 and up under the secondary one on the tip: there the
step is the law's licence, as the grouping picker's picked row was).
The base row under the
pointer keeps the tint (the at-rest part stands after the hover part
at equal specificity — the emphasis survives the cursor) and its
labels step through the shared hover part, with no fill change.

THE HISTORY RAIL's "SET AS BASE" VERB AND ROW HOVER JOIN THIS LAW
(fix-compare-shell-contrast):

- the history rail's target row (`CompareModeView.vue`,
  `.cmv-hist-row.target`, over `CompareShell.vue`'s `.csh-rail`
  `--color-bg-raised` ground): the "Set as base" verb (`.cmv-setbase`:
  a muted word with `background: none`, hidden at rest and revealed on
  row hover or row focus-within, under the row's at-rest accent fill)
  SHALL step through TWO rules declared after `.cmv-setbase:hover`,
  matching `ParamVariantTable.vue`'s `.pvt-setbase` —
  `.cmv-hist-row.target .cmv-setbase` reading `--color-text-secondary`
  (6.98:1 light and 6.96:1 dark on `#e3efef` / `#1c3830`, where muted
  read 5.20:1 and 5.60:1), then `.cmv-hist-row.target .cmv-setbase:hover`
  reading `--color-text-primary` (11.17:1 light and 6.36:1 dark on
  `#cad6d6` / `#425a53`: one rule alone outranks `.cmv-setbase:hover`
  and drops the hovered verb box to 5.51:1 light and 4.10:1 dark, under
  AA in the dark theme). Plain `.cmv-setbase` SHALL keep
  `--color-text-muted` and `background: none`.
- the history rail's row hover (`CompareModeView.vue`,
  `.cmv-hist-row:hover`, declared BEFORE `.cmv-hist-row.target` so the
  target row keeps `--color-accent-bg-subtle` under the pointer): the
  rule SHALL paint `var(--color-row-bg-hover)` (the package's row-hover
  wash, `#1658790f` light and `#9ebff012` dark -> `#eef3f5` / `#242f32`
  over `.csh-rail`, matching `ParamVariantTable.vue`'s `.pvt-row:hover`,
  outside L21's fill family), never `--color-control-bg-hover` (which
  painted `#e0e2e2` / `#414a49`, putting `.cmv-setbase` at 4.72:1 light
  and 4.05:1 dark and `.cmv-hist-run` at 4.76:1 light and 4.31:1 dark —
  both under AA in dark — and stacking a doubled control-hover wash
  `#606868` under `.cmv-setbase:hover` at 4.85:1 dark). On
  `--color-row-bg-hover`, plain `.cmv-setbase` keeps muted at 5.48:1
  light and 6.08:1 dark painted (5.49 / 6.07 by the gate's blend),
  `.cmv-hist-run` reads 5.53:1 light and 6.47:1 dark (5.54 / 6.46),
  `.cmv-setbase:hover` reads `--color-text-primary` at 11.77:1 light
  and 6.80:1 dark (11.79 / 6.79 on `#d4dadb` / `#495255`), and the
  existing stepped quiet words keep their grouped hover-and-target rule
  at 7.37:1 light and 7.55:1 dark (7.38 / 7.54). `CompareShell.vue`'s
  `.csh-rail` keeps `--color-bg-raised` unchanged.

#### Scenario: The history rail's target row

- **WHEN** the compare page opens in history mode with a base pinned,
  so the attempt the reader came from is the target
- **THEN** on that row "this attempt", the duration and the run-property
  chips read `--color-text-secondary` in the theme's value
  (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light) and measure at
  least 4.5:1 on the accent fill over the rail's raised surface (6.96:1
  dark and 6.98:1 light by the gate's unrounded math); the other rows'
  same words keep the muted token; the date and the label chips read
  the secondary tier they read before this change

#### Scenario: The base menu's chosen row, the host included

- **WHEN** the base menu opens in history mode (the chosen row's meta a
  `TorMetaLine`) and in defect mode (plain spans)
- **THEN** the chosen row's meta reads `--color-text-secondary` in the
  theme's value and measures at least 6.29:1 on the accent fill over
  the panel's overlay; the other rows' meta keeps the muted token,
  the history rows' host included

#### Scenario: The parameter table's target row

- **WHEN** the matrix rail renders with a target, and the base menu
  opens on the matrix mode
- **THEN** the target row's labels read `--color-text-secondary` in the
  theme's value in both placements and measure at least 4.5:1 on the
  accent fill over the rail's raised surface and over the panel's
  overlay; the other rows' labels keep the muted token

#### Scenario: The target row's "Set as base" verb

- **WHEN** the matrix rail renders with a target, or the base menu
  opens on the matrix mode, and the pointer rests on the target row
  (or the row takes the keyboard's focus), at 1440 or at 390, in
  either theme
- **THEN** the verb reads `--color-text-secondary` on the accent fill
  (about 6.98:1 light and 6.96:1 dark over the rail, 7.02:1 and
  6.29:1 over the base menu); with the pointer on the verb's own box
  it reads `--color-text-primary` on its own hover wash over the
  accent fill (about 11.17:1 light and 6.36:1 dark over the rail);
  the PLAIN row's hover keeps the muted tier (the package's row wash
  is outside the law's family: 5.48:1 light and 6.08:1 dark); with
  the first rule dropped the contrast gate's two sites fail on their
  pinned numbers and the source law; with the hover rule dropped its
  third site reads under AA in the dark theme (about 4.10:1)

#### Scenario: The parameter table's base row

- **WHEN** the matrix rail renders with the base pinned (with a target
  chosen and without one), the base menu opens on the matrix mode, or
  the report's Matrix tab renders the current variant, at 1440 and at
  390, in both themes
- **THEN** the base row's labels read `--color-text-secondary` in the
  theme's value in every placement and measure at least 4.5:1 on the
  selected tint over each surface it paints on (5.99:1 light over the
  rail, 6.02:1 light over the base menu's overlay, 5.75:1 light and
  6.04:1 dark over the report pane's primary); the tinted row's other
  words keep their tokens and measure at least 4.5:1 — the chip's ink
  over its own accent wash on the tint, the rest on the row's
  composite (the base chip 5.37:1 light over the rail, 5.41:1 over the
  base menu and 5.20:1 over the report pane, 4.95:1 dark: the thinnest
  word on the row; the durations 5.99:1 light and 6.04:1 dark; the
  parameter values 12.14:1 light and 9.37:1 dark at 1440, 5.75:1
  light and 6.04:1 dark in the 390 sheet, where they read the
  secondary tier); the labels keep the secondary tier under the
  pointer while the
  tint survives it; the tinted row's words' inks are never color-alone
  (the chip's word carries the base meaning)

#### Scenario: The gate measures the stepped words and reads the source law

- **WHEN** the contrast gate's walk runs with the base-row sites among
  its list (the rule that reaches each word on its filled row, its ink
  on the selected tint composited over the row's surface, per theme;
  the gate's fill kinds gain the selected tint: teal-600 at 20 percent
  light over the site's surface token, the dark neutral mix — raised
  at 85 percent over text-primary — composited opaque in the gate's
  sRGB blend, 58, 66, 66, where the browser's oklab paint is 53, 62,
  62, both above AA; any literal that does not composite kept
  fail-closed: the
  pair skips, counted, and the walk reds)
- **THEN** each site measures at least 4.5:1 in both themes and none is
  skipped; the source law finds each of the thirteen step-up selector
  parts (the seven at-rest and their six hover parts: the base row's
  at-rest part rides the target row's hover part) naming
  `--color-text-secondary` and never a literal, and each plain
  rule still naming the muted token; with a step-up part dropped its
  source-law pin fails while its number reads the muted tier — 5.07:1
  and up on the accent fills, where the source law alone is the gate,
  and 4.46:1 light and 4.54:1 dark on the selected tint, where the
  number reds too; and the journey battery's compare cell scans the matrix rail (a
  base pinned, a target chosen) and the open base menu with axe in both
  themes, color-contrast green on the tinted row's real words (the base
  chip, the durations, the parameter values), reds when a live drift
  drops one under AA

#### Scenario: The history rail's target row "Set as base" verb

- **WHEN** the compare page opens in history mode with a base pinned and a target selected, at 1440 or at 390, in either theme, and the pointer rests on the target row (or the row takes keyboard focus)
- **THEN** `.cmv-setbase` is hidden at rest (no at-rest pixel moves); on target-row hover and keyboard focus it is visible, reads `--color-text-secondary`, and measures at least 4.5:1 on the accent fill over `.csh-rail` (about 6.98:1 light and 6.96:1 dark); with the pointer on `.cmv-setbase`'s own box it reads `--color-text-primary` and measures at least 4.5:1 (about 11.17:1 light and 6.36:1 dark); axe `color-contrast` fires on no node of the target row and withholds no verdict
- **AND** with `.cmv-hist-row.target .cmv-setbase` dropped the contrast gate's source law and pinned numbers red and L21's narrowed own-background scan reds naming `CompareModeView.vue` and `.cmv-setbase`; with `.cmv-hist-row.target .cmv-setbase:hover` dropped the verb box reads under AA in dark (about 4.10:1; axe about 4.08:1) and both the contrast gate and the journey red

#### Scenario: The history rail's plain and base rows under the pointer

- **WHEN** the compare page opens in history mode at 1440 or at 390, in either theme, and the pointer rests on a plain history row, on a plain row's `.cmv-setbase` box, or on the base row
- **THEN** `.cmv-hist-row:hover` paints `var(--color-row-bg-hover)` over `.csh-rail`'s `--color-bg-raised` (`#eef3f5` light, `#242f32` dark), declared before `.cmv-hist-row.target` so a hovered target row keeps `--color-accent-bg-subtle`; on a plain row hovered `.cmv-setbase` keeps `--color-text-muted` at least 4.5:1 (about 5.48:1 light and 6.08:1 dark painted; 5.49 / 6.07 gate), `.cmv-hist-run` measures at least 4.5:1 (about 5.53:1 light and 6.47:1 dark), `.cmv-setbase:hover` reads `--color-text-primary` at least 4.5:1 (about 11.77:1 light and 6.80:1 dark on `#d4dadb` / `#495255`), and axe `color-contrast` passes every visible word of the plain and base hovered rows with zero violations and zero incomplete nodes
- **AND** with `.cmv-hist-row:hover` reverted to `var(--color-control-bg-hover)` the contrast gate's source law and dark AA pins red (`.cmv-setbase` 4.05:1 and `.cmv-hist-run` 4.31:1) and the journey's dark axe scan fires on both words on a plain row (at 1440 and 390) and on `.cmv-hist-run` on the base row at 1440 (at 390 `.cmv-hist-run` clips to zero width beside `.cmv-hist-current`); with `.cmv-hist-row:hover` moved after `.cmv-hist-row.target` the rule-order pin reds

### Requirement: A one-sided pair names the run its values come from
For a pair that has a result in one run only, the compare pane SHALL say which
run lacks the case and which run every value below comes from: "Not in the base
run. Everything below is from the current run." and "Not in the current run.
Everything below is from the base run."

#### Scenario: Added and removed
- **WHEN** a pair that exists only in the current run is open, then one that
  exists only in the base run
- **THEN** the first reads that everything is from the current run and its
  values stand under Current, the second that everything is from the base run
  and its values stand under Base; swapping the two sentences reds the cell

### Requirement: The base menu of a defect compare lists every base it has read

In defect mode the base menu SHALL list every matching run the view has read for the open defect:
the rows of the walk's loaded pages and the rows that earlier walks of the same defect read, each
once, newest first, each under its own test name. The current base SHALL be marked wherever it is
one of them. Until the walk of the new base has answered, the menu SHALL list no row from an earlier
walk, and the trigger keeps the rule of "Defect mode in the shell". What was read for one defect or
project SHALL NOT be listed under another.

#### Scenario: A base picked from a later page

- **WHEN** the reader loads the walk's second page, sets a row of it as base, and the new walk
  answers with its first page alone
- **THEN** the menu lists that run under its test name, marked, in its place by date, beside the
  loaded rows and with no run twice; the menu of loaded rows alone reds the cell

#### Scenario: The new walk is still out

- **WHEN** the reader sets a new base and the new walk has not answered
- **THEN** the menu lists no run of the former walk

#### Scenario: Another defect

- **WHEN** the compare moves to another defect without leaving the page
- **THEN** the menu lists no run read for the former defect; the memory kept across defects reds
  the test

### Requirement: A defect compare reads each side under its own run

In defect mode the pair SHALL be read under each side's own testrun. Where the
default base's row is on no page the view has read, the view SHALL learn its run
from the defect's oldest occurrence. Where a named base's row lands with a later
page, the pair SHALL be read then. The view SHALL NOT ask for a document under
no run.

#### Scenario: The default base is on a later page

- **WHEN** a defect compare opens, the oldest occurrence's test sorts past the
  walk's first page, and no later page has been read
- **THEN** the pair stands; without the read of the oldest occurrence the pane
  says "a side could not be loaded" and the cell reds

#### Scenario: A named base on a later page, opened from its address

- **WHEN** an address that names a base from the walk's second page is opened
- **THEN** the pair stands once that page has landed, and no document was asked
  under no run

### Requirement: The base menu opens on the screen, at its mark

In the three compare modes the base menu SHALL stand whole between the screen's left and right edges at
every width from 320 up, and opening it SHALL NOT widen the page. On opening, the entry of the current
base SHALL be in view: where it is not, the menu's list SHALL scroll to it; the page SHALL NOT scroll, and
a menu whose mark is in view SHALL NOT move. Rows that arrive while the menu is open SHALL NOT scroll it.
In History and Defect mode the run's own entry SHALL be the mark, and it alone SHALL carry `aria-current`:
"Oldest occurrence", the default's entry, SHALL NOT, and SHALL keep its paint while the default stands. In Matrix mode the mark SHALL be the base's row of the
parameter table, which reads "base". Where the base is on no entry the menu SHALL open at its top.

#### Scenario: A phone

- **WHEN** the base menu of a defect compare opens at 390 and at 320, with a mouse and with touch on
- **THEN** its card stands inside the screen and the page is no wider than the screen; the menu hung from
  the trigger alone (38 to 412 at 390) reds the cell

#### Scenario: The oldest of 52

- **WHEN** the menu opens at 390, 820 and 1440 on a defect with 52 matching runs, for the default base and
  for a base picked from a later page
- **THEN** the base's entry stands inside the menu's list and the page has not scrolled; the list opened
  at its top reds the cell

#### Scenario: The mark is spoken

- **WHEN** the menu opens in each of the three modes
- **THEN** in History and Defect one entry carries `aria-current`, the current base's own, and in Matrix the
  base's row reads "base"; the mark given to "Oldest occurrence" reds the test

### Requirement: The compare head keeps its verbs inside the pane

From 1024 up the compare head's mode tabs, base trigger, Swap and Diff | Side by side SHALL stand on one
line inside the pane, in the three modes, under both pointers and with the rail expanded or collapsed.
Where the line is too narrow the base trigger's date SHALL give way, cut with an ellipsis; the word "Base" and the base's id SHALL NOT be cut, and the whole date SHALL stay in the pair's header.

#### Scenario: A tablet with the rail open

- **WHEN** History mode renders at 1024 with touch on and the rail expanded
- **THEN** "Side by side" ends inside the pane (it ended 7 px past it), the verbs are on one line, and the
  trigger reads the whole id; the date kept whole reds the cell, and so does a cut id

