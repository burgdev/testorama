# DESIGN-DETAIL-V3: the defect view, made the same app surface as the test run report

Register: product. The laws are DESIGN.md, PRODUCT.md, impeccable (product register) and allure-parity.

This is a **delta on DESIGN-DETAIL-V2**. It keeps from V2:
- the one-view, three-kind law
- the tab ids
- the T1/T2 tier handlers and intents
- the URL channels (`/defects/:id`, `?s=`, `?m=`, `?tab=`, `?full=1`)
- the Esc ladder
- the backend asks Q6 and Q7

It **replaces** everything the owner rejected in the v2.1 round (`proposal.md` § "Detail v2.1 owner round").

The evidence is live-demo screenshots at 1440×900 in dark theme, all from the same demo data:
- the defect registry with nothing selected
- the defect pane on Overview
- the defect pane on Signature
- the report with nothing selected
- the report with a failed test selected

## 0. Diagnosis: why it "still does not look like a test detail view"

The V2 pane copied the report's **parts**: the pager, Full size, the tab underline, TracebackView. It did not copy its **proportions, density or chrome**. These are measured differences, not opinions:

| # | Aspect | Test run report (the model) | Shipped defect view | Effect |
|---|---|---|---|---|
| P1 | Page chrome | No canvas title. The **left pane owns the header**: crumb, back/Overview, title block (`.rp-title` md/600, 2-line clamp) | `h1` "Defects" in `--tor-text-xl` plus a 3-line subtitle above the list (about 120px) (`DefectsView.vue:1027-1040`) | A different page type. The detail starts lower than the list |
| P2 | Panes | Flush, full-height panes. Left is `--color-bg-raised`, right is flat, one `SplitDivider` (`TestRunReportView.vue:2970, 3055`) | Two rounded, shadowed **cards** floating on the canvas with page margins (`.dview` border, radius-pane, shadow-sm, `DefectView.vue` style) | Reads as a dashboard of cards, not a report |
| P3 | Proportions | List width `clamp(340px, 30%, 460px)` (`Report:247`) | List about 50% (`tor.defects-split` ratio) | The detail is cramped, so everything wraps and scrolls |
| P4 | Type scale | Root `.tor-type-v1`: 13px rows and tabs, 11px auxiliary text, 12px floor | App scale (14/15px) | Everything is about 1 step bigger than the report |
| P5 | Row density | 36px single-line tree row: status icon (TreeItemIcon), order, name (`--tor-text-sm`), duration on the right (`TreeNodeRow.vue:362`) | About 100px two-line rows: always-on checkbox, text glyph "queue", 2-line title, meta line, a per-row Confirm/Merge button | 6 rows per screen instead of about 20; the list is not scannable |
| P6 | Filter cluster order | search (32px), then the quick row (Retry · Flaky · Transition ▾ · sort), then status chips (Total · Failed · …), then **Group by ▾**, then the tree | chips, then search, then Sort plus a List/Table toggle plus "?". No grouping | Same parts in a different order and a different grammar |
| P7 | Right top bar | `.rp-rightbar`: 40px, 1px bottom rule, `n / total` xs muted, 30×30 icon buttons (`Report:3999`) | 34px, no rule, 28×28 buttons, inside the card | A near miss: noticeable without being nameable |
| P8 | Detail header | Crumb row, `h1` title, then **one** `.info-data` line: StatusLabel pill · history dots · severity · duration. About 110px, then tabs | Glyph plus title, a **2-row stepper** with band captions, the facts line, **two rows of 7 buttons**. About 230px before the tabs | The confusing header (ask 4) and the scroll pressure (ask 3) |
| P9 | Tab bar | allureIcons icon plus label plus `Counter s`, full-bleed underline (`ComposedResultDetail.vue:1041-1078`) | Labels only | Not the same tab strip |
| P10 | Tab body rhythm | `.tabpanel` gap 12px, padding 12/24/24. Section heads in sentence case, sm/600, with a Counter ("Parameters 2") | UPPERCASE letter-spaced small-caps heads (`.s-h`, `ov-h`), 16px section gaps, dt-over-dd stacked definition lists | The "big gaps" (ask 3) |
| P11 | Error rendering | The **Error block**: a status-tinted card (`.err-<status>`), title "Error", Copy / Download / Fullscreen **on the title**, then `TracebackView strip-actions=false` (`ComposedResultDetail.vue:1095-1155`) | Bare `TracebackView` with the actions in its strip (Overview). Signature has the message via TracebackView `assert-only` plus an **in-house line list** for the trace (`SignatureTab.vue:549-605`) | Ask 2: "no different style" |

**The fix in one sentence:** the defect registry adopts the report's frame (P1 to P7, P9, P10) and the report's Error block (P11). The header is rebuilt to the report's height and grammar (P8). Nothing defect-specific is lost; it moves into tabs and menus.

## 1. Ask 1: the report frame, reconciled pattern by pattern

### 1.1 The frame

```
┌ LEFT PANE (bg-raised, 30% clamp 340..460) ──┬┬ RIGHT PANE (flat) ───────────────────────────┐
│ Projects / demo / Defects                   ││                  6 / 41  ˄ ˅ │ ⤢ ↗ ✕        │ rp-rightbar 40px
│ Defects                          ⋯          ││ Defects / Open                                │ crumb row (info-toprow)
│ 41 open · 5 suggested · 2 muted             ││ Failed: firefox x bob: session cookie missing │ h1 (Heading s)
│ [ Search defects, messages, test cases  ]   ││ (● Open) ▮▮▯▮▯▯▮▯▯▯  11× · 1 test case ·      │ info-data line
│ [Category ▾] [Has issue] [Override]  ≡ Sort ││ last 18h ago · product                        │
│ Total 48 · Open 41 · Verifying 3 ·          ││ [Mark fixed] [Change state ▾] [Compare] [⋯]   │ action row
│ Closed 0 · Suggested 5 · Muted 2            ││ ── strip slot (T2 strips) ──                  │
│ [ Group by: Status ▾ ]                      ││ ⌂ Overview  ⧗ Test runs 11  ⚑ Test cases 1  …  │ tabs (icons)
│ ▾ Suggested                         (5)     ││                                               │
│    ◷  RuntimeError: payment-gate…  9×       ││ tab body (scrolls itself)                     │
│ ▾ Open                             (41)     ││                                               │
│    ●  Failed: firefox x bob: ses…  11×  ▮▮  ││                                               │
│ ▸ Verifying                         (3)     ││                                               │
└─────────────────────────────────────────────┴┴───────────────────────────────────────────────┘
```

### 1.2 Pattern reconciliations

Each row is a lane task. "Reuse" means the report's code is extracted into a shared component and both surfaces consume it. That keeps parity enforced by construction rather than by copying.

| # | Reconciliation | How |
|---|---|---|
| R1 | **The canvas H1 and subtitle go.** The left pane header becomes the report's `.rp-head` grammar: crumb row, title block "Defects" (`--tor-text-md` 600), one count line. The 3-line explainer moves into the empty state and the "?" keyboard-help popover | `DefectsView.vue` header removed; `RegistryLane` gains the head block |
| R2 | **Flush panes, not cards.** Use the report grid: `${listWidth}px var(--tor-split-track) minmax(0,1fr)`, left `--color-bg-raised`, right flat, no radius or shadow, full height. Below 980px it is one column (the report's rule) | `.defects` grid restyled to the `.rp` values; `.dview` loses its border, radius and shadow |
| R3 | **30% list width:** default `clamp(340, 30%, 460)`, bounds 240/560, arrow-key step 32, saved on release. Same law, own key `tor.defects.listWidth` (the ratio key retires) | `DefectsView` split model |
| R4 | **Report type scale:** the defects root carries `.tor-type-v1`, the same scale as the four report roots | DESIGN.md delta: the list of `.tor-type-v1` roots gains `DefectsView` and `DefectCompareView` (Q8) |
| R5 | **36px single-line rows** (§1.3) | `RegistryRow` list mode rewritten to the `TreeNodeRow` anatomy |
| R6 | **Report filter order:** search, then quick row, then status chips, then Group by, then the tree. The chips use the **same** `.rp-sbtn` / `.rp-badge` grammar (24px chip, 17px pill badge, filled status bg, bold numeral). Total means none selected, and a zero chip is disabled | Extract `StatusChipRow.vue` from `TestRunReportView.vue:2571` (with a parity pair). `RegistryLane` consumes it |
| R7 | **Group by ▾** at the head of the tree, styled exactly as the report's `.tree-menu-btn`. Options: **Status** (default; groups Suggested · New · Open · Verifying · Closed · Muted, empty groups hidden), **Category**, **Test case**, **None (flat)**. Group rows: chevron, label, count pill. Expanded by default: Suggested and Open (when present). The choice is remembered per project in sessionStorage, the report's law | `RegistryLane` (client-side grouping over the loaded rows; no backend) |

(Post-ratification, the V3-A advisor round's Q3 ruling over this
section's 1.1 mock: the resting posture is **Group by None** (flat,
with the chips); Status is opt-in. The status group order above
Suggested · New · Open · Verifying · Closed · Muted stands.)
| R8 | **List / Table toggle leaves the toolbar.** "Show as table" moves into the pane's ⋯ menu, as the report keeps Full size and Open in Allure in its ⋯. With nothing selected, the right pane shows the Overview (unchanged) | `RegistryLane` toolbar |
| R9 | **The right bar is the report's**, byte for byte: 40px, bottom rule, xs pager, 30×30 `.rp-iconbtn`, chevron-up/down 15px, fullscreen/external/x 14px, separator 1×18 | Extract `DetailRightBar.vue` from `Report:2722` (parity pair). `DefectView` consumes it |
| R10 | **Header at report height** (§3). Crumb row ("Defects / Open"), h1 using the same `Heading` (`tag h1, size s`) as `ComposedResultDetail.vue:931`, one info line, one action row | `DefectHeader` rewritten |
| R11 | **Tab strip identical:** an allureIcons icon per tab plus label plus `Counter size s`; same CSS. Icons: Overview `lineGeneralHomeLine`, Test runs `lineGeneralClock`/history, Test cases `lineDevCodeSquare`, Issues `lineGeneralLink1`, Signature `lineGeneralKey`/fingerprint-like, Activity `lineGeneralList`. The lane picks the closest existing allureIcons and never hand-rolls one | Extract the tab-strip markup and CSS from `ComposedResultDetail` into `DetailTabs.vue`, or at minimum share the CSS module |
| R12 | **Tab body rhythm = `.tabpanel`:** gap 12px, padding 12/24/24 (16 in the pane below 600px container width). Section heads in sentence case, `--tor-text-sm` 600, with a Counter where something is counted. **No UPPERCASE small caps anywhere in the defect view.** Definition lists use the report's two-column Labels grid (key left 140px, value right) with 4px row gaps; dt is never stacked over dd | All tabs (`OverviewTab`, `SignatureTab`, `RunsTab`, `IssuesTab`, `ActivityTab`) |
| R13 | **Selected row = the report's:** `--tor-row-selected` plus `inset 0 0 0 1.5px var(--color-accent-border)`, label 600. The current V2 green outline card is replaced | `RegistryRow` |

### 1.3 The registry row (R5): the TreeNodeRow anatomy

```
[☐] ●  Failed: firefox x bob: session cookie missing for b…   11×  ▮▯▮
     └ state icon (TreeItemIcon-sized 20px, DefectStatusGlyph icon only + aria name)
```

- **Height** is 36px. Indentation follows `TreeNodeRow` (30px per level plus 8px, under a group).
- **State icon:** shape plus color, never color alone. The icon's shape distinguishes the state, as TreeItemIcon does for results. The accessible name and the `title` carry the plain-language state ("Open"). The visible word moves to the group header (Group by Status) and to the detail pill.
- **Title:** one line, ellipsis, full text in `title`. The full title is always visible in the detail h1, so the V2 rule "the selected row is unclamped" is superseded.
- **Right side:** the occurrence count `11×` in the slot the report uses for duration (`--tor-text-xs`, muted, tabular, right-aligned, min 40px). The 60×14 sparkline is kept and is hidden below a 300px pane width.
- **Checkbox:** shown on row hover or focus, and on every row once one row is checked (the bulk-select pattern). Otherwise the slot is empty, so rows align. `x` toggles the checkbox, as today.
- **Per-row Confirm / Merge / Demute buttons are removed** from the row. Verbs live in one place:
  - the detail action bar
  - the bulk bar
  - the keyboard: `c` confirms the focused suggestion, opening its strip first when a tier applies (the U2 behaviour, now keyed)
  - Owner check: Q2.
- **Kind line** (the V2 second line, e.g. "fingerprint suggestion") moves into the row's `title` and the detail's info line. The group header already names the kind.

## 2. Ask 2: exactly the same traceback component

**Decision.** There is ONE error renderer: the report's **Error block**, extracted from `ComposedResultDetail.vue:1095-1155` into `components/report/ResultErrorBlock.vue`. It is moved, not rewritten. It contains:
- the status-tinted card
- the "Error" title, with Copy / Download / Fullscreen on the title
- `TracebackView variant="block" :strip-actions="false"` inside

`ComposedResultDetail` consumes it first. A parity pair shows the report unchanged, and that is the proof. Then every defect surface consumes it:

| Surface | Today | V3 |
|---|---|---|
| Overview › Latest failure | bare TracebackView, actions in the strip | `ResultErrorBlock` with the result's status tint |
| Signature › Raw sample | TracebackView `assert-only` for the message, plus an in-house `.s-raw-block` line list with line numbers, hover tint and "Show all" | `ResultErrorBlock` (message plus trace). The in-house list, `RAW_COLLAPSE`, `rawLineHighlighted` and the `.s-line.raw` styles are **deleted** |
| Suggestion Overview › Sample | TracebackView | `ResultErrorBlock` |
| Test runs › expanded occurrence (new, §6.2) | none | `ResultErrorBlock` |

**The hover-link behaviour** (hover a window frame, its raw line tints) **goes.** TracebackView/CodeViewer has no line-highlight affordance, and forking its styling to get one is the thing the owner rejected. If the teaching value is wanted later, a highlight capability is added **to TracebackView itself**, so the report gets it too; it is never a defect-only fork (Q5).

**Signature block B** (the derived frame windows) is **not** a traceback. It is a short key/value summary of what the hash reads (§4), so it uses the Labels-grid grammar, not a pseudo-trace with line numbers and a gutter. Nothing in the defect view renders a trace-looking surface except `ResultErrorBlock`.

## 3. Ask 4: the header and the state presentation

### 3.1 What failed

The owner asked: "What does OPEN CLOSED, WATCHING CLOSED mean? And below verified and invalid??"

The stepper shows **band captions** (Open · Closed, watching · Closed) over **wire words** (new, known, fixed, verified, invalid) as five equal chips.

It fails in three ways:
1. It asks the reader to decode two vocabularies at once.
2. It presents two **exits** (verified, invalid) as if they were sequential steps.
3. It calls *fixed* "closed", which is false: a fixed defect still reopens on failure.

It is an unlabeled ladder that needs tribal knowledge.

### 3.2 The model: the current state in plain words, plus the next step in one sentence

Allure TestOps and issue trackers converge on the same model: **one state pill plus what happens next**. The path is shown **where you change state**, not as a permanent ladder.

**Display labels.** The wire stays `new|known|fixed|verified|invalid`. Only the UI words change (Q1).

| Wire | Pill (icon + word) | Group in list | Next-step sentence under the title (info line tail) | Primary verb |
|---|---|---|---|---|
| `new` | ⚠ **New** | New | "Found 18h ago. Nobody has triaged it yet." | **Acknowledge** |
| `known` | ● **Open** | Open | "Open since 18h ago. Mark it fixed when a fix ships." (plus ↻ "Reopened by a new failure" when regressed) | **Mark fixed** |
| `fixed` | ✓ **Fixed, verifying** | Verifying | "Closes after 3 green runs in a row: **1 of 3** so far. A new failure reopens it." | **Close as fixed** (was Verify) |
| `verified` | ⛨ **Closed: fixed** | Closed | "Closed 3 d ago. A new failure reopens it." | **Reopen** |
| `invalid` | ✕ **Closed: not a defect** | Closed | "Closed as not a defect 2 d ago. Its failures no longer match it." | **Reopen** (wire: restore to `new`) |
| suggestion | ◷ **Suggested** | Suggested | "Fingerprint match: would become a new defect." / "Message match: may belong to 'Title' (medium)" | **Confirm** / **Merge** / **Verify** (`queueVerb`) |
| mute | 🔕 **Muted** | Muted | "Manual mute, by tobias, expires in 6 d." / "Lifts when 'Title' closes." | **Demute** |

Rules for this table:
- The pill uses the report's `StatusLabel` grammar: a filled label in the state's tone with an icon and the word. Tones stay those of the U1 glyph set.
- "Watching" disappears from all copy.
- "Closed" is only ever said of `verified` and `invalid`.

### 3.3 Header anatomy (R10), about 120px to the tabs

```
Defects / Open                                              (crumb row, sm, secondary; "Defects" focuses the list)
Failed: firefox x bob: session cookie missing for bob on firefox      (h1 Heading s; click or r = rename)
(● Open)  ▮▯▮▯▯▮▯▯▯▯  11× · 1 test case · last 18h ago · product      (info-data line, 12px gaps, left-border separators)
Open since 18h ago. Mark it fixed when a fix ships.                    (next-step sentence, sm, secondary)
[Mark fixed]  [Change state ▾]  [⇄ Compare]  [⋯]                       (action row: at most 4 controls)
```

- **The info line follows the report's `.info-data` grammar exactly:**
  - the pill comes first
  - the **last 10 test runs as hit/miss dots** take the place the report gives to history dots. They are the timeline strip in miniature, each with an accessible name and a link to that run
  - then the counts; every number is a link to the tab it counts (the V2 law is kept)
- **Action row: four controls at most** (impeccable's cognitive-load rule; V2 had 7):
  1. **Primary verb** (teal; table above; fix pre-hint kept as `aria-describedby`)
  2. **Change state ▾**: the path lives here (§3.4)
  3. **Compare** (§5.2)
  4. **⋯**: Mute test cases… · Create issue ▸ (tracker submenu) · Copy issue text… · Merge… · Copy link · Open standalone
- **`StateStepper.vue` retires.** `DefectStatusGlyph` gains the display labels. `workflow.ts` gains `stateLabel(state)`, `nextStepSentence(defect, policy)` and `pathFor(state)`. `BANDS` retires.

### 3.4 Change state ▾: the path, where the decision is made

The popover is not a bare list of verbs. It shows the lifecycle as a small labeled track, then the allowed moves as destinations, each with its consequence:

```
  New ──► Open ──► Fixed, verifying ──► Closed: fixed
                                         Closed: not a defect (from any state)
  You are here: Open
  ───────────────────────────────────────────────
  Mark fixed                     Lifts the mutes it drove; closes after 3 green runs.
  Close as fixed now             Skips verification. Mutes lift.            (T2)
  Close as not a defect          Stops matching. Mutes lift; history stays. (T2)
```

- The track is the "path": 4 nodes in one line, the current node filled with the accent and labeled "You are here". The exit sits below the line as a branch, never as a fifth step. It also renders, read-only, at the top of the Overview rail as **Lifecycle**, so the path can be learned without opening a menu.
- Items are `role="menuitem"` with `aria-describedby` on their consequence line. Arrow keys move through them and Enter arms them. They emit the **same intents** into the same T1/T2 handlers; `action-<to>` test ids are kept.
- **A state change is announced** through an `aria-live="polite"` region: "Marked fixed. Closes after 3 green runs. Undo available for 6 seconds." The pill crossfades its tone in 200ms, and is instant under reduced motion.

## 4. Ask 3: the Signature tab, compacted

### 4.1 The measurement

The screenshot shows about 600px to reach the first fingerprint input. The causes:
- uppercase heads plus 16px section gaps
- dt stacked over dd
- a bordered mono block holding 3 frames per window with dashed separators and tags on their own lines
- a raw sample duplicated as a second line list
- the always-open pattern editor plus MergeDefects below

### 4.2 The new section order and rhythm

Use the `.tabpanel` rhythm: 12px between sections, 6px from a head to its content, 4px between grid rows. The ordering of the content (A to F, read then compare then change) is kept and merged into **four** sections:

```
Matching on  [computed]                                                           (sm/600 head + chip)
Status, the first message line and the top 3 frames. Anchor: top (project default). Test case not included.

Matching key                                                                       (Labels grid, 140px keys)
  Status          failed
  Message         failed: firefox x bob: session cookie missing for bob on firefox
  Entry frames    [key] matching key        1 browser = firefox, user = bob
                                            2 @pytest.mark.parametrize(
                                            3 user,
  Root-cause      [i] info only             test_demo.py:336: Failed
  Fingerprint     9f3c…e21a (full, wrapped, mono)                        [Copy]
  Noise removed   <n> <uuid> <ts> <hex> <dur> before hashing.   Maintainers: Project settings › Triage

Sample   ┌ Error ─────────────────────────────── ⧉ ⇩ ⤢ ┐                            (ResultErrorBlock)
         │ › Failed: firefox x bob: session cookie…  show trace │
         └──────────────────────────────────────────────────┘

Same root cause  (3)                                                               (compact rows, §4.3)

▸ Pattern override   computed · Edit pattern (e)                                   (disclosure, §4.4)
```

**Matching key grid:**
- Frames are mono `--tor-text-xs`, plain lines, numbered 1 to 3 with no gutter rule. Nothing is focusable or hoverable; there are no rows to address.
- The `[matching key]` / `[info only]` tags sit **in the key column** under the key word, not on their own line.
- The "⋯ N frames between" note is kept inline after frame 3 when it is computable.

**What is removed, and where it goes:**
- **"The signature lines" and "Fingerprint inputs"** merge into the one Matching key grid.
- **Formula, Message lines and Trace frames** become the one "Matching on" sentence. **Normalization** becomes the "Noise removed" row.
- **Generated regexes** move into the Pattern override section: they are the editor's starting point.
- **The root-cause explainer sentence** becomes the `title` of the `[info only]` tag, and is also stated once in the Same-root-cause section intro.

**Target:** with no root-cause siblings, the first four blocks fit in about 420px of a 700px-tall pane, where today it is about 1400px. Verified by screenshot (§9).

### 4.3 Same root cause: compact rows

- Rows are **36px tree rows**, not cards: state icon, title (ellipsis), `N×`, then the first differing line as a diff mark (`--tor-diff-text`, one line, ellipsis), then **Merge here** as a ghost button revealed on hover or focus. It is always visible to screen readers.
- The checkbox plus "Merge selected here" bar appears only when one or more rows are checked.
- The placeholder becomes one line, without a heading of its own, when the feed has not landed: "Same root cause: arrives with the fingerprint round."

### 4.4 Pattern override: a disclosure, not an always-on wall

This deviates from ratified A8 ("always-on editor") because the owner's scroll complaint outranks it (Q4).

- **Closed by default.** The summary line reads "Pattern override · computed (no override) · Edit pattern (e)", or "· override by tobias 3 d ago" when one exists.
- **Opens automatically** on `e`, on "Broaden pattern" from a toast, and on a compare split handoff (split pins present).
- When it is open, the full A8/A9 editor renders unchanged.
- The open state persists per session.
- Motion: opacity plus 4px translate over 200ms, never height; instant under reduced motion.

## 5. Ask 5: compare mode and filter, "like everywhere"

### 5.1 Filter: the three levels the rest of the app has

| Level | Elsewhere | Defects V3 |
|---|---|---|
| **Topbar RSQL filter** (the global `FilterBuilder`, `App.vue:711`, on `meta.filterable` routes: Test runs, Test cases) | `?filter=`, the chip builder plus raw RSQL, saved filters | The `defects` route becomes `meta.filterable`. The defects field set is `state`, `category`, `title`, `message`, `case`, `occurrences`, `cases`, `first_seen`, `last_seen`, `match` (computed\|override), `issue` (has / ref), `muted`, `kind` (defect\|suggestion\|mute), `branch` (of occurrences). Facet suggestions come from the same facets machinery. **Backend need:** `filter=` on `GET /defects` and `GET /triage/queue` through the query compiler (Q6) |
| **Pane filter cluster** (report: search · quick row · status chips) | client-side over the loaded tree | Search (title, message, case) · quick row: **Category ▾**, **Has issue**, **Override**, **Regressed**, **Sort** · status chips (R6). All are URL state (`?q`, `?chips`, `?cat`), so links reproduce the view |
| **In-tab filter bar** (report History tab: dim chips; DefectCompareView: `CompareFilterBar`) | filter field plus toggle chips with whole-set counts | The **Test runs** tab adopts `CompareFilterBar` as is: filter field (case, run, branch) plus chips **Failed · Broken · Changed · This branch**. The **Test cases** tab gets the same bar with **Muted · Linked · Affected** |

### 5.2 Compare: the report's three compare grammars, applied to defects

1. **Per-row "vs"** (the report History tab's `.row-compare`, `ComposedResultDetail.vue:1683`): every occurrence row in **Test runs** carries the same `vs` link. It opens `compare-results` with `left` = the defect's **base occurrence** (the oldest, or the `?base=` the user pinned) and `right` = this occurrence. The base row shows a ghost `vs` so the columns align (the same rule as the report). This answers "how does this occurrence differ from the first one" in one click.
2. **Compare (header button)**: opens `DefectCompareView` (D4, delivered: the CaseRunGroups rail, base selector, PairDiffPane). It is now a visible button in the action row, not an arrow link at the end of 7 buttons.
3. **Defect vs defect** (new, no backend): check two rows in the registry, and the bulk bar shows **Compare** (enabled at exactly 2 defect or suggestion rows). It opens `compare-results` with each one's **latest occurrence**, side by side. This is the merge decision view. Its header carries **Merge into left / Merge into right** handoffs, which route back to the registry's existing T2 merge strip; compare-results itself gains no mutation.

**Keys:** `b` = compare the focused occurrence with the base (A7's binding, kept). `Shift+C` = open Compare from the detail.

## 6. Ask 6: group tests by defect (the report side)

### 6.1 The grouping surface

- **Group by ▾** in the report tree (`ResultsTreeSidebar.vue:839-930`) gains a built-in option, **Defects**, after Packages.
- **The default is unchanged:** the project's first grouping, normally Suites. Defects is opt-in, remembered by the existing `tor.tree.groupBy:<project>` session key and the `grouping_last` user pref.

```
[ Group by: Defects ▾ ]
▾ ● Failed: firefox x bob: session cookie missing…   Open      2  ↗
     ✕ 12 test_login_matrix[firefox-bob]                       0s
     ✕  4 test_checkout_total_is_summed                        1ms
▾ ◷ RuntimeError: payment-gateway: connection refused  Suggested 1  ↗
     ! 5 test_payment_gateway_is_reachable                     1ms
  ✓ 1 test_login_succeeds                                      2ms     (no defect: a leaf at root)
  ✓ 2 test_search_returns_results                              2ms
```

**Groups:**
- **One group per defect** that owns at least one of this run's results:
  - the state icon, the defect title (ellipsis), the plain state word (§3.2) in the slot where TreeStatusBar sits for suites
  - the result count pill
  - an **↗ open defect** icon button at the row end: `aria-label="Open defect …"`, key `o`, a router **push** to `/defects/:id`
- **Ordering:** open states first (New, Open), then Verifying, then Closed; within a state, by result count descending.
- **Open queue suggestions** that own results also form groups, with the ◷ Suggested glyph. A suggestion is a real entity, not an unknown node.

**Leaves:**
- **Results with no defect and no suggestion** are leaves at the root, after the groups. This follows the allure-parity tree law: never synthesize "unknown" / "No defect" nodes; a missing level attaches results to the nearest known ancestor. The status chips (Failed / Broken) still filter, so "only defect-linked failures" is one chip away (Q7).
- **Result rows inside a defect group** are the normal TreeNodeRow, with the same selection, `#rid`, pager and detail.

**Accessibility:**
- The tree keeps `role="tree"`; a group's accessible name is "Defect: <title>, Open, 2 results".
- The ↗ button is a separate tab stop inside the treeitem (the TreeNodeRow action pattern), so Enter on the row still expands it.

### 6.2 Closing the loop on the result side (ask 7, independent of the back-button bug)

- **Result detail, defect chip:** when the selected result is an occurrence of a defect, the `.info-data` line of `ComposedResultDetail` gains a chip after the status label: `● Open defect: Failed: firefox x bob…` (ellipsis at 40ch, full title in `title`). It links to `/defects/:id?tab=testruns` by **push**. That is the result-to-defect leg of the V1 navigation loop.
- **The run summary's Defects pane tab** (`Report:2255-2259`) today links each row to the defects **list**. It now links to **the defect** (`/defects/:id`).
- **Defect-to-result links are always router pushes**, never replaces, so the browser Back button returns to the defect with its tab and scroll. The design deliberately **does not depend on** the report's `‹ back` button (`Report:1806`, `clearSelection`), which is the separate fix lane (ask 8).

### 6.3 Backend (one owner: the D0-style backend lane)

- **Tree:** `internal/query/tree.go` gains a `defect` grouper: a single level over `LEFT JOIN defect_occurrences o ON o.result_id = r.id` (`ix_occurrences_result` already exists, migration 00006), then a join to `defects` for title and state. The suggestion level joins the queue's occurrence link (the Q7 per-suggestion occurrence feed). Group `Key` = the defect or suggestion id. A new `TreeNode.Meta {kind, state}` lets the row render the glyph without N+1 fetches.
- **Groupings:** `grouping_options` gains the built-in `defects` (`internal/query/settings.go:791-795`).
- **Results:** `ResultItem` (or the result detail document) gains `defect {id, title, state}` for the §6.2 chip, from the same join.
- **Tests:** `it_` tests cover a foreign project, a hidden run, a result that is the occurrence of a merged (voided) defect (it shows the survivor), and RSQL filter composition with the grouper.

## 7. Ask 7: accessibility and UX flow, the cross-cutting fixes

| # | Fix | Why |
|---|---|---|
| X1 | Plain-language state words everywhere (pill, group headers, chips, row `title`, aria names) from the one `stateLabel()` | Recognition over recall; one vocabulary |
| X2 | Status chip **"Queue" becomes "Suggested"**, matching the glyph's existing title "Suggestion" (Q10) | "Queue" names a mechanism; users act on suggestions |
| X3 | Every icon-only control has an accessible name and a visible tooltip (rows' state icon, ↗, `vs`, the right-bar buttons) | AA, never color alone |
| X4 | Focus order: right bar, title, action row, tabs, tab body. After a list selection, focus stays in the list (the report's behaviour). `Enter` in the list moves focus to the detail h1 | Keyboard flow without traps |
| X5 | `aria-live="polite"` announces state changes, merges and confirms, with the Undo window in words | T1 deferred commits are otherwise silent to screen readers |
| X6 | Disabled tabs keep their reason but also expose it (`aria-describedby` on a visually hidden span), not only `title` | `title` is not read reliably |
| X7 | The 12px content floor holds inside `.tor-type-v1`: row titles 13px, meta 12px, and only ids or auxiliary chips at 11px | DESIGN.md ruling 2026-11-09 |
| X8 | Hover-only affordances (row checkbox, Merge here, ↗) also appear on `:focus-within` and stay in the accessibility tree | Keyboard and screen-reader parity |
| X9 | One empty-state sentence plus one teal action per tab ("No issues linked. Paste a URL or create one in GitHub.") | Teach, don't apologize |
| X10 | Reduced motion: tab fade, pill tone crossfade and disclosure reveal are all instant; nothing animates layout | impeccable motion law |
| X11 | The `?` keyboard-help popover lists the new keys (`c`, `Shift+C`, `o`, `b`, `e`, `s`, `Shift+F`) and is the new home of the removed page subtitle copy | Discoverability without chrome |

**The flow, end to end:**

1. The registry, grouped by status, Suggested first.
2. `j`/`k` to a suggestion. `c` arms Confirm, and the strip states the consequence. Enter.
3. The view transforms in place into an **Open** defect (V2 Q9, unchanged).
4. Test runs tab: filter chip **Changed**, then `vs` on an outlier opens the pair diff.
5. Browser Back returns to the defect.
6. **Mark fixed.** The pill reads "Fixed, verifying: 0 of 3".
7. In any later run report, grouping by Defects shows the defect group, and ↗ leads back.

## 8. Lanes (disjoint zones), after the orchestrator records this delta in the change (rule 7)

| Lane | Scope | Zone (sole owner) | Depends on |
|---|---|---|---|
| **V3-0 shared extraction** | `ResultErrorBlock.vue`, `DetailRightBar.vue`, `StatusChipRow.vue`, `DetailTabs.vue` (or the shared tab CSS) extracted from the report. The report consumes them with no visual change, proven by a **parity pair before and after** | `components/report/ComposedResultDetail.vue`, `views/TestRunReportView.vue` (extraction only), the new `components/report/*` files | none (goes first) |
| **V3-A frame and list** | R1 to R8 and R13: flush panes, 30% clamp, `.tor-type-v1`, 36px rows, filter order, Group by Status/Category/Case/None, ⋯ menu, registry chip rename, the `c` key | `views/DefectsView.vue`, `RegistryLane.vue`, `RegistryRow.vue`, `useDefectsRoute.ts` | V3-0 |
| **V3-B header and state** | §3: pill, next-step sentence, info line with hit dots, the 4-control action row, the Change-state path popover, the aria-live region, `StateStepper` retirement, `workflow.ts` labels | `DefectHeader.vue`, `DefectStatusGlyph.vue`, `StateStepper.vue` (delete), `workflow.ts`, `DefectView.vue` (header and right-bar slot only) | V3-0 |
| **V3-C tab compaction and traceback** | §2 and §4: the R12 rhythm across all tabs; Signature restructure, the Same-root-cause rows, the Pattern disclosure; `ResultErrorBlock` adopted on Overview, Signature and the suggestion overview; the Overview's Lifecycle track | `tabs/**`, `PatternEditor.vue` (wrapper only) | V3-0 |
| **V3-D compare and filter** | §5: `vs` links and `CompareFilterBar` in Test runs and Test cases; the registry bulk "Compare" (2 rows) to `compare-results` with the merge handoff; `meta.filterable` plus the defects field set wired to the topbar | `tabs/RunsTab.vue` and `CasesTab.vue` (after V3-C, sequential), `router/routes.ts`, `api/types.ts` | V3-C; the backend lane for RSQL |
| **V3-E group by defect** | §6: the tree grouper, `grouping_options`, the result `defect` field, the sidebar option and group-row rendering, the result-detail defect chip, the run Defects-pane links | backend: `internal/query/tree.go`, `settings.go`, `internal/server/routes_*` tree/result, `api/openapi-v1.json`. Web: `ResultsTreeSidebar.vue`, `TreeNodeRow.vue` (group meta), `ComposedResultDetail.vue` (chip, **after** V3-0 hands it back) | V3-0 |
| **Backend RSQL** | `filter=` on `/defects` and `/triage/queue` via the query compiler, the field set, facets, golden tests | `internal/triage/**` list handlers, `internal/query/fields.go` (one owner per wave) | none |
| **Docs** | `docs/how-to/defects.md` (states in plain words, compare, filter), the run-report how-to (group by defect), `docs/zensical.toml`, spec deltas | `docs/**`, `openspec/changes/add-defect-view-refactoring/**` | lands with each lane |

**Spec deltas** for the docs lane to carry:
- `specs/defect-view/spec.md`: the state-presentation requirement, the frame-parity requirement, the single error renderer, the compare and filter requirements
- a new requirement in the report spec for the Defects grouping
- the DESIGN.md delta for the `.tor-type-v1` root list

**Non-regression:**
- The T1/T2 tier tests stay green, and the `action-<to>` ids are kept.
- StateStepper tests are deleted together with the component and replaced by pill and path tests.
- The report's parity pair is unchanged across V3-0.

## 9. Verification (for the lanes)

**Screenshots:**
- Light and dark, at 1280 and 1600, of:
  - the registry: none selected, defect selected, suggestion selected, mute selected
  - the Signature tab
  - the Change-state popover
  - the report grouped by Defects
  - the result detail with the defect chip
- A vision critic gets **side-by-side pairs of defect view vs report** (same viewport, same theme) and must judge "same app surface", in addition to the allure-parity pairs for every V3-0 extraction and for the Defects grouping.

**Measurements (asserted in Playwright):**
- Registry rows are 36px.
- The list's default width is 30% of the content area, clamped to 340..460.
- The header bottom is no more than 140px from the right-pane top.
- The Signature tab's "Sample" head is within the first 480px of the tab body when there are no siblings.
- There is no horizontal scroll at a 240px list width or a 280px detail width.

**Single renderer:**
- `grep` finds no `TracebackView` import in `components/defects/**`; only `ResultErrorBlock` is used.
- `.s-raw-block` / `.s-line.frame` do not exist.

**Copy lints:**
- The strings "watching", "Closed, watching" and the wire words as visible labels (`>new<`, `>known<`) are absent from the defect UI.
- There are no em dashes in new copy.
- The AGENTS.md rule-1 vocabulary gate stays at 0.

**Keyboard tests:**
- full flow §7 without a mouse
- the Change-state popover with arrows and Enter
- `c`, `Shift+C`, `o`, `b`, `e`
- aria-live text after Mark fixed

**Backend:**
- `just testf TestTree ./internal/query` with the defect grouper cases
- the `it_` gating tests
- the RSQL golden field tests

## 10. Owner asks: restated with their state in this design

| Ask (verbatim) | Answered by | State |
|---|---|---|
| "It still does not look like a test dedail view … Left a list of defects (filterable) and right the details with tabs." | §0 audit (P1 to P11), §1 R1 to R13 | Designed |
| "Also use exactly the same traceback component, no different style." | §2: one `ResultErrorBlock` (the report's own block, extracted); the in-house lines and the hover-link removed | Designed (hover-link: Q5) |
| "Under signature I see big gaps and I have to scroll trough" | §4: four sections, the report rhythm, the merged key grid, the Pattern disclosure | Designed (disclosure: Q4) |
| "Defect header is very confisuing, What does OPEN CLOSED, WATCHING CLOSED mean? And below verified and invalid ??" | §3: plain-language pill, the next-step sentence, the path inside Change state and on the Overview, the stepper retired | Designed (labels: Q1) |
| "Improve this a lot, make it more accessible and better ux flow" | §7 X1 to X11 and the end-to-end flow | Designed |
| "The is still no compare mode and filter (like everywhere)." | §5: topbar RSQL, the pane cluster, the in-tab bars; `vs` per row, the Compare button, defect vs defect | Designed (RSQL backend: Q6) |
| "On the test side I would also like to group tests by defects." | §6: the Defects grouping, the result defect chip, the run Defects-pane links | Designed (leaves at root: Q7) |
| "On a test detail the < back button does not work." | Out of scope here (the parallel fix lane). §6.2 makes the defect loop rely on router pushes and browser Back, never on `‹ back` | BLOCKED here by design: owned by the fix lane |

## 11. Open questions for the owner (undecided = listed, never guessed)

| # | Question | Recommendation |
|---|---|---|
| Q1 | State **display labels**: New · Open · Fixed, verifying · Closed: fixed · Closed: not a defect (the wire is unchanged). Or keep the words new / known / fixed / verified / invalid? | The plain labels. "Known" and "verified" are the tribal words the owner tripped on |
| Q2 | Registry rows become **36px single-line** tree rows, and the **per-row Confirm / Merge buttons move out** (to the detail, the `c` key and the bulk bar). OK? | Yes: the report has no per-row verbs, and density is the point of ask 1 |
| Q3 | Should the list default to **Group by Status** (Suggested / New / Open / Verifying / Closed / Muted groups) or stay flat with the chips? | Group by Status: the groups teach the lifecycle the stepper failed to |
| Q4 | Pattern override on Signature: **a disclosure, closed by default** (opens on `e`, broaden or a split handoff). This reverses ratified A8 "always-on". OK? | Yes: it is the largest block in the scroll the owner hit |
| Q5 | The frame-to-raw-line **hover link** is dropped. Should a line-highlight capability be added **to TracebackView itself** later (the report gains it too)? | Drop now; revisit only if triagers ask |
| Q6 | The **topbar RSQL filter** on Defects needs a backend lane (`filter=` on `/defects` and the queue, the field set). Accept it now, or ship the pane filters first? | Accept now: "like everywhere" means the topbar filter |
| Q7 | When grouping the report **by Defects**: results with no defect sit as **root leaves** (the allure-parity "no unknown nodes" law), or under a synthesized "No defect" group? | Root leaves (parity law); the Failed chip isolates the untriaged ones |
| Q8 | The defect surfaces adopt the report's **`.tor-type-v1`** scale (13px rows and tabs) for exact parity, a DESIGN.md delta. OK? | Yes: the size mismatch is part of "does not look like" |
| Q9 | The canvas **"Defects" h1 and its 3-line subtitle are removed**; the title moves into the pane header, as in the report. OK? | Yes |
| Q10 | Rename the registry chip and group **"Queue" to "Suggested"**? | Yes: it matches the glyph's own title and the verbs |

### V3-0 follow-up (micro-lane, landed same wave)

The four LIST-PANE chrome families (.rp-rightbar, .rp-iconbtn,
.rp-sbtn + .rp-badge variants) moved verbatim from TestRunReportView.vue
into styles/detail-chrome.css (scoped-src, same pattern; 83 declaration
lines byte-identical; the report specs pin the class names unchanged).
RegistryLane's chipbtn/chipbadge re-point was evaluated and REJECTED with
cause: the registry badge variants are its own state vocabulary
(open/closed/queue/muted), landed specs pin .chipbadge, and dual-classing
splits the family with zero visual gain - the seam is documented in
detail-chrome.css instead.
