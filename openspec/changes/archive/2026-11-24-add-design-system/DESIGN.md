# add-design-system: the design document

Design authority: the opus UX design lane, 2026-11-21. This is the
spec-review artifact the implementation lanes follow. It **decides**;
the items the owner must confirm are listed in §11 (OPEN OWNER CALLS),
each with the default that ships if the owner says nothing.

The owner's ask (2026-11-21, verbatim): "I think there are many cases
in the web ui where we could share components or at least styles. I
miss a clear style guide. Should we develop and add this? Or is it
there already? E.g. short ULID should have one component, always
render same, and optional show tooltip on click or hover. Tooltip of
course depends on ULID type, each tooltip it self might come from
another component and so on. Try to reduce any code duplication and
assure proper design language over all. Use heavily ux designer (opus)
for this? Review and decisions .."

**The short answer to "is it there already?"** Half of it is. The
token layer (`tokens.css`, `brand.css`, `statusPalette.ts`), the CSS law
classes in `base.css` (`.tor-btn`, `.tor-row-on`, `.tor-status-*`,
`.tor-mono`, `.tor-nums`, `.tor-sr`) and their law tests
(`buttonLaw.spec.ts`, `scrollLaw.spec.ts`, `radiusLint.spec.ts`,
`fontSizeLint.spec.ts`) are real and they work. The component layer
is not: there is no primitives directory, no inventory, no style
guide, and the same small pieces (ids, popovers, copy, "load more",
meta lines, empty notes, state tones) are rebuilt per view. Root
`DESIGN.md` is the visual-token truth; nothing documents **which
component to reach for**. This change adds that layer.

---

## 0. Review rounds

**Round 1 (opus spec review of 7da64e9f, FIX-FIRST, applied
2026-11-22).** The review confirmed the audit (every spot-check held)
and found the tier model, the EntityId API, the ratchet and the ladder
sound. Its 7 must-fixes and 8 should-fixes were about mechanics and
contracts, not about the design, and all of them are applied in place
below. Zen is now kept out of App.vue's `embedMode` branch, and it has
a no-remount proof and a query-preservation contract. On a board,
`?nav=0` is decided as a zen alias, a docs contract change. The Back
guard has a named mechanism (the `history.state.position` delta) with
Back and Forward handled apart. The async revert and the double-Back
race are tested. The first-entry hole is closed for URL-backed layers
and stated as a limit for non-URL layers. Containment is decided:
inert only, with Naive's trap off, popovers teleported into their
layer, every non-top body child inert, toasts outside the inert set,
and the copy fallback mounted inside the active layer. `ui/` is
router-free through `installLayers` and a router binding. L2 now
scans id-like receivers with counted inline waivers, so the lists can
reach empty at S7. Zones are now glob lists in `zones.md`, checked by
a script so that every file has exactly one owner, and every named
collision is resolved there. S4 to S6b get the opus UX review. The
user-visible features get a how-to page. The proposal now counts 20
laws. The should-fixes each became a one-line ruling where they
belong. The per-fix decisions:

| # | Fix | Decision (and why) | Where |
|---|---|---|---|
| M1 | Zen vs App.vue | Zen is a class on the non-embed shell, never an `embedMode` input, so toggling never crosses the `v-if` and never remounts. On a **board**, `?nav=0` means **zen** (it was always the user's wall-screen mode, and dashboards.md documents it that way). Iframes use `?embed=1`. The docs contract changes. `?nav=0` stays the bare embed only on the report. | §7.4, §7.6 |
| M2 | Back guard | The mechanism is the `history.state.position` delta read inside `beforeEach`. Back closes the top non-URL layer, and Forward is never intercepted. The revert is vue-router's async `history.go`, guarded by a settle flag, with a double-Back test. URL-backed deep links get a real base entry. A non-URL layer on the tab's first entry is a **stated limit** (no sentinel entries), and a dirty layer arms `beforeunload` there. | §7.3 |
| M3 | Containment | **Inert only**: Naive's `trap-focus` and `auto-focus` are off. Every body child except the top modal layer's container is `inert` (so nesting works). Popovers opened inside a modal layer **teleport into that layer**. Toasts and the live region sit outside the inert set. The `execCommand` fallback mounts in the active layer. | §7.3, §3.6, §2.3 |
| M4 | Tier law | `ui/layers.ts` is router-free. `composables/useLayerRouter.ts` binds it to the router and is called from `main.ts`. L5 spells out the allowed imports: `RouterLink` and the type only, plus `TorIcon` for glyphs. | §2.1, §4.3 |
| M5 | Ratchet | L2 scans id-like receivers only. A legitimate cut carries a reasoned inline waiver, and the waivers are counted in an exact per-law total, so "every list empty at S7" is meetable without lying. | §4.3 |
| M6 | Zones | `zones.md` holds the glob lists per slice and phase, a checker script enforces exactly one owner per file, and every named collision is resolved there. | §9, `zones.md` |
| M7 | Pipeline + docs | S4 to S6b get the opus UX review. The code review is opus for S4, S6 and S6b (history and layer migrations) and sonnet for S5. The how-to page `docs-site/docs/guides/web-navigation.md` gets a nav entry, and dashboards.md is updated. The proposal says 20 laws. | §9, proposal |
| S | Should-fixes | The ring composes with `.tor-row-on` through custom properties and has an inset variant (§5.1). 44px is the coarse-pointer floor (§4.2). Resize closes only on a width change (§3.6). Siblings replace and children nest (§3.4). Naive animation is off (§3.6). The "overview state" is told apart from the "run-summary sheet" (§7.2). The casing rule and the `EMPTY_VALUE` exception are in the copy law (§4.2). L11 bans `all`, and L4 covers `window` (§4.3). Sessions and tokens are not entity kinds (§3.1). The hover check is per event on `pointerType` (§3.4). The styleguide fixture strategy is named (§4.1). i18n and RTL are out of scope (§4.2). Spawned-change notes are folded in (§8.2, §8.3). | inline |

**Round 2 (opus re-review of the round-1 fixes at 91b43174, FIX-FIRST,
applied 2026-11-22).** The re-review held the verified-good core —
the zones partition (306 tracked `web/src` files, zero double-owners),
M1's zen decision, M3's inert containment, M4's tier law, M7's
pipeline + docs — and found the remaining faults in the mechanics'
fine print: the Back guard's `afterEach` reasoning was wrong about
vue-router 4.6.4 (it fires `afterEach` for cancelled Backs, after
issuing the revert), S-N's journeys were specced on surfaces its zone
does not own, S3's `DefectStatusGlyph` move would have opened a
shared-file violation in phase C, the waiver totals re-created exactly
the per-zone collision the known lists were built to prevent, and the
L2 receiver regex missed live front cuts in the tree. All five
must-fixes and five should-fixes are applied in place below; none of
them touches the verified-good core beyond what its fix requires. The
per-fix decisions:

| # | Fix | Decision (and why) | Where |
|---|---|---|---|
| M1 | The Back guard's `afterEach` | vue-router 4.6.4 fires `afterEach` for a cancelled Back, after `go(-info.delta)` is issued and before the revert lands, with the failure set. `stablePosition` updates and `closeTransient()` therefore run **only when `failure === undefined`**; the guard is **synchronous** (no `await` before a `false` — the failure mode corrected in round 3 and its mechanics corrected again in round 4: an awaiting guard leaves Back 1 pending and unreverted, so Back 2's guard misreads its delta as −2, and Back 1's late `NAVIGATION_ABORTED` revert then overlaps Back 2's on vue-router's single `pauseState` slot, so one revert's `popstate` leaks through as a new navigation — §7.3); the revert is stated as vue-router's **relative** `go(-info.delta)` from its last accepted entry (safe because traversals process in order, not because reverts are absolute); and a **dirty layer blocks Forward too** — no traversal silently discards input; the ask cancels first, and a cancelled traversal is never auto-replayed. | §7.3 |
| M2 | S-N's journeys need foreign files | S-N proves every mechanism (Esc/Back order, the double-Back race, Forward, the first-entry `?fs=` deep link, no-remount, flags survival) on the styleguide harness it owns; the real-surface counters, alias URLs and flags journeys ride with their zone lanes (`ds-defects-zen`, `ds-report-zen`, `ds-shell-zen`) — the real-surface half superseded in round 3: S-N's own journeys now load real surfaces as runtime steps, no counters needed (§7.6). S2's popover-containment test uses a bare modal-layer fixture (TorDialog arrives in S-N, which tests the nested popover itself). | §7.6, §7.4, tasks N.8, 2.15 |
| M3 | `DefectStatusGlyph` crosses zones | S3 **adds** `components/entity/DefectStatusGlyph.vue` and leaves the old defects file as a **re-export shim** (the DetailSheet pattern); the shim stays in S4's bucket (marked), zones rewire their own imports, S7 deletes the shim. | §3.5, zones S3/S4, tasks 3.4, 7.2 |
| M4 | Waiver totals collide | No shared `WAIVERS` constant in the spec file: each zone's `known/<slice>.json` carries its own `"waivers"` counts (the single `foundation.json` this round added was itself superseded in round 3 by one file per foundation slice, §4.3), and the test sums them. | §4.3 |
| M5 | L2 misses cited cuts | The receiver grammar allows an optional `.value` between name and call, a `!`/`?` assertion marker, and the parenthesized `(xId \|\| '')` form; the live cuts (`CaseDetailView.vue:198,310`, `DefectView.vue:1469`, `SuggestionOverview.vue:69`) are cited with their real shapes and added to the two-sided fixture test. | §1.1, §4.3 |
| S | Should-fixes | proposal.md's duplicate `justfile` line dropped (S1b owns the recipe, S2 appends); the first-entry base-entry rule is disambiguated from "aliases never rewritten" (bookkeeping beneath the alias, not a rewrite); the phase C→E gap is stated per surface (a board keeps the hidden tab strip until S6b, the defect already matches the zen look); ToastStack's `tabindex="-1"`-while-modal is S2's with the teleport (one containment edit), S-L keeps the coalescing and zen queue; the board `?nav=0`→zen contract change is owner call 11; `zones.md`'s `components/case/**` glob is explained as the reserved hand-over for `fix-case-view-parity`'s new files. | inline |

**Round 3 (opus re-review of the round-2 fixes at b73e1877, FIX-FIRST,
applied 2026-11-22).** The re-review held the verified core again
(the zone partition, M1's zen decision, M3's containment, M4's tier
law, M7's pipeline) and returned 4 small must-fixes and 5 should-fixes:
the L2 grammar still missed the optional-chaining path, the sync-guard
story was mechanically wrong, the styleguide no-remount proof could
not fail, and the single foundation waiver file re-created the very
per-zone collision the split lists exist to prevent. The round's
"commit the delta" item is done (b73e1877 landed the worktree regex
and its nine-shape proof); the rest is applied in place below. The
per-fix decisions:

| # | Fix | Decision (and why) | Where |
|---|---|---|---|
| M1 | L2 still misses `(row?.caseId \|\| '')` | The dotted-path grammar inside the parenthesized short-circuit is widened to `(?:\w+\??\.)*` — path segments may end in optional chaining — verified in node against the flagged and the passing fixtures before landing; `(row?.caseId \|\| '').slice(0, 8)` joins the two-sided fixture test. | §1.1, §4.3 |
| M2 | The sync-guard story was wrong | The guard must be synchronous, and round 4 corrected the failure story round 3 told: an awaiting guard's eventual `false` fails `NAVIGATION_ABORTED`, not `NAVIGATION_CANCELLED` (the cancel check is queued **after** the guards, `vue-router.mjs:1341,1346`, so it never runs for a `false`), which means the superseded Back 1's revert at `:1422` **is** issued — the skip fires only for a superseded guard that resolves **truthy**. The real breakage is two-fold: Back 2's `popstate` lands before Back 1 is reverted (its guard reads delta −2, not −1), and the two reverts then overlap on vue-router's single `pauseState` slot (`:30-40`), letting one revert's `popstate` leak through as a new navigation. Corrected in §7.3 and in the round-2 row above. The **ordering law** is added: in-component leave guards run before the global `beforeEach`, the live board draft guard (`DashboardBoardView.vue:147`, whose `discardAndLeave` replays with a `push`) moves onto the layer stack's dirty contract in task 6b, and no guard registered before the layer guard may await beyond a microtask (`installLoginDoorGuard` is the one pre-existing exception, worded exactly by the round-4 review — §7.3; `useDeferredAction` registers after). | §7.3, tasks 6b |
| M3 | The no-remount proof was vacuous | `/_styleguide` is never in `embedMode`, so the harness proof could not fail — while S-N's own commit moves board and defect-detail out of `embedMode` (user-visible, owner call 11). S-N's own journeys (`ds-nav-*.e2e.ts`, its zone) now load a real board `?nav=0` and a real defect `?nav=0&full=1`, assert `.shell.is-zen` + the exit pill, and prove no remount with `page.evaluate` identity marks on the surface root and `<main>` (no foreign files). The `data-tor-mount` counters stay with the zone lanes; the harness counter's file is named (`sections/TorZenPill.vue`); `/_styleguide` is named zen-capable in §7.4's table and `ZEN_ROUTES` defines "supports zen". | §7.4, §7.6, tasks N.8 |
| M4 | `foundation.json` re-created the collision | One file per foundation slice: `known/S3.json`, `known/S-N.json`, `known/S-L.json`, each listed in its own zone block in `zones.md` — no foundation waiver ever edits S2's `web/tests/designLaw/**` zone. | §4.3, `zones.md` |
| S | Should-fixes | §9's S2 row names the whole ToastStack containment edit (teleport + `tabindex="-1"`), aligning with `zones.md` (§9); proposal.md's owner-call list gains call 11, the board `?nav=0` → zen change (proposal); the cancelled-traversal paragraph is un-indented and its replay specified — wait for `isSettling() === false`, then `router.go(delta)` with the original delta, never a `push` (§7.3); S7 rewires remaining shim importers (`TreeNodeRow.vue`, if `add-web-scale` ends owner-paused) before deleting the shim (§2.4, tasks 7.2, `zones.md`); §1.1's inventory claim is softened — the audit lists shapes, the scan is the authority, with the extra S4 sites cited (§1.1). | inline |

**Round 4 (opus re-review of the round-3 fixes, FIX-FIRST, applied
2026-11-22).** The re-review held the verified core once more (the
zone partition, the zen decision, the containment, the tier law, the
pipeline) and returned 5 must-fixes and 2 should-fixes, **all in the
documents**: the sync-guard story was still mechanically wrong, the
journey files carried a suffix the Playwright config never collects,
the delta spec lagged three round-3 decisions, the Esc contract on
the real board was unstated, and a live front cut sat outside the
scan's grammar. All are applied in place below; per the review's
verdict, once applied a short re-check suffices to open phase A.
The per-fix decisions:

| # | Fix | Decision (and why) | Where |
|---|---|---|---|
| M1 | The sync-guard explanation was still wrong | A guard resolving `false` fails `NAVIGATION_ABORTED`, not `NAVIGATION_CANCELLED` — the cancel check is queued **after** the guards (`vue-router.mjs:1341,1346`), so the superseded Back 1's revert at `:1422` **is** issued; the skip only fires for a superseded guard that resolves truthy. The real failure is two-fold: Back 2's `popstate` arrives before Back 1 is reverted, so its guard reads delta −2 instead of −1; and the two reverts overlap on vue-router's single `pauseState` slot (`:30-40`), so one revert's `popstate` leaks through as a new navigation. §7.3 and both earlier ledger rows rewritten (STYLEGUIDE copies §7.3 — it must be right). | §7.3, §0 rows round-2 M1 / round-3 M2 |
| M2 | The journey file suffix was wrong everywhere | `playwright.config.ts:26` collects only `*.e2e.ts` and the journey folder header bans `.spec.ts` (vitest includes `web/tests/**/*.spec.ts`; a journey `.spec.ts` would import Playwright into vitest and die). Every `ds-*.spec.ts` filename and glob became `ds-*.e2e.ts` — the zone check enforces the globs, so they must match what the lanes will create. | `zones.md`, §7.3, §7.4, §7.6, tasks N.8 |
| M3 | The delta spec lagged | `foundation.json` is gone from the spec file (the per-slice lists, round-3 M4); the No-remount scenario carries S-N's real-surface board/defect proof with its real toggles (the exit pill, Esc, Back, a pushed `?zen=1` — no button until S4/S6b's writers, `f` stated as S-N's own registration); and the replay sentence gains its binding rules: `router.go(delta)` with the original delta after `isSettling() === false`, never a `push`; no guard before the layer guard awaits beyond a microtask; dirty state goes onto the layer's dirty contract, not a route-leave guard. | `specs/web-ui-shell/spec.md` |
| M4 | Esc double-handling on the real board | The stack's capture-phase Esc listener **calls `preventDefault()` when it consumes**: the board's own keydown (`DashboardBoardView.vue:330-346`) respects `defaultPrevented`, and without the mark one Esc exits the layer **and** fires `exitBare()` (`:282-287`) — two racing `router.replace`s, the second dropping `nav` **and** `tv`, so TV mode is lost. Task 2.1 carries it. S-N's real-surface zen steps are the exit pill, Esc, Back and a pushed `?zen=1`; `f` is included because S-N registers the global `f` zen binding in `ui/keys.ts` (its own file) in the same slice. | §7.3, §7.6, tasks 2.1, N.8 |
| M5 | A live front cut the scan misses | `RunsRow.vue:130-131` — `ridShort(rid)` = `rid.slice(0, 11)`, the `res_` prefix plus the **first 7** body chars (the timestamp part), rendered at `:425`; the receiver `rid` is not id-like, so the grammar and the audit both missed it and it would have sailed through S7's empty-list closeout. Cited in §1.1 and task 4, and §4.3's honesty clause now states the limit: the grammar matches receiver **names**, so helper parameters with non-id names are out of the scan's reach by construction. | §1.1, §4.3, task 4 |
| S | Should-fixes | The login-door wording: `installLoginDoorGuard` also awaits `ssoStatus()` when SSO is unconfigured and then returns `true` (`loginDoor.ts:33-38`) — not always `location.replace`; it is worded as the one pre-existing exception ahead of the layer guard (`router/index.ts` is `OUT`; the exposure, a Back landing on `/login` during the probe, is bounded by one fetch and recorded, §7.3). The stale `App.vue` cites refreshed: the `embedMode` computed at `:164-171` (was `:155-161`), the embed `v-if` tree `:661-668` and the `v-else` shell at `:670` (was `:666`). | §7, §7.3, §7.4, §7.6 |

---

## 1. The audit: the duplication inventory

Method: source scans over `web/src` (2026-11-21 tree), each finding
with file:line evidence. Severity: **S1** = the user sees a wrong or
inconsistent result now (a law violation or a bug); **S2** = the same
behavior built N times (drift risk, no visible bug yet); **S3** =
cosmetic or local.

### 1.1 Entity ids (the owner's example): S1

The ULID display law (AGENTS.md rule 9) is implemented **six times**
and rendered at **~45 sites** with no shared component.

- **Six formatters, one algorithm.** `lib/runIdentity.ts:17`,
  `lib/defectIdentity.ts:21` (+ `shortSuggestionId` :36),
  `lib/caseIdentity.ts:17` (+ `shortCaseRevisionId` :31),
  `lib/linkIdentity.ts:20`. Each is "strip wire prefix, take the
  last 7, uppercase, prepend display prefix". Two of the docstrings
  contain the author arguing with themselves (`caseIdentity.ts:26-28`
  "…no — last SEVEN", `linkIdentity.ts:11` "…wait, precisely").
- **Three private re-implementations that bypass the helpers.**
  `components/defects/runs/RunsSurface.vue:781` (inline
  `RUN-${id.slice(-7)}`, skipping the short-body guard);
  `components/cases/CaseChangelogPanel.vue:110` (a local copy of
  `shortCaseRevisionId`);
  `components/defects/runs/RunsRow.vue:130-131` (`ridShort(rid)` =
  `rid.slice(0, 11)` — the `res_` prefix plus the **first 7** body
  chars, the timestamp part, the exact cut rule 9 forbids — rendered
  at `:425`; round-4 review).
- **Front-cut violations (forbidden by rule 9).**
  `components/defects/tabs/SignatureTab.vue:1009,1014`
  (`resultId.slice(0, 8)`, visible and in an aria-label);
  `components/defects/PatternEditor.vue:851` (`caseId.slice(0, 8)`);
  `components/defects/DefectView.vue:285` (`id.slice(0, 10)`, a name
  fallback in a toast), `DefectView.vue:1469`
  (`(suggestion.defectId || '').slice(0, 10)`, the parenthesized
  fallback form),
  `components/defects/tabs/SuggestionOverview.vue:69`
  (`s.defectId!.slice(0, 10)`, the TypeScript `!` assertion form),
  `views/CaseDetailView.vue:198,310`
  (`caseId.value.slice(0, 10)` as a name fallback in toasts and
  confirmations; the `.value` sits between the name and the call).
  Four quoted shapes; the last three all passed the round-1 L2 scan
  and are exactly what its round-2 widening must catch (§4.3);
  `components/settings/MySessions.vue:179,197` (session id front cut,
  format to verify).
- **This hand audit is an inventory of shapes, not of sites**
  (round-3 honesty). The audit was gathered by reading; the L2 scan is
  the authority, and the round-3-widened grammar also flags
  `components/defects/tabs/OverviewTab.vue:389,485,513`
  (`row.resultId.slice(0, 14)`, name fallbacks), `DefectView.vue:717`
  (`s.id.slice(0, 12)`), `registryRows.ts:336` (the retired
  `id.slice(0, 24)` fallback, in a comment), `MuteDefectCases.vue:188`
  (`c.caseId.slice(0, 14)`) and `tabs/SignatureTab.vue:894`
  (`candidate.id.slice(0, 14)`) — all in S4's bucket, as is the one
  cut round 4 found by reading: `RunsRow.vue:130-131`'s
  `ridShort(rid)` = `rid.slice(0, 11)`, rendered at `:425`, whose
  receiver name matches no id-like token and is therefore invisible
  to the scan grammar (§4.3's honesty clause states the limit). The
  `known/S4.json` seed is built **from the scan**, so completeness
  lives in the gate, not in this list — with that one stated limit:
  the grammar matches receiver **names**, not semantics, so a cut
  hidden behind a helper parameter with a non-id name is out of the
  scan's reach by construction and is caught by reading (the zone
  sweeps) instead.
- **Full raw ids shown to readers.**
  `components/defects/runs/RunsRow.vue:385` (`{{ row.resultId }}`),
  `views/CaseMetricsView.vue:69`, the run-name fallbacks
  `components/TestRunCard.vue:33`, `components/TestRunTable.vue:99`,
  `components/runs/TestRunGroupedList.vue:94`,
  `components/report/RunOverviewView.vue:223`,
  `views/TestRunReportView.vue:3243`, and the case-name fallbacks
  `views/CaseDetailView.vue:388,447`.
- **Missing title twins** (short id shown, full id not in `title`):
  `components/defects/DefectCasesSection.vue:232`,
  `components/report/ResultDefectsTab.vue:356`.
- **Per-site classes for the same mark:** `.cid`, `.dlink-id`,
  `.rdt-id`, `.rdt-idc`, `.r-rid`, `.r-runctx`, `.crg-runid`,
  `.rev-id`, `.dtip-id`, `.split-rid`, plus bare `tor-mono` spans in
  `LinksTab.vue:363`, `CaseLinksTab.vue:275`,
  `SuggestionOverview.vue:156,166`, `CompareModeView.vue:1264,1613`,
  `MilestonesTable.vue:745`. Ten class names, one visual intent.
- **One id gets a popover, the rest don't.**
  `components/report/DefectTooltip.vue` is the only interactive id
  (defect only, used once at `ComposedResultDetail.vue:2076`). Its own
  issues: it registers three document listeners **per instance**
  (`:132-134`; N badges = 3N listeners), hard-codes a 340px width
  (`:118`), and restates the defect-state tone map (`:276-295`).
- `MilestonesTable.vue:742` hand-builds the legacy `/projects/...`
  URL string for a run link instead of a named route.

### 1.2 Popovers / click-outside surfaces: S2 (S1 for focus bugs)

There are **three popover engines**: Naive UI `NPopover` (4 files,
all dashboards: `DashboardTabs`, `DashboardFilterBar`,
`WidgetPalette`, `DashboardNewPopover`; themed in `App.vue:547`),
the Allure Preact `Tooltip` (exported by the package, unused by us),
and **18 hand-rolled ones**, each with its own document listener and
Esc handling:

`ToolbarMore.vue:74`, `report/TagLabelPopup.vue:138`,
`report/DefectTooltip.vue:132`, `report/RunSwitcher.vue:324`,
`report/compare/FacetMenu.vue:51`, `report/compare/BaseTrigger.vue:45`,
`report/HistoryKeyPicker.vue:193`, `report/ResultsTreeSidebar.vue:366`,
`filter/TorGroupByPicker.vue:88`, `filter/TorFilterQuickChips.vue:96`,
`filter/TorFilter.vue:646`, `views/TestRunReportView.vue:2932`,
`defects/runs/RunsSurface.vue:515`, `defects/RegistryLane.vue:317,420`,
`milestones/MilestoneCombobox.vue:121`, `milestones/MilestonesTable.vue:286`,
`nav/NavInfoItem.vue:124`.

They disagree on `click` vs `pointerdown` vs `mousedown`, on capture
phase, on whether Esc returns focus, and on whether a second popover
closes the first. 21 files declare `role="dialog"`; 29 files carry
their own Esc handling.

### 1.3 Copy-to-clipboard: S1

`navigator.clipboard.writeText` is called directly in **11 files**
(`DashboardBoardView.vue:317`, `TestRunsView.vue:626`,
`RunGlobalsFold.vue:143`, `ComposedResultDetail.vue:423`,
`ResultErrorBlock.vue:40`, `IssueComposer.vue:115`,
`SignatureTab.vue:270`, `DefectView.vue:936`, `MyTokens.vue:92,137`,
`DashboardTabs.vue:454`). Only `TagLabelPopup.vue:62-70` has the
insecure-context fallback, so **copy silently fails on every other
site** when Testorama is served over plain http on a LAN (a real
self-hosted deployment shape). Feedback varies: an inline
"Copied"/"copied" swap with a 2000ms or 1800ms timer, a toast, or
nothing.

### 1.4 Status and state tones: S1

- `StatusChip.vue:14-21` has no `unstable` label; `StatusLabel.vue`
  does. The two maps have already drifted.
- The defect-state → tone map exists three times:
  `DefectStatusGlyph.vue` (16 status-var references),
  `DefectTooltip.vue:276-295`, `RegistryRow.vue:115`.
- `var(--tor-status-unstable-text, #b45309)` with a raw-hex fallback
  appears 6 times (`DefectStatusGlyph.vue:162,270,272`,
  `DefectTooltip.vue:289`, `RegistryRow.vue:115`,
  `DashboardView.vue:1160`). The token is always defined
  (`brand.css:173,252`), so the fallback is dead and its light value
  is wrong in dark mode.
- 38 `.vue` files restate `--color-status-*-text/-bg` bindings locally
  (worst: `MilestonesTable.vue` 17, `TestRunReportView.vue` 10).
  Most are legitimate one-off data marks. The ones that re-create
  `.tor-status-label`/`.tor-status-chip` are in scope for the zone
  migrations.

### 1.5 Pagination footers ("load more"): S2

**20 files** render their own pager footer with four copy variants:
"Load more (N of M)", "load more", "load more pages", "Load older
runs", "More (N of M)". The loading state is spelled "Loading…" or
"loading…" (`TestRunsView.vue:1006`, `TestRunTable.vue:448`,
`CasesView.vue:965`, `RunSwitcher.vue:577`, `ChangeList.vue:295`,
`CaseRunGroups.vue:511`, `RunsSurface.vue:1285`,
`ActivityTab.vue:142`, `TestRunCompareView.vue:1066`, …). Two have a
retry state; the rest swallow errors.

### 1.6 Meta lines (" · "-separated facts): S1

Fact lines joined with `·` are hand-assembled with `v-if`'d
separators: `.ov-meta` ×8, `.rp-meta` ×4, `LinksTab.vue:360-365`,
`CaseLinksTab.vue:272-277`, `DefectTooltip.vue` `.dtip-facts`, and
more. The **dangling "·" bug** in `fix-mobile-defects-comments`
("the Overview stats line ends in a dangling '·'") is this pattern
failing. Nothing enforces "a separator only between two present
items".

### 1.7 Empty, loading and error states: S2

- Page-level: `EmptyState` (13 files), `ResourceState` (5),
  `ErrorState` (9), `LoadingSkeleton` (13). These are good. Keep
  them.
- Inline: **68** ad-hoc `*-empty`/`*-none` classes across 20+ files
  (`ComposedResultDetail.vue` 14, `CompareSection.vue` 8,
  `TestRunReportView.vue` 7, `DashboardsLanding.vue` 4, …) and
  **17** ad-hoc "loading…" texts (`AttachmentChip.vue:762,784,925,1116`,
  `RunGlobalsFold.vue:358`, `WidgetRenderer.vue:271`,
  `CaseVersionLabelForm.vue:238`, `ReportCompareView.vue:467`, …).
  Same intent (a muted one-line "nothing here" or "still loading"
  inside a panel), many looks.
- Null-value placeholder: `'—'` literals at 31 sites in 10 files
  (`CompareSection.vue` 8, `DashboardView.vue` 6, `SpaceView.vue` 4,
  …), none with a screen-reader word.

### 1.8 Already unified: no action beyond relocation

- **Splitters:** `report/SplitDivider.vue` is the one split (DESIGN.md
  "Split separator"), used in 5 files. `DashboardGridEditor.vue:738-761`
  resize handles are a different intent (grid cell resize) and stay.
- **Filter bars:** `filter/TorFilter*` is the unified filter
  (fix-filter-unification). `DashboardFilterBar.vue` and
  `defects/compare/CompareFilterBar.vue` are checked in the zone
  migrations for re-implemented token geometry; no new primitive.
- **Icons:** `TorIcon` (100 files) and the `PreactIsland` +
  `SvgIcon` pair (27 files) are both legitimate: TorIcon for Lucide
  fallbacks and our wrapper, the island for Allure icons. The rule
  becomes "an `allureIcons` icon goes through `TorIcon name=…` when
  TorIcon maps it"; enforcing it is out of scope (S3).
- **Buttons:** `.tor-btn` + `buttonLaw.spec.ts`. Done.
- **Selected rows:** `.tor-row-on` (7 files). Done.

### 1.9 Smaller drift: S3

- A stray breakpoint: `settings/LinkTypesEditor.vue:660` uses
  `@media (max-width: 720px)`; the house set is 640 / 1023.
- `window.confirm` survives in `analytics/MilestoneSourcesCard.vue:185`
  (`DismissSuggestionAsk` is the house pattern for an inline
  confirmation).
- Section headings: 59 files hand-style `h2`/`h3` with no repeated
  structure worth a component (no third use of the same anatomy).
  **Not extracted.** Premature.

---

## 2. The architecture decision: the component tier model

### 2.1 Five tiers, one direction of dependency

```text
T0  tokens        web/src/styles/tokens.css, brand.css, fonts.css,
                  lib/statusPalette.ts           (values; no markup)
T1  CSS laws      web/src/styles/base.css  .tor-*  (styling of NATIVE
                  elements; no behavior, no markup structure)
T2  primitives    web/src/components/ui/Tor*.vue  (domain-free markup
                  + behavior + a11y; no api/, no stores/, no router
                  knowledge beyond a RouteLocationRaw prop)
T3  composites    web/src/components/<domain>/   (know an entity:
                  fetch, route, domain copy; built FROM T2)
T4  views         web/src/views/                 (pages; compose T3/T2)
```

A tier imports only from tiers below it. `ui/` never imports from
`@/api`, `@/stores`, `@/views`, `@/router` or `@/components/<domain>`.

**What `ui/` may import (the L5 allowlist, review M4):** `vue`,
`naive-ui`, `@/lib/*`, `@/styles/*`, other `@/components/ui/*`, and from
`vue-router` **only** the `RouterLink` component and the
`RouteLocationRaw` type (for `action="link"`). Root-level
`@/components/*.vue` files are a transitional T2 shelf: `ui/` may
import the §2.4 generics that S7 will relocate, and **`TorIcon` is the
one glyph source** (`TorEntityId`'s glyph, `TorCopyButton`'s check,
the pill's ×). `ui/` never imports a root component outside the §2.4
list (`ToastStack`, `TestRunCard`, `FilterHelpDialog` and the like are
app or domain code). After S7 the shelf is empty and the rule
collapses to "ui/ imports ui/".

**Router binding without router knowledge.** `ui/layers.ts` exposes a
router-free API (`closeTopForTraversal(): boolean`, `closeTransient()`,
`isSettling()`). `composables/useLayerRouter.ts` (T3, S2) binds it to
the router through `installLayers(router)`, which `main.ts` calls once
after `createRouter`. TorPopover's "closes on route change" goes
through that binding, so no `ui/` file imports the router.

**Decision rule, T1 vs T2.** If the pattern is "a native element that
must look a certain way" (a button, a selected row, a mono span), it
is a `.tor-*` class in `base.css` with a law test. If it owns **markup
structure, behavior, or a11y wiring** (a popover, a copy button with
feedback, a meta line that drops separators), it is a `ui/` component.
The `.tor-*` law layer is not replaced. It is the styling floor the
primitives are built on.

**Extraction threshold (impeccable extract law).** A primitive exists
only when the same intent appears **3 or more times**. Everything in
§2.3 clears that bar with evidence from §1. Things that do not
(section headers, tables, sortable headers) wait for a third real use.

### 2.2 Naming

- `ui/` primitives carry the `Tor` prefix (continuity with `TorIcon`,
  `TorFilter`, `TorMarkdown`; it also keeps them unambiguous next to
  Naive's `N*` and Allure's names in templates).
- T3 composites are named by their domain and carry no prefix
  (`DefectCard`, `RunCard`).
- CSS: primitives use their own scoped classes prefixed `tor-<name>-`
  (`tor-eid`, `tor-pop`), never a bare `tor-` class that collides with
  the T1 layer.

### 2.3 What becomes a primitive NOW

| Primitive / lib | Replaces (evidence) | Tier |
|---|---|---|
| `lib/entityId.ts` (one formatter + kind registry) | the 6 formatters + 3 private copies (§1.1) | lib |
| `ui/TorEntityId.vue` | ~45 id render sites, 10 class names (§1.1) | T2 |
| `ui/TorPopover.vue` | 18 hand-rolled popovers + DefectTooltip's engine (§1.2) | T2 |
| `lib/clipboard.ts` + `ui/TorCopyButton.vue` | 11 direct clipboard calls (§1.3) | lib + T2 |
| `lib/stateTones.ts` + one status label map in `statusPalette.ts` | 3 defect tone maps, 2 status label maps, 6 dead hex fallbacks (§1.4) | T0/lib |
| `ui/TorLoadMore.vue` | 20 pager footers (§1.5) | T2 |
| `ui/TorMetaLine.vue` | the "·" lines, the dangling-separator bug (§1.6) | T2 |
| `.tor-empty-note` (base.css) + `EMPTY_VALUE` in `lib/format.ts` | 68 inline empties, 17 loading texts, 31 null marks (§1.7) | T1 + lib |
| `components/entity/` (EntityCard frame + per-kind cards + `useEntityFetch`) | `DefectTooltip.vue`, generalized (§3.5) | T3 |

**The `lib/clipboard.ts` contract** (review M3d; the fix round adds
the anchor). `copyText(text, anchor?)` tries
`navigator.clipboard.writeText` when `window.isSecureContext` is
true. Otherwise it falls back to a hidden `<textarea>` plus
`document.execCommand('copy')`. The textarea mounts **inside the
active layer**: the `anchor` element's `closest('[data-tor-layer]')`
first — Safari and Firefox do not focus a clicked `<button>`, so
`document.activeElement` stays `body` while the button sits in the
open dialog; the anchor, not the focus, knows the layer — then
`document.activeElement?.closest('[data-tor-layer]')`, else
`document.body`. That is a DOM convention rather than an import,
so `lib/` stays below `ui/`. A textarea appended to `body` while a
dialog is open would sit in an `inert` subtree, and `select()` fails
there. The MyTokens scenario (copy a freshly minted token inside its
dialog over plain http) is exactly that case. After the copy the
helper removes the textarea and restores focus and the selection to
where they were. It resolves `true` or `false`, and the caller
(`TorCopyButton`) announces the result, passing itself as the anchor.

### 2.4 What moves to `ui/` LATER (the relocation slice)

These existing generics are already shared and correct. They move
into `ui/` with the `Tor` prefix in one mechanical slice
(`git mv` + import rewrite, no behavior change) when no other web lane
is open, because the import rewrite touches many files:
`EmptyState → TorEmptyState`, `ErrorState → TorErrorState`,
`ResourceState → TorResourceState`, `LoadingSkeleton → TorSkeleton`,
`StatusChip → TorStatusChip`, `StatusLabel → TorStatusLabel`,
`report/StatusLetter → TorStatusLetter`,
`report/SplitDivider → TorSplitDivider`,
`report/CollapsibleSection → TorCollapsible`, `CounterBar →
TorCounterBar`, `DetailSheet → TorDetailSheet`, `TorIcon` (moves, name
kept). `ToolbarMore` moves after its popover migration.

Domain-bound ones stay where they are: `DefectStatusGlyph` (knows
defect states) is **added** at `components/entity/DefectStatusGlyph.vue`
in S3 while the old `components/defects/DefectStatusGlyph.vue`
becomes a one-line re-export shim (the DetailSheet pattern) — the
import rewrites happen inside each zone (S4's defects files, S6's
report files, `SCALE`'s tree files when they hand over), and S7
deletes the shim — rewiring first any importer that still points at
it (round-3 review: if `add-web-scale` ends owner-paused,
`TreeNodeRow.vue` stays `SCALE`'s for good and still imports the old
path; S7 owns `web/**`, so it rewires the stragglers itself, then
deletes) — so the phase-C move never edits a phase-E file
(round-2 review); `NavBadge`, `ThemeToggle`, `ToastStack`,
`RefreshStaleNote` stay app-shell.

### 2.5 Relationship to the third-party libraries

- **Allure parity (rule 8)** governs report/tree/icon/hierarchy
  surfaces. None of the new primitives re-invents an Allure
  web-component. Allure's `Tooltip`/`TooltipWrapper` is a Preact
  hover-text tooltip that takes Preact `VNode` children. It cannot
  wrap Vue slot content and has no interactive-dialog behavior, so
  the entity card is **different behavior** and licensed as custom
  under rule 8. Allure-owned surfaces inside the embedded viewer are
  untouched.
- **Naive UI** is the popover *engine*. `TorPopover` is a thin
  wrapper over `NPopover`, which is already a dependency, already
  themed through `NConfigProvider` (`App.vue:547`), and already
  handles positioning, flip, teleport and click-outside. The wrapper
  adds what Naive leaves to the caller: dialog semantics, Esc and
  focus return, one-open-at-a-time, the touch rule, reduced motion.
  **No new dependency** (no direct `@floating-ui/dom`), and
  `web/package.json` stays untouched.

---

## 3. The flagship: `TorEntityId`

### 3.1 The formatter: `lib/entityId.ts`

One registry, one algorithm:

```ts
export type EntityKind =
  | 'run' | 'result' | 'defect' | 'suggestion' | 'case' | 'caseRevision' | 'link'

export const ENTITY: Record<EntityKind, {
  wire: string | null   // wire prefix: 'run_', 'res_', 'dfc_', 'sug_', 'crev_', 'lnk_'; null for case (c-hash24)
  display: string       // 'RUN', 'RES', 'DFC', 'SUG', 'CREV', 'LNK', 'CASE'
  noun: string          // 'Test run', 'Test result', 'Defect', 'Suggestion', 'Revision', 'Link', 'Test case'
}>

/** display short form: DISPLAY-<last 7 of body>, uppercase; passthrough when
 *  the id is not of this kind or the body is shorter than 7 */
export function shortId(kind: EntityKind, id: string | null | undefined): string
/** true when shortId produced a real short form (not a passthrough) */
export function isEntityId(kind: EntityKind, id: string | null | undefined): boolean
/** wire-prefix inference for refs whose kind is unknown (markdown refs);
 *  never infers 'case' (no wire prefix) */
export function kindOf(id: string): EntityKind | null
```

- The law stays exactly as AGENTS.md rule 9 states it: entity prefix
  + last 7, uppercase, full id in `title`. Front cuts are impossible
  through this API.
- `shortRunId`, `shortDefectId`, `shortCaseId`, `shortSuggestionId`,
  `shortCaseRevisionId` and `shortLinkId` become one-line re-exports
  in slice 1 (callers keep compiling), then are deleted in slice 7.
  `runNameTail` moves to `lib/format.ts`.
- Text-only contexts (toasts, confirmation sentences, chart axis
  labels, aria-labels, `<option>` labels) call `shortId()`. DOM
  contexts render `<TorEntityId>`. That is the whole rule.
- `RES-` for results is new (owner call 11.1). Today result ids are
  either front-cut or shown raw.
- **Sessions and tokens are not entity kinds** (review should-fix). They
  are credentials, not things readers cite in tickets. Nobody links to
  them, there is no card, and the registry stays the seven citable
  kinds. `MySessions` and `MyTokens` stop showing any id: a session
  reads as device · last seen, and a token reads as its name · created.
  The front cut at `MySessions.vue:179,197` is removed rather than
  formatted (S6b).

### 3.2 The component API

```vue
<TorEntityId kind="run" :id="row.testrunId" />
<TorEntityId kind="defect" :id="d.id" :state="d.state" action="card" :project="project" glyph />
<TorEntityId kind="run" :id="r.id" action="link" :to="runRoute" />
<TorEntityId kind="result" :id="o.resultId" action="copy" />
```

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `kind` | `EntityKind` | required | picks prefix, noun, glyph, card |
| `id` | `string` | required | the FULL wire id |
| `action` | `'none' \| 'link' \| 'card' \| 'copy'` | `'none'` | what activation does; exactly one |
| `to` | `RouteLocationRaw` | none | required when `action="link"` |
| `project` | `string` | none | required when `action="card"` (the card fetches) |
| `state` | `string` | none | wire state hint that tones the glyph before the card's fetch lands (defect states, run verdicts) |
| `glyph` | `boolean` | `false` | leading entity icon (bug for defect, play-circle for run, …) |
| `variant` | `'text' \| 'chip'` | `'text'` | `text`: inline in sentences and meta lines; `chip`: bordered badge for rows and headers |

**One action, not booleans.** A primary activation can do one thing.
"Link and card" or "card and copy" on the same element is ambiguous on
touch, where there is no hover to tell them apart. So the card
**contains** the other actions (Copy id, Open in …). That is
DefectTooltip's proven model, now for every kind.

### 3.3 Rendering (identical everywhere)

- Text: `shortId(kind, id)`, `.tor-mono .tor-nums`, `white-space:
  nowrap`, **never truncated or ellipsized** (an id with an ellipsis
  is a broken id). Size `--tor-text-min` (12px, the content floor;
  an id is content because readers cite it). `color:
  --color-text-secondary`.
- `title`: always the full id. For an interactive element the title
  reads `${noun} ${id}` plus the action hint ("click for details",
  "click to copy").
- `variant="chip"`: 18px visual height, `--tor-radius-control`, 1px
  `--color-border-subtle`, `--color-bg-primary`, padding 0 5px, gap 3px
  (DefectTooltip's badge geometry, now canonical). When interactive, a
  `::before` inset of -3px gives a **24px hit area** (WCAG 2.2 target
  size) without growing the row.
- Glyph: 12px, `aria-hidden`. Its tone comes from
  `stateTones[kind][state]` (`lib/stateTones.ts`), the one tone map,
  paired with text, never color alone.
- Passthrough: when `isEntityId` is false (a foreign or malformed id)
  the component renders the raw string as plain mono text, **no chip,
  no card, no copy-as-badge**, and warns in dev. The "never a fake
  badge" law from the identity libs carries over.
- States for interactive ids: hover and focus-visible (`border-strong`
  + `--color-control-bg-hover`; text mode gets an underline on hover),
  focus ring the global `--tor-focus-width`/`--tor-focus-offset`
  outline (1px, offset 2px), active
  (`--color-control-bg-active`), expanded (`aria-expanded`, the
  hover style held while the card is open).

### 3.4 Interaction, keyboard and aria

| `action` | Element | Pointer (hover-capable) | Touch | Keyboard | aria |
|---|---|---|---|---|---|
| `none` | `<span>` | none | none | not focusable | text only; `title` = full id |
| `link` | `<RouterLink>` | click navigates | tap navigates | Tab, Enter | link text = short id, `title` = `${noun} ${id}` |
| `copy` | `<button>` | click copies | tap copies | Enter/Space | `aria-label="Copy ${noun} id ${short}"`; result announced via a polite live region ("Copied" / "Copy failed") |
| `card` | `<button>` | hover previews after 300ms, leave closes after 150ms unless the pointer is in the card; click pins | tap opens, tap outside closes | Enter/Space/ArrowDown open and move focus into the card; Esc closes and returns focus | `aria-haspopup="dialog"`, `aria-expanded`, `aria-controls`; card is `role="dialog"` `aria-labelledby` its title |

- **Hover preview is non-modal.** It does not take focus. Clicking
  turns it into a pinned dialog with focus inside. **The hover check is
  per event, not per device** (review should-fix): the preview starts
  only on a `pointerenter` whose `pointerType === 'mouse'` (pen and
  touch never preview). A hybrid laptop with a touchscreen previews
  for the trackpad and pins on tap. The `(hover: hover)` media query is
  not used, because it describes the primary pointer, not the one in
  use.
- **One open per level: siblings replace, children nest** (review
  should-fix). The stack (§7.3) knows each popover's parent layer.
  Opening a popover closes any open **sibling** (a popover with the
  same parent: the card on the next id in a list, a second menu in a
  toolbar). A popover opened **from inside** an open layer (a menu
  inside a card, a picker inside a dialog) nests above it, and the
  parent stays open. Closing a parent closes its children first.
- **No nesting in a link.** `action="card"` and `action="copy"` are
  buttons and are invalid inside an `<a>` or a row that is itself a
  link. In such rows the id is `action="none"` (the row navigates).
  STYLEGUIDE.md states this, and the component warns in dev when its
  root has an `a` ancestor. Inside a clickable non-link row, the
  button stops click propagation.
- Motion: opacity fade at `--tor-motion-fast` (120ms)
  `--tor-ease-out`, no transform, none under
  `prefers-reduced-motion`.

### 3.5 Cards: per-entity components behind one frame

The owner: "Tooltip of course depends on ULID type, each tooltip it
self might come from another component."

```text
components/entity/
  EntityCard.vue        the FRAME: header (glyph + short id + TorCopyButton),
                        body slot, footer "Open in <place>" link; owns the
                        loading skeleton, the failed state, the width
  useEntityFetch.ts     (kind, id, project) → { data, loading, error };
                        seq-guarded, LRU cache of 50 entries for 60s so a
                        hover sweep down a list does not refetch
  cards/DefectCard.vue      state pill, title, occurrences · category   (DefectTooltip's body)
  cards/RunCard.vue         title, verdict TorStatusChip, CounterBar compact, started relTime
  cards/CaseCard.vue        full name, last status, owner, flaky/muted marks
  cards/SuggestionCard.vue  sample message, candidate defect (a nested TorEntityId action="none")
  cards/LinkCard.vue        url host, tracker state, added by · when
  registry.ts           kind → () => import('./cards/XCard.vue') (lazy; a page
                        that never opens a card never loads card code)
  DefectStatusGlyph.vue added here in S3 (it knows defect states). The old
                        components/defects/DefectStatusGlyph.vue becomes a
                        re-export shim (the DetailSheet pattern): S4 rewires
                        the defects-zone imports, S6 and SCALE rewire theirs
                        (ResultDefectsTab, TreeNodeRow), and S7 deletes the
                        shim — the move never edits another zone's open file
```

- **The card contract:** a card receives `{ id, project, data }` and
  renders body content plus `route` (where "Open" goes). It never
  positions itself, never fetches outside `useEntityFetch`, and never
  handles Esc or focus. The frame and `TorPopover` own all of that.
  Adding a kind means one card file plus one registry line.
- Kinds with no card yet (`result`, `caseRevision`) reject
  `action="card"` (type-level: the registry type is the allowed set)
  and fall back to `copy`.
- Width: `min(340px, 100vw - 16px)` via `--tor-card-w: 340px`, a new
  T0 token (the 340 now hard-coded in DefectTooltip).
- Failed fetch: "`<Noun>` unavailable (pruned or hidden)" + the short
  id + Copy id. No Open link, because the target would 404.
- Cards are T3 (they call the API), which is why `TorEntityId` (T2)
  receives the card through an injected resolver: `entity/registry.ts`
  is provided at app root (`app.provide(ENTITY_CARDS, registry)`), so
  `ui/` never imports `components/entity/`. Without a provider
  (styleguide fixtures, unit tests) the card falls back to `copy`.

### 3.6 `TorPopover` (the engine under the card and the 18 sites)

```vue
<TorPopover v-model:open="open" trigger="click" placement="bottom-start" label="Defect details">
  <template #trigger="{ props }"><button v-bind="props">…</button></template>
  …content…
</TorPopover>
```

- Wraps `NPopover` (`trigger="manual"`, `:show` controlled), so
  positioning, flip and viewport clamp are Naive's. The **teleport
  target is ours**: EVERY popover renders in its own non-modal layer
  container (§7.3 M3a, as amended by the S2 opus review's fix round).
  A popover opened inside another layer (a dialog, another popover) is
  that layer's child for the sibling/parent rules, but its panel still
  lives in its own container — which the inert rule already exempts (a
  non-modal container above the top modal is never inert), so it is
  reachable and inside the layer's scope by parent linkage. The
  original "teleport into the parent layer's container" wording is
  RETIRED: it left the popover's own registered container empty, and
  everything the stack keys on containers — the outside-pointerdown
  check, focus-on-close, `layerOf` — read the empty container (a
  pointerdown inside the panel closed it; a third nesting level
  mis-parented and sibling-closed the middle; Esc dropped focus to
  `<body>`).
- **Naive's own motion is off** (review should-fix): `NPopover`,
  `NModal` and `NDrawer` are rendered with `:animated="false"` inside
  every wrapper, and the wrapper animates its own content with the
  `tor-pop` / `tor-fade` / `tor-rise` presets, so all motion is
  token-driven and the reduced-motion block covers it. The Naive theme
  overrides do not tune Naive durations, because none run.
- Adds: `trigger: 'click' | 'hover-click' | 'manual'`; `role="dialog"`
  or `role="menu"` (prop `kind: 'dialog' | 'menu' | 'listbox'`);
  trigger props (`aria-expanded`, `aria-haspopup`, `aria-controls`)
  through the slot; Esc closes and returns focus to the trigger;
  outside `pointerdown` closes (one document listener for the whole
  app, registered only while a popover is open, fixing the 3N leak);
  siblings replace and children nest (§3.4); closes on route change;
  fade only, none under reduced motion.
- **Resize rule** (review should-fix): a popover closes on a
  **width** change of `window.visualViewport` (orientation, a desktop
  window resize), and repositions without closing on a height-only
  change. On mobile the soft keyboard and the collapsing URL bar change
  only the height, and closing a picker because its own input focused
  the keyboard is a bug. Pinch zoom (`visualViewport.scale` changes)
  repositions too.
- Menu/listbox keyboard (arrow roving) is **not** in the primitive.
  The filter pickers keep their own roving (fix-filter-unification
  geometry law); they adopt only TorPopover's open/close/outside/Esc
  core.

### 3.7 Migration path for the id sites

Every site maps to one of four rewrites:

1. `<span class="x-id tor-mono" :title="id">{{ shortXId(id) }}</span>`
   → `<TorEntityId kind="x" :id="id" />` (delete the local class).
2. Router-link around a short id (`RunsGroupHeader.vue:166`,
   `MilestonesTable.vue:742`, `CompareModeView.vue:1409`) →
   `action="link" :to="…"` with a **named route**.
3. Front cut or raw id (§1.1 lists) → `TorEntityId` in DOM,
   `shortId()` in strings. Name fallbacks become
   `name || shortId(kind, id)`.
4. `DefectTooltip` (`ComposedResultDetail.vue:2076`) →
   `<TorEntityId kind="defect" :id :state action="card" variant="chip"
   glyph :project />`, then `DefectTooltip.vue` is deleted.
   `data-testid="defect-badge-*"` and `defect-tooltip*` are kept by
   the new component for kind=defect, so journeys keep passing (the
   testid scheme becomes `entity-id-<kind>-<id>` with the defect
   aliases kept until slice 7).

Which surfaces get `action="card"` (decided): the defect id in a
result's history and defects tab; the run id in defect run rows
(`RunsRow`, `CaseRunGroups`) and the compare base picker; the
suggestion lineage ids (`SuggestionOverview.vue:156,166`). Everything
inside an already-navigating row stays `none`. Link ids
(`LinksTab`, `CaseLinksTab`) get `copy`.

---

## 4. The style guide

### 4.1 Where it lives: both, with distinct jobs

1. **`web/STYLEGUIDE.md`** (the normative text, in the repo next to
   the code it governs): the tier model, the decision rules
   (T1 vs T2, the 3-use threshold), one section per primitive (when
   to use it, when not, the API table, do/don't pairs), the patterns
   (§4.2) and the laws (copy, motion, a11y floors), plus the visual language (§5) and the motion system (§6) of this document, carried over verbatim. Root `DESIGN.md`
   stays the token and visual truth and gains a short "Components"
   section that points here. Neither copies the other. The navigation and presentation laws (§7)
are a STYLEGUIDE.md chapter of their own (the three verbs, the URL
law, the ladder with its contract table, zen).
2. **A living route, `/_styleguide`** (`views/StyleguideView.vue`):
   every `ui/` primitive in every state (default, hover, focus,
   active, disabled, loading, error, empty, passthrough), rendered
   from **pure fixtures** (no API, no store), with three toggles:
   theme (light/dark), `.tor-type-v1` scope (the report parity
   scale), and a 390px frame (the mobile class). It ships in the
   release build as a lazy chunk, unlinked from nav, `<meta name="robots" content="noindex">`, never in any sitemap (the owner: not found/indexed) (owner call 11.2).
   Why a route and not Storybook: zero new toolchain, it runs in the
   real app shell with the real tokens, theme switch and Naive
   provider, and the journey suite can screenshot it.

**The fixture strategy** (review should-fix). Every primitive has a
section file, `views/styleguide/sections/<Name>.vue`, which
`StyleguideView` collects with `import.meta.glob`. A new primitive
therefore adds a file and never edits a shared one, which keeps the
parallel lanes disjoint (`zones.md`). The fixture data lives in
`views/styleguide/fixtures.ts` as plain frozen objects: ULIDs that
follow the wire format, one of each state, long names and empty
values. Sections may import `ui/`, `lib/` and the fixtures, and
nothing from `@/api` or `@/stores` (an L9 sub-scan). Entity cards are
shown through a **fixture registry**: `StyleguideView` provides
`ENTITY_CARDS` with card components fed by a stub `useEntityFetch`
that resolves fixtures, with latency and failure toggles to show the
loading and failed states. Time is fixed through `relTime`'s injectable
`now`, so the visual baselines are deterministic. The styleguide's
own state — the open section, the theme, the parity scope, the
390px frame — is URL query (`?s=`, `?sg-theme=`, `?sg-scale=`,
`?sg-frame=`), written by spreading `route.query` (never a bare
query object): styleguide deep links are shareable, the visual
suite is deterministic without setup clicks, and S-N's flags
journey has replace-on-step writers it owns (§7.6). The written chapters
follow the same split. `web/STYLEGUIDE.md` is the index and the law
chapters (S2 owns it), and each primitive has its own chapter at
`web/styleguide/<Name>.md`.

The docs site (`docs-site/`) does **not** carry the style guide. It is
for operators and users. Contributors read `web/STYLEGUIDE.md`. The
docs site **does** get the user-visible features this change adds
(review M7, rule 6): one how-to page,
`docs-site/docs/guides/web-navigation.md` ("Moving around the web UI"),
with a nav entry in `docs-site/sidebars.ts`, which is the guides list
the docs build reads. It covers zen (button, `f`, the exit pill,
`&tv=1`), the keyboard (`?`, `/`, `g` sequences), shareable fullscreen
links (`?fs=`), what Back and Esc close, the entity ids including the
new `RES-` and how to copy them, the "N new · Show" pill, and the
chrome flags (`?embed=1` and the report's `?nav=0` for iframes, with
the board's `?nav=0` as a zen alias). S-N writes the page, S-L adds the
pill section, and S6b updates `dashboards.md` for `?zen=1`.

### 4.2 What it documents

- **Tokens:** a generated table of `--tor-*` and the `--color-*`
  roles we use (link to DESIGN.md for rationale; the values are
  never retyped).
- **Primitives:** §2.3 plus the relocated generics (§2.4).
- **Patterns** (compositions, not components): the page state ladder
  (`TorResourceState` > `TorErrorState` > `TorSkeleton` >
  `TorEmptyState` > `.tor-empty-note`; which one when), the list row
  (`.tor-row-on`, row-as-link with `action="none"` ids), the inline
  confirmation (`DismissSuggestionAsk` shape, never
  `window.confirm`), the pager (`TorLoadMore`), the fact line
  (`TorMetaLine`), the split (`TorSplitDivider`).
- **Copy laws:** no em dashes in UI copy, **except `EMPTY_VALUE`**: the
  one `—` data mark for an absent value, rendered only through
  `lib/format.ts`, with the screen-reader word "none". It is a glyph in a
  cell, not punctuation in prose, and L6 keeps it in one file. "Test run"
  / "Test case" (the vocabulary law: no synonyms for a testrun).
  **Casing rule:** sentence case for every label, button, heading, tab,
  menu item and toast ("Load more", "Copy id", "Open in Defects").
  Capitals appear only for proper nouns and product names (Testorama,
  Allure, Jira), for entity display prefixes (`RUN-`, `DFC-`), and for
  the `.tor-eyebrow` style, which uppercases through CSS
  (`text-transform`), never in the source string. Lowercase-only labels
  ("load more", "copied") are a violation. The ellipsis character `…`, never
  `...`; loading reads "Loading…"; errors say what happened and what
  to do next (`errorText`); counts use `.tor-nums` +
  `toLocaleString()`; times use `relTime` with the absolute time in
  `title`; ids use `TorEntityId`/`shortId`, nothing else; facts join
  through `TorMetaLine`, never a typed "·".
- **Motion:** 120/200/320ms, ease-out-quart, opacity and transform
  only, reduced motion means no animation; hover preview 300ms
  in / 150ms out.
- **A11y floors:** 12px text floor (`--tor-text-min`; the 11px
  auxiliary licence stays scoped to `.tor-type-v1`); 24px interactive
  hit area on fine pointers (32 controls, 28 quick chips, 24 via inset
  for 18px chips); **44px on coarse pointers** (review should-fix):
  under `@media (pointer: coarse)` every interactive target reaches
  44×44px through the same `::before` inset technique, so the visual
  geometry does not change. Where neighbours would overlap (an id chip
  inside a dense 34px row), the inset clamps at the neighbour, the
  control gets at least 44px of width, and its vertical extent is the
  full row. The component test asserts the computed hit box under
  coarse-pointer emulation. Focus ring everywhere;
  status never by color alone; every hover affordance has a tap and a
  keyboard equivalent; breakpoints 640 and 1023 only.
- **Out of scope:** i18n and RTL (review should-fix). The UI is
  English-only and LTR. Primitives use logical properties
  (`margin-inline-start`, `inset-inline-end`) where it costs nothing,
  but no string extraction or mirroring is specified or tested here.

### 4.3 How it stays true: the law gate with a ratchet

One new vitest source-scan, `web/tests/designSystemLaw.spec.ts`, in
the established `buttonLaw.spec.ts`/`scrollLaw.spec.ts` pattern. It
runs inside `just check` and `just check committed-full`. Vitest
rather than new ESLint rules, because the house's structural laws
already live there and a scan needs no plugin code. The two existing
ESLint rules stay.

| Law | Scan |
|---|---|
| L1 id format lives in one file | no `(RUN\|DFC\|CASE\|SUG\|LNK\|CREV\|RES)-\$\{` template outside `lib/entityId.ts` |
| L2 no front cuts | a `.slice(0,` / `.substring(0,` / `.substr(0,` whose **receiver is id-like**: the identifier directly before the call, with an optional `?`/`!` marker (optional chaining or a TypeScript non-null assertion — `s.defectId!.slice(0, 10)` is live at `SuggestionOverview.vue:69` and also passed the round-1 regex) before or after an optional `.value` (a Vue ref unwrap), is `id`, `ids`, or ends in `Id` / `_id` / `Ids` (regex on the receiver token: `\b(?:id\|ids\|\w+Id\|\w+_id\|\w+Ids)[?!]?(?:(?:\.value)[?!]?)?\.(?:slice\|substring\|substr)\(\s*0\s*,`), **or** the receiver is a parenthesized short-circuit whose left operand is such an identifier — with an optional dotted object path before it whose segments may end in optional chaining (`(row?.caseId \|\| '').slice(0, 8)`; the path grammar is `(?:\w+\??\.)*`, verified in node — round-3 review), and only when the short-circuit is actually sliced (`(suggestion.defectId \|\| '').slice(0, 10)`, live at `DefectView.vue:1469`; regex: `\(\s*(?:\w+\??\.)*(?:id\|ids\|\w+Id\|\w+_id\|\w+Ids)[?!]?(?:(?:\.value)[?!]?)?\s*(?:\|\|\|\?\?)\s*['"]{2}\s*\)\s*\.(?:slice\|substring\|substr)\(\s*0\s*,`), in `.vue`/`.ts` outside `lib/entityId.ts` |
| L3 one clipboard | no `navigator.clipboard` and no `execCommand('copy'` outside `lib/clipboard.ts` |
| L4 one outside-click engine | no `(document\|window).addEventListener('(click\|pointerdown\|mousedown\|touchstart)'` outside `ui/` |
| L5 tiers | `ui/**` imports only from the §2.1 allowlist: `vue`, `naive-ui`, `vue-router` (named `RouterLink` and type `RouteLocationRaw` only), `@/lib/*`, `@/styles/*`, `@/components/ui/*`, and the §2.4 root generics (with `TorIcon` for glyphs); nothing from `@/api`, `@/stores`, `@/views`, `@/router`, `@/components/<subdir>/` |
| L6 one null mark | no `'—'` literal outside `lib/format.ts` |
| L7 one tone map | no `--tor-status-unstable-text, #` fallbacks; defect state tones only in `lib/stateTones.ts` |
| L8 breakpoints | `@media (max-width: N)` only with 640 or 1023 |
| L9 inventory complete | every `ui/<Name>.vue` has `views/styleguide/sections/<Name>.vue` AND `web/styleguide/<Name>.md`, and `web/STYLEGUIDE.md` links that chapter; section files import nothing from `@/api` or `@/stores` |
| L10 motion through tokens | no raw `cubic-bezier(` and no raw `\d+m?s` in `transition`/`animation` outside `tokens.css`/`base.css` |
| L11 no layout animation | no `transition`/`transition-property`/`animation` naming `all\|width\|height\|max-height\|top\|left\|right\|bottom\|inset\|margin\|padding\|grid-template`, and no bare `transition: <duration>` (it means `all`). `all` is banned because it silently animates layout properties added later (review should-fix) |
| L12 one keyframe set | no `@keyframes` outside `base.css` (the shared set, §6.5) |
| L13 type ladder | no `font-weight` other than 400/500/600; no `letter-spacing` other than the tracking tokens or `0` |
| L14 one focus ring | no `outline`/`outline-offset`/`box-shadow` declared inside a `:focus-visible` or `:focus` rule outside `base.css`, and no `box-shadow` on a `.tor-row-on` selector outside `base.css` (the global outline is the ring; the inset ring composes through `--tor-ring`, §5.1) |
| L15 one Esc/key owner | no `window`/`document` `addEventListener('keydown'` outside `ui/layers.ts` and `ui/keys.ts` |
| L16 one modal engine | no `<NModal` / `<NDrawer` outside `ui/` (TorDialog, TorSheet, TorFullscreen wrap them) |
| L17 one containment | no `useFocusTrap` import; no `role="dialog"` outside `ui/` and `components/entity/` |
| L18 no native dialogs | no `window.confirm` / `alert(` / `prompt(` |
| L19 open state declared | every `<TorSheet>` / `<TorFullscreen>` usage binds `url-key` or `route-bound`; every `<TorDialog>` is transient by type |
| L20 one chrome-off spelling | no `nav: '0'` / `full: '1'` / `zen: '1'` query writes outside `lib/chromeFlags.ts` (the flag builder; `lib/nav.ts` stays the primary-nav item list it is today); zen read and written only through `useZen()` |

**The ratchet:** each law has a `KNOWN` allowlist (file paths) seeded
with today's violators. The test fails when a file **not** on the
list violates (no new drift from day one) and also when a listed file
**no longer** violates (it must leave the list, so the list only
shrinks). Migration lanes delete entries. Slice 7 asserts every list
is empty. This lets the gate land in slice 2, before the migration.

- **Where the lists live:** one JSON file per owning slice,
  `web/tests/designLaw/known/<slice>.json`
  (`{ "L2": ["path", …], …, "waivers": { "L2": <n>, … } }`).
  The seed puts each violator in the file of the phase-E bucket that
  owns it (`zones.md`), so four parallel zone lanes each edit only
  their own list file and never collide on the spec file. Foundation
  slices that own law-gated files get **one file each**, not a shared
  one (round-3 review: a single `foundation.json` sits inside
  `web/tests/designLaw/**`, S2's zone, so any S3/S-N/S-L waiver would
  fail the zone check — re-creating exactly the per-zone collision
  the split lists exist to prevent): `known/S3.json` (the card mode's
  files, e.g. today's `DefectTooltip.vue` L7 tone-map restatement),
  `known/S-N.json` (the dialog, sheet, fullscreen, zen and key
  layers), `known/S-L.json` (the pill, dot and toast pipeline files).
  S2 seeds each with whatever violators that slice's own files carry
  today (else empty), and **each file is listed in its own slice's
  zone block** in `zones.md` — a foundation lane's waiver is a
  one-number diff in its own file, exactly as for a zone lane. No
  waiver count ever lives in `designSystemLaw.spec.ts`.
- **The waiver (review M5).** A scan can hit a legitimate line: a hash
  prefix shown as a commit-style short SHA, a ULID timestamp prefix
  used for sorting rather than display, a keyframe that has to live
  next to a third-party override. Such a line carries an inline
  comment on the same or the previous line,
  `design-law-ok L<n>: <reason of at least 12 chars>` (in `//`, `/* */`
  or `<!-- -->`). A waiver without a reason fails. The exact count
  lives in the **owning zone's own file** (round-2 review):
  `known/<slice>.json` carries a `"waivers": { "L2": <n>, … }` key,
  and the test sums the per-zone counts per law and fails when a
  law's real count differs from the summed total in either
  direction — the S2-only `designSystemLaw.spec.ts` holds **no**
  `WAIVERS` map, because every phase-E lane would have to edit it,
  which is exactly the collision the per-zone lists exist to prevent.
  A zone lane that adds a waiver therefore makes a visible
  one-number diff in **its own** file, which the code review sees and
  must accept, and removing one forces the number down. Waivers are
  not list entries, so "every list empty at S7" is a real, meetable
  assertion, and the summed waiver totals are reported in the S7
  closeout (the target is single digits, each with its reason).
- **Honesty of the scan.** L2 used to match any word ending in `id`
  (`valid`, `grid`, `paid`), so it would have flagged lines that can
  never be fixed. The receiver rule above matches only identifiers that
  name an id — including the `.value`-unwrapped, parenthesized
  `|| ''` / `?? ''` and `!`-asserted forms that passed the round-1
  regex (round-2 review) — and its unit test pins both sides: it flags
  `resultId.slice(0, 8)`, `row.caseId?.slice(0,10)`,
  `caseId.value.slice(0, 10)`,
  `(suggestion.defectId || '').slice(0, 10)`,
  `(row?.caseId || '').slice(0, 8)` (the optional-chaining path,
  round-3 review; the widened regex was proven against both sides in
  node before landing here) and
  `s.defectId!.slice(0, 10)` (live at `SuggestionOverview.vue:69`),
  and it passes
  `valid.slice(0, 3)` and `grid.slice(0, 2)`. What it cannot see is
  stated plainly (round-4 review): the grammar matches receiver
  **names**, not semantics, so a front cut inside a helper whose
  parameter is not id-like is invisible to it — live:
  `RunsRow.vue:130-131`'s `ridShort(rid)` = `rid.slice(0, 11)`, the
  `res_` prefix plus the first seven body chars (the timestamp
  part), rendered at `:425` with the full id only in `title`, which
  neither this scan nor the hand audit caught (round 4 found it by
  reading; it is cited in §1.1 and task 4, and S4 sweeps it). Every
  law gets the same two-sided fixture test
  (`designSystemLaw.fixtures.spec.ts`), so a scan that over- or
  under-matches fails before it gates anyone.

Plus visual evidence: a journey spec screenshots each `/_styleguide`
section in both themes and at 390px into `_work/` (the screenshot-pair
law), so primitive changes come with a reviewable before/after.

---

## 5. The visual language refresh

The owner's extension (2026-11-21, verbatim): "If you do that you can
also improve the design as well. Make it look modern, still simple,
but "cool". Also make sure animations are properly used."

**What "cool" means for Testorama (the ruling).** Testorama is an
**instrument**, not a SaaS dashboard: precise, quiet until something
changes, and exact about ids, counts and time. Its character comes
from three things it already owns, now pushed further: the **Plex
Sans + JetBrains Mono pairing** (the mono is the instrument's voice:
ids, durations, counts), **hairline precision** (1px edges, exact
geometry, no soft blobs), and **a few live moments** where the data
moves (a running testrun breathes, a changed count flashes, a chart
draws once). Evolution, not revolution: same tokens, same palette,
same layout. It gets sharper, flatter and more exact, with motion
only where something actually changed.

Scene sentences (DESIGN.md law), both kept: *light* is a QA lead
triaging failures at a desk in a bright office (the cool paper bench);
*dark* is an on-call engineer checking a red pipeline at night on a
laptop in a dim room (the instrument panel).

Scope: app chrome and Testorama's own surfaces. The **status palette,
the report parity scale (`.tor-type-v1`) and the embedded Allure
viewer are untouched** (rule 8). Report-surface changes ship with
ours-vs-awesome screenshot pairs.

### 5.1 Rulings

1. **Surfaces: flat panes, floating overlays.** Depth comes from
   the 4-step surface ramp plus a 1px border, **not** from shadow.
   Panes drop `--tor-shadow-sm` (DESIGN.md "panes lift with sm" is
   superseded). Shadows are reserved for things that **float above**
   the page: popovers, menus, toasts, sheets (`--tor-shadow-md` and
   `-overlay`). One reading rule results: if it has a shadow, it is
   on top and Esc closes it. Dark mode adds a 1px top highlight to
   raised surfaces (`--tor-edge-highlight: inset 0 1px 0 oklch(1 0 0
   / 0.04)`), the panel-edge look that makes dark read as layered
   without glow. Light `--color-bg-overlay: #ffffff` becomes a tinted
   near-white (`oklch(0.995 0.003 190)`) per the no-#fff law.
2. **Accent energy: teal is chrome, spring is "alive".** Teal keeps
   its role (nav active, links, focus in light, the one primary verb).
   **Spring** (the brand green) gets one licensed meaning: *live*
   (running testruns, the live dot, the dark focus ring). It never
   means "passed", so the status-vs-brand law holds. Accent stays at
   10% of the surface or less.
3. **Charts: thin, exact, quiet grid.** Lines at 1.5px, area fills at
   12% alpha, bars with a 2px top radius and a 1px gap between
   stacks, grid lines as dashed `--color-border-subtle` hairlines
   (y-axis only), no chart borders, axis labels at `--tor-text-min`
   mono for numbers. Status series use status hues only; others use
   the categorical ramp. Hover shows a 1px crosshair plus a tooltip in
   the EntityCard frame style (the same popover silhouette everywhere).
4. **Typography rhythm: a real weight ladder.** 400 body · 500 labels,
   controls, table headers · 600 titles and headings **only**. Today
   600 is used 201 times, so nothing stands out; the zone lanes demote
   non-heading 600s to 500. The faux `650` (3 uses; the weight is not
   loaded) is retired. Tracking tokens replace five ad-hoc values:
   `--tor-tracking-caps: 0.06em` (the uppercase eyebrow: 12px, 500,
   `text-muted`, replacing 0.04/0.05/0.08em), `--tor-tracking-tight:
   -0.015em` (sizes `-xl` and `-kpi`), `0` everywhere else. Mono
   (`.tor-mono`) is for ids, durations, hashes and code only; counts
   use Plex with tabular numerals (`.tor-nums`).
5. **Light/dark pair character.** Light: cool tinted canvas, near-white
   panes, ink text, hairline borders carry structure. Dark: deep
   teal-black canvas, panes lift by lightness plus the edge highlight,
   status fills keep the AA-measured night ramps. Both themes use the
   same geometry; only surfaces and ink change.
6. **Density: the data-table feel wins.** Lists and tables stay dense
   (34px rows, 14px cells), with hairline row separators and **no
   zebra stripes**; hover is a background change only. Air goes to
   page heads (24px title, 20px card rhythm) and empty states, never
   into rows.
7. **Micro-details.**
   - **Id chip silhouette (the flagship's signature):** the display
     prefix renders in `--color-text-muted`, the 7-char tail in
     `--color-text-primary`: <code>RUN-</code>**`STV7QT7`**. Same
     size, same mono, same hyphen. It still follows rule 9 exactly
     (prefix + last 7), and the distinguishing part reads first.
   - **Focus: the ring (candidate D — the 2026-11-22 redesign).**
     THE OWNER'S VERDICT, verbatim: *"Focus ring is not good. Too
     thick. Redesign this, veryfy visually."* The opux diagnosis:
     the shipped S1b halo — `box-shadow: 0 0 0 2px transparent,
     0 0 0 4px var(--color-focus-ring)` — NEVER rendered a gap: a
     transparent shadow layer cannot mask the layer beneath it, so a
     solid 4px band shipped. **Candidate D**: `outline: 1px solid
     var(--color-focus-ring); outline-offset: 2px` — one treatment
     for every interactive element, following the element's radius,
     instant, never animated, reading the geometry tokens
     `--tor-focus-width` / `--tor-focus-offset`. The halo moves to
     OUTLINE (the orchestrator-approved departure from the box-shadow
     composition): outline paints on a separate layer ABOVE every
     shadow, so no selection bar, elevation or scoped rule can cover
     or erase it.
     **The AA-not-AAA trade (recorded):** WCAG 2.4.13 (Focus
     Appearance, AAA) asks for a 2px focus indicator area — the 1px
     ring CONSCIOUSLY does not meet it (the owner's "too thick"
     verdict rules the 2px area out); 2.4.11 / 1.4.11 (Focus
     Visible / Non-text Contrast, AA) PASS with the measured
     focus-ring contrast ratios in both themes.
     **Composition with other box-shadows (survives).** `.tor-row-on`
     paints its selection bar as `--tor-row-mark`; the ONE composed
     `box-shadow: var(--tor-row-mark, 0 0 #0000), var(--tor-ring,
     0 0 #0000), var(--tor-elev, 0 0 #0000)` rule in `base.css`
     still paints row-mark + ring + elevation as layers. No component
     writes a focus `box-shadow`, a row-mark `box-shadow`, or any
     focus `outline` — the 2026-11-22 legacy sweep retired all 323
     scoped `2px solid var(--color-focus-ring)` outline rules (L14).
     **The inset variant.** An outer ring is clipped by an
     `overflow: auto` ancestor — every list row, tree node and tab in
     a scrolling strip. Those elements carry `.tor-ring-inset` (and
     `.tor-row-on` implies it): the global outline is OFF on them and
     `--tor-ring: inset 0 0 0 var(--tor-focus-width)` paints INSIDE
     the border box as a layer of the composed rule. The rule is
     simple: elements inside a scroller use the inset ring
     ("rows and tabs inset 1px"), free-standing controls take the
     outline halo. The shared row and tree classes carry it, so a
     zone lane does not choose per site.
     **forced-colors.** Shadows do not survive the forced palette:
     `:focus-visible` falls back to `outline: 2px solid Highlight;
     outline-offset: 2px`, and rows/inset carriers get the INSET
     fallback `outline: 2px solid Highlight; outline-offset: -2px` at
     0,3,0 — fixing the S1b high-contrast bug where selected rows
     showed NO focus indicator under forced colors.
   - **Chips and capsules:** one height family, 18 (id/meta chips) ·
     24 (filter tokens) · 28 (quick chips) · 32 (controls). Radius 6,
     pill only for status capsules, dots and toggles (unchanged law).
   - **Scrollbars:** the 8px thin bars stay (no invented scrollbar).
     The thumb is `--color-border-default` and goes to `-strong` on
     hover.
   - **Separators:** facts join with a mid-dot at `text-muted` with
     6px of space on each side (TorMetaLine owns it). Never a typed
     "·", never an em dash.

### 5.2 Before/after (component level, build against these)

| Component | Before (today) | After |
|---|---|---|
| **TorEntityId, text** | `RUN-STV7QT7` all in `text-secondary`, per-site class, sometimes no title | `RUN-` muted + `STV7QT7` primary, mono 12px, title = full id, identical on every surface |
| **TorEntityId, chip, card** | DefectTooltip badge only: 18px box, bug glyph, 340px popover with fade, focus outline per the global ring (1px / offset 2px) | same 18px silhouette (24px hit area), state-toned glyph, muted prefix; hover (fine pointer, 300ms) shows the card at 0.98 scale + 4px rise to 1/0 over 200ms; click pins it with focus inside; the card header repeats the id with a copy button; footer "Open in Defects →" (the arrow nudges 2px on hover) |
| **Copy feedback** | text swap "Copy"→"Copied" (2000ms) or toast or nothing; layout jumps when the label changes width | the icon crossfades to a check, a polite live region says "Copied", the label slot keeps its width (both labels stacked in one grid cell, opacity swap); reverts after 1600ms. No toast for copy, ever. |
| **Pane** | `--tor-shadow-sm` + border + radius 12 | border + radius 12, no shadow; dark adds the 1px top edge highlight |
| **Popover / menu** | 3 engines, fades of varying length, some with no motion | one TorPopover: enter 200ms opacity + scale 0.98→1 + translate 4px from the trigger side; exit 120ms opacity only; shadow-overlay; radius 8 |
| **List row** | hover band per site, selected `.tor-row-on`, some zebra | hover = `control-bg-hover` (120ms color), selected = `.tor-row-on` (unchanged), hairline separators, no zebra |
| **Pager (TorLoadMore)** | five copy variants, a text swap to "loading…" | a ghost button "Load more" + mono "120 of 4,812"; while loading the label stays and a 12px spinner fades in at the leading edge; errors read "Did not load. Retry" inline |
| **Live testrun dot** | `tor-live-dot` / `ldot-pulse` variants | one spring dot: a ring scales 1→2.2 while fading 0.5→0 over 1600ms, looping; reduced motion = a solid dot plus the word "running" |
| **Counter change** | `tor-counter-flash` in CounterBar only | any changed count (CounterBar, tab counts, nav badges) flashes its background `accent-bg-subtle`→transparent over 600ms, **once per change**, never on first paint |
| **Trend chart** | ECharts default animation (1000ms cubic) on every update | first render draws left to right over 600ms `quartOut`; updates morph in 200ms; no animation under reduced motion; dashed y-grid hairlines; 1.5px lines |
| **Eyebrow label** | 12px caps with 0.04/0.05/0.06/0.08em tracking, weights 500/600 | 12px · 500 · `--tor-tracking-caps` · `text-muted`, one class `.tor-eyebrow` |
| **Focus** | outline 2px, offset 1 or 2, sometimes none | one ring everywhere — outline 1px / offset 2px (rows and tabs inset 1px), instant |

---

## 6. The motion system

Principle (impeccable + DESIGN.md): **motion tells the user that
something changed, appeared, or moved, and where it went.** It is
never decoration, never makes a user wait, and never animates layout.

### 6.1 Tokens (T0, `tokens.css`)

| Token | Value | Use |
|---|---|---|
| `--tor-motion-instant` | 80ms | press feedback, the reduced-motion fade |
| `--tor-motion-fast` | 120ms (exists) | hover and state color, exits |
| `--tor-motion-base` | 200ms (exists) | reveals: popover, menu, tab panel, toast |
| `--tor-motion-slow` | 320ms (exists) | sheets, detail-pane entrance, FLIP reorder |
| `--tor-motion-draw` | 600ms | chart first draw, the counter flash |
| `--tor-motion-ambient` | 1600ms | the live pulse cycle, the skeleton shimmer |
| `--tor-ease-out` | `cubic-bezier(0.25, 1, 0.5, 1)` (exists, quart) | every entrance |
| `--tor-ease-in` | `cubic-bezier(0.5, 0, 0.75, 0)` | exits (shorter than the entrance: exit uses the next-faster duration) |
| `--tor-ease-move` | `cubic-bezier(0.16, 1, 0.3, 1)` (expo-out) | spatial moves: reorder, pane slide, splitter keyboard step |
| `--tor-shift` | 4px | entrance translate distance |
| `--tor-shift-pane` | 8px | detail-pane entrance distance |
| `--tor-scale-pop` | 0.98 | popover entrance scale |

**No springs with overshoot**, no bounce, no elastic (impeccable
ban). The "spring" feel the owner asked about is `--tor-ease-move`:
fast start, long settle, no overshoot. ECharts reads the same values
through `lib/echartsCore.ts` (canvas cannot resolve CSS vars):
`MOTION = { draw: 600, update: 200, easing: 'quarticOut' }`, zeroed
under reduced motion.

### 6.2 The tiers: where motion goes

| Tier | What | Motion |
|---|---|---|
| **Feedback** | hover, press, toggle, check, copy | color/background/border 120ms; press: scale 0.98 for 80ms on buttons ≥ 32px only; copy: icon crossfade 120ms |
| **Reveal** (enter/exit) | popover, menu, entity card, tab panel, toast, inline confirmation | enter 200ms opacity + `--tor-scale-pop` + `--tor-shift` from the trigger side; exit 120ms opacity only. Toast: rise 8px in, fade out |
| **Spatial continuity** | master-detail (list → detail pane), the split sheet on mobile, list reorder after a user sort or group change, expand/collapse | detail pane: content fades + slides `--tor-shift-pane` from the list side, 320ms move curve, keyed on the selected id; reorder: `<TransitionGroup name="tor-move">` (Vue FLIP, transform only), 320ms; expand/collapse: the **height snaps** and the revealed content fades + rises 4px (200ms). The two `max-height` transitions are retired |
| **Data** | chart first draw, a changed count, the live testrun, progress | draw 600ms once; flash 600ms once per change; live pulse ambient; progress bars animate `transform: scaleX` (never `width`) |
| **Ambient** (the only looping motion) | live pulse, skeleton shimmer, spinner | at most these three; one shared keyframe each |

### 6.3 Where motion must NOT appear

- **Route and page transitions.** The product loads into the task.
- **Initial list or table render.** No staggered row entrances, no
  cascades.
- **Polling refreshes.** Rows arriving from a background refresh
  appear without motion. Only the changed **count** flashes. FLIP runs
  only after a user-initiated sort, group or filter change.
- **KPI count-ups.** Numbers never tick up. They are exact on first
  paint.
- **Theme switch.** Instant: the `useTheme` switch sets
  `.tor-no-motion` on `<html>` for one frame so 100 color transitions
  do not fire at once.
- **Splitter drag.** The divider follows the pointer 1:1. Only the
  keyboard step and the double-click reset use `--tor-ease-move`
  (on the pane's `transform` preview, with a layout commit at the
  end).
- **Focus rings, text, ids, status capsules.** Never animated.
- **Hover on dense rows** beyond the background color.
- **Anything over 320ms that the user waits on.** Draw and ambient
  are the only longer durations, and nobody waits on them.

### 6.4 The reduced-motion law

Every animation has a reduced path, enforced by tokens rather than
per-component media queries:

- Under `prefers-reduced-motion: reduce`, `tokens.css` sets
  `--tor-shift*: 0px`, `--tor-scale-pop: 1`, every duration to
  `--tor-motion-instant` (80ms) **opacity-only** (a short fade is not
  vestibular motion and still marks the change), `--tor-motion-draw:
  0ms`, and ambient animations to `none` (the pulse becomes a solid
  dot plus the word "running"; the shimmer becomes a static
  `--color-bg-raised` block). The ECharts `MOTION` zeroes.
- This only works if every duration and curve comes from a token.
  Today 11 raw `cubic-bezier` and raw-ms declarations bypass the
  zeroing (`StorageView.vue:419,439,537`, `RunSwitcher.vue:631,653`,
  `DefectStatusGlyph.vue:217`, `PatternEditor.vue:1233`,
  `DefectView.vue:1861`, `SignatureTab.vue:1541`,
  `DashboardView.vue:853`, `LoadingSkeleton.vue:61`,
  `ResultsTreeSidebar.vue:1648`, …), so **reduced motion is broken
  there today** (S1). Gate L10 makes tokens mandatory.

### 6.5 Performance floors

- Animate **transform and opacity only**. Color, background-color and
  border-color are allowed for feedback on small elements (paint
  only, no layout). Never width, height, max-height, top, left,
  margin, padding or grid tracks. Today's layout transitions:
  `StorageView.vue:537`, `PatternEditor.vue:1233` and
  `TorFilterLane.vue:606` (width), `TestRunReportView.vue:4835` and
  `RegistryLane.vue:1892` (max-height). Width meters become
  `transform: scaleX` with `transform-origin: left`.
- `will-change` is set only while an animation runs (TorPopover and
  the FLIP group add and remove it), never in static CSS.
- One shared keyframe set in `base.css`: `tor-fade-in`, `tor-rise-in`,
  `tor-pop-in`, `tor-flash`, `tor-pulse`, `tor-shimmer`, `tor-spin`.
  The 23 local keyframes (4 separate shimmers: `skel`,
  `tree-skel-shimmer`, `rp-skel-shimmer`, `doc-skel-shimmer`; 2
  `tor-pulse`, 2 `rp-fade-in`, 2 `torf-reslot`) collapse into these.
  Vue `<Transition>` presets ship as classes: `name="tor-fade"`,
  `"tor-rise"`, `"tor-pop"`, `"tor-move"`.
- **60fps on the demo box.** A journey perf probe (Chromium trace,
  CPU throttle 4x) opens an entity card, sorts the runs table (FLIP)
  and expands a defect row. It fails on any frame over 16.7ms that is
  attributable to style, layout or paint inside the animation window.
  Evidence goes to `_work/`.

---

## 7. Navigation and presentation: open, back, close, and the ladder

The owner's extension #2 (2026-11-21, verbatim): "There needs also a
proper open/back/close (overview) system. And when and how to show
dialogs/fullscreens or "zen" modes. This is not well defined
currently."

**What exists.** Two good precedents and a lot of ad hoc. The
precedents: `DetailSheet.vue` ("THE OPEN STATE IS THE URL": push on
open, replace on step, so hardware Back closes the sheet) and
`useDefectsRoute.ts:7-12` (selection and filter changes use
`router.replace`, opening uses `router.push`), plus the report hash
grammar (`lib/reportHash.ts`: `#<rid>`, `#tab=`, `#<rid>&tab=`). The
ad hoc: **four focus-containment engines** (Naive `NModal` in 5 files,
`NDrawer` in 3, `useFocusTrap` in 3, and ~15 hand-rolled
`role="dialog"` divs); **no central Esc handling** (29 files handle
Esc themselves, 13 install window/document keydown listeners; nested
layers rely on `stopPropagation`, e.g. `DefectTooltip.vue:166`);
**fullscreen views that Back cannot close** (`TracebackView.vue:337`,
`DescriptionSection.vue:74`, `TestRunReportView.vue:4586`
`rp-fullsize-modal`, the `AttachmentChip.vue:361-367` preview: all
view-state flags, so on a phone hardware Back **leaves the report**
instead of closing the trace); the compact report's Overview as a
view-state flag (`TestRunReportView.vue:703` `overviewSheet`), so Back
skips it; and **three spellings of "chrome off"**: `?nav=0` (the bare
embed contract, `App.vue:164-171`), `?nav=0` again as the fullscreen
board (`DashboardsShell.vue:33`), and `?nav=0&full=1` as the standalone
defect (`DefectsView.vue:1045`, `DefectView.vue:1130`). One
`window.confirm` survives (`MilestoneSourcesCard.vue:185`).

### 7.1 The open model: three verbs

Every "open" in the app is exactly one of these, decided by what
changes:

| Verb | When | Mechanism | Back |
|---|---|---|---|
| **Navigate** | going to another entity's **home** (run → its report, defect → its page, case → its page) | route path change, `router.push` | returns to where you were, with filters, selection and scroll restored |
| **Select** | picking an item **within a list on the same page** (master-detail: report tree, defects registry, cases, compare) | URL query/hash; `push` when leaving the overview, `replace` when stepping between items (j/k, arrows, clicking the next row) | returns to the **overview**, in one step, however many items you stepped through |
| **Layer** | putting something **on top of** the current page (peek, dialog, fullscreen, zen) | the layer stack (§7.3); URL-backed when shareable (§7.4) | closes the top layer and stays on the page |

`useDefectsRoute`'s rule becomes the generic
`useSelectionRoute(key)` composable (S-N), so report, defects, cases
and compare share one implementation.

### 7.2 The overview is a destination

**Two names for two things** (review should-fix). The **overview
state** is a master-detail surface with nothing selected: a URL in
which the selection parameter is absent. The **run-summary sheet** is
the compact report's layer that shows the run's summary content
(`TestRunReportView.vue:703` `overviewSheet` today). Its UI label stays
"Overview", the Allure word (rule 8), but in this document, in code
names and in the URL it is the summary: `#summary`, `summarySheet`.
"Overview" without a qualifier always means the overview state.

In every master-detail surface, **nothing selected = the overview state**.
It is a first-class state, not an empty pane:

- **URL:** the surface's base URL without a selection parameter. It
  can be shared and bookmarked, and it is what Back from a selection
  lands on.
- **Affordance:** the detail header always shows the way back. On
  desktop it is an "Overview" link at the start of the pane header; on
  compact it is the sheet's `← Back` (the DetailSheet header law). On
  desktop Esc inside the pane does **not** deselect (a pane is not a
  layer); it moves focus back to the selected list row. On compact the
  sheet **is** a layer, so Esc and Back close it to the overview.
- **Memory:** the overview restores its list scroll and the focused
  row. Filters already live in the URL; scroll goes to
  `sessionStorage` keyed by route path plus filter query.
- **The compact report** moves its run-summary sheet from a view-state
  flag to the URL (`#summary` as a hash segment in the `reportHash`
  grammar), so Back closes it.

### 7.3 The layer stack: one owner for Esc, Back, focus and scroll

`ui/layers.ts` (lands in S2 with TorPopover) is the **single** owner:

- **Register on open:** `{ id, tier, close, modal, urlBacked, opener, parent, dirty? }`
  (`parent` is the layer the opener sits in, which the siblings-replace
  and children-nest rule of §3.4 needs).
  `opener` is `document.activeElement` at open time.
- **Esc:** one capture-phase window listener closes the **top** layer
  only, and it **calls `preventDefault()` when it consumes**
  (round-4 review): the real board's own bubbling `keydown` handler
  (`DashboardBoardView.vue:330-346`) checks `e.defaultPrevented`, and
  without the stack marking its consumption one Esc both exits the
  top layer and fires the board's `exitBare()`
  (`DashboardBoardView.vue:282-287`) — two racing `router.replace`s,
  the second dropping `nav` **and** `tv`, so TV mode is lost;
  `preventDefault()` is the contract between the stack and every
  legacy bubbling handler. No component handles Esc for its own
  layer. Exception: a text input with a value consumes the first Esc
  to clear itself (the filter law), then the next Esc reaches the
  stack.
- **Back: the mechanism** (review M2). There is one `router.beforeEach`
  guard, installed by `useLayerRouter` (§2.1). The guard tells a
  history traversal from a push or replace with **the
  `history.state.position` delta**. vue-router 4 writes a monotonically
  increasing `position` into every entry it creates. The binding
  records `stablePosition = history.state.position` in every
  **confirmed** navigation (and once at install): the `afterEach` hook
  updates `stablePosition` and calls `closeTransient()` **only when its
  `failure` argument is `undefined`** (round-2 review). `afterEach`
  also runs for a cancelled Back — vue-router 4 triggers it with the
  `NavigationFailure` after the guard's `false` has made it issue the
  revert `history.go(-info.delta)`, but before that revert lands — so
  an unconditional update would fold the cancelled entry into
  `stablePosition` and blind the next delta. The guard itself is
  **synchronous**: it computes the delta and returns `true` / `false`
  without awaiting anything (round-3 review; the mechanics corrected
  in round 4). The failure mode of an awaiting guard is a **corrupted
  revert pair, not a lost revert**. A guard that resolves `false`
  rejects its navigation with `NAVIGATION_ABORTED` — the `false`
  rejects inside the guard queue itself, and the cancellation check
  that would relabel a superseded navigation `NAVIGATION_CANCELLED` is
  **queued after the guards** (`canceledNavigationCheck` is pushed
  into the queue behind the `beforeEach` guards, `vue-router.mjs:1341,1346`),
  so it never runs for a `false`. The revert at `vue-router.mjs:1422`
  (`if (info.delta && !isNavigationFailure(failure,
  NAVIGATION_CANCELLED)) go(-info.delta)`) therefore **is** issued for
  a superseded guard-`false`: the skip fires only for a failure that
  is `NAVIGATION_CANCELLED` — a superseded navigation whose guard
  resolved **truthy** (caught by the queued check, or by the one
  inside `finalizeNavigation`). So an awaiting guard breaks twice,
  both live: (1) Back 2's `popstate` arrives while Back 1 is still
  pending in the guard — Back 1 has not been reverted — so Back 2's
  guard reads `history.state.position` two steps back and computes
  **delta −2 instead of −1**, and vue-router's own revert for Back 2
  then jumps the browser forward two entries; (2) when Back 1's guard
  finally resolves `false`, its `NAVIGATION_ABORTED` revert is issued
  **on top of** Back 2's, and the two reverts share vue-router's
  single `pauseState` slot (`vue-router.mjs:30-40`:
  `pauseListeners()` stores one location, and a `popstate` is
  swallowed only while it matches): the second revert overwrites the
  slot, the first revert's `popstate` no longer matches it, and it
  leaks through `popStateHandler` as a **new navigation** — the URL
  moves while the app believes everything was cancelled, the exact
  bug the guard exists to prevent. A synchronous guard returns its
  `false` inside the same task as Back 1's `popstate`, so Back 1's
  revert is issued before any second `popstate` can be processed; the
  settle-flag window below is the only interleaving that remains, and
  it is the case that window's processing-order argument owns.
  Inside `beforeEach`, `delta =
  window.history.state?.position - stablePosition`:
  - `delta === 0` means a `push` or `replace` in progress: the browser
    entry has not changed yet, because vue-router writes history after
    the guards. It is never intercepted (route-change rule below).
  - `delta < 0` is **Back** (any depth, including a long-press history
    jump). A dirty layer anywhere asks FIRST — the same check the
    Forward branch makes (the S2 opus review's fix round: Back used to
    skip URL-backed layers before ever checking dirty, so Back over a
    dirty URL-backed sheet silently discarded its input while Forward
    blocked — the directions disagreed). Otherwise, with a non-URL
    layer on top, the guard calls `closeTopForTraversal()` and returns
    `false`. vue-router then reverts the URL with
    `history.go(-delta)`, which is asynchronous: the revert's own
    `popstate` arrives later and vue-router swallows it
    (`pauseListeners`). One Back closes one layer, whatever the delta.
    The dirty ask's replay rule (fix round): a dirty **URL-backed**
    layer's "Discard" replays the traversal (the traversal itself is
    what closes it); a **non-URL** layer's does not — the Discard IS
    the close, the Back's whole effect, and replaying `go(delta)`
    after it would close a second layer.
  - `delta > 0` is **Forward**. It is **never intercepted while the
    stack is clean**. Forward means "go to where I was", and it
    behaves like a route change: every non-URL layer closes (transient
    close) and the navigation proceeds. Treating Forward as "close a
    layer" would make the Forward button eat a press without moving.
    **A dirty layer is the one exception** (round-2 review): the
    transient close would silently discard the user's input, so a
    dirty top layer blocks a Forward traversal exactly as it blocks a
    push — the same inline "Discard changes?" ask, `return false`.
  - With no non-URL layer on top, the guard returns `true`, and
    URL-backed layers close through the navigation itself (their state
    leaves the URL).

  A cancelled traversal is never auto-replayed (round-3 review; this
  paragraph sat mis-indented between the bullets above, a merge
  artifact): on "Discard" the layer closes and the app itself
  replays the blocked traversal — the replay **waits for
  `isSettling() === false`** (the cancelled traversal's own revert
  has landed) and then calls `router.go(delta)` with the cancelled
  traversal's **original delta**, never a `push` (a push mints a new
  history entry and eats the Back slot the traversal was using; the
  live offender is the board guard's `discardAndLeave`, which task 6b
  retires). On "Keep editing" everything stays open and nothing
  moves. Either way the input is never silently discarded.
- **The settle flag and the double-Back race.** From the cancelled
  traversal until the revert has landed (the next `popstate` that
  vue-router swallows, observed as `history.state.position ===
  stablePosition` again, or after 500ms as a fallback), `isSettling()`
  is true. A second Back during that window is **one more close**: the
  guard compares against `stablePosition`, which is unchanged because
  the cancelled traversal's own `afterEach` ran **with the failure
  set** and skipped the update, so it computes a delta again, closes
  the next layer and cancels again. Each cancel makes vue-router
  issue another revert, and the safety argument is **processing
  order, not absolute targets** (round-2 review): a revert is
  vue-router's own relative `history.go(-info.delta)` from the last
  entry *it* saw — never a jump to `stablePosition` — and vue-router
  handles history events strictly in arrival order against that one
  bookkeeping, so it does not matter in which order the swallowed
  `popstate`s land. The
  journey `ds-nav-back-race.e2e.ts` opens three non-URL layers,
  sends two `page.goBack()` calls 30ms apart, and asserts exactly two
  layers closed, the URL unchanged, `history.length` unchanged, and the
  surface not remounted. A sibling test sends Back then Forward
  quickly and asserts one layer closed and no navigation.
- **Guard ordering: leave guards run before the layer guard**
  (round-3 review). vue-router's `navigate` queue runs in-component
  leave guards (`beforeRouteLeave` / `onBeforeRouteLeave` and the
  per-record `leaveGuards`) **before any global `beforeEach`**
  (`vue-router.mjs:1338-1345`), so a surface with its own leave
  guard intercepts Back before the layer stack ever sees it. Live
  offender: `views/DashboardBoardView.vue:147` — `onBeforeRouteLeave`
  returns `false` on a dirty board draft and raises the board's own
  inline confirm, so a Back with a popover open over an editing board
  shows the board's confirm and leaves the popover open, breaking
  "one Back closes the top layer"; worse, its `discardAndLeave`
  replays the blocked navigation with `router.push(to)` — a push,
  not a traversal — contradicting the replay rule above. Task 6b
  moves the board draft guard onto the layer stack's dirty contract:
  the board registers `dirty()`, drops `onBeforeRouteLeave`, and the
  one guard owns the order. The global rule, restated in
  STYLEGUIDE.md's navigation chapter: **no guard registered before
  the layer guard may await anything beyond a microtask.**
  `installLoginDoorGuard` is the one **pre-existing exception**, worded
  exactly (round-4 review): it is registered at `router/index.ts`
  module scope — which runs before `main.ts` can call
  `installLayers`, so it sits **ahead** of the layer guard — and it
  awaits `ssoStatus()` on every navigation to `/login`
  (`loginDoor.ts:33-38`). With SSO configured the await ends in
  `window.location.replace`, a full page load: the SPA unloads, so no
  in-app traversal completes behind it. With SSO unconfigured, or the
  probe failed, it resolves `true` and the traversal proceeds — an
  in-app traversal that did await beyond a microtask. The exposure is
  a Back traversal landing on `/login` while the probe is in flight:
  a second Back inside that window misreads its delta exactly as the
  awaiting-guard failure above describes. `router/index.ts` is `OUT`
  in `zones.md`; re-homing the install behind `installLayers` would
  be a one-line wiring edit to a file this change does not own,
  against a window bounded by one probe fetch — recorded here, not
  waved through. `useDeferredAction` registers its guard from component
  setup, after `installLayers(router)` ran in `main.ts`, so it sits
  behind the layer guard and may await.
- **The first-entry hole** (review M2). When a page is the **first
  entry of the tab** (landed from outside: a bookmark, a pasted link,
  a new tab), Back has no in-app entry to pop. The browser unloads the
  page and no `popstate` fires. No guard can intercept that, and this
  document rejects sentinel history entries (decision 17). The
  resolution has two parts:
  1. **URL-backed layers get a real base entry.** When the app boots
     on a URL that carries layer or selection state (`?fs=`, `?zen=1`,
     `#summary`, a selection), `useOverlayRoute`, `useZen` and
     `useSelectionRoute` first `replace` the entry with the
     **base URL** (the same route without that state) and then `push`
     the deep-linked URL. That base entry is a real page the user can
     land on (the overview state), not a fake. So a colleague who opens
     a shared traceback link and presses Back sees the report overview,
     and a second Back leaves. This is the "Shared fullscreen link"
     scenario, and it holds on the first entry too.
  2. **Non-URL layers on the first entry: a stated limit.** If a user
     lands on a page and opens a dialog or a card there, Back leaves
     the page, as it does on any web app. The guarantee is weakened to
     match: *Back closes the top layer whenever the app has an earlier
     in-app entry* (`history.state.back !== null`). To keep that limit
     from costing work, a **dirty** layer that is open while
     `history.state.back === null` arms a `beforeunload` handler. The
     browser's own leave prompt is not `window.confirm` and is allowed.
- **Order** is always top first. A card inside a sheet inside zen takes
  three Esc or Back presses: the card, then the sheet to the overview
  state, then zen.
- **Dirty guard:** a layer can declare `dirty()`. Esc, Back, Forward,
  a route push or a backdrop tap on a dirty layer shows an inline
  "Discard changes?" ask inside the layer, never `window.confirm`. The
  one-time token
  reveal (`MyTokens.vue:458`) is dirty by definition ("Closing hides
  this token for good").
- **Focus:** on open, focus moves to the layer's first field, or to
  its heading for read layers (peek hover previews do not move
  focus). On close it returns to `opener` if it is still in the DOM,
  else to the host's declared fallback (the selected row, the pane
  heading).
- **Containment for modal layers: inert only** (review M3). This is
  the one containment engine, decided as follows:
  - **Layer containers.** Every layer the stack opens gets its own
    container, `<div data-tor-layer="<id>" data-tor-modal="0|1">`,
    appended to `body`. The wrappers pass it to Naive as `:to`
    (`NModal`, `NDrawer`, `NPopover`), and `activeLayerRoot()` returns
    the top container.
  - **Naive's trap is off.** The wrappers render `NModal` / `NDrawer`
    with `:trap-focus="false"` and `:auto-focus="false"`. Naive's trap
    and `inert` do **not** agree once a popover teleports outside the
    modal's card: the trap would pull focus back out of the picker.
    `layers.ts` owns initial focus (the Focus rule above). Without a
    Tab-wrapping script, Tab past the last control goes to the browser
    chrome, which is the native `<dialog>` behavior and is accepted.
  - **What is inert (M3b, nested modals).** While at least one modal
    layer is open, **every child of `body` except the top modal
    layer's container, the containers of non-modal layers stacked
    above it, and the two shell outlets below is `inert`**. That
    includes `#app` and the containers of **lower** modal layers. So a
    dialog opened from a dialog makes the first one inert, and closing
    the top one recomputes the set and gives the lower one back. The
    set is recomputed on every push and pop, never toggled per
    component.
  - **Popovers pinned inside a dialog (M3a, AMENDED by the S2 opus
    review's fix round): a popover's panel lives in its OWN
    container.** A popover whose opener is inside a modal layer is
    that layer's child (§3.4) and its container stacks above the
    modal's — which M3b's inert rule already exempts (non-modal
    containers above the top modal are never inert), so it is
    reachable and inside the dialog's scope by parent linkage. The
    original "teleport into the same container" ruling is RETIRED
    with the why: a nested panel in the parent's container left the
    popover's own registered container EMPTY, and everything the
    stack keys on containers read the empty one — the
    outside-pointerdown check closed the popover on a pointerdown
    INSIDE its own panel, `layerOf` mis-parented a third level (the
    grandchild attached to the grandparent, and `closeSiblings`
    killed the middle popover), and focus-on-close fell to `<body>`.
    Closing the dialog still removes the popover: popping a layer
    force-closes its descendants. A popover opened while no modal is
    open likewise gets its own non-modal container.
  - **Toasts and the live region stay outside the inert set (M3c).**
    S2 teleports `ToastStack` into `#tor-toasts`, and the polite live
    region that `TorCopyButton` and the others announce into lives at
    `#tor-live`. Both are direct `body` children that `layers.ts` never
    marks inert, because a "Copied" or "Saved" confirmation from inside
    a dialog must reach the reader. Toasts are not focusable while a
    modal is open: their action buttons get `tabindex="-1"` for that
    time, so they can be clicked but are not in the Tab order, and the
    modal's containment holds.
  - `useFocusTrap` and hand-rolled Tab-wrapping are retired (L17).
    Non-modal layers (peek) never set `inert`.
- **Scroll:** the shell never scrolls the page (DESIGN.md law), so
  "scroll lock" means `inert` on the background plus
  `overscroll-behavior: contain` on the layer's own scroller. No
  `body { overflow: hidden }` hacks.
- **Route change:** every non-URL-backed layer closes without
  blocking forward navigation (clicking "Open in Defects" inside a
  card navigates, and the card goes away). This is the `delta === 0`
  and `delta > 0` branch of the guard: `closeTransient()` runs in
  `afterEach`, **only when `failure === undefined`** — a cancelled
  navigation runs `afterEach` with the failure set, and a transient
  close there would close a second layer for one Back. A dirty layer
  is the exception: it blocks a push **and a Forward traversal** with
  its inline "Discard changes?" ask and returns `false` until the
  user answers. `closeTransient()` itself also SKIPS a layer that is
  dirty right now (fix round): the guard only blocks page-changing
  navigations, so a same-path query push/replace passes and used to
  land in `afterEach` and silently close the dirty layer — "never
  silently discarded" now holds on that path too.

### 7.4 The URL law for open states

A state belongs in the URL when a reader would **share it** or expect
**Back to undo it**:

| State | In the URL? | Spelling |
|---|---|---|
| selection | yes | path param or `#<rid>` (the reportHash grammar), push from overview, replace on step |
| tab | yes | `?tab=` / `#tab=` (existing grammars) |
| overview state | yes, as the **absence** of selection | |
| run-summary sheet (compact report) | yes | `#summary` |
| filters, grouping | yes | `?q=`, existing |
| fullscreen artifact | **yes**, so "look at this trace" is a link | `?fs=trace:<rid>`, `?fs=att:<hash>`, `?fs=desc:<rid>`, `?fs=result:<rid>`; the widget route `/widgets/:wid` and `BareAttachmentView` are existing precedents |
| zen | yes | `?zen=1` (+ `&tv=1` on boards) |
| embed (bare) | yes, the external contract, **unchanged** | `?nav=0` on the report, `?embed=1` on any route (the per-route table below) |
| peek (popover, card) | no | |
| dialog (act) | **no**: a shared link must never open a half-filled form or a confirmation | Back still closes it (§7.3) |
| inline expand | no (it's local context); a row that needs sharing is a selection | |

**The chrome-off decision, per route** (review M1). This decides
which meaning wins where the two collide today:

| URL | Meaning (decided) | Why |
|---|---|---|
| report `?nav=0` | **embed**, unchanged | the external contract: the parity harness and iframes (`App.vue:164-171`, `routes.ts:233`) |
| any route `?embed=1` | **embed**, unchanged | the metrics iframe contract |
| board `?nav=0` | **zen** (a read-only alias of `?zen=1`) | it was always the user's wall-screen mode, with its own header and Esc to leave, and `docs-site/docs/guides/dashboards.md:71` documents it to users as Fullscreen. An iframe that wants a bare board uses `?embed=1`, which already works on every route |
| defect `?nav=0&full=1` | **zen** (alias), with `full=1` keeping its own in-place meaning | the standalone defect is a user mode with an exit |
| compare `?nav=0` (`ReportCompareView.vue:49`, hides the navigation column) | a **fourth meaning**, found in this round: renamed to `?navcol=0` in S6, with `nav=0` read as an alias there | one flag, one meaning |
| `/_styleguide` `?zen=1` | **zen**, no alias (round-3 review) | the styleguide route is born zen-capable: it is the one zen surface inside S-N's zone, so the harness steps of `ds-nav-zen` and `ds-nav-flags` run on a real zen route; it is never an embed route |

**How the aliases are read.** `lib/chromeFlags.ts` (S-N) exports
`chromeOf(route) → { embed, zen }`. It is the only place that knows
the table above. S-N **removes the `board` and `defect-detail`
clauses from App.vue's `embedMode`** and makes `useZen().active` read
`chromeOf(route).zen`. The aliases are **read in place, never
rewritten**: no redirect and no `replace` at boot, so an old link opens
in zen directly, with no embed-to-shell swap and no remount. The zone
lanes then change their own **writers** to `?zen=1` and their own
readers to `useZen()` (S4: `DefectView.vue:1130`, `DefectsView.vue:1045`;
S6b: `DashboardsShell.vue:35`, `DashboardBoardView.vue:248`). The aliases
stay readable indefinitely, because they are in people's bookmarks and
on wall screens.

**Aliases and the first-entry rule, disambiguated** (round-2 fix; the
two rules read as a contradiction). "Never rewritten" governs the
alias **spelling**: it is never normalized, redirected or stripped —
what the user lands on, and what the address bar shows, stay the
alias. It does not forbid the **base entry** of §7.3. When the app
boots on an alias URL as the tab's first entry (a wall screen's
`?nav=0&tv=1`), `useZen` applies the first-entry rule: it `replace`s
the entry with the surface's base URL and `push`es the alias URL
back, so Back exits zen to the chrome-on surface instead of leaving
the app. That is history bookkeeping **beneath** the alias — the
current entry still carries `nav=0`, nothing remounts, nothing
redirects — not a rewrite of it. Away from the first entry, aliases
are read in place with no history surgery at all.

**The phase C→E gap, stated** (round-2 fix). S-N's commit changes
what the alias URLs render: the `board` and `defect-detail` clauses
leave `embedMode`, so a board `?nav=0` or a defect `?nav=0&full=1`
opens in the **full shell in zen** (side nav, top bar and bottom bar
hidden by `.shell.is-zen`, the exit pill available) instead of the
bare embed shell. Until the owning zone lanes commit, the surfaces'
own old `nav=0` readers keep running: on a board,
`DashboardsShell`'s `bareBoard` keeps hiding the tab strip (the
pre-zen look — the one visible deviation from §7.6's "tab strips
stay"; a plain reload without `nav=0` shows it, and S6b ends the
deviation); on a defect, `DefectView`'s standalone layout keeps its
in-place meaning, which already matches the zen target look, so
nothing user-visible changes there beyond the shell swap. Nothing
remounts at any point (the class never crosses `App.vue`'s `v-if`),
no input is lost, and S4 (defect) and S6b (board) then delete the
private readers and writers.

**Docs contract change** (marked in the proposal): `dashboards.md`
documents Fullscreen as `?zen=1` (S6b) and says old `?nav=0` board
links keep working. The how-to page (§9, S-N) documents zen, the keys,
`?fs=` links, `RES-` ids, the new-items pill and the embed flags in one
place.

**Query preservation is a contract** (review M1). The **session
flags** `zen`, `tv`, `fs`, `embed`, `nav`, `navcol`, `show` are exported
as `CHROME_FLAGS` from `lib/chromeFlags.ts`. Every query writer keeps
them: `useSelectionRoute`, `useOverlayRoute`, `useZen`, the TorFilter
URL writers, `useDefectsRoute` until it is retired, and every
`router.push` or `replace` that builds a query. Each starts from
`{ ...route.query }` or from `withFlags(route, patch)`, and never
builds a bare query object. The one exception: `fs` is removed only by
its own close, and a Navigate to another route path drops `fs` (the
artifact belonged to the old page) but keeps `zen` only when the
target route **supports zen** — defined once, in `lib/chromeFlags.ts`
(round-3 review): the zen-capable set `ZEN_ROUTES` is exactly §7.6's
"Where it exists" (the report, the defects surface, a dashboard board,
compare) plus `/_styleguide`, the harness surface named in the table
above; a writer navigating to any other route drops `zen` along with
`fs`. A journey (`ds-nav-flags.e2e.ts`, on
S-N's styleguide harness — round-2 fix: the real surfaces' counters
and readers are phase-E files S-N must not touch) enters zen,
opens the fixture fullscreen, closes it, and steps every query
writer the harness owns (the section, theme, parity and frame
replaces of §4.1), asserting `zen=1` survives every step; each zone
lane repeats the journey on its real surface with the real `j`,
filter and tab writers (`ds-defects-zen`, `ds-report-zen`,
`ds-shell-zen`). A
unit test runs every exported writer against a query that carries all
the flags.

### 7.5 The presentation ladder

Pick the **lowest** rung that fits. The rung follows from three
questions: **how long** will the user stay, do they need the
**surrounding context**, and must they **finish or decide** before
going on?

| Rung | For | Stay | Context | Engine |
|---|---|---|---|---|
| 1 **Peek** | a glance at an entity or option (entity card, menus, pickers, the info popover) | seconds | stays visible | `TorPopover` |
| 2 **Inline expand** | detail that belongs **inside** the list (a defect row's runs, steps, a collapsible section, an error fold) | while scanning | the list itself | `TorCollapsible` / row expand |
| 3 **Pane / sheet** | scanning items one after another (master-detail) | minutes | list beside (desktop) / one step back (compact) | split pane ≥ 1024; `TorSheet` ≤ 1023 |
| 4 **Dialog** | acting: a form, a multi-field creation, a confirmation whose consequence is global or irreversible | until done | paused | `TorDialog` |
| 5 **Fullscreen** | immersing in **one artifact** that needs the whole viewport (long traceback, attachment, description, a big chart or widget, image compare) | as long as the artifact needs | dismissed for now, one step back | `TorFullscreen` |
| 6 **Zen** | sustained work on a **whole surface** without app chrome (reading a report, triaging defects, a board on a wall screen) | a session | the surface stays; only the chrome goes | `useZen()` + the shell |

Rung rules:

- **Confirm in place before a dialog.** When the consequence is local
  and visible (dismiss this suggestion, delete this row), use the
  inline ask (the `DismissSuggestionAsk` pattern). A dialog is for a
  consequence that is global, off-screen or irreversible ("hide this
  testrun from every list"). `window.confirm`, `alert` and `prompt` are
  banned.
- **No modal as a first thought** (DESIGN.md ban): a dialog never
  shows read-only content. Reading is a peek, a pane or a fullscreen.
  Short help (KeyboardHelp, FilterHelpDialog) is the licensed
  exception: a brief read about the page itself, opened by `?`.
- **Fullscreen is for an artifact; zen is for a surface.** If you
  could drop it in an `<img>` or a code block, it is fullscreen. If
  it has its own navigation (a tree, a list, tabs), it is zen.

Per-rung contract (the stack of §7.3 enforces it):

| | Peek | Inline | Pane (desktop) / Sheet (compact) | Dialog | Fullscreen | Zen |
|---|---|---|---|---|---|---|
| modal / `inert` | no | no | pane no / sheet **yes** | yes | yes | no (it is the page) |
| Esc | closes | none | pane: focus to row / sheet: close to overview | closes (dirty guard) | closes | exits, if no layer above |
| Back | closes (stack) | none | pane: overview (URL) / sheet: closes (URL) | closes (stack) | closes (URL) | exits (URL) |
| explicit close | click outside; the card has no × (it is small) | the disclosure toggle | "Overview" / `← Back` | Cancel + × | × in its header, top right | the "Exit zen" pill |
| focus on open | none (hover) / first item (pinned) | stays on toggle | pane heading | first field | its heading | stays where it was |
| focus on close | opener | n/a | the selected row | opener | opener (the "Open fullscreen" button) | the zen toggle |
| in URL | no | no | yes (selection) | no | yes (`?fs=`) | yes (`?zen=1`) |
| motion tier (§6.2) | reveal: 200 in / 120 out | spatial: height snaps, content fades + rises | spatial: pane slides 8px from the list side; sheet slides from the right, 320ms | reveal: backdrop fades, panel scale 0.98 → 1, 200ms | spatial: grows from the source element's rect (transform), 320ms move curve; exit shrinks back | chrome fades and slides 8px out, 200ms |
| reduced motion | 80ms fade | no motion | 80ms fade | 80ms fade | 80ms fade | instant |

### 7.6 Zen, defined

- **What it hides:** the side nav, the top bar and breadcrumbs, the
  compact bottom bar, and toasts. Toasts queue and replay on exit, and
  that queue is S-L's, in `ToastStack`, reading `useZen().active`.
  Surface chrome collapses to one compact bar: the run switcher and
  filters stay reachable (a filter you cannot reach is a trap), tab
  strips stay. Content gets the freed width. Reading surfaces (report
  detail, descriptions) cap their prose at 75ch.
- **Where it exists:** the report, the defects surface, a dashboard
  board (with `&tv=1` for the TV scale), compare — plus the
  `/_styleguide` route, the harness surface (§7.4's table; `ZEN_ROUTES`).
  Settings and lists of lists do not get zen.
- **Enter:** a toolbar button (`lineLayoutsMaximize2`, labelled "Zen"
  with tooltip "Hide app chrome (F)") and the `f` key when focus is
  not in a text field. `router.push` with `?zen=1`.
  **The free-key finding, corrected (the fix round — the round-4
  review proved the original claim wrong):** `f` is NOT free in the
  existing keymaps — on a defect detail it is MARK-FIXED
  (`defects/keymap.ts`), `/` focuses the compare filter, and the `g`
  letters are compare verbs (`b` sets the base). The registry's
  global `f`/`?`/`/`/`g` bindings therefore GATE OFF on the defects
  and compare routes (an injected `yieldSurface` route check in
  `installGlobalKeys` — one key, one action, the surface's own) until
  those zones adopt the registry; **S4 (defects) and S6 (compare)
  re-rule the free keys when they register into it** — the finding is
  re-recorded on their slices, and `f`-zen on those routes is theirs
  to restore, not this slice's to force. Everywhere else `f` works
  from S-N on. The zen Esc EXIT stays global (its gate is "no layer
  open above it"); the legacy keymaps bail on `defaultPrevented`
  (§7.3's dispatch contract), so one Esc is one action there too.
- **Exit:** the "Exit zen" pill (top right; fades to 40% opacity after
  2s idle, back to full on pointer move or focus; always in the tab
  order), Esc when no layer is open above it, `f` again, and Back.
- **Remembers state:** zen is a **flag on the same route**. The
  surface component is not remounted (the shell hides its chrome by a
  class), so selection, tab, filters, scroll, expanded rows and the
  split width survive entering and exiting. Exit returns you exactly
  where you were. Zen is never sticky across sessions: a fresh visit
  starts with chrome on.
- **Zen never touches the embed branch** (review M1). `App.vue`
  renders two different trees: `v-if="embedMode"` (the bare
  `embed-shell`, `App.vue:661-668`) and `v-else` (the full shell, its
  `v-else` at `:670`, with its own `<router-view>` at `:1090`). Any flag that moves
  a route between those branches **remounts the whole surface**. So:
  `zen` is never an input to `embedMode`. It is a class
  (`.shell.is-zen`) on the `v-else` root that hides the side nav, the
  top bar and the bottom bar with `display: none` on those elements
  only. The `<main>` and its `<router-view>` stay at the same position
  in the tree. Zen inside embed is a no-op: embed already has no chrome,
  and the pill is not rendered.
- **The no-remount proof, on the real surfaces S-N's commit changes**
  (round-3 fix; the round-2 proof ran only on the styleguide harness,
  which is never in `embedMode` — the one branch zen must not cross —
  so that proof could not fail, while S-N's own commit is what moves
  the board and defect-detail routes out of `embedMode`: a change
  that user-visible is proven on the surfaces it changes). Loading a
  surface is a runtime step in a journey, not a file edit —
  `web/tests/journey/ds-nav-*.e2e.ts` is S-N's zone (the journey
  files are `*.e2e.ts`, never `*.spec.ts`: Playwright's config
  collects only `*.e2e.ts` and the journey folder header bans the
  vitest suffix — round-4 review) — so
  `ds-nav-zen.e2e.ts` navigates to a **real board with `?nav=0`**
  and a **real defect with `?nav=0&full=1`** (seeded journey data),
  asserts each landed in the full shell in zen (`.shell.is-zen`
  present, the exit pill visible) — the exact render its commit
  changed — and proves no remount without touching a phase-E file: a
  `page.evaluate` probe sets an identity mark (an expando property)
  on the surface root and on `<main>`, zen is entered and exited
  (the exit pill, `f`, Esc, Back) and re-entered via a pushed `?zen=1`
  URL, and the same nodes must still carry their marks — a remount
  would build fresh nodes without them. The real board has no zen
  toggle **button** yet — its chrome-off writers are S6b's
  (`DashboardBoardView.vue:248`), and the defect's are S4's — so the
  pill, Esc, Back and the pushed `?zen=1` are the real-surface steps,
  and `f` is included because S-N registers the global `f` zen
  binding in `ui/keys.ts` (its own file, §8.3's grammar) in the same
  slice (round-4 review). The styleguide harness keeps a
  mount-counter proof of the pattern itself: in test builds
  (`import.meta.env.MODE === 'test'` or the journey build flag) a
  surface root carries `data-tor-mount="<n>"` from a module counter
  incremented in `onMounted`, and S-N plants it on its own
  `views/styleguide/sections/TorZenPill.vue` (S-N's file, `zones.md`),
  asserting the value and the counter's global total unchanged across
  the same toggles. The `data-tor-mount` counters on the real roots
  stay with the zone lanes that own them, where the alias URLs and
  the real writers live: S4's `ds-defects-zen` (the defects root, the
  `?nav=0&full=1` alias, flags surviving `j`, filters and tabs), S6's
  `ds-report-zen` (the report and compare roots, `?fs=` and tab
  steps), S6b's `ds-shell-zen` (the board root, the `?nav=0&tv=1`
  alias).
- **Exit without duplicate entries.** Entering pushes `?zen=1`.
  Exiting calls `router.back()` when the previous entry is the same
  route without zen (`history.state.back` equals the current full path
  minus the flag). Otherwise it calls `replace` with the flag removed,
  as for an alias landing or a deep link. Exiting an alias URL drops
  only the chrome-off part (`nav=0`) and keeps `full=1`.
- **Not browser fullscreen:** zen does not call `requestFullscreen`.
  The board's TV mode offers a separate "Browser fullscreen" action,
  because that is a different, browser-level permission.

### 7.7 Desktop vs compact swaps

| Rung | ≥ 1024 | 641 to 1023 | ≤ 640 |
|---|---|---|---|
| Peek | popover by the trigger | same | same, width `min(340px, 100vw - 16px)`; menus with more than 6 items become a bottom `TorSheet` (the BottomBar "more" pattern) |
| Pane | split pane beside the list (`TorSplitDivider`) | `TorSheet` full width | `TorSheet` full width |
| Dialog | centered, max 560 (forms) / 640 (`--tor-filter-dialog-w`) | same | full screen: header (title · ×), scrolling body, sticky action footer above the safe area |
| Fullscreen | viewport | viewport | viewport, with pinch-zoom allowed on images |
| Zen | chrome hidden | chrome hidden | header and bottom bar hidden, exit pill bottom right above the safe area |

### 7.8 Survey: today's surfaces on the ladder

| Surface (file:line) | Today | Rung | Verdict → migration |
|---|---|---|---|
| `DetailSheet` (report, defects, cases) | NDrawer, URL-backed | 3 sheet | **right**; becomes `TorSheet` (S7 relocation), registers in the stack |
| Report compact run-summary sheet (`TestRunReportView.vue:703`) | view flag | 3 sheet | **wrong history**: `#summary` in the reportHash grammar (S6) |
| Report full-size result (`TestRunReportView.vue:4586`) | NModal, view flag | 5 fullscreen | **wrong history**: `TorFullscreen ?fs=result:<rid>` (S6) |
| Report hide confirmation (`TestRunReportView.vue:4542`) | NModal | 4 dialog | **right** (global consequence); `TorDialog` (S6) |
| Traceback fullscreen (`TracebackView.vue:337`) via `ResultErrorBlock.vue:82` | NModal, view flag | 5 | **wrong history**: `?fs=trace:<rid>` (S6) |
| Description fullscreen (`DescriptionSection.vue:74`) | NModal, view flag | 5 | **wrong history**: `?fs=desc:<rid>` (S6) |
| Attachment preview (`AttachmentChip.vue:361,980`) | hand-rolled dialog | 5 | **wrong engine + history**: `?fs=att:<hash>` (S6) |
| Run globals full body (`RunGlobalsFold.vue:304`) | hand-rolled + useFocusTrap | 5 (read) | **wrong rung** (a dialog for reading): `TorFullscreen` (S6) |
| Import preview (`ImportPreviewDialog.vue:64`) | NModal | 4 | **right**; `TorDialog` (S6b) |
| Mint token / reveal (`MyTokens.vue:378,458`) | NModal | 4 | **right**; reveal gets the dirty guard (S6b) |
| Create project (`DashboardView.vue:686`) | hand-rolled dialog | 4 | **right rung, wrong engine**: `TorDialog` (S6b) |
| Issue composer (`IssueComposer.vue`) | hand-rolled dialog | 4 | **right rung, wrong engine** (S4) |
| KeyboardHelp, FilterHelpDialog | useFocusTrap dialogs | 4 (licensed help) | engine only: `TorDialog` (S4, S6b) |
| Entity/defect card, tag popup, history-key picker, run properties (`RunsGroupHeader.vue:253`), base trigger, facet menu, filter pickers, NavInfoItem, ToolbarMore | hand-rolled popovers | 1 | **right**; `TorPopover` (zones) |
| BottomBar / DashboardTabs bottom drawers | NDrawer | 1 (compact menu sheet) | **right**; `TorSheet placement="bottom"` (S6b) |
| Milestone source delete (`MilestoneSourcesCard.vue:185`) | `window.confirm` | 4 (global: assignments change) | `TorDialog` (S5) |
| Board fullscreen (`DashboardsShell.vue:33`, `?nav=0`) | embed flag reused | 6 zen | **wrong flag**: `?zen=1`, `nav=0` alias kept (S6b) |
| Defect standalone (`DefectsView.vue:1045`, `DefectView.vue:1130`, `?nav=0&full=1`) | embed flag + private flag | 6 zen | **wrong flag**: `?zen=1`, alias kept (S4) |
| Report bare (`?nav=0`) | embed | embed | **right**, unchanged; zen added as the user mode (S6) |
| Widget route, BareAttachmentView | routes | 5 (URL-backed) | **right** (the precedent) |
| Defects / cases / report master-detail selection | push-open, replace-step | 3 | **right**; generalized into `useSelectionRoute` (S-N, adopted in zones) |

---

## 8. Web-UI quality follow-ups (owner extension #3)

The owner (2026-11-21), on the orchestrator's five proposals: "This
are all good, send it to opus as well." Each is ruled IN this change,
as its OWN change, or rejected, with the scope sharpened against the
repo.

### 8.1 The a11y audit: split. The gate goes in this change; the audit is its own change

- **Facts:** there is no axe in the toolchain (`web/package.json`
  has `@playwright/test` only). Status-pair contrast is already gated
  (`web/tests/statusContrast.spec.ts`). The keyboard paths exist but
  are unverified end to end.
- **IN this change (S2):** `@axe-core/playwright` (one devDependency;
  the S2 lane owns `web/package.json` for that one line) runs over
  every `/_styleguide` section in both themes plus the six key pages in
  the journey suite. Zero serious or critical violations is the gate.
  **Scope of the gate (RECORDED RULING, the S2 opus review's fix
  round — never silent drift):** the scan covers `#main` and the
  styleguide; the shared shell chrome (sidenav/topbar/bottombar)
  belongs to the nav/dashboards zones (S6b per zones.md) — its
  findings are REPORTED to `_work/a11y` for the owning lane (one live
  finding at S2 review time: the sidenav's Defects item carries
  `aria-label="Defects, N suggestions"` against visible text
  "Defects" — label-content-name-mismatch, WCAG 2.5.3), never
  silently swallowed, but they cannot gate this slice without an
  out-of-zone edit. The per-surface known-findings list
  (`tests/visual/a11y-known.json`) carries zero waivers today.
  S1 extends `statusContrast.spec.ts` to every `lib/stateTones.ts`
  pair (defect states, verdicts, the id chip's muted prefix on all
  four surfaces).
- **Its OWN change, `audit-web-a11y`, after S4 to S6b:** keyboard-only
  journeys as Playwright specs (report → result → defect card → defect
  page → merge; runs → compare; cases → mute), screen-reader passes on
  the six key pages, and the fix list. Auditing before the migrations
  would audit code that is about to be replaced; auditing after them
  audits the primitives once, at the root.
- **Owner-gated:** real screen-reader passes (NVDA, VoiceOver) need a
  human. Agents can produce Playwright `ariaSnapshot` accessibility
  trees as a proxy, but that is not a screen-reader pass (call 11.7).

### 8.2 Scale in the browser: its OWN change, `add-web-scale`, measure first, highest priority

- **Facts:** there is **no virtualization anywhere** in `web/src`.
  The report tree renders recursively
  (`ResultsTreeSidebar.vue:1351` `v-for="n in rootNodes"` →
  `TreeNodeRow.vue:380`, recursing), so "expand all" at 12,582
  results mounts every row. The runs list pages by 50 with
  load-more (`TestRunsView.vue:326`), so 10k runs only hurts after
  many load-mores accumulate rows. The defects registry and cases list
  are unmeasured.
- **Shape:** (1) measure: a journey perf probe against the
  `examples-huge` project (`justfile:2064`, the same dataset as the
  server's scale evidence) at 4x CPU throttle, with per-view budgets
  that mirror the server's: first useful paint ≤ 1.5s, expand-all ≤
  500ms to interactive, scroll at 60fps (no frame over 16.7ms), memory
  ≤ 300MB for the tab. (2) Virtualize **only what fails**. The tree is
  the near-certain one: flatten the visible nodes into a windowed
  list, keeping the flat Allure-style row (rule 8 parity: row geometry
  unchanged, screenshot pair proves it). (3) Long lists switch
  `TorLoadMore` to windowed rendering plus auto-load at the end, with
  the button kept as the keyboard and AT path.
- **The fixture source is the demo dataset, not `/_styleguide`.**
  Styleguide fixtures are small and exist to show states; scale needs
  real data shape (deep suites, long names, 12k leaves).
- **The primitive question:** no `ui/TorVirtualList` until the scale
  change proves three real uses. If it does, it lands in `ui/` under
  this change's laws (tier, styleguide entry, ratchet).
- **Zone conflict:** `add-web-scale` owns `ResultsTreeSidebar.vue` and
  `TreeNodeRow.vue`. S6 excludes those two files until it commits.
  Owner call 11.8 is the priority order.
- **Its named zone and its dependency** (folded in from review round 1).
  `add-web-scale`'s zone is the `SCALE` bucket in `zones.md`: the two
  tree files plus `web/tests/journey/scale/**`. Nothing else is in it.
  The measurement (step 1) and the tree virtualization (step 2) need
  nothing from this change and can run from phase A. Step 3 (windowed
  long lists behind `TorLoadMore`) **depends on S2** (the primitive has
  to exist), and it touches list views that belong to phase-E zones. It
  therefore runs either inside the owning zone lane as that lane's spec
  item, or after phase E as a spec update to `zones.md` that moves
  those files into `SCALE`. It is never a silent cross-zone edit.
  `add-web-scale` must be committed or explicitly paused before S7 opens.

### 8.3 Command palette and keyboard layer: the key registry goes IN; the palette is its own change

- **Facts:** there is no palette. Shortcuts are hand-rolled per
  surface (`defects/keymap.ts`: `o b c j k x z`; others use `s`, `S`,
  `d`, `e`, `Z`). Server search covers failure messages only
  (`internal/db/migrations/00044_message_search.sqlite.sql`), so
  "jump to anything" needs a name index across runs, defects, cases
  and projects, which is server work.
- **IN this change (S-N):** `ui/keys.ts`, the **one key registry**.
  Surfaces register bindings with a scope (global, surface, layer).
  The registry detects conflicts in dev, suppresses single keys while
  focus is in a text field, routes through the layer stack (the top
  modal layer's scope wins), and generates the `?` help sheet, so
  KeyboardHelp stops being hand-written. `defects/keymap.ts` registers
  into it. **The grammar is decided now:** `?` help · `/` focus the
  surface filter · `f` zen · `g` then a letter to go to a place
  (`g r` testruns, `g d` defects, `g c` testcases, `g b` boards,
  `g m` milestones) · `Ctrl/Cmd+K` palette (reserved) · existing
  surface keys stay. **The interim route gate (fix round):** until
  the defects (S4) and compare (S6) zones register into the registry,
  the global `f`/`?`/`/`/`g` bindings gate OFF on their routes —
  their pre-registry keymaps own the keyboard there (`f` is
  mark-fixed on a defect; §7.6's corrected f-claim) — and every
  global single key + `g` sequence yields while a MODAL layer is on
  top (they would otherwise push routes through an open dialog).
  **Rejected:** the proposed single-letter tab keys (`t/d/c`). `c`
  and `d` already mean something on surfaces, and the `g` sequences
  plus the palette cover navigation without collisions.
- **Its OWN change, `add-command-palette`, built on the primitives:**
  the server name index (an FTS table over titles, names and short
  ids, so `RUN-STV7QT7` and `DFC-…` resolve through `lib/entityId.ts`
  `kindOf` and the server's suffix match), plus the palette UI.
  **Its contract on the ladder:** a rung-4 class layer without form
  semantics. It is modal (`inert` background), not in the URL, closed
  by Esc and by Back, and focus returns to the opener. It sits at 20vh
  on desktop and goes full screen on compact. It uses the WAI-ARIA
  combobox pattern (input + listbox, `aria-activedescendant`). Results
  render with `TorEntityId action="none"` plus the name and are
  grouped by kind. Enter navigates (verb: Navigate), Shift+Enter opens
  the card (peek) instead. Motion: the reveal tier.
- **Its server side is its own and follows rule 5** (folded in from
  review round 1). `add-command-palette` is **not** web-only. It carries
  the Go handler, the query in raw portable SQL through sqlc, and the
  FTS index as a new numbered migration pair under
  `internal/db/migrations/` (the `.sqlite.sql` FTS5 table plus the
  Postgres `tsvector`/GIN equivalent, in the existing
  `00044_message_search` pattern). It also carries its backfill, its
  upgrade-path test (the `fix-migration-upgrade-path` lesson: the
  index must reach existing databases) and its API docs. This change
  stays web-only. The palette's spec, not this one, owns that Go/SQL
  zone.

### 8.4 Visual regression baselines: IN this change

The law gate catches code drift; baselines catch visual drift. Both
belong to "how it stays true" (§4.3).

- **Tooling:** Playwright `toHaveScreenshot` in a `web/tests/visual/`
  suite run by a new `just visual [update]` recipe. Two sources:
  (1) every `/_styleguide` section in both themes, at desktop and
  390px (deterministic: pure fixtures); (2) the six key views on the
  seeded journey server (port 8891) with a frozen clock
  (`page.clock`), volatile regions masked (relative times, live dots),
  and animations disabled through the reduced-motion emulation. Pixel
  threshold `maxDiffPixelRatio: 0.001`. Linux and Chromium only, with
  the bundled Plex/JetBrains fonts, so renders are reproducible. The
  ad-hoc `tests/journey/*-capture.mjs` scripts stay for review
  evidence pairs and are not the regression gate.
- **When baselines refresh:** never automatically and never in CI.
  A lane that changes visuals on purpose runs `just visual update`,
  and the diff images go into the review. The reviewer approves the
  new baseline as part of the code review. The first full baseline is
  taken **at the end of S1b** (the refresh changes everything before
  it). Each zone lane refreshes only its own views.
- **Owner-gated:** where the PNGs live (call 11.9). Committed in git
  (about 120 images, a few MB, reviewable in diffs) or generated into
  `_work/` and compared against a pinned artifact.

### 8.5 Live-update UX: IN this change (folds into §6 and §7)

- **Facts:** `stores/live.ts` is the SSE reader (fetch-based, topics).
  Its consumers are the testruns view, the report and the case panels.
  `tor-counter-flash` and `RefreshStaleNote` exist; nothing decides
  what deserves motion, a toast, or silence.
- **The rule:** classify every live event by **where the thing is
  relative to the user**:

| The event is about… | Treatment |
|---|---|
| an item **visible** on screen changing state (a run finishes in the runs list) | update in place: the status capsule crossfades (120ms), changed counts flash once (§6.2 data tier). **No toast** |
| a **new item** entering a list being viewed (a new testrun) | at top of a time-sorted list with the user at scroll top and not hovering: insert with a one-time `accent-bg-subtle` flash. Otherwise **never shift rows under the user**: a "3 new testruns · Show" pill appears at the list top (`ui/TorNewItemsPill`) and inserts on click |
| the entity **open in detail** (a defect re-triaged while open) | update in place plus a quiet line in the detail header, "Updated just now · Show changes", for 6s. If the user has **unsaved edits**, never overwrite: an inline "This defect changed. Reload · Keep editing" banner |
| something **off screen** the user cares about (their testrun finished, a mention) | a toast, coalesced to at most one per 5s ("3 testruns finished"), queued during zen |
| anything else | silent |

  The connection state shows on `ui/TorLiveDot` (the one dot; the
  surfaces that show liveness adopt it, and there is no separate shell dot): spring + pulse
  = live, muted + "Live updates paused, retrying" = reconnecting (the
  `RefreshStaleNote` copy). Polling-based refreshes follow the same
  table. Implementation: `composables/useLiveList.ts` and
  `useLiveEntity.ts` plus `ui/TorNewItemsPill` in slice S-L, adopted
  by the runs list, the defects registry, the cases list and the
  report (four uses, so it clears the extraction bar).

### 8.6 The S6 zone-migration rulings (recorded with the why, 2026-11-23)

- **The `?fs=` rungs are GLOBAL, not report-scoped.** The
  fix-attachment-back hash segments (`#att=`, `#full=result`) were the
  report route's own grammar; S6 migrates all four §7.8 artifacts onto
  the `CHROME_FLAGS` query grammar — AttachmentChip, TracebackView,
  DescriptionSection and RunGlobalsFold call `useOverlayRoute`
  directly on every host (report, compare, the external view), and
  the `reportOverlay` provide/inject contract is DELETED. Why: the
  `fs` flag works on every route by design; a chip that opens the
  same preview on three surfaces through three mechanisms is the
  drift the design system exists to kill.
- **A fifth kind joins the rung vocabulary: `?fs=globals:<id>`.**
  RunGlobalsFold's full body (the audit's "wrong rung" row: a trapped
  dialog for READING) is a fullscreen artifact like the other four;
  the kinds are the callers' vocabulary (§7.4), and the run-level
  error artifact needs its own key.
- **The `#summary` rung composes like the old rungs did** (§7.8's
  audit row): push on open, replace on dismiss, selection writes drop
  it — the reader shares "the run overview" and Back closes it.
- **The pill governs the FLAT list and gates the TREE refresh.** The
  report's live adoption (§8.5) routes every background true-up
  through `useLiveList.classify`: updates settle in place, arrivals
  land only at top-of-newest-first with the pointer clear, and while
  the pill HOLDS arrivals the tree's own live re-read (report-v3 item
  7's law) is HELD with them — the reveal merges the rows and re-reads
  the tree. Why: §8.5's never-shift law and item 7's live-ordering law
  collide on the tree; holding both behind ONE reveal keeps both true
  (the tree's files are add-web-scale's, re-ruled when it lands).
- **The connection dot sits in the report's headrow** (`TorLiveDot`,
  the run's lifecycle badge beside it says WHAT is live); the
  new-items pill rides the sticky filter cluster (always visible,
  never shifting rows).
- **The compare verbs registered into `ui/keys.ts`** (CompareShell,
  scope surface: j/k/arrows rail, b base, d/s view) — this is the
  §7.6 re-ruling: App.vue drops the compare routes from the interim
  gate, and the global grammar (`f` zen, `?`, `/`, `g`) wakes on the
  compare surfaces. The defects routes stay gated until S4.
- **useOverlayRoute's seed gained the cancelled-replace retry** the
  old view-level dance carried (the fix-attachment-back must-fix 2):
  vue-router resolves aborted navigations with a NavigationFailure,
  never rejects — without the retry a concurrent boot write (the att
  reveal's tab replace) silently eats the base entry. S6's migration
  inherited the obligation; the composable is its one home now.

### 8.7 The S6 fix-round rulings (the opus review, 2026-11-23)

- **The old hash rungs are DROPPED, not aliased.** §7.4's alias law
  covers the CHROME flags (`nav=0`, `?zen=1` spellings — page MODES
  a wall screen keeps for months); the artifact rungs are the
  report's internal spelling of one shareable state, and S6 re-homed
  the whole family to the query. Reading `#att=`/`#full=result` back
  in place would mean an overlay that CLOSES by rewriting the shared
  spelling (the hash segment must drop on close — the alias would be
  a lie), across every fs host (the chip, the view, the fold). The
  ruling: a stale rung parses to nothing (reportHash's tolerance
  law), the PRIMARY fact of every old link — the `#<rid>` selection —
  still works, and the reader re-opens the artifact with one click.
  §9's how-to documents `?fs=` links as the contract going forward.
- **`navcol`'s shown state is the flag's ABSENCE.** The compare
  column toggle hides with `navcol=0` and shows by REMOVING the flag
  (plus dropping the legacy `nav=0` alias in the same patch);
  `navcol=1` would be an unread third state. `flagValue`/`offValue`
  (lib/chromeFlags) are the two literal builders — L20's shape.
- **Both first-entry seeds carry the hash.** useOverlayRoute's and
  useZen's §7.3 dance (`replace` the base, `push` the deep link)
  passes `hash: route.hash` on both steps: vue-router never inherits
  the current hash into a query-only location, and a shared
  `?fs=result:<rid>#<rid>` or `?zen=1#<rid>` link lost its selection
  on load until this ruling (zen's enter/exit carry it too — the
  hand-back note to S-N's file).
- **RunSwitcher's focus-out close is RESTORED, component-scoped.**
  The TorPopover migration retired the old engine's focusout relay
  and the close path was silently lost (the review's item 4): Tab
  past the footer left the popover open. The relay rides a
  component-scoped `@focusout` on the panel (never a document
  listener — L4's one outside-click engine stays TorPopover's);
  engine-level focus containment (TorPopover owning it for every
  consumer) is the hand-back to the layers lane.
- **TorFullscreen gained the exit-fade RETAKE** (mirroring
  TorPopover's opus-review fix): `open` flipping true while the 320ms
  shrink runs (the seed's base-entry dance, a fast Back-Forward)
  cancels the close and takes the layer back — the old guard skipped
  the open and the panel sat closed under a truthy `open` prop.

### 8.8 The S4 zone rulings (recorded with the why, 2026-11-23)

(§8.7 was claimed by S6's fix round in the same tree — this section
is S4's; the sequencing the review flagged.)

- **THE `f` RE-RULING, restated as the surface's law:** `f` is NOT
  free on the defects routes — with a subject open it is MARK-FIXED
  (the surface binding, gated on `detailAccepts`), with no subject
  the GLOBAL `f` (zen) answers. The letters are gated through
  `detailAccepts` so every detail letter falls through to the global
  grammar when no subject answers it — and a LOADING defect owns its
  letters too (the press consumes without acting; it never leaks to
  the zen toggle mid-load).
- **The pill only classifies LIVE loads** (§8.5's adoption edge): a
  refresh classifies arrivals only when it came from the SSE
  true-up (`scheduleLiveLoad`/`onResume`); a reload the USER caused
  (a search, a filter, a scope switch, a confirm's refetch) renders
  everything it matched. Why: the pill's whole premise is "rows the
  user did not ask for" — holding newly-matching rows behind an
  "N new" pill after the user CLEARS a filter, or masking a defect
  the user just confirmed into existence, hides the result of the
  user's own action.
- **ZEN NEVER CARRIES WIDTH** (§7.6's "remembers state", restated
  for F2): the full layout is the WIDTH KEY's fact alone
  (`?full=1`); entering zen with the split open keeps the split,
  opening a row in zen keeps the registry list. The one legacy
  carry: a bare `?nav=0` (the bookmark spelling without `&full=1`)
  still means full width, READ ONLY on defect-detail — the route
  where the alias is legal; the registry never lets a query alias
  flatten the split.
- **The no-total pager ruling, extended to CaseRunGroups:** a paged
  surface whose envelope carries an honest total pages with
  TorLoadMore (§5.2's one copy — the shared bare "x of y" counter);
  one whose cursor walk has NO total adopts RunsSurface's
  ghost-button anatomy (§5.2 minus the impossible count) with the
  surface's own testids. The "cases" noun stays on CRG's completion
  line ("N of M cases shown") — the shared counter is bare by §5.2's
  law, and a noun slot would fork TorLoadMore's anatomy. (Host note:
  CompareModeView's `page?.total ?? groups.length` fallback is S6's
  file — flagged to that lane; the falsified total hides the pager
  exactly the way this ruling forbids.)
- **The generated help sheet's TRUTH LAW:** a key a live surface or
  top-layer binding owns is TAKEN — the global grammar's same-key
  entry is hidden from `?` (the sheet lists what the key DOES, and
  the surface wins the sheet the way it wins the dispatch); shifted
  letters spell `Shift+X` (never a bare capital beside its lowercase
  sibling). The help sheet itself became a MODAL layer (TorDialog):
  the registry yields every surface binding under it, and the
  sheet's own `?`/Esc close through the stack.
- **Esc in an EMPTY field walks the ladder:** the old map ignored
  every key while focus sat in an editable field; the registry's
  filter law passes an empty entry's Esc (a valued one consumes it
  to clear itself), so Esc now closes the sheet/lane/detail chain
  from inside an empty search box. It fits §7.3's filter law —
  recorded here because it is observable behavior change.
- **The Esc gate MIRRORS the ladder, step for step:** `escAvailable`
  returns true only where a rung exists (the sheet, the lane's
  closables, the open detail); an error banner or the filter
  EDITING overlay — neither has a rung — no longer claims the press.
  Why: a claimed-but-unanswered Esc is swallowed, and zen's Esc exit
  never fires (a background reload failing while in zen was enough).

### 8.9 The S6b zone rulings (recorded with the why, 2026-11-23)

- **THE BAR'S ANCHORED POPOVERS RIDE THE STACK, NOT THE TELEPORT**
  (the L4 waiver, the one in `known/S6b.json`): TorFilter's picker/
  cond/save/named panels push a NON-MODAL TRANSIENT LAYER (manual
  `pushLayer`, `opener: null`) so Esc, Back and every confirmed route
  change close them through §7.3's one owner — but the panel DOM
  stays in-root under the bar, because the fix-filter-unification
  geometry law pins measured in-root overlays (the +N fit, the inline
  in-dialog variant) and ~40 spec reads find them through the
  component tree. TorPopover's shared outside-pointerdown engine only
  closes TELEPORTED panels, so the bar's one document listener stays
  local (waived, counted 1). TorGroupByPicker and TorFilterQuickChips
  — single-trigger pickers with no inline variant — ride REAL
  TorPopover (the RunSwitcher pattern; their specs read the teleported
  panel through the document). The anchored panels also lose their
  hand-rolled `role="dialog"` (L17): the layer carries the open/close
  semantics, and the picker's own combobox/listbox roles remain.
- **THE ZEN BOARD KEEPS THE TAB STRIP AND THE SLIM HEADER** (§7.6's
  "tab strips stay", made concrete): `DashboardsShell` renders
  `DashboardTabs` unconditionally — the strip and its right cluster
  (⟳ · ⛶ · Edit) survive zen exactly as the report's headrow does,
  while `DashboardBoardView` keeps swapping its normal header for the
  slim BoardBareHeader and the filter bar stays the header's
  read-only chips (a wall screen's verbs, not a trap: the strip
  carries them). The zen exit (`zen.exit()`) drops only the
  chrome-off flag — `tv` stays (§7.6's exit rule; the old exitBare
  wrongly dropped it).
- **THE EMBED SNIPPET SPELLS `?embed=1`** (§7.4's table, enforced):
  Copy-embed-code stopped spelling the zen alias into iframes — an
  iframe wants the bare form, and `embed` is the one flag that means
  it on every route.
- **THE BOARD'S ESC RUNGS RIDE THE REGISTRY**: focus-in-place is a
  SURFACE binding above zen (the narrower escape first); the zen
  exit itself stays the global binding's. The blanket pre-registry
  text-entry guard retired with the window listener — §8.8's
  empty-entry law governs (a VALUED field consumes Esc; an empty
  one walks the ladder), and `boardFullscreen.spec` was updated to
  the new contract.

---

## 9. The rollout (becomes tasks.md)

**Slicing rule: primitives land centrally, then migrations go zone by
zone.** A zone lane applies *every* primitive and law in its zone in
one pass: ids, popovers, copy, pager, meta lines, empty notes, the
§5/§6 migrations (raw motion values to tokens, layout transitions to
transform, local keyframes to the shared set, non-heading 600s to 500,
ad-hoc tracking to tokens, focus outlines to the one ring, local live
dots and count flashes to the shared ones), **and** the §7.8 ladder
migrations in that zone, all gated by the ratchets. Slicing by
primitive would have every lane touching every file (rule 3).

**The zones are not in this table.** They live in
[`zones.md`](zones.md) as glob lists per slice and phase, checked by
`scripts/check-design-zones.sh` (task 0.4). The checker requires that
every tracked `web/src` file has exactly one phase-E owner and that the
slices of a phase are disjoint. The check passes on the 2026-11-22 tree.
The "Zone" column below is a summary. Where it and `zones.md` disagree,
`zones.md` wins.

| Phase | Slice | Content | Zone (summary; `zones.md` is law) | Depends on |
|---|---|---|---|---|
| A | S1 foundations | `lib/entityId.ts`, `lib/clipboard.ts` (the §2.3 layer-aware fallback), `lib/stateTones.ts`, `EMPTY_VALUE` + `runNameTail` in `lib/format.ts`, the single status label map in `statusPalette.ts` (StatusChip/StatusLabel read it); old identity libs become re-exports; unit tests; `statusContrast.spec.ts` extended to every stateTones pair (§8.1) | the listed lib files, StatusChip, StatusLabel, their tests | spec review |
| A | S1b visual language + motion foundations | §5/§6 tokens, the reduced-motion block, light overlay tint; shared keyframes, `<Transition>` presets, `.tor-eyebrow`, the outline ring (1px/2px, candidate D) + the inset ring with the `--tor-ring`/`--tor-row-mark` composition, the 323-rule legacy outline sweep, pane shadow retired, in `base.css`; `LoadingSkeleton`'s shimmer onto the shared keyframe; `.tor-no-motion` in `useTheme`; ECharts `MOTION`; the `just visual` recipe and suite skeleton. Before/after pairs of 6 key pages × 2 themes + ours-vs-awesome pairs; ends with the first visual baseline | styles, `useTheme`, the two chart libs, `LoadingSkeleton`, the synced `internal/reports/assets/brand.css`, `justfile` (append), `web/tests/visual/**` | spec review (parallel with S1) |
| B | S2 primitives + gates | `ui/layers.ts` (stack, Esc, the position-delta Back guard core, containers, inert set, focus), `composables/useLayerRouter.ts` + the `installLayers(router)` call in `main.ts`, `ToastStack` teleported to `#tor-toasts` and the `#tor-live` region, `ui/TorPopover`, `ui/TorEntityId` (none/link/copy), `ui/TorCopyButton`, `ui/TorLoadMore`, `ui/TorMetaLine`, `.tor-empty-note`; `/_styleguide` (glob-collected sections, fixtures); `web/STYLEGUIDE.md` + `web/styleguide/*.md`; `designSystemLaw.spec.ts` (L1 to L20, per-slice known lists, waivers, the two-sided fixture test); axe; component tests | `ui/**`, styleguide, `main.ts`, `routes.ts` (the route), `ToastStack.vue` (the teleport **and** the `tabindex="-1"`-while-a-modal-is-open containment edit, round-2 fix; the coalescing and zen queue stay S-L's), `base.css` (append), `web/package.json` (`@axe-core/playwright`), `justfile` (append) | S1 + S1b |
| C | S3 entity cards | `components/entity/**`, `ENTITY_CARDS` provided **in `main.ts`** (never App.vue), `action="card"` in `ui/TorEntityId.vue`; `DefectStatusGlyph` added under `entity/` with the old defects file left as a re-export shim (zones rewire their imports; S7 deletes it); DefectTooltip replaced at its one site, then deleted | `entity/**`, `ui/TorEntityId.vue`, `main.ts`, DefectTooltip, `ComposedResultDetail.vue` (that one site), the DefectStatusGlyph shim | S2 |
| C | S-N navigation + presentation | `ui/TorDialog`, `ui/TorSheet` (DetailSheet becomes a re-export shim), `ui/TorFullscreen` + `useOverlayRoute` (`?fs=`, the base-entry rule), `useSelectionRoute`, `useZen` + `ui/TorZenPill` + the `.is-zen` class, `lib/chromeFlags.ts` (`chromeOf`, `CHROME_FLAGS`, `withFlags`), the two `embedMode` clauses removed, `ui/keys.ts`, the Back-guard journeys; **the how-to page** `docs-site/docs/guides/web-navigation.md` + its `docs-site/sidebars.ts` entry | the listed `ui/` files, the composables, `chromeFlags.ts`, **`App.vue`** and **`routes.ts`** (S-N is their only phase-C owner), the docs page and nav | S2 (parallel with S3) |
| D | S-L live updates | `useLiveList`, `useLiveEntity`, `ui/TorNewItemsPill`, `ui/TorLiveDot` (the one dot; there is no shell dot), **all** of the toast pipeline (coalescing + the zen queue; this resolves the N.5/L.3 double claim), CounterBar's flash, RefreshStaleNote states; the pill section of the how-to page | those files, `ToastStack.vue`, `stores/live.ts`, `stores/toast.ts` | S2 + **S-N** (it reads `useZen`) |
| E | S4 zone: defects | `components/defects/**`, `DefectsView`, `useDefectsRoute` → `useSelectionRoute`, `useRegistryBulk`: every primitive and law; IssueComposer + KeyboardHelp → TorDialog; zen writers/readers; keymap → `ui/keys.ts`; live registry + open defect | bucket `S4` | S3 + S-L, **after `fix-mobile-defects-comments` commits** |
| E | S5 zone: runs + cases + milestones | runs, cases, case, milestones, analytics, `markdown/**`, the metric components; `window.confirm` → TorDialog; live runs + cases | bucket `S5` | S3 + S-L, **after `fix-case-view-parity` AND `fix-mobile-defects-comments` commit** (the mobile lane owns `TorMarkdownEditor` and `CaseCommentsPanel` today) |
| E | S6 zone: report + compare | `components/report/**` (incl. `ResultDefectsTab`, **not** S4's), compare views, `reportHash` (`#summary`), `detail-chrome.css`; `?fs=…`, RunGlobalsFold → TorFullscreen, hide confirm → TorDialog, zen on report + compare, compare `?nav=0` → `?navcol=0`; live report; ours-vs-awesome pairs | bucket `S6` (the two tree files stay `SCALE` until `add-web-scale` hands them over) | S3 + S-L, **after `fix-case-view-parity` commits** (it changes `SplitDivider` and the report shell) |
| E | S6b zone: filters + nav + dashboards + settings | filters (popover core only), nav, ToolbarMore, FilterHelpDialog, dashboards, settings, the shell views; dialogs → TorDialog (reveal dirty guard), drawers → TorSheet, board zen writers/readers; MySessions/MyTokens show no ids (§3.1); `dashboards.md` updated to `?zen=1` | bucket `S6b` | S2 + S-L, **after `fix-case-view-parity` commits** (it reuses the report filter-bar patterns) |
| F | S7 relocation + closeout | `git mv` of §2.4 generics + import rewrite; delete the identity libs, `useFocusTrap`, the defect testid aliases, the DetailSheet shim; every known list asserted empty and the waiver totals reported; root DESIGN.md pointer; AGENTS.md line | repo-wide, single owner | S4 to S6b committed; **`add-web-scale` committed or owner-paused with no open diff; `add-command-palette` with no open web diff** |

**Own changes this document spawns** (§8): `add-web-scale` (zone
`SCALE`; measurement and tree from phase A; list windowing after S2,
§8.2), `audit-web-a11y` (after S7), `add-command-palette` (after S-N;
it carries its own Go, SQL and migration side, §8.3).

Each zone lane's gate is: `just check`, `just journey` (its surfaces,
including its real-surface zen no-remount and flags journey, §7.6),
`just visual` (its views, a deliberate refresh where it changed
visuals), its own `known/<slice>.json` entries removed
(and its own waiver counts exact),
`check-design-zones.sh <slice>` clean on its diff, and screenshot pairs
at desktop and 390px.

**Reviews per THE PIPELINE LAW** (review M7). Every slice gets the
fresh-context code review. The **opus UX review** is added for every
slice that changes what users see or how they move: **S1b, S2, S3,
S-N, S-L, S4, S5, S6, S6b**. The zone migrations are UX work, because
they change ids, popovers, motion, focus and history on real pages.
Code review is **opus** for S1b, S2, S3, S-N, S4, S6 and S6b (new
interaction primitives, or history, layer and zen migrations on
complex surfaces). It is **sonnet** for S1, S-L, S5 (mechanical
replacements on simpler lists) and S7 (a mechanical move).

---

## 10. Decisions log (with reasons)

1. **Components in `ui/`, not more CSS classes:** ids, popovers and
   copy own behavior and aria. A class cannot carry a live region or
   focus return.
2. **One `action` prop:** touch has no hover to separate two actions
   on one element. Secondary actions live in the card.
3. **Naive `NPopover` as the engine:** it is already installed and
   themed. No third engine.
4. **Cards are lazy T3 components behind an injected registry:**
   keeps `ui/` domain-free (L5), keeps card code out of pages that
   never open one, and makes a new kind one file.
5. **Ids are 12px, never truncated:** readers quote them in tickets.
   They are content, not decoration.
6. **Vitest ratchet gate over ESLint rules:** the existing house
   pattern; lands before migration without a flag day.
7. **Zone-sliced migration:** honors rule 3 and the two in-flight
   lanes (fix-mobile-defects-comments, fix-case-view-parity) that own
   defects and case files today.
8. **Not extracted (yet):** section headers, tables and sort headers,
   key-value grids, a virtual list. No third use of identical anatomy
   was found; they are reconsidered when one appears.
9. **Flat panes, shadows only for floating layers:** one reading
   rule (shadow = on top, Esc closes it) and the hairline precision
   that is Testorama's character.
10. **Spring means live, never passed:** gives the brand color one
   job and keeps the status-vs-brand law intact.
11. **The two-tone id:** the tail is the only part that distinguishes
   one id from another, so it gets the ink.
12. **Motion via tokens only:** reduced motion is enforced by the
   token block, so it is only as good as token coverage (L10).
13. **No overshoot springs:** impeccable bans bounce. Expo-out gives
   the settle without the wobble.
14. **Height snaps, content moves:** collapse/expand never animates
   height, and the eye still gets the reveal.
15. **Three open verbs, one layer stack:** every bug class in §7 (Back
   leaving the page, Esc closing two things, focus lost) comes from
   each surface deciding alone. One owner makes the order provable.
16. **`inert` as the one containment engine, Naive's trap off,
   popovers teleported into their layer:** native, robust under nesting
   (every non-top body child goes inert), and it removes the Tab-wrapping
   JavaScript that four engines reimplement. Two traps (Naive plus
   `inert`) fight as soon as a picker teleports outside the modal card,
   so only one runs.
17. **Back closes non-URL layers through the router guard, not fake
   history entries:** no history pollution, and a shared link never
   reopens a dialog. The price is the first-entry limit (§7.3): a
   non-URL layer on a tab's first entry cannot catch Back. URL-backed
   deep links avoid it with a real base entry, and dirty layers arm
   `beforeunload`.
17b. **The traversal test is the `history.state.position` delta:** it is
   synchronous inside `beforeEach`, it needs no popstate listener racing
   vue-router's own, and its sign separates Back from Forward.
18. **`?nav=0` stays embed on the report; zen is `?zen=1`; the board's
   and the defect's `?nav=0` are read-only zen aliases:** the embed is an
   external contract (iframes, the parity harness), while zen is a
   user mode with an exit. The board's `?nav=0` was always used and
   documented as the user mode, so it keeps that meaning under the zen
   name (review M1), and `?embed=1` is the bare board for iframes. One
   flag carrying both meanings is why the board and defects grew private
   variants.
19. **Zen is a flag on the same route, not a new route:** no remount,
   so state survives by construction.
20. **Dialogs are never in the URL:** a link must not open a form or a
   confirmation. Fullscreen artifacts are, because "look at this
   trace" is a real link people send.
21. **The a11y gate now, the audit later:** gates protect the
   migration; the audit should judge the finished primitives.
22. **Scale is its own change and measured first:** virtualization is
   expensive to get right (focus, find-in-page, AT). Only views that
   fail a budget get it.
23. **Key registry in, palette out:** the registry is shared
   infrastructure the layer stack and zen need now; the palette needs
   a server index and is a feature.
24. **Never shift rows under the user:** a live insert under a pointer
   is a misclick. The pill turns it into an explicit act.

---

## 11. OPEN OWNER CALLS (defaults ship if unanswered)

1. **Result id prefix.** Results (`res_`) are shown today raw or
   front-cut. Default: **`RES-` + last 7**, the same law.
2. **`/_styleguide` in release builds.** Default: **shipped, unlinked,
   lazy chunk**, so the journey and visual suites and designers can
   reach it on the demo. Alternative: dev-only.
3. **The null-value mark.** Default: **`—` survives only as the
   single data mark `EMPTY_VALUE`** (with a screen-reader word "none"),
   since it is a glyph and not prose. Alternative: an en dash `–`.
4. **Hover preview on card ids.** Default: **on** (300ms delay, fine
   pointers only). Alternative: click-only cards.
5. **Relocation timing (S7).** Default: **after S4 to S6b**, as one
   quiet-window slice. Alternative: keep the generics at their current
   paths (no churn, but two homes for primitives indefinitely).
6. **Pane shadows retired (§5.1.1).** Default: **retired**. It is a
   one-token revert if the owner prefers the lift after the S1b pairs.
7. **Real screen-reader passes (§8.1).** Default: the agent lanes ship
   `ariaSnapshot` proxies and a written SR test script; **a human runs
   NVDA and VoiceOver** on the six pages before `audit-web-a11y`
   archives. Who, and on which platforms?
8. **Priority: scale vs design system (§8.2).** Default: **run
   `add-web-scale`'s measurement in parallel with S1** (no zone
   overlap) and its tree virtualization before S6. Alternative: the
   design system first, scale after S7.
9. **Visual baselines in git (§8.4).** Default: **committed** under
   `web/tests/visual/__screenshots__/` (about 120 PNGs, a few MB,
   reviewable). Alternative: generated into `_work/` against a pinned
   artifact (smaller repo, weaker review).
10. **Zen key and name.** Default: the word **"Zen"** in the UI, key
   **`f`**. Alternative: "Focus mode", if the owner prefers a plainer
   word.
11. **Board `?nav=0` → zen (URL contract change; round-2 call).** The
   board's `?nav=0` becomes a read-only zen alias of `?zen=1`, and
   `?embed=1` becomes the bare board for iframes; `dashboards.md`
   documents the change and old links keep working indefinitely
   (§7.4). Default: **ship the alias as decided**. The owner is asked
   because it is a user-visible URL contract change: on the owner's
   word, the board keeps `?nav=0` as the bare embed instead and zen is
   reachable only through `?zen=1`.
