# Opus UX review — compare surface (add-compare-refinements, task 4)

## Context
The owner asked for a read-only Opus review of the whole web compare surface. In their words: "it may be simplified a bit and easier to use. Some stuff are sometimes duplicated... Improve to see what is the same (steps, attachment) and what not... In general i like the view a lot, it is unique." This is a **refinement** review, not a redesign. I read the code (TestRunCompareView, CompareEntryView, ChangeList, PairDiffPane, CompareSection, DualReport, ReportPane, AttachmentCompare/PairView, TextCompare, comparePage, compareModePrefs) and checked it in the live demo (`demo`, suite #1 → #20, pair `test_cart_export_csv`, both modes). Nothing was edited.

What the live demo showed most clearly: the one "content changed" pair has **12 property rows with 1 real difference, 14 step rows with 2 renamed steps, and 6 attachments with 2 real differences.** Every identical row is drawn at full weight, and the 2 differing attachments come **last**, below 4 identical ones that are fully expanded with both bodies shown. The view has the right parts. The problem is that sameness drowns out the differences.

---

## 1. Duplicated affordances

| # | What appears more than once | Where | Verdict |
|---|---|---|---|
| D1 | **Transition counts shown 3–4 times.** The delta strip (7 class buttons), the list tabs (Changed/All/Added/Removed with counts), the group headers (label + count) and the strip hint "4 changed of 16 pairs" (repeats the Changed and All tab counts). Added and Removed are each both a strip button **and** a tab that filter to the same single class. | `TestRunCompareView.vue:862-888`, `ChangeList.vue:196-221, 246-259`, `comparePage.ts:103-108` | Merge (see S1) |
| D2 | **Two filter controls that have to be kept from conflicting.** `setClassFilter` switches the tab (`TestRunCompareView.vue:218-226`). `setTab` clears the class filter (`ChangeList.vue:71-78`). The comment says "the two controls never fight", which is a sign there are two controls for one job. | as cited | Merge (S1) |
| D3 | **Two links to the same report.** The breadcrumb's run crumb and "Open report" both go to `reportHref`. | `TestRunCompareView.vue:750-755` and `848-858` | Drop "Open report" (or the crumb link) |
| D4 | **Two breadcrumbs.** The app-shell breadcrumb (Projects / demo) sits above the page's own (Projects / demo / run / Compare). Visible in the screenshot. | `TestRunCompareView.vue:721-761` | Keep one. The page crumb is the richer one, so the shell should hide its own on this route (needs a shell hook; otherwise follow-up) |
| D5 | **"Default base" marked twice.** The `cv-resolved` "default base · policy" chip next to a RunSwitcher that already gets `:hint` and draws the compare-base mark. | `TestRunCompareView.vue:766-782` (doc comment line 8-9 says the switcher carries the mark) | Drop the chip, keep the switcher mark plus its tooltip |
| D6 | **Side by side mode embeds two more test lists.** Each ReportPane brings its own header (run title, verdict, started — repeating the RunSwitcher), search, quick filters, a status row and a tree. That makes three lists on one page (change list hidden, two trees), with 4 columns at 1540px and names cut to "t…". | `DualReport.vue:364-399`, `ReportPane.vue:307-499` | The owner's ask: details only (S3) |
| D7 | **Three "Side by side" toggles and two "Diff" toggles nested inside each other.** Page mode is Diff \| Side by side. Each text attachment pair has Side by side \| Diff. Inside its Diff, TextCompare has Unified \| Side by side. Images add ImageDiff's own side-by-side and diff tabs. | `TestRunCompareView.vue:819-847`, `AttachmentPairView.vue:214-232`, `TextCompare.vue:93-115` | Collapse the text pair to ONE control (S5) |
| D8 | **Two pair pagers that look different.** Diff mode uses `‹ 4/4 ›` in the pane header. Side by side uses up/down chevrons in the rail, with ←/→ keys. | `PairDiffPane.vue:210-233`, `DualReport.vue:294-327` | One pager in the shared pair header (falls out of S3) |
| D9 | **Status and transition repeated next to each other.** The list row has the two status icons, a group header naming the transition, and a duration delta. The pane header beside it shows two StatusLabels, the same transition chip and the same duration delta. | `ChangeList.vue:276-319`, `PairDiffPane.vue:136-209` | Keep both but make the pane header one compact line (S2) |
| D10 | **Dead and duplicate code** (simplification, not UX). In `PairDiffPane.identical`, `.properties/.steps/.error` are computed and never read; only `.attachments` is used. `docTitle` has no callers. `.pdp-attsec-same` is declared twice. `.pdp-atts` is unused. | `PairDiffPane.vue:105-114, 489-491, 515-534`, `comparePage.ts:155-157, 241-253` | Delete |

## 2. Simplification proposals (per component)

**S1: Header + ChangeList: one filter row.** Remove the Added and Removed **tabs**. Keep the delta strip as the single class filter, with "Changed" (the union of the four transitions) as its pressed-by-default first chip and "All" as the reset. ChangeList keeps only grouped rows and collapsible group headers. Drop the strip hint (the chips already carry the numbers).
*Trade:* keyboard users lose the roving tablist and get a toggle-button group instead, which is equally standard. Tab-count tests need rewriting. Deep links to rows outside "Changed" must switch the strip to All instead of switching a tab (`landDeepLink`, `TestRunCompareView.vue:427-434`).

**S2: PairDiffPane header: one compact block.** Line 1: `passed → passed · Content changed · 6ms → 4ms (−2ms)`. Line 2: name. Line 3: fullName (only if it differs from the name). The pager stays on the right. Hide `0ms` deltas and tiny deltas (under about 10% or under 50ms) both here and in list rows (`ChangeList.vue:167-170` currently shows "0ms").
*Trade:* the "Base/Current" side labels stay only as tooltips/aria text, because the arrow already gives the direction.

**S3: Side by side = the same ChangeList + two detail columns.** The owner asked for exactly this. The page body becomes `ChangeList | (PairDiffPane OR [ComposedResultDetail base | ComposedResultDetail current])`, so the mode toggle only switches the right-hand presentation. Once there are no pane lists, these become unnecessary: the chain toggle, the shared vs per-pane browser states, `lastTouched`, the pick/re-chain logic, proportional scroll sync, the rail and its pager (`DualReport.vue:65-253`, about 190 lines). The ReportPane header, filters and tree are not used in this mode. Keep the <1280px Base/Current tabs. Put one shared pair header (S2) above both modes so the pager is the same.
*Trade:* "browse each run freely, unchained" goes away. That is an intended loss, and "Open report" (or the run crumbs) still covers free browsing. ReportPane stays in the codebase only if something else mounts it. Check that before deleting it.

**S4: CompareSection: changed-only by default, identical rows summarized.** For an open section, default `showOnlyChanged` to **true** when `changedCount < totalRows` and render a quiet row "11 identical properties — show" in place of the hidden rows. The existing "Show changed only" button becomes that summary row, so there is one control instead of a button plus a mode.
*Trade:* fewer rows at first glance. The sameness is still one click away and stated as a count.

**S5: Text attachment pair: one view control.** Remove AttachmentPairView's `pair | diff` segment (`AttachmentPairView.vue:214-232`, `compareModePrefs.ts:18-29, 54-57`). TextCompare's own `Unified | Side by side` becomes the only control, defaulting to Unified with lines. The synced CodeViewer pair is effectively TextCompare's side-by-side view anyway.
*Trade:* one fewer persisted preference. A user who liked plain bodies next to each other still has Side by side.

**S6: Disclosure grammar: one chevron.** The compare surface currently uses three disclosure glyphs: the Allure `lineArrowsChevronDown` on sections, text `▸ ▾` on stages and steps (`CompareSection.vue:529, 557`), and TorIcon `chevron-right` on list groups (`ChangeList.vue:253`). DESIGN.md:196 says "never two different icons for the same concept within a surface". Use one chevron everywhere.

## 3. Same vs different: quiet sameness, loud difference

Rule: **identical content becomes a count or a single quiet mark. A difference gets the hue, the space and the first position.**

- **Sections** (`CompareSection.vue:420-432`): today the identical check is green `--color-status-passed-text`, the same hue as a "passed" status, so sameness looks like a positive status. Make it a muted `= identical` (text-muted) and keep hue for the changed chip only. An identical section stays collapsed to one line (it already does).
- **Steps** (`CompareSection.vue:568-592`):
  - **Identical row:** one muted status dot (TreeItemIcon size) and the name in secondary text. No two "passed" pills. The demo draws 2×14 pills for 2 real changes.
  - **Status changed:** both StatusLabels, `failed → passed`, row tinted.
  - **Only on one side:** a `+`/`−` gutter glyph plus a tint. Don't rely on the em dash alone.
  - **Parent with changes inside:** keep the rail. Auto-collapse fully identical subtrees and show "N identical steps".
  - **Pairing quality (follow-up):** the demo's "4 changed" is really 2 renames (`allocate dashboard session sess-10c6` → `…sess-1edf`). Volatile tokens in names split one step into a removed row and an added row. A same-parent, same-index fallback that normalizes hex/number runs would show **1 "renamed" row with an inline name diff**.
- **Step parameters truth gap:** `comparePage.stepSignature` includes step parameters (`comparePage.ts:220-226`), but CompareSection's step diff ignores them (`CompareSection.vue:138-148`). A pair flagged "Content changed" can therefore show every section as "identical". Either show parameter changes per step (a "params differ" marker, expandable) or drop parameters from the signature. Same-vs-different has to match the server's verdict.
- **Properties** (`CompareSection.vue:863-865`): one-sided rows (`onlyLeft/onlyRight`) are **dimmed to 50% opacity**, so a difference is made quieter. Reverse it: one-sided gets the tint plus `+`/`−`, and identical rows fold into the S4 summary. Consider a "volatile labels" list (thread, host) that is shown but not counted. The demo's only property change is `thread` PID noise, and it opens the whole section.
- **Error** (`CompareSection.vue:606-653`): identical message and trace are rendered twice in full, labelled "Message (identical)" on both sides. When identical, render once across both columns with "same on both sides". When different, keep two columns and show the TextCompare diff of the traces.
- **Attachments** (`PairDiffPane.vue:281-303`, `AttachmentPairView.vue:183-233`):
  - **Collapsed by default.** The row is icon + name + flag.
  - **Identical:** muted `= identical`, no body, **no byte fetch**. Today `onMounted` (`AttachmentPairView.vue:163-173`) downloads both sides of every pair.
  - **Content differs, text:** expanded teaser of the first diff hunk, about 3–5 lines with 1 line of context, plus "show full diff".
  - **Content differs, image:** collapsed with a small thumbnail pair and "open compare".
  - **One-sided:** flag plus collapsed.
  - **Order:** differences first (content differs, then one-sided), identical last, as a group "4 identical attachments" that is itself collapsible.
  - **Text mode:** the persisted default is `pair` (`compareModePrefs.ts:29`). That shows two plain bodies with **no highlighting**, so a differing log hides its own difference. Default to the diff.
- **Hue for "changed":** the changed chips use `--color-status-broken-*` (`CompareSection.vue:718-727`, `PairDiffPane.vue:522-530`, `AttachmentPairView.vue:434-445`). In a list that contains real *broken* tests, "3 CHANGED" reads like the broken status. A dedicated diff token in DESIGN.md (for example `--tor-diff-*`, an amber that is not Allure-broken) would be the clean fix. This is a token change, so it should go through DESIGN.md first.

## 4. Top 5 frictions

1. **Landing on an empty right pane.** With no hash, the pane says "Select a pair on the left" (`TestRunCompareView.vue:1051-1057`). Auto-select the first pair of the active view and write the hash with replaceState.
2. **The differences are below the fold.** Fully expanded identical properties, steps and attachments push the 2 real differences under 4 identical attachment bodies (demo). Fixed by S4 and §3. This is the owner's main complaint.
3. **No keyboard walk in Diff mode.** Side by side binds ←/→ (`DualReport.vue:235-253`). Diff mode has none, and the list rows are plain tab-stop buttons. Add `j/k` or ↑/↓ on the list (the report reader's own law), and ←/→ in the pane header.
4. **Too much chrome in Side by side.** About 410px of controls before any content: shell crumb, page crumb, selectors, strip, rail, pane headers, search, quick filters, status row. The detail columns are squeezed until the status line overlaps itself and labels wrap ("featu/re") (screenshot). Fixed by S3.
5. **Deep links are opaque, and a miss gives a vague message.** The hash is an internal caseId (`#c327a0…`). A stale link only says "not in this pairing" (`TestRunCompareView.vue:1047-1049`) with no way back. Add a "show all pairs" action. Longer term, accept `#stableKey` as an alias in `resolveKey` (`TestRunCompareView.vue:442-458`; pairKey already falls back to stableKey) so hand-written and copied links survive.

**Incidental bugs found while reading. They belong in this change because they are in the files it touches:**
- **Synced text scroll is probably dead.** `@scroll.passive` is bound on `.pair-col` (`AttachmentPairView.vue:296-298, 313-315`), but the element that scrolls is the inner `.pair-scroll` (`:535-539`), and scroll events don't bubble. Verify in a browser. S5 removes this path anyway.
- **ARIA mismatch.** The text-mode segment uses `role="tab"` / `aria-selected` inside `role="group"` (`AttachmentPairView.vue:216-226`). Everywhere else it's aria-pressed. S5 removes this too.

## 5. Verdict: this change vs a follow-up

**Fold into add-compare-refinements (fits the stated asks and zone):**
- Asks 1 and 2 (collapse, preview, same-marks): §3 attachments (collapsed by default, no fetch for identical, diff-hunk teaser, differences-first order, diff as the default text mode), section, step and error same-marks, the inverted property dimming, the identical-check hue, S4 (changed-only by default plus an "N identical" summary row), S6 (one chevron).
- Ask 3 (list dedup): **S3**. It is structural but it *is* the owner's ask and mostly removes code. Mount ComposedResultDetail ×2 next to the existing ChangeList, and delete the chain, scroll sync and rail.
- **Simplification asks:** D3 (one report link), D5 (default-base chip), D10 (dead code), S2 (compact pair header plus hiding 0ms deltas), S5 (one text-compare control, which also fixes both incidental bugs), friction 1 (auto-select the first pair), friction 3 (keyboard walk in Diff).

**Follow-up slice (`add-compare-structure` or similar):**
- **S1 (strip/tab merge):** changes the list's filtering model, the deep-link landing and many existing specs. It's the right move, but it deserves its own spec and review.
- **D4 (shell breadcrumb):** outside the zone (app shell).
- **Fuzzy step pairing, step-parameter diff, volatile-label list:** diff semantics need spec work and the parameter gap needs a decision. The parameter gap should at least be **recorded** in this change's spec as a known inconsistency.
- **Diff hue token:** a DESIGN.md token change first.
- **`#stableKey` deep-link alias** and the legacy CompareResultsView (a third compare surface still reachable via same-run links, `CompareEntryView.vue:16-21`): unify or retire it later.

**Spec bookkeeping (rule 7):** add the "fold in" items above to `openspec/changes/add-compare-refinements/{proposal,tasks}.md` as concrete tasks. Specify the follow-up items as a new change and list them as deferred, not dropped.

## Verification (for the implementing lane)
- Run `just testf` on the compare specs plus `just check`. New tests:
  - **Attachments:** collapsed by default; no fetch for identical pairs (mock `useSideText`/`useSideObjectUrl`); preview teaser rendered from the first diff hunk; differences ordered first.
  - **Same-marks:** identical step rows render one icon, not two StatusLabels; one-sided property rows get the tint instead of `.dim`; an identical error renders once.
  - **List dedup:** side-by-side mode has no `pane-list` and still has `compare-change-list`.
  - **Navigation:** auto-select of the first pair writes the hash; the keyboard walk works in Diff mode.
- Run a screenshot pass on the demo (`demo`, suite #1 vs #20, `test_cart_export_csv`, both modes). Pass criterion: the 2 differing attachments and the property change are visible without scrolling, at 1540px.
