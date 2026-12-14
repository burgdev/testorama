# Report refinements v2: the user's 14-point polish round

## Why

The user's hands-on pass over the two-panel report produced this list
(their wording preserved per rule 7). One screenshot analyzed: expanded
group shows EVERY child row ring-outlined at once while the detail pane
is empty — a focus-style leak, not real selection.

## The 14 (verbatim requirements)

1. **NAV**: "Dashboard" is actually Projects — rename it; move
   Dashboards to 2nd in the nav list; the projects landing offers
   cards OR list view (a toggle).
2. **RUN-OPEN NAV**: keep the page nav ON when opening a test run
   (header AND the left navbar), controlled per parameter — sometimes
   the user wants it off, and then the Overview back button goes too.
   With the navbar on, no second theme toggle in the report header.
3. **PANE SPLIT**: the right (detail) pane is small vs Allure — make
   the divider draggable like Allure's, with min/max widths.
4. **PANE FILL**: the right-pane report does not fill the full width —
   verify the max; where there is no record use a distinct background
   (a card, similar to Allure). Screenshots must cover WIDER screens.
5. **UNKNOWN LEVELS**: skip ALL unknown levels (a test may sit at the
   level itself); mixed trees are valid — some tests have suites,
   others not: the suite folder and bare tests render at the SAME
   level. (Extends add-grouping-settings; Allure's builder is the
   oracle.)
6. **PHANTOM SELECTION**: opening a hierarchy shows everything
   selected (screenshot: all 8 children ring-outlined, empty detail) —
   exactly ONE selected row (or none), ring never pass-green.
7. **EMPTY TABS**: test-detail tabs without content (Matrix, Retries,
   …) are disabled — dimmed, not clickable.
8. **TAGS + SEVERITY**: tags render too close together; severity
   currently wears tag style — it gets its OWN style and color.
9. **HIERARCHY DROPDOWN**: Flat must be selectable; drop Files from
   the dropdown; the hierarchy grouping is CONFIGURED IN SETTINGS
   (grouping by level): flat/package/behaviour/suites are the default
   set, every entry hide-able (and hide-all), only Flat + Suites
   visible by default; keep the custom-label option; REMEMBER the
   user's last choice (e.g. always show Flat after they enabled it).
   (Updates add-grouping-settings' law — see its spec delta.)
10. **MULTI STATUS FILTER**: the status filter is MULTI-select (Failed
    AND Broken together); Total excludes any selection — clicking Total
    clears the others.
11. **TAG/LABEL POPUP**: clicking a tag in a report opens a
    tooltip-style popup with Copy and Filter actions; Filter adds the
    tag to the search bar and filters. Same popup for labels (the
    existing copy button moves into it). Extensible for future actions.
12. **MISSING ERROR BODY**: at the reported run the error message does
    not render in the test body; Allure shows it — find and fix the
    divergence (reproduce on the demo run, awesome pair as evidence).
13. **META TABS**: test-detail meta info becomes TABS (icons + short
    names); default open on Summary/Overview.
14. **TAB ICONS**: icons on the test-detail tabs (incl. 13's meta
    tabs).

## Open design questions (user to decide; work proceeds elsewhere)

- Q1 (item 4): no-record background — subtle inset surface vs a
  bordered card (Allure uses a card)? Propose card; awaiting confirm.
- Q2 (item 8): severity color mapping — reuse the verdict/status ramp
  (critical=failed-red, minor=text-muted) vs a dedicated severity
  ramp? Propose the status-ramp reuse.

## Capability: report-surface (delta on the archived add-report-redesign spec)

### MODIFIED: nav identity + report chrome

- **WHEN** the sidenav renders
- **THEN** the first item is Projects (not Dashboard), Dashboards is
  second, and the projects landing offers cards/list toggle

### ADDED: parameterized run chrome

- **WHEN** a testrun opens with nav=on
- **THEN** header + left navbar stay (no duplicate theme toggle);
  with nav=off the Overview back button is absent too

### ADDED: draggable split + fill

- **WHEN** the divider is dragged
- **THEN** the detail pane resizes within min/max bounds; the report
  fills the pane width; no-record areas use the card treatment; specs
  capture ≥1920px screenshots

### MODIFIED: selection semantics

- **WHEN** a group expands or a test selects
- **THEN** exactly one row (or none) carries selection; the ring is
  never status-green

### ADDED: filter + popup interactions

- **WHEN** statuses are multi-selected, Total is clicked, or a
  tag/label is clicked
- **THEN** the filter set composes (multi-status; Total clears all),
  and the tag/label popup offers Copy + Filter (filter feeds the
  search bar)

### ADDED: detail tabs honesty + meta tabs

- **WHEN** the detail renders
- **THEN** content-less tabs are dimmed non-clickable; meta info is
  tabbed with icons + short names, defaulting to Summary; the error
  body renders identically to awesome on the repro run

## Tasks

- [ ] 1. Nav: rename Projects, Dashboards 2nd, cards/list toggle (web + nav spec + journey update)
- [ ] 2. Run chrome: nav param (on/off incl. Overview-button coupling), theme-toggle dedup
- [ ] 3. Draggable split (min/max) + full-width fill + no-record card (Q1) + wide screenshots
- [ ] 4. Unknown-level skip incl. mixed same-level trees (with add-grouping-settings; conformance fixture extension)
- [ ] 5. Phantom-selection fix (the focus-leak) + test
- [ ] 6. Empty-tab disabling + meta tabs w/ icons (13+14) + default Summary
- [ ] 7. Tags spacing + severity own style (Q2)
- [ ] 8. Hierarchy dropdown: flat selectable, Files dropped, settings-driven set w/ hide + remember-last (spec-delta to add-grouping-settings' change)
- [ ] 9. Multi-status filter (Total excludes/clears)
- [ ] 10. Tag/label popup (copy + filter-to-search)
- [ ] 11. The missing-error-body bug (repro + awesome pair + fix)
- [ ] 12. Screenshot pairs per item (both themes, ≥1920px where layout-relevant) + Opus critic round before ship
- [ ] 13. Review (sonnet-5.5), fix round, commit, push, demo rebuild, archive

## Amendments (the sonnet-5.5 spec review — SPEC-READY after these)

Acceptance detail per item: 1) cards/list toggle persists per-user
(localStorage, default cards); no testid/URL churn; sweep journeys+specs
for "Dashboard". 2) the param is ?nav=0 (default ON) DERIVED bare —
meta.bare comes OFF the report route (the ?embed=1 pattern); nav=off
hides the Overview button too; the view's ThemeToggle renders only when
the shell is absent. 3) the divider resizes the LEFT tree pane; min
300px / max 60vw; role=separator + arrow-key resize; width persists
(localStorage). 4) full width = no max-width cap at 1920 AND 2560px,
screenshot assertions at both. 5) Allure-builder citation required;
mixed-tree fixture asserts suite-folder and bare tests at the SAME
depth. 6) repro FIRST (hypothesis: not .trow:focus-visible — that hits
one element; suspect a shared class/token); assertion: ≤1 .trow with
.selected/aria-selected, ring never a status token; regression spec.
7) per-tab emptiness defined (Matrix 0 entries, Retries 0, History 0,
Metrics no-data, Attachments 0); aria-disabled + keyboard-skipped.
10) state = a Set; RSQL status=in=(failed,broken); last-untoggle falls
back to Total; the single-thumb is replaced by per-button on-states.
11) keyboard + Esc; Filter composes into the existing token parser
(view :372). 12) demo-run repro + awesome pair + a regression test
pinning the found cause. 13) meta tabs named: Summary, Parameters,
Links, Labels, Environment.

CONFLICT RESOLUTIONS: item 2 replaces meta.bare (legacy bare routes
unchanged — scenario added); item 9 needs an EXPLICIT MODIFIED
requirement in add-grouping-settings' spec (available vs visible as two
concepts, default = visible-by-default, remember-last DURABLE across
sessions, hidden-remembered falls back to first visible).

DESIGN DECISIONS (reviewer + orchestrator): Q1 = CARD (Allure's own
empty state). Q2 = DEDICATED severity ramp (blocker, critical, normal,
minor, trivial — muted, NOT status-hued; critical=failed-red would
collide with status in the same row; the user asked for "its OWN style
and color"); tokens recorded in DESIGN.md.

LANE SPLIT (the review's sequencing): C+6 = the add-grouping-settings
lane (tree/settings + phantom-selection — same files, one owner);
A+D+12-first = one lane (nav/chrome + detail-pane tabs/severity/tags,
item 12 diagnostic first); B-then-E = one lane (split/fill then
filters/popup — TestRunReportView.vue is single-owner there).
