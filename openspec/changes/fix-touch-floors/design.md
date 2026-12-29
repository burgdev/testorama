# Design: fix-touch-floors

Measured on `main` `e5f32288`, one build, one seeded world, Chromium's touch
emulation, light theme, 390 by 844 and 820 by 1180. The logs, the scripts, the
readings and 215 before shots with their sums are in
`~/.tmp-ci/touchfloors-spec-logs/`.

## How it was measured

From a control's centre, four walks of 1 px while `document.elementFromPoint`
answers with the control (a control nested inside it does not count). 80 views at
both widths; every kind of trigger, tab and opening verb was pressed and what opened
was swept. Then each menu's items at 390, and the sign-in form.

A size below is the painted box, width by height, at its best place. The hit equals
the box within 1 px unless the row says otherwise. "i" marks an icon-only control.

A second pass put the house band on every short control and read three things: what
it reached, who took the point where it stopped, and whether 25 points inside every
control's own paint still answered to it.

## Rulings

**R1. The floor.** Under `(pointer: coarse)` a tap lands on a control over at least
44 px of height; an icon-only control over 44 px of width too. A control with visible
text keeps its own width (the standing rule). Three things are exempt: a disabled
control; a link inside a sentence; a link whose whole row opens the same page (the
run's name in Test runs: a tap at the row's foot opens the report, checked), for
there the row is the target and R7 holds.

**R2. The look stays.** With a mouse nothing moves. Under a coarse pointer a control's
painted box stays too, but for three things: a row that is itself the control grows
to the floor (R6, R7, R8); an icon in a cluster stands 44 wide, its height kept (R5,
the standing rule); and the room between controls (R3).

**R3. A band never takes a neighbour's tap.** Every point inside a control's own paint
answers to that control. A control that stands ON a row or in a field (a row's menu, a
filter's verb) is no neighbour of it: it keeps its paint and its hit area there. Today's rule for the band is silent on it, and the band
breaks it wherever controls stand closer than the band reaches: the later one wins.
The cure is room under a coarse pointer, never a shorter band. It already happens
once on `main`: on the phone report the status chips' band covers the lowest
5 px of the quick chips.

**R4. The family carries the band.** `.tor-btn` and `.tor-verb` get `.tor-hit`'s rule in
`base.css`, by selector, under the same media query. One rule; 48 files wear the family;
it cures the dialogs' feet, New project, Create, Detach, Hide, Confirm, Show more.
Sites that also wear `tor-hit` keep it: the same rule twice is harmless. No
rule in the sheets gives a `.tor-btn` a `::before` today; a unit cell keeps it so.
Its cost is in two places, and is paid in this lot. On the test case page the Detach
rows stand 24 px tall and 4 px apart at 820: with two links 5 of 25 points of a Detach
go to the one below, so each row stands 44 under a coarse pointer. In Settings, Labels, Confirm and
Hide wrap onto two lines with no gap at 390, and 8 of 25 points of Confirm would go
to Hide. Their cell gets the room.

**R5. The square.** `tor-hit-square`, one new modifier beside `tor-hit`: the band
reaches 44 px in both directions. For an icon-only control with nothing to press
beside it. `RegistryLane`'s refresh already draws this by hand and keeps its copy.
Where another control stands beside it the icon stands 44 WIDE by its box instead,
the standing rule (`STYLEGUIDE.md`, "A11y floors"). The standing requirement allows
the box alone; the delta names both forms.

**R6. The shell.** The theme switch, the build info button and the brand mark take the
square; the account chip takes it when it shows its icon alone, else the band. The two
at the top right part by 16 px instead of 12, or their squares meet. The rail's items
stand 44 by their box (40 today): stacked rows. The section crumb takes the band; on a
phone its own `overflow: hidden` clips it, so the cut moves to the label inside. The
run's crumb on compare (`crumb-run-link`) clips itself the same way: the same cure. The
top bar takes 8 px of block padding: 48 px stays 48, and where the trail wraps (a
board at 820: 75 px) the first line's band is no longer cut by the window's edge
at 40. That bar becomes 83.
The rail's space button (drawn with a second space) takes the square and, like the
build info button, 6 px of block margin, so it covers no neighbour.
Rejected: a 44 px box on the crumb. The bar grew from 48 to 53 on every phone board.

**R7. A row that is a control stands 44.** `TorListRow` under a coarse pointer: one
floor of 45 px, because a row wears a hairline (the primitive's `separated`, or its
host's own border) and its stretched link starts under it (at 44 the link read 43; a
Test cases row sits on a half-pixel and reads 43 there too). Projects and spaces go from 40 to
45, the boards' list from 34 to 44, Test cases from 43.7 to 44 (its verb answers over 43
today). The defect rows are taller already. Test runs' rows go from 41 to 45: 18 rows take 858 px at 44, where they
took 824; at 45 a little more. The first row stays at 242 px. The virtual lists' estimates
(42 and 44) stay: measured rows replace them.
The floor reaches every non-tall li host of the primitive, named or not: the
milestones' narrow rows (below 1024, no stretched link of their own) and the storage
list's rows wear it too — their rows are not themselves controls. This extends the standing `TorListRow`
heights for a coarse pointer alone; the primitive owns the rule, no host sets a height (L30).

**R8. The sort menus.** `RunSortMenu` and `RegistryLane`: Ascending and Descending
become `role="menuitemradio"` with `aria-checked`, no longer `aria-pressed`. The
role brings the 44 px box from `base.css`'s own rule and ends the critical
`aria-required-children` finding on both. Test runs' menu gets the arrow keys
Defects' has: `popoverKey` moves from `RegistryLane` to `lib/popoverKey.ts` and both menus
read it. On `main` the Test runs menu opens with focus on the panel, where an arrow does
nothing, so it also takes Defects' focus move: the checked key, else the first. In both
menus the walk includes the pair. The pair always holds one checked item; the keys hold
one, or none where Defects is sorted by a column its menu does not list (Title, Category).

**R9. The dot.** A loading line draws no live dot: the dot says live, and
a part that waits is not live. `fix-loading-states` lot 3 takes the dot away;
nothing here touches it.

**R10. The views.** Lots 2 and 3 give each control of their tables one of four cures:

| Cure | When |
|---|---|
| B, the band | text control, 44 px free above and below |
| S, the square | icon-only, nothing to press beside it |
| W, 44 wide by the box, plus the band | icon-only in a cluster |
| G, room, then B | rows or wraps closer than the band |
| X, the 44 px box | the control IS a stacked row or a tab |

THE LET-THROUGH: a scroller that clips (`.rp-quick-scroll`) takes block padding and gives it back as
negative margin, so nothing moves and the band is let through.

**R11. No new gate on prose.** The proof is the sweep over the live page, never a scan
of class names: 77 kinds would wear the class and still fail.

## Lot 1, measured

The CSS of lot 1 was injected on the same build: every value in "after" is read, not
computed, but where it says so. No band of lot 1 took a point of a neighbour's paint, and a board did not
scroll sideways at 320 or 390. Two bands that are on `main` already do take some: the
run switcher's over compare's zen button at 390 (lot 2), and "Show changes" over a
defect's More (lot 3).

| Control | Where | Today | After | By |
|---|---|---|---|---|
| Cancel, Create, New project, Save, Reset | dialogs, page heads, forms | 28 tall | 44 to 45 | R4 |
| small verbs: Keep, Hide, Confirm, Show more, dry run | lists, Settings | 24 tall | 44 to 45 | R4 |
| Clear the filter (`.tor-verb`) | empty lists | 21 tall | 44 | R4 |
| Detach (i) | test case, result's Defects | 34x24 | 44x44 | R4, R5 |
| Detach, asked | same | 64x24 | 64x45 | R4 |
| Retry (`TorErrorState`) | every failed list | 82x34 | 82x45 | band |
| Retry (`TorResourceState`) | every failed page | 80x33 | 81x44 | band |
| copy icon (i, `TorCopyButton`) | result head, id card | 24x24 | 44x44 | R5 |
| the dialog's cross (i, `TorDialog`) | every dialog | 28x28 | 44x44 | R5 |
| "?" (i, `TorPageHeader`) | page heads at 390 | 26 wide, hit 26x44 | 44x44 | R5; a head with actions gives the description row 12 px (R3; the rule sits in `base.css`, the primitive keeping its one tier line) |
| "Open global variables" and its like (`ScopeEmptyState`) | Settings | 28 tall | 45 | band |
| theme switch (i) | every page | 30x30 | 44x44 | R6 |
| account chip (icon form) | every page | 32x28 | 44x44 | R6 |
| build info (i) | the rail at 820 | 32x32 | 44x44 | R6 |
| the brand mark | the rail at 820 | 40x36 | 44x44 | R6 |
| rail items | 820 | 40 tall | 44 | R6 |
| the rail's space button (i, `App.vue`) | the rail with a second space | 32x32 | 44x44 | R6 |
| Dashboards crumb | a board | 27 tall | 45; 44 at 820 | R6 |
| the run's crumb (`App.vue`) | compare at 820 | 153x27 | not injected live | R6 |
| project and space rows | their lists | 40 tall | 44 to 45 | R7 |
| board rows | Manage dashboards | 34 tall | 44 | R7 |
| test case rows | Test cases | 43.7 tall, hit 43 | 44 | R7 |
| "×2" (`ComposedResultDetail`) | the result's History | 47x20 | 47x45 | band; the rows stand 12 px off the filter bar (R3; lot 2: the filter field's bands reach into the gap) |
| direction pair | Test runs' Sort | 35 tall | 44 | R8 |
| direction pair | Defects' Sort | 31 tall | 44 | R8 |
| Sign in | sign-in page | 34 tall | 45 | band |
| "Continue as anonymous" | sign-in page, no login plane | 181x30 | 45 | band |
| Exit zen (`TorZenPill`) | zen | 32 tall | not injected live | band |
| a toast's cross (i, `ToastStack`) | toasts | 16x25 | 16x25, hit 44x45 | R5 |

The rail's items and the brand keep their own widths (39 and 40 px of paint in a
56 px rail): the glyph has a text label, hidden for the eye only.

**Confirmed and left:** the report tree's rows (44 at both widths), the comment
editor's Attach (44 to 45), the case page's own "×2" (44 to 45), Attach a defect
(44 to 45), Milestones' three head verbs (44). Of UX32's list, "Report's build link
19" was not found on this `main`, and the defect row's checkbox reads 20 by 45: it is
lot 3's.

## Lot 2: the report, the result view, compare

| Surface (component) | Control and size | Cure |
|---|---|---|
| result head (`TestRunReportView`) | previous, next, open external 30x30 i, 4 px apart | W |
| report controls (same) | Failures, Retry 85x26, wear `tor-hit`, hit 27: the scroller clips | G with the let-through |
| same | filter by tag 24 wide i, hit 24x45 | W |
| same | sort by 40x24 i; "This run in Defects" 22 | W (R1's icon width: 40 is short of 44; the rail stands beside it), B |
| same | Hide run, Cancel 30 | B |
| tree head at 820 (`ResultsTreeSidebar`) | rail buttons 24; Group by 30 | G, B |
| run switcher (`RunSwitcher`) | "Only ref …" 20; Retry and Clear filter 20, the filter's cross 22x22 i (lot 2's review) | B, S; the panel's seams part by 16 (G) |
| result body (`ComposedResultDetail`) | status chips 25; test body head 36; error head 29 at 820; fixtures 24x24 i; run link 18 | G, X, X, W (the subtree toggle stands beside it, R5), B |
| same | "columns" 25 (`HistoryKeyPicker`) | G |
| same | compare with this result 24x24 i (`CompareButton`) | S; at 390 the id chip below stands closer than the band |
| same, the History rows | the "+1" 24x18 (4 defects or more); when the chips' line wraps: the ×2's band over a chip (lot 2's UI review), the chips' bands over the compare square (44x33) and the run link (80x34) above | B; the lines of a row with chips part by 24 (G) |
| traceback (`TracebackView`) | "… more lines" 30 | X |
| defects tab (`ResultDefectsTab`) | Confirm, Dismiss, Add issue 28; Open in Defects 19 | G, B |
| id card (`EntityCard`) | Open in Defects 21 | B |
| external result (`ReportExternalView`) | full report 18 | B |
| compare head (`CompareModeView`, `TestRunCompareView`) | zen, swap 26x26 i; Diff, Side by side 24 | W, G |
| same (`ModeSwitch`, `BaseTrigger`) | History, Matrix, Defect 28; Base 28 | G |
| compare filters (`CompareFilterBar`) | chips 24, wrapping | G |
| compare list (`ChangeList`) | rows 39, group heads 29 | X |
| same (`CompareModeView`) | attempt links 20; base options 29 | B, X |
| pair (`PairHeader`, `CompareSection`, `AttachmentsSection`, `AttachmentPairView`) | previous, next 24x24; section heads 34, 34, 30 | W, X |

The three segmented switches and the wrapped heads are the hard part: at 390 the
compare head stacks four lines a few px apart, and with the band alone each line takes
5 of 25 points from the one above. They need 16 to 20 px between lines, about
45 px of height in all. The lane shoots it and the UI review rules on it (Q3).

## Lot 3: Milestones, the test case, a defect, the lists' heads

| Surface (component) | Control and size | Cure |
|---|---|---|
| Milestones below 1024 (`MilestonesTable`, `MilestoneRowMenu`) | readiness, row menu 24x24 i, returned by fix-narrow-tier-overflow | the title part's clip lets go; W; the band hangs, 12 up and 32 down |
| same | "1 run" 28x16, the band hung from its line upward (a centred one runs under the row, where the next row takes it: 32); readiness census: case names 18, chips 19, run ids 16; the alias chips are text and wear no band | G, B, the band hung |
| test case (`CaseDescriptionCard`, `CaseDetailView`) | Edit 28; Apply mute 32; Open standalone 17 | B |
| comments (`CaseCommentsPanel`, `CaseMembersPanel`, `TorMarkdownEditor`) | Comment 28, Reply 22, edit 18x18 i, Add member 28, Write and Preview 36; the toolbar's tools 38.6 to 42.9 wide i in a short row (44 wide: the bar scrolls) | B, S, X, W |
| links (`CaseLinksTab`, `LinksTab`) | Link 28, type chips 22 | G |
| defect head (`DefectHeader`) | More 44x44, hit 32: "Show changes" takes 12 px; last-runs cells 24x24 i | G, W |
| defect body (`DefectCasesSection`, `OverviewTab`, `SuggestionOverview`) | case link 22, unlink 20x20 i, open signature 22; issue chips 23, wrapped lines 24 apart | X, S, B, G |
| patterns (`SignatureTab`, `RegexHelper`, `CustomRuleControls`) | pattern head 34, helper 24, Replace and Supplement 26, which lot 2 already carries on the shared editor (`PatternEditor.vue`: its verbs' bands and 16 px between wrapped lines; live on the result's Defects tab; the defect page's Signature tab draws them, ruled acceptable by the lot 2 UI review), unmeasured on this page | X, B, G; lot 3 measures the editor's verbs here |
| the signature tab's own (`SignatureTab`, `ServerPreview`) | the twin rows' checkbox 13 i and "Merge here" 24, the bar's verbs 24, a claim's Remove 22, the preview's Merge 24 | S, B; the rows stand 44 and the bar's lines 24 apart (G); staged on the wire |
| the defect page's quiet verbs (`DefectView`, `ActivityTab`) | the feed's Retry 25, the confirm strip's "Edit the pattern" 21, the notice's cross 26x18 i | B, B, S; the strip's link 12 over its verbs; staged on the wire |
| the sentence link (`SuggestionOverview`'s candidate) | a button set as a link inside a sentence | stays: R1's sentence exemption; no fixture draws it |
| the whole-line links (`DefectHeader`'s confidence link, `MuteOverview`'s driving defect) | buttons that are their whole line, unmeasured | owed by `fix-touch-floors-defect-runs` (Returned); no fixture draws them |
| the split strip's cross (`SignatureTab`, `.split-x` 16 i) | one icon in a list of pinned results | owed by `fix-touch-floors-defect-runs` (Returned): reached only through the compare view's one-shot handoff, which no fixture draws, and an unmeasured band may take a neighbour's tap (R3) |
| the defect's Test runs tab (`RunsSurface`, `RunsRow`, `RunsGroupHeader`) | the grouping switch 30, the quiet verbs 25, the run link and the row's main link 36, the carets 26 wide i | owed by `fix-touch-floors-defect-runs` (Returned) |
| issue text (`IssueComposer`) | Markdown, Plain text 26; the option rows 44 | G; the rows keep no gap between them |
| defect rows (`RegistryRow`) | Select mode's checkbox 20 wide i | S |
| Test runs, Test cases, projects heads at 820 (`TestRunsView`, `CasesView`, `DashboardView`) | table and cards 26 (their frame clips), CSV 32, Show hidden 32 | G with the let-through, B |
| Test cases head at 390 (`CasesView`) | the count line clips the verbs' bands, the add token and the filter field | the verbs' bands hang from the top bar; the chip row 3px lower; no height added |
| Settings, Preferences (`SettingsView`, `PreferencesView`) | sections 33, scope 33, sections rail 37, health link 21, the theme choice 32 | G, B, X; the switch's label keeps one line and its row stacks below 1024 |
| zen (`Breadcrumbs`) | the "Projects" crumb 73x22 | B |

Lots 2 and 3 carry sizes that are measured and cures that are ruled, not proven:
each begins by injecting its CSS and reading it, as lot 1 was here. A control whose
cure would change its look goes back to the master.

## Returned

| To | What, and size | Why |
|---|---|---|
| `fix-touch-floors-settings` | the forms of `LabelKindRegistry` (offers 22, rename 24x24 i, "Reload", "Confirm" 24), `ReportDefaultsForm` (moves 20x20 i, add tab 25), `LinkTypesEditor` (moves 22x14 i), `InheritableSetting` (24, "all layers" 20), `CaseVersionLabelForm` 24, icon buttons 30x28, "Pin auto explicitly" 24, the policy help link 20; Preferences' other sections (`DefaultsSection`'s switches, `MySessions`, `MyTokens`, `NotificationsSection`), unmeasured | dense tables: 44 px needs a new row layout on a phone, a design of its own |
| `fix-touch-floors-dashboards` | tabs' menu 24x24 i, pin 24x24 i, refresh 28, templates 26, the editor's widget verbs 24x24 i, Add widget 30, the head's verbs 28 to 30, the More menu's rows 32 and "Manage dashboards" 22, the boards' row menu 26x26 | the editor's three verbs sit 2 px apart in a tile's corner |
| `fix-filter-chip-touch` | a condition chip's parts: name 24, value 20, cross 20x20 i, grip 20x20 i; the picker's Back 25, scope pair 24, Group by's "Save this grouping as a favorite" 26 | the chip holds up to four controls in 24 px: under a finger it wants one target, which changes what a tap does |
| `fix-touch-floors-wide` | a touch screen from 1024 up: the rail's collapse toggle 28x28 i, the table heads' sort verbs 20; the defect head's compare picker (`DefectComparePicker`: its cross 24 i, its dots 22 i, its verbs 24), which below 1024 no finger reaches: the sheet's Compare links to the compare page and Shift+C alone opens it | not swept by this change, which reads 390 and 820; the shared controls hold there by the same rule |
| `fix-touch-floors-defect-runs` | the defect's Test runs tab (`RunsSurface`, `RunsRow`, `RunsGroupHeader`): the grouping switch, the quiet verbs, rows 36, attempts 28, retry count and properties 18, the carets 26 wide i; and three controls of the defect page that no fixture draws: the split strip's cross 16 i, the confidence link, the driving defect's link | several controls in one row: a row layout of its own; the three need a staged cell first |
| a micro | Detach's question runs off the screen on a phone: its strip starts 165 px left of the edge, so its first words cannot be read | not a floor; one line of `ResultDefectLinks` |

## Acceptance

`web/tests/journey/touch-floors.e2e.ts` (J), `web/tests/touchFloors.spec.ts` (U).
Every J cell runs at 390 and 820 with `hasTouch`, and first asserts
`(pointer: coarse)`.
They run in the journey harness (`web/tests/journey/playwright.config.ts`: one worker, 30 s
a test), one test per view and width. A view costs 2 to 6 s: about 2 s to settle, then 0.2 to
0.4 s of walk for 33 to 43 controls, 3.3 s for the 218 of Settings, Labels.

| Pin | What it holds |
|---|---|
| J1 | On each view of the lot, at rest and with its menus and dialogs open, EVERY live control meets R1 by the walk. Controls that lots or changes to come still owe stand on a list by class, each with its owner; a listed control that passes reds the cell too, so the list only shrinks |
| J2 | R3: 25 points inside each control's own paint answer to it, or to a control nested on it |
| J3 | R2: the painted box of each control of the lot equals the base's, except what R2 names |
| J4 | The measure proves itself: one control clipped at runtime reads short, and whole again after |
| J5 | A real tap 1 px inside the band's edge, outside the paint, does the thing: Detach asks, the theme changes, Retry asks again, "×2" opens, Sign in submits, the dialog closes |
| J6 | The top bar is 48 px on a list at both widths and on a board at 390; no page scrolls sideways at 320 and 390; the first test run starts at most 250 px from the top (the landed budget) |
| J7 | Both sort menus: focus lands on the checked key at opening; axe has no `aria-required-children`; ArrowDown walks from the last key into the pair and back to the first key; a pick sets the direction |
| U1 | `.tor-hit`, `.tor-hit-square`, `.tor-btn` and `.tor-verb` draw their band under `(pointer: coarse)` and nowhere else; no source gives a `.tor-btn` a `::before` |
| U2 | The pair is two `menuitemradio`, one of them checked |
| D1 | At 1440 with a mouse no box differs, no control wearing the class or the family computes a `::before` 44 px tall, and the visual baselines pass unchanged |

`coarseFloor.vis.ts` stays as it is: its named sites are the landed floor.

### Mutants, each red in its cell

| | Mutant | Red |
|---|---|---|
| M1 | the family's selector removed from the band's rule | J1, U1 |
| M2 | the band's rule moved out of the media query | U1, D1 |
| M3 | the room in Labels' cell dropped | J2 |
| M4 | the top right gap back to 12 (the squares then meet by 1 px) | J1 |
| M5 | the crumb's `overflow: hidden` back on the link | J1 at 390 |
| M6 | the crumb given a 44 px box | J6 |
| M7 | the row's floor at 44 with the hairline | J1 |
| M8 | the top bar's padding dropped | J1 at 820 on a board |
| M9 | the copy icon's square made a band | J1 |
| M10 | Detach given `min-height: 44px` | J3 |
| M11 | the pair back to `aria-pressed` | J7, U2 |
| M12 | the pair left out of the arrow walk | J7 |
| M14 | a passing control left on J1's list | J1 |
| M15 | "×2" without its band | J1, J5 |
| M16 | the Detach rows' height dropped, two links staged | J2 |
| M17 | the Test runs menu opened without its focus move | J7 |

## The tests that move

`defectsParity.spec.ts`, `listsScrollTables.spec.ts` and `ds-runs-narrow.e2e.ts` read the
pair's `aria-pressed`: they read `aria-checked`. The last two also list every
`menuitemradio` of the Test runs menu as its six keys: they read the keys apart from the
pair. `ui/torListRow.spec.ts` pins the primitive's one media query: it gains
`(pointer: coarse)`. `defectsShellRedesign.spec.ts` walks the Defects menu's keys into the pair and on to the first key. Lot 3 moves `milestones.spec.ts` and `ds-milestones-list.e2e.ts`, which
pin the narrow triggers at 24 by 24. No baseline moves: the visual tier shoots with a
fine pointer, but for `coarseFloor.vis.ts`, which shoots nothing.

## Evidence (A18, the full form)

One recipe, the `@pair` cells of `touch-floors.e2e.ts`: shot before the assertions,
each side's log naming its commit and every shot's sha256. Before: built at the lot's
base on `main`. After: the tip. Light and dark, 390 and 820.
The build stamp's time differs between the two sides by construction (two builds): the
pinned clock covers the page's time, never the stamp.

Lot 1: Test runs, Test cases, Projects, a space, Manage dashboards, Milestones, Dashboards (a board, for the wrapped
bar), Settings Labels, the test case with Detach at rest and asked, a result's History,
a failed list, a failed page, the sign-in form, the New project dialog, both sort menus
open, a toast, the compare note with its read held. A shot that should not differ
(everything but the rows, Detach's rows, the rail, the top right gap, a wrapped top bar, the Labels cell, the menus)
is named as equal by its sum. Axe runs on each; the band is not visible, so the
sweep's table before and after goes with the shots.

The shots in `~/.tmp-ci/touchfloors-spec-logs/shots/` are this spec's own (light, sums in
`before-shots.sha256`); the lane takes its own at its base.

## Colours and fonts

None moves. No token pair changes, so no ratio does. The font stacks stay
`refine-control-look`'s subject.

## Zone

| Lot | File | Shared with |
|---|---|---|
| 1 | `styles/base.css` | `refine-control-look`, `improve-web-performance` 1b (the dot) |
| 1 | `App.vue`, `settings/LabelKindRegistry.vue` | `refine-control-look` |
| 1 | `ThemeToggle.vue`, `ToastStack.vue`, `nav/IdentityCluster.vue`, `nav/NavInfoItem.vue`, `views/LoginView.vue`, `settings/ScopeEmptyState.vue` | none |
| 1 | `ui/`: `TorCopyButton`, `TorDialog`, `TorErrorState`, `TorResourceState`, `TorPageHeader`, `TorListRow`, `TorZenPill` | none |
| 1 | `report/ComposedResultDetail.vue`, `defects/ResultDefectLinks.vue`, `runs/RunSortMenu.vue`, `defects/RegistryLane.vue`, the new `lib/popoverKey.ts` | the first with lot 2 |
| 1 | `web/styleguide/TorListRow.md` ("The heights": the coarse row, R7) | none |
| 1 | `web/STYLEGUIDE.md` ("A11y floors": R3, R4, R5, R7) | `refine-control-look`, one line elsewhere |
| 1 | tests: the two new files, `ui/torListRow`, `defectsParity`, `listsScrollTables`, `ds-runs-narrow` | none |
| 2 | the components in lot 2's table | `improve-web-performance`: `TestRunReportView`, `ResultsTreeSidebar` |
| 3 | the components in lot 3's table | none known |

A lot's lane owns `touch-floors.e2e.ts` while it runs; the lots do not run side by side.

## Size

Not the small class. Lot 1 is 21 product files, two style guide files, two new test files and
four re-pinned: 29. Lots 2 and 3 are about as large.
Lot 1 is the one that pays: its controls stand on almost every page.
If the master wants less, lot 3 can become its own change without touching lots 1 and 2.

## Open questions

- **Q1. Test runs' rows grow by 4 px** under a finger. R1 calls for it because the row is
  the target. The first row does not move, but a phone shows about one row fewer.
- **Q2. The result head's title loses 42 px** at 390 when its three icons stand 44 wide
  (lot 2). The alternative, one 44 px pager, changes the control.
- **Q3. The compare head at 390 grows by about 45 px** (lot 2, an estimate). Ruled by the lot 2 UI review: the measured growth is accepted — run compare 175 to 215, history 297 to 383, matrix 274 to 360 at 390 (the pair body 180 to 93 in history), 36 to 58 at 820 — every pixel of it the W law's arithmetic (the wrapped swap, the pager's own line) or the hard part's required room; the two ways back (the chips as a sideways scroller; the pager kept on one line) are LOOK changes, rulings for a later change, never silent drift.
- **Q4. A real finger** was not tried: this is Chromium's emulation, as in the reviews.
