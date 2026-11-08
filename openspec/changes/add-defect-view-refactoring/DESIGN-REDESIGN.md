# Defect view redesign: advisory design report

Read-only advisory work for the orchestrator. Register: product. Laws applied: DESIGN.md, PRODUCT.md, impeccable and Allure parity.

## Context

The owner says the defect view is "not good at all". The current state, with code locations:

**List problems**
- The registry is a 7-column table with `white-space: nowrap` (`RegistryRow.vue:44-93`, `:101-106`).
- Inside a narrow split pane it can only scroll sideways (`RegistryLane.vue:487-490`, `overflow-x: auto`).
- Titles are capped at 360px (`RegistryRow.vue:125`), so the selected row's title gets cut off.
- The secondary line uses `--color-text-muted` at 2xs/xs size (`RegistryRow.vue:139-142`).

**Detail problems**
- The detail stacks seven blocks in one pane that does not scroll itself (`DefectDetail.vue:868-875` has no overflow), which breaks "Page never scrolls" (`DESIGN.md:141`):
  - header (`:542`)
  - three strips (`:554-613`)
  - mute strip (`:617`)
  - facts `dl` (`:627-665`)
  - Pattern (`:669-712`)
  - Verification inline form (`:715-799`)
  - Test runs (`:802-854`)
  - Cases (`:856`)
- "Mark fixed" appears twice: the header's primary button (`DefectHeader.vue:86-102`) and the stepper's transition buttons (`StateStepper.vue:63`).
- "Created from" and "Last found" link to the run without the result hash (`DefectDetail.vue:634-650`), so they do not open the test.

**Test runs section**
- It groups the embedded occurrences by run and keeps only the 5 newest (`DefectDetail.vue:161-176`). The embedded list is capped at 50.
- It makes one `GET /testruns/{id}` per run (`:178-196`).
- Each row is just a run id, a red bar, "n / total" and a time (`:824-852`). That is why the rows look identical.

**The comparison surfaces the owner names**
- **Run report** (`TestRunReportView.vue:13-26`): two panels, each scrolling itself.
  - Left panel: the only header, the filter cluster, and a tree of 36px truncating rows (`TreeNodeRow.vue:430-447`).
  - Right panel: the detail with prev/next and "n / total" (`:2432-2436`).
  - The selection lives in `#rid` and is written with `replace` (`:468`).
  - With nothing selected, the right panel shows an overview (`:2552-2560`).
- **Result detail tabs** (`ComposedResultDetail.vue:162-170`): Summary, History, Matrix, Retries, Metrics, Attachments.
  - Empty tabs are disabled (`:189-216`).
  - Changing the selection resets the tab to Summary (`:397-405`).
- **Run compare**: a split with `ChangeList` on the left, grouped by transition (`ChangeList.vue:63`), and chips with counts (`TestRunCompareView.vue:747-756`).
- **Defect compare**: `DefectCompareView.vue:1-25` is a placeholder that redirects. No web code calls `/defects/{id}/compare` or `/occurrences` yet.

---

## A. The defect view redesign

### A1. Layout: the run-report anatomy

"More look like a test run" means the report's two-panel anatomy, not a new invention:

- **Left: the list panel.** It owns the only page header: title, the Defects · Queue · Mutes tabs, the open/closed switch, search, and a sort menu. It scrolls itself.
- **Right: the detail panel.** It has a sticky defect header, then a tab bar, then the tab body, which scrolls itself.
  - Top right carries prev/next and "n / total" over the filtered list, exactly like the report (`TestRunReportView.vue:2432-2436`). `[`/`]` and `j`/`k` stay.
- **Nothing selected.** The list spans the full width as a real table with all columns (Category, Age and Updated included), sortable by header. This is the "full view like test runs", and design §2.4 already planned it. Opening a defect animates opacity only (120 ms) into the split.
- **Split.** The same `SplitDivider` with the same 240/280 minimums. The page itself never scrolls, so drop the shell's page-scroll path.
- **URL.** Keep `defect-detail` as a route (it is push, so Back closes it). The tab goes in `?tab=` with `replace`.

### A2. The list: no sideways scroll, no truncated selection

In split mode the row stops being a table row and becomes a two-line list item, modelled on the `TreeNodeRow` anatomy.

- **Line 1:** a state glyph or chip, then the title. The title wraps to at most 2 lines (`line-clamp: 2`). The **selected row is not clamped**, so its full title shows. The full title also goes in `title`.
- **Line 2:** `N× · K cases · last seen 3h · override`, in `--color-text-secondary` (AA), not muted. Numbers use `tor-nums`.
- **Right edge:** the 60×14 occurrence sparkline (design §5.3). It is hidden below a 300px pane width, measured by a container query.
- **Sorting.** In split mode the columns go away, so sorting moves to a sort menu in the toolbar: Last seen, Occurrences, Cases, Age, Updated. Header sorting stays in full-width table mode.
- **Unchanged.** The checkbox, bulk bar and keyboard behaviour stay. The row height goes from about 36px to about 52px for two lines, with no dividers, and the selected row gets the report's full-width band (`--tor-row-selected`).
- **Result.** Nothing in the row can exceed the pane, so `overflow-x: auto` (`RegistryLane.vue:487-490`) is deleted.

### A3. The detail tab set

The defect header stays above the tabs and is always visible:
- the title, with inline rename
- the StateStepper, display-only (A4)
- a one-line facts sentence
- the action bar

Tab bar, following the `ComposedResultDetail` rules: empty tabs are disabled, counts sit in a `Counter` from web-components, and `?tab=` holds the choice. Unlike the report, selecting another defect **keeps** the current tab, because triagers compare defects on the same facet. That is a deliberate difference.

| Tab | Contents | Comes from |
|---|---|---|
| **Overview** (default) | The **latest failure**: message plus trace via the existing `TracebackView`/`CodeViewer` (Allure component reuse). **Created from** and **Last found** links (A6). The **Closes when** sentence (A5). The timeline strip (§2.4 OccurrenceTimeline, compact). Mutes summary ("2 cases muted until fixed"). Fingerprint chip. | facts `dl` `:627-665`, Verification badge `:715-728` |
| **Runs (n)** | Occurrences **grouped by run** (A7). | Test runs `:802-854`, retired |
| **Cases (k)** | `DefectCasesSection` unchanged: link, unlink, mute badges. Plus "Mute cases…" here as well. | `:856` |
| **Pattern** | The full-width pattern editor (A8), SignaturePopover, Merge… | `:669-712` |
| **Activity** | The triage log feed (S0 endpoint exists). | new |

**What goes away:**
- the stacked single-pane layout
- the Verification inline form on the main surface. It moves into an "Edit" popover on the Closes-when sentence.
- the run-health bars and their N+1 fetches
- the fingerprint as a facts row. It becomes a chip on the Overview.

Compare is **not a tab**. It is a full-view route, "Compare occurrences →" in the action bar, matching how run compare is a full view from the report.

### A4. State and actions: one place to act

- **The stepper becomes a read-only progress indicator.** It shows the five chips in their bands, fills the current one, and keeps the regressed glyph. It renders no buttons.
- **The action bar holds every transition:**
  - one primary teal button for the next state, using the existing `primaryIntent`/`verbFor`
  - a "Change state ▾" menu with the remaining allowed transitions (Verify, Reopen, Invalidate, Restore)
  - Mute cases…
  - Compare occurrences
  - ⋯ (Merge…, Copy link)
- **No workflow change.** Every entry still emits the same `intent` into the existing T1 (`useDeferredAction`) and T2 (`ConsequenceStrip`) handlers in `DefectDetail.vue`. Tiers, copy, the 6 s hold and the strips are unchanged; only the buttons move. The `action-<to>` test ids are kept, and the stepper tests change from "renders buttons" to "renders no buttons".
- **Why not the reverse** (keep the stepper buttons, drop the primary): one obvious next verb is the product pattern, and buttons inside a progress indicator read as status, not as actions.

### A5. Naming: "Verification" becomes "Closes when"

The section configures **when a fixed defect closes by itself**. "Verification" names the mechanism, not the outcome the user cares about. "Resolve" collides with design §1.1, where Resolve is fix plus verify, not a state.

- **Ruling:** the section label is **Closes when**, and the policy reads as a plain sentence instead of `occurrence · N=3 · unbounded` (`DefectDetail.vue:454-464`):
  - occurrence mode: "Closes after **3 green runs in a row** of its cases. Project default."
  - occurrence mode with a bound: "… within 14 days."
  - quiet window: "Closes after **7 days without this failure**."
  - manual: "Closes only when someone verifies it."
  - exempt: "Auto-close is off: a person reopened it. Verify or invalidate to end this."
- "Edit" opens a popover holding today's NSelect, N and days fields (`:739-798`), with "Use project default" in place of "Inherit".
- **The state name and the Verify verb stay `verified`**, because that is the wire state. The policy modes stay as they are on the wire.
- Fixed defects get a progress hint in the header facts line: "1 of 3 green runs" (design §5.2).

### A6. Created from and Last found link to the test

Each fact becomes a link to the **result** (the `#rid` report hash plus `from=`), built with `resultReportPath()` (`lib/reportUrls.ts:28`):

> **Created from** `test_login_fails` in `RUN-STV7QT7` · Python demo suite #25 · 3 d ago
> **Last found** `test_login_fails` in `RUN-K2P9QX4` · #31 · 2 h ago

- The case name is the primary link, to the result.
- The `RUN-` short id is a secondary link, to the run. It uses `shortRunId()` (`runIdentity.ts:17`), in mono, with the full id in `title`.
- `runNameTail()` gives the `#N` tail.
- The embedded `Occurrence` lacks the case name and run title (`defects.go:265-271`). Use the first and last rows of `GET /defects/{id}/occurrences?order=asc|desc&limit=1`, which already carries `caseName` and `runTitle` (`defect_views.go:28-40`).

### A7. The Runs tab, grouped by run

- **Source.** The paged `GET /defects/{id}/occurrences` (keyset, `runTitle`, `branch`, `caseName`, `status`, `messageFirstLine`, `bodyDiffers`), newest first, with "Load more".
- **Group row:** `RUN-XXXXXXX` · run tail or title · branch · when · **"3 of 412 failed with this defect"**. Expanded by default for the first 3 groups, collapsed for the rest.
- **Child rows** (36px, `TreeItemIcon` status): case name → result hash · status · duration · message first line (mono, truncated) · an amber "changed" tag when `bodyDiffers`.
- **Row actions:** Open in run (`o`), Open case (`c`), Compare with base (`b`), Split this off…
- **Backend need (small).** Add the run's total result count to `OccurrenceView` with one join on `testruns` counters. That removes the per-run fetches entirely.

### A8. The pattern editor

What exists today:
- a live client preview over the **12 most recent** occurrences, using JS `RegExp` plus a probe that rejects RE2-unsupported syntax (`PatternEditor.vue:52`, `:211-232`; `signature.ts:92`, `:132`, `:144`)
- a save toast with the detached and absorbed counts (`:243-256`)
- the editor stays hidden behind "Edit pattern" (`:285-330`)

**Recommended design** (cheapest honest option):

1. **Always-on editor on the Pattern tab.** There is no hidden "Edit" step: the fields are the editor. Message and trace fields are full-width monospace textareas that grow to fit.
2. **Syntax highlighting** is a small in-house tokenizer (`regexTokens.ts`, about 100 lines). It covers groups, classes, quantifiers, anchors, escapes, alternation and `(?i)` flags, rendered as a highlighted `<pre>` behind a transparent textarea.
   - Why not a library: no editor dependency exists (`web/package.json:16-29`), and CodeMirror 6 costs roughly 150 KB for two short fields.
   - Allure's `CodeViewer` has no regex grammar, and Allure parity does not apply here (this is our own surface).
   - Matching brackets highlight under the cursor. RE2-rejected constructs get a red wavy underline in place, with the reason (from the existing `re2Unsupported`).
3. **Regex helper:** a collapsible cheat-sheet beside the fields.
   - Insert chips: `\d+`, `.*?`, `[^\n]*`, `(?i)`, `\b`, "escape selection".
   - A **"Generalize selection"** action that turns a selected literal number, uuid, hex or timestamp in the sample into `\d+`, `[0-9a-f-]+` and so on.
   - The halfway-form rule in one line: "Empty side matches anything; both empty is not allowed".
   - The RE2 differences (`RE2_DIVERGENT`).
4. **Preview, two layers:**
   - **Live (debounced 250 ms, client).** Keep the current JS evaluation, but over a better corpus: the defect's **own** occurrences, up to 50, from one batched sample call instead of 12 document fetches. Each row shows match or no-match, with the matched span highlighted in its first line. It is labelled "Browser preview".
   - **Exact (on click: "Check on server").** A new **read-only** `POST /defects/{id}/pattern/preview {message, trace}`. It compiles the real RE2 matcher (`newOverrideMatcher`, `overrides.go`) and evaluates it **without writing** against:
     - (a) every own occurrence: which would detach
     - (b) open suggestions: which would be absorbed
     - (c) failed and broken results of the last 20 runs owned by **other** defects: "would also match 7 failures owned by 2 other defects. Merge?"
     - It returns counts plus up to 20 sample rids per bucket.
   - **Save always runs the server check first.** The ConsequenceStrip copy then uses server counts, not browser estimates, so there are no more "the browser cannot evaluate" caveats on save.
   - Live server preview on every keystroke is **not recommended**: each pass walks every occurrence (about 10k rows on big defects, §1.4).

### A9. When patterns are evaluated (item 6), made visible

**The facts:**
- Patterns are evaluated **at upload** (ingest matcher).
- They are also evaluated **on save**, for this defect's own occurrences only: detach, then re-match (`overrides.go:118-166`).
- Failures already owned by other defects **never move**.

**Bug found, and the likely cause of "I don't see current runs":**
- On save, absorb only sets open suggestions to `confirmed` (`overrides.go:198-205`). It **never attaches their results** as occurrences.
- `ConfirmSuggestion` does attach them (`service.go:542`, `attachTx` at `defects.go:424`).
- So broadening a pattern to cover the current runs' failures makes the suggestions disappear from the Queue, but the failures never appear on the defect.
- **Fix:** absorb must call `attachTx` plus `linkCaseTx`, the same as confirm-merge. That needs an adversarial test asserting occurrences and links after a broaden. The same path runs through `defect_merge.go:240-246`.

**UI:**
- After save, show a result strip in place, not just a toast: "Saved. 2 occurrences went to the Queue · 5 failures attached (from 5 suggestions) · Runs tab updated".
- Refresh the occurrences list, the counts and the Runs tab.
- Show a permanent one-line note under the editor: "Applies to new uploads, this defect's own occurrences, and open Queue suggestions. Failures owned by other defects stay there: use Merge."

---

## B. The compare grouping sketch as a component spec: `CaseRunGroups.vue`

**Where it lives.** `components/defects/compare/CaseRunGroups.vue`, a generic, data-driven grouped tree.

**Where it applies:**
1. **Defect compare (primary).** It is the left rail of `DefectCompareView`, replacing the day-grouped `OccurrenceRail` planned in §4.3 (spec update). A "Group by: Case | Run" toggle reuses the same component with the axes swapped.
2. **Run compare.** In two-run compare, `ChangeList` stays: one row already shows both statuses (`ChangeList.vue`), and its transition grouping is the point there. CaseRunGroups is adopted only when run compare goes beyond two runs, which is out of scope here. Run compare **does** reuse the shared filter and chip header (B1) now.

### B1. Header

- **Filter** text field: filters on case name and run title or short id, with `/` to focus it.
- **Toggle chips with counts** (`Counter` from web-components, filled badge plus a bold numeral):
  - **Only matches** (on by default when opened from a defect)
  - **Failed**
  - **Broken**
  - Passed and Skipped appear only when present, so the sketch's "run 1 pass" can be filtered out too.
- **Chip rules:**
  - Status chips combine as OR among themselves, and AND with Only matches.
  - A chip with a count of 0 is disabled (like `TestRunCompareView.vue:922`).
  - Counts are computed over the whole set, never over the page.

### B2. Groups (one per case)

```
[v] ▾ test_issue_1                                   (2)
      ✓ RUN-AB12CD3  #21  passed                     2d
      ✗ RUN-EF45GH6  #22  failed     [match]         2d
      ⚠ RUN-JK78LM9  #23  broken                     1d
      ✗ RUN-NP01QR2  #24  failed     [match] base    3h
```

- **Group row (36px):** a tri-state checkbox, a chevron (`aria-expanded`), `TreeItemIcon` showing the worst status, the case name (ellipsis, full text in `title`), and **(n) = matches** in a count pill.
- Groups with matches expand by default, up to the first 5.
- **Run row:**
  - `TreeItemIcon` status, then the `RUN-` short id in mono, the `#N` tail, the status word, and a **match tag**. The tag is text plus a defect glyph, never colour alone.
  - An amber "changed" tag when a match's body differs from the base.
  - The base mark, then the relative time.
- **Clicking a run row** selects that result as the compare target: the right pane shows `PairDiffPane` of base vs selected (the `#rid` replace). Non-matching rows (for example the passed run) compare too. That answers "what did it look like when it passed".
- **Checkbox selection** gives a bulk bar: Compare selected · Split selected off… (rids pinned into the PatternEditor, §4.3) · Mute selected cases… · Link cases. These all use the existing T1/T2 tiers.
- **Accessibility:** `role="tree"`, arrow keys expand and move, `x` toggles the checkbox, `Enter` selects. The expand animation is 200 ms height-free (opacity plus translate) and instant under reduced motion.

### B3. Backend beyond `GET /defects/{id}/compare`

- `/compare` (`routes_triage_views.go:243-286`, `compare_defect.go:116-142`) returns **only occurrences**, which are all matches.
- The sketch needs **non-matching runs of the same cases**: the pass and broken rows.
- **New endpoint:** `GET /defects/{id}/case-runs?runs=20&base=&cursor=`.
- **Group shape:**
  ```
  { caseId, caseName, matches,
    runs: [{ rid, testrunId, runTitle, at, status, match: bool,
             body: same|message|trace|other|null }] }
  ```
- **Scope:** the defect's linked and affected cases × their results in the last N runs that executed them. That is a `LEFT JOIN defect_occurrences` for `match`.
- **`body`** reuses the existing split digests, for matches only.
- **Envelope:** `delta {matches, failed, broken, passed, skipped, cases, runs}`, counted over the whole set.
- **Gating** follows the `gateCompareRun` posture: hidden runs are excluded and foreign ids return 404.
- **Paging** is by case (keyset on `caseName, caseId`).
- `/compare` stays for the diff pane's base resolution and envelope.

---

## C. Phased lane split (disjoint zones)

**Before any lane:**
- The orchestrator **updates `openspec/changes/add-defect-view-refactoring`** with the six owner items verbatim, plus these decisions: §2.4 layout, §4.3 rail, and §1.3 entry points (AGENTS rule 7).
- S4 (the old defect compare slice) is folded into D4.

| Lane | Scope | Zone (sole owner) | Depends on | Effort |
|---|---|---|---|---|
| **D0 backend** | The absorb-attach **bug fix** plus adversarial tests; `POST /defects/{id}/pattern/preview` (read-only, RE2, the three buckets); `GET /defects/{id}/case-runs`; run totals on `OccurrenceView`; OpenAPI plus `it_` tests (foreign project, hidden run, `defects:read`/`write` scope) | `internal/triage/**`, `internal/server/routes_triage*.go`, `api/openapi-v1.json` | the owner of `internal/server` hands over the zone (big uncommitted edits in `git status`) | 2 d |
| **D1 shell + list** | Report-anatomy split, panes that scroll themselves, two-line list rows, sort menu, full-width table when nothing is selected, prev/next "n / total" | `views/DefectsView.vue`, `RegistryLane.vue`, `RegistryRow.vue`, `useDefectsRoute` (`?tab=` key) | none | 1.5 d |
| **D2 detail tabs** | Tab bar; Overview (latest failure via `TracebackView`, Created from / Last found as result links with `RUN-`, the Closes-when sentence plus popover); Runs tab grouped by run (uses D0 totals, otherwise degrades to no total); Cases and Activity tabs; read-only stepper plus the action bar menu (same intents, tier handlers untouched) | `DefectDetail.vue`, `DefectHeader.vue`, `StateStepper.vue`, new `defects/tabs/**` | D1 (layout container only; files are disjoint, so it can run in parallel) | 2.5 d |
| **D3 pattern editor** | Always-on editor, `regexTokens.ts` highlighter, the helper and Generalize-selection, the debounced client preview on a 50-row corpus, "Check on server", a save gated on the server preview, the result strip, the evaluation note | `PatternEditor.vue`, `signature.ts`, new `defects/pattern/**` | D0 preview (the client layer can ship first) | 2 d |
| **D4 grouped compare** | `DefectCompareView` (replaces the placeholder), `CaseRunGroups` plus the B1 header, the base selector, `PairDiffPane` reuse, the bulk bar handoffs; the shared chip header adopted in `TestRunCompareView` | `views/DefectCompareView.vue`, `components/defects/compare/**`; `TestRunCompareView.vue` header only | D0 `case-runs` | 3 d |
| **D5 docs + spec** | `docs/how-to/defects.md` (layout, tabs, Closes when, pattern evaluation timing), `docs/zensical.toml`, spec deltas | `docs/**`, `openspec/changes/add-defect-view-refactoring/**` | lands with each lane | 0.5 d per lane |

**Shared wiring:**
- `api/types.ts` and `router/routes.ts` have one owner per wave: D2 in wave 1, D4 in wave 2.
- **Waves:** D0, D1 and D2 in parallel, then D3 and D4.

**Non-regression:** the S1/S2 tests for StateStepper, ConsequenceStrip and the T1/T2 tiers stay green. Only the stepper's "buttons render" assertion changes, to "the action bar renders the allowed transitions".

**Evidence per lane:**
- `just check`, plus `just web …` vitest runs.
- Light and dark screenshots of list, detail tabs, editor and compare at 1280 and 1600 px, sent to a vision critic.
- An Allure-parity screenshot pair only for D4's `TestRunCompareView` header touch, and for the Overview's `TracebackView` reuse.

---

## Verification (for the implementing lanes)

- **D0:** `just testf TestTriage ./internal/triage` with a new broaden-absorb test that asserts `defect_occurrences` rows and case links exist after `SavePatternOverride`. Plus `it_` tests for preview (no writes: row counts unchanged) and for `case-runs` gating.
- **D1 and D2:** in the demo at `http://127.0.0.1:8670` → Defects:
  - no horizontal scrollbar at a 240px list width
  - the selected title is shown in full
  - Back closes the detail
  - `?tab=` survives a reload
- **D3:** broaden a pattern on a demo defect and check that the result strip counts match the server preview, and that the Runs tab shows the newly attached current runs.
- **D4:** the sketch scenario (one case, 4 runs: pass, fail match, broken, fail match) renders as specced, chips filter it, and the bulk "Split selected off" opens the editor with the rids pinned.

---

## Top-5 decisions for the owner to ratify

1. **Layout:** the run-report anatomy (list | tabbed detail, full-width table when nothing is selected), with the list as two-line rows instead of table columns in split mode.
2. **Tabs:** Overview · Runs · Cases · Pattern · Activity, with Compare as its own full-view route, not a tab.
3. **Naming:** "Verification" becomes **"Closes when"**, written as a plain sentence. The `verified` state and the Verify verb stay.
4. **Actions:** the stepper becomes read-only, and all transitions live in the action bar (one primary plus "Change state ▾"). Same T1/T2 tiers.
5. **Pattern evaluation:** fix the absorb-attach bug, and adopt a live browser preview plus an on-click exact server preview, which save always runs. No live server preview, no CodeMirror; a small in-house regex highlighter.
