# Testorama full-product UX / architecture audit — round-4 review lane

## Context
The owner asked for (verbatim, `openspec/changes/redo-docs/proposal.md` round 4): "Add also a lane with a proper review of the architecture, web ui and tui (also visually, user friendly, accessibale, ..)". This is that review. It was done in plan mode, so no repo files were edited. Its output is a ranked list of findings plus the order to fix them in. That order feeds the standing rule that anything that isn't smooth gets a fix lane.

**Method.** The demo at `http://127.0.0.1:8670` (4 projects, 17 demo runs) was walked two ways:
- **By hand in the Paseo browser.**
- **With a Playwright sweep** (`/tmp/tor-audit/audit.mjs`) over 19 routes × {light 1440, dark 1440, light 375}, 57 captures in total. Each capture records a screenshot, the heading and landmark structure, unlabeled controls, text under 12px, a WCAG contrast estimate for each text node, horizontal overflow, touch targets under 24px, and a 14-step Tab walk that flags focus you can't see.
- **What the sweep can't catch.** The app's CSP (`script-src 'self'`, no eval) blocked in-page JS from the MCP browser, so the sweep ran with `bypassCSP`. That says the CSP is strict, which is good. The contrast numbers are estimates: they only check solid-colour backgrounds.
- **TUI.** It was driven for real in a tmux PTY (`testorama tui --api-url … --project demo`) at 140×40 and 80×24: the run list, run detail, the `?` help overlay and the `:` command palette. So the TUI part is a live walk, not just a source review.

**Evidence files.** All under `/tmp/tor-audit/`, named `<surface>-<theme><width>.png`. Raw metrics are in `out.json`. Contact sheets are `mobile-sheet.png` and `misc-sheet.png`.

**Coverage.** The dashboard edit/share/embed flows, test-case comments, OIDC login (the demo runs with auth=none) and the compare side-by-side mode were seen only in their default state. They were not exercised, so a follow-up pass should cover them.

---

## CRITICAL — wrong or unusable

**C1. A run with 0 results is shown as `passed`. This is in the runs list, the projects overview and the TUI.**
- **Seen:** 6 demo runs: total 0, `verdict: passed`, counters bar "0 results", pass "—".
- **Evidence:** `runs-light1440.png` (rows 10–12), TUI run list (`✓· ✗· ✱· ↷·  passed`).
- **Why it's critical:** the product's core signal is wrong. A CI job that uploaded nothing reads green. That breaks the "honest states" rule, and a QA lead would trust it.
- **Fix:** add a verdict for empty runs, `no results` (neutral/unknown hue, glyph and word), derived server-side when `counters.total == 0`. Show the same word in the web list, run header, project card and TUI. This needs a spec delta on the verdict rule.

**C2. An unknown run gives a bare one-line error with no page structure.** (`/projects/demo/testruns/run_bogus`)
- **Seen:** one red line at the top left, "Cannot load this report: no such test run: run_bogus", plus a Retry button. There's no h1, no breadcrumb and no way back. Contrast is 4.09 at 14px, which fails AA.
- **Evidence:** `badrun-light1440.png` (in `misc-sheet.png`).
- **Comparison:** the 404 route has a proper empty state (illustration, explanation, "Go to projects").
- **Fix:** use the 404 empty-state component for missing resources (run, case, defect). Keep the breadcrumb, give it an h1 ("Test run not found"), and offer "Back to test runs". Only offer Retry for 5xx/network errors, since retrying a 404 is pointless.

**C3. Mobile (375px): the top bar doesn't collapse, and the test-case page scrolls sideways.**
- **Seen:**
  - The breadcrumb and project select overflow and get clipped ("Te…", a stray "/").
  - The user and theme buttons wrap onto a second row, which wastes about 60px on every page.
  - `case@375` has horizontal page scroll (`hscroll: true`), and its tabs are cut off ("Activ").
  - Wide tables (runs `r=847`, cases `r=771`, milestones `r=489`) overflow their pane.
  - Dashboard tab labels shrink to a single letter ("T").
- **Evidence:** `mobile-sheet.png`.
- **Fix:** below 640px:
  - collapse the breadcrumb to "‹ parent / current";
  - move the project switcher into the rail or a sheet;
  - put the user and theme buttons in one overflow menu;
  - let tab strips scroll horizontally with edge fades;
  - render tables as stacked row cards (verdict, title, counters) or give them `overflow-x:auto` in their pane.

  "The page never scrolls" is a design law, and it should hold on mobile too.

---

## MAJOR — breaks the design law or works against the user

**Visual / design-law**

**M1. Status counts in white on a coloured fill fail AA in both themes.**
- **Seen:** the tree-group counters, the defect-registry Open/Suggested badges and the compare "Failed" chip measure 3.74 on the failed fill and 2.96 on violet in light. In dark: 3.12 white on red, and **2.58** for the broken count (`rgb(42,25,23)` on salmon).
- **Size:** many of these are 11px (`styles_counter__…` in the run tree), which is below the 12px content floor. A count is content, not auxiliary metadata, so the 11px licence doesn't cover it.
- **Fix:** status count chips use `--color-status-*-bg-subtle` with `-text` (tinted chip, dark text, like the run header's `failed` pill). Alternatively, darken the fill to an `-on-bg` pair that measures ≥4.5. Lift the counters to `--tor-text-min`.
- **Parity:** the Allure tree counters come from `@allurereport/web-components`, so override them through the brand seam (`brand.css`), not a fork. Take a parity screenshot pair.

**M2. failed vs broken is told apart by hue only in compact counters.**
- **Seen:** the runs list counter `12 · 2 · 1 · 1` is four coloured digits with no labels or glyphs; red 2 sits next to salmon 1. The tree group pills and the dashboard verdict chart have the same problem.
- **Evidence:** `runs-light1440.png`, `run-light1440.png`.
- **Why:** DESIGN.md says "never hue-only (label always present)".
- **Fix:** prefix each count with its status glyph (the TUI already does this well: `✓12 ✗2 ✱1 ↷1`) or a tooltip-backed sr-only label. For the bar, use a texture or ordering plus a legend.

**M3. Project cards: the verdict ring is red at a 75% pass rate, and the sparkline carries no meaning.**
- **Seen:** every card shows a mostly-red ring. The sparklines are flat teal lines, and examples-c shows only a dot.
- **Evidence:** `projects-light1440.png`.
- **Why it matters:** this page answers "which project needs me", and right now everything looks equally on fire.
- **Fix:** draw the ring as a passed/failed/broken/skipped segmented donut, the same grammar as the run summary donut. Label the sparkline ("pass % · last N runs") with min/max ticks. A single run shows the value with no line.

**M4. Two layout grammars for page chrome.**
- **Seen:**
  - On Projects, Dashboards, Test runs, Test cases, Settings and Storage, the breadcrumb sits in the 48px top bar.
  - On Run, Report, Compare and Defects, the top bar is an empty band, and the breadcrumb moves down into the left pane at 12px.
  - The run page also has two `<h1>`s with the same text ("Python demo suite #1", left pane and right pane).
  - Compare has **no** h1.
- **Evidence:** `run-light1440.png`, `compare-light1440.png`, `defects-light1440.png`; `h1count` in `out.json`.
- **Fix:** one shell. The breadcrumb always lives in the top bar, and split views start below it. Each page has exactly one h1; in split views, the right pane's title becomes an h2.

**M5. Run detail: the left-pane tab strip is clipped at 1440px.**
- **Seen:** Summary, Infos, Failures, Defects, then "A…" cut off with no overflow affordance. On mobile it also clips.
- **Fix:** add an overflow "More ▾", or make the strip scroll with edge fades. Same pattern as M3/C3.

**M6. The "Lifecycle" column in the runs list doesn't show lifecycle.**
- **Seen:** the column shows a red "new 2" chip on every failed run. The actual lifecycle ("finished") isn't visible; the TUI shows it.
- **Also:** "new 2" repeats on 9 consecutive runs of the same suite, even though the same two tests fail each time. Either the demo data is mislabeled or the new/known derivation is per-run-isolated.
- **Fix:**
  - Rename the column to "Triage", or split it into Lifecycle and New/known.
  - Verify the `newFails` derivation. A repeated failure should become "known" once a defect matches it. This needs a server check, so confirm it before changing the UI.

**M7. Charts are hard to read.**
- **Seen:**
  - The dashboard verdict trend has empty slots for 0-result runs (see C1).
  - X-axis labels are rotated 45° and truncated to "Python demo suite …", so every bar looks the same. On mobile the labels are vertical and take half the card.
  - "Known/new/flaky per run" is one solid red block per run.
  - The defects overview "Occurrences per run" is two red rectangles with no axis.
- **Evidence:** first MCP screenshot (landing), `dashboards-light375.png`, `defects-light1440.png`.
- **Why:** DESIGN.md already defines the label form `#25 · Nov 8` / `RUN-…`, but the charts don't use it.
- **Fix:** label the x-axis with the short-id or `#N · date` form, horizontal and thinned. Omit or mark 0-result runs. Give mini charts an axis or a value label.

**User-friendliness / IA**

**M8. The core path "find a failure → triage it" splits across two vocabularies.**
- **Seen:** the defect registry list truncates titles to about 15 characters next to a wide `fingerprint suggestion` chip, which leaves "RuntimeError: paym…" twice with no way to tell them apart. Suggested defects (5) sort above the one real open defect, and "Suggested" uses the *unknown* status violet.
- **Evidence:** `defects-light1440.png`.
- **Fix:**
  - Let the title take two lines.
  - Move the chip under the title as a muted glyph plus a short word ("suggestion").
  - Group or sort open defects first.
  - Give "suggested" a neutral or accent mark, not a status hue (same law as the diff-mark decision).

**M9. Defect detail on mobile stacks over the list.**
- **Seen:** the list header and filters stay on screen, and the detail starts halfway down with its own "6/6 ↑↓ ⤢ ⧉ ✕" toolbar. You can't tell which pane you're in.
- **Evidence:** `mobile-sheet.png` (4th).
- **Fix:** below 768px, the detail is a full route view with a back affordance (list ⇄ detail), not a stacked split.

**M10. Orphaned or hidden surfaces.**
- **Milestones** (`/projects/:p/milestones`) is a full page that's missing from the nav rail. It's reachable only from Settings → Milestones (and that's the config, not the page).
- **Storage** is global but sits in the rail next to project-scoped items, and on global pages the top bar shows a disabled-looking "Select project" placeholder (contrast 1.51).
- **`/`** redirects to the last project's dashboard. That's fine for returning users, but a first-time user with no projects needs to land somewhere useful; the empty-state onboarding wasn't verified.
- **Fix:**
  - Add Milestones to the rail (project group) or to the Test runs page header.
  - On global pages, replace the placeholder select with plain text ("All projects"), or hide it.
  - Visually split the rail into Project and Instance groups (they're already separated by a rule; add group labels).

**Accessibility**

**M11. You can't see keyboard focus on the breadcrumb switchers.**
- **Seen:** the project select and the dashboard/board select (Naive `n-select`) get focus with no visible ring on every page (`!NOFOCUS div:demo`, `div:Trends`). Settings scope select: same.
- **Evidence:** the `tabWalk` arrays in `out.json`.
- **Why:** focus has to be visible everywhere. These are the most-used navigation controls.
- **Fix:** add a global `:focus-visible` ring for `.n-base-selection` (`--color-focus-ring`, 2px offset) in the Naive theme overrides.

**M12. Small hit targets.**
- **Seen:** dashboards have 35 targets under 24px, defect detail 37, runs 22. These include the ⋮ tab menu, the lifecycle dot strip, the pager arrows and the compare prev/next.
- **Fix:** give icon buttons a 24×24 hit area minimum (WCAG 2.5.8), or 32 per `--tor-control-h`.

---

## MINOR — polish

1. **"Auto" live toggle:** spring-green text on spring tint measures 1.80 in light. Use teal-700 text in light.
2. **Test cases:** the "–" placeholder for empty cells is 1.97 light / 2.33 dark (16 cells). Use text-muted (4.5+), or `aria-label="none"`.
3. **Test case `passed` label:** 4.25 at 13px. Bump it to the -text status token.
4. **Run header:** the "back" button is lowercase while the rest of the app uses sentence case; also "Unassigned ▾" sits next to the verdict pill. Use "Back", or drop it, since the breadcrumb already exists.
5. **Defect detail:** the 10-circle strip after "Open" is unexplained. It needs a legend or tooltip ("last 10 runs: ● hit ○ clean"), and it duplicates "Last 11 runs" further down. Pick one.
6. **Login (auth=none):** the explanation repeats twice, and the page logs a 503 for a resource. Say it once and stop the 503 (probe the OIDC config only when it's configured).
7. **Storage table:** the "Trend (14d)" mini cards inside table cells are heavy. Use an inline sparkline instead.
8. **Settings intro** ("Scopes stack global → space → project; explicit beats inherited…") is written for engineers. Lead with what the user can do.
9. **Compare:** the zero-count filter chips are dimmed but still focusable. Use `aria-disabled` plus a tooltip, or hide them at 0.
10. **Rail footer:** the build stamp `aeadda9 · 16:17 UTC` is mono and fine, but the ⓘ is a 16px target (see M12).
11. **Positives worth keeping:**
    - A skip link and named landmarks (`nav[Primary]`, `nav[Breadcrumb]`) on every app page.
    - No unlabeled buttons or inputs found (0 everywhere).
    - Dark theme is consistent and teal-tinted per DESIGN.md.
    - The 404 page and the empty-project defects copy are honest.
    - The defect detail's Mark fixed / Change state / six tabs and the lifecycle track read well.

---

## TUI (live-walked in tmux, 140×40 and 80×24)

**Strong:**
- Status is always glyph plus word (`✓ passed ✗ failed ✱ broken ↷ skipped`), which is better than the web's coloured digits (see M2).
- Vocabulary is clean (testrun/testcase).
- There's a key hint row in every footer, plus a `?` overlay and a `:` palette with descriptions.
- Vim and arrow keys both work.
- The 80×24 layout degrades well (columns drop, nothing breaks).

**Findings:**
- **T1 (MAJOR) — No defects view.** The `:` palette has projects, testruns, suites, testcases, settings, storage, theme, dashboards and web. Defects, the triage centerpiece of the web app and of "triage that sticks", are absent. Add a read-only defects list and detail (state, occurrences, signature, linked runs) with `O` to open the web view.
- **T2 (MAJOR) — Same runs can't be told apart.**
  - Rows show only the title ("Python demo suite #1" ×4). There's no externalRef or `RUN-xxxxxxx` short id, while the web list shows the externalRef and DESIGN.md defines the short-id law.
  - **Fix:** add a `RUN-…` column from the same format rule.
  - 0-result runs read `passed` (C1).
- **T3 (MINOR) — Help overlay wraps mid-phrase.**
  - The help overlay is too narrow: lines wrap mid-phrase ("open the current view's deep link in / the browser"), and at 40 rows its top is clipped. Fix by widening it to min(100, cols-4) and making it scroll.
  - The detail-pane footer hint is truncated ("tab de…").
- **T4 (MINOR) — Duplicated attachments and a cut-off history line.** In run detail, the attachments are listed twice (under TEST BODY and again under ATTACHMENTS). The history line is cut off at the pane edge.
- **T5 (MINOR) — Glyph mismatch with the web.** The TUI uses `⚑ known ★ new`, while the web uses a bug icon for known and ⊕ for new. Pick one icon grammar.

---

## Verdict — fix-lane order

1. **Lane A, "honest verdicts" (C1 + M6 + T2-empty).** Add the server-side `no results` verdict, have the web list, card, header and TUI agree on it, and check the new/known derivation. *Why first:* this is product truth; every other surface inherits it.
2. **Lane B, "status contrast & glyphs" (M1, M2, M11, M12, minors 1–3).** Status chips through the brand seam, glyph-prefixed counters, focus ring on n-select, hit targets. One a11y sweep, gated by re-running `/tmp/tor-audit/audit.mjs`, which should come back with lowContrast and NOFOCUS at 0. It needs Allure parity pairs (rule 8).
3. **Lane C, "one shell" (M4, M5, M10, C2).** Breadcrumb always in the top bar, one h1 per page, shared not-found/error state for resources, Milestones in the nav, no fake project select on global pages.
4. **Lane D, "mobile collapse" (C3, M9).** Top bar collapse, scrolling tab strips, stacked table rows, list⇄detail routing below 768px. Use impeccable plus DESIGN.md (rule 9).
5. **Lane E, "readable charts & triage list" (M3, M7, M8).** Segmented project donut, short-id axes, defect list titles and grouping.
6. **Lane F, "TUI triage parity" (T1–T5).** Defects view, RUN short ids, help overlay.
7. **Then a minors sweep.**

Each lane needs its openspec change first (rule 7). Each lane's acceptance check is a re-run of the sweep script plus screenshot pairs at 1440 and 375 in both themes.
