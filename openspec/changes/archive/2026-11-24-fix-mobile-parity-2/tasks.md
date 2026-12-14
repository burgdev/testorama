# Tasks

- [x] 1. The NSelect switcher: consistent-menu-width=false + menu-props min(90vw, max-content) + the unclosed comment at App.vue:2051 closed + 44px rows
  — DONE. `switcherMenuProps` (class + width clamp, 240px floor) on the
  breadcrumb NSelect; the M11 comment closed (the 2026-11-22 focus-ring
  redesign had left it open, swallowing `.switcher-all`); unscoped menu CSS:
  44px rows (measured 44px exactly on the option AND the All-projects
  action, menu 240px at 390 — `.shots-tmp/fix-mobile-parity-2/switcher-open.png`).
- [x] 2. The shared status components: the compact rung renders the figure whenever the full is hidden (the count never drops); the rung unit spec (Σ ≥ 10k, a status < 10k)
  — DONE. TorStatusCount renders `.tsc-compact` unconditionally (the old
  differs-only guard dropped <10k counts to icons at rung 2); the component
  default hides it, only the group's rung-2 rule shows it (standalone never
  doubles). Oracle: `web/tests/statusCountsRung.spec.ts` (ladder driven for
  real via scrollWidth stubs: Σ 10,400 + failed 8 at rung 2 → '8' visible);
  statusBadge.spec.ts pins updated. Live: all five pills carry numbers at
  390 on the report AND the cases page (`cases-rung.png`, `report-top.png`).
- [x] 3. The run Defects tab: the two-number badge from page.total of both feeds (never capped row lengths)
  — DONE. `defectsTotal` from the defects feed's `page.total`;
  `runSuggestionsTotal` (already the queue feed's page.total) →
  PaneTabStrip's `lanes` render the nav-badge grammar (two tone-coded
  stadiums with lane glyphs, FULL figures — the rail's 99+ cap is a
  56px-rail answer, recorded in the component). Live:
  `Defects: 2 defects, 345 suggestions` — chips `2` + `⊘ 345`
  (`defects-tab.png`).
- [x] 4. The data finding: the measured query set (failing results, distinct signatures, attached, open queue, kind=fingerprint in vs out); the server fix BLOCKED on custom-patterns
  — MEASURED on the LANDED server (HEAD b997738a binary, fresh seed, the
  paired fixture): run RUN-…PPMWTTZ9 = 506 failing results
  (`status=in=(failed,broken)` page.total 506) → **347 open fingerprint
  suggestions, run-scoped AND plain IDENTICAL (in == out — the ?testrun=
  filter drops nothing)**; confirming 2 suggestions → defects feed
  `testrun==` total 2 (occ 2+1), open queue 345 both ways. fpType census:
  all rows `top` (fpTypeOrTop's legacy path answers). **No server-side gap
  reproduces on fresh data — the count reads 347, not 0.** The owner's 0
  sits in their seeded DB state (older seed/ingest), not in the landed
  matcher: FOLLOWUP — re-seed examples-huge on the owner's install; nothing
  to fix in internal/triage from this measurement (that zone stays closed).
- [x] 5. The fold composable: the position fold (32/8, range guard, snap) extracted; RegistryLane's whole head block folds
  — DONE. `web/src/composables/useScrollFold.ts` (verbatim law: 32/8
  hysteresis, range guard, snap); TestRunReportView adopts it; RegistryLane
  adopts it and folds the WHOLE `.rl-head` (the old count-only rule's
  selector never matched — the count lives outside the scroller; dead CSS
  removed). Live: head 67px → 1px past 32px, back to 67px under 8px.
- [x] 6. The fixture pairing (one draw for template+fill) + the pinned-output check
  — DONE. `drawFill(rng, tmpl)` — the template draw decides the fill family;
  4000-result regeneration: ZERO `%!`-malformed messages (was most pairs);
  `examples/synthetic/gen` + `cmd/devtool` (examples_test/report_test) suites
  green — no pinned outputs break (none pin generated messages).
- [x] 7. Gates: mobileDefectsLayout + mobileReportCompact + listsMobile.e2e + the new rung spec + tsc/eslint + the law gate
  — rung spec ✓ (new file), mobileDefectsLayout ✓ (after restoring the
  200-char pin window shortened by another lane's comment),
  mobileReportCompact ✓ (fold pins moved to the composable), designSystemLaw
  ✓ 53/54 (1 pre-existing skip), tsc ✓, eslint exit 0 (warnings are standing
  debt, parity with HEAD), vocabulary ✓, token-lint ✗ PRE-EXISTING at HEAD
  (TreeNodeRow.vue inline --tor-row-accent, S7's landing),
  listsMobile.e2e ✗ PRE-EXISTING at HEAD (milestones ⋯ menu popover never
  opens, line 167 — reproduced on a pure-HEAD binary+dist in a fresh
  scratch env). RIDERS: the 'Disr…'/'Attachm…' truncations do NOT
  reproduce on this build at 390 (nearest clips: the filter placeholder
  hard-cut and the customs section's `genera…` subtitle — both outside the
  tab-label family; no fit-ladder applied).
