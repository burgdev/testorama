## 1. L1 — detail anatomy (items 1+3+4)

- [x] 1.1 Item 1: the meta collapsibles return (TABS trimmed to data tabs; MetadataSection/CollapsibleSection re-mounted; non-empty-only; show-more >8; Summary stays default; the v2 comment updated)
- [x] 1.2 Item 3: traceback clip + the expanding "..." row; download/fullscreen on the error-block title (inline keeps in-body); the wrap toggle w/ pressed label
- [x] 1.3 Item 4 AFTER 1.1: the failing test against the NEW DOM first (likely offerFilterTags false or the LabelBadges target), then the fix

## 2. L2 — history (item 5; Go half parallel, UI half after L1)

- [x] 2.1 BACKEND (B1): the history SQL returns labels+properties per attempt (OpenAPI delta; Go tests: hidden-scoped, project-scoped)
- [x] 2.2 UI: dates (absTime + relative tooltip); the client-side filter input over the loaded attempts (the token parser extracted to lib/, AND with the status RSQL); the UNION picker (pinia + user-pref persistence); chosen labels as quick chips

## 3. L3 — report view (items 2+7+8; TestRunReportView single-owner)

- [x] 3.1 Item 2: the left-pane tabs (Summary/Infos/Defects/Attachments w/ counts) replacing RunOverviewView's collapsibles
- [x] 3.2 Item 7: live re-sort (verify the zone: ResultsTreeSidebar's one-shot sort vs the flat refetch; a computed re-sort or key bump)
- [x] 3.3 Item 8: flat full-ID subtitle; retry collapse to the last attempt (start-time) + icon/count (verify the vendored retries anatomy first; retryOf on the wire)

## 4. L4 — run context (item 6; after L3 on the view)

- [x] 4.1 RunSwitcher.vue (standalone, role/exclude props; status+labels+quick filter, keyboard-complete) + the breadcrumb; the run-list source supports filter
  - Review ruling (fix round): the resolved-base row mark renders for
    DEFAULT resolutions only (hint.resolved === 'default'; the C3
    envelope's policy key present exactly then) — an explicit base is
    the user's own choice, already visible to them; the mark exists to
    surface what the history policy resolved silently

## 5-9. The compare phases (unchanged; B3: C1 is the SOLE package.json owner while running — orchestrator confirms the zone; B4: the C3 route sits under /api/v1, SPA route new, old link redirects)

- [x] 5.C1 Attachment compare (owns package.json: jsdiff)
- [x] 5.C2 Direct-compare restyle (after C1)
  - The C2 restyle as delivered: CompareSection re-anatomied to the
    item-1 disclosure (chevron+title+count chip+filter; identical
    sections collapse to an EXPANDABLE one-line state — body-first,
    the C4 critic's F1 seam; sideLabels Base/Current vs Left/Right;
    quiet kv chips instead of Tag pills); the attachments diff type
    REMOVED from CompareSection — both surfaces compose C1's
    AttachmentCompare (one surface, never a fork); PairDiffPane's
    static identical line replaced by the section's own disclosure,
    header re-railed (transition chip + pager in ONE right rail,
    delta pill sans parentheses); the direct-compare view restyled
    (dev note off the chrome, icon'd back button, the C2 attachments
    section head); AttachmentPairView/TextCompare flags + column
    micro-labels harmonized. Tests: compareSection (disclosure
    anatomy), compareResultsView (AttachmentCompare composition),
    reportV3ComparePage (expandable identical) — the legacy att-row
    tests retired with the branch
- [x] 5.C3 The pairing API (per specs/compare) — landed (the C3 lane; on main as of this lane's base)
- [x] 5.C4 The page + Diff mode (needs C2+C3+L4) — landed (cf19b73 + the query-pin fix 2459730)
- [x] 5.C5 ReportPane extraction (after L3+L4)
  - Delivered as compare/ReportPane.vue + reportPane.ts (the pure
    layer): the one-run pane composed from the report's own primitives
    consumed AS-IS (ResultsTreeSidebar controlled, TreeNodeRow flat
    rows w/ item-8 anatomy, ComposedResultDetail) — the ZONE kept
    TestRunReportView.vue untouched, so the pane is the extraction
    FOR REUSE across compare surfaces; migrating the big view onto it
    is a separate lane (flagged). Controlled-by-contract: browser
    state + selection arrive as props, every action emits a patch.
    Deliberate dual-context cuts (noted in the header comment): no
    run-summary tabs, no transition quick filter, no live SSE, fixed
    internal column split.
- [x] 5.C6 Dual mode
  - compare/DualReport.vue + the view wiring: ?mode=diff|dual
    segmented control; two panes with caseId-LINKED selection (the
    chain toggle, default on; the #caseId channel shared with Diff),
    shared grouping/filter/sort while chained (re-link adopts the
    last-touched side), counterpart empty states for one-sided pairs,
    proportional anchor-synced list scroll, <1280px Base/Current tabs
    (narrow grid collapses to one column — the smoke round's fix),
    pair pager + ←/→ stepping in the rail; the delta strip lands in
    Diff mode with the class applied (every count a filter button).
    Dual mode skips the diff pane's doc fetches (panes own theirs;
    re-landed on the way back to Diff). Tests:
    reportV3DualMode.spec.ts (helpers, pane, dual, page wiring — 32).
  - Sonnet review fix round (fix-first): unchaining seeds the picks
    from the live selection (the details never blank); re-chaining
    snaps the selection back to the PAIR (last-touched filters win,
    picks are touches too); the pair-change pick-clearing gates on
    linked (unchained panes never yank on hash moves); run switches
    clear picks (stale rids); ReportPane captures the run id at fetch
    time + bumps the seq guards on run/showHidden switches and
    refetches when flat mode is live (a stale response loses); ←/→
    pair-stepping scoped to the rail + list columns (detail tab strips
    own their arrows).
    Critic verdict: parity-critic-2026-11-06T04-47-00-c5c6.md (F1/F2
    pre-existing detail narrow-width wraps, filed; F3 the legacy
    redirect analyzed + handed to C7; F4 the tree-highlight scope).
- [ ] 5.C7 Polish + evidence + docs + the trailing-slash 404 fix

## 10. Ship

- [ ] 10.1 Review (sonnet-5.5), fix round, commit, demo rebuild, archive; the user's 6 screenshots pinned under .parity/v3-inputs/
- [x] 10.2 Custom label hierarchies (mid-flight scope addition): the editor in Report defaults (multi-level 2-5, autocomplete from the label registry, name + optional icon), storage in the project settings KV, the tree serves + renders it with per-level unknown-skip, tests (editor round-trip, autocomplete source, nested skip)
