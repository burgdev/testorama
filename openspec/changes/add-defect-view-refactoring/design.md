# Design: defect view refactoring

Status: design (claude-opus-5-5, plan mode, 2026-11-07). The pi glm lanes build from this in the slices of §6.

**Law this design obeys:**
- impeccable: product register, no modal as a first thought, skeletons not spinners, every state designed.
- DESIGN.md:
  - Restrained color. Status hues are for status only.
  - The `--tor-*` tokens and the 120/200/320 ms ease-out-quart motion.
  - The page never scrolls; each pane scrolls itself.
  - The split-separator law.
  - No em dashes in UI copy.
- PRODUCT.md: "Triage that sticks".
- The add-defect-pattern-ui spec: "popovers and inline confirm strips only".

**Allure parity:** the defect view is OUR surface, not an Allure parity surface. Only §3's touch on the report view (a header chip in our chrome) comes near a parity zone, and it stays outside the Allure-rendered panes.

## 0. What the study found (the ground truth this design changes)

| Fact | Where |
|---|---|
| The lanes are tabs **Defects · Queue · Mutes**, not queue/defects/cases. "Cases" is a section inside the defect detail. | `web/src/views/DefectsView.vue:49-79` |
| The only URL state is `?tab=`. The selected defect, lifecycle, search, sort and selected suggestion are all lost on Back. **This breaks the navigation loop at the root.** | `DefectsView.vue:52,100,488` |
| Run links from the detail point at the run (`testrun-report`) **without the `#resultId` hash**, so you land on the run overview, not the failing test. Only the queue's affected-results list carries the hash. | `DefectsView.vue:962,973,1151` vs `:1429` |
| The case detail shows no defects, and the report's result detail shows no defect. There is no way back to the defect. | `CaseDetailView.vue`, `ComposedResultDetail.vue` |
| Occurrences come embedded in `GET /defects/{id}`, **capped at 50 and unpaged**, as `{resultId, caseId, testrunId, status, createdAt}` with no run name or time. Run health costs one `GET /testruns/{id}` per run. | `internal/triage/defects.go:233,300-321`; `DefectsView.vue:347-383` |
| The state machine is `new→known|invalid`, `known→fixed|invalid`, `fixed→verified|known|invalid`, `verified→known|invalid`, `invalid→new`. `→verified` and `→invalid` are allowed from any state. | `internal/triage/service.go:196-217` |
| Transition side effects: `fixed`, `verified` and `invalid` lift defect-driven mutes. A human `fixed/verified→known` pins `verifyExempt`. A system recurrence reopens without pinning. | `defects.go:554-680` |
| Mutes are per **case**. Defect-driven mutes are auto-created when a linked case's defect is `known` and `AutoMuteKnown` is on. `POST /mutes` takes no `defectId`. Lift is a hard delete. | `internal/triage/mutes.go:86,156,189` |
| The API has no defect delete, no undo, no activity read (the `triage` log table exists), and no title edit. | `routes_triage.go:34-67` |
| Merge-two-defects (`MergeDefects.vue`) is **two or three non-atomic client PUTs**: broaden the target, void the source with `NEVER_MATCH`, then optionally invalidate the source. If step 2 fails, the target stays broadened. | `web/src/components/defects/MergeDefects.vue:54-123` |
| The API has link/unlink, scopes, queue bulk, defect create and bulk category, but **the UI has none of them**. Keyboard shortcuts: none. | the defect study |
| The compare API pairs exactly two runs 1:1 by `caseId`, with transition classes plus a sha256 `bodySum` content digest. `PairDiffPane` takes **two `ResultDetail` docs plus two run ids** and is fully reusable for any two results. | `internal/query/compare.go:62-158`; `web/src/components/report/compare/PairDiffPane.vue:28-37` |
| `scanCompareRows(ctx, where, args)` takes an arbitrary WHERE, but its map is keyed by `pairingKey()` (caseId). N occurrences of one case would collapse into one entry, so defect mode must key by `rid`. | `compare.go:129-134,456` |
| `router/index.ts` `scrollBehavior` always returns top 0. There is no `from`/returnTo, no `history.state` and no keep-alive anywhere. The report's Defects tab rows link to the bare `{name:'defects'}` with no id. | `router/index.ts`; `TestRunReportView.vue:1880-1915` |
| Reusable helpers: `resultReportPath(project, testrunId, resultId)` builds the `#<rid>` report URL; `MetricSparkline.vue` is a pure SVG sparkline; `CompareResultsView` already diffs two arbitrary rids across runs. | `lib/reportUrls.ts:28`; `components/MetricSparkline.vue` |

## 1. The workflow map

### 1.1 The defect state machine as the user sees it

The UI groups the states into three plain-language lifecycle bands, shown as a state stepper in the detail header:

```
 OPEN                       CLOSED, WATCHING            CLOSED
 [new] ──confirm──▶ [known] ──fix──▶ [fixed] ──verify──▶ [verified]
   ▲                  ▲  ◀──reopen── (human: pins exempt) ◀──┘
   │                  └──── recurrence (system, no pin) ◀─────┘
   └──restore── [invalid] ◀── invalidate (any state)
```

The stepper is a row of the five state chips. The current chip is filled. Allowed next states are buttons, and disallowed ones are not rendered. Do not grey them out: the machine's 409 must be impossible to trigger from the UI.

Verbs map to wire states as follows:
- **Acknowledge** = `known`
- **Mark fixed** = `fixed`
- **Verify** = `verified`
- **Reopen** = `known` from fixed/verified
- **Invalidate** = `invalid`
- **Restore** = `new` from invalid

"Resolve" is not a state: in the copy it means Mark fixed, followed by Verify (manual or by policy).

### 1.2 Confirmation tiers

Every action is assigned one tier.

| Tier | Mechanism | When |
|---|---|---|
| **T0 instant** | Applies immediately. A toast states what happened. | Actions with no side effects that are trivially re-done: category change, policy override. |
| **T1 deferred commit + Undo** | The UI applies optimistically and **holds the request for 6 s**. The toast reads "`<what happened>`. Undo". Undo cancels before anything is sent, so it is a true undo with no server side effects. The request flushes on timeout, on route leave (`onBeforeRouteLeave`), on `pagehide`, or when a second T1 action starts. | Transitions and link/unlink. |
| **T2 inline confirm strip** | The consequence is stated first, with counts. The primary button carries the verb and the target. Esc or Cancel aborts. No undo. | Every irreversible re-match: split, broaden, clear override, merge, confirm-as-new, dismiss, bulk of 10 or more. |

**Why T1 defers instead of sending a reverse transition.** Undoing `fixed` by sending `fixed→known` would be a *human reopen*. That pins `verifyExempt` for the defect's lifetime and does not restore the mutes that `fixed` lifted. A reverse call is therefore not an undo. Holding the request is.

**The confirm strip** is one shared component, `ConsequenceStrip.vue`, extracted from PatternEditor's existing strips:
- It sits in place under the control that opened it, never as an overlay.
- It has a `--tor-diff-*` amber framed body. The frame is a full 1 px border, not a side stripe.
- It carries a consequence list, a primary verb button and Cancel.
- Focus moves to the primary button. Enter confirms; Esc cancels.
- The strip opens with a 200 ms opacity plus translateY(4px) transition; with reduced motion it opens instantly.
- PatternEditor and MergeDefects adopt it in slice S1, and the copy below becomes theirs.

### 1.3 Every action

The **When** column says when the action is available. Copy is exact; `<…>` are interpolations and numbers are computed.

#### 1. Confirm suggestion as a new defect (queue, fingerprint tier)

- **Available:** on an open suggestion with no `defectId`.
- **Tier:** T2 when the suggestion has more than one occurrence; otherwise T0 with the toast only.
- **API:** `POST /triage/queue/{id}/confirm {title?, category?}`.
- **Strip copy:**
  > Create defect "<title>" from this failure shape.
  > • <n> failures across <k> cases attach now.
  > • Future failures with the same signature attach automatically and skip triage.
  > [Create defect] [Cancel]
- **After:** the toast reads `Defect "<title>" created. Open`. "Open" goes to `defect-detail`.
- **Reverse:** Invalidate. There is no undo.

#### 2. Merge a suggestion into its candidate defect (message-only tier, `confidence: medium`)

- **Available:** suggestion has `confidence = medium` and a `defectId`.
- **Tier:** T2.
- **API:** the same confirm endpoint.
- **Strip copy** (keep the existing callout and make it the strip):
  > Attach this failure to "<defect>" and link case <case>.
  > • The defect's pattern does not change: the next failure of this shape arrives as a suggestion again.
  > • To make this permanent, broaden the pattern on the defect.
  > [Merge into "<defect>"] [Cancel]
- **After:** the toast offers `Broaden pattern`, which opens the PatternEditor on the target with the message-only shape pre-merged via `mergePatterns()` from `signature.ts`.

#### 3. Dismiss a suggestion

- **Tier:** T2 (a single click is too easy on a list).
- **API:** `POST /triage/queue/{id}/dismiss {note?}`.
- **Strip copy:**
  > Dismiss this suggestion. The <n> failures stay unassigned.
  > A later failure of the same shape opens a new suggestion.
  > Note (optional) [______] [Dismiss] [Cancel]
- The lane must verify the reminting claim in the consumer before shipping this copy. If dismissed shapes stay suppressed instead, the copy becomes "Failures of this shape stop appearing in the queue."
- **Verify-kind suggestions:** Confirm is relabeled **Verify** (existing behavior). Dismiss copy: "Keep waiting for evidence. This row does not come back for the same fix."

#### 4. Acknowledge (`new→known`)

- **Tier:** T1.
- **Toast:** `"<title>" acknowledged. <m> linked cases muted. Undo`. The mute count is shown only when `AutoMuteKnown` is on and links exist. The server reports the setting via `resolutionPolicy`, or the lane reads it from settings; if neither works, drop the clause.

#### 5. Mark fixed (`known→fixed`)

- **Tier:** T1, plus an inline **pre-hint** under the button on hover or focus:
  > Mutes this defect drove are lifted. Verification: <policy summary, e.g. "after 3 green runs (project policy)">.
- **Toast:** `"<title>" marked fixed. <m> mutes lifted. Undo`.

#### 6. Verify (`→verified`, any state)

- **Tier:** T1 when the defect is `fixed`.
- **Tier:** T2 when skipping `fixed`, i.e. from `new` or `known`. Strip copy:
  > Verify without a fix. The defect closes now and its <m> mutes lift.
  > If this failure returns, the defect reopens automatically.
  > [Verify "<title>"] [Cancel]

#### 7. Reopen (`fixed|verified→known`, human)

- **Tier:** T2. It is not undoable because it pins exemption.
- **Strip copy:**
  > Reopen "<title>". Automatic verification turns off for this defect until someone verifies or invalidates it.
  > [Reopen] [Cancel]
- **System reopens** (recurrence) appear in the activity feed as "Reopened by a new failure in <run>". The header shows them as a `regressed` glyph using `line-alerts-regressed`.

#### 8. Invalidate (`→invalid`, any state; this is "delete")

- **Tier:** T2.
- **Strip copy:**
  > Invalidate "<title>". It stops matching failures and its <m> mutes lift.
  > Its <n> occurrences stay in history. Restore brings it back as new.
  > [Invalidate] [Cancel]

#### 9. Restore (`invalid→new`)

- **Tier:** T1.

#### 10. Delete

**Not offered.** Invalidate is the delete: history and audit stay, and the action is reversible. Decision: there is no hard delete in the UI, and no backend delete is added. Docs say this in the how-to.

#### 11. Link a case

- **Tier:** T1.
- **API:** `POST /defects/{id}/links {caseIds}`.
- **Entry points:** the Cases section's "Link case…" combobox, which searches `GET /testcases?q=`. The case detail's "Link to defect…" control also offers it (§3).
- **Toast:** `Case <name> linked. Undo`. When the defect is `known` with auto-mute on, add: `It is muted while the defect is open.`

#### 12. Unlink a case

- **Tier:** T1.
- **API:** `DELETE /defects/{id}/links/{case}`.
- **Toast:** `Case <name> unlinked. Its defect mute lifts. Undo`.

#### 13. Split (narrow the pattern)

**Tier:** T2. This is the existing PatternEditor flow with its split preview, re-housed. Strip copy (refined from the existing strip):

> Narrow the pattern of "<title>".
> • <x> of <y> previewed occurrences no longer match and go back to the Queue as new suggestions.
> • <u> occurrences could not be checked (pruned by retention).
> • Failures of the old shape will never re-attach here; they arrive as suggestions.
> [Save and split] [Cancel]

**Entry points:**
- Pattern section → "Edit pattern".
- The **occurrence row's** overflow menu: "Split this off…". It opens the editor with that occurrence pinned as a must-not-match row, and the preview shows it in red until the draft excludes it.
- The **occurrence multi-select** in the detail: "Split <k> selected…".

**After:** the toast reads `<detached> occurrences went to the Queue. Review`. "Review" opens the Queue lane filtered to them (`?tab=queue&from=<defectId>`; the client keeps the result ids from the response). If the backend cannot return the ids, the lane uses the queue's `firstSeenAt`.

#### 14. Broaden (widen the pattern)

- **Tier:** T2.
- **Strip copy:**
  > Broaden the pattern of "<title>".
  > • <a> open suggestions it covers are absorbed and confirmed.
  > • Future failures of those shapes attach here without triage.
  > [Save and absorb] [Cancel]
- The editor decides between split and broaden copy by preview. Both kinds of change in one save show both bullet groups.

#### 15. Clear override

- **Tier:** T2.
- **Copy** (existing, kept):
  > Return "<title>" to computed fingerprint matching.
  > Occurrences the override split off are not merged back; they stay in the Queue for a human.
  > [Clear override] [Cancel]

#### 16. Merge two defects

- **Tier:** T2.
- **Entry points:** MergeDefects in the detail, and the bulk bar when exactly two are selected ("Merge…", which asks which one survives).
- **Strip copy:**
  > Merge "<source>" into "<target>".
  > • "<target>" pattern broadens to cover both shapes.
  > • <n> occurrences of "<source>" re-attach to "<target>".
  > • "<source>" stops matching [and is invalidated].
  > This cannot be undone in one step.
  > [Merge into "<target>"] [Cancel]
- **Backend (slice S0):** `POST /defects/{id}/merge {into, invalidate}` runs the composition atomically in one transaction. MergeDefects then calls it, and the client-side non-atomic path is deleted.

#### 17. Mute the cases of a defect

**Tier:** T2. The action is "Mute affected cases…" in the detail's action bar.
- The strip has a reason, prefilled `Known defect: <title>`, and an expiry chooser:
  - `Until fixed` (the default)
  - `7 days`
  - `30 days`
  - a custom date
- It also has a case checklist, all linked cases checked by default.
- **Copy:**
  > Mute <k> cases. Their failures stop failing test runs and verdicts. <expiry sentence>
  > [Mute <k> cases] [Cancel]
- **Expiry sentences:**
  - Until fixed: "Mutes lift when this defect is fixed, verified or invalidated."
  - Date: "Mutes lift on <date>."
- **API:** `POST /mutes {caseIds, reason, until?, defectId?}`. `defectId` is the S0 extension so that "Until fixed" uses the defect-driven lift path in `liftDefectMutesTx`.

#### 18. Lift a mute

- **Tier:** T1.
- **API:** `DELETE /mutes/{id}`.
- **Toast:** `Mute on <case> lifted. Undo`. Undo re-creates the mute with the same reason and expiry; this is the one T1 action whose undo is a re-POST, acceptable because a mute has no other state.

#### 19. Change category / verification policy override

T0. These exist today and keep their behavior.

#### 20. Rename the title

T0, inline edit on the header title (click or `r`). This needs S0 `PATCH /defects/{id} {title?, category?}`. Until that lands, the title stays read-only.

**Bulk** (the registry bulk bar, which shows when anything is checked):
- Acknowledge, Mark fixed, Verify, Invalidate, Category…, Merge… (exactly two), Mute cases… (union of linked cases).
- Fewer than 10 rows: T1. 10 or more rows: T2, with copy "<Verb> <n> defects. <aggregate side effects>."
- The result toast uses the server's `{applied, failed}`: `<applied> defects marked fixed. <failed> could not move: open the list` (filters to the failed ids).
- **The Queue lane gets bulk too**, via the existing unused `POST /triage/queue/bulk`: Confirm, Dismiss, Category.

### 1.4 Pattern lifecycle (backend law, restated as UI invariants)

- **Narrow means split.** Detached rows re-enter triage as fresh suggestions. They never vanish, and they never auto-merge back (no-resurrection — holds against ingest and re-merge; an explicit human pattern-clear restores computed matching, so the no-resurrection rule is a machine rule, not a data-sealing rule). The UI always says where they went (the Queue) and offers the jump.
- **Broaden means absorb.** Covered open suggestions resolve as confirmed. The UI names the count before saving.
- **Clear** restores computed matching but never re-merges.
- **An override wins on overlap.** The registry marks `matchSource: override` rows (existing marker). The popover explains precedence (existing).
- **Re-match cost.** Re-matching runs in one transaction (about 10k occurrences can block ingest). When `defect.occurrences` is above 5000, the confirm strip adds: "This defect has <n> occurrences; saving may take a while and briefly delays imports." It is a warning, not a block.

S0 fix-round notes (review ledger, one line each):
- The Postgres read-committed merge-attach window is inherited from `SavePatternOverride` (`applyOverrideTx` runs detach+re-match in the same tx shape) — not a new S0 risk.
- The void "no resurrection" holds against ingest and re-merge only; an explicit human pattern-clear restores matching (wording above softened to match).
- Defect compare loads ALL occurrence rows per page (fixed-size digests, no payload retention) — a row cap or streamed pass is the ledgered follow-up if defects grow past ~10k occurrences.

DATA BUG lane notes (B1-B3, decided + pinned 2026-11-08):
- The ingest stamp runs ATTACH TIERS ONLY synchronously in the batch tx (a nil-matcher batch path is byte-identical to before); suggestion tiers stay the async consumer's — so live ingest never pays for queue bookkeeping, and the consumer remains the safety net (its attach is idempotent against the stamp).
- `resolveAttachTx` is the single resolution engine (matcher.go): `matchResultTx` and `MatchFailureTx` share it — live ingest and the consumer can never disagree about what attaches.
- Mute law: occurrences record for muted cases. Mutes gate CI verdicts (verdict.go reads occurrences/links EXISTS) and queue noise, never the defect's history — no mute check exists anywhere on the attach path, so this pins existing behavior rather than inventing one.
- Closed-defect law (round 2, time-aware): fixed/verified match → occurrence + REOPEN for a FRESHLY WRITTEN occurrence — identical to confirm-on-fixed-candidate; invalid/dismissed never match (outside `activeDefectStates`) — their failures re-enter triage as suggestions. A no-op replay (the consumer re-running a result the ingest stamp already recorded) never reopens and never re-mutes: it is history, not a recurrence (the reopen-on-no-op regression, pinned by the lifecycle e2e — a stale regression result used to re-open a fixed defect and block auto-verify forever). The backfill attaches in HISTORY mode: an occurrence predating the fixed/verified transition materializes without regressing the state — round 2 REVERSED the earlier "the backfill inherits this law unchanged" claim here (pre-fix history reopening was a defect, not intent); only a failure that postdates the fix reopens (what live ingest would have done had the stamp been wired when that result arrived).
- Occurrence timestamps (round 2): `defect_occurrences.created_at` carries the RESULT's created_at on every attach path (live stamp, consumer, confirm, absorb, backfill — 0 falls back to now), and `defects.last_occurrence_at` only ever moves FORWARD (a backfilled pre-fix row never drags last-seen back). First/last-seen and timelines stay truthful for pre-defect history.
- `test_results.defect_id` stays the frozen MATCH-TIME snapshot (migration 00001's law): stamped once, never rewritten — merge keeps first-match stamps, and the backfill guards on the empty column for idempotency.
- The backfill is keyset-chunked ((created_at, rid) pages, one tx per chunk) and skips hidden results/runs like every other re-match path; `admin defect-backfill` follows the reconcile CLI pattern (one-shot ops command, --json for schedulers).

## 2. The view architecture

### 2.1 Decision: defects first, queue as the inbox

The registry stays the default lane. The defect is the durable object you navigate from and back to; the queue is an inbox that drains into defects.

- The Queue badge is the call to action.
- A bare landing auto-picks Queue when there are 0 open defects (existing behavior).
- `g q` jumps to it.
- The defect-to-run-to-case loop (ask 2) and defect compare (ask 3) are defect-keyed, so defects first is the coherent home.

### 2.2 Routes (all in `web/src/router/routes.ts`)

| Name | Path | Component | Notes |
|---|---|---|---|
| `defects` | `/projects/:project/defects` | `DefectsView.vue` (shell) | Query `tab=queue|mutes`, `life=open|closed`, `q`, `sort=<key>:<dir>`, `cat`, `s=<suggestionId>` (queue selection), `m=<muteId>` |
| `defect-detail` | `/projects/:project/defects/:defectId` | the same shell; detail pane filled | Query as above plus `occ=<resultId>` (the selected occurrence) and `sec=<section>` (scroll target) |
| `defect-compare` | `/projects/:project/defects/:defectId/compare` | `DefectCompareView.vue` (new) | §4. Query `base=<resultId>`, `order=asc|desc`, `scope=all|case|branch`, `mode=diff|dual`; `#<resultId>` is the selected occurrence |

**URL law** (the same as the report and compare views):
- Selection and filter changes use `router.replace`, never history spam.
- Opening a defect (`defects` → `defect-detail`) and opening compare use `router.push`, so Back closes them.
- `lib/nav.ts`: add `'defect-detail': 'defects'` and `'defect-compare': 'defects'` to `DETAIL_SECTIONS`, so the sidenav stays lit.

### 2.3 Component split

`DefectsView.vue` is 2272 lines. It is cut into a shell plus lane and section components. The files are new unless noted. All live under `web/src/components/defects/`, the existing dir of the pattern-ui lane.

```
views/DefectsView.vue              shell: tab bar, URL<->state sync (useDefectsRoute), split layout (SplitDivider)
components/defects/
  useDefectsRoute.ts               typed read/write of every query key above; replace vs push rules
  useDeferredAction.ts             T1 engine: hold, undo, flush on leave/pagehide/next action
  ConsequenceStrip.vue             T2 strip (extracted from PatternEditor)
  RegistryLane.vue                 toolbar (life switch, search, category, sort), bulk bar, table (keyboard)
  RegistryRow.vue                  row: select, state chip, title, override marker, age, sparkline, count, cases, last found
  QueueLane.vue                    list plus suggestion detail (moved from DefectsView 1217-1448), bulk bar
  MutesLane.vue                    list, lift, filters (active/expired), "defect-driven" tag (moved from 1451-1493)
  DefectDetail.vue                 the detail pane; composes the sections below
  DefectHeader.vue                 title (inline rename), StateStepper, category, counts, action bar
  StateStepper.vue                 five chips, allowed transitions as buttons (§1.1)
  OccurrenceTimeline.vue           §2.4 strip chart, brushable
  OccurrenceTable.vue              paged occurrences; row actions; multi-select (split, compare)
  DefectCasesSection.vue           linked cases plus Link case combobox plus unlink
  DefectActivity.vue               triage log feed (needs S0 activity endpoint)
  SignaturePopover.vue             EXISTING, unchanged
  PatternEditor.vue                EXISTING; adopts ConsequenceStrip; accepts pinnedResultIds prop (split-this-off)
  MergeDefects.vue                 EXISTING; switches to the atomic merge endpoint; adopts ConsequenceStrip
  signature.ts                     EXISTING
  ReturnChip.vue                   §3, used OUTSIDE the defects view (report header, case detail)
views/DefectCompareView.vue        §4
```

### 2.4 The defect detail surface (top to bottom, one scrolling pane)

**1. Header** (`DefectHeader`):
- Title (15/600, `--tor-text-md`), then StateStepper.
- Facts line, 13px muted: category · `<n>` occurrences · `<k>` cases · first seen `<rel>` · last seen `<rel>` · **age chip** (§5.2).
- Action bar: the primary next-state button (one filled teal button; the rest are ghost), Mute cases…, **Compare occurrences** (to `defect-compare`), overflow (Merge…, Invalidate, Copy link).

**2. Timeline** (`OccurrenceTimeline`), about 72px tall:
- X axis is time, from first seen to now.
- One tick per test run that exercised a linked case or had an occurrence:
  - **failed** or **broken** status hue fill: the defect occurred in that run
  - passed-green hairline dot: linked cases ran green (evidence)
  - nothing: the run did not exercise the cases
- The marks do not use color alone: occurrence ticks are full-height bars and evidence ticks are short dots.
- Vertical rules mark state changes (fixed, reopened, verified), labelled with the allureIcons triage glyphs.
- Hover shows a tooltip: run name, time, `<x>` failures, branch.
- Click selects that run's occurrences in the table (`occ=`).
- Brush-drag filters the table to a time window (`from=`/`to=` query; Esc clears).
- Data: S0 `GET /defects/{id}/timeline`. It replaces the N+1 run fetches at `DefectsView.vue:347-383`, and the current 5-run stacked bars are retired into this.

**3. Occurrences** (`OccurrenceTable`), paged by S0 `GET /defects/{id}/occurrences`:
- Columns: time, run (name plus branch), case, status, duration, message first line (mono, truncated), a **"differs" mark** when the body digest differs from the defect's first occurrence (amber `--tor-diff-*`, labelled "changed").
- Row click selects it (`occ=`).
- Row actions:
  - **Open in run** (`o`): `testrun-report` with `#<resultId>` and `?from=`
  - **Open case** (`c`)
  - **Compare with base** (`b`): `defect-compare#<resultId>`
  - **Split this off…**
- Multi-select gives a bar: Split `<k>`…, Compare these.
- Default order is newest first. A toggle switches to oldest first.

**4. Cases** (`DefectCasesSection`): linked cases with last status, mute badge (with expiry), unlink (×, T1), "Link case…", and the scopes count with a read-only list.

**5. Pattern:** source chip, SignaturePopover, PatternEditor, MergeDefects. The existing section moves here unchanged except for the ConsequenceStrip adoption.

**6. Verification policy:** existing, moved unchanged.

**7. Activity:** a newest-first feed of the triage log (who, what, note, when). It includes system reopens, absorbs, splits with counts, and mute lifts. Without the S0 endpoint the section is hidden, never shown empty.

**Layout and motion:**
- Registry list and detail sit in the existing split, following the split law (min 240 list / 280 detail, list capped 560).
- When the detail is closed, the registry spans the full width with extra columns: Category and Age.
- Opening the detail animates opacity only (120 ms), never width.
- Loading uses skeleton rows per section.
- Every section has a designed empty state:
  - "No occurrences in this window. Clear the time filter"
  - "No linked cases. Link a case to track evidence for verification"

### 2.5 Keyboard (registry and detail; `?` opens a cheat-sheet popover)

| Context | Keys |
|---|---|
| Registry | `j`/`k` move, `Enter` open, `x` select, `Shift+x` range-select, `/` search |
| Detail | `a` acknowledge, `f` fix, `v` verify, `i` invalidate (opens strip), `m` merge, `e` edit pattern, `r` rename, `Esc` close detail |
| Occurrences | `[`/`]` previous/next occurrence, `o` open in run, `c` open case, `b` compare |
| Lanes | `g d` / `g q` / `g m` |
| Undo | `z` undoes the pending T1 action |

Keys are inert while focus is in an input. Each key is announced via `aria-keyshortcuts` on its button.

## 3. The navigation loop (ask 2)

Context lives in the **URL**, and the **return ticket** travels with outbound links.

**1. Everything that defines "where you were" is in the URL** (§2.2): defect, occurrence, lane, filters, sort, time window. Browser Back is therefore always correct. `router/index.ts` changes its `scrollBehavior`, which today always returns top 0, to return `savedPosition` when present. The registry and occurrence panes, which scroll themselves, store their own `scrollTop` in `sessionStorage` under `tor.defects.scroll:<fullPath>` and restore it on mount.

**2. Outbound links carry `from`.** Every link the defect surfaces emit to a run or case adds `?from=<encodeURIComponent(route.fullPath)>`:
- **Open in run:**
  `{ name: 'testrun-report', params: { project, testrunId }, query: { from }, hash: '#<resultId>' }`
  This fixes the hash gap at `DefectsView.vue:962,973,1151`: every run link that concerns an occurrence carries its result hash. Build the path with `resultReportPath()` from `lib/reportUrls.ts:28` and append `from`.
- **Open case:**
  `{ name: 'case-detail', params: { project, caseId }, query: { from } }`

**3. `ReturnChip.vue`** renders when `route.query.from` resolves. It appears in the report view's header (our chrome, `TestRunReportView.vue`) and the case detail header. It reads "← Defect: <title>", and the title is fetched lazily from the defect id in the path.
- Click or `Alt+←` does `router.push(from)`, which lands exactly where you left.
- **Validation (security):** `from` is accepted only if `router.resolve(from)` has a name in `{defects, defect-detail, defect-compare}` and the same `:project`. Anything else is ignored: no open redirect, no cross-project hop.
- The chip propagates. Inside the report, navigating to the case passes the same `from` along, so defect → run → case → chip → defect works in three clicks.

**4. The reverse doors (into defects from anywhere):**
- **Case detail** (`CaseDetailView.vue`) gets a **Defects** section: the defects linked to this case, plus defects with occurrences of this case. It reuses `GET /defects?case=<caseId>`, which already exists. Rows link to `defect-detail`, and the section has a "Link to defect…" combobox.
- **Report:**
  - The run's existing **Defects** pane tab (`TestRunReportView.vue:791-893`) rows link to `defect-detail?occ=<resultId>` instead of the list.
  - The selected result's defect appears as a chip in our report header next to the ReturnChip slot: "Known defect: <title>". This needs `defectId` on the result. Use S0 `GET /defects?result=<rid>`, or join the Defects tab data client-side when the result's case appears there.
  - The Allure-rendered panes are not touched.

The route shapes of the loop:
```
/projects/p/defects/D?occ=R1
  → /projects/p/testruns/T/report?from=%2Fprojects%2Fp%2Fdefects%2FD%3Focc%3DR1#R1
  → /projects/p/testcases/C?from=%2Fprojects%2Fp%2Fdefects%2FD%3Focc%3DR1
  → (ReturnChip) /projects/p/defects/D?occ=R1      scroll and selection restored
```

## 4. Defect-based compare (ask 3)

### 4.1 The model

Run compare is **1:1 pairing by case across two runs**. Defect compare is a **star pairing**: one base occurrence against every other occurrence of the defect, across runs and cases, over time.

Transition classes are meaningless here, because every occurrence is failing by definition. The comparison dimension is instead **sameness of the failure body** plus time.

### 4.2 Server: a new pairing mode (S0, `internal/query/compare_defect.go`)

`GET /api/v1/projects/{project}/defects/{id}/compare?base=<resultId>&order=asc|desc&scope=all|case|branch&cursor=&limit=`

- **Rows:** a `scanCompareRows` reuse with `WHERE r.id IN (SELECT result_id FROM defect_occurrences WHERE defect_id=?)`. It needs a rid-keyed variant of the loader's map, because the caseId key would collapse same-case occurrences. Per-row testrun gating follows `gateCompareRun`'s posture. The same hidden and boundary seams apply (`gateCompareRun` posture; foreign ids give a plain 404).
- **Default base** (absent `base`): the **oldest** occurrence (first seen). Base resolution is echoed as `baseResolved: explicit|oldest`.
- **Per item:**
  ```
  { rid, testrunId, testrunName, branch, caseId, caseName, at, status, duration,
    sameCase: bool,                      // same case as base
    body: "same" | "message" | "trace" | "other",   // which part differs from base
    durationDelta: ms }
  ```
  `body` is computed from separate digests of message, trace and the rest, a split of the existing `bodyDigest` (`compare.go:143`), so memory stays at fixed-size digests per row.
- **Envelope delta** (over the whole set, never the page): `{ same, messageDiffers, traceDiffers, otherDiffers, cases, runs, firstAt, lastAt }`.
- **Keyset cursor** on `(at, rid)`. Paging follows `links.next`, the same as C3.

### 4.3 Client: `DefectCompareView.vue`

What it reuses as-is:
- `SplitDivider`
- `PairDiffPane` (base doc vs selected doc, base and current run ids)
- `DualReport` (`mode=dual`)
- `fetchResultDoc` (`components/report/resultDoc`)
- `compareModePrefs.ts`
- `PairHeader`, fed through an adapter that synthesizes a `ComparePairW` `{caseId, base:{rid,status,duration}, current:{…}, transition: body==='same' ? 'unchanged' : 'content-changed', changed}`. This keeps PairHeader's prev/next stepping.

What it builds new:
- **`OccurrenceRail.vue`** (the left list, replacing `ChangeList` for this mode). Rows are grouped by day. Each row shows time, run, case (dimmed when `sameCase`), and a body chip: `same` (muted), `message differs` / `trace differs` / `other differs` (amber `--tor-diff-*`, label plus icon). The **base row is pinned at the top** with a "base" mark. Filter chips come from the delta strip: All · Same · Message · Trace · Other · This case only.
- **`CompareTimeAxis.vue`**, a thin strip above the split. It reuses `OccurrenceTimeline` in compact mode (36px). The base is a teal marker and the selected occurrence a ring. Clicking a tick selects it.
- **Header:** "Compare occurrences of <defect>" · base selector (Oldest · Newest · "Pick…", which is the rail) · order toggle · mode toggle (Diff/Dual) · ReturnChip-style "← Defect".

**Base selection:**
- The default is **Oldest**, which answers "how has this failure drifted since it appeared".
- **Newest** answers "is the latest still the same bug".
- Any row can be the base: `Set as base` on the row, or `B`. That sets `?base=` with `router.replace`.
- `#<rid>` is the selected comparison target (replaceState). `[`/`]` step through it.

**Over time:** the rail order, the time axis and `durationDelta` (shown in PairHeader as "+1.2 s vs base") give the time dimension.

**Trend:** the delta strip shows "<same> of <total> identical to base · <runs> runs · <cases> cases · <firstAt> to <lastAt>".

**When to split:** if "message differs" rows cluster after a date, the rail's multi-select offers **Split these off…**, which opens the PatternEditor on the defect with those rids pinned. This links compare to the split workflow.

**Entry points:**
- Detail action bar "Compare occurrences"
- Occurrence row `b`
- The report's "Known defect" chip overflow "Compare with other occurrences"
- `CompareEntryView` is NOT changed. Defect compare is its own route.

## 5. Opus finds

1. **Mute UX done honestly.** Today mutes can only be made per case in `CaseDetailView.vue:136`. The defect is where the decision belongs: §1.3 #17 adds "Until fixed" via `defectId`. Every muted case row shows "muted · lifts <when>". The Mutes lane gets an "Expiring in 7 days" filter and a "defect-driven" tag that links to the defect. Expired mutes appear under `all=1` as history, never silently gone.
2. **Aging and staleness.** The age chip in the header and registry is computed client-side from existing fields:
   - `new` older than 3 days: "untriaged <n>d" (warning intent)
   - `known` with no occurrence in 14 or more days: "quiet <n>d", with a hint: "No failure in <n> days. Mark fixed?"
   - `fixed` waiting on evidence: "<e>/<N> green runs" from the policy read
   Registry sort gains **Age** and **Quiet**. These are hints only and never auto-transition: fixing stays manual by spec.
3. **Registry sparkline.** Each registry row carries a 60×14 occurrence strip (an SVG bar strip in the style of `MetricSparkline.vue`, with status hue for occurrence bars per the color law) over the last 30 runs, from a batched S0 `GET /defects/timeline?ids=…&runs=30`. "Is it getting worse" becomes scannable. If S0 slips, the column is hidden.
4. **Bulk everywhere**, plus a merge from the bulk bar (§1.3). Queue bulk uses the existing unused endpoint. A "Select all <total> matching" escalation is capped at the server's 500.
5. **Pagination.** The registry, queue and mutes fetch fixed caps (30/60/25/10) with no paging, so projects lose rows silently. All three lanes get keyset or offset paging with "Load more" (the ChangeList pattern), and badges keep reading `page.total`.
6. **Activity feed** (the `triage` table has no read API): it gives provenance for splits, absorbs and system reopens. Without it, "where did my occurrences go" is unanswerable.
7. **Dashboard defect trend** (coordinate with the add-dashboard-refactoring owner; this lane does not edit the dashboard code): a "Defects" widget with open defects over time, new vs fixed per week, and top 5 by recent occurrences. It uses the same S0 timeline endpoint. Hand it over as a widget request in the lane report.
8. **The non-atomic merge is a real bug** (MergeDefects step 2 failure leaves the target broadened). S0's atomic endpoint fixes it. Until S0 lands, MergeDefects' failure toast must say exactly what state was left: "<target> was broadened but <source> still matches. Retry merge or clear <target>'s override."

## 6. Sequencing (pi glm lanes)

The file zones are disjoint per slice. `api/types.ts` and `routes.ts` are shared wiring with exactly one owner per slice (marked ★).

| Slice | Scope | Zone | Depends on |
|---|---|---|---|
| **S0 backend** | `GET /defects/{id}/occurrences` (keyset; run name, branch, case name, duration, message first line, `bodyDiffers`); `GET /defects/{id}/timeline` plus batched `GET /defects/timeline?ids=`; `GET /defects/{id}/activity`; `POST /defects/{id}/merge`; `PATCH /defects/{id}`; `POST /mutes` accepting `defectId`; `GET /defects?result=`; `GET /defects/{id}/compare` (§4.2); openapi plus it_ tests (adversarial: foreign-project ids, hidden runs, virtual-project 400, `defects:write` scope) | `internal/triage/*`, `internal/query/compare_defect.go`, `internal/server/routes_triage.go`, `api/openapi-v1.json` | the rbac/orgs owner of `internal/server` must hand over the zone (AGENTS rule 3) |
| **S1 shell split** | Cut DefectsView into the §2.3 components with **no behavior change**; `useDefectsRoute`, the new routes ★, nav.ts; ConsequenceStrip extraction plus PatternEditor and MergeDefects adoption | `web/src/views/DefectsView.vue`, `web/src/components/defects/**`, `router/routes.ts` ★, `lib/nav.ts` | none (can start now) |
| **S2 workflows** | StateStepper; `useDeferredAction` (T1); every §1.3 strip with the exact copy; link/unlink UI; mute-from-defect; queue and registry bulk; keyboard map | `components/defects/**` | S1; S0 for merge, PATCH and mute `defectId` (behind feature checks: hide what 404s) |
| **S3 detail plus loop** | OccurrenceTimeline, OccurrenceTable, DefectActivity, age chips, sparkline, pagination; ReturnChip plus `from` on every link; scrollBehavior ★ `router/index.ts`; Defects section in CaseDetailView; report header chip and Defects-tab deep links | `components/defects/**`, `views/CaseDetailView.vue`, `views/TestRunReportView.vue` (header only), `router/index.ts` ★ | S0 occurrences, timeline and activity; S1 |
| **S4 defect compare** | `DefectCompareView`, `OccurrenceRail`, `CompareTimeAxis`, the PairHeader adapter; Split-these-off handoff | `web/src/views/DefectCompareView.vue`, `components/defects/compare/**`; read-only reuse of `components/report/compare/**` | S0 compare; S3 timeline |
| **S5 docs plus spec** | `docs/how-to/defects.md` (triage workflow, split/merge, mute, navigation, compare), `docs/zensical.toml` nav, the triage-defects spec delta (states, tiers, routes) | `docs/**`, `openspec/changes/add-defect-view-refactoring/specs/**` | lands with each slice (rule 6); final pass at S4 |

**Tests per slice** (`just check`, `just web …`; no raw npm):
- vitest per component. Each consequence strip asserts its exact copy and that nothing is sent before confirm.
- T1 asserts undo sends nothing, and that a flush on route leave sends exactly once.
- ReturnChip refuses foreign or cross-project `from` (adversarial).
- Screenshots, light and dark, of the registry, detail, strips and compare go to a vision reviewer (DESIGN.md process).

**Risks:**
- **Shared wiring contention:** `routes.ts`, `api/types.ts` and `TestRunReportView.vue` are touched by other in-flight lanes (dashboards, report). Each S slice declares ★ ownership before starting. For the report view, only the header slot is added.
- **S0 zone ownership:** `internal/server` currently carries large uncommitted rbac/orgs/space edits (`git status`). S0 must wait for that lane's commit or be explicitly handed the files.
- **The re-match transaction cost** on large defects (§1.4) is a warning only. The chunked re-match stays the backend follow-up it already is.
- **T1 deferred commit:** a crash or hard kill within 6 s loses the action. This is acceptable because the toast says it is pending ("Marking fixed… Undo"), and `pagehide` flushes it with `fetch(..., {keepalive: true})`.
- **The dismiss reminting copy** must be verified against the consumer before shipping (§1.3 #3).
- **Allure parity:** untouched. No Allure-rendered pane changes. The report header chip is our chrome; run the allure-parity skill's screenshot pair on the report view in S3 to prove no drift.
